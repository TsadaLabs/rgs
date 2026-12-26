import config from './pays.js'

const $=id=>document.getElementById(id)
const grid=$('grid'),stage=$('stage')
const art={}
const rooms=['Kitchen','Lounge','Bedroom','Bathroom']
const names=['Yarn','Clock','Fish','Duck','Cat','Wild paw']
const green='#daff13'
const clamp=v=>Math.min(1,Math.max(0,v))
const ease=t=>1-(1-clamp(t))**3
const x=i=>i===1||i===2?800:0
let h=480,redraw
const sources={chief:'./assets/chief.webp',run:'./assets/run.webp',
  rooms:'./assets/rooms.webp',loot:'./assets/loot.webp'}
export const ready=Promise.all(Object.entries(sources).map(([key,path])=>{
  const img=art[key]=new Image()
  img.src=path
  return img.decode()
}))
// Match the canvas to the layout, keeping the symbols round on narrow screens.
new ResizeObserver(()=>{
  h=Math.round(800*grid.clientHeight/grid.clientWidth)
  grid.height=stage.height=h*2
  redraw?.()
}).observe(grid)

function symbol(ctx,id,cx,cy,size){
  ctx.drawImage(art.loot,id%3*400,Math.floor(id/3)*400,400,400,cx-size/2,cy-size/2,size,size)
}
export function rules(){
  for(const [i,pay] of config.pays.entries()){
    const row=$('pays').insertRow(),cell=row.insertCell()
    const icon=document.createElement('canvas')
    icon.width=icon.height=100
    symbol(icon.getContext('2d'),i,50,50,100)
    cell.append(icon,' '+names[i])
    row.insertCell().textContent='×'+pay/100
  }
}
function text(ctx,msg,left,top,size,color='white',align='left'){
  ctx.save()
  ctx.font='900 '+size+'px monospace'
  ctx.textAlign=align
  ctx.textBaseline='middle'
  ctx.lineWidth=size*.19
  ctx.lineJoin='round'
  ctx.strokeStyle='#030714'
  ctx.strokeText(msg,left,top)
  ctx.fillStyle=color
  ctx.fillText(msg,left,top)
  ctx.restore()
}
function feed(ctx,i,lit,tag){
  const cell=x(i)?1:0,r=i>=2?1:0
  ctx.save()
  ctx.translate(cell*800,r*h)
  ctx.beginPath()
  ctx.roundRect(5,5,790,h-10,23)
  ctx.clip()
  // Reduce distortion on portrait screens without cropping the whole room.
  const sceneWidth=Math.max(800,h*1.25)
  ctx.drawImage(art.rooms,cell*836+4,r*470+4,828,462,(800-sceneWidth)/2,0,sceneWidth,h)
  const shade=ctx.createLinearGradient(0,0,0,h)
  for(const [t,color] of [[0,'#000a'],[.25,'#0001'],[.57,'#0003'],[1,'#000a']])shade.addColorStop(t,color)
  ctx.fillStyle=shade
  ctx.fillRect(0,0,800,h)
  ctx.strokeStyle=lit?green:'#aacacc66'
  ctx.lineWidth=lit?16:6
  ctx.stroke()
  const size=Math.max(28,h*.068)
  text(ctx,'CAM 0'+(i+1)+' / '+rooms[i].toUpperCase(),35,h*.103,size)
  ctx.fillStyle='#ff4949'
  ctx.beginPath()
  ctx.arc(749,h*.103,size*.31,0,Math.PI*2)
  ctx.fill()
  if(tag)text(ctx,tag,400,h*.886,1.18*size,green,'center')
}
function cat(ctx,px,py,width,frame,left){
  ctx.save()
  ctx.translate(px,py)
  if(left)ctx.scale(-1,1)
  const height=width*420/660
  ctx.drawImage(art.run,frame%2*660,Math.floor(frame/2)*420,660,420,-width/2,-height,width,height)
  ctx.restore()
}
export function meter(marked,factor){
  for(const [i,b] of [...$('meter').children].entries())b.classList.toggle('on',marked.includes(i))
  $('meter').setAttribute('aria-label',marked.length+' of 4 cameras')
  $('factor').textContent='×'+factor
}

export function paint(board,awards=[],factor=1,t=1){
  redraw=()=>paint(board,awards,factor,t)
  const ctx=grid.getContext('2d')
  ctx.fillStyle='#080b0f'
  ctx.fillRect(0,0,1600,h*2)
  const labels=[]
  const marked=[]
  for(let i=0;i<4;i++){
    const line=board.slice(3*i,3*i+3)
    const p=clamp(t*3.1-i*.7)
    const wild=line.includes('5')&&(p===1||factor===3)
    const win=p===1&&awards[i]
    if(wild)marked.push(i)
    feed(ctx,i,win,win?'WIN  +'+win:wild?(factor===3?'PAW LOCKED':'WILD PAW'):'')
    const size=Math.min(231,h*.54)
    for(let j=0;j<3;j++){
      const fixed=factor===3&&line[j]==='5'
      const f=fixed?1:clamp((p-j*.1)/.8)
      const id=f===1?Number(line[j]):(Math.floor(f*9)+j+i*3)%5
      const cx=156+j*244,cy=h*.51
      ctx.save()
      ctx.translate(cx,cy)
      if(f<1){
        ctx.globalAlpha=.46
        ctx.translate(0,size*.38*Math.sin(f*9*Math.PI))
      }
      if(id===5){
        ctx.shadowColor='#a4ff00'
        ctx.shadowBlur=30
      }else{
        ctx.shadowColor='#090216'
        ctx.shadowBlur=18
        ctx.shadowOffsetY=12
      }
      symbol(ctx,id,0,0,size*(1+.11*Math.sin(f*Math.PI*4)))
      ctx.restore()
    }
    if(t<1&&p>0&&p<1){
      cat(ctx,(i>=2?1-p:p)*1250-225,h*.92-30*Math.abs(Math.sin(4*p*Math.PI)),420,
        [0,2,1,2][Math.floor(p*14)%4],i>=2)
    }
    ctx.restore()
    labels.push(rooms[i]+': '+[...line].map(k=>names[k]).join(', '))
  }
  if(t===1)grid.setAttribute('aria-label',labels.join(' / '))
  meter(marked,factor)
}

export function showStage(on){
  stage.hidden=!on
}
export function loop(t){
  const ctx=stage.getContext('2d')
  ctx.clearRect(0,0,1600,h*2)
  ctx.fillStyle='#05090bb5'
  ctx.fillRect(0,0,1600,h*2)
  const size=Math.min(h*.31,190)
  const pts=[[400,.51*h],[1200,.51*h],[1200,1.51*h],[400,1.51*h],[400,.51*h]]
  ctx.beginPath()
  ctx.strokeStyle=green
  ctx.lineWidth=10
  ctx.setLineDash([14,18])
  const p=Math.min(4,5*t)
  for(let i=0;i<4;i++){
    if(i>p)break
    const [a,b]=pts[i],[c,d]=pts[i+1],f=clamp(p-i)
    ctx.lineTo(a,b)
    ctx.lineTo(a+(c-a)*f,b+(d-b)*f)
    symbol(ctx,5,a,b,size)
  }
  ctx.stroke()
  ctx.setLineDash([])
  text(ctx,'NIGHT LOOP',800,h*.91,size*.89,green,'center')
  text(ctx,'PAWS LOCKED  /  ×3',800,h*1.14,size*.48,'white','center')
}
// Play back the same second on four feeds, then pull back to the operator.
export function evidence(t){
  const ctx=stage.getContext('2d')
  const pull=ease((t-.42)/.24),erased=t>=.76
  ctx.fillStyle='#070c14'
  ctx.fillRect(0,0,1600,h*2)
  ctx.save()
  ctx.translate(50*pull,.17*h*pull)
  const scale=1-.47*pull
  ctx.scale(scale,scale)
  for(let i=0;i<4;i++){
    feed(ctx,i,false,'03:33:03')
    const step=Math.floor(t*45)
    const p=(step%9)/9
    cat(ctx,t<.32?80+p*710:400,h*.81-22*Math.sin(p*6.28),Math.min(620,h*1.06),
      t>=.32?3:[0,2,1,2][step%4],i>=2)
    if(erased){
      ctx.fillStyle='#111f24'
      ctx.fillRect(6,6,788,h-12)
      for(let j=0;j<50;j++){
        ctx.fillStyle=j%3?'#8aaaba23':'#abc9c940'
        ctx.fillRect((j*91+Math.floor(t*48)*47)%800,j*h/50,Math.min(140,800-(j*91+Math.floor(t*48)*47)%800),4)
      }
      text(ctx,'NO SIGNAL',400,h*.52,h*.098,'white','center')
    }
    ctx.restore()
  }
  ctx.restore()
  if(t<.42){
    text(ctx,t<.32?'◀◀   FRAME REVIEW':'Ⅱ   SAME SECOND',800,h,h*.114,green,'center')
    return
  }
  const width=Math.min(900,h*1.75)
  const bump=clamp(1-Math.abs(t-.76)*22)
  ctx.drawImage(art.chief,1600-width+(1-pull)*900,2*h-width+45*bump,width,width)
  if(t>.55){
    text(ctx,erased?'FOOTAGE DELETED':'SECURITY REVIEW',443,1.47*h,77,erased?'#ff5257':green,'center')
    text(ctx,erased?'NO CATS WERE HERE.':'FOUR SUSPECTS.',443,1.68*h,59,'white','center')
  }
}
