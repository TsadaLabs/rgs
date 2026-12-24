import {disc, ease, gradient, path, tau, text, x} from './art.js'

export const initial = 2
export const duration = 1100
export const fields = [{key:'target100',label:'Target · 9 presets',format:v=>'×'+v/100}]
export const rules = 'Reach or exceed the target to get the selected multiplier. The result ranges from ×1.00 to ×100.00. The payout is fixed at your target, even on a higher result.'
export const prompt = m => 'Reach '+x(m.target100)
export const hint = m => 'Equal or higher pays '+x(m.target100)
export const describe = e => x(e.result100)+(e.result100>=e.target100?' ≥ ':' < ')+x(e.target100)
const angle = value => tau*(.38+.74*Math.log(value/100)/Math.log(100))
export function draw(c,m,e,t) {
  const result = e ? Math.round(100*(e.result100/100)**ease(t)) : 100
  const target = angle(m.target100)
  const color = result>=m.target100?'#60efc5':'#71d5ff'
  for(let i=0;i<=64;i++){
    c.save()
    const a=tau*(.38+.74*i/64)
    c.rotate(a)
    c.fillStyle=a>=target?'#58dec5':'#526782'
    c.fillRect(151,-2,i%8?14:28,4)
    c.restore()
  }
  c.strokeStyle=gradient(c,-135,70,130,-120,'#6865ff',color)
  c.lineWidth=9
  c.beginPath()
  c.arc(0,0,132,angle(100),angle(result))
  c.stroke()
  c.save()
  c.rotate(target)
  path(c,'M183 -12 157 0 183 12Z','#fff')
  c.restore()
  disc(c,132*Math.cos(angle(result)),132*Math.sin(angle(result)),10,'white',color,4)
  text(c,'TARGET  '+x(m.target100),0,-53,18,'#b2c8e7')
  text(c,x(result),0,10,result>=10000?55:64,color)
  text(c,'×1',-110,145,21)
  text(c,'×100',110,145,21)
}
