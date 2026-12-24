import {connect} from './sdk.js'
import {cascade} from './cascade.js'
import {ready,sprite,guardian,paint} from './art.js'
import {pays} from './rules.js'

const $=id=>document.getElementById(id)
const grid=$('grid').getContext('2d')
const owl=$('guardian').getContext('2d')
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const query=new URLSearchParams(location.search)
if(self===top)history.replaceState(null,'',location.pathname)
const client=connect(location.protocol==='https:'?'https://tsadargs.com':'http://127.0.0.1:18089',
  query.get('sessionID'),'storm-of-aether')
const status=s=>$('status').textContent=s
const money=units=>(units/1e6).toFixed(2)
const sound={sky:new Audio(),spark:new Audio(),bolt:new Audio()}
let enabled=false, fast=false
function playSound(key){
  if(!enabled)return
  const track=sound[key]
  if(!track.src)track.src='./assets/'+key+'.mp3'
  track.loop=key==='sky'
  track.volume=track.loop?.16:.45
  track.currentTime=0
  track.play().catch(()=>{})
}
$('audio').onclick=()=>{
  enabled=!enabled
  $('audio').setAttribute('aria-pressed',enabled)
  if(enabled)playSound('sky')
  else Object.values(sound).forEach(s=>s.pause())
}
$('fast').onclick=()=>{
  fast=!fast
  $('fast').setAttribute('aria-pressed',fast)
}
$('info').onclick=()=>$('rules').showModal()
const intro='20361S'+'745028'+'1S8734'+'862570'+'304156'
let frame={board:intro,t:1}, lastTick=-1
let playing=false,skip=false,finish
function render(now){
  const time=reduced.matches?0:now/1000
  guardian(owl,time,frame.phase==='orb'||frame.phase==='clear'?Math.sin(frame.t*Math.PI):0)
  paint(grid,frame,time)
}
function idle(now){
  if(!playing && !reduced.matches && now-lastTick>50){
    render(now)
    lastTick=now
  }
  requestAnimationFrame(idle)
}
function show(data,ms){
  frame=data
  if(skip || document.hidden || reduced.matches){
    frame.t=1
    return
  }
  return new Promise(resolve=>{
    let raf
    const start=performance.now()
    const duration=fast?ms*.32:ms
    finish=()=>{
      cancelAnimationFrame(raf)
      frame.t=1
      finish=undefined
      resolve()
    }
    const tick=now=>{
      frame.t=Math.min(1,Math.max(0,(now-start)/duration))
      try{render(now)}catch{stop();return}
      if(frame.t===1)finish()
      else raf=requestAnimationFrame(tick)
    }
    raf=requestAnimationFrame(tick)
  })
}
function stop(){
  skip=true
  finish?.()
}
document.addEventListener('visibilitychange',()=>{
  if(document.hidden){stop();sound.sky.pause()}
  else if(enabled)sound.sky.play().catch(()=>{})
})
reduced.addEventListener('change',stop)
function banner(title,subtitle){
  $('banner').hidden=!title
  $('banner').firstElementChild.textContent=title
  $('banner').lastElementChild.textContent=subtitle
}

let funds,levels=[],idx=0,busy=true,retry=true,last
function controls(){
  const stake=levels[idx]
  const idle=!busy&&!retry
  $('spin').disabled=busy&&!playing
  $('spin').dataset.state=playing?'skip':retry?'retry':'spin'
  $('spin').lastElementChild.textContent=playing?'Skip':retry?'Reconnect':'Spin'
  $('minus').disabled=!idle||idx===0
  $('plus').disabled=!idle||idx===levels.length-1
  $('feature').disabled=!idle||funds.amount<stake*10
  $('replay').disabled=!idle||!last
  if(funds){
    $('stake').textContent=money(stake)
    $('balance').textContent=money(funds.amount)+' '+funds.currency
    $('price').textContent=money(10*stake)+' '+funds.currency
  }
}
function adjust(change){
  if(busy||retry)return
  idx=Math.max(0,Math.min(idx+change,levels.length-1))
  controls()
  status('8 matching relics anywhere pay')
}
$('plus').onclick=()=>adjust(1)
$('minus').onclick=()=>adjust(-1)
$('feature').onclick=()=>{
  $('cost').textContent='Spend '+money(10*levels[idx])+' '+funds.currency+' in test funds for 15 spins at a base stake of '+money(levels[idx])+'?'
  $('confirm').returnValue='no'
  $('confirm').showModal()
}
$('closeRules').onclick=()=>$('rules').close()
$('cancel').onclick=()=>$('confirm').close('no')
$('yes').onclick=()=>$('confirm').close('yes')
$('confirm').onclose=()=>{if($('confirm').returnValue==='yes')run('BONUS')}
$('spin').onclick=()=>playing?stop():run(retry?'RESUME':'BASE')
$('replay').onclick=()=>run('REPLAY')

async function reveal(round,replay){
  playing=true
  skip=reduced.matches || document.hidden
  controls()
  let paid=0
  $('win').textContent='0.00'
  for(const event of round.state){
    let {board,orb,factor,kind,index,steps}=event
    const free=kind==='free'
    const title=free?'Free spin '+index+' / 15':kind==='gate'?'Bonus unlocked':'Storm of Aether'
    $('factor').textContent='×'+factor
    status(title)
    const tiles=Array.from(board,(id,i)=>({id,from:i-30}))
    await show({phase:'deal',board,tiles,orb},free?440:730)
    if(kind==='gate'){
      banner(board.includes('X')?'Super portal · ×2':'Portal open','15 free spins')
      if(!skip)playSound('bolt')
      await show({phase:'prize',board},1500)
      banner('','')
    }
    if(orb){
      if(!skip)playSound('bolt')
      status(title+' · Storm power ×'+orb)
      await show({phase:'orb',board,orb},520)
    }
    for(const step of steps){
      const next=cascade(board,step)
      status(title+' · '+next.removed.length+' relics · ×'+pays[step.symbol]/100+' × '+factor)
      if(!skip)playSound('spark')
      await show({phase:'clear',board,orb,removed:next.removed},620)
      board=next.board
      await show({phase:'fall',board,tiles:next.tiles,orb},450)
    }
    paid+=event.win100
    $('win').textContent=money(round.amount*paid/100)
    if(free)await show({board,orb},200)
  }
  const m=round.payoutMultiplier
  if(m>=10 && !skip){
    banner(m>=100?'Epic win':m>=50?'Mega win':'Big win',money(round.payout)+' '+funds.currency)
    await show({...frame,phase:'prize'},1650)
    banner('','')
  }
  frame={board:frame.board,orb:frame.orb,t:1}
  render(performance.now())
  $('win').textContent=money(round.payout)
  const amount=round.amount*(round.mode==='BONUS'?10:1)
  const net=round.payout-amount
  status((replay?'Replay · ':'')+'#'+round.betID+' · '+(round.mode==='BONUS'?'Bonus':'Spin')+' '+money(amount)+' · Net '+(net>0?'+':'')+money(net)+' '+funds.currency)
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
      if(![['BASE',1],['BONUS',10]].every(([name,cost])=>modes.some(m=>m.mode===name&&m.costMultiplier===cost)))throw Error('CONFIG')
      levels=session.config.betLevels
      idx=Math.min(idx,levels.length-1)
      funds=session.balance
      result=await client.resume() || session
      status('8 matching relics anywhere pay')
    }else{
      status('Confirming round…')
      result=await client.play(action,levels[idx])
    }
    if(result.round){
      const round=result.round
      if(round.active||!round.state?.every(e=>e.type==='aether.v1'))throw Error('CONFIG')
      idx=Math.max(0,levels.indexOf(round.amount))
      last=round
      await reveal(round,false)
    }
    funds=result.balance
    retry=false
  }catch(err){
    retry=action==='RESUME'||!['ERR_VAL','ERR_IPB'].includes(err.message)
    const known={CONFIG:'Incompatible release',ERR_IPB:'Insufficient test funds',ERR_VAL:'Check the operator stake limits'}
    status(known[err.message]||'Unconfirmed · Reconnect to check the previous round')
  }finally{
    playing=busy=false
    controls()
  }
}
try{
  await ready
  const names=['Heart','Emerald','Drop','Star','Moon','Feather','Lantern','Scarab','Owl']
  for(const [id,pay] of Object.entries(pays)){
    const row=document.createElement('div')
    const icon=document.createElement('canvas')
    icon.width=icon.height=100
    icon.setAttribute('aria-label',names[id])
    sprite(icon.getContext('2d'),id,50,50,94)
    row.append(icon,'×'+(pay/100).toFixed(2))
    $('pays').append(row)
  }
  render(0)
  requestAnimationFrame(idle)
  busy=false
  run('RESUME')
}catch{status('Unable to load the game art. Relaunch from the lobby.')}
