import {pose,wings} from './motion.js'
const tau=2*Math.PI
const atlas=new Image()
atlas.crossOrigin='anonymous'
atlas.src='./assets/relics.webp'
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
owl.crossOrigin='anonymous'
owl.src='./assets/owl.webp'
export const guardianReady=owl.decode()

// Layered astral dial and a charge released from the guardian's crystal.
export function guardian(c,time,charge){
  c.setTransform(2,0,0,2,520,432)
  c.clearRect(-260,-216,520,468)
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
  wings(c,time,charge)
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

export function tile(c,id,orb,t=0){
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
  const rim=gradient(c,-49,98,'#fffaaf','#b05c0e','#ffeb86','#894100','#fff39b')
  circle(c,0,3,49,'#42153c','#240b25',3)
  circle(c,0,0,48,rim,'#fff6b8',1.5)
  const core=c.createRadialGradient(-12,-19,1,0,0,44)
  core.addColorStop(0,'#fffce2')
  core.addColorStop(.24,color)
  core.addColorStop(.75,rare?'#ce3f09':lightning?'#092ea5':'#480599')
  core.addColorStop(1,'#140637')
  circle(c,0,0,42,core,'#653203',2)
  circle(c,0,0,39,null,'#fff4afaa',1)
  for(const side of [-1,1]){
    c.save()
    c.scale(side,1)
    for(let i=0;i<3;i++){
      c.rotate(.28)
      line(c,'M28 -19 Q46 -18 50 -39 Q61 -17 29 -6Z',rim,'#652905',1.4)
    }
    c.restore()
  }
  c.save()
  c.rotate(t)
  for(let i=0;i<12;i++){
    c.rotate(tau/12)
    circle(c,0,-45,2,'#fff8cd','#85431a',.6)
  }
  c.restore()
  if(lightning){
    line(c,'M11 -38 -21 2 0 2 -10 37 26 -6 6 -6Z','#38e6ff')
    label(c,'×'+orb,0,orb>=100?29:38,'#fff8c4')
  }else{
    line(c,'M-19 20V-6A19 19 0 0 1 19 -6V20Z','#2e1151','#ffdf8d',5)
    line(c,'M0 -18 4 -9 14 -6 4 -3 0 9 -4 -3 -14 -6 -4 -9Z','#fff7b2')
    line(c,'M-50 13 Q0 5 50 13 L45 31 Q0 38 -45 31Z','#341456',rim,3)
    label(c,rare?'GOLD':'PORTAL',24,19,'#fff9c0')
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

export function paint(c,frame,time,gpu){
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
    const id=board[i]
    const orb=orbs['ABC'.indexOf(id)]
    const hit=phase==='clear' && removed.includes(i)
    const shape=pose(id,time+i*.38,hit?t:0)
    const size=shape.scale*(hit?Math.min(1,(1-t)*2):1)
    const sx=Math.min(1,ratio)*size,sy=Math.min(1,1/ratio)*size
    y+=shape.y
    if(gpu){
      gpu.cell(i,id,orb,x,y,sx,sy,shape.rotation,y < -60?0:1)
      if(hit&&t>.25){
        const u=(t-.25)/.75
        for(let j=0;j<12;j++){
          const a=j*2.4+i,r=(55+j*6)*u
          gpu.particle(x+Math.cos(a)*r,y+Math.sin(a)*r+60*u*u,10-u*6,a,j%2?0xffdc62:0x58f6ff,1-u)
        }
      }
    }else if(y>=-60){
      c.save()
      c.translate(x,y)
      c.scale(sx,sy)
      c.rotate(shape.rotation)
      tile(c,id,orb,time+i*.38)
      c.restore()
    }
  }
  if(phase==='clear'){
    for(const i of removed){
      const x=i%6*120+60,y=Math.floor(i/6)*120+60
      if(t<.42 && i===removed[0])bolt(c,x,y,time)
      if(gpu||t<.36)continue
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
      if(t<.55){
        bolt(c,x,y,time)
        bolt(c,x+18,y-16,time+.15)
      }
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
    const tier=frame.tier||0
    const colors=[0xffdb62,0x68f9ff,0xff75d2,0xffab42]
    for(let i=0;i<110+64*tier;i++){
      const angle=i*2.4
      const radius=60+(i%29)*14
      const x=tier>=2?360+Math.cos(angle)*radius*t*1.6:(i*97+35*Math.sin(time*4+i))%720
      const y=tier>=2?300+Math.sin(angle)*radius*t*1.6+120*t*t:((i*137+t*1100)%900)-150
      if(gpu)gpu.particle(x,y,5+i%10,angle+time*3,i%2?colors[tier]:0xffefb5,Math.sin(t*Math.PI))
      else circle(c,x,y,2+i%6,i%2?'#ffcc51':'#fffdda')
    }
  }
  gpu?.render(time,['clear','orb','prize'].includes(phase)?Math.sin(t*Math.PI):0)
}
