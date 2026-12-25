import {box,cat,cream,disc,ease,ink,lime,path,star,text,x} from './art.js'

export const initial = 2
export const duration = 1100
export const fields = [{key:'target100',label:'Target multiplier',format:v=>'×'+v/100}]
export const rules = 'Reach or exceed the target to get the selected multiplier. The result ranges from ×1.00 to ×100.00. The payout is fixed at your target, even on a higher result.'
export const prompt = m => 'Reach '+x(m.target100)
export const hint = m => 'Equal or higher pays '+x(m.target100)
export const describe = e => x(e.result100)+(e.result100>=e.target100?' ≥ ':' < ')+x(e.target100)
const height = v => 132-263*Math.log(v/100)/Math.log(100)
export function draw(c,m,e,t) {
  const result = e ? Math.round(100*(e.result100/100)**ease(t)) : 100
  const target = height(m.target100)
  const y=height(result)
  const color = result>=m.target100?lime:'#5feaff'
  for(let i=0;i<34;i++) star(c,Math.sin(i*42)*246,Math.cos(i*33)*166,i%3+2,cream)
  // This logarithmic altimeter covers two orders of magnitude.
  box(c,191,0,18,278,9,'#7041ab')
  c.beginPath()
  c.moveTo(191,132); c.lineTo(191,y)
  c.lineWidth=10; c.strokeStyle=color; c.stroke()
  for(let i=0;i<=20;i++) {
    c.fillStyle=i%5?'#bc95e4':cream
    c.fillRect(208,131-i*263/20,i%5?8:18,3)
  }
  path(c,'M172 '+target+' l-24 -12 v24Z',lime,ink,3)
  disc(c,191,y,11,color,ink,4)
  text(c,'×100',191,-158,18)
  text(c,'×1',191,159,18)
  cat(c,-72-64*(1-ease(t)), -74+54*(1-ease(t)),190+54*ease(t))
  box(c,-45,107,313,121,25,ink,'#8f61ce',4)
  text(c,'TARGET  '+x(m.target100),-45,76,17)
  text(c,x(result),-45,126,result>=10000?56:64,color)
}
