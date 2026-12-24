import {disc, gradient, name, text, x} from './art.js'

export const initial = 1
export const duration = 1850
export const multiple = true
export const fields = [
  {key:'rows',label:'Rows',format:String},
  {key:'risk',label:'Risk',format:name}
]
export const rules = 'Each peg sends the ball left or right with equal probability. The pocket pays the displayed multiplier. Middle pockets have more routes than the edges.'
export const prompt = m => m.rows+' rows · '+name(m.risk)+' risk'
export const hint = m => 'Centre '+x(m.pockets[m.rows/2])+' · Edges '+x(m.maximum)
export const table = m => 'Pockets from left to right — '+m.pockets.map(x).join(' / ')
export const describe = (e,m) => 'Pocket '+(e.pocket+1)+' · '+x(m.pockets[e.pocket])

// Logical coordinates stay fixed during rotation or resize. The ball touches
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
  for(let i=0;i<n;i++){
    for(let j=-1;j<=i+1;j++){
      const a=(j-i/2)*step, b=-147+i*dy
      const touched=i<reached && a===nodes[i+1].x
      if(touched) disc(c,a,b,step*.23,'#ff93cd44')
      disc(c,a,b,step*.104,touched?'#fff5b8':'#c3d6fc')
    }
  }
  for(const [i,pay] of m.pockets.entries()){
    const a=step*(i-n/2)
    const active=e && t===1 && i===e.pocket
    const color=pay>300?'#ff88b9':pay>100?'#ffa77c':pay===0?'#384260':'#9f91e8'
    c.fillStyle=active?'#fff3b2':color
    c.beginPath()
    c.roundRect(a-step/2+1.5,160,step-3,32,6)
    c.fill()
    text(c,String(pay/100),a,176,Math.min(18,(step-5)/(.63*String(pay/100).length)),pay||active?'#11152e':'white')
  }
  const p=e ? position(nodes,t) : nodes[0]
  const r=step*.206
  disc(c,p.x,p.y,r+6,'#ff61d844')
  disc(c,p.x,p.y,r,gradient(c,p.x-r,p.y-r,p.x+r,p.y+r,'#fff','#ff8adc','#eb3981'),'#fff',1.5)
}
