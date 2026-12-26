const sweets=new Image(), special=new Image()
special.src='./assets/bonus.webp'
sweets.src='./assets/sweets.webp'
export const ready=Promise.all([sweets.decode(),special.decode()])

export function sprite(c,id,x,y,size,angle=0){
  const cell=512
  c.save()
  c.translate(x,y)
  c.rotate(angle)
  // Keep the blue wrapper tip out of the neighbouring macaron tile.
  const pad=id===3?5:0
  c.drawImage(id<6?sweets:special,id%3*cell+pad,(id%6>=3?cell:0)+pad,cell-2*pad,cell-2*pad,
    -size/2,-size/2,size,size)
  c.restore()
}
const grid=document.querySelector('#grid').getContext('2d')
const layer=document.querySelector('#effects')
const fx=layer.getContext('2d')
const clamp=x=>Math.max(0,Math.min(1,x))
const ease=t=>1-(1-t)**3
const center=i=>[i%6*240+120,Math.floor(i/6)*240+120]

// Keep square sprites on the wider landscape grid, including after rotation.
let lastFrame
const outgoing=document.createElement('canvas')
outgoing.width=1440
outgoing.height=1200

export function capture(){
  const ctx=outgoing.getContext('2d')
  ctx.clearRect(0,0,1440,1200)
  ctx.drawImage(grid.canvas,0,0)
}
new ResizeObserver(()=>{
  if(lastFrame)paint(...lastFrame)
}).observe(grid.canvas)

export function paint(board,t=1,tiles=null,remove=[],amount='',yarn=[]){
  lastFrame=[board,t,tiles,remove,amount,yarn]
  const {width,height}=grid.canvas.getBoundingClientRect()
  if(!width||!height)return
  const ratio=(height/5)/(width/6)
  grid.clearRect(0,0,1440,1200)
  // The previous columns roll out under the incoming ones.
  if(tiles?.[0].from===-30){
    for(let x=0;x<6;x++){
      const p=clamp((t-.035*x)/.825/.78)
      grid.drawImage(outgoing,x*240,0,240,1200,x*240,1200*p*p,240,1200)
    }
  }
  for(let i=0;i<30;i++){
    if(board[i]===' ')continue
    const [x,y]=center(i)
    let dy=0,scale=1
    if(tiles){
      const p=clamp((t-.035*(i%6))/.825)
      const travel=(tiles[i].from-i)/6*240
      dy=travel*(1-Math.min(1,p/.78)**2)
      if(travel&&p>.78)dy=-17*Math.sin((p-.78)/.22*Math.PI)
    }
    if(remove.includes(i)){
      const pulse=Math.sin(Math.PI*t)
      scale=1+.16*pulse
      grid.fillStyle='rgba(255,179,0,'+(.35*pulse)+')'
      grid.beginPath()
      grid.roundRect(x-113,y-108,226,222,30)
      grid.fill()
      grid.shadowColor='#ffeb57'
      grid.shadowBlur=40*pulse
    }
    grid.save()
    grid.translate(x,y+dy)
    grid.scale(Math.min(1,ratio),Math.min(1,1/ratio))
    const id=board[i],ball='ABC'.indexOf(id)
    sprite(grid,id==='P'?9:ball>=0?10:+id,0,0,(id==='P'?239:218)*scale)
    if(ball>=0){
      grid.rotate(.05*Math.sin(t*Math.PI*2))
      grid.textAlign='center'
      grid.font='1000 66px Arial,sans-serif'
      grid.lineWidth=13
      grid.lineJoin='round'
      grid.strokeStyle='#66174e'
      grid.fillStyle='#fffcd0'
      grid.strokeText('×'+yarn[ball],0,20)
      grid.fillText('×'+yarn[ball],0,20)
    }
    grid.restore()
    grid.shadowBlur=0
  }
  if(amount){
    grid.save()
    grid.translate(720,80)
    grid.scale(ratio,1)
    grid.textAlign='center'
    grid.font='italic 1000 104px Arial, sans-serif'
    grid.lineJoin='round'
    grid.lineWidth=19
    grid.strokeStyle='#260f3d'
    grid.fillStyle='#fff39f'
    grid.strokeText(amount,0,540-48*t)
    grid.fillText(amount,0,540-48*t)
    grid.restore()
  }
}

export function overlay(on){
  layer.hidden=!on
  if(!on)return
  const ratio=Math.min(devicePixelRatio,2)
  layer.width=innerWidth*ratio
  layer.height=innerHeight*ratio
  fx.setTransform(ratio,0,0,ratio,0,0)
}

// Matches pop where they paid. Fragments stay on the board.
export function burst(board,indices,t){
  const rect=grid.canvas.getBoundingClientRect()
  const cell=Math.min(rect.width/6,rect.height/5)
  fx.clearRect(0,0,innerWidth,innerHeight)
  fx.save()
  fx.beginPath()
  fx.rect(rect.left,rect.top,rect.width,rect.height)
  fx.clip()
  for(const i of indices){
    const [gx,gy]=center(i)
    const x=rect.left+gx*rect.width/1440,y=rect.top+gy*rect.height/1200
    sprite(fx,+board[i],x,y,cell*.89*(1-ease(t)),t*.4)
    for(let j=0;j<9;j++){
      const angle=i+j*2*Math.PI/9
      const r=cell*(.18+ease(t)*(.32+j%3*.09))
      fx.save()
      fx.translate(x+Math.cos(angle)*r,y+Math.sin(angle)*r+cell*t*t*.18)
      fx.rotate(angle+5*t)
      fx.fillStyle=['#fff','#ffbf19','#ff5c87'][j%3]
      fx.globalAlpha=1-t*t
      fx.fillRect(-cell*.035,-cell*.02,cell*.085,cell*.04)
      fx.restore()
    }
  }
  fx.restore()
}

// A quality inspector leaves evidence in the icing, without changing the board.
function print(x,y,size,rotation){
  fx.save()
  fx.translate(x,y)
  fx.rotate(rotation)
  fx.scale(size,size)
  fx.fillStyle='#8f2458'
  fx.strokeStyle='#fff5db'
  fx.lineWidth=.04
  fx.beginPath()
  fx.moveTo(0,-.09)
  fx.bezierCurveTo(.22,-.09,.52,.48,.18,.39)
  fx.quadraticCurveTo(0,.32,-.18,.39)
  fx.bezierCurveTo(-.52,.48,-.22,-.09,0,-.09)
  fx.fill()
  fx.stroke()
  for(const side of [-1,1]){
    for(const [dx,dy,a] of [[.125,-.27,.16],[.35,-.085,.5]]){
      fx.beginPath()
      fx.ellipse(dx*side,dy,.11,.158,side*a,0,2*Math.PI)
      fx.fill()
      fx.stroke()
    }
  }
  fx.restore()
}

export function pawTest(t){
  const r=grid.canvas.getBoundingClientRect()
  const beat=Math.min(6,Math.floor(t*10))
  fx.clearRect(0,0,innerWidth,innerHeight)
  fx.save()
  fx.globalAlpha=clamp((1-t)*9)
  fx.translate(r.left,r.top)
  fx.fillStyle='#3d0e433f'
  fx.beginPath()
  fx.roundRect(0,0,r.width,r.height,r.height*.04)
  fx.fill()
  for(let i=0;i<=Math.min(5,beat);i++){
    const size=r.height*.19*(1+.23*Math.sin(clamp(t*10-i)*Math.PI))
    print(r.width*(.12+.15*i),r.height*(.8-.125*i+(i%2?-.07:.07)),size,.94)
  }
  if(beat===6){
    const scale=r.width/870*(1+.14*(1-ease(clamp((t-.6)*12))))
    fx.translate(r.width/2,r.height/2)
    fx.rotate(-.13)
    fx.scale(scale,scale)
    fx.fillStyle='#ffedb8'
    fx.strokeStyle='#8f2458'
    fx.lineWidth=9
    fx.beginPath()
    fx.roundRect(-248,-91,496,182,25)
    fx.fill()
    fx.stroke()
    print(-164,0,141,-.15)
    fx.textAlign='center'
    fx.fillStyle='#8f2458'
    fx.font='900 52px Arial,sans-serif'
    fx.fillText('QA PASSED',69,2)
    fx.font='bold 25px Arial,sans-serif'
    fx.fillText('9 LIVES TESTED',69,48)
  }
  fx.restore()
  return beat
}

// Paired sprinkle fountains follow a ballistic arc behind the award.
export function celebrate(t){
  const r=grid.canvas.getBoundingClientRect()
  fx.clearRect(0,0,innerWidth,innerHeight)
  fx.save()
  fx.translate(r.left,r.top)
  const size=Math.min(r.width,r.height)*.024
  for(let i=0;i<82;i++){
    const age=t-(i%17)*.013
    if(age<=0)continue
    const x=.03+age*(.1+(i*73%53)/100)
    const y=.9-age*(2.14+(i*47%99)/100)+age*age*2.91
    fx.save()
    fx.translate((i%2?x:1-x)*r.width,y*r.height)
    fx.rotate(i*1.3+age*(i%2?7:-9))
    fx.globalAlpha=clamp((1-t)*5)
    if(i%9===0)sprite(fx,9,0,0,size*3.7)
    else{
      fx.fillStyle=['#ff2f76','#ffeb62','#5ef2ff','#fff','#bc5aff'][i%5]
      fx.beginPath()
      fx.roundRect(-size/2,-size/5,size,size*.4,size*.2)
      fx.fill()
    }
    fx.restore()
  }
  fx.restore()
}
