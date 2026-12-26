import {connect} from './sdk.js'
import config from './pays.js'
import {ready,rules,paint,evidence,showStage,loop} from './scene.js'

const {pays,costs}=config
const client=connect()
const $=id=>document.getElementById(id)
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const money=amount=>(amount/1e6).toFixed(2)
const status=message=>$('status').textContent=message
const hint=message=>$('ticker').textContent=message
let funds,levels=[],idx=0,last,job='loading',skip=false,retry=true
let board='412305140231'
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
// Short mechanical clicks, rewind and relay effects.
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
  $('buy').disabled=!idle||funds.amount<levels[idx]*costs.LOOP
  $('auto').disabled=!remaining&&(!idle||funds.amount<bet)
  $('auto').textContent=remaining?'Stop':'Auto'
  if(funds){
    $('funds').textContent=money(funds.amount)+' '+funds.currency
    $('bet').textContent=money(bet)
    $('price').textContent=money(levels[idx]*costs.LOOP)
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

function decode(round){
  if(round.active||!Object.hasOwn(costs,round.mode)||!levels.includes(round.amount)||
     ![1,2].includes(round.state.length)||
     (round.mode==='LOOP'&&round.state.length!==2))throw Error('CONFIG')
  let paid=0
  const laps=round.state.map(({type,board,win100},i)=>{
    if(type!=='watch.v1'||typeof board!=='string'||!/^[0-5]{12}$/.test(board))throw Error('CONFIG')
    const lines=board.match(/.../g)
    const locked=lines.every(line=>line.includes('5'))
    if(locked!==(round.state.length===2)||
       (i&&[...board].some((v,k)=>(v==='5')!==(round.state[0].board[k]==='5'))))throw Error('CONFIG')
    const factor=i?3:1
    const awards=lines.map(line=>{
      const normal=line.replaceAll('5','')
      if(normal.length<2)throw Error('CONFIG')
      return [...normal].every(v=>v===normal[0])?factor*pays[normal[0]]:0
    })
    if(awards.reduce((a,b)=>a+b,0)!==win100)throw Error('CONFIG')
    paid+=win100
    return {board,awards,win100,factor}
  })
  if(round.amount*paid!==100*round.payout)throw Error('CONFIG')
  return laps
}

async function reveal(round,laps){
  let subtotal=0
  const credit=n=>money(round.amount*n/100)
  status(job==='replay'?'Replay':'Win')
  $('win').textContent='—'
  for(const [i,lap] of laps.entries()){
    if(i){
      document.body.classList.add('bonus')
      hint('All four paws stay · Next lap pays ×3')
      showStage(true)
      effect(170,.42,960)
      await animate(1650,loop)
      showStage(false)
    }
    board=lap.board
    const awards=lap.awards.map(n=>n?credit(n):'')
    hint(i?'Extra lap · Triple wins':job==='replay'?'Free replay':'Match three in any room')
    let click=0
    await animate(1730,t=>{
      if(click<4&&t>=(1+.7*click)/3.1){effect(184,.11,64);click++}
      paint(board,awards,lap.factor,t)
    })
    paint(board,awards,lap.factor)
    if(lap.win100){
      effect(290,.14,720)
      await animate(620,t=>$('win').textContent=credit(subtotal+lap.win100*t))
    }
    subtotal+=lap.win100
    $('win').textContent=credit(subtotal)
    if(laps.length===2)await animate(570,()=>{})
  }
  if(subtotal>=500&&!reduced.matches&&!skip){
    const panel=$('result')
    panel.firstElementChild.textContent=laps.length>1?'Loop total':'Caught on tape'
    panel.lastElementChild.textContent=credit(subtotal)
    panel.hidden=false
    effect(380,.32,1090)
    await animate(1540,t=>panel.style.opacity=String(Math.min(1,t*6,(1-t)*9)))
    panel.hidden=true
  }
  hint(laps.length===2?'First lap '+credit(laps[0].win100)+' · ×3 lap '+credit(laps[1].win100):
    'One paw per camera unlocks a ×3 lap')
  status(job==='replay'?'Free replay':'Last win')
  $('win').textContent=money(round.payout)
}
async function service(){
  const before=$('ticker').textContent
  showStage(true)
  hint('Free preview · 03:33:03')
  if(reduced.matches){
    evidence(1)
    for(let i=0;i<42&&!skip;i++)await new Promise(r=>setTimeout(r,50))
  }else{
    let next=0
    const hits=[.03,.095,.16,.225,.29,.32,.76]
    await animate(5250,t=>{
      if(t>=hits[next]){
        if(next===6){effect(150,.25,40);effect(1090,.32,70)}
        else effect(next===5?840:260,.075,100)
        next++
      }
      evidence(t)
    })
  }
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
      hint('One paw per camera unlocks a ×3 lap')
    }else{
      status('Confirming…')
      result=await client.play(action,levels[idx])
      if(!result.round)throw Error('CONFIG')
    }
    funds=result.balance
    retry=false
    if(result.round){
      const outcome=decode(result.round)
      if(outcome.length>1)remaining=0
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
    document.body.classList.remove('bonus')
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
  $('title').textContent=buy?'Buy night loop?':'Autoplay'
  $('cost').textContent=buy?
    'Spend '+money(stake*costs.LOOP)+' '+funds.currency+' in test funds for an opening lap and a ×3 lap at a bet of '+money(stake)+'? The payout can be less than the cost.':
    'Each spin costs '+money(stake)+' '+funds.currency+'. Stops on a bonus, insufficient funds, an error or loss of focus. Stop cancels future spins.'
  $('options').replaceChildren()
  for(const n of buy?[1]:[5,10,25]){
    const button=document.createElement('button')
    button.textContent=buy?'Buy Loop':n+' spins'
    button.onclick=()=>{
      $('choice').close()
      if(!buy)remaining=n
      run(buy?'LOOP':mode)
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
