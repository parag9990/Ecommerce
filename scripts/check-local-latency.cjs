// Bounded local regression check for the two storefront search endpoints.
const assert = require('node:assert/strict')
async function measure(path) {
  const times = []
  const errors = []
  for (let batch=0; batch<10; batch++) {
    await Promise.all(Array.from({length:3}, async (_,i) => {
      const start = performance.now()
      const query = ['QA', 'shirt', 'apparel'][(batch+i)%3]
      try {
        const response = await fetch('http://localhost:8080/api/v1/'+path+'?q='+query, {
          signal:AbortSignal.timeout(10000),redirect:'error'
        })
        await response.json()
        if (response.status !== 200) errors.push(response.status)
      } catch (e) { errors.push(e.name) }
      times.push(Math.round(performance.now()-start))
    }))
  }
  times.sort((a,b)=>a-b)
  console.log({path,count:times.length,p95ms:times[28],max:times[29],errors})
  return errors.length
}
async function run() {
  const failures = await measure('search') + await measure('search/autocomplete')
  assert.equal(failures,0)
}
run().catch(e => {console.error(e);process.exitCode=1})
