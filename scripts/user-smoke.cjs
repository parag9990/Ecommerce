// Run with Node and playwright on NODE_PATH against scripts/mode.py user.
const { chromium } = require('playwright')
const assert = require('node:assert/strict')
const path = require('node:path')

async function run() {
  const browser = await chromium.launch({ channel: 'chrome' })
  try {
    const page = await browser.newPage({ baseURL: 'http://localhost:3000' })
    page.setDefaultTimeout(12000)
    const problems = []
    page.on('pageerror', err => problems.push(err.name))
    page.on('console', msg => {
      if (msg.type() === 'error') problems.push('console error')
    })
    page.on('requestfailed', req => {
      if (!req.failure()?.errorText.includes('ABORTED')) problems.push(new URL(req.url()).pathname)
    })
    page.on('response', res => {
      if (res.status() >= 400) problems.push(res.status() + ' ' + new URL(res.url()).pathname)
    })
    for (const width of [1366, 390]) {
      await page.setViewportSize({width, height: 844})
      for (const route of ['/', '/categories', '/deals', '/search', '/signup', '/login', '/forgot-password']) {
        const res = await page.goto(route)
        assert.equal(res.status(), 200)
        await page.locator('main').waitFor()
        await page.waitForLoadState('networkidle')
        assert.ok((await page.locator('main').innerText()).trim())
        if (process.env.QA_DIR) await page.screenshot({path:path.join(process.env.QA_DIR, width + '-' + (route.slice(1)||'home') + '.png')})
        if (await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)) problems.push(width + route + ' overflow')
        console.log(width, route, 'rendered')
        if (['/signup','/login','/forgot-password'].includes(route)) {
          await page.locator('main form button[type=submit]').click()
          await page.getByText(/email.*required/i).first().waitFor()
          console.log('required email validation visible')
        }
      }
    }
    assert.deepEqual(problems, [])
  } finally {
    await browser.close()
  }
}
run().catch(error => {console.error(error); process.exitCode = 1})
