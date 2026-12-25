// Bundle the GPU path locally. The sandbox has no CDN access and disallows eval.
import {build} from 'esbuild'
import {readFile, readdir, writeFile, mkdir} from 'node:fs/promises'
import path from 'node:path'
import sharp from 'sharp'

const [input,out]=process.argv.slice(2)
await mkdir(out,{recursive:true})
const bundle=await build({entryPoints:['webgl.js'],bundle:true,format:'esm',target:'es2022',
  minify:true,write:false,metafile:true})
const deps=new Set()
for(const [file,part] of Object.entries(Object.values(bundle.metafile.outputs)[0].inputs)){
  if(!file.startsWith('node_modules/') || !part.bytesInOutput)continue
  deps.add(file.split('/').slice(0,file.startsWith('node_modules/@')?3:2).join('/'))
}
const notices=[]
for(const dir of [...deps].sort()){
  const pkg=JSON.parse(await readFile(path.join(dir,'package.json')))
  const licenses=(await readdir(dir)).filter(n=>/^(licen[cs]e|copying|notice)([.-]|$)/i.test(n))
  if(pkg.name==='@pixi/colord' && pkg.version==='2.9.6' && !licenses.length){
    notices.push(pkg.name+' '+pkg.version+'\n'+await readFile('colord-license.md','utf8'))
    continue
  }
  if(!licenses.length)throw Error('Missing license for '+dir)
  for(const name of licenses)notices.push(pkg.name+' '+pkg.version+'\n'+await readFile(path.join(dir,name),'utf8'))
}
const notice='/*!\n'+notices.join('\n').replaceAll('*/','* /')+'\n*/\n'
await writeFile(path.join(out,'webgl.js'),notice+bundle.outputFiles[0].text)
for(const name of ['sky','eclipse','cat','crest','relics','vase','paw']){
  const image=sharp(path.join(input,name+'.png'))
  if(['cat','crest','vase','paw'].includes(name))image.resize({width:720,withoutEnlargement:true})
  await image.webp({quality:name==='relics'?94:87,effort:5}).toFile(path.join(out,name+'.webp'))
}

// Compose the lobby tile from the same assets as the game.
const layer=async (name,width,left,top)=>({
  input:await sharp(path.join(input,name+'.png')).resize(width).png().toBuffer(),left,top
})
await sharp(path.join(input,'sky.png')).resize(1050,600).modulate({brightness:.77})
  .composite([await layer('cat',522,467,48),await layer('crest',517,67,127)])
  .jpeg({quality:92,mozjpeg:true}).toFile(path.join(out,'cover.jpg'))
