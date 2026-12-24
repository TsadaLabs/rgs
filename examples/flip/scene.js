import {disc, gradient, name, path, tau} from './art.js'

export const fields = [{key:'name', label:'Your side', format:name}]
export const duration = 1150
export const rules = 'Call heads (sun) or tails (moon). Each side has a 50% chance. A match pays ×1.90, a miss pays zero.'
export const prompt = m => name(m.name)+' selected'
export const hint = () => 'Match the coin to win'
export const describe = e => name(e.landed)+' · '+(e.choice===e.landed ? 'Match' : 'Miss')+' on '+name(e.choice)

export function draw(c,m,e,t,previous) {
  const from = (previous?.landed || m.name)==='HEADS' ? 0 : .5
  const to = (e?.landed || m.name)==='HEADS' ? 0 : .5
  const turn = Math.cos(tau*(from + (3+to-from)*t))
  const sun = turn >= 0
  const lift = 4*t*(1-t)
  c.translate(0,10-72*lift)
  c.rotate(.28*Math.sin(t*tau))
  c.scale(1,Math.max(.025,Math.abs(turn)))
  const rim = gradient(c,-100,-90,105,95,'#fffada','#ffbd3c','#ad4c0a','#fff2a1','#ffa926')
  const face = sun ? gradient(c,-75,-85,90,120,'#fff5b4','#ffc340','#ee731a')
                   : gradient(c,-75,-85,90,120,'#7f83ed','#403493','#1e194c')
  const ink = sun?'#a44712':'#fff4c4'
  disc(c,0,10,129,rim,'#9b480f',3)
  disc(c,0,0,129,rim,'#ffec91',3)
  disc(c,0,0,111,face,'#b55b16',4)
  disc(c,0,0,104,null,'#fff4a8',2)
  for(let i=0;i<60;i++){
    c.rotate(tau/60)
    disc(c,0,-120,2.4,i%2?'#fff5ba':'#ac5915')
  }
  if(sun){
    for(let i=0;i<12;i++){
      c.rotate(tau/12)
      path(c,'M-8 -55 L0 -87 L8 -55 Z',ink)
    }
    disc(c,0,0,44,ink)
    disc(c,0,0,35,null,'#ffcf5c',2)
  }else{
    path(c,'M12 -74 A74 74 0 1 0 71 32 A66 66 0 0 1 12 -74Z',ink)
    path(c,'M42 -65 Q43 -35 67 -34 Q43 -32 42 -4 Q40 -32 18 -34 Q40 -35 42 -65',ink)
    disc(c,0,-9,4,ink)
  }
}
