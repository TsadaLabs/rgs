const sweets=new Image()
sweets.src='./assets/sweets.webp'
export const ready=sweets.decode()

export function sprite(c,id,x,y,size,angle=0){
  const cell=512
  c.save()
  c.translate(x,y)
  c.rotate(angle)
  // Keep the blue wrapper tip out of the neighbouring macaron tile.
  const pad=id===3?5:0
  c.drawImage(sweets,id%3*cell+pad,(id>=3?cell:0)+pad,cell-2*pad,cell-2*pad,
    -size/2,-size/2,size,size)
  c.restore()
}
const grid=document.querySelector('#grid').getContext('2d')
const layer=document.querySelector('#effects')
const fx=layer.getContext('2d')
const clamp=x=>Math.max(0,Math.min(1,x))
const ease=t=>1-(1-t)**3
const center=i=>[i%5*240+120,Math.floor(i/5)*240+116]

// Keep square sprites on the wider landscape grid, including after rotation.
let lastFrame
new ResizeObserver(()=>{
  if(lastFrame)paint(...lastFrame)
}).observe(grid.canvas)

export function paint(board,t=1,tiles=null,remove=[],amount=''){
  lastFrame=[board,t,tiles,remove,amount]
  const {width,height}=grid.canvas.getBoundingClientRect()
  if(!width||!height)return
  const ratio=(height/4)/(width/5)
  grid.clearRect(0,0,1200,960)
  for(let i=0;i<20;i++){
    if(board[i]===' ')continue
    const [x,y]=center(i)
    let dy=0,scale=1
    if(tiles){
      const p=clamp((t-.035*(i%5))/.86)
      dy=(tiles[i].from-i)/5*240*(1-p*p)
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
    sprite(grid,+board[i],0,0,213*scale)
    grid.restore()
    grid.shadowBlur=0
  }
  if(amount){
    grid.save()
    grid.translate(600,0)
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
  const cell=Math.min(rect.width/5,rect.height/4)
  fx.clearRect(0,0,innerWidth,innerHeight)
  fx.save()
  fx.beginPath()
  fx.rect(rect.left,rect.top,rect.width,rect.height)
  fx.clip()
  for(const i of indices){
    const [gx,gy]=center(i)
    const x=rect.left+gx*rect.width/1200,y=rect.top+gy*rect.height/960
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
