<script setup lang="ts">
type Game={id:string,studio:string,versions:number,active:number}
type Mode={name:string,rtp:string,hit:string,max:number,cost:number}
type Draft={game:string,digest:string,studio:string,title:string,category:string,covered:boolean,status:string,
  problem?:string,warm:boolean,uploader:string,report?:{modes:Mode[]},prior?:{modes:Mode[]}}
type Catalog={games:Game[],studios:{id:string,title:string}[],packages:Draft[],
  wallets:{operator:string,ready:number,generation:number}[],assignments:{game:string,operator:string,enabled:boolean,digest:string}[]}
const props=defineProps<{info:Catalog,hosted:boolean,actor:string}>()
const emit=defineEmits<{refresh:[],navigate:[name:string]}>()
const steps=['Game details','Upload','Validation','Preview','Publish']
const step=ref(0), busy=ref(false), error=ref(''), digest=ref(''), link=ref('')
const title=ref(''),game=ref(''),studio=ref(''),category=ref('Instant'),updating=ref(false)
const cover=ref<File>(),files=ref<File[]>([]),sample=ref(false)
const selected=ref<string[]>([]),replace=ref(false)
const currency=ref('USD'),countries=ref('CA'),min=ref(1),max=ref(10)
const draft=computed(()=>props.info.packages.find(p=>p.digest===digest.value))
const lobby=props.hosted?'https://tsadargs.com/':'http://127.0.0.1:18089/'
const active=(g:Game)=>props.info.assignments.find(a=>a.game===g.id&&a.enabled&&a.operator==='local')
const latest=(g:Game)=>props.info.packages.find(p=>p.game===g.id)
const existing=(op:string)=>props.info.assignments.find(a=>a.game===game.value&&a.operator===op)
const hasPolicy=computed(()=>selected.value.some(op=>existing(op)))
const showPolicy=computed(()=>replace.value||selected.value.some(op=>!existing(op)))
const percent=(value:string)=>(Number(value)*100).toFixed(2)+'%'
const catalog=computed(()=>props.info.games.map(g=>{
  const last=latest(g)
  const live=active(g)||props.info.assignments.find(a=>a.game===g.id&&a.enabled)
  const p=props.info.packages.find(p=>p.digest===live?.digest)||last
  return {g,last,p,live,orchard:g.id==='demo-orchard',pending:last&&last.digest!==live?.digest}
}))
const post=(action:string,body:object)=>$fetch<any>('/api/panel/actions/'+action,{method:'POST',body})
function go(n:number){
  error.value='';link.value='';step.value=n
}
function start(g?:Game,resume?:Draft){
  const item=resume||(g&&latest(g))
  game.value=g?.id||''
  title.value=item?.title||game.value
  category.value=item?.category||'Instant'
  updating.value=!!g
  studio.value=g?.studio||props.info.studios[0]?.id||''
  cover.value=undefined;files.value=[];sample.value=false
  selected.value=[];replace.value=false
  countries.value='CA';currency.value='USD';min.value=1;max.value=10
  digest.value=resume?.digest||''
  go(resume?(resume.warm?4:3):1)
}
function details(){
  if(!updating.value&&props.info.games.some(g=>g.id===game.value)){
    error.value='This game ID is taken. Choose New version in the catalog to update it.'
    return
  }
  go(2)
}
async function run(fn:()=>Promise<void>){
  if(busy.value)return
  busy.value=true;error.value=''
  try{await fn()}catch(e:any){
    if(e.status===401){location.reload();return}
    error.value=e.status===400||e.status===413?'Check the ZIP structure, filenames, image and size limits.':
      e.status===409?'Check for an identical upload, an outdated release or invalid operator limits.':
      e.status?'Request failed. Check your permissions and try again.':e.message||'Try again.'
  }finally{busy.value=false}
}
async function encode(f:Blob){
  const bytes=new Uint8Array(await f.arrayBuffer())
  let s=''
  for(let i=0;i<bytes.length;i+=16384)s+=String.fromCharCode(...bytes.subarray(i,i+16384))
  return btoa(s)
}
function pick(e:Event){return Array.from((e.target as HTMLInputElement).files||[])}
async function upload(){
  const body:any={studio:studio.value,title:title.value,category:category.value,game:game.value}
  if(cover.value){
    if(cover.value.size>524288)throw Error('Choose a cover under 512 KB.')
    body.cover=await encode(cover.value)
  }
  const input=files.value
  if(sample.value)body.archive=await encode(await $fetch<Blob>('/api/panel/prism.zip',{responseType:'blob'}))
  else if(input.length===1&&input[0]!.name.toLowerCase().endsWith('.zip')){
    if(input[0]!.size>250*1024*1024)throw Error('The ZIP must be at most 250 MiB.')
    const form=new FormData()
    form.append('metadata',JSON.stringify(body))
    form.append('archive',input[0]!)
    digest.value=(await $fetch<{digest:string}>('/api/panel/actions/upload',{method:'POST',body:form})).digest
    go(3);emit('refresh')
    return
  }else{
    if(input.length>40||input.reduce((n,f)=>n+f.size,0)>6*1024*1024)throw Error('Choose up to 40 files totaling less than 6 MB.')
    body.files=Object.create(null)
    for(const f of input){
      if(f.size>3145728||Object.hasOwn(body.files,f.name))throw Error('Check for duplicate names or files larger than 3 MB.')
      body.files[f.name]=await encode(f)
    }
  }
  if(JSON.stringify(body).length>=8388608)throw Error('Encoded upload exceeds 8 MB. Reduce the size of the package or cover.')
  digest.value=(await post('upload',body)).digest
  go(3);emit('refresh')
}
async function approve(){
  await post(draft.value!.uploader===props.actor?'sandbox-approve':'approve',{digest:digest.value})
  go(4);emit('refresh')
}
async function preview(){
  link.value=''
  const grant=await post('trial',{game:game.value,digest:digest.value})
  const result=await $fetch<{url:string}>(props.hosted?'/sandbox/ticket':lobby+'sandbox/ticket',
    {method:'POST',body:new URLSearchParams({ticket:grant.ticket})})
  link.value=result.url
}
async function publish(){
  await post('publish',{game:game.value,digest:digest.value,operators:selected.value,replacePolicy:hasPolicy.value&&replace.value,currency:currency.value,
    countries:countries.value.split(',').map(s=>s.trim().toUpperCase()),min:Math.round(min.value*1e6),max:Math.round(max.value*1e6)})
  go(6);emit('refresh')
}
const timer=setInterval(()=>{
  if(!busy.value&&(step.value===3||step.value===4)&&!draft.value?.warm&&!draft.value?.problem)emit('refresh')
},1200)
onUnmounted(()=>clearInterval(timer))
</script>
<template>
  <section v-if="!step">
    <div class="heading line"><h2>Game catalog</h2><button class="primary" @click="start()">+ New game</button></div>
    <table><thead><tr><th>Game</th><th>Studio</th><th>RTP</th><th>Release</th><th>Status</th><th>Actions</th></tr></thead>
      <tbody><tr v-for="{g,last,p,live,orchard,pending} in catalog" :key="g.id">
        <td><div class="game-name"><img v-if="p?.covered" :src="'/api/panel/cover/'+p.digest" alt="">
          <img v-else-if="orchard" :src="'/orchard/orchard.svg'" alt=""><b v-else class="gem">◇</b>
          <div><strong>{{orchard?'Orchard':p?.title||g.id}}</strong><span>{{g.id}} · {{orchard?'Slots':p?.category}}</span></div></div></td>
        <td>{{info.studios.find(s=>s.id===g.studio)?.title||'Bundled'}}</td>
        <td>{{orchard?'95%':[...new Set(p?.report?.modes?.map(m=>percent(m.rtp)))].join(' / ')||'—'}}</td>
        <td><code>{{(live?.digest||p?.digest)?.slice(0,10)||'—'}}</code><span>{{g.versions}} approved</span></td>
        <td><em :class="{CLOSED:g.active}">{{g.active?'Live · '+g.active: g.versions?'Paused':'Draft'}}</em>
          <span v-if="pending">{{last?.problem?'Validation failed':last?.warm?'Ready to publish':last?.status}}</span></td>
        <td><div class="row">
          <button v-if="pending&&last" class="link" @click="start(g,last)">Continue</button>
          <button v-if="g.active" class="link" @click="emit('navigate','Launch')">Launch</button>
          <button v-if="!orchard" class="link" @click="start(g)">New version</button>
          <button v-if="last?.warm&&!pending" class="link" @click="start(g,last)">Publish</button>
          <button v-if="orchard" class="link" @click="emit('navigate','Assignments')">Assignments</button>
        </div></td>
      </tr></tbody>
    </table>
  </section>
  <section v-else class="wizard">
    <div class="line heading"><h2>{{updating?'New version':'New game'}}{{title?' · '+title:''}}</h2>
      <button class="link" :disabled="busy" @click="go(0)">Back to catalog</button></div>
    <ol v-if="step<=5">
      <li v-for="(label,i) in steps" :key="label" :class="{past:step>i+1,here:step===i+1}" :aria-current="step===i+1?'step':undefined"><b>{{step>i+1?'✓':i+1}}</b>{{label}}</li>
    </ol>
    <p v-if="error" role="alert">{{error}}</p>
    <form v-show="step===1" @submit.prevent="details" class="details">
      <h2>Game details</h2><p>Choose the studio and how the game appears in the lobby.</p>
      <div class="fields">
        <label>Game name<input required maxlength="80" placeholder="Game title" v-model.trim="title"></label>
        <label>Game ID<input required :disabled="updating" pattern="[a-z][a-z0-9\-]{1,39}" maxlength="40" placeholder="game-id" v-model.trim="game"></label>
        <label>Studio<select required v-model="studio" :disabled="updating"><option value="" disabled>Choose studio</option><option v-for="s in info.studios" :key="s.id" :value="s.id">{{s.title}}</option></select></label>
        <label>Category<select v-model="category"><option>Instant</option><option>Slots</option></select></label>
      </div>
      <label>Cover image · optional<input type="file" accept="image/png,image/jpeg" @change="e=>cover=pick(e)[0]"></label>
      <p>PNG or JPEG, up to 512 KB. A default illustration is used without a cover.</p>
      <div class="line"><button type="button" class="link" @click="emit('navigate','Studios')">Manage studios</button><button class="primary">Continue to upload →</button></div>
    </form>
    <form v-show="step===2" class="details" @submit.prevent="run(upload)">
      <h2>Upload game package</h2>
      <p>Select a ZIP or individual frontend and math files. Include index.html and index.json. Use relative asset paths and import connect from ./sdk.js.</p>
      <label class="picker">Game files<input type="file" multiple @change="e=>{files=pick(e);sample=false}"></label>
      <p>ZIP up to 250 MiB compressed and expanded, 2,000 files total. Place images, audio, fonts and animation data in assets/ (32 MiB each). Keep code and math at the root (40 files, 3 MiB each, 8 MiB after encoding).</p>
      <div v-if="!hosted" class="row"><button type="button" :disabled="busy" @click="sample=true">Use Prism sample</button>
        <a :href="'/api/panel/prism.zip'" download>Download Prism ZIP</a></div>
      <p v-if="sample" role="status">Prism sample selected. This replaces any file selection.</p>
      <div class="line"><button type="button" :disabled="busy" @click="go(1)">Back</button><button class="primary" :disabled="busy||(!sample&&!files.length)">{{busy?'Uploading…':'Upload and validate'}}</button></div>
    </form>
    <div v-if="step===3" class="details">
      <h2>Validation</h2>
      <p v-if="draft?.problem" role="alert">{{draft.problem}}</p>
      <p v-else-if="!draft?.report?.modes" role="status">Checking frontend files and math tables…</p>
      <template v-else>
        <p>Package verified · {{digest.slice(0,10)}}. Check the theoretical results before running this code.</p>
        <table><thead><tr><th>Mode</th><th>Cost</th><th>Previous RTP</th><th>RTP</th><th>Hit rate</th><th>Max win</th></tr></thead>
          <tbody><tr v-for="m in draft.report.modes" :key="m.name"><td>{{m.name}}</td><td>×{{m.cost}}</td><td>{{draft.prior?.modes?.find(x=>x.name===m.name)?percent(draft.prior.modes.find(x=>x.name===m.name)!.rtp):'—'}}</td><td>{{percent(m.rtp)}}</td><td>{{percent(m.hit)}}</td><td>×{{m.max/100}}</td></tr></tbody>
        </table>
        <p>Sandbox approval is recorded in the audit log. Approval makes the release available for testing. It stays out of the lobby until activation.</p>
      </template>
      <div class="line"><button :disabled="busy" @click="go(2)">Change files</button>
        <button v-if="draft?.status==='verified'" class="primary" :disabled="busy" @click="run(approve)">Approve in sandbox</button>
        <button v-if="draft?.status==='approved'" class="primary" @click="go(4)">Continue to preview</button>
      </div>
    </div>
    <div v-if="step===4" class="details">
      <h2>Playable preview</h2><p>Try this release with 100 USD in demo funds. Existing assignments stay unchanged.</p>
      <p v-if="draft?.problem" role="alert">{{draft.problem}}</p>
      <p v-else-if="!draft?.warm" role="status">Preparing the game…</p>
      <div v-else class="row">
        <button :disabled="busy" @click="run(preview)">{{link?'Renew preview link':'Create preview link'}}</button>
        <a v-if="link" :href="link" target="_blank" rel="noopener noreferrer">Open preview ↗</a>
        <span v-if="link">Single use · 60 seconds</span>
      </div>
      <div class="line"><button @click="go(3)">View validation</button>
        <button class="primary" :disabled="busy||!draft?.warm" @click="go(5)">Choose operators →</button></div>
    </div>
    <form v-if="step===5" class="details" @submit.prevent="run(publish)">
      <h2>Publish release · {{digest.slice(0,10)}}</h2>
      <p>Select operators to activate this release. Unselected operators keep their current versions.</p>
      <label class="choice" v-for="w in info.wallets" :key="w.operator">
        <input type="checkbox" v-model="selected" :value="w.operator" :disabled="w.ready!==w.generation">
        {{w.operator}} {{w.operator==='local'?' · Public lobby':''}} {{w.ready!==w.generation?' · Connecting':''}}
      </label>
      <p v-if="selected.includes('local')">This version will be playable by anyone visiting the public demo lobby.</p>
      <label v-if="hasPolicy" class="choice"><input type="checkbox" v-model="replace">Replace existing operator limits and currency</label>
      <div v-if="showPolicy" class="fields">
        <label>Currency<select v-model="currency"><option>USD</option><option>EUR</option></select></label>
        <label>Countries<input required v-model="countries" placeholder="CA, GB"></label>
        <label>Minimum debit<input type="number" step=".01" min=".01" required v-model.number="min"></label>
        <label>Maximum debit<input type="number" step=".01" :min="min" required v-model.number="max"></label>
      </div>
      <p v-if="hasPolicy&&!replace">Existing policies are preserved. Any new assignments use the settings above.</p>
      <div class="line"><button type="button" :disabled="busy" @click="go(4)">Back</button>
        <button :disabled="busy||!selected.length" class="primary">{{busy?'Publishing…':'Publish game'}}</button></div>
    </form>
    <div v-if="step===6" class="details">
      <h2>Game published</h2><p>{{title}} is active for {{selected.join(', ')}}. Use Assignments to pause or roll back the release.</p>
      <div class="row"><a v-if="selected.includes('local')" :href="lobby" target="_blank" rel="noopener">Open lobby ↗</a>
        <button @click="emit('navigate','Launch')">Launch</button><button @click="emit('navigate','Assignments')">Assignments</button></div>
    </div>
  </section>
</template>
<style scoped>
.game-name,.row,ol,li,.choice{display:flex;align-items:center;gap:12px}
.row{flex-wrap:wrap;gap:16px}
.game-name img,.gem{width:42px;height:42px;object-fit:cover;border-radius:10px}
.gem{display:grid;place-items:center;background:#342967;color:#e3ddff;font-size:26px}
span{display:block;color:#697d8b;font-size:12px}
.wizard h2{overflow-wrap:anywhere;min-width:0}
ol{list-style:none;padding:17px 24px;margin:0;background:#f7fafb;border-top:1px solid #e6eced;gap:clamp(12px,3vw,48px);flex-wrap:wrap}
li{color:#647586;font-size:13px;font-weight:600;gap:8px}
li b{background:#e8eef2;display:grid;place-items:center;border-radius:50%;width:26px;height:26px}
.here,.past{color:#067460}
.here b{background:#067460;color:white}
.past b{background:#d7f4e9}
.details{padding:26px;display:grid;gap:18px;min-width:0}
.details p{margin:0;max-width:76ch}
.details .line{padding-top:18px;border-top:1px solid #e2e8eb}
.fields{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:18px;max-width:810px}
label:not(.choice){display:grid;gap:7px;min-width:0;font-size:13px;font-weight:600}
input,select{min-width:0;max-width:100%;font-weight:400}
input[type=checkbox]{accent-color:#067460;width:17px;height:17px}
input[type=file]{padding:10px;width:100%;max-width:810px}
.picker{padding:22px;border:1px dashed #9cbdb7;background:#f3fbf9;border-radius:12px}
.choice{cursor:pointer}
@media(max-width:680px){.fields{grid-template-columns:1fr}.details{padding:16px}ol{gap:9px;padding:12px}li:not(.here){font-size:0;gap:0}.wizard button{white-space:normal}}
</style>
