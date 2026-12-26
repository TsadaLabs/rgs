import config from './pays.js'

const el=id=>document.getElementById(id)
const grid=el('grid').getContext('2d'), stage=el('stage').getContext('2d')
const icons=new Image(),cast=new Image(),sky=new Image()
icons.src='./assets/icons.webp'
cast.src='./assets/cast.webp'
sky.src='./assets/saloon.webp'
export const ready=Promise.all([icons.decode(),cast.decode(),sky.decode()])
const pi=Math.PI, clamp=x=>Math.min(1,Math.max(0,x)), smooth=x=>x*x*(3-2*x)
const gold='#ffc35a',blue='#6bf2ec',cream='#ffefc0'
function sprite(ctx,image,n,i,x,y,w,angle=0){
  const u=image.width/n
  ctx.save()
  ctx.translate(x,y)
  ctx.rotate(angle)
  ctx.drawImage(image,(i%n)*u,Math.floor(i/n)*u,u,u,-w/2,-w/2,w,w)
  ctx.restore()
}
function disk(c,x,y,r,color){
  c.fillStyle=color
  c.beginPath()
  c.arc(x,y,r,0,pi*2)
  c.fill()
}
function text(str,x,y,size,color=cream){
  stage.font='900 '+size+'px Georgia,serif'
  stage.textAlign='center'
  stage.lineJoin='round'
  stage.lineWidth=size*.12
  stage.strokeStyle='#25120c'
  stage.strokeText(str,x,y)
  stage.fillStyle=color
  stage.fillText(str,x,y)
}
export function rules(){
  const c=el('routes').getContext('2d')
  config.lines.forEach((line,i)=>{
    for(let x=0;x<5;x++)for(let y=0;y<3;y++){
      disk(c,i*130+x*22+20,y*22+15,8,Number(line[x])===y?gold:'#694535')
    }
  })
  const names=['Badge','Hat','Horseshoe','Bottle','Cheese','Cactus','Yarn','Fish']
  config.pays.forEach((pay,i)=>{
    const row=el('pays').insertRow(),image=document.createElement('canvas')
    image.width=image.height=130
    image.setAttribute('aria-label',names[i])
    sprite(image.getContext('2d'),icons,3,i,65,65,124)
    row.insertCell().append(image)
    for(const n of pay)row.insertCell().textContent=n/100+'×'
  })
}
function paw(x,y,color,dir){
  grid.save()
  grid.translate(x,y)
  grid.rotate(dir*1.25)
  grid.shadowColor='#080509'
  grid.shadowBlur=10
  disk(grid,0,10,26,color)
  for(const [a,b] of [[-32,-10],[-12,-31],[12,-31],[32,-10]])disk(grid,a,b,11,color)
  grid.restore()
}
function tracks(paths,t){
  paths.forEach((path,i)=>{
    const color=i?blue:gold,side=i?-1:1
    const points=path.map((r,j)=>[800+side*(j-2)*320,160+r*320])
    grid.save()
    grid.strokeStyle=color
    grid.lineWidth=10
    grid.setLineDash([14,18])
    grid.beginPath()
    grid.moveTo(i?1600:0,points[0][1])
    points.forEach(([x,y],j)=>{
      const [px,py]=j?points[j-1]:[i?1600:0,y]
      const a=clamp(3*t-j)
      grid.lineTo(px+(x-px)*a,py+(y-py)*a)
    })
    grid.stroke()
    points.forEach(([x,y],j)=>{
      if(3*t>=j+.91)paw(x-side*32,y,color,side)
    })
    grid.restore()
  })
}
export function paint(board,{previous,t=1,hits=[],paths=[],progress=1,pot=0}={}){
  const c=grid
  c.clearRect(0,0,1600,960)
  const lit=new Set(hits.flat())
  for(let col=0;col<5;col++){
    c.save()
    c.beginPath()
    c.rect(col*320,0,320,960)
    c.clip()
    const phase=clamp((t-col*.055)/.78)
    const drop=previous?9*(1-smooth(phase))-.14*Math.sin(pi*phase*5)*phase**3:0
    for(let j=-9;j<3;j++){
      const y=(j+drop+.5)*320
      if(y < -160||y>1120)continue
      const x=col*320+160,k=5*j+col
      const s=j>=0?board[k]:j<=-7?previous[k+45]:(19+j*3+col*5+32)%8
      const on=lit.has(k)
      if(on){
        const halo=c.createRadialGradient(x,y,0,x,y,220)
        halo.addColorStop(0,'#ffec92')
        halo.addColorStop(1,'#ed5c0c18')
        c.fillStyle=halo
        c.fillRect(x-160,y-160,320,320)
      }
      c.globalAlpha=hits.length&&!on ? .44 : 1
      c.shadowColor='#080505cc'
      c.shadowBlur=13
      c.shadowOffsetY=12
      sprite(c,icons,3,Number(s),x,y,on?285+12*Math.sin(t*4*pi):249)
      c.globalAlpha=1
      c.shadowColor='transparent'
    }
    c.restore()
    if(col){
      c.fillStyle='#ffba6045'
      c.fillRect(col*320-1,10,2,940)
    }
  }
  for(const x of [19,1581])for(const y of [19,941]){
    disk(c,x,y,12,'#150c09')
    disk(c,x,y-2,9,'#b87130')
    disk(c,x,y-5,6,'#ffe398')
  }
  hits.forEach(line=>{
    c.beginPath()
    for(const k of line)c.lineTo((k%5+.5)*320,Math.floor(k/5)*320+273)
    c.strokeStyle=gold
    c.lineWidth=9
    c.shadowColor='#ff8400'
    c.shadowBlur=15
    c.stroke()
    c.shadowBlur=0
  })
  if(paths.length)tracks(paths,progress)
  if(pot&&progress>=1){
    const y=160+320*paths[0][2]
    disk(c,800,y,132,'#240f0c')
    disk(c,800,y,120,gold)
    disk(c,800,y,109,'#983510')
    c.fillStyle=cream
    c.textAlign='center'
    c.font='900 33px Georgia'
    c.fillText('BOUNTY',800,y-27)
    c.font='bold 92px Georgia'
    c.fillText(pot+'×',800,y+59)
  }
}
export function showStage(on){
  stage.canvas.hidden=!on
  document.body.classList.toggle('cut',on)
}
function scene(){
  stage.drawImage(sky,0,0,1600,960)
  stage.fillStyle='#17080460'
  stage.fillRect(0,0,1600,960)
}
function sparks(x,y,t){
  for(let i=0;i<78;i++){
    const a=2.4*i,v=180+32*(i%21)
    const px=x+Math.sin(a)*v*t,py=y-Math.abs(Math.cos(a))*v*t+660*t*t
    disk(stage,px,py,(1-t)*(4+i%9),i%2?gold:cream)
  }
}
export function showdown([bounty,cat,mouse],t,amount){
  scene()
  const left=cat>mouse,draw=t>.41,end=t>.61,slide=smooth(clamp(t*6))
  const kick=Math.sin(pi*clamp((t-.41)*7))
  for(const side of [0,1]){
    const dir=side?-1:1,winner=side?!left:left
    const x=(side?1260:340)-dir*(1-slide)*690-dir*kick*50
    const y=542+(end&&!winner?70:0)
    if(end&&!winner)stage.globalAlpha=.52
    sprite(stage,cast,2,side,x,y,660,dir*-kick*.09)
    stage.globalAlpha=1
    text(draw?'×'+(side?mouse:cat):'?',x,185,158,side?blue:gold)
  }
  text('BOUNTY',800,163,66)
  text(bounty+'× BET',800,258,84,gold)
  text(end?(left?'SHERIFF':'OUTLAW'):draw?'DRAW!':'VS',800,530,end?87:125)
  if(end){
    const u=clamp((t-.61)/.39)
    sparks(left?340:1260,465,u)
    text('WINS',800,618,85,gold)
    text(amount,800,860,168)
  }
}
export function chase(t){
  scene()
  const jump=clamp((t-.22)/.32),flip=clamp((t-.59)/.15)
  const appear=smooth(clamp((t-.46)*6))
  if(t<.54){
    const x=343+1670*jump,y=555-205*4*jump*(1-jump)
    sprite(stage,cast,2,jump?2:0,x,y,700,jump?(jump-.5)*.8:0)
    if(jump)sprite(stage,icons,3,8,366-95*jump,640-168*jump+355*jump*jump,200,-jump*6)
  }else sprite(stage,icons,3,8,271,827,200,-6)
  const x=1950-appear*665
  sprite(stage,cast,2,3,x,554,655)
  if(t>.05&&t<.62){
    const u=clamp((t-.1)/.4)
    const px=655+1040*u+Math.sin(t*65)*32,py=800+Math.sin(u*19)*46
    stage.save()
    stage.shadowBlur=35
    stage.shadowColor='#ff0d09'
    stage.strokeStyle='#ff5239ba'
    stage.lineWidth=4
    stage.beginPath()
    stage.moveTo(x-309,533)
    stage.lineTo(px,py)
    stage.stroke()
    disk(stage,px,py,22,'#ff1822')
    disk(stage,px,py,9,'white')
    stage.restore()
  }
  if(t>.51){
    stage.save()
    stage.translate(745,470)
    stage.rotate(-.08)
    stage.scale(Math.max(.01,Math.abs(Math.cos(pi*flip))),1)
    stage.fillStyle='#dfab64'
    stage.fillRect(-313,-380,626,760)
    stage.strokeStyle='#6e371b'
    stage.lineWidth=9
    stage.strokeRect(-292,-359,584,718)
    text(flip<.5?'WANTED':'MISSING',0,-222,100)
    sprite(stage,cast,2,flip<.5?1:0,0,8,432)
    text(flip<.5?'THE OUTLAW':'ONE SHERIFF',0,296,62)
    stage.restore()
  }
  if(t>.74)text('KYC: KNOW YOUR CAT',800,939,70,gold)
}
