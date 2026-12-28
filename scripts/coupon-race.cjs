// Two isolated local Chrome buyers. Requires a fresh, one-use QA coupon
// covering the product and sufficient inventory for both reservations.
const assert = require('node:assert/strict')
const buyer = require('./buyer-qa.cjs')
assert.match(process.env.QA_COUPON || '', /^QAFREE[0-9]+$/)
assert.match(process.env.QA_PRODUCT || '', /^QA[0-9]+$/)
Object.assign(process.env,{QA_FREE:'1',QA_PERSIST:'1',QA_CHECKOUT_ONLY:'1'})
const button = (page,name) => page.getByRole('button',{name,exact:true}).first()
async function place(page) {
  const [response] = await Promise.all([
    page.waitForResponse(r => r.url().endsWith('/orders/checkout') && r.request().method()==='POST'),
    button(page,'Place order').click()
  ])
  const payload = await response.json()
  console.log('Checkout',response.status(),payload.error?.code || payload.code)
  if (!response.ok()) {
    assert.ok([409,422].includes(response.status()))
    assert.match(JSON.stringify(payload),/coupon unavailable/i)
    return null
  }
  const data = payload.data ?? payload
  assert.equal(data.order.total.amount,0)
  assert.equal(data.order.status,'paid')
  assert.ok(!data.payment_intent)
  console.log('Covered order',data.order.order_id)
  await page.getByRole('heading',{name:'Order placed'}).waitFor()
  await page.getByText(/No payment was taken/).waitFor()
  return data.order.order_id
}
async function cancel(page,id) {
  assert.match(id,/^ord_[a-z0-9]+$/)
  await page.goto('/account/orders/'+id)
  await button(page,'Cancel order').click()
  const dialog = page.getByRole('dialog')
  await dialog.locator('[name=reason]').fill('Local coupon restoration QA')
  const [res] = await Promise.all([
    page.waitForResponse(r=>r.url().endsWith('/'+id+'/cancel') && r.request().method()==='POST'),
    button(dialog,'Cancel order').click()
  ])
  assert.ok(res.ok())
  await page.reload()
  await page.getByText('cancelled',{exact:true}).first().waitFor()
  console.log('Cancelled',id)
}
async function race(pages) {
  let release
  const gate = new Promise(resolve => {release=resolve})
  let waiting=0
  for(const page of pages) {
    await page.route('**/orders/checkout',async route=>{
      if (route.request().method()==='POST') {
        if (++waiting===2) release()
        await gate
      }
      await route.continue()
    })
  }
  const timer=setTimeout(release,20000)
  let orders
  try { orders=await Promise.all(pages.map(place)) } finally {clearTimeout(timer)}
  assert.equal(waiting,2)
  assert.equal(orders.filter(Boolean).length,1)
  const winner=orders.findIndex(Boolean)
  await cancel(pages[winner],orders[winner])
  const retry=pages[1-winner]
  await retry.reload()
  await retry.getByText('No payment required.').waitFor()
  const id=await place(retry)
  assert.ok(id && id!==orders[winner])
  await cancel(retry,id)
  console.log('One winner, restored quota, successful retry and second cancellation')
}
buyer(first=>buyer(second=>race([first,second]))).catch(e=>{console.error(e.message.split('Call log')[0].slice(0,300));process.exitCode=1})
