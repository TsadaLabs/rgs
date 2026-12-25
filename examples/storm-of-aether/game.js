import {drawVase,vaseReady,impact} from './vase.js'
import {mixer} from './audio.js'
import {align,arrange,columns} from './motion.js'
import {connect} from './sdk.js'
import {cascade} from './cascade.js'
import {ready,guardianReady,sprite,guardian,paint,sky,tile} from './art.js'
import {pays,prices} from './rules.js'

const $=id=>document.getElementById(id)
const grid=$('grid').getContext('2d')
const stage=$('mischief')
const cat=$('guardian').getContext('2d')
const stars=$('stars').getContext('2d')
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const query=new URLSearchParams(location.search)
if(self===top)history.replaceState(null,'',location.pathname)
const client=connect(location.protocol==='https:'?'https://tsadargs.com':'http://127.0.0.1:18089',
  query.get('sessionID'),'storm-of-aether')
const status=s=>$('status').textContent=s
const decree=s=>$('decree').textContent=s
const hint=s=>$('hint').textContent=s
const money=units=>(units/1e6).toFixed(2)
const intro='20361S'+'745028'+'1S8734'+'862570'+'304156'
const audio=mixer()
const sound=audio.effect
let enabled=false, fast=false, held=false, bonus=false, gpu, canShowVase=false
function music(){audio.set(enabled,bonus)}
function scene(active){
  if(bonus===active)return
  bonus=active
  document.body.classList.toggle('bonus',active)
  music()
}
$('audio').onclick=()=>{
  enabled=!enabled
  $('audio').setAttribute('aria-pressed',enabled)
  music()
}
$('fast').onclick=()=>{
  fast=!fast
  $('fast').setAttribute('aria-pressed',fast)
}
$('info').onclick=()=>{stopAuto();$('rules').showModal()}
$('closeRules').onclick=()=>$('rules').close()

let frame={board:intro,t:1},lastTick=-1
let playing=false,skip=false,finish
let pats=0,petStart=-Infinity
const reactions=['Do not pet a god.','Well… behind the ears.', 'Purrr… I mean, THUNDER!', 'Tell no one.']
$('pet').onclick=()=>{
  if(busy||remaining)return
  decree(reactions[pats++%reactions.length])
  if(!reduced.matches){
    if(pats%reactions.length===0&&canShowVase)previewVase()
    else petStart=performance.now()
  }
}

// Only a presentation step. Preview reuses the settled board, never the wallet.
async function knockOver(board,orbs,targets){
  if(skip||!canShowVase||reduced.matches||document.hidden)return
  let tapped=false,smashed=false
  stage.hidden=false
  try{
    await show({phase:'vase',board,orbs,targets},2650,t=>{
      if(skip)return
      if(!tapped&&t>=.22){
        tapped=true
        sound('spark',.82)
      }
      if(!smashed&&t>=impact){
        smashed=true
        decree('It jumped.')
        sound('smash')
        sound('bolt',1.16)
      }
    })
  }finally{
    stage.hidden=true
  }
}
async function previewVase(){
  const previous=frame,oldHint=$('hint').textContent
  busy=playing=true
  skip=false
  controls()
  hint('Vase preview · No bet')
  try{
    await knockOver(previous.board,previous.orbs||[],[7,10,13,16,20,21])
  }finally{
    hint(oldHint)
    frame=previous
    playing=busy=false
    controls()
    render(performance.now())
  }
}

function render(now){
  const time=reduced.matches?0:now/1000
  const petTime=(now-petStart)/850
  const petting=!playing&&!reduced.matches&&petTime>=0&&petTime<1
  const charge=frame.phase==='vase'?Math.max(0,1-Math.abs(frame.t-impact)*4):
    ['orb','clear','prize'].includes(frame.phase)?Math.sin(frame.t*Math.PI):0
  guardian(cat,time,charge,petting?petTime:0)
  if(frame.phase==='vase'){
    // An unavailable effect must not interrupt the settled result.
    try{drawVase(frame.t,frame.targets)}
    catch{canShowVase=false;stage.hidden=true}
  }
  sky(stars,time,bonus)
  try{
    paint(grid,frame,time,gpu)
  }catch(err){
    if(!gpu)throw err
    fallback()
    paint(grid,frame,time)
  }
}
function fallback(){
  gpu=undefined
  $('sprites').hidden=true
  document.body.dataset.renderer='canvas'
}
async function graphics(){
  const target=$('sprites')
  fallback()
  if(!window.WebGLRenderingContext)return
  try{
    const {createStage}=await import('./webgl.js')
    gpu=await createStage(target,30,tile)
    target.addEventListener('webglcontextlost',()=>{fallback();render(performance.now())})
    target.hidden=false
    document.body.dataset.renderer='webgl'
  }catch{fallback()}
}
function resize(){
  stars.canvas.width=innerWidth
  stars.canvas.height=innerHeight
  const box=grid.canvas.getBoundingClientRect()
  const dpr=Math.min(devicePixelRatio,2)
  grid.canvas.width=Math.min(1920,Math.ceil(box.width*dpr))
  grid.canvas.height=Math.min(1440,Math.ceil(box.height*dpr))
  stage.width=grid.canvas.width
  stage.height=grid.canvas.height
  gpu?.resize(grid.canvas.width,grid.canvas.height)
  render(performance.now())
}
function idle(now){
  if(!playing&&!reduced.matches&&now-lastTick>55){
    render(now)
    lastTick=now
  }
  requestAnimationFrame(idle)
}
addEventListener('pointermove',e=>{
  if(reduced.matches||e.pointerType!=='mouse')return
  $('sky').style.setProperty('--dx',(e.clientX/innerWidth-.5)*-26+'px')
  $('sky').style.setProperty('--dy',(e.clientY/innerHeight-.5)*-18+'px')
})
function show(data,ms,update){
  frame={...data,bonus,t:0}
  if(skip||document.hidden||reduced.matches){
    frame.t=1
    update?.(1)
    return
  }
  return new Promise((resolve,reject)=>{
    let raf,previous=performance.now()
    finish=()=>{
      cancelAnimationFrame(raf)
      frame.t=1
      finish=undefined
      update?.(1)
      resolve()
    }
    const tick=now=>{
      frame.t=Math.min(1,frame.t+Math.max(0,now-previous)*(fast||held?3.2:1)/ms)
      previous=now
      try{
        update?.(frame.t)
        render(now)
      }catch(error){finish=undefined;reject(error);return}
      if(frame.t===1)finish()
      else raf=requestAnimationFrame(tick)
    }
    raf=requestAnimationFrame(tick)
  })
}
function stop(){skip=true;finish?.()}
document.addEventListener('visibilitychange',()=>{
  if(document.hidden){held=false;stopAuto();stop()}
  music()
})
reduced.addEventListener('change',()=>{stop();render(performance.now())})
function banner(title,subtitle){
  $('banner').hidden=!title
  if(!title)delete $('banner').dataset.tier
  $('banner').firstElementChild.textContent=title
  $('banner').lastElementChild.textContent=subtitle
}

let funds,levels=[],idx=0,busy=true,retry=true,last,mode='BASE',offer
let remaining=0,timer
function controls(){
  const stake=levels[idx]
  const idle=!busy&&!retry&&!remaining
  $('pet').disabled=!idle
  $('spin').disabled=busy&&!playing||!!remaining&&!playing
  $('spin').dataset.state=playing?'skip':retry?'retry':'spin'
  $('spin').lastElementChild.textContent=playing?'Skip':retry?'Reconnect':'Spin'
  $('minus').disabled=!idle||idx===0
  $('plus').disabled=!idle||idx===levels.length-1
  $('feature').disabled=!idle||funds.amount<stake*prices.BONUS
  $('super').disabled=!idle||funds.amount<stake*prices.SUPER
  $('double').disabled=!idle
  $('double').setAttribute('aria-pressed',mode==='DOUBLE')
  $('replay').disabled=!idle||!last
  $('auto').disabled=!idle&&!remaining
  $('auto').classList.toggle('running',!!remaining)
  $('auto').textContent=remaining?'Stop · '+remaining:'Autoplay'
  if(funds){
    $('stake').textContent=money(stake*prices[mode])
    $('balance').textContent=money(funds.amount)+' '+funds.currency
    $('price').textContent=money(prices.BONUS*stake)
    $('superPrice').textContent=money(prices.SUPER*stake)
    $('doublePrice').textContent='Bet '+money(stake*prices.DOUBLE)
    if(!busy&&!retry&&funds.amount<stake*prices[mode])$('spin').disabled=true
  }
}
function adjust(change){
  if(busy||retry||remaining)return
  idx=Math.max(0,Math.min(idx+change,levels.length-1))
  controls()
  status('Base stake '+money(levels[idx])+' '+funds.currency)
  hint(mode==='DOUBLE'?'2% bonus chance · Bet ×1.5':'8 matching treats anywhere pay')
}
$('plus').onclick=()=>adjust(1)
$('minus').onclick=()=>adjust(-1)
$('double').onclick=()=>{mode=mode==='BASE'?'DOUBLE':'BASE'; adjust(0)}
function buy(key){
  offer=key
  $('offer').textContent=key==='SUPER'?'15 super spins · ×5 power':'15 free spins'
  $('cost').textContent='Spend '+money(prices[key]*levels[idx])+' '+funds.currency+' in test funds at a base stake of '+money(levels[idx])+'?'
  $('confirm').returnValue='no'
  $('confirm').showModal()
}
$('feature').onclick=()=>buy('BONUS')
$('super').onclick=()=>buy('SUPER')
$('cancel').onclick=()=>$('confirm').close('no')
$('yes').onclick=()=>{$('confirm').close('yes');run(offer)}
$('spin').onclick=()=>playing?stop():run(retry?'RESUME':mode)
$('replay').onclick=()=>run('REPLAY')

function stopAuto(){
  clearTimeout(timer)
  remaining=0
  controls()
}
$('auto').onclick=()=>{
  if(remaining){stopAuto();return}
  const cost=levels[idx]*prices[mode]
  $('seriesCost').textContent=(mode==='DOUBLE'?'Double chance · ':'')+money(cost)+' '+funds.currency+' in test funds per spin.'
  for(const button of document.querySelectorAll('[data-count]')){
    const count=Number(button.dataset.count)
    button.textContent=count+' spins'
    button.disabled=cost*count>funds.amount
    button.onclick=()=>{
      $('series').close()
      remaining=count
      run(mode)
    }
  }
  $('series').showModal()
}
$('cancelAuto').onclick=()=>$('series').close()
addEventListener('keydown',e=>{
  if(e.code!=='Space'||document.querySelector('dialog[open]')||e.ctrlKey||e.altKey||e.metaKey)return
  if(e.target.matches('button:focus-visible')&&e.target!==$('spin')&&!held)return
  e.preventDefault()
  if(e.repeat){held=true;return}
  if(!playing&&!$('spin').disabled)$('spin').click()
})
addEventListener('keyup',e=>{if(e.code==='Space')held=false})
addEventListener('blur',()=>{held=false;stopAuto()})

function record(round){
  const history=$('history')
  if(!history.children.length)history.replaceChildren()
  const row=document.createElement('div')
  const value=document.createElement('b')
  value.textContent=money(round.payout)
  row.append(round.mode,value)
  history.prepend(row)
  if(history.children.length>3)history.lastElementChild.remove()
}
function counter(amount){$('win').textContent='Win '+money(amount)}
function constellation(event){
  const runes=event.runes
  if(!/^[0-4]{5}$/.test(runes))throw Error('CONFIG')
  const count=Array.from(runes,r=>runes.split(r).length-1)
  const best=Math.max(...count)
  const win=best===5?1000:best===4?75:0
  if(event.win100!==win)throw Error('CONFIG')
  Array.from($('runes').children).forEach((el,i)=>{
    const id=Number(runes[i])
    el.textContent=['✦','☾','♢','☀','♛'][id]
    el.style.color=['#66f3ff','#fac2ff','#84ffc0','#ffde87','#ff957e'][id]
    el.classList.toggle('lit',count[i]>=4)
  })
  $('runes').setAttribute('aria-label','Constellation '+runes+' · ×'+win/100)
  return columns(parseInt(runes,5))
}
async function reveal(round,replay){
  playing=true
  skip=reduced.matches||document.hidden
  controls()
  decree('Let there be tuna!')
  let paid=0,total=15,power=0,broken=false
  counter(0)
  const credit=n=>Math.round(round.amount*n/100)
  const stars=round.state.at(-1)
  const order=constellation(stars)
  const events=round.state.slice(0,-1)
  function display(data){
    return {...data,board:arrange(data.board,order),tiles:data.tiles&&align(data.tiles,order)}
  }
  for(const event of events){
    let {board,orbs,kind,index,steps}=event
    const free=kind==='free'
    const extra=free&&board.split('S').length===4
    if(!free)power=kind==='gate'?event.power:0
    const title=free?'Free spin '+index+' / '+total:kind==='gate'?'Bonus unlocked':'Gates of Meowlympus'
    $('factor').textContent='×'+(power||1)
    hint(title)
    status(replay?'Replay · No debit':title)
    const tiles=Array.from(board,(id,i)=>({id,from:i-30}))
    if(!skip&&!free)sound('rush')
    await show(display({phase:'deal',board,tiles,orbs}),free?470:730)
    if(kind==='gate'||extra){
      if(extra)total+=5
      if(kind==='gate'){
        const gold=board.split('X').length-1
        const instant=[0,200,1000,5000,25000][gold]
        if(instant!==event.win100)throw Error('CONFIG')
        if(instant){
          counter(credit(paid+instant))
          banner('Gold cat flaps · ×'+instant/100,'+'+money(credit(instant)))
          if(!skip)sound('reward')
          await show(display({phase:'prize',board,orbs,tier:2}),1150)
        }
      }
      scene(true)
      decree('Release the 3 AM zoomies!')
      banner(extra?'Nine lives!':power?'Catnip storm · ×'+power:'The flap opens',extra?'+5 free spins':'15 free spins')
      if(!skip)sound('bolt')
      await show(display({phase:'prize',board,orbs}),1450)
      banner('','')
    }
    if(orbs.length){
      if(!skip&&canShowVase&&!broken&&event.power-power>=10&&steps.length){
        broken=true
        decree('What if I just…')
        const shown=arrange(board,order)
        const targets=Array.from(shown,(_,i)=>i).filter(i=>steps[0].symbols.includes(shown[i]))
        await knockOver(shown,orbs,targets)
      }else{
        if(!skip)sound('bolt')
        decree('Fear my static fur!')
      }
      hint('Purr power +'+orbs.join(' + '))
      await show(display({phase:'orb',board,orbs}),800,t=>{
        $('factor').textContent='×'+Math.max(1,Math.round(power+(event.power-power)*t*t))
      })
      power=event.power
    }
    let subtotal=0,depth=0
    for(const step of steps){
      const next=cascade(board,step)
      const award=Array.from(step.symbols).reduce((sum,id)=>{
        const n=board.split(id).length-1
        return sum+pays[id][n>=12?2:n>=10?1:0]
      },0)*Math.max(1,power)
      decree(depth?'Gravity still works.':'I knocked those off.')
      hint(next.removed.length+' treats · +'+money(credit(award)))
      if(!skip)sound('spark',Math.min(1.6,1+depth++*.09))
      const removed=next.removed.map(i=>i-i%6+order.indexOf(i%6))
      await show(display({phase:'clear',board,orbs,removed}),620,t=>counter(credit(paid+subtotal+award*t)))
      subtotal+=award
      board=next.board
      await show(display({phase:'fall',board,tiles:next.tiles,orbs}),450)
    }
    if(kind!=='gate'&&subtotal!==event.win100)throw Error('CONFIG')
    paid+=event.win100
    counter(credit(paid))
    if(free)await show(display({board,orbs}),200)
  }
  if(stars.win100){
    paid+=stars.win100
    counter(credit(paid))
    banner('Constellation · ×'+stars.win100/100,'+'+money(credit(stars.win100)))
    if(!skip)sound('spark')
    await show({board:frame.board,orbs:frame.orbs,phase:'prize',tier:1},1100)
    banner('','')
  }
  if(credit(paid)!==round.payout)throw Error('CONFIG')
  const amount=round.amount*prices[round.mode]
  const m=round.payout/amount
  if((m>=10||bonus)&&!skip){
    decree(m>=10?'A feast fit for me.':'So ends the prophecy.')
    hint('Round total')
    const label=m>=100?'Holy meow!':m>=50?'Meowga win':m>=10?'Big catch!':'Feature total'
    if(round.payout)sound('reward')
    const tier=m>=100?3:m>=50?2:m>=10?1:0
    if(tier)$('banner').dataset.tier=tier
    await show({board:frame.board,orbs:frame.orbs,phase:'prize',tier},1500+tier*340,t=>{
      banner(label,money(Math.round(round.payout*(1-(1-Math.min(1,t*1.6))**3)))+' '+funds.currency)
    })
  }
  banner('','')
  scene(false)
  frame={board:frame.board,orbs:frame.orbs,t:1}
  render(performance.now())
  counter(round.payout)
  const net=round.payout-amount
  const quips=['I meant to do that.','The dog did it.','Blame gravity.','My bowl is half empty.']
  decree(net>0?(m>=10?'A feast fit for me.':'Keep the change, mortal.'):net===0?'Balance in the universe.':quips[round.betID%quips.length])
  hint(events.length>1?'Free spins complete · '+total+' spins':stars.win100?'Constellation · ×'+stars.win100/100:paid?'Total win · ×'+round.payoutMultiplier:'8 matching treats anywhere pay')
  status((replay?'Replay · ':'')+'#'+round.betID+' · '+round.mode+' '+money(amount)+' · Net '+(net>0?'+':'')+money(net)+' '+funds.currency)
}
async function run(action){
  if(busy)return
  busy=true
  controls()
  try{
    if(action==='REPLAY'){
      await reveal(last,true)
      return
    }
    let result
    if(action==='RESUME'){
      status('Connecting…')
      const session=await client.authenticate()
      const modes=session.config.gameModes
      if(!Object.entries(prices).every(([name,cost])=>modes.some(m=>m.mode===name&&m.costMultiplier===cost)))throw Error('CONFIG')
      levels=session.config.betLevels
      idx=Math.min(idx,levels.length-1)
      funds=session.balance
      result=await client.resume() || session
      status('Hold Space for turbo')
    }else{
      status('Confirming round…')
      result=await client.play(action,levels[idx])
    }
    if(result.round){
      const round=result.round
      if(round.active||round.state?.at(-1)?.type!=='aether.runes'||round.state.length<2||
        !round.state.slice(0,-1).every(e=>e.type==='aether.v3'))throw Error('CONFIG')
      idx=Math.max(0,levels.indexOf(round.amount))
      if(round.state.length>2)remaining=0
      last=round
      await reveal(round,false)
      record(round)
    }
    funds=result.balance
    retry=false
  }catch(err){
    remaining=0
    scene(false)
    banner('','')
    retry=action==='RESUME'||!['ERR_VAL','ERR_IPB'].includes(err.message)
    const known={CONFIG:'Incompatible release',ERR_IPB:'Insufficient test funds',ERR_VAL:'Check the operator stake limits'}
    status(known[err.message]||'Unconfirmed · Reconnect to check the previous round')
  }finally{
    playing=busy=false
    if(remaining){
      remaining--
      if(document.hidden||funds.amount<levels[idx]*prices[mode])remaining=0
      if(remaining)timer=setTimeout(()=>run(mode),fast?340:850)
    }
    controls()
  }
}
try{
  const loaded=()=>{$('progress').value++}
  await Promise.all([ready,guardianReady,vaseReady.then(()=>{canShowVase=true},()=>{}),...['logo','day','night'].map(id=>$(id).decode())].map(job=>job.then(loaded)))
  const names=['Yarn','Mouse','Fish','Thread','Sushi','Paw','Milk','Tuna','Crown']
  for(const [id,tiers] of Object.entries(pays)){
    const icon=document.createElement('canvas')
    icon.width=icon.height=100
    icon.setAttribute('aria-label',names[id])
    sprite(icon.getContext('2d'),id,50,50,94)
    $('pays').append(icon)
    for(const pay of tiers){
      const value=document.createElement('span')
      value.textContent='×'+(pay/100).toFixed(2)
      $('pays').append(value)
    }
  }
  await graphics()
  loaded()
  resize()
  addEventListener('resize',resize)
  requestAnimationFrame(idle)
  $('loadText').textContent='Connecting to Tsada RGS…'
  busy=false
  await run('RESUME')
  loaded()
  $('loading').hidden=true
}catch{$('loadText').textContent='Unable to load the game. Relaunch from the lobby.'}
