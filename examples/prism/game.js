import {connect} from './sdk.js'
const $=id=>document.getElementById(id)
const params=new URLSearchParams(location.search)
if(self===top)history.replaceState(null,'','/')
const client=connect(location.protocol==='https:'?'https://tsadargs.com':'http://127.0.0.1:18089',params.get('sessionID'),'prism')
let currency, retry=false
const money=n=>(n/1e6).toFixed(2)+' '+currency
function show(round){
  const scene=round.state[0]
  document.querySelector('svg').setAttribute('class',scene.tone)
  $('result').textContent=scene.spectrum+' ×'+round.payoutMultiplier
  $('status').textContent='Round #'+round.betID+' · Paid '+money(round.payout)
}
async function settle(result){
  let final=result
  if(result.round){
    show(result.round)
    if(result.round.active){
      await client.event('revealed')
      final=await client.end()
    }
  }
  $('balance').textContent=money(final.balance.amount)
  $('play').textContent='Reveal'
  retry=false
}
async function restore(){
 const state=await client.authenticate()
 currency=state.balance.currency
 $('stake').replaceChildren(...state.config.betLevels.map(n=>new Option(money(n),n)))
 const resumed=await client.resume()
 await settle(resumed||state)
 if(!resumed&&!state.round)$('status').textContent='Choose your stake'
}
async function run(start){
 $('play').disabled=true
 try{
  if(start||retry)await restore()
  else await settle(await client.play('PULSE',Number($('stake').value)))
 }catch(err){
  retry=true
  $('status').textContent=err.message==='ERR_IPB'?'Insufficient test funds':err.message==='ERR_VAL'?'Check launch or stake limits':'Unconfirmed · retry safely'
  $('play').textContent='Reconnect'
 }finally{$('play').disabled=false}
}
$('play').onclick=()=>run(false)
run(true)
