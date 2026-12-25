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

const owl=new Image()
owl.src='./assets/owl.png'
export const guardianReady=owl.decode()

// Layered astral dial and a charge released from the guardian's crystal.
export function guardian(c,time,charge){
  c.setTransform(2,0,0,2,330,432)
  c.clearRect(-165,-216,330,468)
  const gold=gradient(c,-145,286,'#ffec99','#cc7919','#ffda7d','#864226','#ffe6ab')
  glow(c,0,0,164,charge?'#c6faff':'#733ee8')
  c.save()
  c.rotate(time*.15)
  for(const r of [122,128,142])circle(c,0,0,r,null,gold,1.8)
  for(let i=0;i<36;i++){
    c.rotate(tau/36)
    line(c,i%3?'M0 -124V-136':'M-4 -132 0 -151 4 -132Z',gold,'#fff6bb',1.6)
  }
  c.restore()
  c.translate(0,Math.sin(time*1.6)*6)
  c.imageSmoothingQuality='high'
  c.drawImage(owl,-143,-205,286,429)
  c.globalCompositeOperation='lighter'
  for(const x of [-16,16])glow(c,x,-153,7+charge*16,'#00a4f0')
  glow(c,0,-80,17+charge*42,'#39adff')
  if(charge){
    circle(c,0,-80,charge*98,null,'#97fff5',2)
    for(let i=0;i<7;i++){
      const a=i*tau/7+time
      glow(c,Math.cos(a)*charge*120,-80+Math.sin(a)*charge*120,7,'#2dddff')
    }
  }
  c.globalCompositeOperation='source-over'
}

export function sky(c,time,bonus){
  const w=c.canvas.width,h=c.canvas.height
  c.clearRect(0,0,w,h)
  for(let i=0;i<92;i++){
    const layer=i%3+1
    const x=(i*173+time*layer*4)%w
    const y=h-(i*271+time*layer*10)%h
    c.globalAlpha=.5+.4*Math.sin(i+time*layer)
    circle(c,x,y,layer*.64,bonus?'#70fff3':'#fff4c2')
  }
  c.globalAlpha=1
}

function tile(c,id,orb,t){
  if(id>='0'&&id<='8'){
    c.save()
    c.translate(0,1.4*Math.sin(t*1.9+Number(id)))
    c.rotate(Math.sin(2*t+Number(id))*.028)
    c.translate(0,4)
    c.globalAlpha*=.28
    sprite(c,id,0,0,113)
    c.globalAlpha/=.28
    c.translate(0,-5)
    sprite(c,id,0,0,113)
    const pulse=Math.sin(t+Number(id)*2)
    if(pulse>.96)glow(c,18,-23,10+(pulse-.96)*280,'#fffddf')
    c.restore()
    return
  }
  const rare=id==='X', lightning='ABC'.includes(id)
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
  const {board,phase,tiles,removed=[],orbs=[],t}=frame
  const ratio=c.canvas.clientHeight*720/(c.canvas.clientWidth*600)
  c.setTransform(c.canvas.width/720,0,0,c.canvas.height/600,0,0)
  c.fillStyle=frame.bonus?gradient(c,0,600,'#011e37','#084859','#032637'):gradient(c,0,600,'#210735','#512057','#1f0a3b')
  c.fillRect(0,0,720,600)
  for(let col=0;col<6;col++){
    c.fillStyle=col%2?'#ffffff06':'#00000012'
    c.fillRect(col*120,0,120,600)
    c.fillStyle=gradient(c,0,600,'#c27d3055','#ffdc759a','#c27d3055')
    c.fillRect(col*120,0,1.15,600)
    for(let row=0;row<5;row++){
      c.save()
      c.translate(col*120+60,row*120+60)
      line(c,'M0 -48 44 0 0 48 -44 0Z M0 -32 31 0 0 32 -31 0Z',null,'#ffffff08',3)
      c.restore()
    }
  }
  for(let i=0;i<30;i++){
    const x=i%6*120+60,y=Math.floor(i/6)*120+60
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
    const id=board[i]
    const orb=orbs['ABC'.indexOf(id)]
    c.scale(Math.min(1,ratio),Math.min(1,1/ratio))
    if(tiles && tiles[i].from!==i && t>.15 && t<.76){
      c.save()
      c.globalAlpha=.16
      c.translate(0,-28)
      c.scale(1,1.34)
      tile(c,id,orb,time)
      c.restore()
    }
    tile(c,id,orb,time+i*.38)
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
    orbs.forEach((value,k)=>{
      const i=board.indexOf('ABC'[k])
      const x=i%6*120+60,y=Math.floor(i/6)*120+60
      if(t<.42)bolt(c,x,y,time)
      const u=limit((t-.18-k*.065)*1.6)
      const px=x+(720-x)*u,py=y+(550-y)*u-Math.sin(u*Math.PI)*120
      glow(c,px,py,55,'#1cf6ff')
      c.save()
      c.translate(px,py)
      label(c,'+'+value,0,34,'#fff1a0')
      c.restore()
    })
  }
  if(phase==='prize'){
    for(let i=0;i<130;i++){
      const y=((i*137+t*1100)%900)-150
      circle(c,(i*97+35*Math.sin(time*4+i))%720,y,2+i%6,i%2?'#ffcc51':'#fffdda')
    }
  }
}
