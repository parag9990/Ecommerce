// Local Chrome UI contract test. No order or payment API traffic leaves the browser.
const { chromium } = require('playwright')
const assert = require('node:assert/strict')

async function run() {
  const browser = await chromium.launch({ channel: 'chrome' })
  try {
    const page = await browser.newPage({ baseURL: 'http://localhost:3000', serviceWorkers: 'block' })
    page.setDefaultTimeout(10000)
    const price = { amount: 299, currency: 'INR' }
    const item = { item_id:'item_qa', product_id:'prod_qa', variant_id:'var_qa',
      title:'Local mock shirt', quantity:1, unit_price:price, line_total:price }
    const order = { order_id:'ord_qa', status:'paid', total:price, items:[item] }
    const responses = {
      '/me': {user_id:'user_qa', roles:['buyer'], full_name:'Local tester'},
      '/me/addresses': {addresses:[{address_id:'addr_qa',name:'Local tester',line1:'Test street',city:'Mumbai',state:'Maharashtra',postal_code:'400001',country:'India'}]},
      '/cart': {cart_id:'cart_qa', items:[item], subtotal:price, total:price},
      '/cart/coupons/preview': {valid:true,discount:{amount:30,currency:'INR'}},
      '/orders': {orders:[order],total:1},
      '/orders/ord_qa':order,
      '/orders/checkout': {order, payment_intent:{payment_id:'pay_qa',provider:'redirect_fixture',amount:price,
        redirect_url:'/checkout/success?order_id=ord_qa&payment_id=pay_qa'}}
    }
    let checkout
    await page.route('**/*', async route => {
      const request = route.request()
      const url = new URL(request.url())
      if (url.origin === 'http://localhost:3000' && !url.pathname.startsWith('/api/')) return route.continue()
      const key = url.pathname.replace(/^\/api\/v1/, '')
      if (key === '/orders/checkout') checkout = request.postDataJSON()
      if (key === '/orders/ord_qa/cancel' && request.postDataJSON().reason === 'Local QA cancellation') {
        order.status = 'cancelled'
        return route.fulfill({json:order})
      }
      return route.fulfill({json:responses[key] ?? {}})
    })
    const button = name => page.getByRole('button',{name,exact:true})
    await page.goto('/checkout')
    await page.evaluate(()=>sessionStorage.setItem('user_app_cart_coupon_code','QA30'))
    await page.reload()
    await page.getByText('₹2.69',{exact:true}).waitFor()
    if (process.env.QA_SCREENSHOTS === '1') {
      await page.locator('main aside').screenshot({path:__dirname+'/../.qa-local/screenshots/checkout-coupon-review.png'})
    }
    await button('Create payment').click()
    await button('Continue to payment').click()
    assert.equal(checkout.coupon_code,'QA30')
    assert.equal(checkout.cart_id,'cart_qa')
    assert.equal(checkout.address_id,'addr_qa')
    assert.ok(checkout.idempotency_key)
    await page.getByRole('heading',{name:'Order placed'}).waitFor()
    await page.getByText('paid',{exact:true}).waitFor()
    console.log('Mock payment and order confirmation passed')
    if (process.env.QA_MOCK === '1') {
      assert.equal(checkout.payment_provider, 'stripe')
      responses['/orders/checkout'].payment_intent = {payment_id:'pay_qa',provider:'stripe',amount:price}
      await page.goto('/checkout')
      await button('Create payment').click()
      await page.getByRole('heading',{name:'Order placed'}).waitFor()
      console.log('Local automatic confirmation passed')
    }
    responses['/cart/coupons/preview']={valid:true,discount:price}
    const freeOrder={...order,order_id:'ord_free',total:{amount:0,currency:price.currency}}
    responses['/orders/checkout']={order:freeOrder}
    responses['/orders/ord_free']=freeOrder
    await page.evaluate(()=>sessionStorage.setItem('user_app_cart_coupon_code','QAFREE'))
    await page.goto('/checkout')
    await page.getByText('No payment required.').waitFor()
    assert.equal(await button('Create payment').count(),0)
    if (process.env.QA_FREE_SCREENSHOT==='1') {
      await page.locator('main aside').screenshot({path:__dirname+'/../.qa-local/screenshots/checkout-fully-covered.png'})
    }
    await button('Place order').click()
    await page.getByText(/No payment was taken/).waitFor()
    assert.equal(checkout.coupon_code,'QAFREE')
    console.log('Covered checkout without payment intent passed')
    await page.goto('/checkout/failure?order_id=ord_qa&payment_id=pay_qa')
    await page.getByRole('heading',{name:'Payment failed'}).waitFor()
    await page.goto('/account/orders')
    await page.locator('a[href="/account/orders/ord_qa"]').first().click()
    await button('Cancel order').click()
    const dialog = page.getByRole('dialog')
    await dialog.locator('[name=reason]').fill('Local QA cancellation')
    await dialog.getByRole('button',{name:'Cancel order',exact:true}).click()
    await page.getByText('cancelled',{exact:true}).first().waitFor()
    assert.equal(order.status,'cancelled')
    console.log('Mock failure screen, history and cancellation passed')
  } finally { await browser.close() }
}
run().catch(error => { console.error(error); process.exitCode=1 })
