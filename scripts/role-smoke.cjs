// Run with Playwright and a local demo role: seller, analytics or admin.
const { chromium } = require('playwright')
const { readFileSync } = require('node:fs')
const assert = require('node:assert/strict')
const roles = {
  seller:[3001,'/seller','products orders offers analytics team audit products/new'],
  analytics:[3002,'','live journey funnels heatmaps cohorts reports privacy'],
  admin:[3003,'/admin','users sellers orders payments payments/refunds sessions search settings audit-logs']
}
async function run(role) {
  const [port, base, routes] = roles[role]
  const docs = readFileSync(__dirname + '/../packages/' + role + '/README.md','utf8')
  const browser = await chromium.launch({channel:'chrome'})
  try {
    const page = await browser.newPage({baseURL:'http://localhost:' + port})
    const issues = []
    page.on('response', r => {
      if (r.url().includes('/auth/login') || r.status() >= 400) console.log(r.status(),new URL(r.url()).pathname.replace(/sessions\/[^/]+\/journey/, 'sessions/[redacted]/journey'))
      if (r.status() >= 400) issues.push([r.status(),new URL(r.url()).pathname.replace(/sessions\/[^/]+\/journey/, 'sessions/[redacted]/journey')])
    })
    page.on('response', async r => {
      if ([409,400,403,502,503].includes(r.status())) {
        const body = await r.json().catch(() => ({}))
        console.log(body.error?.code ?? body.code,body.error?.message || body.message)
      }
    })
    page.on('pageerror',e => issues.push(e.name))
    await page.goto('/login')
    await page.locator('form input:visible').first().fill(docs.match(/[a-z.]+\.local@example.com/)[0])
    await page.locator('input[type=password]').fill(docs.split('password **\x60')[1].split('\x60')[0])
    if (role==='admin' && process.env.QA_REFUND) {
      const email=await page.locator('form input:visible').first().inputValue()
      const before=await (await fetch('http://localhost:8025/api/v1/search?query=to:'+encodeURIComponent(email))).json()
      await page.getByRole('button',{name:'Email a code for sensitive actions'}).click()
      await page.locator('input[name=otp]').waitFor({timeout:12000})
      const {code}=await require('./mailpit-qa.cjs')(email,before.messages.map(m=>m.ID))
      await page.locator('input[name=otp]').fill(code)
    }
    await page.locator('form button[type=submit]').click()
    await page.waitForURL(url => !url.pathname.includes('login'),{timeout:25000})
    for (const route of process.env.QA_ROUTE ? [process.env.QA_ROUTE] : process.env.QA_NEW ? ['products/new'] : process.env.QA_DRAFT ? ['products'] : ['',...routes.split(' ')]) {
      const target = base + (route ? '/' + route : '') || '/'
      await page.goto(target)
      await page.waitForLoadState('networkidle')
      const actual = new URL(page.url()).pathname
      const heading = await page.locator('h1').first().textContent({timeout:2500}).catch(()=>null)
      console.log(target,actual,heading)
      if (role==='admin' && route==='payments' && process.env.QA_PARTIAL_FORM) {
        const payment='pay_3f82e03d6f7996ceaff849c37df656f7'
        const row=page.locator('tr').filter({hasText:payment})
        await row.getByRole('button').filter({hasText:payment}).first().click()
        const amount=page.getByLabel(/Refund amount/)
        await amount.fill('3.00')
        await page.getByLabel(/Reason for refund/).fill('Local QA amount control test')
        const submit=page.getByRole('button',{name:'Submit refund request'})
        assert.equal(await submit.isEnabled(),false)
        let body
        await page.route('**/payments/*/refund',async r=>{
          body=r.request().postDataJSON()
          await r.fulfill({status:201,json:{payment_id:payment,status:'requested'}})
        })
        await amount.fill('1.25')
        await submit.click()
        await page.getByText('Refund request submitted.').waitFor()
        assert.deepEqual(body.amount,{amount:125,currency:'INR'})
        assert.equal(body.payment_id,payment)
        assert.ok(body.idempotency_key)
        console.log('Partial form rejected excess and submitted 125 to isolated fixture')
      }
      if (role==='admin' && route==='payments' && process.env.QA_PAYMENT_STATUS) {
        const row=page.locator('tr').filter({hasText:process.env.QA_PAYMENT})
        await row.waitFor({timeout:15000})
        const status=process.env.QA_PAYMENT_STATUS
        assert.ok((await row.innerText()).toLowerCase().replaceAll(' ','_').includes(status))
        console.log('Verified payment',status)
      }
      if (role==='admin' && route==='payments/refunds' && process.env.QA_REFUND) {
        const id=process.env.QA_REFUND
        const reject=id==='rfnd_3d564d54db3ac1ac848e444e8f30e2ab'
        const partial = process.env.QA_PAYMENT === 'pay_6a94f2be36a21b8c6045b06c6a111981'
        if (partial) assert.match(id,/^rfnd_[a-f0-9]{32}$/)
        if (!partial && !reject) assert.equal(id,'rfnd_edb08620d5bac88ec16e2a526c47b089')
        await page.locator('select').filter({has:page.locator('option[value=requested]')}).selectOption('requested')
        await page.waitForLoadState('networkidle')
        const row=page.locator('tr').filter({hasText:id})
        await row.waitFor({timeout:12000})
        assert.ok((await row.textContent()).includes('qa_local_finance_maker'))
        if (partial) assert.ok((await row.textContent()).includes(process.env.QA_PAYMENT))
        await row.getByRole('button',{name:'Review'}).click({timeout:6000})
        const approve=page.getByRole('button',{name:reject?'Reject refund':'Approve refund',exact:true})
        await approve.first().click()
        await page.locator('textarea:visible').first().fill(reject?'Delivered QA order, no adjustment requested.':partial?'Verified partial refund on local disposable QA capture.':'Verified local disposable cancelled order and net payment.')
        const done=page.waitForResponse(r=>r.url().endsWith('/'+id+'/review'))
        await approve.last().click()
        const res=await done
        console.log(reject?'Rejection':'Approval',res.status())
        assert.ok(res.ok())
      }
      if (role === 'seller' && route === 'team') {
        await page.getByText('staff_local_seller_owner',{exact:true}).first().waitFor({timeout:12000})
        await page.getByRole('button',{name:'Invite staff',exact:true}).first().click()
        await page.getByRole('button',{name:'Send invite',exact:true}).click()
        await page.getByText('Enter a valid email address.',{exact:true}).waitFor()
        console.log('Empty invitation rejected')
      }
      if (role === 'admin' && route === 'settings') {
        for (const name of ['Search Synonyms','Feature Flags','Maintenance','Commission']) {
          const tab = page.getByRole('button',{name,exact:true})
          await tab.click()
          assert.match(await tab.getAttribute('class'),/bg-slate-950/)
        }
        console.log('Settings tabs switched')
      }
      if (role === 'analytics' && route === 'reports' && process.env.QA_EXPORT) {
        const download = page.waitForEvent('download',{timeout:15000})
        await page.getByRole('button',{name:'Download CSV'}).click()
        const csv = await download
        assert.match(csv.suggestedFilename(),/\.csv$/i)
        assert.ok(readFileSync(await csv.path()).length > 0)
        console.log('Nonempty CSV download')
      }
      if (role === 'seller' && route === 'offers/coupons/new' && process.env.QA_COUPON) {
        const code = process.env.QA_COUPON
        assert.match(code,/^QA[0-9]+$/)
        await page.locator('[name=code]').fill(code)
        await page.locator('[name=usage_limit]').fill('1')
        await page.locator('[name=ends_at]').fill(new Date(Date.now()+86400000).toISOString().slice(0,16))
        await page.getByRole('button',{name:'Save coupon'}).click()
        await page.getByText(code,{exact:true}).first().waitFor({timeout:12000})
        console.log('Coupon created')
      }
      if (route === 'orders' && process.env.QA_ORDER) {
        const id = process.env.QA_ORDER
        assert.match(id,/^[a-zA-Z0-9_-]+$/)
        const row = page.locator('tr').filter({hasText:id})
        await row.waitFor({timeout:8000})
        if (!process.env.QA_FULFILL) assert.match(await row.innerText(),/\bpaid\b/i)
        await row.locator('a[href="'+base+'/orders/'+id+'"]').first().click()
        await page.waitForLoadState('networkidle')
        assert.equal(new URL(page.url()).pathname,base+'/orders/'+id)
        await page.getByText(id,{exact:false}).first().waitFor({timeout:12000}).catch(async e => {console.log(await page.locator('h1,h2,h3').allTextContents(),issues); throw e})
        console.log('Order and detail verified',id)
        if (role==='seller' && process.env.QA_FULFILL) {
          assert.equal(id,'ord_1c166fea3aabcd6881069c2a9fe48258')
          console.log('Targets',await page.locator('select[name=status] option').allTextContents())
          for (const status of ['packed','shipped','delivered']) {
            const select=page.locator('select[name=status]')
            if (!await select.locator('option[value='+status+']').count()) continue
            await select.selectOption(status)
            await page.locator('[name=carrier]').fill('Local QA')
            await page.locator('[name=tracking_number]').fill('QA1797848524240')
            const done=page.waitForResponse(r=>r.url().endsWith('/fulfillment'))
            await page.getByRole('button',{name:'Update shipment'}).click()
            const res=await done
            console.log(status,res.status())
            assert.ok(res.ok())
            await page.reload()
            await page.getByText(id,{exact:false}).first().waitFor()
            await page.waitForLoadState('networkidle')
          }
          await page.getByText(/^delivered$/i).first().waitFor({timeout:6000})
        }
        if(role==='admin' && process.env.QA_REVIEW){
          assert.equal(id,'ord_dddd836f3800ea0e870724c32d7a532a')
          const actions=['Mark reviewing','Escalate','Resolve review']
          const start=actions.indexOf(process.env.QA_REVIEW)
          for (const name of actions.slice(Math.max(start,0))) {
          const button=page.getByRole('button',{name,exact:true})
          await button.first().click()
          await page.getByPlaceholder('Add the operational reason for the audit trail').fill('Local QA review for disposable order')
          const done=page.waitForResponse(r=>r.url().endsWith('/review'))
          await button.last().click()
          const res=await done
          console.log(name,res.status())
          assert.ok(res.ok())
          const payload=await res.json()
          assert.equal((payload.data ?? payload).review_task.status,name==='Resolve review'?'approved':'open')
          await page.reload()
          await page.getByText(id,{exact:false}).first().waitFor()
          await page.waitForLoadState('networkidle')
          }
        }
      }
      if (role === 'analytics' && route === 'journey' && process.env.QA_SESSION) {
        const input = page.locator('#journey-session-id')
        await input.fill(process.env.QA_SESSION)
        await input.press('Enter')
        await page.getByText(process.env.QA_PATH,{exact:true}).first().waitFor()
        console.log('Requested page view found in session journey')
      }
      if (role === 'seller' && route === 'products' && process.env.QA_PRODUCT) {
        const row = page.locator('tr').filter({hasText:process.env.QA_PRODUCT})
        await row.getByText('published',{exact:true}).waitFor()
        console.log('Listing published')
      }
      if (!heading || actual !== target) issues.push(target)
    }
    if (role === 'seller' && process.argv.includes('--publish')) {
      const key = process.env.QA_DRAFT || 'QA' + Date.now()
      if (!process.env.QA_DRAFT) {
        console.log(key)
        for (const [field,value] of Object.entries({title:key,brand:'Local QA',description:'Disposable test shirt','variants.0.sku':key,'variants.0.price.amount':'299','variants.0.stock_quantity':'5'})) {
          await page.locator('form [name="' + field + '"]').fill(value)
      }
      await page.locator('form select').first().selectOption({index:1})
      await page.getByPlaceholder('https://cdn.example.com/product.jpg').fill('http://localhost:8025/favicon.ico')
      await page.getByText('Add URL',{exact:true}).click()
      await page.getByText('Save draft',{exact:true}).click()
      await page.waitForURL('**/seller/products')
      }
      await page.locator('tr').filter({hasText:key}).getByText('Edit').click()
      await page.waitForURL('**/edit')
      await page.getByRole('button',{name:'Publish',exact:true}).click()
      await page.getByText('published',{exact:true}).first().waitFor()
      await page.waitForLoadState('networkidle')
    }
    assert.deepEqual(issues,[])
  } finally { await browser.close() }
}
run(process.argv[2]).catch(e => { console.error(e.message.split('Call log')[0]); process.exitCode=1 })
