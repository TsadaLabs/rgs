<script setup lang="ts">
type User = { actor: string, role: string, operator: string }
type Row = { id: number, status: string, mode: string, created_at: string, demo: boolean }
type Card = Row & {
  version: string, game: string, currency: string, deadline: string, refund_by?: string,
  attempts: { id: string, reference: string, action: string, units: number, at: string, attempt: number, result: string, escalated: boolean }[]
}
type Queue = { rounds: Row[], cases: {operation:string,reason:string,checked_at:string}[], audit: {actor:string,action:string,target:string,reason:string,at:string}[] }
const user = ref<User>()
const ready = ref(false)
const panel = computed(()=>user.value && !['support','finance'].includes(user.value.role))
const pages:Record<string,string[]>={admin:['Studios','Operators','Launch','Reports'],publisher:['Releases','Assignments'],studio:['Releases'],operator:['Launch','Reports']}
const screens=computed(()=>pages[user.value?.role||'']||['Rounds','Reconciliation','Audit log'])
const data = ref<Queue>({rounds:[],cases:[],audit:[]})
const card = ref<Card>()
const replay = ref<{ state:unknown, costMultiplier:number, payoutMultiplier:number }>()
const fruitIcons: Record<string,string> = {orange:'orchard',cherry:'cherry',plum:'plum'}
const fruit = computed<string[]>(()=>{
  const state = replay.value?.state
  const symbols = Array.isArray(state) && state[0]?.fruit
  return Array.isArray(symbols) && symbols.length===3 && symbols.every(s=>Object.hasOwn(fruitIcons,s)) ? symbols : []
})
const view = ref('Rounds')
const message = ref('')
const reason = ref('')
const query = ref('')
const date = ref(new Date().toISOString().slice(0,10))
const finance = computed(() => user.value?.role === 'finance')
const stamp = (d:string) => new Date(d).toISOString().slice(0,19).replace('T',' ')
const root = computed(() => '/api/'+user.value?.operator+'/')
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
  card.value=await $fetch<Card>(root.value+'round/'+encodeURIComponent(String(id).trim()))
  view.value='Rounds'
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
async function logout(){
  await $fetch('/api/logout',{method:'POST'})
  location.reload()
}
function navigate(name:string){
  card.value=undefined
  query.value=''
  view.value=name
  if(!panel.value)run(refresh)
}
onMounted(async()=>{
  try{ user.value=await $fetch<User>('/api/me') }catch{}
  ready.value=true
  if(panel.value)view.value=screens.value[0]!
 else if(user.value) await run(refresh)
})
</script>

<template>
  <div v-if="ready" :class="user?'workspace':'login'">
    <aside>
      <div class="brand"><svg viewBox="0 0 36 36" width="36" fill="none" stroke="#61e3ba" stroke-width="4"><path d="M18 3 32 11v14L18 33 4 25V11Z M4 11l14 8 14-8 M18 19v14"/></svg>Open RGS</div>
      <template v-if="user">
        <small>Operations</small>
        <nav><button v-for="(label,i) in screens" :key="label" :class="{current:view===label}" @click="navigate(label)">
          <svg v-if="!panel" width="18" height="18" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path :d="['M2 3h16v14H2zM2 8h16M8 8v9','M2 6h16l-4-4M18 14H2l4 4','M5 2h10v16H5zM8 6h4M8 10h4M8 14h2'][i]"/></svg>
          {{ label }}</button></nav>
        <div class="account"><strong>{{user.actor}}</strong><span>{{user.role}} · {{user.operator||'sandbox'}}</span><button @click="logout">Sign out</button></div>
      </template>
      <form v-else method="post" action="/auth/login">
        <small>Local sandbox</small>
        <h1>Round desk</h1>
        <p>Inspect game events, trace wallet receipts and reconcile both journals.</p>
        <label>Test identity<select name="user"><option value="support">Support · Read only</option><option value="finance">Finance · Operations</option><option value="reviewer">Finance · Reviewer</option><option value="outside">Support · Other operator</option><option value="admin">Admin · Studios and operators</option><option value="artist">Artist · Orchard Lab</option><option value="maker">Maker · Studio member</option><option value="publisher">Publisher · Release approval</option><option value="partner">Partner · Operator</option><option value="single">Test · Missing MFA</option></select></label>
        <button class="primary">Sign in with OIDC <span>→</span></button>
        <p class="note">Simulated identities and MFA. Test funds only.</p>
      </form>
    </aside>
    <main v-if="user">
      <header><span>Workspace &nbsp; / &nbsp; <b>{{ user.operator || user.role }}</b></span><span class="env">● &nbsp; Sandbox</span></header>
      <Panel v-if="panel" :role="user.role" :view="view" :key="view" />
      <article v-else>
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
                <details :open="fruit.length===0"><summary>Recorded events</summary><pre>{{JSON.stringify(replay.state,null,2)}}</pre></details>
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
            <p class="empty" v-else>Play a round in <a href="http://127.0.0.1:18089/" target="_blank" rel="noopener">Orchard</a> and refresh to see it here.</p>
          </section>
        </template>
        <section v-if="view==='Reconciliation'">
          <h2 class="heading">Open discrepancies · {{data.cases.length}}</h2>
          <div class="actions details" v-if="finance"><label>UTC day <input type="date" v-model="date"></label><button class="primary" :disabled="!bounds" @click="run(compare)">Check journals</button><button :disabled="!bounds" @click="run(download)">Export JSON</button></div>
          <p v-if="!data.cases.length" class="empty">No outstanding discrepancies.</p>
          <table v-else><thead><tr><th>Operation</th><th>Reason</th><th>Last check · UTC</th></tr></thead><tbody><tr v-for="c in data.cases" :key="c.operation"><td><button class="link" @click="run(()=>open(c.operation))">{{c.operation}}</button></td><td>{{c.reason}}</td><td>{{stamp(c.checked_at)}}</td></tr></tbody></table>
        </section>
        <section v-if="view==='Audit log'"><h2 class="heading">Recent activity</h2><table><thead><tr><th>Time · UTC</th><th>Actor</th><th>Action</th><th>Target</th><th>Reason</th></tr></thead><tbody><tr v-for="(a,i) in data.audit" :key="i"><td>{{stamp(a.at)}}</td><td>{{a.actor}}</td><td>{{a.action}}</td><td>{{a.target}}</td><td>{{a.reason}}</td></tr></tbody></table></section>
      </article>
    </main>
  </div>
</template>
<style src="./desk.css"></style>
