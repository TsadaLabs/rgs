<script setup lang="ts">
type User = { actor: string, role: string, operator: string }
type Row = { id: number, status: string, mode: string, created_at: string, demo: boolean }
type Card = Row & {
  version: string, game: string, currency: string, deadline: string, refund_by?: string,
  attempts: { id: string, reference: string, action: string, units: number, at: string, attempt: number, result: string, escalated: boolean }[]
}
type Queue = { operations:Operation[], refunds:(Row & {refund_by?:string})[], rounds: Row[], cases: {operation:string,reason:string,checked_at:string}[], audit: {operator:string, actor:string,action:string,target:string,reason:string,at:string}[] }
type Operation = {id:string, round_id:number, reference?:string, action:string, units:number, currency:string, status:string, created_at:string}
const props = defineProps<{user:User,view:string,initial?:number|string,hosted:boolean}>()
const emit = defineEmits<{open:[id:string|number]}>()
const data = ref<Queue>({operations:[],refunds:[],rounds:[],cases:[],audit:[]})
const card = ref<Card>()
const replay = ref<{ state:unknown, costMultiplier:number, payoutMultiplier:number }>()
const fruitIcons: Record<string,string> = {orange:'orchard',cherry:'cherry',plum:'plum'}
const fruit = computed<string[]>(()=>{
  const state = replay.value?.state
  const symbols = Array.isArray(state) && state[0]?.fruit
  return Array.isArray(symbols) && symbols.length===3 && symbols.every(s=>Object.hasOwn(fruitIcons,s)) ? symbols : []
})
// Replay uses only recorded data. Never load the game bundle into the console.
const aether = computed(()=>{
  const raw = replay.value?.state
  if(!Array.isArray(raw)) return
  const v3=raw[0]?.type==='aether.v3'
  const rune=raw.at(-1)
  if(v3 && (rune?.type!=='aether.runes'||typeof rune.runes!=='string'||
    !/^[0-4]{5}$/.test(rune.runes)||!Number.isSafeInteger(rune.win100)))return
  const state=v3?raw.slice(0,-1):raw
  const modern=v3||state[0]?.type==='aether.v2'
  if(!(modern?[1,16,21,26]:[1,16]).includes(state.length) ||
    !state.every((e,i)=>e?.type===(v3?'aether.v3':modern?'aether.v2':'aether.v1') && e.index===i &&
      e.kind===(i?'free':state.length===1?'spin':'gate') && Array.isArray(e.steps) &&
      Number.isSafeInteger(e.win100) && (modern?
        Number.isSafeInteger(e.power) && Array.isArray(e.orbs) && e.orbs.length<=3 && e.orbs.every(Number.isSafeInteger):
        [e.factor,e.orb].every(Number.isSafeInteger)))) return
  const rows=state.map(e=>({
    label:(e.kind==='free'?'Free spin '+e.index:e.kind==='gate'?'Portal':'Spin')+
      (modern&&e.index&&typeof e.board==='string'&&e.board.split('S').length===4?' (+5)':''),
    cascades:e.steps.length, factor:modern?Math.max(1,e.power):e.factor,
    orb:modern?e.orbs.join(' + '):e.orb, win:(e.win100/100).toFixed(2)
  }))
  if(v3)rows.push({label:'Constellation '+rune.runes,cascades:0,factor:1,orb:'',win:(rune.win100/100).toFixed(2)})
  return rows
})
const instant = computed(()=>{
  const state = replay.value?.state
  if(!Array.isArray(state) || state.length!==1) return
  const e=state[0]
  if(!e || Object.values(e).some(v=>typeof v!=='string' && typeof v!=='number')) return
  const x=(value:number)=>'×'+(value/100).toFixed(2)
  switch(e?.type){
    case 'flip.v1':
      return 'Called '+e.choice+' · Landed '+e.landed
    case 'rps.v1':
      return 'Player '+e.player+' · House '+e.opponent+' · '+e.result
    case 'dice.v1':
      return e.roll+(e.direction==='OVER'?' > ':' < ')+e.threshold+
        (replay.value?.payoutMultiplier?' · Win':' · Miss')
    case 'wheel.v1':
      return e.profile+' · Sector '+(e.sector+1)+' of 20'
    case 'limbo.v1':
      return 'Target '+x(e.target100)+' · Result '+x(e.result100)
    case 'plinko.v1':
      if(typeof e.mask==='string' && /^(?:[01]{8}|[01]{12})$/.test(e.mask))
        return e.rows+' rows · '+e.mask.replaceAll('0','L').replaceAll('1','R')+' · Pocket '+(e.pocket+1)
  }
})
const message = ref('')
const reason = ref('')
const query = ref('')
const date = ref(new Date().toISOString().slice(0,10))
const finance = computed(() => ['finance','owner'].includes(props.user.role) && props.user.operator==='local')
const stamp = (d:string) => new Date(d).toISOString().slice(0,19).replace('T',' ')
const root = computed(() => '/api/'+props.user.operator+'/')
const bounds = computed(() => {
  const from = new Date(date.value+'T00:00:00Z')
  return isNaN(from.getTime()) ? '' : '?' + new URLSearchParams({from:from.toISOString(),to:new Date(+from+86400000).toISOString()})
})
async function run(fn:()=>Promise<void>){
  message.value=''
  try { await fn() } catch(e:any) {
    if(e.status===401) location.reload()
    message.value=e.status===404 ? 'No matching record in this workspace.' : 'Request unavailable. Refresh to check the latest status.'
  }
}
async function refresh(){
  data.value=await $fetch<Queue>(root.value+'queue')
}
async function open(id:string|number){
  card.value=undefined
  replay.value=undefined
  reason.value=''
  if(props.view!=='Rounds'){emit('open',id);return}
  card.value=await $fetch<Card>(root.value+'round/'+encodeURIComponent(String(id).trim()))

}
async function inspect(){
  replay.value=await $fetch(root.value+'replay/'+card.value!.id)
}
async function decide(action:string){
  const id=card.value!.id
  await $fetch(root.value+'round/'+id+'/'+action,{method:'POST',body:{reason:reason.value}})
  await open(id)
  await refresh()
}
async function compare(){
  await $fetch(root.value+'compare'+bounds.value,{method:'POST'})
  await refresh()
  message.value='Both journals checked for '+date.value+' UTC.'
}
async function download(){
  const rows: unknown[]=[]
  let cursor=''
  do {
    const page:{items:unknown[],next_cursor?:string}=await $fetch(root.value+'export'+bounds.value+cursor)
    rows.push(...page.items)
    cursor=page.next_cursor?'&cursor='+encodeURIComponent(page.next_cursor):''
  } while(cursor)
  const link=document.createElement('a')
  link.href=URL.createObjectURL(new Blob([JSON.stringify(rows)],{type:'application/json'}))
  link.download='operations-'+date.value+'.json'
  link.click()
  setTimeout(()=>URL.revokeObjectURL(link.href),1000)
}

onMounted(()=>run(async()=>{
  await refresh()
  if(props.initial) await open(props.initial)
}))
</script>
<template>
    <article>
        <div class="line"><h1>{{view}}</h1><button @click="run(async()=>{await refresh();if(card)await open(card.id)})">↻ &nbsp;Refresh</button></div>
        <form v-if="view==='Rounds'" class="line search" @submit.prevent="run(()=>open(query))">
          <input v-model="query" placeholder="Round ID, bet ID or either transaction ID" aria-label="Round search" required maxlength="256"><button class="primary">Search</button>
        </form>
        <p role="status" v-if="message">{{message}}</p>
        <template v-if="view==='Rounds'">
          <section v-if="card">
            <div class="line heading"><h2>Round #{{card.id}} <em :class="card.status">{{card.status}}</em></h2><button @click="card=undefined">Close</button></div>
            <div class="details">
              <strong>{{card.game}} · {{card.mode}}</strong> &nbsp; {{card.demo?'Demo':'Wallet'}} · {{card.currency}}
              <p>Release &nbsp; <code>{{card.version}}</code></p>
              <p v-if="card.deadline">Deadline &nbsp; {{stamp(card.deadline)}} UTC</p>
              <button v-if="['OPEN','CLOSED'].includes(card.status)" @click="run(inspect)">View replay</button>
              <div v-if="replay" class="record">
                <div class="symbols">
                  <img v-for="(symbol,i) in fruit" :key="i" :src="'/orchard/'+fruitIcons[symbol]+'.svg'" :alt="symbol">
                  <div><span>Cost</span><strong>×{{replay.costMultiplier}}</strong></div>
                  <div><span>Payout</span><strong>×{{replay.payoutMultiplier}}</strong></div>
                </div>
                <p v-if="instant" class="instant-result">{{instant}}</p>
                <table v-if="aether" class="aether-result">
                  <thead><tr><th>Stage</th><th>Cascades</th><th>Orb</th><th>Power</th><th>Gross / stake</th></tr></thead>
                  <tbody><tr v-for="e in aether" :key="e.label">
                    <td>{{e.label}}</td><td>{{e.cascades}}</td><td>{{e.orb?'×'+e.orb:'—'}}</td><td>×{{e.factor}}</td><td>×{{e.win}}</td>
                  </tr></tbody>
                </table>
                <details :open="fruit.length===0 && !instant && !aether"><summary>Recorded events</summary><pre>{{JSON.stringify(replay.state,null,2)}}</pre></details>
              </div>
              <div v-if="finance && card.status==='HELD'" class="actions">
                <input placeholder="Reason for decision" v-model="reason" maxlength="300">
                <button :disabled="!reason.trim()" @click="run(()=>decide('restore'))">Restore original</button>
                <button v-if="!card.refund_by" :disabled="!reason.trim()" @click="run(()=>decide('request'))">Request full refund</button>
                <button v-else :disabled="!reason.trim() || card.refund_by===user.actor" @click="run(()=>decide('approve'))">Approve refund by {{card.refund_by}}</button>
              </div>
            </div>
            <table><thead><tr><th>Attempt · UTC</th><th>Action</th><th>Amount</th><th>RGS / Operator</th><th>Result</th></tr></thead>
              <tbody><tr v-for="a in card.attempts" :key="a.id+a.attempt"><td>{{stamp(a.at)}} · {{a.attempt}}</td><td>{{a.action}}</td><td>{{(a.units/1e6).toFixed(2)}}</td><td><code>{{a.id}}<br>{{a.reference}}</code></td><td>{{a.result||'In progress'}} {{a.escalated?'· Escalated':''}}</td></tr></tbody></table>
          </section>
          <section><h2 class="heading">Recent rounds</h2>
            <table v-if="data.rounds.length"><thead><tr><th>Round</th><th>Created · UTC</th><th>Mode</th><th>Source</th><th>Status</th></tr></thead>
            <tbody><tr v-for="r in data.rounds" :key="r.id"><td><button class="link" @click="run(()=>open(r.id))">#{{r.id}}</button></td><td>{{stamp(r.created_at)}}</td><td>{{r.mode}}</td><td>{{r.demo?'Demo':'Wallet'}}</td><td><em :class="r.status">{{r.status}}</em></td></tr></tbody></table>
            <p class="empty" v-else>Play a round in <a :href="hosted?'https://tsadargs.com/':'http://127.0.0.1:18089/'"  target="_blank" rel="noopener">Orchard</a> and refresh to see it here.</p>
          </section>
        </template>
        <section v-if="view==='Transactions'">
          <h2 class="heading">Latest wallet operations</h2>
          <table v-if="data.operations.length"><thead><tr><th>Time · UTC</th><th>Round</th><th>Action</th><th>Amount</th><th>RGS / Operator</th><th>Status</th></tr></thead>
          <tbody><tr v-for="o in data.operations" :key="o.id"><td>{{stamp(o.created_at)}}</td>
            <td><button class="link" @click="emit('open',o.round_id)">#{{o.round_id}}</button></td>
            <td>{{o.action}}</td><td>{{o.currency}} {{(o.units/1e6).toFixed(2)}}</td>
            <td><code>{{o.id}}<br>{{o.reference}}</code></td><td><em>{{o.status}}</em></td>
          </tr></tbody></table>
          <p v-else class="empty">Wallet operations will appear after a simulator round.</p>
        </section>
        <section v-if="view==='Refunds'">
          <h2 class="heading">Held rounds and refunds</h2>
          <p class="details">Open a held round to review it. Refunds require approval by a different account. Switching roles preserves your identity.</p>
          <table v-if="data.refunds.length"><thead><tr><th>Round</th><th>Time · UTC</th><th>Status</th><th>Requested by</th></tr></thead>
          <tbody><tr v-for="r in data.refunds" :key="r.id">
            <td><button class="link" @click="emit('open',r.id)">#{{r.id}}</button></td>
            <td>{{stamp(r.created_at)}}</td><td><em :class="r.status">{{r.status}}</em></td><td>{{r.refund_by||'—'}}</td>
          </tr></tbody></table>
          <p v-else class="empty">No held rounds or refunds.</p>
        </section>
        <section v-if="view==='Reconciliation'">
          <h2 class="heading">Open discrepancies · {{data.cases.length}}</h2>
          <p v-if="!finance && user.role!=='support'" class="details">Manual journal checks and exports are available for the local simulator only.</p>
          <div class="actions details" v-if="finance"><label>UTC day <input type="date" v-model="date"></label><button class="primary" :disabled="!bounds" @click="run(compare)">Check journals</button><button :disabled="!bounds" @click="run(download)">Export JSON</button></div>
          <p v-if="!data.cases.length" class="empty">No outstanding discrepancies.</p>
          <table v-else><thead><tr><th>Operation</th><th>Reason</th><th>Last check · UTC</th></tr></thead><tbody><tr v-for="c in data.cases" :key="c.operation"><td><button class="link" @click="run(()=>open(c.operation))">{{c.operation}}</button></td><td>{{c.reason}}</td><td>{{stamp(c.checked_at)}}</td></tr></tbody></table>
        </section>
        <section v-if="view==='Audit log'"><h2 class="heading">Recent activity · {{user.role==='owner'?'All operators':user.operator}}</h2><table><thead><tr><th>Time · UTC</th><th>Operator</th><th>Actor</th><th>Action</th><th>Target</th><th>Reason</th></tr></thead><tbody><tr v-for="(a,i) in data.audit" :key="i"><td>{{stamp(a.at)}}</td><td>{{a.operator||'Platform'}}</td><td>{{a.actor}}</td><td>{{a.action}}</td><td>{{a.target}}</td><td>{{a.reason}}</td></tr></tbody></table></section>
    </article>
</template>
