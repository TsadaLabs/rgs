import {cat, cream, disc, ink, lime, name, path, text, x} from './art.js'

export const initial = 1
export const duration = 1850
export const multiple = true
export const clearBoard = true
export const fields = [
  {key:'rows',label:'Rows',format:String},
  {key:'risk',label:'Risk',format:name}
]
export const rules = 'Each peg sends the yarn left or right with equal probability. The pocket pays the displayed multiplier. Middle pockets have more routes than the edges.'
export const prompt = m => m.rows+' rows · '+name(m.risk)+' risk'
export const hint = m => 'Centre '+x(m.pockets[m.rows/2])+' · Edges '+x(m.maximum)
export const table = m => 'Pockets from left to right — '+m.pockets.map(x).join(' / ')
export const describe = (e,m) => 'Pocket '+(e.pocket+1)+' · '+x(m.pockets[e.pocket])

// Logical coordinates stay fixed during rotation or resize. The yarn touches
// the top of each peg before the next parabolic flight, MSB first.
export function route(mask) {
  const step = 510/(mask.length+1)
  const dy = 300/mask.length
  const gap = step*.31
  const nodes = [{x:0,y:-181}]
  let col = 0
  for (const [i,bit] of [...mask].entries()) {
    nodes.push({x:(col-i/2)*step,y:-147+i*dy-gap})
    if (bit==='1') col++
  }
  nodes.push({x:(col-mask.length/2)*step,y:149})
  return nodes
}

export function position(nodes,t) {
  const time=t*(nodes.length-1)
  const i=Math.min(nodes.length-2,Math.floor(time))
  const f=time-i
  const a=nodes[i], b=nodes[i+1]
  const u=i ? f*(1.55*f-.55) : f*f
  return {x:a.x+(b.x-a.x)*f,y:a.y+(b.y-a.y)*u}
}

export function draw(c,m,e,t) {
  const n=m.rows, step=510/(n+1), dy=300/n
  const nodes=e ? route(e.mask) : [{x:0,y:-181}]
  const reached=e ? Math.floor(t*(n+1)) : 0
  cat(c,-193,-123,138)
  for(let i=0;i<n;i++){
    for(let j=-1;j<=i+1;j++){
      const a=(j-i/2)*step, b=-147+i*dy
      const touched=i<reached && a===nodes[i+1].x
      if(touched) disc(c,a,b,step*.23,'#ceff5b44')
      disc(c,a,b,step*.104,touched?lime:cream,ink,1.5)
    }
  }
  for(const [i,pay] of m.pockets.entries()){
    const a=step*(i-n/2)
    const active=e && t===1 && i===e.pocket
    const color=pay>300?'#ff75b7':pay>100?'#ffb445':pay===0?'#563478':'#ccafff'
    c.save()
    c.translate(a,176)
    c.fillStyle=active?lime:color
    c.strokeStyle=ink
    c.lineWidth=2
    const w=step/2-1
    c.beginPath()
    c.moveTo(-w,-17); c.lineTo(w,-17); c.lineTo(w-4,16); c.lineTo(4-w,16)
    c.closePath(); c.fill(); c.stroke()
    const label=String(pay/100)
    text(c,label,0,1,Math.min(18,(step-6)/(.62*label.length)),pay||active?ink:cream)
    c.restore()
  }
  const p=e ? position(nodes,t) : nodes[0]
  const r=step*.206
  c.translate(p.x,p.y)
  c.rotate(p.x/r)
  c.scale(r/10,r/10)
  disc(c,0,0,10,'#ff4598',ink,1.6)
  path(c,'M-9 -3 Q-3 -5 4 8 M-6 -7 Q1 -8 8 5 M-9 3 Q-7 8 1 9 M2 -9 L-2 -6 M8 -6 L4 -2 M-5 7 L-1 2',null,'#800e58',1.5)
}
