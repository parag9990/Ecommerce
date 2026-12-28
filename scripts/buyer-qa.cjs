// Local disposable signup and verification through Mailpit. Requires Playwright.
const { chromium } = require('playwright')
const { randomUUID } = require('node:crypto')
const assert = require('node:assert/strict')

const mailCode = require('./mailpit-qa.cjs')

async function run(ready) {
  const browser = await chromium.launch({channel:'chrome'})
  try {
    const p = await browser.newPage({baseURL:'http://localhost:3000'})
    const checkout = process.env.QA_PERSIST === '1'
    if (checkout) assert.ok(!process.env.QA_SHOPPING_ONLY && /^QA[0-9]+$/.test(process.env.QA_PRODUCT))
    const demo = process.env.QA_SHOPPING_ONLY && require('node:fs').readFileSync(__dirname + '/../packages/user/README.md','utf8')
    const email = demo ? demo.match(/[a-z.]+\.local@example.com/)[0] : 'qa-' + randomUUID() + '@example.com'
    const password = 'Aa1!' + randomUUID()
    const fill = (key, value) => p.locator('input[name="' + key + '"]').fill(value)
    const submit = () => p.locator('main form button[type=submit]').click()
    p.on('response', async r => {
      const url = new URL(r.url())
      if (url.pathname.startsWith('/api/v1/me/addresses/') && r.status()>=400) {
        const body=await r.json().catch(()=>({}))
        const error=body.error ?? body
        console.log('Address error',r.request().method(),error.code,error.message)
      }
      if (url.pathname.startsWith('/api/')) console.log(r.status(), url.pathname)
    })
    let changed
    if (demo) {
      await p.goto('/login')
      changed = demo.split('password **\x60')[1].split('\x60')[0]
    } else {
      await p.goto('/signup')
      await fill('full_name','Local QA')
      await fill('email',email)
      await fill('password',password)
      await fill('confirmPassword',password)
      await p.locator('[name=acceptTerms]').check()
      await submit()
      await p.waitForURL('**/auth/otp?*')
      const first = await mailCode(email)
      await fill('otp',first.code)
      await submit()
      await p.waitForURL('**/login?verified=1')
      console.log('Verified signup')
      if (checkout) {
        changed = password
      } else {
      await p.goto('/forgot-password')
      await fill('identifier',email)
      await submit()
      await p.waitForURL('**/reset-password?*')
      const reset = await mailCode(email, first.id)
      changed = 'Bb2!' + randomUUID()
      await fill('otp',reset.code)
      await fill('new_password',changed)
      await fill('confirmPassword',changed)
      await submit()
      await p.waitForURL('**/login?passwordReset=1')
      console.log('Verified reset')
      }
    }
    await fill('identifier',email)
    await fill('password',changed)
    await submit()
    await p.waitForURL('http://localhost:3000/')
    for (const route of process.env.QA_CHECKOUT_ONLY ? ['/account/addresses'] : demo ? ['/cart','/wishlist'] : ['/account/profile','/account/addresses','/account/orders','/account/notifications','/wishlist','/cart','/checkout']) {
      await p.goto(route)
      await p.waitForLoadState('networkidle')
      assert.equal(new URL(p.url()).pathname, route)
      console.log(route)
      if (demo) assert.match(await p.locator('main').innerText(), /is empty/i)
      if (route === '/account/profile') {
        await fill('full_name','Local QA Buyer')
        await submit()
        await p.getByText('Profile saved.').waitFor()
      }
      if (route === '/account/addresses') {
        await p.getByRole('button',{name:'Add address'}).first().click()
        for (const [key,value] of Object.entries({name:'Local QA',phone:'9876543210',line1:'42 Test Street',city:'Mumbai',state:'Maharashtra',country:'India',postal_code:'400001'})) await fill(key,value)
        await submit()
        await p.getByText('Address added.').waitFor()
        if (process.env.QA_RAPID_ADDRESS) {
          assert.ok(!demo)
          for (let i=0;i<10;i++) {
            await p.getByRole('button',{name:'Edit address for Local QA'}).click()
            const street=(43+i)+' Test Street'
            await fill('line1',street)
            const [res]=await Promise.all([
              p.waitForResponse(r=>r.request().method()==='PATCH' && r.url().includes('/me/addresses/')),
              submit()
            ])
            assert.equal(res.status(),200)
            await p.getByText(street,{exact:false}).first().waitFor()
          }
          await p.reload()
          await p.getByText('52 Test Street',{exact:false}).first().waitFor()
          console.log('Ten rapid edits and reloaded address verified')
          return
        }
        if (process.env.QA_CHECKOUT_ONLY) continue
        await p.getByRole('button',{name:'Edit address for Local QA'}).click()
        await fill('line1','43 Test Street')
        await submit()
        await p.getByText('Address saved.').waitFor()
        await p.getByRole('button',{name:'Add address'}).first().click()
        for (const [key,value] of Object.entries({name:'Temporary QA',phone:'9876543210',line1:'44 Test Street',city:'Mumbai',state:'Maharashtra',country:'India',postal_code:'400002'})) await fill(key,value)
        await submit()
        await p.getByRole('button',{name:'Delete address for Temporary QA'}).click()
        await p.getByRole('button',{name:'Delete',exact:true}).click()
        await p.getByText('Address deleted.').waitFor()
      }
      if (route === '/account/notifications') {
        await p.locator('input[name=push_enabled]').click()
        await submit()
        await p.getByText('Notification preferences saved.').waitFor()
      }
    }
    const key = process.env.QA_PRODUCT
    const click = async name => {
      console.log('Click',name)
      await p.getByRole('button',{name,exact:true}).first().click()
      await p.waitForLoadState('networkidle')
    }
    if (key) {
      const search = p.locator('input[type=search]:visible')
      await search.fill(key)
      await search.press('Enter')
      console.log('Sort and filter')
      await p.locator('section[aria-label="Search results"] select').selectOption('price_asc')
      await p.waitForURL(/price_asc/)
      await p.waitForLoadState('networkidle')
      await p.getByLabel('In stock only').click()
      await p.locator('input[type=checkbox]:checked').and(p.getByLabel('In stock only')).waitFor()
      await p.waitForLoadState('networkidle')
      await p.locator('main').getByText(key,{exact:true}).first().click()
      await p.waitForURL('**/products/*')
      await click('Add to wishlist')
      await p.getByRole('button',{name:'Remove from wishlist'}).first().waitFor()
      await click('Add to cart')
      await p.getByText('View cart',{exact:true}).first().waitFor()
      await p.goto('/wishlist')
      await p.getByText(key,{exact:true}).first().waitFor()
      await p.getByRole('button',{name:'Remove ' + key + ' from wishlist',exact:true}).first().click()
      await p.getByText('Your wishlist is empty').waitFor()
      await p.goto('/cart')
      await p.waitForLoadState('networkidle')
      console.log('Cart controls',await p.locator('main button').allTextContents())
      await click('Increase quantity')
      await p.locator('output[aria-label=Quantity]').filter({hasText:/^2$/}).waitFor()
      await click('Decrease quantity')
      await p.locator('output[aria-label=Quantity]').filter({hasText:/^1$/}).waitFor()
      if (await p.locator('[name=coupon_code]').count()) {
        await click('Apply')
        await p.getByText('Enter a coupon code.').waitFor()
        if (process.env.QA_COUPON) {
          await fill('coupon_code',process.env.QA_COUPON)
          const preview = p.waitForResponse(r => new URL(r.url()).pathname === '/api/v1/cart/coupons/preview' && r.request().method() === 'POST')
          await click('Apply')
          const response = await preview
          assert.equal(response.status(), 200)
          const body = await response.json()
          const result = body.data ?? body
          if (process.env.QA_DRAFT_COUPON || process.env.QA_SPENT_COUPON) {
            console.log('Rejected coupon preview',result.valid,result.reason)
            if (process.env.QA_SPENT_COUPON) assert.match(result.reason,/usage_limit_reached/i)
            assert.equal(result.valid, false)
            await p.getByText(result.reason ?? 'This coupon is not applicable.',{exact:true}).waitFor()
          } else await p.getByText(/Coupon applied/).waitFor()
        }
      }
      await p.goto('/checkout')
      await p.waitForLoadState('networkidle')
      if (checkout) {
        const free=process.env.QA_FREE==='1'
        await p.getByText(free?'No payment required.':'Local mock payment (no charge)').waitFor()
        if (ready) return await ready(p)
        const response = p.waitForResponse(r => new URL(r.url()).pathname === '/api/v1/orders/checkout')
        await click(free?'Place order':'Create payment')
        const result = await response
        const payload = await result.json()
        if (!result.ok()) throw Error('Checkout '+result.status()+' '+payload.error?.code+' '+payload.error?.message)
        if (free) {
          const data=payload.data ?? payload
          assert.equal(data.order.total.amount,0)
          assert.equal(data.order.status,'paid')
          assert.ok(!data.payment_intent)
        }
        const id = (payload.data ?? payload).order.order_id
        assert.match(id,/^[a-zA-Z0-9_-]+$/)
        console.log('Order',id)
        await p.getByRole('heading',{name:'Order placed'}).waitFor()
        console.log('Automatic payment confirmation')
        for (let attempt=0; attempt<8; attempt++) {
          await p.goto('/account/orders/'+id)
          await p.waitForLoadState('networkidle')
          if (await p.getByText(/Payment: paid/i).count()) break
          await p.waitForTimeout(1500)
        }
        await p.getByText(/Payment: paid/i).waitFor({timeout:3000})
        await p.goto('/account/orders')
        await p.locator('a[href="/account/orders/'+id+'"]').first().waitFor()
        console.log('Paid order in history')
        if (process.env.QA_CANCEL==='1') {
          await p.locator('a[href="/account/orders/'+id+'"]').first().click()
          await click('Cancel order')
          const dialog=p.getByRole('dialog')
          await dialog.locator('[name=reason]').fill('Local QA cancellation')
          const cancel=p.waitForResponse(r=>r.url().endsWith('/cancel'))
          await dialog.getByRole('button',{name:'Cancel order',exact:true}).click()
          assert.ok((await cancel).ok())
          await p.reload()
          await p.getByText('cancelled',{exact:true}).first().waitFor()
          console.log('Cancellation persisted',id)
        }
        return
      }
      await p.goto('/cart')
      const row = p.locator('article').filter({has:p.getByRole('heading',{name:key,exact:true})})
      await row.getByRole('button',{name:'Remove',exact:true}).click()
      await p.getByText('Your cart is empty').waitFor()
    }
    await p.locator('header button[aria-expanded]:visible').last().click()
    const logout = p.waitForResponse(r => new URL(r.url()).pathname === '/api/v1/auth/logout')
    await click('Logout')
    assert.equal((await logout).status(),200)
    await p.goto('/account/profile')
    await p.waitForURL('**/login**')
  } finally {
    await browser.close()
  }
}
module.exports = run
if (require.main === module) run().catch(e => { console.error(e.name, e.message.split('\n')[0].split('?')[0]); process.exitCode = 1 })
