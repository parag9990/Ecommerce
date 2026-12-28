// Hold the HTTP acknowledgement only after CMS has committed.
const http = require('node:http')
const fs = require('node:fs')
http.createServer(async (req,res)=>{
  const json = obj => {res.setHeader('content-type','application/json');res.end(JSON.stringify(obj))}
  if(req.url.includes('/carts/')) return json({cart_id:'cart_1',user_id:'user_1',items:[{product_id:'prod_1',variant_id:'var_1',quantity:1}],totals:{currency:'INR'}})
  if(req.url.endsWith('/products/batch')) return json({products:[{product_id:'prod_1',seller_id:'seller_1',title:'Shirt',status:'published',images:[{url:'https://cdn.test/shirt.jpg',is_primary:true}],variants:[{variant_id:'var_1',sku:'SKU-1',status:'active',available_quantity:4,price:{amount:299,currency:'INR'}}]}]})
  if(req.url.includes('/inventory/')) return json({reservation_id:'res_'+Date.now(),expires_at:new Date(Date.now()+600000)})
  if(!req.url.startsWith('/internal/v1/cms/coupons/')) return res.writeHead(404).end()
  try {
    const reply=await fetch('http://cms:8087'+req.url,{method:'POST',headers:{'content-type':'application/json'},body:req,duplex:'half'})
    const data=await reply.text()
    const gate='/tmp/'+req.url.split('/').pop()
    if(reply.ok && fs.existsSync(gate)){
      fs.renameSync(gate,gate+'.held')
      return
    }
    res.writeHead(reply.status,{'content-type':'application/json'}).end(data)
  } catch {res.writeHead(503).end()}
}).listen(8000)
