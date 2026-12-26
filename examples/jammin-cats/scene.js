import config from './pays.js'
const el=id=>document.getElementById(id)
const grid=el('grid').getContext('2d'), stage=el('stage').getContext('2d')
const cats=new Image(),cast=new Image(),city=new Image()
cats.src='./assets/singers.webp'
cast.src='./assets/cast.webp'
city.src='./assets/city.webp'
export const ready=Promise.all([cats.decode(),cast.decode(),city.decode()])
const pi=Math.PI, clamp=x=>Math.min(1,Math.max(0,x)), smooth=x=>x*x*(3-2*x)
const gold='#ffdc7f',pink='#ff65ac',cyan='#57f8ff'
const colors=['#ff9b37','#40e2ff','#ff67aa','#9cef5e','#b78cff','#fff3b1']

function sprite(c,image,i,x,y,w,angle=0){
  const u=image.height/2, cols=image.width/u
  c.save()
  c.translate(x,y)
  c.rotate(angle)
  c.drawImage(image,(i%cols)*u,Math.floor(i/cols)*u,u,u,-w/2,-w/2,w,w)
  c.restore()
}
function box(c,x,y,w,h,r,color){
  c.fillStyle=color
  c.beginPath()
  c.roundRect(x,y,w,h,r)
  c.fill()
}
function text(c,str,x,y,size,color=gold){
  c.save()
  c.font='italic 1000 '+size+'px Arial,sans-serif'
  c.textAlign='center'
  c.lineJoin='round'
  c.lineWidth=size*.14
  c.strokeStyle='#210d35'
  c.strokeText(str,x,y)
  c.fillStyle=color
  c.fillText(str,x,y)
  c.restore()
}
export function conduct(active){
  el('maestro').classList.toggle('beat',active)
}
export function meter(n,factor,free=0){
  el('factor').textContent='×'+factor
  const count=Math.min(3,n)
  Array.from(el('meter').children).forEach((note,i)=>note.classList.toggle('on',i<count))
  el('meter').setAttribute('aria-label',count+' of 3 cascades')
  el('goal').textContent=free?'Spin '+free+' / 3':'Encore'
}
export function rules(){
  config.pays.forEach((v,i)=>{
    const row=el('pays').insertRow()
    row.insertCell().textContent=i===6?'10+':i+4
    row.insertCell().textContent=v/100+'×'
  })
}

// Render a reusable bank of lit window frames separately from the singers.
function pane(color,bright){
  const canvas=document.createElement('canvas')
  canvas.width=canvas.height=240
  const c=canvas.getContext('2d')
  if(bright){c.shadowColor=color;c.shadowBlur=24}
  box(c,10,9,220,220,19,bright?'#ffeb99':'#1c102c')
  c.shadowBlur=0
  box(c,15,13,210,210,16,bright?'white':'#a05a6a')
  box(c,19,20,202,202,13,'#160d31')
  const glow=c.createLinearGradient(0,20,0,223)
  glow.addColorStop(0,bright?'#fffbd9':'#241342')
  glow.addColorStop(.58,bright?color:color+'90')
  glow.addColorStop(1,bright?'#ffbb6c':'#f09a6b')
  box(c,25,26,190,195,11,glow)
  c.fillStyle=bright?'#450a4730':'#290f398a'
  c.fillRect(25,73,190,7)
  c.fillRect(116,26,8,194)
  box(c,5,222,230,14,4,'#1a0a25')
  box(c,4,216,232,11,3,bright?'#fff4a8':'#995075')
  box(c,5,215,230,4,2,bright?'white':'#f5a985')
  return canvas
}
const names=['Orange cap','Blue headphones','Pink bow','Green beanie','Purple hat','White cat']
const windows=colors.map(color=>[pane(color,false),pane(color,true)])
export function paint(board,{moves,t=1,lights=[],closing=false,opening=false}={}){
  const c=grid
  c.clearRect(0,0,1440,1200)
  if(!opening&&!moves&&!lights.length){
    const rows=board.match(/.{6}/g).map(row=>Array.from(row,k=>names[k]).join(', '))
    c.canvas.setAttribute('aria-label',rows.join(' / '))
  }
  const lit=new Set(lights)
  for(let i=0;i<30;i++){
    const x=i%6*240,y=Math.floor(i/6)*240
    const id=Number(board[i]),on=lit.has(i)
    c.save()
    c.globalAlpha=lit.size&&!on ? .44 : 1
    c.drawImage(windows[id][+on],x,y)
    c.beginPath()
    c.rect(x+11,y+4,218,212)
    c.clip()
    let dy=0,tilt=0
    if(opening){
      const p=clamp((t-(i%6)*.05-Math.floor(i/6)*.02)/.66)
      dy=210*(1-smooth(p))-Math.sin(pi*p)*19
    }else if(on){
      dy=closing?225*smooth(t):-11*Math.sin(2*pi*t)**2
      tilt=Math.sin(4*pi*t+i*.7)*.09
    }
    if(!moves)sprite(c,cats,id,x+120,y+117+dy,203,tilt)
    c.restore()
  }
  if(moves){
    c.save()
    c.beginPath()
    for(let i=0;i<30;i++)c.rect(i%6*240+11,Math.floor(i/6)*240+4,218,212)
    c.clip()
    for(let i=0;i<30;i++){
      const delta=moves[i]? -240*moves[i]*(1-smooth(t))+12*Math.sin(2*pi*t)*t : 0
      sprite(c,cats,Number(board[i]),i%6*240+120,Math.floor(i/6)*240+117+delta,203)
    }
    c.restore()
  }
  if(lights.length&&!closing){
    for(const i of lights){
      const x=i%6*240+135+65*Math.sin(i),y=Math.floor(i/6)*240+120
      c.globalAlpha=Math.sin(t*pi)
      text(c,i%2?'♪':'♫',x,y-76*t,66,i%2?gold:cyan)
    }
    c.globalAlpha=1
  }
}
export function showStage(on){
  stage.canvas.hidden=!on
  document.body.classList.toggle('cut',on)
}
export function encore(t){
  const c=stage
  c.drawImage(city,-190,0,2280,1200)
  c.fillStyle='#16073990'
  c.fillRect(0,0,1440,1200)
  for(let i=0;i<6;i++){
    const v=clamp((t-i*.055)*3.2)
    const x=115+i*241
    c.fillStyle=colors[i]+'3d'
    c.beginPath()
    c.moveTo(720+570*Math.sin(i+t*2),0)
    c.lineTo(x-188,1200)
    c.lineTo(x+188,1200)
    c.fill()
    sprite(c,cats,i,x,1320-321*v-25*Math.sin(t*5*pi+i),255)
    text(c,'♪',x,785+30*Math.cos(i+t*5),112,colors[i])
  }
  text(c,'ENCORE!',720,380,251,pink)
  text(c,'3 FREE SPINS',720,570,143)
  text(c,'START AT ×3',720,690,86,cyan)
}

export function drums(t){
  const c=stage
  c.drawImage(city,-120,0,2180,1200)
  c.fillStyle='#17072f79'
  c.fillRect(0,0,1440,1200)
  const knock=[.13,.225,.32],beats=[.55,.645,.74,.835,.93]
  const playing=t>=.52
  const tap=Math.max(...knock.concat(beats).map(start=>Math.sin(pi*clamp((t-start)/.062))))
  const hop=playing?tap:0
  const y=490-25*tap
  box(c,840,223,555,566,24,'#1c0c2e')
  box(c,853,236,529,537,17,playing?cyan:'#bc5971')
  box(c,866,249,503,510,10,t<.09?'#1f1633':playing?'#e56f4c':'#ffb45c')
  if(t>=.09){
    c.save()
    c.beginPath()
    c.rect(866,248,503,507)
    c.clip()
    sprite(c,cast,playing?3:2,1118,y+515*(1-clamp((t-.09)*23)),490,playing?tap*.08:0)
    c.restore()
  }
  box(c,814,752,607,43,9,'#a64967')
  box(c,814,752,607,10,5,'#ffb371')
  const points=playing||t<.12
  sprite(c,cast,points?1:0,392,480-hop*48,665,-.12*hop)
  if(playing){
    text(c,'DRUMS',1110,174,151,hop>.5?gold:cyan)
    text(c,'♫',790,350-70*hop,126,pink)
  }else if(t>.12){
    const hits=knock.filter(time=>time<=t).length
    text(c,t>.42?'…':Array(hits).fill('TOK').join(' '),720,150,119,gold)
  }
  // The choir turns toward the once-dark window on the downbeat.
  for(let i=0;i<6;i++){
    const x=120+240*i
    c.save()
    c.translate(x,1050-hop*(38+10*(i%3)))
    if(playing)c.rotate(-.16-.07*hop)
    sprite(c,cats,i,0,0,274)
    c.restore()
  }
  if(playing)text(c,'NOISE COMPLAINT ACCEPTED',720,886,75,gold)
}
