// Exercise the packaged game in an opaque iframe with the real player bridge
// and a local host stub. All requests are fulfilled in memory.
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {readFile} from 'node:fs/promises'
import {fileURLToPath} from 'node:url'
import {chromium} from '../../apps/admin/node_modules/playwright-core/index.mjs'

const root=fileURLToPath(new URL('../../',import.meta.url))
const zip=root+'bin/games/treat-bonanza.zip'
const extract=name=>execFileSync('unzip',['-p',zip,name],{maxBuffer:4<<20})
const data=execFileSync('zstd',['-dc'],{input:extract('base.jsonl.zst'),maxBuffer:32<<20})
const rows=data.toString().trim().split('\n').map(line=>JSON.parse(line))
const feature=rows.find(row=>row.events.length===2&&row.events[0].steps.length===2&&
  row.events[1].steps.length===1&&row.payoutMultiplier>200)
const loss=rows.find(row=>!row.payoutMultiplier)
const files=new Map()
for(const name of ['index.html','game.js','scene.js','cascade.js','style.css','pays.js',
  'assets/candy.webp','assets/sweets.webp','assets/logo.webp'])files.set(name,extract(name))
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
      const outcomes=${JSON.stringify([feature,loss])}
      window.calls=[]
      let amount=100000000
      addEventListener('message',event=>{
        const {method,args}=event.data
        calls.push([method,...args])
        let value=null
        if(method==='authenticate')value={config:{betLevels:[1000000,2000000],gameModes:[
          {mode:'BASE',costMultiplier:1}]},balance:{amount,currency:'USD'}}
        if(method==='play'){
          const [mode,bet]=args, row=outcomes.shift(),payout=bet*row.payoutMultiplier/100
          amount+=payout-bet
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
    const fields=await f.locator('body').evaluate(body=>['funds','win','count','bet']
      .map(id=>body.querySelector('#'+id).textContent))
    return [...fields,await el('grid').screenshot()]
  }
  await idle()
  assert.equal(await f.locator('#cat,#pile,#bowl').count(),0)
  const init=await snapshot()
  await tap('sound')
  assert.equal(await el('sound').getAttribute('aria-pressed'),'true')
  await tap('test')
  await el('effects').waitFor({state:'visible'})
  await idle()
  assert.deepEqual(await snapshot(),init)
  assert.deepEqual(await calls(),[['authenticate'],['resume']])
  await tap('sound')
  await tap('more')
  await tap('spin')
  await el('extra').waitFor({state:'visible'})
  assert.equal(await el('goal').textContent(),'Double payouts')
  assert.equal(await el('meter').getAttribute('aria-valuenow'),'12')
  await idle()
  const result=await snapshot()
  assert.deepEqual(result.slice(0,4),[(98+feature.payoutMultiplier*.02).toFixed(2)+' USD',
    (feature.payoutMultiplier*.02).toFixed(2),'12 / 12','2.00'])
  await tap('test')
  await tap('spin')
  await idle()
  assert.deepEqual(await snapshot(),result)
  await tap('replay')
  await tap('spin')
  await idle()
  assert.deepEqual(await snapshot(),result)
  await p.emulateMedia({reducedMotion:'reduce'})
  await tap('test')
  await idle()
  assert.equal(await el('status').textContent(),'Paw test passed')
  assert.deepEqual(await snapshot(),result)
  assert.deepEqual(await calls(),[['authenticate'],['resume'],['play','BASE',2000000]])
  await tap('spin')
  await idle()
  assert.equal(await el('count').textContent(),'0 / 12')
  assert.equal(await el('goal').textContent(),'Clear 12 in one spin')
  assert.equal(await el('win').textContent(),'0.00')
  await tap('info')
  assert.equal(await f.locator('#pays tr').count(),6)
  await tap('close')
  assert.deepEqual(errors,[])
  console.log('Touch, sound toggle, free test, replay, skip, reduced motion and two rounds passed')
}finally{await browser.close()}
