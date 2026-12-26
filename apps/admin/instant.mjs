import assert from 'node:assert/strict'
import {readFile} from 'node:fs/promises'

const root = '/games/'
const lobby = 'http://127.0.0.1:18089/'
const click = (p,name) => p.getByRole('button',{name,exact:true}).click()
const wait = ms => new Promise(resolve=>setTimeout(resolve,ms))

async function round(p, report, interrupt=false) {
  p.setDefaultTimeout(12000)
  const frame=p.frameLocator('iframe')
  const play=frame.locator('#play:enabled')
  await play.waitFor()
  assert.notEqual(await play.textContent(),'Reconnect')
  assert.ok(await frame.locator('body').evaluate(()=>document.documentElement.scrollWidth<=innerWidth))
  for (const group of await frame.locator('.choices').all()) {
    await group.locator('button').last().press('Enter')
  }
  await frame.locator('#stake').selectOption('2000000')
  const results=[]
  let key
  await p.route('**/wallet/play',async route=>{
    const current=route.request().headers()['idempotency-key']
    assert.ok(current)
    if(key) assert.equal(current,key)
    key=current
    const response=await route.fetch()
    assert.equal(response.status(),200)
    results.push(await response.json())
    if(interrupt && results.length===1) await route.abort()
    else await route.fulfill({response})
  })
  await play.evaluate(b=>{b.click(); b.click()})
  if(interrupt) {
    await click(frame,'Reconnect')
    await frame.getByText(/^Round #/).waitFor()
    assert.deepEqual(results[0],results[1])
  }
  await frame.locator('#motion').waitFor()
  if(await frame.locator('#motion').textContent()==='Skip') await click(frame,'Skip')
  await play.waitFor()
  const {round:r,balance}=results[0]
  assert.equal(r.mode,report.modes.at(-1).name)
  assert.equal(r.active,false)
  assert.equal(balance.amount,100000000-r.amount+r.payout)
  assert.equal(r.amount,2000000)
  assert.equal(r.payout,Math.round(r.payoutMultiplier*r.amount))
  assert.equal(await frame.locator('#balance').innerText(),(balance.amount/1e6).toFixed(2)+ ' '+balance.currency)
  const status=await frame.locator('#status').innerText()
  assert.ok(await frame.locator('canvas').isVisible())
  await click(frame,'Replay')
  await play.waitFor()
  assert.equal(await frame.locator('#status').innerText(),status)
  assert.equal(results.length,interrupt?2:1)
  await p.unroute('**/wallet/play')
  return r
}

// Exercise every selector combination on an isolated demo session.
async function modes(p,report){
  const frame=p.frameLocator('iframe')
  const play=frame.locator('#play:enabled')
  await play.waitFor()
  await p.route('**/wallet/play',async route=>{
    const postData={...route.request().postDataJSON(),mode:'UNSUPPORTED'}
    await route.fulfill({response:await route.fetch({postData})})
  },{times:1})
  await play.click()
  await frame.getByText('Check the stake or launch').waitFor()
  const seen=new Set()
  let balance=100000000
  async function visit(index){
    const groups=frame.locator('.choices')
    if(index<await groups.count()){
      for(const button of await groups.nth(index).locator('button').all()){
        await button.click()
        await visit(index+1)
      }
      return
    }
    const amount=[1,2,5,10][seen.size%4]*1e6
    await frame.locator('#stake').selectOption(String(amount))
    const result=p.waitForResponse(r=>r.url().endsWith('/wallet/play') && r.request().method()==='POST')
    await play.click()
    const {round,balance:after}=await (await result).json()
    await play.waitFor()
    balance=balance-amount+round.payout
    assert.equal(after.currency,'EUR')
    assert.equal(after.amount,balance)
    assert.equal(round.amount,amount)
    assert.equal(round.active,false)
    assert.equal(await frame.locator('#round').textContent(),'Round #'+round.betID)
    seen.add(round.mode)
  }
  await visit(0)
  assert.deepEqual([...seen].sort(),report.modes.map(m=>m.name).sort())
}

export async function instantGames({page,browser,data,action}) {
  const wheel=await import(root+'wheel/scene.js')
  for(let i=0;i<20;i++) for(let j=0;j<20;j++){
    const turns=wheel.angle(i,j,1)/(2*Math.PI)+(j+.5)/20
    assert.ok(Math.abs(turns-Math.round(turns))<1e-10)
  }
  const plinko=await import(root+'plinko/scene.js')
  for(const rows of [8,12]) for(let i=0;i<2**rows;i++){
    const mask=i.toString(2).padStart(rows,'0')
    const nodes=plinko.route(mask)
    const pocket=mask.split('1').length-1
    assert.equal(nodes.at(-1).x,(pocket-rows/2)*(510/(rows+1)))
    for(const hz of [30,60,120]){
      const frames=Math.ceil(plinko.duration*hz/1000)
      const last=plinko.position(nodes,Math.min(1,frames*1000/(hz*plinko.duration)))
      assert.deepEqual(last,nodes.at(-1))
    }
  }
  const games=JSON.parse(await readFile(root+'report.json'))
  assert.equal(games.length,6)
  const select=section=>click(page.locator('nav'),section)
  await select('Rounds')
  async function ready(digest,check){
    for(let i=0;i<60;i++){
      const pkg=(await data()).packages.find(p=>p.digest===digest)
      if(check(pkg))return
      await wait(200)
    }
    throw Error('Package status timed out')
  }
  for(const report of games) {
    const {game,title}=report
    await select('Games')
    await click(page,'+ New game')
    await page.getByLabel('Game name').fill(title)
    await page.getByLabel('Game ID').fill(game)
    await click(page,'Continue to upload →')
    await page.getByLabel('Game files').setInputFiles(root+game+'.zip')
    await click(page,'Upload and validate')
    await page.getByText('100.00%',{exact:true}).first().waitFor()
    const pkg=(await data()).packages.find(p=>p.game===game)
    const {digest}=pkg
    assert.equal(pkg.status,'verified')
    assert.equal(pkg.report.modes.length,report.modes.length)
    for(const mode of pkg.report.modes){
      const stats=report.modes.find(m=>m.name===mode.name)
      assert.equal(Number(mode.rtp),1)
      assert.equal(mode.max,stats.max100)
      assert.equal(mode.payouts['10000000'],Math.round(stats.maxAt10*1e6))
    }
    await click(page,'Approve in sandbox')
    await click(page,'Create preview link')
    const opened=page.context().waitForEvent('page')
    await page.getByText('Open preview ↗').click()
    const preview=await opened
    await preview.setViewportSize({width:360,height:800})
    await round(preview,report)
    await click(preview,'Game rules')
    await preview.frameLocator('iframe').locator('details[open]').waitFor()
    await click(preview,'Lobby')
    await preview.waitForURL(lobby)
    await preview.close()
    await click(page,'Choose operators →')
    await page.getByRole('checkbox',{name:/local/}).check()
    await page.getByLabel('Currency').selectOption('EUR')
    await click(page,'Publish game')
    await page.getByText('Game published').waitFor()
    const p=await browser.newPage({reducedMotion:'reduce'})
    const card=p.getByRole('article',{name:title,exact:true})
    await p.goto(lobby)
    await click(card,'Play with simulator')
    const r=await round(p,report,true)
    await select('Rounds')
    await page.getByLabel('Round search').fill(String(r.betID))
    await click(page,'Search')
    await click(page,'View replay')
    await page.locator('.instant-result').waitFor()
    assert.deepEqual(JSON.parse(await page.locator('.record pre').textContent()),r.state)
    const history=await (await page.request.get('http://127.0.0.1:18091/api/local/round/'+r.betID)).json()
    assert.deepEqual(history.attempts.map(a=>a.action).sort(),r.payout?['bet','win']:['bet'])
    const mode=report.modes[0].name.toLowerCase()
    for(const file of ['index.json',mode+'.csv',mode+'.jsonl']){
      assert.equal((await p.request.get('http://127.0.0.1:18090/r/'+digest+'/'+file)).status(),404)
    }
    // A changed title creates a second immutable release, so rollback is observable.
    async function upload(body) {
      return page.evaluate(async body=>{
        const res=await fetch('/api/panel/actions/upload',{method:'POST',body:JSON.stringify(body)})
        if(!res.ok) throw Error('Upload failed '+res.status)
        return (await res.json()).digest
      },{game,title:title+' QA',studio:pkg.studio,...body})
    }
    const archive=await readFile(root+game+'.zip','base64')
    const second=await upload({archive})
    await ready(second,v=>v.status==='verified')
    assert.equal(await action('sandbox-approve',{digest:second}),200)
    await ready(second,v=>v.warm)
    const target={game,operator:'local'}
    assert.equal(await action('activate',{...target,digest:second}),200)
    assert.equal(await action('pause',target),200)
    await p.goto(lobby)
    assert.equal(await p.getByRole('article',{name:title+' QA',exact:true}).count(),0)
    assert.equal(await action('rollback',target),200)
    await p.reload()
    await click(card,'Try demo')
    await modes(p,report)
    await p.close()
    const files={}
    const dir=root+game+'/'
    for(const file of ['index.html','index.json',mode+'.csv',mode+'.jsonl']){
      files[file]=await readFile(dir+file,'base64')
    }
    files[mode+'.csv']=Buffer.from('1,1,999999\n').toString('base64')
    const bad=await upload({files})
    await ready(bad,v=>v.status==='invalid' && v.problem.includes('mismatched record'))
    assert.equal(await action('sandbox-approve',{digest:bad}),409)
    console.log('PASS',game,'preview, settlement, reconnect, replay, pause, rollback, invalid math')
  }
}
