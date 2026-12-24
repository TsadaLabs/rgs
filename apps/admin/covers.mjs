// Render the actual canvas art without loading an SDK, a wallet or any network resource.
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
      if(!['art.js','config.js','scene.js'].includes(file)) return route.abort()
      await route.fulfill({contentType:'text/javascript',path:resolve(root,game,file)})
    })
    await page.goto('http://illustration.invalid/')
    const data=await page.evaluate(async()=>{
      const {default:config}=await import('./config.js')
      const scene=await import('./scene.js')
      const {backdrop}=await import('./art.js')
      const canvas=document.querySelector('canvas'), c=canvas.getContext('2d')
      c.translate(420,240)
      c.scale(1.13,1.13)
      c.lineJoin=c.lineCap='round'
      const bg=c.createRadialGradient(0,0,20,0,0,425)
      bg.addColorStop(0,config.color)
      bg.addColorStop(1,'#111531')
      c.fillStyle=bg
      c.fillRect(-400,-240,800,480)
      c.fillStyle='#0a163579'
      c.fillRect(-400,-240,800,480)
      backdrop(c,config.color)
      const examples={
        dice:{roll:77},limbo:{result100:675},plinko:{mask:'01101110',pocket:5},
        'rock-paper-scissors':{player:'ROCK',opponent:'SCISSORS',result:'win'}
      }
      const m=config.modes[scene.initial??0]
      scene.draw(c,m,examples[config.id],config.id==='plinko'?.72:1)
      return canvas.toDataURL('image/jpeg',.94).split(',')[1]
    })
    await writeFile(resolve(root,game+'.jpg'),Buffer.from(data,'base64'))
    await page.close()
  }
} finally { await browser.close() }
