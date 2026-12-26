import {connect} from './sdk.js'
import config from './pays.js'
import {ready,rules,paint,meter,drums,showStage,conduct,encore} from './scene.js'

const {pays,costs}=config
const client=connect()
const $=id=>document.getElementById(id)
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const money=amount=>(amount/1e6).toFixed(2)
const status=message=>$('status').textContent=message
const hint=message=>$('ticker').textContent=message
let funds,levels=[],idx=0,last,job='loading',skip=false,retry=true
let board='012435350214421503135042204351'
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
// Short mechanical clicks, shutter and radiator effects.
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
  $('buy').disabled=!idle||funds.amount<levels[idx]*costs.ENCORE
  $('auto').disabled=!remaining&&(!idle||funds.amount<bet)
  $('auto').textContent=remaining?'Stop':'Auto'
  if(funds){
    $('funds').textContent=money(funds.amount)+' '+funds.currency
    $('bet').textContent=money(bet)
    $('price').textContent=money(levels[idx]*costs.ENCORE)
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

// Orthogonally connected groups on the same board share one multiplier.
function groups(board){
  const seen=new Set(),wins=[]
  for(let i=0;i<30;i++){
    if(seen.has(i))continue
    const cluster=[i]
    seen.add(i)
    for(const k of cluster){
      const neighbors=[k-6,k+6]
      if(k%6)neighbors.push(k-1)
      if(k%6<5)neighbors.push(k+1)
      for(const j of neighbors){
        if(!seen.has(j)&&board[j]===board[i]){
          seen.add(j)
          cluster.push(j)
        }
      }
    }
    if(cluster.length>=4)wins.push(cluster)
  }
  return wins
}

function refill(board,lights,add){
  const cells=Array(30),moves=Array(30)
  let offset=0
  for(let x=0;x<6;x++){
    let dest=24+x
    for(let k=24+x;k>=x;k-=6){
      if(lights.includes(k))continue
      cells[dest]=board[k]
      moves[dest]=(dest-k)/6
      dest-=6
    }
    const distance=(dest-x)/6+1
    for(let k=x;k<=dest;k+=6){
      cells[k]=add[offset++]
      moves[k]=distance
    }
  }
  return {next:cells.join(''),moves}
}

function decode(round){
  if(round.active||!Object.hasOwn(costs,round.mode)||!levels.includes(round.amount)||
     ![1,4].includes(round.state.length)||
     (round.mode==='ENCORE'&&round.state.length!==4))throw Error('CONFIG')
  let paid=0
  const spins=round.state.map(({type,board,drops,win100},i)=>{
    if(type!=='jam.v1'||!/^[0-5]{30}$/.test(board)||!Array.isArray(drops)||drops.length>9||
        (!i&&((drops.length>=3)!==(round.state.length===4))))throw Error('CONFIG')
    const start=board
    let total=0
    const chain=drops.map((add,wave)=>{
      const wins=groups(board),lights=wins.flat()
      if(!/^[0-5]+$/.test(add)||lights.length!==add.length)throw Error('CONFIG')
      const factor=Math.min(6,wave+(i?3:1))
      const award=wins.reduce((sum,g)=>sum+pays[Math.min(6,g.length-4)],0)*factor
      total+=award
      const {next,moves}=refill(board,lights,add)
      board=next
      return {lights,factor,award,next,moves}
    })
    if(groups(board).length||total!==win100)throw Error('CONFIG')
    paid+=total
    return {start,chain}
  })
  if(round.amount*paid!==100*round.payout)throw Error('CONFIG')
  return spins
}
function knock(){
  effect(216,.15,113)
  effect(881,.17,810)
  effect(1490,.065,1370)
}

async function reveal(round,spins){
  let subtotal=0
  const credit=n=>money(round.amount*n/100)
  status(job==='replay'?'Replay':'Win')
  $('win').textContent='—'
  for(const [i,{start,chain}] of spins.entries()){
    if(i===1){
      hint('Encore · 3 free spins starting at ×3')
      document.body.classList.add('bonus')
      showStage(true)
      effect(250,.24,1040)
      await animate(1950,encore)
      showStage(false)
    }
    board=start
    meter(i?3:0,i?3:1,i)
    hint(i?'Encore · Free spin '+i+' of 3':job==='replay'?'Free replay':'4+ matching cats sharing edges')
    let column=0
    await animate(630,t=>{
      if(column<6&&t>.39+column*.085){effect(142,.052,62);column++}
      paint(board,{opening:true,t})
    })
    paint(board)
    for(const [wave,{lights,factor,award,next,moves}] of chain.entries()){
      meter(i?3:wave+1,factor,i)
      hint((i?'Encore · ':'')+'Cascade '+(wave+1)+' · '+lights.length+' cats · +'+credit(award))
      conduct(true)
      let beat=0
      await animate(720,t=>{
        if(t>=beat*.33&&beat<3){
          effect(370,.072,112)
          if(wave>=1)effect(750,.07,510)
          if(wave>=2)effect(1290,.08,870)
          beat++
        }
        paint(board,{lights,t})
        $('win').textContent=credit(subtotal+award*t)
      })
      conduct(false)
      subtotal+=award
      $('win').textContent=credit(subtotal)
      await animate(185,t=>paint(board,{lights,t,closing:true}))
      board=next
      await animate(440,t=>paint(board,{moves,t}))
      paint(board)
    }
    if(!chain.length&&i)await animate(415,()=>{})
  }
  if((spins.length>1||subtotal>=500)&&!reduced.matches&&!skip){
    const panel=$('result')
    panel.firstElementChild.textContent=spins.length>1?'Encore total':'Standing ovation'
    panel.lastElementChild.textContent=credit(subtotal)
    panel.hidden=false
    effect(380,.32,1090)
    await animate(1540,t=>panel.style.opacity=String(Math.min(1,t*6,(1-t)*9)))
    panel.hidden=true
  }
  hint(spins.length>1?'Encore complete · 3 free spins':spins[0].chain.length?
    spins[0].chain.length+' / 3 cascades · Resets next spin':'3 cascades unlock 3 free spins')
  status(job==='replay'?'Free replay':'Last win')
  $('win').textContent=money(round.payout)
}
async function service(){
  const before=$('ticker').textContent
  showStage(true)
  hint('Free preview · 3:00 AM')
  if(reduced.matches){
    drums(1)
    for(let i=0;i<40&&!skip;i++)await new Promise(r=>setTimeout(r,50))
  }else{
    let next=0
    const hits=[.13,.225,.32,.55,.645,.74,.835,.93]
    await animate(5300,t=>{
      if(t>=hits[next]){knock();next++}
      drums(t)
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
      hint('3 cascades unlock 3 free spins')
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
    conduct(false)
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
  $('title').textContent=buy?'Buy encore?':'Autoplay'
  $('cost').textContent=buy?
    'Spend '+money(stake*costs.ENCORE)+' '+funds.currency+' in test funds for an opening board and three free spins at a bet of '+money(stake)+'? The payout can be less than the cost.':
    'Each spin costs '+money(stake)+' '+funds.currency+'. Stops on a bonus, insufficient funds, an error or loss of focus. Stop cancels future spins.'
  $('options').replaceChildren()
  for(const n of buy?[1]:[5,10,25]){
    const button=document.createElement('button')
    button.textContent=buy?'Buy Encore':n+' spins'
    button.onclick=()=>{
      $('choice').close()
      if(!buy)remaining=n
      run(buy?'ENCORE':mode)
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
  meter(0,1)
  job=''
  run('login')
}).catch(()=>hint('Artwork unavailable · Reload to retry'))
