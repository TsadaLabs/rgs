import {disc, gradient, name, path, text} from './art.js'

export const initial = 4
export const duration = 770
export const fields = [
  {key:'direction',label:'Direction',format:name},
  {key:'chance',label:'Win chance · 6 presets',format:v=>v+'%'}
]
export const rules = 'Roll an integer from 1 to 100. All numbers are equally likely. Strictly under or over the target wins. An exact match loses.'
export const prompt = m => 'Roll '+m.direction.toLowerCase()+' '+m.threshold
export const hint = m => 'Winning range · '+(m.direction==='UNDER' ? '1–'+m.chance : (m.threshold+1)+'–100')
export function describe(e) {
  const under=e.direction==='UNDER'
  const win=under?e.roll<e.threshold:e.roll>e.threshold
  return e.roll+(under?' < ':' > ')+e.threshold+(win?' · Win':' · Miss')
}
export function draw(c,m,e,t) {
  const value = t===1 ? e?.roll : 1+Math.floor(t*670)%100
  const under = m.direction==='UNDER'
  const boundary = (under?m.chance:100-m.chance)*4.4-220
  const mint = '#5be3be'
  c.save()
  c.translate(0,-54)
  c.rotate((1-t)*Math.PI*2)
  path(c,'M0 -111 104 -49 104 59 0 114 -104 59 -104 -49Z',gradient(c,-88,-100,70,120,'#bdffef',mint,'#0e8e95','#054859'),mint,3)
  path(c,'M0 -111 -71 33 71 33Z M-71 33 0 114 71 33 M-104 -49 -71 33 -104 59 M104 -49 71 33 104 59',null,'#b6fff1',3)
  disc(c,0,-7,68,'#093848','#95ffdc',3)
  text(c,value ?? '?',0,-7,value===100?58:76)
  c.restore()
  c.lineWidth=18
  c.strokeStyle='#49526a'
  c.beginPath(); c.moveTo(-220,110); c.lineTo(220,110); c.stroke()
  c.strokeStyle=mint
  c.beginPath(); c.moveTo(under?-220:220,110); c.lineTo(boundary,110); c.stroke()
  for(let i=0;i<=100;i+=5) disc(c,-220+i*4.4,110,2,'#0b1323')
  text(c,'1',-220,150,22)
  text(c,'100',220,150,22)
  text(c,name(m.direction)+' '+m.threshold,0,150,21,mint)
  if(value){
    c.translate((value-50.5)*4.4,110)
    path(c,'M-12 -27 0 -7 12 -27Z','#fff')
    disc(c,0,0,8,'#fff','#142036',3)
  }
}
