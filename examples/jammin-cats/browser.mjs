// Exercise the packaged game in an opaque iframe with the real player bridge
// and a local host stub. All requests are fulfilled in memory.
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {readFile} from 'node:fs/promises'
import {fileURLToPath} from 'node:url'
import {createRequire} from 'node:module'
import {chromium} from '../../apps/admin/node_modules/playwright-core/index.mjs'

const sharp=createRequire(new URL('../slot-engine/package.json',import.meta.url))('sharp')
const root=fileURLToPath(new URL('../../',import.meta.url))
const zip=root+'bin/games/jammin-cats.zip'
const extract=name=>execFileSync('unzip',['-p',zip,name],{maxBuffer:4<<20})
function events(mode){
  const data=execFileSync('zstd',['-dc'],{input:extract(mode+'.jsonl.zst'),maxBuffer:32<<20})
  return data.toString().trim().split('\n').map(line=>JSON.parse(line))
}
const rows=events('base')
const feature=rows.find(row=>row.events.length===4&&row.payoutMultiplier===1825&&row.events[0].drops.length===3)
const loss=rows.find(row=>!row.payoutMultiplier)
const paid=events('encore').find(row=>row.payoutMultiplier===150)
const line=rows.find(row=>row.payoutMultiplier===200&&row.events.length===1&&row.events[0].drops.length===2)
assert.ok(feature&&loss&&paid&&line)
const files=new Map()
for(const name of ['index.html','game.js','scene.js','style.css','pays.js',
  'assets/cast.webp','assets/city.webp','assets/singers.webp','assets/logo.webp'])files.set(name,extract(name))
files.set('sdk.js',await readFile(root+'internal/platform/bridge.js'))
const origin='https://player.test/'
const browser=await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined})
try{
  const p=await browser.newPage({viewport:{width:390,height:844},hasTouch:true})
  const errors=[]
  p.on('pageerror',err=>errors.push(err.message))
  p.setDefaultTimeout(18000)
  await p.route('**/*',route=>{
    const name=route.request().url().slice(origin.length)
    if(name==='')return route.fulfill({contentType:'text/html',body:`
      <meta name="viewport" content="width=device-width,initial-scale=1">
      <style>body{margin:0}iframe{display:block;width:100%;height:100vh;border:0}</style>
      <script>
      const outcomes=${JSON.stringify([line,feature,paid,loss,loss,feature])}
      window.calls=[]
      let amount=100000000
      addEventListener('message',event=>{
        const {method,args}=event.data
        calls.push([method,...args])
        let value=null
        if(method==='authenticate')value={config:{betLevels:[1000000,2000000],gameModes:[
          {mode:'BASE',costMultiplier:1},{mode:'ENCORE',costMultiplier:12}]},balance:{amount,currency:'USD'}}
        if(method==='play'){
          const [mode,bet]=args, row=outcomes.shift(),payout=bet*row.payoutMultiplier/100
          amount+=payout-bet*({BASE:1,ENCORE:12})[mode]
          value={round:{active:false,mode,amount:bet,payout,state:row.events},balance:{amount,currency:'USD'}}
        }
        event.ports[0].postMessage({value})
      })
      </script><iframe sandbox="allow-scripts" src="index.html"></iframe>`})
    if(!files.has(name)){errors.push(name);return route.abort()}
    const type={js:'text/javascript',css:'text/css',html:'text/html',webp:'image/webp'}[name.split('.').pop()]
    return route.fulfill({headers:{'Access-Control-Allow-Origin':'*'},contentType:type,body:files.get(name)})
  })
  await p.goto(origin)
  const f=p.frameLocator('iframe'),el=id=>f.locator('#'+id)
  const idle=()=>el('test:enabled').waitFor()
  const tap=id=>el(id).tap()
  const calls=()=>p.evaluate(()=>window.calls)
  async function snapshot(){
    const fields=await f.locator('body').evaluate(body=>['funds','win','bet','ticker','status','factor','goal']
      .map(id=>body.querySelector('#'+id).textContent))
    return [...fields,await el('grid').getAttribute('aria-label'),await el('grid').screenshot()]
  }
  async function checkDrums(skip){
    const state=await snapshot(),requests=await calls()
    await tap('test')
    await el('stage').waitFor({state:'visible'})
    if(skip)await tap('spin')
    await idle()
    assert.deepEqual(await snapshot(),state)
    assert.deepEqual(await calls(),requests)
  }
  await idle()
  await tap('sound')
  assert.equal(await el('sound').getAttribute('aria-pressed'),'true')
  await checkDrums(false)
  await tap('sound')
  assert.deepEqual(await calls(),[['authenticate'],['resume']])
  await tap('more')
  await tap('fast')
  await tap('spin')
  await idle()
  assert.equal(await el('funds').textContent(),'102.00 USD')
  assert.equal(await el('meter').getAttribute('aria-label'),'2 of 3 cascades')
  await tap('spin')
  await el('stage').waitFor({state:'visible'})
  await idle()
  assert.equal(await el('meter').getAttribute('aria-label'),'3 of 3 cascades')
  assert.equal(await el('win').textContent(),'36.50')
  assert.equal(await el('funds').textContent(),'136.50 USD')
  await checkDrums(true)
  assert.equal(await el('goal').textContent(),'Spin 3 / 3')
  const before=await snapshot()
  await tap('replay')
  await tap('spin')
  await idle()
  const after=await snapshot()
  assert.deepEqual(after.slice(0,4),before.slice(0,4))
  assert.equal(before[7].split(' / ').flatMap(row=>row.split(', ')).length,30)
  assert.deepEqual(after.slice(5,8),before.slice(5,8))
  // Check all 30 positions above. Chromium may round individual edge
  // channels differently when compositing a skipped animation.
  const pixels=image=>sharp(image).raw().toBuffer()
  const a=await pixels(before[8]),b=await pixels(after[8])
  assert.equal(a.length,b.length)
  const changes=a.reduce((n,x,i)=>n+Number(x!==b[i]),0)
  console.log('Replay screenshot changed channels',changes,'of',a.length)
  assert.ok(changes<a.length*.0001)
  await p.emulateMedia({reducedMotion:'reduce'})
  await checkDrums(false)
  await tap('buy')
  await tap('cancel')
  assert.deepEqual(await calls(),[['authenticate'],['resume'],['play','BASE',2000000],['play','BASE',2000000]])
  await tap('buy')
  await el('options').locator('button').tap()
  await idle()
  assert.equal(await el('funds').textContent(),'115.50 USD')
  assert.deepEqual((await calls()).at(-1),['play','ENCORE',2000000])
  await tap('info')
  assert.equal(await f.locator('#pays tr').count(),7)
  await tap('close')
  await tap('auto')
  await el('options').locator('button').first().tap()
  await el('auto').filter({hasText:'Stop'}).waitFor()
  await tap('auto')
  await p.waitForTimeout(600)
  assert.equal((await calls()).length,6)
  await tap('auto')
  await el('options').locator('button').first().tap()
  await idle()
  await p.waitForTimeout(530)
  assert.equal((await calls()).length,8)
  assert.equal(await el('meter').getAttribute('aria-label'),'3 of 3 cascades')
  assert.equal(await el('win').textContent(),'36.50')
  assert.equal(await el('ticker').textContent(),'Encore complete · 3 free spins')
  assert.deepEqual(errors,[])
  console.log('PASS touch, free preview, sound, replay, skip, reduced motion, cascade multiplier, encore, purchase, auto')
}finally{await browser.close()}
