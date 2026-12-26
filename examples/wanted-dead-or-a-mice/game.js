import {connect} from './sdk.js'
import config from './pays.js'
import {ready,rules,paint,chase,showStage,showdown} from './scene.js'

const {lines,pays,costs}=config
const client=connect()
const $=id=>document.getElementById(id)
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const money=amount=>(amount/1e6).toFixed(2)
const status=message=>$('status').textContent=message
const hint=message=>$('ticker').textContent=message
let funds,levels=[],idx=0,last,job='loading',skip=false,retry=true
let board='132470651234706'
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
// Short mechanical clicks, laser and ricochet effects.
function effect(hz,duration=.104,end=hz*.5){
  if(!sound||skip||document.hidden||audio.state!=='running')return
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

const mode='BASE'
let remaining=0,timer,fast=false,held=false
function controls(){
  const idle=!job&&!retry&&!remaining
  const playing=['spin','test','replay'].includes(job)
  const label=playing?'Skip':retry?'Retry':'Spin'
  $('spin').dataset.mode=label.toLowerCase()
  $('spin').querySelector('span').textContent=label
  const bet=levels[idx]*costs[mode]
  $('spin').disabled=job?(!playing||skip):!retry&&(!idle||funds.amount<bet)
  $('less').disabled=!idle||idx===0
  $('more').disabled=!idle||idx===levels.length-1
  $('replay').disabled=!idle||!last
  $('info').disabled=!!job||!!remaining
  $('test').disabled=!idle
  $('buy').disabled=!idle||funds.amount<levels[idx]*costs.DUEL
  $('auto').disabled=!remaining&&(!idle||funds.amount<bet)
  $('auto').textContent=remaining?'Stop':'Auto'
  if(funds){
    $('funds').textContent=money(funds.amount)+' '+funds.currency
    $('bet').textContent=money(bet)
    $('price').textContent=money(levels[idx]*costs.DUEL)
  }
}
function animate(duration,draw){
  if(skip||reduced.matches||document.hidden)return Promise.resolve()
  return new Promise(resolve=>{
    let t=0,prev=performance.now()
    function frame(now){
      if(skip||reduced.matches||document.hidden)return resolve()
      const rate=job!=='test'&&(fast||held)?3:1
      t=Math.min(1,t+Math.max(0,now-prev)*rate/duration)
      prev=now
      draw(t)
      if(t<1)requestAnimationFrame(frame)
      else resolve()
    }
    requestAnimationFrame(frame)
  })
}

// Only display a complete settled round whose symbols and awards reconcile.
function decode(round){
  if(round.active||!Object.hasOwn(costs,round.mode)||!levels.includes(round.amount)||
     round.state.length!==1)throw Error('CONFIG')
  const {type,board,tracks,duel,win100}=round.state[0]
  if(type!=='saloon.v1'||!/^[0-7]{15}$/.test(board)||![0,2].includes(tracks.length)||
      tracks.some(path=>path.length!==3||path.some((v,i)=>![0,1,2].includes(v)||
        (i&&Math.abs(v-path[i-1])>1))))throw Error('CONFIG')
  const meet=tracks.length===2&&tracks[0][2]===tracks[1][2]
  if(!!duel!==meet||(!duel&&round.mode==='DUEL'))throw Error('CONFIG')
  const hits=[]
  let total=0
  for(const path of lines){
    const cells=Array.from(path,(r,i)=>Number(r)*5+i)
    const s=board[cells[0]]
    let n=1
    while(n<5&&board[cells[n]]===s)n++
    if(n>=3){
      hits.push(cells.slice(0,n))
      total+=pays[s][n-3]
    }
  }
  if(duel){
    const [pot,a,b]=duel
    if(total||duel.length!==3||![1,2,4].includes(pot)||a===b||
       ![a,b].every(v=>[1,2,3,5,8,10,20,50,100].includes(v)))throw Error('CONFIG')
    total=100*pot*Math.max(a,b)
  }
  if(total!==win100||round.amount*total!==100*round.payout)throw Error('CONFIG')
  return {next:board,hits,tracks,duel}
}

async function reveal(round,{next,hits,tracks,duel}){
  const previous=board
  board=next
  const amount=money(round.payout)
  status(job==='replay'?'Replay':'Win')
  $('win').textContent='—'
  hint(job==='replay'?'Replay · No charge':'High noon at the saloon')
  let stopped=0
  await animate(910,t=>{
    paint(board,{previous,t})
    if(t>=.78+stopped*.055&&stopped<5){effect(142,.09,38);stopped++}
  })
  paint(board)
  if(tracks.length){
    hint('Follow the tracks')
    let beat=0
    await animate(duel?1400:1050,t=>{
      paint(board,{paths:tracks,progress:Math.min(1,t*1.5),pot:duel?.[0]})
      if(t>=beat*.23&&beat<3){beat++;effect(220,.11,76)}
    })
  }
  let message='5 lines · Match 3+ from the left'
  if(duel){
    const [pot,a,b]=duel
    const high=Math.max(a,b)
    message=(a>b?'Sheriff':'Outlaw')+' wins · '+pot+' × '+high+' = '+(pot*high)+' bets'
    hint('Tracks meet · Bounty duel')
    showStage(true)
    let draw=false,won=false
    await animate(3690,t=>{
      showdown(duel,t,amount)
      if(!draw&&t>.41){draw=true;effect(1350,.26,69)}
      if(!won&&t>.61){won=true;effect(410,.36,1650);hint(message)}
    })
    showStage(false)
  }else if(hits.length){
    message=hits.length===1?'1 winning line':hits.length+' winning lines'
    hint(message)
    effect(390,.21,1240)
    await animate(890,t=>{
      paint(board,{hits,t})
      $('win').textContent=money(round.payout*t)
    })
  }else if(tracks.length)message='Trails split · No duel'
  if(!duel&&round.payout>=10*round.amount&&!skip&&!reduced.matches){
    const banner=$('result')
    banner.firstElementChild.textContent='Big haul'
    banner.lastElementChild.textContent=amount
    banner.hidden=false
    await animate(1370,t=>banner.style.opacity=String(Math.min(1,t*7,(1-t)*9)))
    banner.hidden=true
  }
  paint(board,{hits,paths:duel?tracks:[],pot:duel?.[0]})
  hint(message)
  status(job==='replay'?'Free replay':'Last win')
  $('win').textContent=amount
}

async function service(){
  const before=$('ticker').textContent
  hint('Free preview · Follow the red dot')
  showStage(true)
  let cue=0
  const cues=[[.05,1230,.3,399],[.22,160,.26,800],[.52,150,.15,36],[.74,570,.22,127]]
  if(reduced.matches){
    chase(1)
    for(let i=0;i<38&&!skip;i++)await new Promise(r=>setTimeout(r,50))
  }else await animate(4600,t=>{
    chase(t)
    if(cue<cues.length&&t>=cues[cue][0])effect(...cues[cue++].slice(1))
  })
  hint(before)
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
      if(!Object.entries(costs).every(([key,price])=>session.config.gameModes.some(m=>m.mode===key&&m.costMultiplier===price)))throw Error('CONFIG')
      levels=session.config.betLevels
      idx=Math.min(idx,levels.length-1)
      result=await client.resume()||session
      status('Last win')
      hint('5 lines · Match 3+ from the left')
    }else{
      status('Confirming…')
      result=await client.play(action,levels[idx])
      if(!result.round)throw Error('CONFIG')
    }
    funds=result.balance
    retry=false
    if(result.round){
      const outcome=decode(result.round)
      if(outcome.duel)remaining=0
      last=result.round
      idx=levels.indexOf(last.amount)
      job='spin'
      controls()
      await reveal(last,outcome)
    }
  }catch(err){
    remaining=0
    retry=action==='login'||!['ERR_IPB','ERR_VAL'].includes(err.message)
    status(({ERR_IPB:'Low balance',ERR_VAL:'Bet unavailable',CONFIG:'Release mismatch'})[err.message]||'Reconnect to check')
  }finally{
    showStage(false)
    $('result').hidden=true
    job=''
    skip=false
    if(remaining){
      remaining--
      if(document.hidden||funds.amount<levels[idx]*costs[mode])remaining=0
      if(remaining)timer=setTimeout(()=>run(mode),fast?370:870)
    }
    controls()
  }
}
$('spin').onclick=()=>{
  if(job){skip=true;controls()}
  else run(retry?'login':mode)
}
$('less').onclick=()=>{idx--;controls()}
$('more').onclick=()=>{idx++;controls()}
$('test').onclick=()=>run('test')
$('replay').onclick=()=>run('replay')
$('info').onclick=()=>$('rules').showModal()
$('close').onclick=()=>$('rules').close()
$('fast').onclick=()=>{
  fast=!fast
  $('fast').setAttribute('aria-pressed',fast)
}
function stop(){
  remaining=0
  clearTimeout(timer)
  held=false
  controls()
}
function choice(buy){
  const stake=levels[idx]
  $('title').textContent=buy?'Buy a duel?':'Autoplay'
  $('cost').textContent=buy?
    'Spend '+money(stake*costs.DUEL)+' '+funds.currency+' in test funds for one duel at a bet of '+money(stake)+'? The payout can be less than the cost.':
    'Each spin costs '+money(stake)+' '+funds.currency+'. Stops on a duel, insufficient funds, an error or loss of focus. Stop cancels future spins.'
  $('options').replaceChildren()
  for(const n of buy?[1]:[5,10,25]){
    const button=document.createElement('button')
    button.textContent=buy?'Buy duel':n+' spins'
    button.onclick=()=>{
      $('choice').close()
      if(!buy)remaining=n
      run(buy?'DUEL':mode)
    }
    $('options').append(button)
  }
  $('choice').showModal()
  $('cancel').focus()
}
$('cancel').onclick=()=>$('choice').close()
$('buy').onclick=()=>choice(true)
$('auto').onclick=()=>remaining?stop():choice(false)
window.addEventListener('blur',stop)
document.addEventListener('visibilitychange',()=>{
  if(document.hidden){stop();if(job)skip=true}
})
document.addEventListener('keyup',e=>{if(e.code==='Space')held=false})
document.addEventListener('keydown',e=>{
  if(e.code!=='Space'||document.querySelector('dialog[open]')||
      (e.target.closest('button')&&e.target.id!=='spin'))return
  e.preventDefault()
  if(e.repeat){held=true;return}
  if(!job)$('spin').click()
  else if(job==='test')$('spin').click()
  else held=true
})
ready.then(()=>{
  paint(board)
  rules()
  job=''
  run('login')
}).catch(()=>hint('Artwork unavailable · Reload to retry'))
