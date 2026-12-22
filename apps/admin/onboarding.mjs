import assert from 'node:assert/strict'
import {readFile,readdir} from 'node:fs/promises'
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
const btn=(page,name)=>page.getByRole('button',{name,exact:typeof name==='string'})
const label=(page,name)=>page.getByLabel(name,{exact:true})
const click=(page,name)=>btn(page,name).click()
const row=(page,name)=>page.locator('section > div.details').filter({hasText:name}).first()
const panel=page=>page.evaluate(async()=> (await fetch('/api/panel')).json())
async function login(user){
  const page=await browser.newPage()
  page.on('pageerror',err=>console.log('Page error',err.name))
  page.setDefaultTimeout(7500)
  await page.goto(admin)
  await page.selectOption('select',user)
  await page.locator('form button').click()
  await page.locator('.panel section, .panel .empty, main section').first().waitFor()
  return page
}
async function submit(page,target,button){
  const wait=page.waitForResponse(r=>r.url().includes('/api/panel/actions/'))
  await click(target,button)
  const result=await wait
  assert.ok(result.ok(),button+' returned '+result.status())
  return result.json()
}
async function open(page,operator,game,button,reference=false){
  const block=row(page,operator+' / '+game)
  const response=page.waitForResponse(r=>r.url().endsWith('/sandbox/ticket'))
  await click(block,button)
  assert.equal((await response).status(),200)
  if(button==='Self-check'){
    await page.getByText(/^Passed ·/).waitFor()
    return
  }
  const created=page.context().waitForEvent('page')
  await page.getByText(/Open game/).click()
  const gamePage=await created
  gamePage.setDefaultTimeout(8000)
  if(reference)return gamePage
  if(game==='prism')await gamePage.locator('#play:enabled').waitFor()
  else await gamePage.locator('#spin:enabled').waitFor()
  return gamePage
}
// Serve a test entry point and the exact installed Engine files from the game
// origin. Authentication and all wallet traffic go to the real sandbox.
async function referenceDemo(page){
  const files=['package.json','dist/index.js','dist/client.js','dist/helpers.js']
  const context=page.context()
  const serve=async route=>{
    const file=new URL(route.request().url()).pathname.slice('/reference/'.length)
    if(!files.includes(file))return route.abort()
    await route.fulfill({body:await readFile(new URL('./node_modules/stake-engine/'+file,import.meta.url)),contentType:file.endsWith('.json')?'application/json':'text/javascript'})
  }
  const boot=route=>route.fulfill({contentType:'text/javascript',body:`
    import {RGSClient} from '/reference/dist/index.js'
    const client=RGSClient({url:location.href,protocol:'http'})
    history.replaceState(null,'','/')
    try{
      await client.Authenticate()
      const {round}=await client.Play({mode:'PULSE',amount:1000000})
      const {event}=await client.Event('shown')
      await client.EndRound()
      document.body.textContent=round.active && event==='shown'?'Reference passed':'Unexpected reply'
    }catch{document.body.textContent='Reference failed'}
  `})
  await context.route('**/reference/**',serve)
  await context.route('**/game.js',boot)
  try{
    const game=await open(page,'partner','prism','Demo',true)
    await game.getByText('Reference passed').waitFor()
    await game.close()
    console.log('PASS stake-engine 0.1.32 demo: authenticate, play, event, end')
  }finally{
    await context.unroute('**/game.js',boot)
    await context.unroute('**/reference/**',serve)
  }
}
const balance=async p=>Number.parseFloat(await p.locator('#balance').innerText())
async function draw(p,stake){
  await p.selectOption('#stake',String(stake*1e6))
  const before=await balance(p)
  await click(p,'Reveal')
  await p.getByText(/^Round #/).waitFor()
  await p.locator('#play:enabled').waitFor()
  const win=Number((await p.locator('#result').innerText()).split('×')[1])*stake
  assert.equal(await balance(p),before-stake+win)
  return win
}
try{
  const owner=await login('admin')
  await label(owner,'Studio ID').fill('north')
  await label(owner,'Display name').fill('North Studio')
  await submit(owner,owner,'Create studio')
  await submit(owner,owner.locator('section').filter({hasText:'North Studio'}),'Add member')
  const maker=await login('maker')
  await label(maker,'Studio').selectOption('north')
  const dir=process.env.PRISM||'/prism'
  const files=await Promise.all((await readdir(dir)).filter(name=>!name.startsWith(".")).map(async name=>({name,mimeType:'application/octet-stream',buffer:await readFile(dir+'/'+name)})))
  async function upload(f){
    await maker.locator('input[type=file]').setInputFiles(f)
    return (await submit(maker,maker,'Upload package')).digest
  }
  await upload(files.map(f=>f.name==='pulse.csv'?{...f,buffer:Buffer.from('1,55,0\nwrong\n')}:f))
  await maker.getByText(/invalid CSV row 2/).waitFor()
  const version=await upload(files)
  await maker.getByText('95.00%').first().waitFor()
  const artist=await login('artist')
  assert.equal((await panel(artist)).packages.length,0)
  assert.equal((await artist.request.get(admin+'/api/panel/preview/'+version)).status(),404)
  for(const [page,action,payload] of [[artist,'upload',{studio:'north',game:'theft'}],[maker,'approve',{digest:version}],[owner,'create',{operator:'bad',endpoint:'http://not-allowed.invalid'}]]){
    const status=await page.evaluate(async([action,body])=>(await fetch('/api/panel/actions/'+action,{method:'POST',body:JSON.stringify(body)})).status,[action,payload])
    assert.ok([403,409].includes(status))
  }
  console.log('PASS studio isolation, validation, independent approval and wallet allowlist')
  const publisher=await login('publisher')
  await publisher.getByText('Outcome preview and payout caps').first().click()
  await publisher.getByText(/Dusk/).first().waitFor()
  await click(publisher,'Preview layout')
  await publisher.frameLocator('iframe').getByText('Find your light').waitFor()
  await submit(publisher,publisher,'Approve release')
  await publisher.getByText('Ready',{exact:true}).first().waitFor()
  await click(owner,'Operators')
  await submit(owner,owner,'Create sandbox')
  const partner=owner.locator('tr').filter({hasText:'partner'})
  await submit(owner,partner,'Rotate keys')
  await partner.getByText(/v2 · Ready/).waitFor()
  for(const name of ['partner','local']){
    await label(owner,'Operator').selectOption(name)
    await label(owner,'Game and release').selectOption(version)
    await submit(owner,owner,'Save policy')
  }
  await click(publisher,'Assignments')
  for(const name of ['local','partner']){
    const block=row(publisher,name+' / prism')
    await submit(publisher,block,/Activate/)
    await block.getByText('Active',{exact:true}).waitFor()
  }
  const tenant=await login('partner')
  assert.deepEqual((await panel(tenant)).wallets.map(w=>w.operator),['partner'])
  await open(tenant,'partner','prism','Self-check')
  await click(owner,'Launch')
  const orchard=await open(owner,'local','demo-orchard','Demo')
  await orchard.locator('#spin').click()
  await orchard.getByText(/Round #\d+/).waitFor()
  console.log('PASS operator setup, key rotation, signed self-check and Orchard demo')
  await referenceDemo(tenant)
  const local=await open(owner,'local','prism','Play with wallet')
  const remote=await open(tenant,'partner','prism','Play with wallet')
  assert.equal(await balance(local),100)
  assert.equal(await balance(remote),100)
  const first=await draw(local,1)
  const second=await draw(remote,2)
  const again=await open(owner,'local','prism','Play with wallet')
  assert.equal(await balance(again),99+first)
  const other=await open(tenant,'partner','prism','Play with wallet')
  assert.equal(await balance(other),98+second)
  await owner.bringToFront()
  await click(owner,'Reports')
  await owner.locator('tbody tr').filter({hasText:'prism / PULSE'}).nth(1).waitFor()
  const summary=await panel(owner)
  for(const [op,stake,win] of [['local',1,first],['partner',2,second]]){
    const d=summary.daily.find(d=>d.game==='prism'&&d.operator===op)
    assert.equal(d.digest,version)
    assert.equal(d.turnover,stake*1e6)
    assert.equal(d.ggr,(stake-win)*1e6)
    assert.equal(d.rtp,win*100/stake)
    assert.equal(d.outstanding,0)
  }
  console.log('PASS same player, independent wallets, turnover, RTP and GGR')
  const v2=await upload(files.map(f=>f.name==='pulse.csv'?{...f,buffer:Buffer.from('1,56,0\n2,39,200\n3,5,300\n')}:f))
  await click(publisher,'Releases')
  await publisher.getByText('93.00%').first().waitFor()
  await submit(publisher,publisher,'Approve release')
  await click(publisher,'Assignments')
  const block=row(publisher,'partner / prism')
  await submit(publisher,block,'Activate '+v2.slice(0,10))
  await submit(publisher,block,'Roll back')
  await submit(publisher,block,'Pause')
  await click(other,'Reveal')
  await other.getByText('Check launch or stake limits').waitFor()
  assert.equal((await panel(tenant)).assignments[0].digest,version)
  console.log('PASS activation, rollback and blocking a previously opened session')

  // Keep the new client's end request in flight while publication rolls back.
  const source=row(publisher,'local / prism')
  await submit(publisher,source,'Activate '+v2.slice(0,10))
  await click(owner,'Launch')
  const pinned=await open(owner,'local','prism','Play with wallet')
  const waiting=Promise.withResolvers()
  await pinned.route('**/wallet/end-round',route=>waiting.resolve(route))
  await click(pinned,'Reveal')
  await pinned.getByText(/^Round #/).waitFor()
  const route=await Promise.race([waiting.promise,new Promise((_,reject)=>{
    const timer=setTimeout(()=>reject(Error('missing end request')),6000)
    timer.unref()
  })])
  const id=route.request().headers()['x-bet-id']
  assert.ok(id)
  await submit(publisher,source,'Roll back')
  const completed=pinned.waitForResponse(r=>r.url().endsWith('/wallet/end-round'))
  await route.continue()
  assert.equal((await completed).status(),200)
  const support=await login('support')
  const saved=await support.evaluate(async id=>{
    const get=async path=>(await fetch('/api/local/'+path+'/'+id)).json()
    return {card:await get('round'),replay:await get('replay')}
  },id)
  assert.equal(saved.card.status,'CLOSED')
  assert.equal(saved.card.version,v2)
  assert.equal((await pinned.locator('#result').innerText()).split(' ')[0],saved.replay.state[0].spectrum)
  console.log('PASS pinned pending settlement and replay survive rollback')
}finally{
  await browser.close()
  tunnels.forEach(t=>t.close())
}
