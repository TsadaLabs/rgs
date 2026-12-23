<script setup lang="ts">
import {roles} from '../roles'
const props=defineProps<{role:string,view:string,actor:string,hosted:boolean}>()
const emit=defineEmits<{changed:[],navigate:[view:string],preview:[role:string]}>()
const defaults=reactive({days:'7',currency:'USD',live:true})
function saveSettings(){
  localStorage.setItem('rgs.days',defaults.days)
  localStorage.setItem('rgs.currency',defaults.currency)
  localStorage.setItem('rgs.live',defaults.live?'on':'off')
  message.value='Dashboard defaults saved on this device.'
}
type Studio={id:string,title:string,members:string[]}
type Release={game:string,digest:string}
type Mode={name:string,cost:number,max:number,rtp:string,hit:string,payouts:Record<string,number>}
type Draft=Release&{uploader:string,studio:string,status:string,warm:boolean,problem?:string,report?:{modes:Mode[],preview:unknown},prior?:{modes:Mode[]}}
type Assignment=Release&{operator:string,enabled:boolean,currency:string,countries:string[],min_units:number,max_units:number,previous:string}
type Overview={games:{id:string,studio:string,versions:number,active:number}[],studios:Studio[],packages:Draft[],wallets:{operator:string,environment:string,endpoint:string,generation:number,ready:number}[],assignments:Assignment[],releases:Release[],daily:any[],monitor:any[]}
const info=ref<Overview>()
const message=ref(''),url=ref(''),busy=ref(false)
const studio=ref(''),title=ref(''),member=ref('maker')
const game=ref('prism'),operator=ref('partner'),release=ref('')
const countries=ref('CA'),currency=ref('USD'),min=ref(1),max=ref(10)
const files=ref<HTMLInputElement>()
const preview=ref<{digest:string,html:string}>()
async function inspect(digest:string){
  const res=await $fetch<{html:string}>('/api/panel/preview/'+digest)
  preview.value={digest,html:res.html}
}
const player=ref('player-42')
const percent=(value:string)=> (Number(value)*100).toFixed(2)+'%'
const unit=(n:number)=> (n/1000000).toFixed(2)
const short=(s:string)=>s.slice(0,10)
const selected=computed(()=>info.value?.releases.find(v=>v.digest===release.value))
const prior=(p:Draft,m:Mode)=>p.prior?.modes?.find(x=>x.name===m.name)
async function refresh(){
  info.value=await $fetch<Overview>('/api/panel')
  if(props.view==='Releases' && !studio.value && info.value.studios.length===1)studio.value=info.value.studios[0]!.id
}
async function run(fn:()=>Promise<void>){
  busy.value=true
  message.value=''
  url.value=''
  try{await fn();await refresh()}catch(e:any){
    if(e.status===401)location.reload()
    message.value=e.status===403?'Access denied.':'Request failed. Check the current assignment and input.'
  }finally{busy.value=false}
}
const post=(action:string,body:object)=>$fetch<any>('/api/panel/actions/'+action,{method:'POST',body})
function change(action:string,body:object){
  return run(async()=>{ await post(action,body);emit('changed');message.value='Saved.' })
}
function assign(){
  if(!selected.value)return
  return change('policy',{operator:operator.value,...selected.value,currency:currency.value,countries:countries.value.split(',').map(s=>s.trim().toUpperCase()),min:Math.round(min.value*1e6),max:Math.round(max.value*1e6)})
}
async function upload(){
  const content:Record<string,string>={}
  for(const file of Array.from(files.value!.files!)){
    if(file.size>3145728||Object.hasOwn(content,file.name))throw Error('invalid file')
    const data=new Uint8Array(await file.arrayBuffer())
    let text=''
    for(let i=0;i<data.length;i+=16384)text+=String.fromCharCode(...data.subarray(i,i+16384))
    content[file.name]=btoa(text)
  }
  await post('upload',{game:game.value,studio:studio.value,files:content})
  message.value='Queued for validation.'
}
async function launch(a:Assignment,kind:string){
  const grant=await post('ticket',{operator:a.operator,game:a.game,player:player.value,kind})
  const result=await $fetch<any>(props.hosted?'/sandbox/ticket':'http://127.0.0.1:18089/sandbox/ticket',{method:'POST',body:new URLSearchParams({ticket:grant.ticket})})
  if(kind==='validate')message.value=result.passed?'Passed · balance, decline, duplicates, win, refund and status':result.failures.join(' · ')
  else url.value=result.url
}
function edit(a:Assignment){
  operator.value=a.operator;release.value=a.digest;countries.value=a.countries.join(',')
  currency.value=a.currency;min.value=a.min_units/1e6;max.value=a.max_units/1e6
}
let timer:ReturnType<typeof setInterval>
onMounted(()=>{
  defaults.days=localStorage.getItem('rgs.days')==='30'?'30':'7'
  defaults.currency=localStorage.getItem('rgs.currency')==='EUR'?'EUR':'USD'
  defaults.live=localStorage.getItem('rgs.live')!=='off'
  run(async()=>{})
  if(['Reports','Performance','Releases','Assignments','Operators','API Keys'].includes(props.view))
    timer=setInterval(()=>{if(!busy.value&&!document.hidden)refresh().catch(e=>{if(e.status===401)location.reload()})},2000)
})
onUnmounted(()=>clearInterval(timer))
</script>
<template>
<article class="panel">
  <div class="line"><h1>{{view}}</h1><button @click="run(async()=>{})">↻ &nbsp;Refresh</button></div>
  <p role="status" v-if="message">{{message}}</p>
  <p v-if="url" class="notice">Launch ready for 60 seconds. &nbsp; <a :href="url" target="_blank" rel="noopener noreferrer">Open game ↗</a></p>
  <template v-if="info">
    <section v-if="view==='Games'">
      <div class="line heading"><h2>Game catalog</h2><button class="primary" @click="emit('navigate','Releases')">Upload a release</button></div>
      <table><thead><tr><th>Game</th><th>Studio</th><th>Releases</th><th>Active operators</th><th>Action</th></tr></thead>
        <tbody><tr v-for="g in info.games" :key="g.id">
          <td><strong>{{g.id==='demo-orchard'?'Orchard':g.id}}</strong></td><td>{{g.studio||'Bundled'}}</td><td>{{g.versions}}</td><td>{{g.active}}</td>
          <td><button class="link" @click="emit('navigate',g.active?'Launch':'Assignments')">{{g.active?'Launch':'Assignments'}} →</button></td>
        </tr></tbody></table>
    </section>
    <template v-if="view==='Users & Roles'">
      <section><h2 class="heading">Sandbox roles</h2>
        <p class="details">Only Super Admin can preview roles. A preview uses the same account and writes to the same sandbox.</p>
        <table><thead><tr><th>Role</th><th>Access</th><th>Preview</th></tr></thead>
          <tbody><tr v-for="r in roles" :key="r.id">
            <td>{{r.name}}</td><td>{{r.hint}}</td><td><button @click="emit('preview',r.id)">Preview {{r.name}}</button></td>
          </tr></tbody></table>
      </section>
      <section><div class="line heading"><h2>Studio members</h2><button @click="emit('navigate','Studios')">Manage members</button></div>
        <div class="details" v-for="s in info.studios" :key="s.id">{{s.title}} · {{s.members.join(', ')||'No members'}}</div>
      </section>
    </template>
    <section v-if="view==='Settings'">
      <h2 class="heading">Dashboard defaults</h2>
      <form class="details actions" @submit.prevent="saveSettings">
        <label>Default currency<select v-model="defaults.currency"><option>USD</option><option>EUR</option></select></label>
        <label>Reporting period<select v-model="defaults.days"><option value="7">Last 7 days</option><option value="30">Last 30 days</option></select></label>
        <label><span><input type="checkbox" v-model="defaults.live"> Refresh every 30 seconds</span></label>
        <button class="primary">Save settings</button>
      </form>
      <p class="details">Preferences apply to this browser. All reports use UTC. All balances are synthetic.</p>
    </section>
    <template v-if="view==='Studios'">
      <section><h2 class="heading">Create studio</h2>
        <form class="details actions" @submit.prevent="change('studio',{studio,title})">
          <label>Studio ID<input v-model="studio" placeholder="north" required></label>
          <label>Display name<input v-model="title" placeholder="North Studio" required></label>
          <button class="primary" :disabled="busy">Create studio</button>
        </form>
      </section>
      <section v-for="s in info.studios" :key="s.id"><h2 class="heading">{{s.title}} &nbsp; <code>{{s.id}}</code></h2>
        <div class="actions details">
          <label>Studio account<select v-model="member"><option>maker</option><option>artist</option></select></label>
          <button @click="change('join',{studio:s.id,member})" :disabled="busy||s.members.includes(member)">Add member</button>
          <button v-for="m in s.members" :key="m" @click="change('remove',{studio:s.id,member:m})">Remove {{m}}</button>
        </div>
      </section>
    </template>
    <template v-if="view==='Releases'">
      <section v-if="role==='studio'||role==='owner'"><h2 class="heading">New version</h2>
        <p class="details">Another account must approve your upload. Switching roles does not change the author.</p>
        <form class="details actions" @submit.prevent="run(upload)">
          <label>Studio<select aria-label="Studio" required v-model="studio"><option disabled value="">Select studio</option><option v-for="s in info.studios" :key="s.id" :value="s.id">{{s.title}}</option></select></label>
          <label>Game ID<input required v-model="game"></label>
          <label>Frontend and math files<input type="file" multiple required ref="files"></label>
          <button class="primary" :disabled="busy">Upload package</button>
        </form>
      </section>
      <p class="empty" v-if="!info.packages.length">No submissions yet.</p>
      <section v-for="p in info.packages" :key="p.digest">
        <div class="line heading"><h2>{{p.game}} &nbsp; <code :title="p.digest">{{short(p.digest)}}</code></h2><em>{{p.warm?'Ready':p.status}}</em></div>
        <p v-if="p.problem" class="details" role="alert">{{p.problem}}</p>
        <template v-if="p.report?.modes">
          <table><thead><tr><th>Mode</th><th>Cost</th><th>Previous RTP</th><th>RTP</th><th>Hit rate</th><th>Max win</th></tr></thead>
          <tbody><tr v-for="m in p.report.modes" :key="m.name"><td>{{m.name}}</td><td>×{{m.cost}}</td><td>{{prior(p,m)?percent(prior(p,m)!.rtp):'—'}}</td><td>{{percent(m.rtp)}}</td><td>{{percent(m.hit)}}</td><td>×{{m.max/100}}</td></tr></tbody></table>
          <div class="details">
            <details><summary>Outcome preview and payout caps</summary>
              <pre>{{JSON.stringify(p.report.preview,null,2)}}</pre>
              <p v-for="m in p.report.modes" :key="m.name"><strong>{{m.name}}</strong> &nbsp; <span v-for="(value,key) in m.payouts" :key="key">{{unit(Number(key))}} → {{unit(value)}} &nbsp; </span></p>
            </details>
            <iframe v-if="preview?.digest===p.digest" sandbox="" referrerpolicy="no-referrer" title="Static game preview" :srcdoc="preview.html"></iframe>
            <button @click="run(()=>inspect(p.digest))">Preview layout</button>
            <p v-if="p.uploader===actor && p.status==='verified'">Awaiting another account’s approval.</p>
            <button v-if="['publisher','owner'].includes(role)&&p.status==='verified'&&p.uploader!==actor" :disabled="busy" class="primary" @click="change('approve',{digest:p.digest})">Approve release</button>
          </div>
        </template>
      </section>
    </template>
    <template v-if="view==='Operators'">
      <section><h2 class="heading">New sandbox</h2>
        <form class="details actions" @submit.prevent="change('create',{operator,endpoint:'https://simulator.invalid/v1/wallet'})">
          <label>Operator ID<input v-model="operator" required></label>
          <label>Allowed wallet<select><option>simulator.invalid/v1/wallet</option></select></label>
          <button class="primary" :disabled="busy">Create sandbox</button>
        </form>
      </section>
    </template>
    <template v-if="['Operators','API Keys'].includes(view)">
      <section><h2 class="heading">Wallet connections</h2>
        <p v-if="view==='API Keys'" class="details">Each simulator holds its signing keys in memory. Rotation updates the wallet connection. Private keys cannot be displayed.</p>
        <table><thead><tr><th>Operator</th><th>Environment</th><th>Signing keys</th><th>Action</th></tr></thead>
          <tbody><tr v-for="w in info.wallets" :key="w.operator"><td>{{w.operator}}</td><td>{{w.environment}}</td><td>•••• · v{{w.generation}} · {{w.ready===w.generation?'Ready':'Connecting'}}</td>
          <td><button :disabled="busy||w.ready!==w.generation" @click="change('rotate',{operator:w.operator})">Rotate keys</button></td></tr></tbody></table>
      </section>
      <section v-if="view==='Operators'"><h2 class="heading">Game policy</h2>
        <form class="details actions" @submit.prevent="assign">
          <label>Operator<select aria-label="Operator" v-model="operator" required><option v-for="w in info.wallets" :key="w.operator">{{w.operator}}</option></select></label>
          <label>Game and release<select aria-label="Game and release" v-model="release" required><option disabled value="">Select release</option><option v-for="v in info.releases" :key="v.digest" :value="v.digest">{{v.game}} · {{short(v.digest)}}</option></select></label>
          <label>Currency<select v-model="currency"><option>USD</option><option>EUR</option></select></label>
          <label>Countries<input v-model="countries" required></label>
          <label>Minimum debit<input type="number" step=".01" min=".01" v-model="min" required></label>
          <label>Maximum debit<input type="number" step=".01" min=".01" v-model="max" required></label>
          <button :disabled="busy" class="primary">Save policy</button>
        </form>
      </section>
    </template>
    <section v-if="['Assignments','Operators','Launch'].includes(view)">
      <h2 class="heading">Game assignments</h2>
      <p class="details" v-if="!info.assignments.length">No game assignments yet.</p>
      <div v-if="view==='Launch'" class="details"><label>Test player<input v-model="player"></label></div>
      <div v-for="a in info.assignments" :key="a.operator+a.game" class="details">
        <div class="line"><strong>{{a.operator}} / {{a.game}}</strong><em>{{a.enabled?'Active':'Paused'}}</em></div>
        <p>{{a.countries.join(', ')}} · {{a.currency}} {{unit(a.min_units)}} – {{unit(a.max_units)}} &nbsp; <code>{{short(a.digest)}}</code></p>
        <div class="actions" v-if="view==='Assignments'">
          <button v-for="v in info.releases.filter(v=>v.game===a.game&&(!a.enabled||a.digest!==v.digest))" :key="v.digest" :disabled="busy" class="primary" @click="change('activate',{operator:a.operator,...v})">Activate {{short(v.digest)}}</button>
          <button v-if="a.enabled" @click="change('pause',{operator:a.operator,game:a.game})">Pause</button>
          <button v-if="a.previous" @click="change('rollback',{operator:a.operator,game:a.game})">Roll back</button>
        </div>
        <button v-if="view==='Operators'" @click="edit(a)">Edit policy</button>
        <p v-if="view==='Launch' && hosted && a.game!=='demo-orchard'">Only Orchard is available on the hosted game origin.</p>
        <div class="actions" v-else-if="view==='Launch' && a.enabled">
          <button class="primary" @click="run(()=>launch(a,'wallet'))">Play with wallet</button>
          <button @click="run(()=>launch(a,'demo'))">Demo</button>
          <button @click="run(()=>launch(a,'validate'))">Self-check</button>
        </div>
      </div>
    </section>
    <template v-if="['Performance','Reports'].includes(view)">
      <section><h2 class="heading">Wallet delivery · last hour</h2>
        <table><thead><tr><th>Operator</th><th>Queue</th><th>Oldest</th><th>p95</th><th>p99</th><th>Errors</th></tr></thead>
        <tbody><tr v-for="m in info.monitor" :key="m.operator"><td>{{m.operator}}</td><td>{{m.pending}}</td><td>{{m.oldest}} s</td><td>{{m.p95==null?'—':Math.round(m.p95)+' ms'}}</td><td>{{m.p99==null?'—':Math.round(m.p99)+' ms'}}</td><td>{{m.errors}}</td></tr></tbody></table>
      </section>
      <section v-if="view==='Reports'"><h2 class="heading">Settlement by day · UTC</h2>
        <table><thead><tr><th>Operator / day</th><th>Game / mode</th><th>Currency</th><th>Closed</th><th>Turnover</th><th>GGR</th><th>RTP</th><th>Open</th><th>Refunds</th></tr></thead>
        <tbody><tr v-for="(d,i) in info.daily" :key="i"><td>{{d.operator}}<br>{{d.day}}</td><td>{{d.game}} / {{d.mode}}<br><code>{{short(d.digest)}}</code></td><td>{{d.currency}}</td><td>{{d.settled}}</td><td>{{unit(d.turnover)}}</td><td>{{unit(d.ggr)}}</td><td>{{d.rtp==null?'—':d.rtp+'%'}}</td><td>{{unit(d.outstanding)}}</td><td>{{d.refunds}}</td></tr></tbody></table>
      </section>
    </template>
  </template>
</article>
</template>
<style scoped>
label{display:grid;gap:6px;color:#516674;font-size:13px;font-weight:600;max-width:100%}
input,select{min-width:0;max-width:100%;font-weight:400;font-size:14px;color:#18323a}
input[type=number]{width:152px}
.actions{align-items:flex-end;gap:16px}
.details strong{color:#193848}
code{font-size:12px;color:#6b7981;font-weight:400}
.notice{background:#d9f6ec;padding:16px;margin-top:18px;border-radius:10px}
details{margin-bottom:16px}
iframe{width:100%;height:520px;display:block;border:0;border-radius:12px;margin:12px 0}
button+button{margin-left:10px}
</style>
