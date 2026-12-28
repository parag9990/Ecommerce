// Stripe-like local fixture. No card data or external destinations.
const http = require('node:http')
const { createHmac, randomUUID } = require('node:crypto')
const key = process.env.QA_WEBHOOK_KEY
if (!key) throw Error('Missing local webhook key')
// Reply only after the new mock state has committed. SQLite restores the
// previous transaction on an interrupted write, including partial refunds.
const { DatabaseSync } = require('node:sqlite')
const db = new DatabaseSync(process.env.QA_MOCK_DB || ':memory:')
db.exec(`PRAGMA synchronous=FULL;
  CREATE TABLE IF NOT EXISTS ledger (
    kind TEXT, request_key TEXT, payload TEXT NOT NULL,
    PRIMARY KEY(kind, request_key)
  )`)
const save = db.prepare('INSERT OR REPLACE INTO ledger VALUES(?,?,?)')
function load(kind) {
  const rows = db.prepare('SELECT request_key,payload FROM ledger WHERE kind=?').all(kind)
  return new Map(rows.map(row => [row.request_key, JSON.parse(row.payload)]))
}
const intents = load('intent')
const refunds = load('refund')
for (const [requestKey, intent] of intents) {
  if (intent.status === 'requires_action') setTimeout(capture, 3000, requestKey, intent).unref()
}

async function capture(requestKey, intent, attempt = 0) {
  const now = Math.floor(Date.now() / 1000)
  const body = JSON.stringify({
    id: 'evt_' + intent.id, type: 'payment_intent.succeeded', created: now,
    data: { object: { ...intent, status:'succeeded', latest_charge:'ch_' + intent.id } }
  })
  const sig = createHmac('sha256',key).update(now + '.' + body).digest('hex')
  try {
    const response = await fetch('http://127.0.0.1:8080/api/v1/webhooks/payments/stripe_like', {
      method:'POST', redirect:'error', body, signal:AbortSignal.timeout(15000),
      headers:{'Content-Type':'application/json','Stripe-Signature':'t=' + now + ',v1=' + sig}
    })
    console.log('local capture', response.status)
    if (response.ok) {
      save.run('intent', requestKey, JSON.stringify({...intent, status:'succeeded'}))
      intent.status = 'succeeded'
      return
    }
  } catch { console.error('local webhook unavailable') }
  if (attempt < 4) setTimeout(capture, 3000, requestKey, intent, attempt + 1).unref()
}

const server = http.createServer(async (req,res) => {
  if (req.url === '/health') return res.end('ok')
  const idempotency = req.headers['idempotency-key']
  if (req.method !== 'POST' || !['/v1/payment_intents','/v1/refunds'].includes(req.url) || !idempotency)
    return res.writeHead(404).end()
  let raw = ''
  for await (const chunk of req) {
    raw += chunk
    if (raw.length > 16384) return res.writeHead(413).end()
  }
  const params = new URLSearchParams(raw)
  const amount = Number(params.get('amount'))
  if (req.url === '/v1/refunds') {
    const charge = params.get('charge')
    const [requestKey,intent] = [...intents].find(([,i]) => 'ch_' + i.id === charge && i.status === 'succeeded') || []
    if (!intent || intent.metadata.payment_id !== params.get('metadata[payment_id]') ||
        !Number.isSafeInteger(amount) || amount <= 0) return res.writeHead(400).end()
    let refund = refunds.get(idempotency)
    if (!refund) {
      if (amount > intent.amount - (intent.refunded || 0)) return res.writeHead(409).end()
      const refunded = (intent.refunded || 0) + amount
      refund = {id:'re_' + randomUUID().replaceAll('-',''),charge,amount,currency:intent.currency,status:'succeeded'}
      db.exec('BEGIN IMMEDIATE')
      try {
        save.run('intent', requestKey, JSON.stringify({...intent,refunded}))
        save.run('refund', idempotency, JSON.stringify(refund))
        db.exec('COMMIT')
      } catch {
        db.exec('ROLLBACK')
        return res.writeHead(503).end()
      }
      intent.refunded = refunded
      refunds.set(idempotency,refund)
    }
    if (refund.charge !== charge || refund.amount !== amount) return res.writeHead(409).end()
    console.log('local refund',amount)
    res.writeHead(200,{'Content-Type':'application/json'})
    return res.end(JSON.stringify(refund))
  }
  const currency = params.get('currency')
  const metadata = {order_id:params.get('metadata[order_id]'), payment_id:params.get('metadata[payment_id]')}
  if (!currency || !/^[A-Za-z]{3}$/.test(currency) || !Number.isSafeInteger(amount) ||
      amount <= 0 || !metadata.order_id || !metadata.payment_id)
    return res.writeHead(400).end()
  let intent = intents.get(idempotency)
  if (intent && (intent.amount !== amount || intent.currency !== currency ||
      intent.metadata.order_id !== metadata.order_id || intent.metadata.payment_id !== metadata.payment_id))
    return res.writeHead(409).end()
  if (!intent) {
    intent = {id:'pi_' + randomUUID().replaceAll('-',''), amount, currency, metadata, status:'requires_action'}
    save.run('intent', idempotency, JSON.stringify(intent))
    intents.set(idempotency,intent)
    setTimeout(capture, 3000, idempotency, intent).unref()
  }
  res.writeHead(200,{'Content-Type':'application/json'})
  res.end(JSON.stringify({...intent,client_secret:'mock_' + intent.id}))
}).listen(8181,'127.0.0.1')
// Node runs as PID 1 in the QA container. Stop accepting requests and let
// active writes finish. Unsent captures resume from the ledger at startup.
function shutdown() {
  server.close()
}
process.once('SIGTERM', shutdown)
process.once('SIGINT', shutdown)
process.once('beforeExit', () => db.close())
