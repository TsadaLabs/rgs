// Bundle a portable walkthrough. Its scripted wallet never enters the RGS ZIP.
import {readFile,writeFile} from 'node:fs/promises'
import {createRequire} from 'node:module'
const require=createRequire(new URL('../slot-engine/package.json',import.meta.url))
const sharp=require('sharp')
const {build}=require('esbuild')
const out='../../bin/games/crazy-cat-time'
let input=''
for await(const chunk of process.stdin)input+=chunk
const {assets,config}=JSON.parse(input)
const {outputFiles}=await build({
  entryPoints:['game.js'],bundle:true,format:'esm',write:false,
  plugins:[{name:'offline',setup(b){
    b.onResolve({filter:/^\.\/(pays|sdk)\.js$/},({path})=>({path,namespace:'tour'}))
    b.onLoad({filter:/.*/,namespace:'tour'},({path})=>({contents:path==='./pays.js'?
      'export default '+JSON.stringify(config):
      `export function connect(){
        const wheel=${JSON.stringify(config.wheel)}
        const prices=${JSON.stringify(config.costs)}
        let amount=100000000,index=0,bonus=0
        const balance=()=>({amount,currency:'MEOW'})
        return {
          authenticate:async()=>({balance:balance(),config:{
            betLevels:[1000000,2000000,5000000,10000000],gameModes:Object.entries(prices).map(([mode,costMultiplier])=>({mode,costMultiplier}))}}),
          resume:async()=>null,
          play:async(mode,stake)=>{
            const pick='ABC'.indexOf(mode.at(-1))
            const sector=mode.startsWith('BOX')?0:[4,0,7,10,8,11,0,18,3,14][index++%10]
            const e={type:'show.v1',sector,pick}
            if(!sector){
              e.guest=bonus%6
              e.boxes=Array.from([[2,8,4],[15,1,0],[1,4,8],[0,2,15],[8,0,1],[4,15,2]][bonus++%6])
            }
            e.win100=100*(sector?wheel[sector]:e.boxes[pick])
            const state=[e]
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
  .replace('Each sector','The second demo spin lands on BOX. In the server game each sector')
  .replace('Test funds only. Theoretical RTP 100% in each mode.', 'Scripted demo. Results do not reflect actual probabilities.')
for(const asset of assets){
  const path='./assets/'+asset+'.webp'
  html=html.replaceAll(path,'data:image/webp;base64,'+(await readFile(path)).toString('base64'))
}
await writeFile(out+'.html',html)
const host=await sharp('assets/host.webp').resize({height:600}).png().toBuffer()
const logo=await sharp('assets/logo.webp').resize(560).png().toBuffer()
await sharp('assets/studio.webp').resize(1050,600).composite([
  {input:host,left:20,top:0},{input:logo,left:455,top:99}
]).jpeg({quality:92}).toFile(out+'.jpg')
