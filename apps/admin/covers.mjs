// Render lobby art from the same sprites as the six local instant games.
import { readFile, writeFile } from 'node:fs/promises'
import { chromium } from 'playwright-core'
import { resolve } from 'node:path'

const root=resolve(process.env.GAMES || '../../bin/games')
const browser=await chromium.launch({executablePath:process.env.CHROME || '/usr/bin/chromium'})
try {
  for (const {game} of JSON.parse(await readFile(root+'/report.json'))) {
    const page=await browser.newPage()
    await page.route('**/*',async route=>{
      const file=new URL(route.request().url()).pathname.slice(1)
      if(!file) return route.fulfill({contentType:'text/html',body:'<canvas width="840" height="480"></canvas>'})
      if(!['art.js','config.js','mascot.webp'].includes(file)) return route.abort()
      const contentType=file.endsWith('.webp')?'image/webp':'text/javascript'
      await route.fulfill({contentType,path:resolve(root,game,file)})
    })
    await page.goto('http://illustration.invalid/')
    const data=await page.evaluate(async()=>{
      const {default:config}=await import('./config.js')
      const {cat,cream,ink,loadMascot,star,tau}=await import('./art.js')
      await loadMascot()
      const canvas=document.querySelector('canvas'), c=canvas.getContext('2d')
      const bg=c.createRadialGradient(208,238,30,243,236,585)
      bg.addColorStop(0,config.color)
      bg.addColorStop(.51,'#722fc1')
      bg.addColorStop(1,'#280d44')
      c.fillStyle=bg
      c.fillRect(0,0,840,480)
      c.save()
      c.translate(240,230)
      for(let i=0;i<21;i++){
        c.rotate(tau/21)
        c.fillStyle='#24093730'
        c.beginPath(); c.moveTo(0,0); c.lineTo(710,-50); c.lineTo(710,50); c.fill()
      }
      c.restore()
      for(const [a,b,r] of [[75,54,32],[407,81,19],[795,92,28],[762,406,19],[735,420,9],[454,394,22],[45,365,16]]){
        star(c,a,b,r,cream)
      }
      cat(c,219,242,429)
      c.translate(616,240)
      c.rotate(-.10)
      c.textAlign='center'
      c.textBaseline='middle'
      c.lineJoin='round'
      const lines=config.id==='limbo'?['Meowl','tiplier']:config.title.split(' ')
      const size=lines.length===2?99:82
      for(const [i,line] of lines.entries()){
        const label=line.toUpperCase()
        const y=(i-(lines.length-1)/2)*size*.97
        c.font='italic 1000 '+size+'px "Arial Black",system-ui,sans-serif'
        c.strokeStyle=ink
        c.lineWidth=19
        c.strokeText(label,0,y+8,373)
        c.strokeText(label,0,y,373)
        c.fillStyle=i===lines.length-1?config.color:cream
        c.fillText(label,0,y,373)
      }
      return canvas.toDataURL('image/jpeg',.94).split(',')[1]
    })
    await writeFile(resolve(root,game+'.jpg'),Buffer.from(data,'base64'))
    await page.close()
  }
} finally { await browser.close() }
