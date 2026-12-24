import {disc, ease, gradient, name, path, tau, text, x} from './art.js'

export const initial = 1
export const multiple = true
export const duration = 1900
export const fields = [{key:'name',label:'Risk',format:name}]
export const rules = 'Each of the 20 sectors is equally likely. The pointer marks the payout. A ×1 sector returns the stake.'
export const prompt = m => name(m.name)+' risk'
export const hint = m => table(m)
export const table = m => [...new Set(m.sectors)].sort((a,b)=>a-b)
  .map(v=>m.sectors.filter(n=>n===v).length+' ×'+v/100).join('  ·  ')
export const describe = e => name(e.profile)+' · Sector '+(e.sector+1)+' of 20'
const center = i => (i+.5)*tau/20
export function angle(start, end, t) {
  const delta = (center(start)-center(end)+tau)%tau
  return -center(start) + (2*tau+delta)*ease(t)
}
export function draw(c,m,e,t,previous) {
  const colors = {0:'#25304d',50:'#4f568c',100:'#7362cf',200:'#23b399',700:'#f88467',1300:'#f7b94b'}
  const turn = e ? angle(previous?.sector??0,e.sector,t) : -center(0)
  c.translate(0,9)
  disc(c,0,3,179,'#131936','#877bae',3)
  disc(c,0,0,172,'#192540','#d9cdff',4)
  c.save()
  c.rotate(turn)
  for(const [i,n] of m.sectors.entries()){
    c.beginPath()
    c.moveTo(0,0)
    c.arc(0,0,165,-tau/4,-tau/4+tau/20)
    c.fillStyle=colors[n]
    c.fill()
    c.lineWidth=2
    c.strokeStyle='#121934'
    c.stroke()
    c.save()
    c.rotate(tau/40)
    disc(c,0,-153,3,'#fff9')
    c.translate(0,-115)
    c.rotate(-tau/4)
    text(c,'×'+n/100,0,0,21,n>100?'#121934':'#fff')
    c.restore()
    c.rotate(tau/20)
  }
  c.restore()
  disc(c,0,0,68,gradient(c,-45,-60,50,60,'#4e476f','#171732'),'#c8b7ff',5)
  text(c,e&&t===1 ? x(m.sectors[e.sector]) : '20',0,0,30)
  path(c,'M-19 -195 19 -195 0 -151Z','#ffe697','#582d52',3)
}
