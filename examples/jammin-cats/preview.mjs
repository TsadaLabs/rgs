// Bundle a portable walkthrough. Its scripted wallet never enters the RGS ZIP.
import {readFile,writeFile} from 'node:fs/promises'
import {createRequire} from 'node:module'
const require=createRequire(new URL('../slot-engine/package.json',import.meta.url))
const sharp=require('sharp')
const {build}=require('esbuild')
const out='../../bin/games/jammin-cats'
let input=''
for await(const chunk of process.stdin)input+=chunk
const {samples,config}=JSON.parse(input)
const {outputFiles}=await build({
  entryPoints:['game.js'],bundle:true,format:'esm',write:false,
  plugins:[{name:'offline',setup(b){
    b.onResolve({filter:/^\.\/(pays|sdk)\.js$/},({path})=>({path,namespace:'tour'}))
    b.onLoad({filter:/.*/,namespace:'tour'},({path})=>({contents:path==='./pays.js'?
      'export default '+JSON.stringify(config):
      `export function connect(){
        const samples=${JSON.stringify(samples)}
        const prices=${JSON.stringify(config.costs)}
        let amount=100000000,index=0,bonus=0
        const balance=()=>({amount,currency:'MEOW'})
        return {
          authenticate:async()=>({balance:balance(),config:{
            betLevels:[1000000,2000000,5000000,10000000],gameModes:Object.entries(prices).map(([mode,costMultiplier])=>({mode,costMultiplier}))}}),
          resume:async()=>null,
          play:async(mode,stake)=>{
            const feature=mode==='ENCORE'||index++%10===1
            const state=feature?samples.features[bonus++%samples.features.length]:samples.regular[(index-1)%samples.regular.length]
            const payout=stake*state.reduce((sum,e)=>sum+e.win100,0)/100
            amount+=payout-stake*prices[mode]
            return {balance:balance(),round:{state,mode,amount:stake,payout,active:false}}
          }
        }
      }`}))
  }}]
})
const css=await readFile('style.css','utf8')
let html=(await readFile('index.html','utf8'))
  .replace('<link rel="stylesheet" href="./style.css">',()=>'<style>'+css+'</style>')
  .replace('<script type="module" src="./game.js"></script>',()=>'<script type="module">'+outputFiles[0].text+'</script>')
  .replace('Test balance','Scripted demo')
  .replace('A regular spin has','This demo shows an encore on spin 2. In the server game a regular spin has')
  .replace('Test funds only. Theoretical RTP 100% in each mode.', 'Scripted demo. Results do not reflect actual probabilities.')
for(const asset of ['city','logo','singers','cast']){
  const path='./assets/'+asset+'.webp'
  html=html.replaceAll(path,'data:image/webp;base64,'+(await readFile(path)).toString('base64'))
}
await writeFile(out+'.html',html)
const cast=await sharp('assets/cast.webp').extract({left:0,top:0,width:640,height:640}).resize(590).png().toBuffer()
const logo=await sharp('assets/logo.webp').resize(920,290,{fit:'inside'}).png().toBuffer()
const chorus=[]
for(const [x,i] of [1,2,0].entries()){
  const input=await sharp('assets/singers.webp').extract({left:i*400,top:0,width:400,height:400}).resize(276).png().toBuffer()
  chorus.push({input,top:x===1?10:84,left:405+172*x})
}
await sharp('assets/city.webp').resize(1050,600).composite([
  ...chorus,{input:cast,left:-65,top:0},{input:logo,gravity:'south'}
]).jpeg({quality:91}).toFile(out+'.jpg')
