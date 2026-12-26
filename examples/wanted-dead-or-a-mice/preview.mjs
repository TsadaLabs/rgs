// Bundle a portable walkthrough. Its scripted wallet never enters the RGS ZIP.
import {readFile,writeFile} from 'node:fs/promises'
import {createRequire} from 'node:module'
const require=createRequire(new URL('../slot-engine/package.json',import.meta.url))
const sharp=require('sharp')
const {build}=require('esbuild')
const out='../../bin/games/wanted-dead-or-a-mice'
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
            const feature=mode==='DUEL'||index++%10===1
            const state=feature?samples.duels[bonus++%samples.duels.length]:samples.regular[(index-1)%samples.regular.length]
            const payout=stake*state[0].win100/100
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
  .replace('A regular spin has','This demo shows a duel on spin 2. In the server game a regular spin has')
  .replace('Test funds only. Theoretical RTP 100% in each mode.', 'Scripted demo. Results do not reflect actual probabilities.')
for(const asset of ['saloon','logo','icons','cast']){
  const path='./assets/'+asset+'.webp'
  html=html.replaceAll(path,'data:image/webp;base64,'+(await readFile(path)).toString('base64'))
}
await writeFile(out+'.html',html)
const actor=left=>sharp('assets/cast.webp').extract({left,top:0,width:640,height:640}).resize(730).extract({left:75,top:0,width:570,height:600}).png().toBuffer()
await sharp('assets/saloon.webp').resize(1050,600).composite([
  {input:await actor(0),left:-94,top:0},{input:await actor(640),left:574,top:0},
  {input:await sharp('assets/logo.webp').resize(845).png().toBuffer(),top:294,left:103}
]).jpeg({quality:92}).toFile(out+'.jpg')
