const { chromium } = require('playwright');
const assert = require('node:assert/strict');
(async () => {
  const browser = await chromium.launch({channel:'chrome', timeout:20000, args:['--disable-background-networking']});
  try {
    console.log(browser.version());
    const page = await browser.newPage();
    page.setDefaultTimeout(10000);
    page.on('response', r => console.log(r.status(), new URL(r.url()).pathname));
    page.on('pageerror', e => console.log(e.name));
    await page.route('**/*', route => ['localhost','127.0.0.1'].includes(new URL(route.request().url()).hostname) ? route.continue() : route.abort());
    for (const width of [1366,390]) {
      await page.setViewportSize({width,height:844});
      if(width === 1366) await page.goto('http://localhost:3000/');
      else await page.reload();
      await page.getByText('QA2026122301',{exact:true}).first().waitFor();
      await page.waitForFunction(() => Array.from(document.images).some(i=>i.src.endsWith('/indigo.svg') && i.naturalWidth>0));
      const body = await page.locator('body').innerText();
      assert.match(body,/799/);
      assert.match(body,/Read-only catalog preview/);
      assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
      await page.screenshot({path:'.qa-local/catalog-'+width+'.png'});
      console.log(width,'rendered with image and price');
    }
  } finally { await browser.close(); }
})().catch(e=>{console.error(e.message);process.exitCode=1});
