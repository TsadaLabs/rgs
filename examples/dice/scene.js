import {box,cat,cream,disc,gold,ink,lime,name,path,tau,text} from './art.js'

export const initial = 4
export const duration = 770
export const fields = [
  {key:'direction',label:'Direction',format:name},
  {key:'chance',label:'Win chance',format:v=>v+'%'}
]
export const rules = 'Roll an integer from 1 to 100. All numbers are equally likely. Strictly under or over the target wins. An exact match loses.'
export const prompt = m => 'Roll '+m.direction.toLowerCase()+' '+m.threshold
export const hint = m => 'Winning range · '+(m.direction==='UNDER' ? '1–'+m.chance : (m.threshold+1)+'–100')
export function describe(e) {
  const under=e.direction==='UNDER'
  const win=under?e.roll<e.threshold:e.roll>e.threshold
  return e.roll+' vs '+e.threshold+(win?' · Win':' · Miss')
}
export function draw(c,m,e,t) {
  const value = t===1 ? e?.roll : 1+Math.floor(t*670)%100
  const under = m.direction==='UNDER'
  const boundary = (under?m.chance:100-m.chance)*4.4-220
  cat(c,-97,-53,302)
  c.save()
  c.translate(130,-36-58*Math.sin(t*Math.PI))
  c.rotate((1-t)*tau+.08)
  box(c,0,0,160,160,26,'#ed8317',ink,8)
  box(c,0,-11,160,150,25,gold,ink,7)
  for(const [a,b,r] of [[-49,-56,15],[43,-58,10],[54,30,13],[-48,32,9]]) {
    disc(c,a,b,r,'#e18115')
    disc(c,a,b+4,r-3,'#ffa31a')
  }
  text(c,value ?? '?',0,-8,value===100?57:76,ink)
  c.restore()
  box(c,0,121,452,27,13,'#694197')
  const begin=under?-220:220
  c.strokeStyle=lime
  c.lineWidth=16
  c.beginPath(); c.moveTo(begin,121); c.lineTo(boundary,121); c.stroke()
  for(let i=0;i<=100;i+=5) disc(c,-220+i*4.4,121,2,ink)
  text(c,'1',-220,163,22)
  text(c,'100',220,163,22)
  text(c,name(m.direction)+' '+m.threshold,0,163,22,lime)
  if(value){
    c.translate((value-50.5)*4.4,121)
    path(c,'M-12 -34 0 -9 12 -34Z',cream,ink,3)
    disc(c,0,0,8,cream,ink,3)
  }
}
