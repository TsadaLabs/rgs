import {box,cat,cream,disc,ease,gold,ink,lime,name,path,tau,text,x} from './art.js'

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
  const colors = {0:'#47226d',50:'#905fe2',100:'#e2bcff',200:'#ff9450',800:lime,1400:lime}
  const turn = e ? angle(previous?.sector??0,e.sector,t) : -center(0)
  c.translate(0,6)
  disc(c,0,5,183,ink,ink,5)
  disc(c,0,0,183,gold,ink,6)
  c.save()
  c.rotate(turn)
  for(const [i,n] of m.sectors.entries()){
    c.beginPath()
    c.moveTo(0,0)
    c.arc(0,0,166,-tau/4,-tau/4+tau/20)
    c.closePath()
    c.fillStyle=colors[n]
    c.fill()
    c.lineWidth=3
    c.strokeStyle=ink
    c.stroke()
    c.save()
    c.rotate(tau/40)
    disc(c,0,-174,4,cream,ink,2)
    c.translate(0,-128)
    // Keep the multipliers upright while the wheel spins.
    c.rotate(-turn-center(i))
    text(c,'×'+n/100,0,0,n===50?14:n>=1000?16:20,n>=100?ink:cream)
    c.restore()
    c.rotate(tau/20)
  }
  c.restore()
  disc(c,0,0,88,cream,ink,6)
  cat(c,0,-6,148)
  if(e && t===1){
    box(c,0,53,134,44,16,ink)
    text(c,x(m.sectors[e.sector]),0,54,24,cream)
  }
  path(c,'M-20 -195 20 -195 0 -149Z',lime,ink,5)
}
