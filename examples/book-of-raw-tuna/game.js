import {connect} from './sdk.js'
import config from './pays.js'
import {ready,rules,paint,pieces,feast,showStage,unlock} from './scene.js'

const {lines,pays,costs}=config
const client=connect()
const $=id=>document.getElementById(id)
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const money=amount=>(amount/1e6).toFixed(2)
const status=message=>$('status').textContent=message
const hint=message=>$('ticker').textContent=message
let funds,levels=[],idx=0,last,job='loading',skip=false,retry=true
let board='125430671325407'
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
// Short mechanical clicks, temple and pull-tab effects.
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
  $('buy').disabled=!idle||funds.amount<levels[idx]*costs.EXPEDITION
  $('auto').disabled=!remaining&&(!idle||funds.amount<bet)
  $('auto').textContent=remaining?'Stop':'Auto'
  if(funds){
    $('funds').textContent=money(funds.amount)+' '+funds.currency
    $('bet').textContent=money(bet)
    $('price').textContent=money(levels[idx]*costs.EXPEDITION)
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

// The server settles the whole round. Verify every line and the three
// inherited routes before showing either live play or a replay.
function decode(round){
  if(round.active||!Object.hasOwn(costs,round.mode)||!levels.includes(round.amount)||
     ![1,4].includes(round.state.length)||
     (round.mode==='EXPEDITION'&&round.state.length!==4))throw Error('CONFIG')
  let paid=0,routes=[]
  const spins=round.state.map(({type,board,win100},i)=>{
    if(type!=='tuna.v1'||!/^[0-8]{15}$/.test(board))throw Error('CONFIG')
    const wilds=i?routes[i-1].slice(1,4):[]
    for(let k=0;k<15;k++){
      if((board[k]==='8')!==wilds.includes(k))throw Error('CONFIG')
    }
    const hits=[],won=[]
    let total=0
    for(const line of lines){
      const path=Array.from(line,(y,x)=>5*Number(y)+x)
      const first=board[path[0]]
      let n=1
      while(n<5&&[first,'8'].includes(board[path[n]]))n++
      if(n>=3){
        hits.push(path.slice(0,n))
        won.push(path)
        total+=pays[first][n-3]
      }
    }
    if(!i){
      routes=won
      if(routes.length>3||((routes.length===3)!==(round.state.length===4)))throw Error('CONFIG')
    }
    if(total!==win100)throw Error('CONFIG')
    paid+=win100
    return {board,hits,wilds,win100,routes}
  })
  if(round.amount*paid!==100*round.payout)throw Error('CONFIG')
  return spins
}

async function reveal(round,spins){
  let subtotal=0
  const credit=n=>money(round.amount*n/100)
  status(job==='replay'?'Replay':'Win')
  $('win').textContent='—'
  pieces(0)
  for(const [i,spin] of spins.entries()){
    const {hits,win100,wilds,routes}=spin
    const previous=board
    board=spin.board
    hint(i?'Free spin '+i+' / 3 · Follow the fishbones':
      job==='replay'?'Free replay':'7 lines · Match 3+ from the left')
    document.body.classList.toggle('bonus',i>0)
    if(i)pieces(3,i)
    let stop=0
    await animate(910,t=>{
      paint(board,{previous,t,pins:wilds})
      if(t>=.78+stop*.055&&stop<5){effect(132,.08,44);stop++}
    })
    paint(board)
    if(hits.length){
      let mark=0
      await animate(i?1080:620+hits.length*310,t=>{
        if(!i&&t*hits.length>=mark&&mark<hits.length){
          mark++
          pieces(mark)
          effect(780,.15,1130)
          hint(mark+' / 3 fragments · '+credit(win100)+' won')
        }
        if(i&&!mark){mark++;effect(510,.25,1390)}
        paint(board,{hits,t})
        $('win').textContent=credit(subtotal+t*win100)
      })
    }
    subtotal+=win100
    $('win').textContent=credit(subtotal)
    paint(board,{hits})
    if(!i)pieces(hits.length)
    if(!i&&spins.length===4){
      hint('Recipe complete · 3 free spins')
      showStage(true)
      effect(145,.44,680)
      await animate(2150,t=>unlock(routes,t))
      showStage(false)
    }
  }
  if((spins.length>1||subtotal>=1000)&&!reduced.matches&&!skip){
    const panel=$('result')
    panel.firstElementChild.textContent=spins.length>1?'Expedition total':'Golden catch'
    panel.lastElementChild.textContent=credit(subtotal)
    panel.hidden=false
    effect(360,.37,1210)
    await animate(1550,t=>panel.style.opacity=String(Math.min(1,t*6,(1-t)*9)))
    panel.hidden=true
  }
  const count=spins[0].hits.length
  pieces(count)
  document.body.classList.remove('bonus')
  hint(spins.length>1?'Expedition complete · 3 free spins':count?
    count+' / 3 fragments · Resets next spin':'3 winning lines in one spin unlock the recipe')
  status(job==='replay'?'Free replay':'Last win')
  $('win').textContent=money(round.payout)
}

async function service(){
  const before=$('ticker').textContent
  hint('Free preview · The first can of tuna')
  showStage(true)
  let cue=0
  const cues=[[.05,1250,.09,140],[.13,180,.33,1280],[.35,420,.15,80],
    [.42,730,.18,350],[.51,560,.15,170],[.64,100,.37,47],[.81,1220,.18,760]]
  if(reduced.matches){
    feast(1)
    for(let i=0;i<45&&!skip;i++)await new Promise(r=>setTimeout(r,50))
  }else await animate(5400,t=>{
    feast(t)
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
      hint('3 winning lines in one spin unlock the recipe')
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
const book=$('test')
let pull
book.onpointerdown=e=>{
  if(book.disabled||!e.isPrimary||e.button!==0)return
  book.setPointerCapture(e.pointerId)
  pull=e.clientY
}
book.onpointermove=e=>{
  if(pull===undefined||!e.isPrimary)return
  const d=Math.min(32,Math.max(-32,e.clientY-pull))
  book.firstElementChild.style.translate='0 '+d+'px'
}
function release(){
  pull=undefined
  book.firstElementChild.style.translate=''
}
book.onpointercancel=release
book.onlostpointercapture=release
book.onclick=()=>run('test')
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
  $('title').textContent=buy?'Buy expedition?':'Autoplay'
  $('cost').textContent=buy?
    'Spend '+money(stake*costs.EXPEDITION)+' '+funds.currency+' in test funds for an opening board and three free spins at a bet of '+money(stake)+'? The payout can be less than the cost.':
    'Each spin costs '+money(stake)+' '+funds.currency+'. Stops on a bonus, insufficient funds, an error or loss of focus. Stop cancels future spins.'
  $('options').replaceChildren()
  for(const n of buy?[1]:[5,10,25]){
    const button=document.createElement('button')
    button.textContent=buy?'Buy bonus':n+' spins'
    button.onclick=()=>{
      $('choice').close()
      if(!buy)remaining=n
      run(buy?'EXPEDITION':mode)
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
  pieces(0)
  job=''
  run('login')
}).catch(()=>hint('Artwork unavailable · Reload to retry'))
