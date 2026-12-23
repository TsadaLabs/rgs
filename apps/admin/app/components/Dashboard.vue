<script setup lang="ts">
type Day={day:string,bets:number,wagered:number,paid:number}
type Snapshot={
  series:Day[],players:number,activeGames:number,operators:number,held:number,discrepancies:number,
  wallets:{operator:string,connected:boolean,pending:number}[],
  recent:{operator:string,id:number,status:string,created_at:string,game:string,debit:number,payout:number}[]
}
const emit=defineEmits<{navigate:[view:string,id?:number,operator?:string]}>()
const days=ref(7),currency=ref('USD'),source=ref('wallet')
const snapshot=ref<Snapshot>(),busy=ref(false),error=ref(false),updated=ref('')
const hovered=ref<Day>()
let latest=0
async function refresh(){
  const request=++latest
  busy.value=true
  error.value=false
  try{
    const data=await $fetch<Snapshot>('/api/dashboard',{query:{days:days.value,currency:currency.value,source:source.value}})
    if(latest!==request)return
    snapshot.value=data
    hovered.value=undefined
    updated.value=new Date().toISOString().slice(11,19)
  }catch(e:any){
    if(e.status===401)location.reload()
    if(latest===request)error.value=true
  }finally{if(latest===request)busy.value=false}
}
watch([days,currency,source],()=>{snapshot.value=undefined;refresh()})
let timer: ReturnType<typeof setInterval>
onMounted(()=>{
  days.value=localStorage.getItem('rgs.days')==='30'?30:7
  currency.value=localStorage.getItem('rgs.currency')==='EUR'?'EUR':'USD'
  if(days.value===7&&currency.value==='USD')refresh()
  if(localStorage.getItem('rgs.live')!=='off')timer=setInterval(()=>{if(!document.hidden&&!busy.value)refresh()},30000)
})
onUnmounted(()=>clearInterval(timer))
const amount=(n:number)=>new Intl.NumberFormat('en-US',{style:'currency',currency:currency.value}).format(n/1e6)
const label=(day:string)=>new Date(day+'T00:00:00Z').toLocaleDateString('en-US',{timeZone:'UTC',month:'short',day:'numeric'})
const peak=computed(()=>Math.max(1e6,...(snapshot.value?.series||[]).map(d=>Math.max(d.wagered,d.paid))))
const stats=computed(()=>{
  const data=snapshot.value!
  const sum=(field:'bets'|'wagered'|'paid')=>data.series.reduce((n,d)=>n+d[field],0)
  const bets=sum('bets'),wagered=sum('wagered'),paid=sum('paid')
  return [
    ['Total bets',bets.toLocaleString('en-US'),amount(wagered)+' wagered'],
    ['Gross gaming revenue',amount(wagered-paid),amount(paid)+' paid out'],
    ['Actual RTP',wagered?(100*paid/wagered).toFixed(2)+'%':'—','Payouts / turnover'],
    ['Active players',data.players.toLocaleString('en-US'),'Distinct players by operator']
  ]
})
</script>
<template>
  <article>
    <div class="line intro">
      <div><h1>Dashboard</h1><p>Settled rounds · UTC <span v-if="updated"> · Updated {{updated}}</span></p></div>
      <div class="actions">
        <select aria-label="Source" v-model="source"><option value="wallet">Wallet</option><option value="demo">Demo</option></select>
        <select aria-label="Currency" v-model="currency"><option>USD</option><option>EUR</option></select>
        <select aria-label="Period" v-model.number="days"><option v-for="n in [7,14,30]" :key="n" :value="n">Last {{n}} days</option></select>
        <button aria-label="Refresh" :disabled="busy" @click="refresh"><DeskIcon name="refresh"/></button>
      </div>
    </div>
    <p role="status" v-if="error">Dashboard unavailable. Refresh to try again.</p>
    <p role="status" v-else-if="!snapshot">Loading dashboard…</p>
    <template v-if="snapshot">
      <div class="stats">
        <section v-for="[key,value,hint] in stats" :key="key"><span>{{key}}</span><strong>{{value}}</strong><span>{{hint}}</span></section>
      </div>
      <div class="columns">
        <section class="chart">
          <div class="line"><h2>Bet volume</h2><div class="legend"><i/>Bets <i/>Payouts</div></div>
          <div class="caption" aria-live="polite">
            <template v-if="hovered">{{label(hovered.day)}} · {{amount(hovered.wagered)}} wagered · {{amount(hovered.paid)}} paid</template>
            <template v-else>{{label(snapshot.series[0]!.day)}} – {{label(snapshot.series.at(-1)!.day)}} · {{currency}}</template>
          </div>
          <div class="plot">
            <div class="axis"><span v-for="n in [1,.75,.5,.25,0]" :key="n">{{(n*peak/1e6).toLocaleString('en-US',{notation:'compact',maximumFractionDigits:2})}}</span></div>
            <div class="bars">
              <div v-for="(d,i) in snapshot.series" class="pair" :key="d.day" tabindex="0"
                :aria-label="label(d.day)+' bets '+amount(d.wagered)+' payouts '+amount(d.paid)"
                @focus="hovered=d" @blur="hovered=undefined" @mouseenter="hovered=d" @mouseleave="hovered=undefined">
                <i :style="{height:100*d.wagered/peak+'%'}"/><i :style="{height:100*d.paid/peak+'%'}"/>
                <span v-if="i%Math.ceil(days/6)===0">{{label(d.day)}}</span>
              </div>
            </div>
          </div>
        </section>
        <section class="health">
          <h2>Platform status</h2>
          <p>All operators · Live</p>
          <button @click="emit('navigate','Games')">Active games <b>{{snapshot.activeGames}}</b></button>
          <button @click="emit('navigate','Operators')">Active operators <b>{{snapshot.operators}}</b></button>
          <button @click="emit('navigate','Refunds')">Held rounds <b>{{snapshot.held}}</b></button>
          <button @click="emit('navigate','Reconciliation')">Discrepancies <b>{{snapshot.discrepancies}}</b></button>
          <button v-for="w in snapshot.wallets" :key="w.operator" @click="emit('navigate','Performance')">{{w.operator}} wallet
            <em :class="{CLOSED:w.connected&&!w.pending}">{{!w.connected?'Connecting':w.pending?w.pending+' pending':'Ready'}}</em>
          </button>
        </section>
      </div>
      <section>
        <div class="line heading"><h2>Recent rounds</h2><button class="link" @click="emit('navigate','Rounds')">View rounds →</button></div>
        <table v-if="snapshot.recent.length">
          <thead><tr><th>Round</th><th>Time · UTC</th><th>Game</th><th>Operator</th><th>Bet</th><th>Paid</th><th>Status</th></tr></thead>
          <tbody><tr v-for="r in snapshot.recent" :key="r.id">
            <td><button class="link" @click="emit('navigate','Rounds',r.id,r.operator)">#{{r.id}}</button></td>
            <td>{{r.created_at.slice(0,19).replace('T',' ')}}</td><td>{{r.game==='demo-orchard'?'Orchard':r.game}}</td><td>{{r.operator}}</td>
            <td>{{amount(r.debit)}}</td><td>{{r.status==='CLOSED'?amount(r.payout):'—'}}</td><td><em :class="r.status">{{r.status}}</em></td>
          </tr></tbody>
        </table>
        <p class="empty" v-else>No {{currency}} {{source}} rounds yet. <button class="link" @click="emit('navigate','Launch')">Launch a game →</button></p>
      </section>
    </template>
  </article>
</template>
<style scoped>
.intro,.intro .actions{gap:10px;flex-wrap:wrap}
.intro button{padding:9px;display:flex}
.intro p,.chart .caption,.health p,.stats span,.legend{font-size:13px;color:#627384;margin-top:5px}
.stats,.columns{display:grid;gap:16px;margin-top:20px;grid-template-columns:repeat(4,minmax(0,1fr))}
.stats section,.columns section{margin:0;padding:20px;overflow-wrap:anywhere}
.stats span:first-child{color:#405967;font-weight:600}
.stats strong{display:block;font-size:clamp(22px,2.1vw,34px);letter-spacing:-.04em;margin:9px 0 5px}
.columns{grid-template-columns:minmax(0,2fr) minmax(265px,1fr)}
.legend,.pair,.bars,.plot{display:flex;align-items:center}
.legend{gap:6px;margin:0}
i{background:#108373;width:9px;height:9px;display:inline-block;border-radius:3px}
i+i,.legend i:last-child{background:#95bde7}
.legend i:last-child{margin-left:10px}
.plot{align-items:stretch;gap:14px;height:185px;margin:30px 8px 26px 0;font-size:11px;color:#627384;font-variant-numeric:tabular-nums}
.axis{display:flex;flex-direction:column;justify-content:space-between;text-align:right;margin:-8px 0}
.bars{flex:1;background:repeating-linear-gradient(to top,#e2e9ec 0 1px,transparent 1px 25%);border-top:1px solid #e2e9ec}
.pair{position:relative;flex:1;align-items:flex-end;justify-content:center;gap:3%;height:100%}
.pair i{width:34%;max-width:23px;border-radius:4px 4px 0 0}
.pair span{position:absolute;top:calc(100% + 9px);white-space:nowrap}
.pair:hover,.pair:focus{background:#0b75620a}
.health{max-height:335px}
.health p{margin-bottom:14px}
.health button{padding:11px 0;display:flex;gap:6px;justify-content:space-between;width:100%;border:0;border-top:1px solid #edf1f3;border-radius:0;color:#455866;font-weight:500;white-space:normal;text-align:left}
.health button:hover{color:#08745e;filter:none}
.health b{color:#122834}
@media(max-width:1100px){.stats{grid-template-columns:repeat(2,minmax(0,1fr))}.columns{grid-template-columns:100%}}
@media(max-width:640px){.stats,.columns{gap:9px}.stats section,.columns section{padding:13px}.stats span,.legend,.chart .caption{font-size:11px}.intro select{font-size:12px;padding:8px 4px}.intro .actions{gap:5px}.plot{font-size:9px;height:140px}.chart .line{flex-wrap:wrap}}
</style>
