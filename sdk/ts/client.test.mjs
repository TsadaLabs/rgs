import test from 'node:test'
import assert from 'node:assert/strict'
import {connect} from './browser/index.js'

function fixture() {
  const values=new Map()
  const storage={
    setItem:(k,v)=>values.set(k,v),
    getItem:k=>values.get(k),
    removeItem:k=>values.delete(k)
  }
  const calls=[]
  let owner='A'
  let outcomes=[]
  const transport=async(url,request)=>{
    const data=JSON.parse(request.body||'{}')
    const key=request.headers?.get('Idempotency-Key')
    const path=new URL(url).pathname
    if(path==='/wallet/authenticate') return Response.json({config:{user:{id:owner}},balance:{currency:'USD'}})
    if(request.body){
      const recorded=JSON.parse([...values.values()][0])
      assert.equal(recorded.key,key)
      assert.ok(!JSON.stringify(recorded).includes('synthetic-session'))
    }
    calls.push({path,key,data,bet:request.headers?.get('X-Bet-ID')})
    const next=outcomes.shift()
    if(next instanceof Error)throw next
    return next
  }
  return {values,calls,client:onExit=>connect('https://api.invalid','synthetic-session','prism',storage,transport,onExit),
    login:id=>{owner=id},enqueue:(...items)=>outcomes.push(...items)}
}
test('after response loss only the same owner can resume the saved intent',async()=>{
 const f=fixture()
 const c=f.client()
 await c.authenticate()
 f.enqueue(Error('disconnect'),Response.json({code:'PENDING'},{status:202,headers:{'Retry-After':'1'}}),
   Response.json({round:{betID:7,active:true}}),Response.json({balance:{amount:4}}))
 await assert.rejects(c.play('PULSE',1000000),/disconnect/)
 const other=f.client()
 f.login('B');await other.authenticate()
 assert.equal(await other.resume(),null)
 f.login('A');await other.authenticate('replacement')
 await other.resume()
 assert.equal(f.calls[1].data.sessionID,'replacement')
 assert.equal(new Set(f.calls.map(c=>c.key)).size,1)
 await other.end()
 assert.equal(f.calls.at(-1).bet,'7')
 assert.notEqual(f.calls[0].key,f.calls.at(-1).key)
 assert.equal(f.values.size,0)
})
test('conflicts never create a new command and replay sends no credentials',async()=>{
 const f=fixture(),c=f.client()
 await c.authenticate()
 f.enqueue(Response.json({code:'IDEMPOTENCY_CONFLICT'},{status:409}),
   Response.json({code:'REFUNDED'},{status:409}),Response.json({state:[1]}))
 await assert.rejects(c.play('PULSE',1),/IDEMPOTENCY_CONFLICT/)
 await assert.rejects(c.play('PULSE',2),/RESUME_REQUIRED/)
 await assert.rejects(c.resume(),/REFUNDED/)
 assert.equal(f.values.size,0)
 await assert.rejects(c.replay('https://foreign.invalid/bet/replay/test'),/INVALID_LINK/)
 assert.deepEqual(await c.replay('https://api.invalid/bet/replay/g/v/m/0'),{state:[1]})
 assert.deepEqual(f.calls.at(-1).data,{})
})
test('exit stops new commands, preserves an uncertain play and notifies once', async()=>{
 const f=fixture()
 let exits=0
 const c=f.client(()=>exits++)
 await c.authenticate()
 f.enqueue(Error('disconnect'))
 await assert.rejects(c.play('PULSE',1),/disconnect/)
 c.exit()
 c.exit()
 assert.equal(exits,1)
 await assert.rejects(c.play('PULSE',1),/CLOSED/)
 await assert.rejects(c.resume(),/CLOSED/)
 await assert.rejects(c.balance(),/CLOSED/)
 assert.equal(f.calls.length,1)
 assert.equal(f.values.size,1)
 const next=f.client()
 await next.authenticate()
 f.enqueue(Response.json({round:{betID:7,active:false}}))
 await next.resume()
 assert.equal(f.calls[1].key,f.calls[0].key)
})
