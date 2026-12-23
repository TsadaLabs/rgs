<script setup lang="ts">
import {roles} from './roles'
type Session = { actor:string, role:string, operator:string, studio?:string, canPreview:boolean, hosted:boolean, source?:string, version?:string }
type Choices = { studios:{id:string,title:string}[], wallets:{operator:string}[] }
const groups = [
  {title:'',items:['Dashboard']},
  {title:'Games',items:['Games','Studios','Releases']},
  {title:'Operators',items:['Operators','Assignments','Launch']},
  {title:'Operations',items:['Rounds','Transactions','Reconciliation','Refunds']},
  {title:'Analytics',items:['Reports','Performance']},
  {title:'System',items:['Users & Roles','API Keys','Audit log','Settings']}
]
const operations=['Rounds','Transactions','Reconciliation','Refunds','Audit log']
const pages:Record<string,string[]>={
  owner:groups.flatMap(g=>g.items),
  admin:['Studios','Operators','Launch','Reports','API Keys'],
  publisher:['Releases','Assignments'], studio:['Releases'], operator:['Launch','Reports','Performance'],
  support:['Rounds','Transactions','Reconciliation','Audit log'], finance:operations
}
const user=ref<Session>(), ready=ref(false), busy=ref(false), failure=ref('')
const view=ref(''), initial=ref<string|number>(), operator=ref('local')
const choices=ref<Choices>({studios:[],wallets:[]})
const menu=ref(false), drawer=ref(false), selecting=ref('')
const owner=computed(()=>user.value?.role==='owner')
const roleName=computed(()=>owner.value?'Super Admin':roles.find(r=>r.id===user.value?.role)?.name)
const context=computed(()=>user.value?.studio||user.value?.operator||'Platform')
const sections=computed(()=>groups.map(g=>({...g,items:g.items.filter(i=>pages[user.value!.role]!.includes(i))})).filter(g=>g.items.length))
const scoped=computed(()=>owner.value && operations.includes(view.value) && view.value!=='Audit log')
const previewing=computed(()=>user.value?.canPreview&&!owner.value)
const scopeOptions=computed(()=>selecting.value==='studio'?choices.value.studios:choices.value.wallets.map(w=>({id:w.operator,title:w.operator})))
const channel=typeof BroadcastChannel!=='undefined'?new BroadcastChannel('tsada-console'):null
if(channel)channel.onmessage=event=>{
  if(event.data==='logout' && user.value?.hosted)location.assign('/cdn-cgi/access/logout')
  else location.reload()
}
onUnmounted(()=>channel?.close())
function closeMenus(){menu.value=false;drawer.value=false;selecting.value=''}
function navigate(name:string,id?:string|number,op?:string){
  if(op)operator.value=op
  view.value=name
  initial.value=id
  closeMenus()
  window.scrollTo(0,0)
}
async function loadChoices(){
  const current=user.value
  const result=await $fetch<Choices>('/api/panel')
  if(current===user.value)choices.value={studios:result.studios,wallets:result.wallets}
}
async function enter(session:Session){
  user.value=session
  operator.value=session.operator||'local'
  navigate(pages[session.role]![0]!)
  choices.value={studios:[],wallets:[]}
  if(session.role==='owner')await loadChoices().catch(()=>{failure.value='Failed to load studios and operators. Refresh to retry.'})
}
async function toggleMenu(){
  if(menu.value){closeMenus();return}
  failure.value=''
  menu.value=true
  try{await loadChoices()}catch(e:any){
    if(e.status===401)location.reload()
    else failure.value='Could not load workspaces. Try again.'
  }
}
async function switchRole(role:string,scope=''){
  if(busy.value)return
  busy.value=true
  failure.value=''
  try{
    const next=await $fetch<Session>('/api/preview',{method:'POST',body:{role,scope}})
    channel?.postMessage('role')
    await enter(next)
  }catch(e:any){
    if(e.status===401)location.reload()
    else failure.value='Role change failed. Refresh and try again.'
  }finally{busy.value=false}
}
function selectRole(role:string){
  if(['admin','publisher'].includes(role))return switchRole(role)
  menu.value=true
  selecting.value=role
}
async function logout(){
  try{await $fetch('/api/logout',{method:'POST'})}catch(e:any){if(e.status!==401){failure.value='Sign out failed. Try again.';return}}
  channel?.postMessage('logout')
  if(user.value?.hosted)location.assign('/cdn-cgi/access/logout')
  else location.reload()
}
onMounted(async()=>{
  try{await enter(await $fetch<Session>('/api/session',{method:'POST'}))}
  catch(e:any){if(e.status!==401)failure.value='Could not load the workspace. Refresh to retry.'}
  finally{ready.value=true}
})
</script>
<template>
  <div v-if="ready" :class="user?'workspace':'login'" @keydown.esc="closeMenus">
    <button v-if="drawer" class="scrim" aria-label="Close navigation" @click="closeMenus"></button>
    <aside :class="{revealed:drawer}">
      <div class="brand"><svg viewBox="0 0 36 36" width="32" fill="none" stroke="#61e3ba" stroke-width="4"><path d="M18 3 32 11v14L18 33 4 25V11Z M4 11l14 8 14-8 M18 19v14"/></svg>Tsada RGS</div>
      <template v-if="user">
        <nav aria-label="Workspace">
          <div v-for="group in sections" :key="group.title">
            <small v-if="group.title">{{group.title}}</small>
            <button v-for="label in group.items" :key="label" :class="{current:view===label}" :aria-current="view===label?'page':undefined" @click="navigate(label)">
              <DeskIcon :name="label"/>{{label}}
            </button>
          </div>
        </nav>
        <div class="account">
          <span>{{roleName}} · {{context}}</span>
          <button @click="logout"><DeskIcon name="exit"/>Sign out</button>
        </div>
      </template>
      <form v-else-if="!failure" method="post" action="/auth/login">
        <small>Local sandbox</small>
        <h1>Choose a workspace</h1>
        <p>Start with Super Admin to explore every section and preview roles.</p>
        <label>Test identity<select name="user">
          <option value="owner">Super Admin · All sections</option>
          <optgroup label="Platform">
            <option value="admin">Admin · Studios and operators</option>
            <option value="artist">Artist · Orchard Lab</option>
            <option value="maker">Maker · Studio member</option>
            <option value="publisher">Publisher · Release approval</option>
            <option value="partner">Partner · Operator</option>
          </optgroup>
          <optgroup label="Operations">
            <option value="support">Support · Read only</option>
            <option value="finance">Finance · Operations</option>
            <option value="reviewer">Finance · Reviewer</option>
          </optgroup>
          <optgroup label="Access tests">
            <option value="outside">Support · Other operator</option>
            <option value="single">Test · Missing MFA</option>
          </optgroup>
        </select></label>
        <button class="primary">Sign in with OIDC <span>→</span></button>
        <p class="note">Simulated identities and MFA. Test funds only.</p>
      </form>
      <p v-else role="alert">{{failure}}</p>
      <a v-if="user?.source" class="source" :href="user.source">Source code · {{user.version}}</a>
    </aside>
    <main v-if="user">
      <header>
        <button class="menu-toggle" aria-label="Open navigation" @click="drawer=true"><DeskIcon name="menu"/></button>
        <span class="crumb">Workspace &nbsp; / &nbsp; <b>{{context}}</b></span>
        <span class="env">● &nbsp; Sandbox</span>
        <button v-if="previewing" class="back" :disabled="busy" @click="switchRole('owner')"><DeskIcon name="back"/>Back to Super Admin</button>
        <div v-if="owner" class="role-picker">
          <button class="role-toggle" :aria-expanded="menu" @click="toggleMenu"><DeskIcon name="Users & Roles"/>Super Admin<DeskIcon name="down"/></button>
          <template v-if="menu">
            <button class="dismiss" aria-label="Close role menu" @click="closeMenus"></button>
            <div class="role-options">
              <template v-if="!selecting">
                <strong>Preview as</strong>
                <button v-for="r in roles" :key="r.id" :disabled="busy" @click="selectRole(r.id)">
                  <span>{{r.name}}<small>{{r.hint}}</small></span><DeskIcon name="right"/>
                </button>
                <p>Actions affect the sandbox and keep your audit identity.</p>
              </template>
              <template v-else>
                <button @click="selecting=''"><DeskIcon name="back"/>Choose {{selecting==='studio'?'studio':'operator'}}</button>
                <button v-for="item in scopeOptions" :key="item.id" :disabled="busy" @click="switchRole(selecting,item.id)">{{item.title}}<DeskIcon name="right"/></button>
                <p v-if="!scopeOptions.length">No matching workspaces.</p>
              </template>
            </div>
          </template>
        </div>
        <b v-else class="role-label">{{previewing?'Preview · ':''}}{{roleName}} · {{context}}</b>
      </header>
      <p v-if="failure" role="alert">{{failure}}</p>
      <div v-if="scoped" class="scope"><label>Operator <select v-model="operator" @change="initial=undefined">
        <option v-for="w in choices.wallets" :key="w.operator">{{w.operator}}</option>
      </select></label></div>
      <Dashboard v-if="view==='Dashboard'" @navigate="navigate"/>
      <Operations v-else-if="operations.includes(view)" :key="[view,operator,initial,user.role].join('/')" :initial="initial"
        :user="{...user,operator}" :hosted="user.hosted" :view="view" @open="id=>navigate('Rounds',id)"/>
      <Panel v-else :key="[view,user.role].join('/')" :role="user.role" :actor="user.actor" :hosted="user.hosted" :view="view"
        @changed="owner && loadChoices()" @navigate="navigate" @preview="selectRole"/>
    </main>
  </div>
</template>
<style src="./desk.css"></style>
