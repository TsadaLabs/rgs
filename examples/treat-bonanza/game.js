import {connect} from './sdk.js'
import {cascade} from './cascade.js'
import {pays,costs} from './pays.js'
import {ready,paint,capture,overlay,celebrate,burst,pawTest,sprite} from './scene.js'

const client=connect()
const $=id=>document.getElementById(id)
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
const money=amount=>(amount/1e6).toFixed(2)
const status=text=>$('status').textContent=text
function hint(title='8+ of a kind pays',detail='Anywhere on the board'){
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

let mode='BASE',remaining=0,timer,fast=false,held=false
function icon(id){
  const c=document.createElement('canvas')
  c.width=c.height=120
  sprite(c.getContext('2d'),id,60,60,115)
  return c
}
function lives(n=0){
  document.body.classList.toggle('nine',!!n)
  $('goal').textContent=n?'Life '+n+' / 9':'Nine Lives'
  $('count').textContent=n?(n===9?'Last life ×9':'Free spin'):'9 free spins'
  $('paws').replaceChildren()
  for(let i=0;i<(n?9:3);i++){
    const paw=icon(9)
    if(i<n-1)paw.style.opacity='.32'
    $('paws').append(paw)
  }
}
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
  $('buy').disabled=!idle||funds.amount<levels[idx]*costs.NINE
  $('catnip').disabled=!idle
  $('catnip').setAttribute('aria-pressed',mode==='CATNIP')
  $('toggle').textContent=mode==='CATNIP'?'On':'Off'
  $('chance').textContent=mode==='CATNIP'?'2% · 1.25× cost':'2× chance · 1.25× cost'
  $('auto').disabled=!remaining&&(!idle||funds.amount<bet)
  $('auto').textContent=remaining?'Stop':'Auto'
  if(funds){
    $('funds').textContent=money(funds.amount)+' '+funds.currency
    $('bet').textContent=money(bet)
    $('price').textContent=money(levels[idx]*costs.NINE)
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

// Validate the recorded sequence and total before animating any award.
function decode(round){
  const state=round.state
  if(round.active||!Object.hasOwn(costs,round.mode)||!levels.includes(round.amount)||
     !Array.isArray(state)||![1,10].includes(state.length)||
     (round.mode==='NINE'&&state.length!==10))throw Error('CONFIG')
  let paid=0
  const spins=state.map(({type,board,steps,yarn,win100},life)=>{
    if(type!=='treat.v3'||!/^[0-8PABC]{30}$/.test(board)||!Array.isArray(steps)||
       !Array.isArray(yarn)||yarn.length>3||yarn.some(v=>![2,3,5,9,15,25,50,100].includes(v))||
       (!life&&yarn.length)||(life===9&&(yarn.length!==1||yarn[0]!==9)))throw Error('CONFIG')
    const paws=board.split('P').length-1
    if((life&&paws)||(!life&&(state.length===10?paws!==3||steps.length:paws>=3))||
        [...board].filter(s=>'ABC'.includes(s)).sort().join('')!=='ABC'.slice(0,yarn.length))throw Error('CONFIG')
    const start=board
    const factor=yarn.reduce((a,b)=>a+b,0)||1
    let total=0
    function matches(){
      return pays.map((_,s)=>board.split(s).length>8?String(s):'').join('')
    }
    const chain=steps.map(step=>{
      if(!step.symbols||step.symbols!==matches()||!/^[0-8]+$/.test(step.add))throw Error('CONFIG')
      const next=cascade(board,step,6)
      const award=Array.from(step.symbols).reduce((sum,s)=>{
        const n=board.split(s).length-1
        return sum+pays[s][Number(n>=10)+Number(n>=12)]
      },0)
      total+=award
      board=next.board
      return {...next,award}
    })
    if(matches()||total*factor!==win100)throw Error('CONFIG')
    paid+=win100
    return {start,chain,yarn,factor,win100}
  })
  if(round.amount*paid!==100*round.payout)throw Error('CONFIG')
  return spins
}

async function banner(label,value,ms,festive=true){
  $('extra').classList.toggle('long',label.length>15)
  $('extra').firstElementChild.textContent=label
  $('extra').lastElementChild.textContent=value
  $('extra').hidden=false
  if(festive){
    overlay(true)
    effect(230,.33,920)
  }
  await animate(ms,t=>{
    if(festive)celebrate(t)
    $('extra').style.scale=String(.84+.16*Math.min(1,t*5)+.08*Math.sin(Math.min(1,t*5)*Math.PI))
  })
  overlay(false)
  $('extra').hidden=true
  $('extra').style.scale=''
}

async function reveal(round,spins){
  let paid=0
  const credit=n=>money(round.amount*n/100)
  $('win').textContent=credit(0)
  status(job==='replay'?'Free replay':'Spin win')
  for(const [life,{start,chain,yarn,factor,win100}] of spins.entries()){
    lives(life)
    let board=start,subtotal=0
    function render(t=1,tiles=null,remove=[],amount=''){
      paint(board,t,tiles,remove,amount,yarn)
    }
    if(life)hint('Nine Lives',life===9?'Guaranteed ×9 yarn':'Yarn boosts this spin')
    else hint()
    capture()
    let landed=0
    const deal=Array.from(board,(id,i)=>({id,from:i-30}))
    await animate(life?400:560,t=>{
      render(t,deal)
      if(t>.64+landed*.035&&landed<6){
        effect(150+(landed%3)*19,.048,72)
        landed++
      }
    })
    render()
    effect(120)
    if(!life&&spins.length===10){
      const paws=[...board].flatMap((s,i)=>s==='P'?[i]:[])
      await animate(640,t=>render(t,null,paws))
      await banner('Nine Lives','9 free spins',1300)
    }
    for(const next of chain){
      const {removed,tiles,award}=next
      hint(removed.length+' matched',life?'Life '+life+' of 9':'Cascade win')
      effect(490,.15,990)
      await animate(410,t=>{
        render(t,null,removed,'+'+credit(award))
        $('win').textContent=credit(paid+subtotal+award*t)
      })
      subtotal+=award
      $('win').textContent=credit(paid+subtotal)
      paint([...board].map((s,i)=>removed.includes(i)?' ':s).join(''),1,null,[],'',yarn)
      overlay(true)
      await animate(295,t=>burst(board,removed,t))
      overlay(false)
      effect(265,.12,110)
      board=next.board
      await animate(370,t=>render(t,tiles))
      render()
    }
    if(win100&&factor>1){
      const balls=[...board].flatMap((s,i)=>'ABC'.includes(s)?[i]:[])
      hint('Yarn ×'+factor,yarn.join(' + ')+' on this spin')
      effect(330,.36,1320)
      await animate(810,t=>{
        render(t,null,balls,credit(subtotal)+' × '+factor)
        $('win').textContent=credit(paid+subtotal+(win100-subtotal)*t)
      })
      render()
    }else if(life)await animate(yarn.length?500:340,()=>{})
    paid+=win100
    $('win').textContent=credit(paid)
  }
  const multiple=round.payout/(round.amount*costs[round.mode])
  if(multiple>=5||spins.length===10){
    const title=multiple>=100?'Financial catastrophe':multiple>=25?'Holy meow!':
      multiple>=5?'Purrfect win':'Nine Lives total'
    await banner(title,money(round.payout)+' '+funds.currency,1600,multiple>=5)
  }
  lives()
  hint()
  if(spins.length===10)$('goal').textContent='9 lives complete'
  status(job==='replay'?'Replay · no debit':'Last win')
  $('win').textContent=money(round.payout)
  if(multiple>=100&&!skip&&!document.hidden&&job!=='replay'){
    remaining=0
    $('risk').showModal()
  }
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
      if(!Object.entries(costs).every(([key,price])=>session.config.gameModes.some(m=>m.mode===key&&m.costMultiplier===price)))throw Error('CONFIG')
      levels=session.config.betLevels
      idx=Math.min(idx,levels.length-1)
      result=await client.resume()||session
      status('Last win')
    }else{
      status('Confirming…')
      result=await client.play(action,levels[idx])
      if(!result.round)throw Error('CONFIG')
    }
    funds=result.balance
    retry=false
    if(result.round){
      const spins=decode(result.round)
      if(spins.length>1)remaining=0
      last=result.round
      idx=levels.indexOf(last.amount)
      job='spin'
      controls()
      await reveal(last,spins)
    }
  }catch(err){
    remaining=0
    retry=action==='login'||!['ERR_IPB','ERR_VAL'].includes(err.message)
    status(({ERR_IPB:'Low balance',ERR_VAL:'Bet unavailable',CONFIG:'Release mismatch'})[err.message]||'Reconnect to check')
  }finally{
    overlay(false)
    $('extra').hidden=true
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
$('start').onclick=()=>$('intro').close()
$('blame').onclick=()=>$('risk').close()
$('catnip').onclick=()=>{
  mode=mode==='BASE'?'CATNIP':'BASE'
  controls()
}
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
  const stake=levels[idx],debit=stake*costs[mode]
  $('title').textContent=buy?'Buy Nine Lives?':'Autoplay'
  $('cost').textContent=buy?
    'Spend '+money(stake*costs.NINE)+' '+funds.currency+' in test funds for nine free spins at base stake '+money(stake)+'? Catnip does not affect the price. The bonus may pay zero.':
    'Each spin costs '+money(debit)+' '+funds.currency+'. Stops on a bonus or loss of focus. Stop cancels future spins.'
  $('options').replaceChildren()
  for(const n of buy?[1]:[5,10,25]){
    const button=document.createElement('button')
    button.textContent=buy?'Buy bonus':n+' spins'
    button.onclick=()=>{
      $('choice').close()
      if(!buy)remaining=n
      run(buy?'NINE':mode)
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
try{
  await Promise.all([ready,$('logo').decode()])
  for(const [id,text] of [[3,'Match 8 or more identical sweets anywhere.'],
    [9,'Three paws start Nine Lives · 9 free spins.'],
    [10,'Yarn values add up and multiply each spin. Life 9 always has ×9.']]){
    const row=document.createElement('div')
    row.append(icon(id),text)
    $('tour').append(row)
  }
  for(const [button,id] of [['buy',9],['catnip',11]]){
    sprite($(button).querySelector('canvas').getContext('2d'),id,70,70,135)
  }
  pays.forEach((row,id)=>{
    const tr=$('pays').insertRow(),image=icon(id)
    image.setAttribute('aria-label',['Star','Gummy fish','Paw heart','Macaron','Candy','Doughnut','Orange','Shell','Wafer'][id])
    tr.insertCell().append(image)
    for(const v of row)tr.insertCell().textContent='×'+(v/100).toFixed(2)
  })
  lives()
  paint('1P5360'+'207148'+'540621'+'381P40'+'762350')
  job=''
  await run('login')
  if(!retry&&!last){
    $('start').disabled=false
    $('intro').showModal()
  }
}catch{status('Reload game')}
