// Compose a standalone, scripted tour, isolated from the uploaded package.
import {resolve} from "node:path"
import {readFile,writeFile} from 'node:fs/promises'
import {createRequire} from 'node:module'
const require=createRequire(new URL('../slot-engine/package.json',import.meta.url))
const sharp=require('sharp')
const {build}=require('esbuild')
const out='../../bin/games/treat-bonanza'
let input=''
for await(const chunk of process.stdin)input+=chunk
const {samples,pays,costs}=JSON.parse(input)
const {outputFiles}=await build({
  entryPoints:['game.js'],bundle:true,format:'esm',write:false,
  plugins:[{name:'offline',setup(b){
    b.onResolve({filter:/^\.\/cascade\.js$/},()=>({path:resolve("../cascades/cascade.js")}))
    b.onResolve({filter:/^\.\/(pays|sdk)\.js$/},({path})=>({path,namespace:'tour'}))
    b.onLoad({filter:/.*/,namespace:'tour'},({path})=>({contents:path==='./pays.js'?
      'export const pays='+JSON.stringify(pays)+';export const costs='+JSON.stringify(costs):
      `export function connect(){
        const samples=${JSON.stringify(samples)}
        const prices=${JSON.stringify(costs)}
        let amount=100000000,index=0,bonus=0
        const balance=()=>({amount,currency:'MEOW'})
        return {
          authenticate:async()=>({balance:balance(),config:{
            betLevels:[1000000,2000000,5000000,10000000],gameModes:Object.entries(prices).map(([mode,costMultiplier])=>({mode,costMultiplier}))}}),
          resume:async()=>null,
          play:async(mode,stake)=>{
            const feature=mode==='NINE'||(index++%(mode==='CATNIP'?5:10)===1)
            const state=feature?samples.features[bonus++%samples.features.length]:samples.regular[(index-1)%samples.regular.length]
            const payout=stake*state.reduce((v,e)=>v+e.win100,0)/100
            amount+=payout-stake*prices[mode]
            return {balance:balance(),round:{state,mode,amount:stake,payout,active:false}}
          }
        }
      }`}))
  }}]
})
const css=await readFile("style.css","utf8")
let html=(await readFile('index.html','utf8'))
  .replace('<link rel="stylesheet" href="./style.css">',()=>'<style>'+css+'</style>')
  .replace('<script type="module" src="./game.js"></script>',()=>'<script type="module">'+outputFiles[0].text+'</script>')
  .replace('Test balance','Scripted demo')
  .replace('Theoretical RTP 100% over many rounds.', 'Scripted demo. The examples do not simulate actual odds.')
html=html.replace('Test funds only · Theoretical RTP 100%', 'Scripted demo · First bonus on spin 2')
  .replace('Base has a 1% bonus chance.', 'In the server game, Base has a 1% bonus chance.')
for(const asset of ['sweets','candy','logo','bonus']){
  const path='./assets/'+asset+'.webp'
  html=html.replaceAll(path,'data:image/webp;base64,'+(await readFile(path)).toString('base64'))
}
await writeFile(out+'.html',html)
const logo=await sharp('assets/logo.webp').resize(754).png().toBuffer()
await sharp('assets/candy.webp').resize(1050,600)
  .composite([{input:logo,gravity:'center'}])
  .jpeg({quality:92}).toFile(out+'.jpg')
