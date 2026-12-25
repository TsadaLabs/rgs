export const tau = 2 * Math.PI
export const ease = t => 1 - (1-t)**3
export const x = n => '×' + (n/100).toFixed(2)
export const name = s => s[0] + s.slice(1).toLowerCase()
export const ink = '#210d2d', cream = '#fff2cc', lime = '#c1fa2d', gold = '#ffce38'

// Loaded by both the game and the cover renderer. Pure trajectory helpers also run in Node.
let sprite
export async function loadMascot() {
  const image = new Image()
  image.src = './mascot.webp'
  await image.decode()
  sprite = image
}
export function cat(c,a,b,size) {
  if (sprite) c.drawImage(sprite,a-size/2,b-size/2,size,size)
}
export function disc(c, a, b, r, color, stroke, width=1) {
  c.beginPath()
  c.arc(a, b, r, 0, tau)
  if (color) { c.fillStyle=color; c.fill() }
  if (stroke) { c.lineWidth=width; c.strokeStyle=stroke; c.stroke() }
}
export function text(c, s, a, b, size, color=cream, weight=900) {
  c.fillStyle=color
  c.textAlign='center'
  c.textBaseline='middle'
  c.font=weight+' '+size+'px "Arial Black",system-ui,sans-serif'
  c.fillText(s,a,b)
}
export function path(c, data, color, stroke, width=2) {
  const shape=new Path2D(data)
  if (color) { c.fillStyle=color; c.fill(shape) }
  if (stroke) { c.lineWidth=width; c.strokeStyle=stroke; c.stroke(shape) }
}
export function box(c,a,b,w,h,r,color,stroke=ink,width=5) {
  c.beginPath()
  c.roundRect(a-w/2,b-h/2,w,h,r)
  c.fillStyle=color
  c.fill()
  c.lineWidth=width
  c.strokeStyle=stroke
  c.stroke()
}
export function star(c,a,b,s,color) {
  c.save()
  c.translate(a,b)
  c.scale(s,s)
  path(c,'M0 -1 Q.14 -.15 .86 0 Q.14 .15 0 1 Q-.14 .15 -.86 0 Q-.14 -.15 0 -1',color)
  c.restore()
}
export function backdrop(c, accent) {
  for (const [a,b,s] of [[-211,-137,22],[-238,-109,7],[196,-113,11],[222,57,19],[209,78,6],[-182,86,9],[61,-151,7]]) {
    star(c,a,b,s,s>10?accent:cream)
  }
}
