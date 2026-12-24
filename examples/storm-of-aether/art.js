const tau=2*Math.PI
const atlas=new Image()
atlas.src='./assets/relics.png'
export const ready=atlas.decode()
const sources=[[24,32,378,364],[460,16,334,375],[895,10,294,383],[24,409,374,378],[450,409,356,378],[883,399,340,390],[20,794,380,422],[407,800,437,410],[849,796,390,424]]
export function sprite(c,id,x,y,size){
  const [a,b,w,h]=sources[+id]
  const s=size/Math.max(w,h)
  c.drawImage(atlas,a,b,w,h,x-w*s/2,y-h*s/2,w*s,h*s)
}
function circle(c,x,y,r,fill,edge,width=1){
  c.beginPath()
  c.arc(x,y,r,0,tau)
  if(fill){c.fillStyle=fill;c.fill()}
  if(edge){c.lineWidth=width;c.strokeStyle=edge;c.stroke()}
}
function gradient(c,y,height,...colors){
  const g=c.createLinearGradient(0,y,0,y+height)
  colors.forEach((v,i)=>g.addColorStop(i/(colors.length-1),v))
  return g
}
function line(c,path,paint,edge,width=2){
  const shape=new Path2D(path)
  if(paint){c.fillStyle=paint;c.fill(shape)}
  if(edge){c.strokeStyle=edge;c.lineWidth=width;c.stroke(shape)}
}
function label(c,value,y,size,color){
  c.font='900 '+size+'px Georgia, serif'
  c.textAlign='center'
  c.textBaseline='middle'
  c.lineWidth=5
  c.strokeStyle='#32103c'
  c.strokeText(value,0,y)
  c.fillStyle=color
  c.fillText(value,0,y)
}
function glow(c,x,y,r,color){
  const g=c.createRadialGradient(x,y,0,x,y,r)
  g.addColorStop(0,color)
  g.addColorStop(1,'transparent')
  circle(c,x,y,r,g)
}

// Articulated clockwork owl. Feather hinges follow the shoulder at a phase delay.
export function guardian(c,time,charge){
  c.setTransform(2,0,0,2,330,310)
  c.clearRect(-165,-155,330,460)
  c.translate(0,Math.sin(time*1.65)*6)
  const gold=gradient(c,-90,260,'#ffe9a1','#b86520','#ffdf77','#955023','#fff7a4')
  const blue=gradient(c,-60,255,'#9343b5','#2a4289','#110a43','#40b7e9')
  glow(c,0,25,164,'#6fedff')
  c.save()
  c.rotate(time*.12)
  for(const r of [109,117,127])circle(c,0,0,r,null,'#ffeab8',1.8)
  for(let i=0;i<36;i++){
    c.rotate(tau/36)
    line(c,i%3?'M0 -111V-118':'M-4 -122 0 -138 4 -122Z',gold,'#fff6bb',1.6)
  }
  c.restore()
  for(let i=-3;i<=3;i++){
    c.save()
    c.translate(i*10,95)
    c.rotate(-i*.093+.05*Math.sin(time*2+i*.55))
    const y=170-Math.abs(i)*16
    line(c,'M-20 0 Q-24 90 0 '+y+'Q24 90 20 0Z',blue,gold,4)
    line(c,'M0 24V'+(y-12),null,'#65ecff',2)
    c.restore()
  }
  for(const side of [-1,1]){
    c.save()
    c.scale(side,1)
    c.translate(55,8)
    c.rotate(-charge*.65-.11*Math.cos(time*2))
    for(let i=0;i<7;i++){
      c.save()
      c.rotate(-.43+i*.12+Math.sin(time*2-i*.19)*.06)
      const reach=174-i*9
      line(c,'M-14 -28 Q46 10 0 '+reach+'Q-22 75 -14 -28Z',blue,gold,4)
      line(c,'M0 20V'+(reach-16),null,'#85eeff',2)
      c.restore()
    }
    line(c,'M-42 -24Q10 -63 58 22L20 12 35 46 -20 16Z',gold,'#fff3b6')
    circle(c,1,-1,15,'#2fd9ea','#78362b',4)
    c.restore()
  }
  line(c,'M-62 -15 Q-89 84 0 174 Q89 84 62 -15Z',blue,gold,6)
  for(let i=0;i<4;i++){
    const y=122-i*22
    c.save()
    c.translate(0,y)
    const w=30+i*8
    line(c,'M-'+w+' -18 Q0 5 '+w+' -18 L0 27Z',blue,gold,3)
    c.restore()
  }
  glow(c,0,70,62,charge?'#dafbff':'#006fff')
  circle(c,0,72,22,'#441d75',gold,5)
  line(c,'M6 52 -12 74 0 74 -5 92 14 67 2 67Z','#91ffff')
  c.rotate(Math.sin(.91*time)*.06)
  sprite(c,'8',0,-32,185)
  for(const s of [-1,1]){
    const x=s*34,y=-29
    glow(c,x,y,17+charge*20,'#9bfcff')
    circle(c,x,y,3.8+charge*2,'white')
  }
}

function tile(c,id,orb,t){
  if(id>='0'&&id<='8'){sprite(c,id,0,0,101);return}
  const rare=id==='X', lightning=id==='M'
  const color=rare?'#ff9b20':lightning?'#317aff':'#bd4bff'
  glow(c,0,0,60,color)
  circle(c,0,0,45,gradient(c,-45,90,'#fff4af',color,'#260f5b'),'#ffdf84',4)
  c.save()
  c.rotate(t)
  for(let i=0;i<12;i++){
    c.rotate(tau/12)
    line(c,'M-3 -45 0 -56 3 -45Z','#ffec99')
  }
  c.restore()
  if(lightning){
    line(c,'M11 -38 -21 2 0 2 -10 37 26 -6 6 -6Z','#38e6ff')
    label(c,'×'+orb,0,orb>=100?29:38,'#fff8c4')
  }else{
    line(c,'M-19 20V-6A19 19 0 0 1 19 -6V20Z','#2e1151','#ffdf8d',5)
    line(c,'M0 -18 4 -9 14 -6 4 -3 0 9 -4 -3 -14 -6 -4 -9Z','#fff7b2')
    label(c,rare?'SUPER':'PORTAL',25,20,'#fff9c0')
  }
}

const limit=x=>Math.min(1,Math.max(0,x))
function bolt(c,x,y,t){
  c.save()
  c.beginPath()
  for(let i=0;i<=15;i++){
    const u=i/15
    c.lineTo(x*u+Math.sin(i*31.7+Math.floor(t*22))*Math.sin(u*Math.PI)*47, y*u)
  }
  c.shadowBlur=22
  c.shadowColor='#08ebff'
  c.strokeStyle='#5eabff'
  c.lineWidth=9
  c.stroke()
  c.strokeStyle='white'
  c.lineWidth=3
  c.stroke()
  c.restore()
}

export function paint(c,frame,time){
  const {board,phase,tiles,removed=[],orb,t}=frame
  c.setTransform(2,0,0,2,0,0)
  c.fillStyle=gradient(c,0,600,'#241958','#130f37','#21134b')
  c.fillRect(0,0,720,600)
  for(let i=0;i<30;i++){
    const x=i%6*120+60,y=Math.floor(i/6)*120+60
    c.fillStyle=(i+Math.floor(i/6))%2?'#ffffff06':'#00000012'
    c.fillRect(x-59,y-59,118,118)
    c.strokeStyle='#b899f334'
    c.lineWidth=1.5
    c.strokeRect(x-60,y-60,120,120)
    if(removed.includes(i)){
      glow(c,x,y,82,'#32daff')
      c.strokeStyle='#ffdc7e'
      c.lineWidth=4
      c.strokeRect(x-56,y-56,112,112)
    }
  }
  for(let i=0;i<30;i++){
    const x=i%6*120+60
    let y=Math.floor(i/6)*120+60
    if(tiles){
      const f=limit((t-(i%6)*.035)*1.23)
      const distance=(i-tiles[i].from)/6*120
      if(distance>0){
        y-=distance*(1-limit(f/.83)**2)
        if(f>.83)y-=10*Math.sin((f-.83)/.17*Math.PI)
      }
    }
    if(y < -60)continue
    c.save()
    c.translate(x,y)
    if(phase==='clear' && removed.includes(i)){
      const s=t<.46?1+Math.sin(t*7)*.12:limit((1-t)*1.95)
      c.scale(s,s)
    }
    tile(c,board[i],orb,time)
    c.restore()
  }
  if(phase==='clear'){
    for(const i of removed){
      const x=i%6*120+60,y=Math.floor(i/6)*120+60
      if(t<.42 && i===removed[0])bolt(c,x,y,time)
      if(t<.36)continue
      const u=(t-.36)/.64
      for(let j=0;j<20;j++){
        const a=j*2.4+i, speed=70+(j%8)*10
        circle(c,x+Math.cos(a)*speed*u,y+Math.sin(a)*speed*u+58*u*u,(1-u)*(3+j%5),j%2?'#fff5b0':'#70ebff')
      }
    }
  }
  if(phase==='orb'){
    const i=board.indexOf('M')
    bolt(c,i%6*120+60,Math.floor(i/6)*120+60,time)
  }
  if(phase==='prize'){
    for(let i=0;i<130;i++){
      const y=((i*137+t*1100)%900)-150
      circle(c,(i*97+35*Math.sin(time*4+i))%720,y,2+i%6,i%2?'#ffcc51':'#fffdda')
    }
  }
}
