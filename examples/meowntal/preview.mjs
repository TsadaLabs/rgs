// Bundle a portable walkthrough. Its scripted wallet never enters the RGS ZIP.
import {readFile,writeFile} from 'node:fs/promises'
import {createRequire} from 'node:module'
const require=createRequire(new URL('../slot-engine/package.json',import.meta.url))
const sharp=require('sharp')
const {build}=require('esbuild')
const out='../../bin/games/meowntal'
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
            const feature=mode==='LOOP'||index++%10===1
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
  .replace('A regular spin has','This demo shows a loop on spin 2. In the server game a regular spin has')
  .replace('Test funds only. Theoretical RTP 100% in each mode.', 'Scripted demo. Results do not reflect actual probabilities.')
for(const asset of ['rooms','logo','run','loot','chief']){
  const path='./assets/'+asset+'.webp'
  html=html.replaceAll(path,'data:image/webp;base64,'+(await readFile(path)).toString('base64'))
}
await writeFile(out+'.html',html)
const guard=await sharp('assets/chief.webp').resize(580).png().toBuffer()
const logo=await sharp('assets/logo.webp').resize(635).png().toBuffer()
const cat=await sharp('assets/run.webp').extract({left:0,top:0,width:660,height:420}).resize(484).png().toBuffer()
await sharp('assets/rooms.webp').resize(1050,600).modulate({brightness:.63}).composite([
  {input:cat,left:38,top:210},{input:guard,left:470,top:20},{input:logo,left:15,top:22}
]).jpeg({quality:92}).toFile(out+'.jpg')
