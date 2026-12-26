// Exercise the packaged game in an opaque iframe with the real player bridge
// and a local host stub. All requests are fulfilled in memory.
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {readFile} from 'node:fs/promises'
import {fileURLToPath} from 'node:url'
import {chromium} from '../../apps/admin/node_modules/playwright-core/index.mjs'

const root=fileURLToPath(new URL('../../',import.meta.url))
const zip=root+'bin/games/crazy-cat-time.zip'
const extract=name=>execFileSync('unzip',['-p',zip,name],{maxBuffer:4<<20})
const config=JSON.parse(extract('pays.js').toString().slice('export default '.length))
function events(mode){
  return extract(mode+'.jsonl').toString().trim().split('\n').map(line=>JSON.parse(line))
}
const line=events('spin_a').find(row=>row.events[0].sector===4)
const feature=events('spin_b').find(row=>row.payoutMultiplier===800&&row.events[0].guest===4)
const loss=events('spin_b').find(row=>row.events[0].sector===1)
const direct=events('box_c').find(row=>!row.payoutMultiplier&&row.events[0].guest===5)
assert.ok(feature&&loss&&direct&&line)
const files=new Map()
for(const name of ['index.html','game.js','scene.js','style.css','pays.js',
  ...['host','studio','boxes','logo','gag','dive','guests'].map(k=>'assets/'+k+'.webp')]){
  files.set(name,extract(name))
}
const prices=Object.entries(config.costs).map(([mode,costMultiplier])=>({mode,costMultiplier}))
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
      const outcomes=${JSON.stringify([line,feature,direct,loss,loss,feature])}
      window.calls=[]
      let amount=100000000
      addEventListener('message',event=>{
        const {method,args}=event.data
        calls.push([method,...args])
        let value=null
        if(method==='authenticate')value={config:{betLevels:[1000000,2000000],gameModes:${JSON.stringify(prices)}},balance:{amount,currency:'USD'}}
        if(method==='play'){
          const [mode,bet]=args, row=outcomes.shift(),payout=bet*row.payoutMultiplier/100
          amount+=payout-bet*(${JSON.stringify(config.costs)})[mode]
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
    return [...fields,await el('grid').getAttribute('aria-label'),await el('grid').screenshot()]
  }
  async function checkApplause(skip){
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
  await checkApplause(false)
  await tap('sound')
  assert.deepEqual(await calls(),[['authenticate'],['resume']])
  await tap('more')
  await tap('fast')
  await tap('a')
  assert.equal((await calls()).length,2)
  await tap('spin')
  await idle()
  assert.equal(await el('funds').textContent(),'102.00 USD')
  assert.equal(await el('grid').getAttribute('aria-label'),'Wheel result ×2')
  await tap('b')
  await tap('spin')
  await el('stage').waitFor({state:'visible'})
  await idle()
  assert.equal(await el('win').textContent(),'16.00')
  assert.equal(await el('funds').textContent(),'116.00 USD')
  assert.equal(await el('ticker').textContent(),'Box B paid ×8')
  await checkApplause(true)
  const before=await snapshot()
  await tap('replay')
  await tap('spin')
  await idle()
  const after=await snapshot()
  assert.deepEqual(after.slice(0,4),before.slice(0,4))
  assert.deepEqual(after.slice(5),before.slice(5))
  await p.emulateMedia({reducedMotion:'reduce'})
  await checkApplause(false)
  await tap('c')
  await tap('buy')
  await tap('cancel')
  assert.deepEqual(await calls(),[['authenticate'],['resume'],['play','SPIN_A',2000000],['play','SPIN_B',2000000]])
  await tap('buy')
  await el('options').locator('button').tap()
  await idle()
  assert.equal(await el('funds').textContent(),'106.00 USD')
  assert.deepEqual((await calls()).at(-1),['play','BOX_C',2000000])
  assert.equal(await el('win').textContent(),'0.00')
  assert.equal(await el('ticker').textContent(),'Box C paid ×0')
  await tap('info')
  assert.equal(await f.locator('#rules tbody tr').count(),5)
  await tap('close')
  await tap('b')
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
  assert.equal(await el('funds').textContent(),'116.00 USD')
  assert.equal(await el('win').textContent(),'16.00')
  assert.equal(await el('ticker').textContent(),'Box B paid ×8')
  assert.deepEqual(errors,[])
  console.log('PASS touch, applause, sound, replay, skip, reduced motion, picks, direct entry, cancel, auto')
}finally{await browser.close()}
