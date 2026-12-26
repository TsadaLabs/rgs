import config from './pays.js'

const $=id=>document.getElementById(id)
const grid=$('grid'),stage=$('stage')
const images={boxes:'./assets/boxes.webp',dive:'./assets/dive.webp',gag:'./assets/gag.webp',
  guests:'./assets/guests.webp',host:'./assets/host.webp'}
const art={}
const tau=2*Math.PI,step=tau/config.wheel.length
const clamp=v=>Math.min(1,Math.max(0,v))
const gold=['#fffbc4','#f39c24','#fff0ad','#b7500b','#ffca45','#fffed3']
const colors={0:['#482387','#211046','#422287'],1:['#16eee0','#017e95','#00cdc5'],
  2:['#ff619b','#bc0047','#ff3276'],4:['#ffed68','#ef6422','#ffc44a'],BOX:['#fff99c','#ffa313','#fff264']}
function gradient(c,list,d){
  const g=c.createLinearGradient(0,-d,0,d)
  list.forEach((v,i)=>g.addColorStop(i/(list.length-1),v))
  return g
}
function disc(c,x,y,r,color){
  c.beginPath()
  c.arc(x,y,r,0,tau)
  c.fillStyle=color
  c.fill()
}
function text(c,msg,x,y,size,color='#fff9dc',max=1440){
  c.save()
  c.font='1000 '+size+'px Arial, sans-serif'
  c.textAlign='center'
  c.textBaseline='middle'
  c.lineWidth=.11*size
  c.lineJoin='round'
  c.strokeStyle='#370933'
  c.strokeText(msg,x,y+size*.05,max)
  c.strokeText(msg,x,y,max)
  c.fillStyle=color
  c.fillText(msg,x,y,max)
  c.restore()
}
const rotor=document.createElement('canvas'),frame=document.createElement('canvas')
function makeWheel(){
  for(const canvas of [frame,rotor])canvas.width=canvas.height=1440
  const rim=frame.getContext('2d')
  rim.translate(720,720)
  disc(rim,0,0,711,'#631c20')
  disc(rim,0,-8,707,gradient(rim,gold,710))
  disc(rim,0,-8,685,'#86390a')
  disc(rim,0,-8,675,gradient(rim,['#df5106','#750d32','#d44020'],680))
  disc(rim,0,0,619,gradient(rim,gold,630))
  disc(rim,0,0,602,'#491328')
  const c=rotor.getContext('2d')
  c.translate(720,720)
  for(const [i,n] of config.wheel.entries()){
    c.save()
    c.rotate(step*i)
    const g=c.createRadialGradient(0,0,151,0,0,595)
    colors[n].forEach((col,j)=>g.addColorStop(j/2,col))
    c.beginPath()
    c.moveTo(0,0)
    c.arc(0,0,595,-Math.PI/2-step/2,-Math.PI/2+step/2)
    c.closePath()
    c.fillStyle=g
    c.fill()
    c.lineWidth=5
    c.strokeStyle='#ffe69c'
    c.stroke()
    c.fillStyle='#fffee921'
    c.beginPath()
    c.moveTo(0,-120)
    c.lineTo(-90,-582)
    c.lineTo(-39,-580)
    c.fill()
    c.restore()
    c.save()
    c.rotate(step*(i+.5))
    disc(c,0,-593,16,'#853714')
    disc(c,0,-596,13,'#ffb52e')
    disc(c,-4,-600,6,'#fffada')
    c.restore()
  }
}
export const ready=Promise.all(Object.entries(images).map(([name,path])=>{
  const img=art[name]=new Image()
  img.src=path
  return img.decode()
})).then(makeWheel)

export function paint(turns,label='',moving=false){
  const c=grid.getContext('2d')
  c.clearRect(0,0,1440,1440)
  c.drawImage(frame,0,0)
  c.save()
  c.translate(720,720)
  for(let i=0;i<60;i++){
    const lit=(i+Math.floor(turns*30))%3!==0
    const a=i*tau/60,x=648*Math.sin(a),y=648*Math.cos(a)-6
    disc(c,x,y,23,'#9b4109')
    c.shadowColor='#fff18a'
    c.shadowBlur=lit?25:0
    disc(c,x,y,18,lit?'#fffbd9':'#ffaf1f')
    c.shadowBlur=0
    disc(c,x-4,y-5,8,'white')
  }
  c.save()
  c.rotate(turns*tau)
  c.drawImage(rotor,-720,-720)
  c.restore()
  // Orient the labels for their current position, including the winning wedge.
  for(const [i,n] of config.wheel.entries()){
    const angle=(step*i+turns*tau)%tau
    c.save()
    c.rotate(angle)
    c.translate(0,-458)
    if(angle>Math.PI*.5&&angle<Math.PI*1.5)c.rotate(Math.PI)
    text(c,i?'×'+n:'BOX',0,0,i?83:57,n===0?'#cbc2ff':'#fffad3',126)
    c.restore()
  }
  disc(c,0,5,199,'#5b0d27')
  disc(c,0,0,192,gradient(c,gold,195))
  disc(c,0,0,168,'#650c28')
  disc(c,0,0,158,gradient(c,['#ff5091','#dc0748','#970530'],160))
  if(label)text(c,label,0,5,117,'#fffaca',253)
  else{
    c.fillStyle=gradient(c,gold,126)
    for(const [x,y,a] of [[-96,-20,-.4],[-37,-72,-.16],[37,-72,.16],[96,-20,.4]]){
      c.beginPath()
      c.ellipse(x,y,25,36,a,0,tau)
      c.fill()
    }
    c.beginPath()
    c.moveTo(-78,60)
    c.bezierCurveTo(-68,21,-24,-14,0,-14)
    c.bezierCurveTo(45,-14,110,77,68,94)
    c.bezierCurveTo(37,111,18,84,0,84)
    c.bezierCurveTo(-25,84,-91,124,-78,60)
    c.fill()
  }
  c.restore()
  $('pointer').style.rotate=(moving?-17*Math.max(0,1-5*((turns*20+.5)%1)):0)+'deg'
  if(!moving)grid.setAttribute('aria-label',label?'Wheel result '+label:'20 sectors · 1 BOX')
}
export function showStage(on){stage.hidden=!on}
function shot(){
  const portrait=stage.clientHeight>stage.clientWidth
  const h=portrait?Math.max(1700,Math.round(1600*stage.clientHeight/stage.clientWidth)):850
  if(stage.height!==h)stage.height=h
  const c=stage.getContext('2d')
  c.clearRect(0,0,1600,h)
  c.fillStyle='#13032d5c'
  c.fillRect(0,0,1600,h)
  return {c,h,portrait}
}
function sprite(c,img,x,y,w,rotation=0){
  const height=w*img.height/img.width
  c.save()
  c.translate(x,y)
  c.rotate(rotation)
  c.drawImage(img,-w/2,-height/2,w,height)
  c.restore()
}
function prop(c,i,x,y,w,angle=0){
  c.save()
  c.translate(x,y)
  c.rotate(angle)
  c.drawImage(art.boxes,i%2*500,Math.floor(i/2)*500,500,500,-w/2,-w/2,w,w)
  c.restore()
}
function confetti(c,t,h){
  for(let i=0;i<94;i++){
    const f=clamp(t*1.6-i%12*.03)
    c.save()
    c.translate(i*259%1600+40*Math.sin(13*f+i),-80+(i%6*.08+1)*h*f*f)
    c.rotate(18*f+i)
    c.fillStyle=['#ffe559','#fe4185','#35f8e5','#fff5da'][i%4]
    c.fillRect(-6,-12,12*Math.cos(23*f),26)
    c.restore()
  }
}
const guests=['Gates of Meowlympus','Treat Bonanza','Wanted Dead or A-Mice',
  'Book of Raw Tuna','Jammin’ Cats','Meowntal']
export function unbox(e,t){
  const {c,h,portrait}=shot()
  const opened=clamp((t-.3)*4),show=t>.54
  const w=portrait?Math.min(690,h*.29):250
  const y=portrait?h*.548:457
  text(c,'SPECIAL GUEST',800,.075*h,portrait?82:42,'#ffdb68')
  text(c,guests[e.guest],800,.164*h,portrait?106:76)
  if(show&&e.win100>0)confetti(c,(t-.54)/.46,h)
  const gx=portrait?800:800+(e.pick-1)*465
  const gy=portrait?h*.52:446
  c.drawImage(art.guests,e.guest%3*400,Math.floor(e.guest/3)*400,400,400,
    gx-w/2,gy-w+90*(1-opened),w,w)
  for(let j=0;j<3;j++){
    const chosen=e.pick===j
    const x=800+(j-1)*465
    const cy=y+(portrait?90:70)+(chosen&&!show?Math.sin(31*t)*16:0)
    const scale=chosen?420:340
    c.save()
    c.globalAlpha=chosen?1:.66
    if(chosen){c.shadowColor='#ffda47';c.shadowBlur=48}
    prop(c,j,x,cy,scale)
    c.shadowBlur=0
    if(chosen&&opened){
      // Fold the chosen lid open at its two side seams.
      const edge=cy-scale*.23
      c.save()
      c.translate(x,edge)
      c.scale(scale,scale)
      c.globalAlpha=opened
      const shade=c.createLinearGradient(0,-.2,0,0)
      shade.addColorStop(0,'#502315')
      shade.addColorStop(.8,'#281120')
      shade.addColorStop(1,'#ffb852')
      c.fillStyle=shade
      c.beginPath()
      c.moveTo(-.405,0)
      c.lineTo(-.31,-.207)
      c.lineTo(.31,-.207)
      c.lineTo(.405,0)
      c.closePath()
      c.fill()
      for(const side of [-1,1]){
        c.save()
        c.scale(side,1)
        const lid=c.createLinearGradient(.3,-.17,.54,0)
        lid.addColorStop(0,'#913d14')
        lid.addColorStop(.35,'#ffd397')
        lid.addColorStop(1,'#bd631f')
        c.fillStyle=lid
        c.strokeStyle='#ffcb8c'
        c.lineWidth=.006
        const reach=.17*opened
        c.beginPath()
        c.moveTo(.405,0)
        c.lineTo(.405+reach,-.065*opened)
        c.lineTo(.31+reach,-.207-.065*opened)
        c.lineTo(.31,-.207)
        c.closePath()
        c.fill()
        c.stroke()
        c.restore()
      }
      c.restore()
    }
    text(c,show?'×'+e.boxes[j]:'ABC'[j],x,cy+22,chosen?119:91,chosen?'#fff8bf':'#f8e4ed')
    if(chosen)text(c,'YOUR BOX '+ 'ABC'[j],x,cy+scale*.61,portrait?63:45,'#ffda5c',416)
    c.restore()
  }
  if(portrait&&show)text(c,'PAYOUT   ×'+e.win100/100,800,h*.87,124,'#ffdc62')
}
export function backstage(t){
  const {c,h,portrait}=shot()
  if(t<.58){
    const floor=.89*h
    const leap=clamp((t-.17)/.33)
    const size=portrait?610:410
    const target=portrait?1140:1180
    const start=portrait?330:350
    text(c,'★  APPLAUSE  ★',800,.136*h,portrait?144:92,'#ffdc61')
    if(t<.17)sprite(c,art.host,start,floor-size*.6,size)
    else{
      const f=clamp((t-.17)/.28)
      prop(c,3,start-88+200*f,floor-size*.82+size*.7*f*f-45*Math.sin(f*3.14),150,f*10)
      if(leap<1){
        const x=start+(target-start)*leap
        const y=floor-size*.56-h*.32*4*leap*(1-leap)+size*.26*leap
        sprite(c,art.dive,x,y,size*1.42,(leap-.42)*1.44)
      }
    }
    prop(c,0,target,floor-size*.44,size,t>.47?.1*Math.sin(t*84):0)
    confetti(c,t*1.7,h)
  }else{
    const f=clamp((t-.58)*7)
    const width=(portrait?Math.min(1280,.82*h):680)*(.95+.05*f)
    sprite(c,art.gag,800,h*.48,width)
    text(c,'CAM 02   •   LIVE',800,h*.083,portrait?90:52,'#ffda70')
    text(c,'BACKUP MIC ONLINE',800,h*.922,portrait?115:86,'#fffbe6')
  }
}
