import {chromium} from 'playwright-core'
import assert from 'node:assert/strict'
import http from 'node:http'

const origin='http://127.0.0.1:18091'
const game='http://127.0.0.1:18090'
const api='http://127.0.0.1:18089'
// Private Compose network, no host ports or browser logging of launch tokens.
function request(path,body,headers={}){
  return new Promise((resolve,reject)=>{
    const req=http.request({hostname:'api',port:8080,path,method:body?'POST':'GET',headers:{host:'127.0.0.1:18089','content-type':'application/json',...headers}},res=>{
      let text=''
      res.on('data',x=>text+=x)
      res.on('end',()=>resolve({code:res.statusCode,location:res.headers.location,body:text?JSON.parse(text):null}))
    })
    req.on('error',reject)
    req.end(body?JSON.stringify(body):undefined)
  })
}
async function seed(){
  const launch=await request('/sandbox/wallet',{}, {Origin:api})
  assert.equal(launch.code,303)
  const redirect=await request(new URL(launch.location).pathname)
  const sessionID=new URL(redirect.location).searchParams.get('sessionID')
  const call=(path,data={},headers={})=>request('/wallet/'+path,{sessionID,...data},{Origin:game,'Idempotency-Key':crypto.randomUUID(),...headers})
  assert.equal((await call('authenticate')).code,200)
  const {body:{round}}=await call('play',{amount:1000000,mode:'BASE'})
  if(round.active) assert.equal((await call('end-round',{}, {'X-Bet-ID':round.betID})).code,200)
  return round.betID
}
const id=await seed()
const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--disable-dev-shm-usage']})
try{
  const page=await browser.newPage()
  page.setDefaultTimeout(7500)
  const button=name=>page.getByRole('button',{name,exact:true})
  const signIn=async user=>{
    if(page.url()==='about:blank')await page.goto(origin)
    await page.locator('form select').waitFor()
    await page.setViewportSize({width:390,height:844})
    await page.locator('select').waitFor()
    assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth))
    await page.setViewportSize({width:1280,height:850})
    await page.selectOption('select',user)
    await page.locator('form button').click()
    await button('Sign out').waitFor()
  }
  const status=async(path,method='GET')=>page.evaluate(async([p,m])=>(await fetch('/api/'+p,{method:m})).status,[path,method])
  const dash='dashboard?days=7&currency=USD&source=wallet'
  const preview=async(role,scope='')=>page.evaluate(async body=>(await fetch('/api/preview',{method:'POST',body:JSON.stringify(body)})).status,{role,scope})
  await signIn('owner')
  await page.getByText('Total bets',{exact:true}).waitFor()
  const snapshot=await (await page.request.get(origin+'/api/'+dash)).json()
  assert.equal(snapshot.series.length,7)
  assert.equal(snapshot.players,1)
  assert.equal(snapshot.series.reduce((n,x)=>n+x.wagered,0),1000000)
  assert.equal(snapshot.recent[0].id,id)
  assert.equal(await status('dashboard?days=50&currency=USD&source=wallet'),400)
  assert.equal(await preview('operator','nonexistent'),400)
  assert.equal(await preview('studio','nonexistent'),400)
  assert.equal(await preview('unknown'),400)
  await button('#'+id).click()
  await button('View replay').click()
  await page.locator('.symbols img').first().waitFor()
  for (const section of ['Transactions','Refunds','Reconciliation','Audit log','Games','Studios','Releases','Operators','Launch','Assignments','Reports','Performance','API Keys','Users & Roles','Settings','Dashboard']){
    await page.locator('nav').getByRole('button',{name:section,exact:true}).click()
    await page.getByRole('heading',{name:section,exact:true,level:1}).waitFor()
    await page.locator('main section').first().waitFor()
  }
  await page.setViewportSize({width:390,height:844})
  await button('Super Admin').click()
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth))
  await page.keyboard.press('Escape')
  await page.setViewportSize({width:1280,height:850})
  for(const [name,scope,first] of [['Studio','Orchard Lab','Releases'],['Operator','local','Launch'],['Publisher','','Releases'],['Support','local','Rounds'],['Finance','local','Rounds'],['Admin','','Studios']]){
    await button('Super Admin').click()
    await page.locator('.role-options button').filter({hasText:new RegExp('^'+name)}).click()
    if(scope)await page.locator('.role-options').getByRole('button',{name:scope,exact:true}).click()
    await button('Back to Super Admin').waitFor()
    await page.getByRole('heading',{level:1,name:first,exact:true}).waitFor()
    assert.equal(await status(dash),403)
    const session=await (await page.request.get(origin+'/api/me')).json()
    assert.equal(session.actor,'owner')
    assert.equal(session.role,name.toLowerCase())
    if(name==='Support'){
      assert.equal(await status('local/round/'+id+'/approve','POST'),403)
      assert.equal(await status('other/queue'),403)
      assert.equal(await status('panel'),403)
    }
    if(name==='Studio'){
      const data=await (await page.request.get(origin+'/api/panel')).json()
      assert.deepEqual(data.studios.map(s=>s.id),['orchard'])
      assert.equal(data.wallets.length,0)
      for(const path of ['approve','sandbox-approve','trial','publish'])assert.equal(await status('panel/actions/'+path,'POST'),403)
    }
    await button('Back to Super Admin').click()
    await page.getByText('Total bets',{exact:true}).waitFor()
  }
  await button('Sign out').click()
  await page.locator('form select').waitFor()
  assert.equal(await preview('owner'),401)
  console.log('PASS Super Admin dashboard, navigation, scoped role previews and return')
  await signIn('support')
  assert.equal(await preview('owner'),403)
  assert.equal(await status(dash),403)
  await button('#'+id).click()
  await button('View replay').click()
  await page.locator('.symbols img').first().waitFor()
  assert.equal(await page.locator('.symbols img').count(),3)
  await page.locator('.symbols img').evaluateAll(imgs=>Promise.all(imgs.map(img=>img.decode())))
  await page.locator('summary').click()
  await page.locator('pre').waitFor()
  await page.setViewportSize({width:390,height:844})
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth))
  await page.setViewportSize({width:1280,height:850})
  assert.match(await page.locator('pre').innerText(),/fruit/)
  const ids=(await page.locator('td code').first().innerText()).split('\n')
  assert.equal(ids.length,2)
  for(const lookup of [String(id),...ids]){
    await button('Close').click()
    await page.getByLabel('Round search').fill(lookup)
    await button('Search').click()
    await button('View replay').waitFor()
  }
  assert.equal(await status('local/export'),403)
  assert.equal(await status('local/round/'+id+'/approve','POST'),403)
  await button('Sign out').click()
  await signIn('outside')
  for(const path of ['round/'+id,'export','replay/'+id,'queue'])assert.equal(await status('local/'+path),403)
  assert.equal(await status('other/round/'+id),404)
  await button('Sign out').click()
  await signIn('finance')
  await button('Reconciliation').click()
  await button('Check journals').click()
  await page.getByText('Both journals checked',{exact:false}).waitFor()
  const download=page.waitForEvent('download')
  await button('Export JSON').click()
  assert.match((await download).suggestedFilename(),/operations/)
  assert.equal(await status('other/export'),403)
  await button('Audit log').click()
  await page.getByText('MFA verified').first().waitFor()
  await page.getByText('access denied').first().waitFor()
  await button('Sign out').click()
  await page.selectOption('form select','single')
  const denied=page.waitForResponse(r=>r.url().includes('/auth/callback'))
  await page.locator('form button').click()
  assert.equal((await denied).status(),403)
  assert.equal((await page.request.get(origin+'/api/me')).status(),401)
  console.log('PASS Chromium: OIDC, MFA, scopes, lookup, replay, reconciliation, export and audit')
}finally{await browser.close()}
