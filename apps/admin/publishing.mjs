import {storm} from './storm.mjs'
import {instantGames} from './instant.mjs'
import assert from 'node:assert/strict'

import net from 'node:net'
import {chromium} from 'playwright-core'

// Expose both game ports only inside the disposable browser network namespace.
const tunnels=[]
for(const [port,target] of [[18089,8080],[18090,8081]]){
  const proxy=net.createServer(client=>{
    const api=net.connect(target,process.env.TEST_API||'api')
    client.on('error',()=>api.destroy())
    api.on('error',()=>client.destroy())
    client.pipe(api).pipe(client)
  })
  await new Promise(resolve=>proxy.listen(port,'127.0.0.1',resolve))
  tunnels.push(proxy)
}

const browser=await chromium.launch({executablePath:process.env.CHROME||'/usr/bin/chromium',args:['--disable-dev-shm-usage','--host-resolver-rules=MAP *.localhost 127.0.0.1']})

const admin='http://127.0.0.1:18091'
const lobby='http://127.0.0.1:18089/'
const button=(p,name)=>p.getByRole('button',{name,exact:true})
const click=(p,name)=>button(p,name).click()
try{
 const page=await browser.newPage()
 page.setDefaultTimeout(13000)
 await page.goto(admin)
 await page.selectOption('select','owner')
 await page.locator('form button').click()
 await click(page,'Games')
 await click(page,'+ New game')
 await page.getByLabel('Game name').fill('Aurora')
 await page.getByLabel('Game ID').fill('aurora')
 await click(page,'Continue to upload →')
 await click(page,'Use Prism sample')
 await click(page,'Upload and validate')
 await page.getByText('95.00%',{exact:true}).first().waitFor()
 const data=()=>page.evaluate(async()=> (await fetch('/api/panel')).json())
 const pkg=(await data()).packages.find(p=>p.game==='aurora')
 assert.equal(pkg.status,'verified')
 const action=(path,body)=>page.evaluate(async([path,body])=>(await fetch('/api/panel/actions/'+path,{method:'POST',body:JSON.stringify(body)})).status,[path,body])
 assert.equal(await action('approve',{digest:pkg.digest}),409)
 await click(page,'Approve in sandbox')
 await click(page,'Create preview link')
 const opened=page.context().waitForEvent('page')
 await page.getByText('Open preview ↗').click()
 const preview=await opened
 async function play(p){
   p.setDefaultTimeout(10000)
   const frame=p.frameLocator('iframe')
   await frame.getByText('Choose your stake').waitFor()
   assert.equal(await frame.locator('body').evaluate(()=>new URL(location.href).searchParams.has('sessionID')),false)
   await click(frame,'Reveal')
   await frame.getByText(/^Round #/).waitFor()
   await frame.locator('#play:enabled').waitFor()
 }
 await play(preview)
 await preview.close()
 const publicPage=await browser.newPage()
 publicPage.setDefaultTimeout(12000)
 await publicPage.goto(lobby)
 const card=publicPage.getByRole('article',{name:'Aurora'})
 assert.equal(await card.count(),0)
 const policy={game:'aurora',digest:pkg.digest,currency:'USD',countries:['CA'],min:1000000,max:10000000}
 assert.equal(await action('publish',{...policy,operators:['local','missing']}),409)
 assert.equal((await data()).assignments.some(a=>a.game==='aurora'),false)
 console.log('PASS ZIP upload, verified report, explicit owner approval, isolated playable preview, atomic publication failure')
 await click(page,'Choose operators →')
 await page.getByRole('checkbox',{name:/local/}).check()
 await click(page,'Publish game')
 await page.getByText('Game published').waitFor()
 await publicPage.reload()
 await click(card,'Play with simulator')
 await play(publicPage)
 await click(publicPage,'Lobby')
 await publicPage.waitForURL(lobby)
 assert.equal(await publicPage.locator('iframe').count(),0)
 await publicPage.goto('http://127.0.0.1:18090/r/'+pkg.digest+'/?lobby_url=https://untrusted.invalid')
 await publicPage.getByText(/Session unavailable/).waitFor()
 await click(publicPage,'Lobby')
 await publicPage.waitForURL(lobby)
 console.log('PASS lobby exit and untrusted return URL ignored')
 const base='http://127.0.0.1:18090/r/'+pkg.digest+'/'
 for(const file of ['index.json','pulse.csv','pulse.jsonl']){
   assert.equal((await page.request.get(base+file)).status(),404)
 }
 assert.equal(await action('pause',{game:'aurora',operator:'local'}),200)
 await publicPage.goto(lobby)
 assert.equal(await card.count(),0)
 console.log('PASS public lobby, framed wallet game, hidden math, immediate pause')
 await instantGames({page,browser,data,action})
 await storm({page,browser,data})
 for (const game of ['treat-bonanza','wanted-dead-or-a-mice','book-of-raw-tuna','jammin-cats','meowntal','crazy-cat-time']) {
   await click(page.locator('nav'),'Games')
   await click(page,'+ New game')
   await page.getByLabel('Game name').fill(game)
   await page.getByLabel('Game ID').fill(game)
   await page.getByLabel('Category').selectOption('Slots')
   await click(page,'Continue to upload →')
   await page.getByLabel('Game files').setInputFiles('/games/'+game+'.zip')
   await click(page,'Upload and validate')
   await page.getByText('100.00%',{exact:true}).first().waitFor()
   await click(page,'Approve in sandbox')
   await click(page,'Create preview link')
   const opened=page.context().waitForEvent('page')
   await page.getByText('Open preview ↗').click()
   const p=await opened
   p.setDefaultTimeout(12000)
   await p.setViewportSize({width:390,height:844})
   const f=p.frameLocator('iframe')
   if(game==='treat-bonanza') await f.locator('#start:enabled').click()
   await f.locator('#auto:enabled').waitFor()
   await click(p,'Settings')
   await click(p,'Sound')
   await f.locator('#sound[aria-pressed=true]').waitFor()
   await click(p,'Settings')
   let spins=0
   const play=r=>r.url().endsWith('/wallet/play')&&r.request().method()==='POST'
   p.on('response',r=>{if(play(r))spins++})
   await f.locator('#auto').click()
   const [first]=await Promise.all([p.waitForResponse(play),f.locator('#options button').first().click()])
   assert.equal(first.status(),200)
   await click(p,'Lobby')
   await p.waitForURL(lobby)
   await p.waitForTimeout(1000)
   assert.equal(spins,1)
   await p.close()
   await click(page,'Back to catalog')
   console.log('PASS '+game+' mobile exit during autoplay')
 }
}finally{
 await browser.close()
 tunnels.forEach(t=>t.close())
}
