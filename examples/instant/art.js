export const tau = 2 * Math.PI
export const ease = t => 1 - (1-t)**3
export const x = n => '×' + (n/100).toFixed(2)
export const name = s => s[0] + s.slice(1).toLowerCase()

export function disc(c, a, b, r, color, stroke, width=1) {
  c.beginPath()
  c.arc(a, b, r, 0, tau)
  if (color) { c.fillStyle=color; c.fill() }
  if (stroke) { c.lineWidth=width; c.strokeStyle=stroke; c.stroke() }
}
export function gradient(c, a, b, d, e, ...colors) {
  const g=c.createLinearGradient(a,b,d,e)
  colors.forEach((v,i)=>g.addColorStop(i/(colors.length-1), v))
  return g
}
export function text(c, s, a, b, size, color='#fff', weight=750) {
  c.fillStyle=color
  c.textAlign='center'
  c.textBaseline='middle'
  c.font=weight+' '+size+'px system-ui, sans-serif'
  c.fillText(s,a,b)
}
export function path(c, data, color, stroke, width=2) {
  const shape=new Path2D(data)
  if (color) { c.fillStyle=color; c.fill(shape) }
  if (stroke) { c.lineWidth=width; c.strokeStyle=stroke; c.stroke(shape) }
}
export function backdrop(c, accent) {
  for (let i=0;i<80;i++) {
    const a=262*Math.sin(i*17.64), b=192*Math.cos(i*6.92)
    disc(c,a,b,i%3+0.6,accent+'32')
    if (i%9===0) {
      c.save()
      c.translate(a,b)
      path(c,'M0 -10 Q1 0 8 0 Q1 0 0 10 Q-1 0 -8 0 Q-1 0 0 -10','#ffffffaa')
      c.restore()
    }
  }
  for(const r of [142,167,191]) disc(c,0,0,r,null,accent+'22')
}
