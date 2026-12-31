import { chromium } from 'playwright'
import fs from 'node:fs'
import http from 'node:http'
import path from 'node:path'
import assert from 'node:assert/strict'
const root=path.resolve('dist')
fs.mkdirSync('test-results',{recursive:true})
let value='before', deleted=false, calls=[]
const server=http.createServer(async(req,res)=>{
 const url=new URL(req.url,'http://localhost')
 const json=x=>{res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify(x))}
 if(url.pathname==='/databases/sqlite/session') return json({site:'blog',name:'example',csrf:'fixture',canWrite:true,language:'vi'})
 if(url.pathname==='/databases/sqlite/api'){
   let body='';for await(const chunk of req)body+=chunk
   const p=new URLSearchParams(body),args=JSON.parse(p.get('params'));assert.equal(p.get('csrf'),'fixture');assert.equal(p.get('site'),'blog');calls.push(p.get('command'))
   if(p.get('command')==='ListTables')return json({tables:['items','a_very_long_table_name_for_responsive_layout']})
   if(p.get('command')==='GetTable')return json({rows:deleted?[]:[{key:'row-token',values:{id:{kind:'integer',text:'9007199254740993',editable:false},value:{kind:'text',text:value,editable:true}}}],tableInfo:{columns:[{name:'id',dataType:'INTEGER',pk:1},{name:'value',dataType:'TEXT',pk:0}],count:deleted?0:1},hasMore:false})
   if(p.get('command')==='UpdateRow'){assert.equal(args.key,'row-token');value=args.changes[0].text;return json({status:'ok'})}
   if(p.get('command')==='DeleteRows'){assert.deepEqual(args.keys,['row-token']);deleted=true;return json({rowsAffected:1})}
 }
 const file=url.pathname.startsWith('/static/sqliteadmin/assets/')?path.join(root,'assets',path.basename(url.pathname)):path.join(root,'index.html')
 res.writeHead(200,{'Content-Type':file.endsWith('.js')?'text/javascript':file.endsWith('.css')?'text/css':'text/html'});res.end(fs.readFileSync(file))
})
;(async()=>{
 await new Promise(r=>server.listen(0,'127.0.0.1',r))
 const origin='http://127.0.0.1:'+server.address().port
 const browser=await chromium.launch({headless:true,args:['--no-sandbox']})
 try{
 const page=await browser.newPage({viewport:{width:390,height:844}})
 let failures=[],external=[]
 page.on('pageerror',e=>failures.push(String(e)))
 page.on('request',r=>{if(!r.url().startsWith(origin))external.push(r.url())})
 await page.goto(origin+'/databases/sqlite/manage?site=blog&name=example')
 await page.getByText('before',{exact:true}).waitFor()
 assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true,'mobile viewport must not overflow')
 await page.screenshot({path:'test-results/mobile.png'})
 await page.getByRole('button',{name:'Sửa value',exact:true}).click()
 await page.getByRole('textbox',{name:'Giá trị'}).fill('after')
 await page.getByRole('button',{name:'Lưu',exact:true}).click()
 await page.getByText('after',{exact:true}).waitFor()
 await page.getByRole('checkbox',{name:'Chọn bản ghi 1'}).check()
 await page.getByRole('button',{name:'Xóa đã chọn (1)'}).click()
 await page.getByRole('alert').getByRole('button',{name:'Xóa đã chọn'}).click()
 await page.getByText('Không có bản ghi phù hợp').waitFor()
 deleted=false
 await page.setViewportSize({width:1280,height:800})
 await page.reload()
 await page.getByText('after',{exact:true}).waitFor()
 assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true,'desktop viewport must not overflow')
 await page.screenshot({path:'test-results/desktop.png'})
 assert.deepEqual(failures,[])
 assert.deepEqual(external,[])
 assert.ok(calls.includes('UpdateRow')&&calls.includes('DeleteRows'))
 console.log('PASS: 390px/1280px layout, typed edit, confirmed deletion, no external requests, no JS errors (mocked Panel API)')
 } finally {await browser.close();server.close()}
})().catch(e=>{console.error(e);server.close();process.exitCode=1})
