const assert = require('node:assert/strict')
async function mailCode(email, excluded) {
  const base = 'http://localhost:8025/api/v1'
  for (let i = 0; i < 30; i++) {
    const data = await (await fetch(base + '/search?query=to:' + encodeURIComponent(email))).json()
    const msg = data.messages.find(m => !(Array.isArray(excluded) ? excluded.includes(m.ID) : m.ID === excluded) && m.To.some(t => t.Address === email))
    if (msg) {
      const body = await (await fetch(base + '/message/' + msg.ID)).json()
      const code = body.Text.match(/\b\d{6}\b/)?.[0]
      assert.ok(code, 'No six-digit code in disposable email')
      return { code, id:msg.ID }
    }
    await new Promise(resolve => setTimeout(resolve, 1000))
  }
  throw Error('Mailpit delivery timeout')
}

module.exports = mailCode
