// Run inside node:24-alpine with --network none. Both endpoints use loopback.
const {test} = require('node:test')
const assert = require('node:assert/strict')
const {spawn} = require('node:child_process')
const {once} = require('node:events')
const {setTimeout: delay} = require('node:timers/promises')
const http = require('node:http')
const path = require('node:path')
const {mkdtempSync} = require('node:fs')

test('replay survives loss of the provider before capture and after refund', async t => {
  const receipts = []
  const server = http.createServer(async (req,res) => {
    let raw = ''
    for await (const part of req) raw+=part
    receipts.push(JSON.parse(raw).id)
    res.end('ok')
  })
  server.listen(8080,'127.0.0.1')
  await once(server,'listening')
  let child
  const ledger = mkdtempSync('/tmp/qa-ledger-')+'/mock.sqlite'
  const stop = async () => {
    if (!child || child.exitCode !== null || child.signalCode) return
    const done=once(child,'exit')
    child.kill('SIGKILL')
    await done
  }
  t.after(async()=>{await stop();server.close()})
  const base='http://127.0.0.1:8181'
  async function start() {
    child=spawn(process.execPath,[path.join(__dirname,'../mock-payment.cjs')],{
      stdio:'inherit',env:{QA_WEBHOOK_KEY:'local-test-only', QA_MOCK_DB:ledger}})
    for(let i=0;i<60;i++) {
      if(await fetch(base+'/health').then(r=>r.ok,()=>false))return
      await delay(100)
    }
    assert.fail('provider not ready')
  }
  async function post(endpoint,body,status=200) {
    const res=await fetch(base+'/v1/'+endpoint,{method:'POST',headers:{'idempotency-key':'qa-'+endpoint},body:new URLSearchParams(body)})
    assert.equal(res.status,status)
    if(res.ok)return res.json()
  }
  const input={'metadata[order_id]':'ord_qa','metadata[payment_id]':'pay_qa',amount:269,currency:'inr'}
  await start()
  const initial=await post('payment_intents',input)
  await stop()
  await start()
  assert.equal((await post('payment_intents',input)).id,initial.id)
  await post('payment_intents',{...input,amount:299},409)
  for(let i=0;i<60 && !receipts.length;i++)await delay(100)
  await delay(200)
  assert.deepEqual(receipts,['evt_'+initial.id])
  const refund={...input,charge:'ch_'+initial.id,amount:100}
  const first=await post('refunds',refund)
  await stop()
  await start()
  assert.equal((await post('refunds',refund)).id,first.id)
  await post('refunds',{...refund,amount:120},409)
})
