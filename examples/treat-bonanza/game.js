import {connect} from './sdk.js'
import {cascade} from './cascade.js'
import {pays} from './pays.js'
import {ready,paint,overlay,burst,pawTest,sprite} from './scene.js'

const client=connect()
const $=id=>document.getElementById(id)
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const money=amount=>(amount/1e6).toFixed(2)
const status=text=>$('status').textContent=text
function hint(title='6+ of a kind pays',detail='Anywhere on the board'){
  $('hint').textContent=title
  $('detail').textContent=detail
}
let funds,levels=[],idx=0,last,job='loading',skip=false,retry=true
let audio,sound=false
$('sound').onclick=async()=>{
  try{
    audio??=new AudioContext()
    await audio.resume()
    sound=!sound
    if(sound)effect(660)
  }catch{sound=false}
  $('sound').setAttribute('aria-pressed',String(sound))
}
// Short one-shot candy pops and paw taps.
function effect(hz,duration=.104,end=hz*.5){
  if(!sound||skip||document.hidden)return
  const at=audio.currentTime,osc=audio.createOscillator(),volume=audio.createGain()
  osc.frequency.setValueAtTime(hz,at)
  osc.frequency.exponentialRampToValueAtTime(end,at+duration)
  volume.gain.setValueAtTime(.001,at)
  volume.gain.linearRampToValueAtTime(.09,at+.004)
  volume.gain.exponentialRampToValueAtTime(.001,at+duration)
  osc.connect(volume).connect(audio.destination)
  osc.start(at)
  osc.stop(at+duration)
}

for(let i=0;i<12;i++)$('meter').append(document.createElement('i'))
function meter(n){
  const filled=Math.min(12,n)
  $('meter').setAttribute('aria-valuenow',filled)
  Array.from($('meter').children).forEach((el,i)=>el.classList.toggle('lit',i<filled))
  $('count').textContent=filled+' / 12'
  $('goal').textContent=filled===12?'Free spin ready':'Clear 12 in one spin'
  document.body.classList.toggle('full',filled===12)
}
function controls(){
  const idle=!job&&!retry
  const playing=job==='spin'||job==='test'||job==='replay'
  const label=playing?'Skip':retry?'Retry':'Spin'
  $('spin').dataset.mode=label.toLowerCase()
  $('spin').querySelector('span').textContent=label
  $('spin').disabled=job?(!playing||skip):!retry&&funds.amount<levels[idx]
  $('less').disabled=!idle||idx===0
  $('more').disabled=!idle||idx===levels.length-1
  $('replay').disabled=!idle||!last
  $('info').disabled=!!job
  $('test').disabled=!idle
  if(funds){
    $('funds').textContent=money(funds.amount)+' '+funds.currency
    $('bet').textContent=money(levels[idx])
  }
}
function animate(duration,draw){
  if(skip||reduced.matches||document.hidden)return Promise.resolve()
  return new Promise(resolve=>{
    const start=performance.now()
    function frame(now){
      if(skip||reduced.matches||document.hidden)return resolve()
      const t=Math.min(1,Math.max(0,(now-start)/duration))
      draw(t)
      if(t<1)requestAnimationFrame(frame)
      else resolve()
    }
    requestAnimationFrame(frame)
  })
}

// Validate the recorded sequence and total before animating any award.
function decode(round){
  const state=round.state
  if(round.active||round.mode!=='BASE'||!levels.includes(round.amount)||
      !Array.isArray(state)||![1,2].includes(state.length))throw Error('CONFIG')
  let paid=0,count=0
  const servings=state.map(({type,board,steps,win100},index)=>{
    if(type!=='treat.v1'||!/^[0-5]{20}$/.test(board)||!Array.isArray(steps))throw Error('CONFIG')
    const start=board
    let total=0
    function matches(){
      return pays.map((_,s)=>board.split(s).length-1)
        .map((n,s)=>n>=6?String(s):'').join('')
    }
    const chain=steps.map(step=>{
      if(!step.symbols||step.symbols!==matches()||!/^[0-5]+$/.test(step.add))throw Error('CONFIG')
      const next=cascade(board,step,5)
      const award=Array.from(step.symbols).reduce((sum,s)=>
        sum+pays[s][Math.min(3,board.split(s).length-7)]*(index+1),0)
      if(!index)count+=next.removed.length
      total+=award
      board=next.board
      return {...next,award}
    })
    if(matches()||total!==win100)throw Error('CONFIG')
    paid+=total
    return {start,chain}
  })
  if((count>=12)!==(state.length===2)||round.amount*paid!==100*round.payout)throw Error('CONFIG')
  return servings
}

async function reveal(round,servings){
  let cleared=0,paid=0
  const credit=n=>money(round.amount*n/100)
  meter(0)
  $('win').textContent=credit(0)
  status(job==='replay'?'Free replay':'Spin win')
  for(const [index,{start,chain}] of servings.entries()){
    let board=start
    if(index){
      hint('Free spin','All wins pay double')
      $('goal').textContent='Double payouts'
      $('extra').hidden=false
      effect(230,.33,920)
      await animate(870,()=>{})
      $('extra').hidden=true
    }else hint()
    const deal=Array.from(board,(id,i)=>({id,from:i-20}))
    await animate(445,t=>paint(board,t,deal))
    paint(board)
    effect(120)
    for(const next of chain){
      const {removed,tiles,award}=next
      hint(removed.length+' symbols cleared',index?'Double payout':cleared>=12?'Free spin next':'This spin · '+(cleared+removed.length)+' total')
      effect(550,.16,930)
      await animate(405,t=>paint(board,t,null,removed,'+'+credit(award)))
      paid+=award
      $('win').textContent=credit(paid)
      paint(Array.from(board,(s,i)=>removed.includes(i)?' ':s).join(''))
      overlay(true)
      await animate(320,t=>burst(board,removed,t))
      overlay(false)
      if(!index){
        cleared+=removed.length
        meter(cleared)
        if(cleared>=12)hint('Free spin ready','After all cascades')
      }
      effect(265,.123,110)
      board=next.board
      await animate(290,t=>paint(board,t,tiles))
      paint(board)
    }
  }
  hint()
  if(servings.length===2)$('goal').textContent='Free spin complete'
  else if(cleared)$('goal').textContent='Resets next spin'
  status(job==='replay'?'Replay · no debit':'Last win')
  $('win').textContent=money(round.payout)
}

async function service(){
  const previous=$('status').textContent
  status('Free test')
  overlay(true)
  let tick=-1
  await animate(3600,t=>{
    const beat=pawTest(t)
    if(beat===tick)return
    tick=beat
    if(beat===6)effect(210,.22,50)
    else effect(380+beat*37,.09,110)
  })
  overlay(false)
  status(reduced.matches?'Paw test passed':previous)
}
async function run(action){
  if(job)return
  job=action
  skip=false
  controls()
  try{
    if(action==='test')return await service()
    if(action==='replay')return await reveal(last,decode(last))
    let result
    if(action==='login'){
      status('Connecting…')
      const session=await client.authenticate()
      if(!session.config.gameModes.some(m=>m.mode==='BASE'&&m.costMultiplier===1))throw Error('CONFIG')
      levels=session.config.betLevels
      idx=Math.min(idx,levels.length-1)
      result=await client.resume()||session
      status('Last win')
    }else{
      status('Confirming…')
      result=await client.play('BASE',levels[idx])
      if(!result.round)throw Error('CONFIG')
    }
    funds=result.balance
    retry=false
    if(result.round){
      const servings=decode(result.round)
      last=result.round
      idx=levels.indexOf(last.amount)
      job='spin'
      controls()
      await reveal(last,servings)
    }
  }catch(err){
    retry=action==='login'||!['ERR_IPB','ERR_VAL'].includes(err.message)
    status(({ERR_IPB:'Low balance',ERR_VAL:'Bet unavailable',CONFIG:'Release mismatch'})[err.message]||'Reconnect to check')
  }finally{
    overlay(false)
    $('extra').hidden=true
    job=''
    skip=false
    controls()
  }
}
$('spin').onclick=()=>{
  if(job){skip=true;controls()}
  else run(retry?'login':'spin')
}
$('less').onclick=()=>{idx--;controls()}
$('more').onclick=()=>{idx++;controls()}
$('test').onclick=()=>run('test')
$('replay').onclick=()=>run('replay')
$('info').onclick=()=>$('rules').showModal()
$('close').onclick=()=>$('rules').close()
document.addEventListener('visibilitychange',()=>{if(document.hidden&&job)skip=true})
document.addEventListener('keydown',e=>{
  if(e.code!=='Space'||$('rules').open||(!job&&e.target.closest('button')))return
  e.preventDefault()
  if(!e.repeat)$('spin').click()
})
try{
  await Promise.all([ready,$('logo').decode()])
  pays.forEach((row,id)=>{
    const tr=$('pays').insertRow(),icon=document.createElement('canvas')
    icon.width=icon.height=90
    icon.setAttribute('aria-label',['Star','Gummy fish','Paw heart','Macaron','Candy','Doughnut'][id])
    sprite(icon.getContext('2d'),id,45,45,85)
    tr.insertCell().append(icon)
    for(const v of row)tr.insertCell().textContent='×'+(v/100).toFixed(2)
  })
  meter(0)
  paint('14530203145204231052')
  job=''
  await run('login')
}catch{status('Reload game')}
