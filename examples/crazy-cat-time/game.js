import {connect} from './sdk.js'
import config from './pays.js'
import {ready,paint,backstage,showStage,unbox} from './scene.js'

const {wheel,prizes,costs}=config
const client=connect()
const $=id=>document.getElementById(id)
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const money=amount=>(amount/1e6).toFixed(2)
const status=message=>$('status').textContent=message
const hint=message=>$('ticker').textContent=message
let funds,levels=[],idx=0,last,job='loading',skip=false,retry=true
let position=.1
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
// Short mechanical clicks, wheel pegs and prop effects.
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

const letters='ABC'
const picks=[...document.querySelectorAll('#picks button')]
let mode='SPIN_B'
const box=()=>mode.at(-1)
const directMode=()=>'BOX_'+box()
picks.forEach((b,i)=>b.onclick=()=>{
  mode='SPIN_'+letters[i]
  hint('Box '+box()+' selected · Same odds for A, B and C')
  effect(418,.08)
  controls()
})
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
  picks.forEach((b,i)=>{
    b.disabled=!idle
    b.setAttribute('aria-pressed',String(letters[i]===box()))
  })
  $('buy').disabled=!idle||funds.amount<levels[idx]*costs[directMode()]
  $('auto').disabled=!remaining&&(!idle||funds.amount<bet)
  $('auto').textContent=remaining?'Stop':'Auto'
  if(funds){
    if(job!=='spin')$('funds').textContent=money(funds.amount)+' '+funds.currency
    $('bet').textContent=money(bet)
    $('price').textContent=money(levels[idx]*costs[directMode()])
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
    round.state.length!==1)throw Error('CONFIG')
  const [e]=round.state
  if(e.type!=='show.v1'||e.pick!==letters.indexOf(round.mode.at(-1))||
     !Number.isInteger(e.sector)||e.sector<0||e.sector>=wheel.length||
     (round.mode.startsWith('BOX')&&e.sector!==0))throw Error('CONFIG')
  let award=wheel[e.sector]
  if(award==='BOX'){
    if(!Array.isArray(e.boxes)||e.boxes.length!==3||new Set(e.boxes).size!==3||
       !e.boxes.every(k=>prizes.includes(k))||!Number.isInteger(e.guest)||
       e.guest<0||e.guest>=6)throw Error('CONFIG')
    award=e.boxes[e.pick]
  }else if('boxes' in e||'guest' in e)throw Error('CONFIG')
  if(e.win100!==award*100||round.payout!==round.amount*award)throw Error('CONFIG')
  return e
}
function clap(){
  if(!sound||skip||document.hidden||audio.state!=='running')return
  const buffer=audio.createBuffer(1,Math.floor(audio.sampleRate*.115),audio.sampleRate)
  const data=buffer.getChannelData(0)
  for(let i=0;i<data.length;i++)data[i]=(Math.random()-.5)*.24*Math.exp(-5*i/data.length)
  const source=audio.createBufferSource(),filter=audio.createBiquadFilter()
  source.buffer=buffer
  filter.type='bandpass'
  filter.frequency.value=950+Math.random()*1800
  source.connect(filter).connect(audio.destination)
  source.start()
}
async function reveal(round,e){
  const special=e.sector===0,direct=round.mode.startsWith('BOX')
  const key=letters[e.pick],label='×'+e.win100/100
  status(job==='replay'?'Replay':'Win')
  $('win').textContent='—'
  hint((job==='replay'?'Free replay':'On air')+' · Box '+key)
  if(!direct){
    const from=position,to=(wheel.length-e.sector)%wheel.length/wheel.length
    const turns=4+(to-from+1)%1
    let peg=-1
    document.body.classList.add('rolling')
    await animate(3450,t=>{
      const a=from+turns*(1-(1-t)**3)
      const now=Math.floor(a*wheel.length+.5)
      if(now!==peg){effect(750,.048,180);peg=now}
      paint(a,'',true)
    })
    document.body.classList.remove('rolling')
    position=to
  }else position=0
  paint(position,special?'BOX':label)
  if(special){
    hint('Box '+key+' · Only your box pays')
    if(!direct)await animate(470,()=>{})
    showStage(true)
    let opened=false
    const render=t=>{
      unbox(e,t)
      if(!opened&&t>.54){
        opened=true
        effect(185,.15,77)
        $('win').textContent=money(round.payout)
      }
      if(t>.54&&e.win100>0)clap()
    }
    if(reduced.matches&&!skip){
      render(1)
      for(let i=0;i<32&&!skip;i++)await new Promise(r=>setTimeout(r,50))
    }else await animate(4050,render)
    showStage(false)
    paint(position,key+' '+label)
  }else if(e.win100>100)effect(350,.16,925)
  hint(special?'Box '+key+' paid '+label:'Wheel · '+label)
  status(job==='replay'?'Free replay':'Last win')
  $('win').textContent=money(round.payout)
}
async function service(){
  const before=$('ticker').textContent
  showStage(true)
  hint('Free preview · Studio audience')
  if(reduced.matches){
    backstage(1)
    for(let i=0;i<45&&!skip;i++)await new Promise(r=>setTimeout(r,50))
  }else{
    let next=0
    await animate(5350,t=>{
      if(t<.5)clap()
      if(t>=[.17,.45,.5,.58][next]){
        effect([250,1380,110,525][next++],.16,60)
      }
      backstage(t)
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
      hint('Choose a box before the spin')
    }else{
      status('Confirming…')
      result=await client.play(action,levels[idx])
      if(!result.round)throw Error('CONFIG')
    }
    funds=result.balance
    retry=false
    if(result.round){
      const outcome=decode(result.round)
      if(outcome.sector===0)remaining=0
      mode='SPIN_'+letters[outcome.pick]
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
    document.body.classList.remove('rolling')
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
  $('title').textContent=buy?'Buy box '+box()+'?':'Autoplay'
  $('cost').textContent=buy?
    'Spend '+money(stake*costs[directMode()])+' '+funds.currency+' in test funds to skip the wheel and open box '+box()+' at a bet of '+money(stake)+'? The payout can be less than the cost.':
    'Each spin costs '+money(stake)+' '+funds.currency+'. Stops on a bonus, insufficient funds, an error or loss of focus. Stop cancels future spins.'
  $('options').replaceChildren()
  for(const n of buy?[1]:[5,10,25]){
    const button=document.createElement('button')
    button.textContent=buy?'Open '+box():n+' spins'
    button.onclick=()=>{
      $('choice').close()
      if(!buy)remaining=n
      run(buy?directMode():mode)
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
  paint(position)
  job=''
  run('login')
}).catch(()=>hint('Artwork unavailable · Reload to retry'))
