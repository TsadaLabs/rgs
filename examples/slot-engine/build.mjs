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
for(const name of ['sky','eclipse','owl','crest','relics']){
  const image=sharp(path.join(input,name+'.png'))
  if(['owl','crest'].includes(name))image.resize({width:720,withoutEnlargement:true})
  await image.webp({quality:name==='relics'?94:87,effort:5}).toFile(path.join(out,name+'.webp'))
}
