// Run only in an isolated container with --network none. No provider traffic.
const test = require('node:test')
const assert = require('node:assert/strict')
const http = require('node:http')
const { spawn } = require('node:child_process')
const { once } = require('node:events')
const { randomUUID, createHmac } = require('node:crypto')
const { setTimeout: sleep } = require('node:timers/promises')
const os = require('node:os')
const fs = require('node:fs')
const path = require('node:path')

test('intent replay, capture, restart and refund limits', {timeout: 20000}, async t => {
  assert.ok(Object.values(os.networkInterfaces()).flat().every(i => i.internal))
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'qa-ledger-'))
  const key = randomUUID()
  const events = []
  const gateway = http.createServer(async (req, res) => {
    let raw = ''
    for await (const chunk of req) raw += chunk
    const timestamp = req.headers['stripe-signature'].split(',')[0].slice(2)
    const signature = createHmac('sha256', key).update(timestamp + '.' + raw).digest('hex')
    assert.equal(req.headers['stripe-signature'], 't=' + timestamp + ',v1=' + signature)
    events.push(JSON.parse(raw))
    res.writeHead(200).end()
  })
  let child
  const stop = async () => {
    if (child && child.exitCode === null && !child.signalCode) {
      const done = once(child, 'exit')
      child.kill()
      const [code, signal] = await done
      assert.equal(signal, null)
      assert.equal(code, 0)
    }
  }
  t.after(async () => {
    await stop()
    gateway.close()
    fs.rmSync(dir, { recursive: true })
  })
  gateway.listen(8080, '127.0.0.1')
  await once(gateway, 'listening')
  const base = 'http://127.0.0.1:8181'
  async function start() {
    child = spawn(process.execPath, [require.resolve('./mock-payment.cjs')], {
      env: { QA_WEBHOOK_KEY: key, QA_MOCK_DB: path.join(dir, 'ledger.sqlite') }, stdio: 'inherit'
    })
    for (let i = 0; i < 40; i++) {
      if (await fetch(base + '/health').then(r => r.ok, () => false)) return
      await sleep(100)
    }
    assert.fail('mock payment server did not start')
  }
  async function post(route, id, data, status = 200) {
    const r = await fetch(base + '/v1/' + route, { method: 'POST', headers: {'Idempotency-Key': id}, body: new URLSearchParams(data) })
    assert.equal(r.status, status)
    if (status === 200) return r.json()
  }
  await start()
  const item = { amount: '79900', currency: 'inr', 'metadata[order_id]': 'test-order', 'metadata[payment_id]': 'test-payment' }
  const intent = await post('payment_intents', 'order', item)
  for (let n = 0; n < 4; n++) assert.equal((await post('payment_intents', 'order', item)).id, intent.id)
  await post('payment_intents', 'order', {...item, amount: '80000'}, 409)
  await stop()
  await start()
  for (let i = 0; i < 60 && !events.length; i++) await sleep(100)
  assert.equal(events.length, 1)
  assert.equal(events[0].data.object.id, intent.id)
  let status
  for (let i = 0; i < 20; i++) {
    status = (await post('payment_intents', 'order', item)).status
    if (status === 'succeeded') break
    await sleep(50)
  }
  assert.equal(status, 'succeeded')
  const refund = {charge: 'ch_' + intent.id, amount: '30000', 'metadata[payment_id]': 'test-payment'}
  const first = await post('refunds', 'partial', refund)
  await stop()
  await start()
  assert.equal((await post('refunds', 'partial', refund)).id, first.id)
  await post('refunds', 'partial', {...refund, amount: '1'}, 409)
  await post('refunds', 'over', {...refund, amount: '49901'}, 409)
  await post('refunds', 'balance', {...refund, amount: '49900'})
  for (const currency of ['', 'in', '123', 'inrx']) {
    await post('payment_intents', 'invalid', {...item, currency}, 400)
  }
  const {currency, ...missing} = item
  await post('payment_intents', 'missing', missing, 400)
})
