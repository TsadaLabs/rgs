import {cat,cream,disc,gold,ink,path,tau} from './art.js'

const side = value => value==='HEADS'?'Paws':'Tails'
export const fields = [{key:'name',label:'Your side',format:side}]
export const duration = 1150
export const rules = 'Call Paws (heads) or Tails. Each side has a 50% chance. A match pays ×2.00, a miss pays zero.'
export const prompt = m => side(m.name)+' selected'
export const hint = () => 'Match the coin to win'
export const describe = e => side(e.landed)+' · '+(e.choice===e.landed ? 'Match' : 'Miss')+' on '+side(e.choice)

export function draw(c,m,e,t,previous) {
  const from = (previous?.landed || m.name)==='HEADS' ? 0 : .5
  const to = (e?.landed || m.name)==='HEADS' ? 0 : .5
  const turn = Math.cos(tau*(from + (3+to-from)*t))
  const paws = turn >= 0
  cat(c,-99,24,328)
  c.translate(119,-8-76*4*t*(1-t))
  c.rotate(.28*Math.sin(t*tau)-.12)
  c.scale(1,Math.max(.04,Math.abs(turn)))
  const face=paws?gold:'#b481ff'
  disc(c,0,9,106,paws?'#ed8610':'#7021bc',ink,7)
  disc(c,0,0,106,face,ink,7)
  disc(c,0,0,87,null,ink,4)
  for(let i=0;i<32;i++){
    c.rotate(tau/32)
    disc(c,0,-96,3,i%2?cream:ink)
  }
  if(paws){
    path(c,'M0 -10 C-20 -10 -52 18 -49 40 C-46 63 -22 53 0 51 C19 49 44 65 49 40 C52 18 20 -10 0 -10',ink)
    for(const i of [-3,-1,1,3]){
      c.beginPath()
      c.ellipse(17*i,Math.abs(i)===3?-17:-43,14,20,i*.13,0,tau)
      c.fill()
    }
  }else{
    path(c,'M-47 50 Q-53 22 -22 12 C18 2 35 0 29 -25 Q25 -36 15 -25 C-6 6 -46 -17 -23 -48 C6 -85 70 -58 61 -5 Q55 28 10 38 Q-8 43 -10 58Z','#ff8018',ink,7)
    path(c,'M-23 -49 Q-6 -45 5 -19 Q-33 2 -23 -49',cream,ink,4)
    path(c,'M25 6L41 26 M-12 17L-1 38',null,ink,9)
  }
}
