// Exercise the packaged game in an opaque iframe with the real player bridge
// and a local host stub. All requests are fulfilled in memory.
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {readFile} from 'node:fs/promises'
import {fileURLToPath} from 'node:url'
import {chromium} from '../../apps/admin/node_modules/playwright-core/index.mjs'

const root=fileURLToPath(new URL('../../',import.meta.url))
const zip=root+'bin/games/wanted-dead-or-a-mice.zip'
const extract=name=>execFileSync('unzip',['-p',zip,name],{maxBuffer:4<<20})
function events(mode){
  const data=execFileSync('zstd',['-dc'],{input:extract(mode+'.jsonl.zst'),maxBuffer:32<<20})
  return data.toString().trim().split('\n').map(line=>JSON.parse(line))
}
const rows=events('base')
const feature=rows.find(row=>row.events[0].duel&&row.payoutMultiplier===2000)
const loss=rows.find(row=>!row.payoutMultiplier)
const paid=events('duel').find(row=>row.payoutMultiplier===200)
const line=rows.find(row=>row.payoutMultiplier===400&&!row.events[0].duel)
const files=new Map()
for(const name of ['index.html','game.js','scene.js','style.css','pays.js',
  'assets/cast.webp','assets/saloon.webp','assets/icons.webp','assets/logo.webp'])files.set(name,extract(name))
files.set('sdk.js',await readFile(root+'internal/platform/bridge.js'))
const origin='https://player.test/'
const browser=await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined})
try{
  const p=await browser.newPage({viewport:{width:390,height:844},hasTouch:true})
  const errors=[]
  p.on('pageerror',err=>errors.push(err.message))
  p.setDefaultTimeout(9500)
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
          {mode:'BASE',costMultiplier:1},{mode:'DUEL',costMultiplier:10}]},balance:{amount,currency:'USD'}}
        if(method==='play'){
          const [mode,bet]=args, row=outcomes.shift(),payout=bet*row.payoutMultiplier/100
          amount+=payout-bet*({BASE:1,DUEL:10})[mode]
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
    const fields=await f.locator('body').evaluate(body=>['funds','win','bet','ticker','status']
      .map(id=>body.querySelector('#'+id).textContent))
    return [...fields,await el('grid').screenshot()]
  }
  async function checkChase(skip){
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
  await checkChase(false)
  await tap('sound')
  assert.deepEqual(await calls(),[['authenticate'],['resume']])
  await tap('more')
  await tap('fast')
  await tap('spin')
  await idle()
  assert.equal(await el('funds').textContent(),'106.00 USD')
  await tap('spin')
  await el('stage').waitFor({state:'visible'})
  await idle()
  assert.equal(await el('win').textContent(),'40.00')
  assert.equal(await el('funds').textContent(),'144.00 USD')
  await checkChase(true)
  const before=await snapshot()
  await tap('replay')
  await tap('spin')
  await idle()
  const after=await snapshot()
  assert.deepEqual(after.slice(0,4),before.slice(0,4))
  assert.deepEqual(after[5],before[5])
  await p.emulateMedia({reducedMotion:'reduce'})
  await checkChase(false)
  await tap('buy')
  await tap('cancel')
  assert.deepEqual(await calls(),[['authenticate'],['resume'],['play','BASE',2000000],['play','BASE',2000000]])
  await tap('buy')
  await el('options').locator('button').tap()
  await idle()
  assert.equal(await el('funds').textContent(),'128.00 USD')
  assert.deepEqual((await calls()).at(-1),['play','DUEL',2000000])
  await tap('info')
  assert.equal(await f.locator('#pays tr').count(),8)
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
  assert.equal(await el('win').textContent(),'40.00')
  assert.deepEqual(errors,[])
  console.log('PASS touch, free chase, sound, replay, skip, reduced motion, stake, duel, purchase, auto')
}finally{await browser.close()}
