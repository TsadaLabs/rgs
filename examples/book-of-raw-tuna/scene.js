import config from './pays.js'

const el=id=>document.getElementById(id)
const grid=el('grid').getContext('2d'), stage=el('stage').getContext('2d')
const icons=new Image(),cast=new Image(),sky=new Image(),cover=new Image()
icons.src='./assets/icons.webp'
cast.src='./assets/cast.webp'
sky.src='./assets/temple.webp'
cover.src='./assets/book.webp'
export const ready=Promise.all([icons.decode(),cast.decode(),sky.decode(),cover.decode()])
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
      disk(c,i*130+x*22+20,y*22+15,8,Number(line[x])===y?gold:'#307084')
    }
  })
  const names=['Pharaoh','Scarab','Ankh','Lotus','Eye','Papyrus','Vase','Tuna']
  config.pays.forEach((pay,i)=>{
    const row=el('pays').insertRow(),image=document.createElement('canvas')
    image.width=image.height=130
    image.setAttribute('aria-label',names[i])
    sprite(image.getContext('2d'),icons,3,i,65,65,124)
    row.insertCell().append(image)
    for(const n of pay)row.insertCell().textContent=n/100+'×'
  })
}
export function paint(board,{previous,t=1,hits=[],pins=[]}={}){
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
        halo.addColorStop(1,'#00ffe318')
        c.fillStyle=halo
        c.fillRect(x-160,y-160,320,320)
      }
      if(pins.includes(k)||s==='8')continue
      c.globalAlpha=hits.length&&!on ? .46 : 1
      c.shadowColor='#03040ecc'
      c.shadowBlur=13
      c.shadowOffsetY=12
      sprite(c,icons,3,Number(s),x,y,on?277+10*Math.sin(t*4*pi):247)
      c.globalAlpha=1
      c.shadowColor='transparent'
    }
    c.restore()
    if(col){
      c.fillStyle='#f6dc8659'
      c.fillRect(col*320-1,10,2,940)
    }
  }
  // The mapped coins stay on top while the other symbols spin.
  for(let k=0;k<15;k++){
    if(board[k]!=='8')continue
    const x=(k%5+.5)*320,y=(Math.floor(k/5)+.5)*320
    c.save()
    c.shadowBlur=36
    c.shadowColor='#4cffff'
    sprite(c,icons,3,8,x,y,262)
    c.font='900 48px Georgia'
    c.textAlign='center'
    c.lineWidth=12
    c.strokeStyle='#003641'
    c.fillStyle=cream
    c.strokeText('WILD',x,y+108)
    c.fillText('WILD',x,y+108)
    c.restore()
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
    c.shadowColor='#fab700'
    c.shadowBlur=15
    c.stroke()
    c.shadowBlur=0
  })
}
export function showStage(on){
  stage.canvas.hidden=!on
  document.body.classList.toggle('cut',on)
}
function fish(c,count,current=0){
  c.save()
  c.lineCap='round'
  c.lineJoin='round'
  for(let part=1;part<=3;part++){
    const ink=part===current?'#007a7a':part<=count?'#753b12':'#a78551'
    c.fillStyle=c.strokeStyle=ink
    c.lineWidth=10
    c.beginPath()
    if(part===1){
      c.moveTo(15,48)
      c.quadraticCurveTo(55,7,93,13)
      c.quadraticCurveTo(58,51,93,87)
      c.quadraticCurveTo(47,88,15,62)
      c.lineTo(42,56)
      c.closePath()
      c.fill()
      disk(c,55,40,7,'#ffe9ac')
    }else{
      const start=part===2?85:201
      c.moveTo(start,51)
      c.lineTo(start+101,51)
      for(let j=0;j<4;j++){
        const x=start+20+j*23,h=40-(x-100)*.095
        c.moveTo(x+10,51-h)
        c.quadraticCurveTo(x-13,51,x+10,51+h)
      }
      c.stroke()
      if(part===3){
        c.beginPath()
        c.moveTo(293,51)
        c.lineTo(347,14)
        c.lineTo(333,51)
        c.lineTo(347,88)
        c.closePath()
        c.fill()
      }
    }
  }
  c.restore()
}
export function pieces(n,current){
  const c=el('bones').getContext('2d')
  c.clearRect(0,0,360,100)
  fish(c,n,current)
  el('bones').setAttribute('aria-label',n+' of 3 recipe fragments')
}
export function unlock(routes,t){
  const c=stage
  c.fillStyle='#041c31'
  c.fillRect(0,0,1600,960)
  const glow=c.createRadialGradient(800,420,0,800,420,880)
  glow.addColorStop(0,'#118983')
  glow.addColorStop(1,'#041c31')
  c.fillStyle=glow
  c.fillRect(0,0,1600,960)
  text('THE LOST RECIPE',800,185,120,gold)
  text('3 FREE SPINS',800,845,98)
  for(const [i,path] of routes.entries()){
    const x=310+i*490
    c.save()
    c.globalAlpha=.25+.75*clamp(7*t-i*1.6)
    c.fillStyle='#ffe2a6'
    c.fillRect(x-222,300,444,350)
    c.fillStyle='#5e3518'
    c.fillRect(x-199,327,398,297)
    for(let k=0;k<15;k++){
      const a=x+(k%5-2)*75,b=475+(Math.floor(k/5)-1)*88
      if(path.slice(1,4).includes(k))sprite(c,icons,3,8,a,b,74)
      else disk(c,a,b,16,path.includes(k)?gold:'#b97c41')
    }
    text(String(i+1),x,707,80)
    c.restore()
  }
}

function plinth(x,y){
  stage.fillStyle='#855022'
  stage.fillRect(x-203,y,406,230)
  stage.fillStyle='#c48c41'
  stage.fillRect(x-180,y,360,230)
  stage.fillStyle='#ffe8a6'
  stage.fillRect(x-215,y-10,430,32)
  stage.fillStyle='#623f1d'
  stage.fillRect(x-188,y+30,376,9)
}
function openTin(u){
  const c=stage
  const x=485,y=210,w=630,h=630
  const seam=y+h*(1-u)
  c.save()
  c.shadowBlur=42
  c.shadowColor='#231000'
  c.fillStyle='#d5a040'
  c.beginPath()
  c.roundRect(x+69,y+31,w-138,h-84,45)
  c.fill()
  c.shadowBlur=0
  c.fillStyle='#57300e'
  c.beginPath()
  c.roundRect(x+85,y+47,w-170,h-116,41)
  c.fill()
  for(let i=0;i<6;i++)sprite(c,icons,3,7,710+(i%2)*179,355+Math.floor(i/2)*148,211,i*1.8)
  c.save()
  c.beginPath()
  c.rect(x,y,w,seam-y)
  c.clip()
  c.drawImage(cover,x,y,w,h)
  c.restore()
  if(u>0){
    const sheen=c.createLinearGradient(0,seam-35,0,seam+35)
    for(const [offset,color] of [[0,'#814317'],[.27,'#fbc247'],[.42,'#fffad3'],[.8,'#cd8026'],[1,'#5e320d']])sheen.addColorStop(offset,color)
    c.fillStyle=sheen
    c.beginPath()
    c.roundRect(x+50,seam-35,w-100,70,33)
    c.fill()
    c.strokeStyle='#ffcb48'
    c.lineWidth=21
    c.beginPath()
    c.ellipse(800,seam+40,51,63,0,0,pi*2)
    c.stroke()
  }
  c.restore()
}

export function feast(t){
  const c=stage
  c.drawImage(sky,0,0,1600,960)
  c.fillStyle='#031d3677'
  c.fillRect(0,0,1600,960)
  plinth(1300,620)
  const escape=clamp((t-.615)/.185)
  const bounce=4*escape*(1-escape)
  if(escape<1)sprite(c,cast,2,1,1300-535*escape,399-203*bounce+228*escape,469,-bounce*.32)
  if(t<.82)text(t<.35?'THE FIRST CAN':'DINNER IS SERVED',800,146,101,gold)
  if(t<.71)openTin(smooth(clamp((t-.08)/.25)))
  for(let i=0;i<12;i++){
    const p=clamp((t-.32-i*.017)/.25)
    if(!p)continue
    const dir=i%2?-1:1, landing=800+(i%5-2)*86
    const x=landing-dir*(1-p)*(1300-i*14)
    const y=610+(i%3)*80-4*p*(1-p)*(290+i*16)
    sprite(c,cast,2,i%2?3:2,x,y,405+(i%4)*27,dir*(p-.58)*.6)
  }
  if(t>.68){
    const burst=clamp((t-.68)/.16)
    for(let i=0;i<27;i++){
      const a=i*2.4
      disk(c,800+Math.cos(a)*burst*450,625+Math.sin(a)*burst*260,burst*(60+i%6*20),'#ffe9bb99')
    }
  }
  if(t>=.82){
    c.drawImage(sky,0,0,1600,960)
    c.fillStyle='#02172c73'
    c.fillRect(0,0,1600,960)
    plinth(1300,620)
    text('RTP',800,222,210,gold)
    text('RETURN TUNA PLEASE',800,348,97)
    text('SPHINX',1300,741,57)
    sprite(c,cast,2,0,310,648,540)
    sprite(c,icons,3,8,796,672,281)
    text('0 CANS LEFT',795,889,61)
  }
}
