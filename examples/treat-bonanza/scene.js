const sweets=new Image(), chef=new Image()
sweets.src='./assets/sweets.webp'
chef.src='./assets/chef.webp'
export const ready=Promise.all([sweets.decode(),chef.decode()])

// Six candy cells (3 by 2) and three chef poses (3 by 1).
export function sprite(c,id,x,y,size,angle=0){
  const food=id<6,cell=food?512:724
  c.save()
  c.translate(x,y)
  c.rotate(angle)
  // Keep the blue wrapper tip out of the neighbouring macaron tile.
  const pad=id===3?5:0
  c.drawImage(food?sweets:chef,id%3*cell+pad,(food&&id>=3?cell:0)+pad,cell-2*pad,cell-2*pad,
    -size/2,-size/2,size,size)
  c.restore()
}
const grid=document.querySelector('#grid').getContext('2d')
const cat=document.querySelector('#cat').getContext('2d')
const layer=document.querySelector('#effects')
const fx=layer.getContext('2d')
const clamp=x=>Math.max(0,Math.min(1,x))
const ease=t=>1-(1-t)**3
const center=i=>[i%5*240+120,Math.floor(i/5)*240+116]

export function pose(id){
  cat.clearRect(0,0,660,600)
  sprite(cat,id,330,301,598)
}

export function fillBowl(ids){
  const c=document.querySelector('#pile').getContext('2d')
  c.clearRect(0,0,600,160)
  ids.slice(0,12).forEach((id,i)=>{
    const row=i<6?0:i<10?1:2
    const x=70+(i-(row===0?0:row===1?5:8))*92
    sprite(c,id,x,142-43*row,112,Math.sin(i*5)*.6)
  })
}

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
export function collect(board,indices,t){
  const rect=grid.canvas.getBoundingClientRect(),bowl=document.querySelector('#bowl').getBoundingClientRect()
  fx.clearRect(0,0,innerWidth,innerHeight)
  indices.forEach((i,j)=>{
    const [x,y]=center(i)
    const p=clamp((t-.21*j/indices.length)/.79)
    const startX=rect.left+x*rect.width/1200,startY=rect.top+y*rect.height/960
    const cx=startX+(bowl.left+bowl.width/2-startX)*p
    const cy=startY+(bowl.top-startY)*p-Math.sin(p*Math.PI)*rect.height*.24
    sprite(fx,+board[i],cx,cy,(1-p*.92)*Math.min(rect.width/5,rect.height/4)*213/240,p*4)
  })
}

// The service skit is a separate canvas. It never writes the reels or meter.
export function loadTest(ms){
  const c=fx,scale=Math.min(innerWidth/650,innerHeight/580)
  c.clearRect(0,0,innerWidth,innerHeight)
  c.fillStyle='#160b29c9'
  c.fillRect(0,0,innerWidth,innerHeight)
  c.save()
  c.translate(innerWidth/2,innerHeight*.455)
  c.scale(scale,scale)
  const ink='#782257'
  function box(x,y,w,h,r,fill,line=7){
    c.beginPath()
    c.roundRect(x,y,w,h,r)
    c.fillStyle=fill
    c.fill()
    c.strokeStyle=ink
    c.lineWidth=line
    c.stroke()
  }
  function label(txt,x,y,size,color){
    c.fillStyle=color
    c.font='900 '+size+'px Arial,sans-serif'
    c.textAlign='center'
    c.fillText(txt,x,y)
  }
  box(-288,-219,576,442,40,'#ff5167')
  box(-265,-196,530,395,30,'#7d408f')
  c.save()
  c.clip()
  box(-215,-235,127,108,14,'#7a517d')
  box(-206,-176,109,42,10,ink)
  label('SUGAR LAB',82,-146,23,'#8cffe8')
  const buried=clamp((ms-2380)/1310)
  sprite(c,ms<1000?6:ms<2200?7:8,87,33+49*buried,305)
  box(-231,30,144,100,21,'#ff9350')
  box(-214,48,110,58,13,ms<1900?'#72f6d7':'#ffc941')
  label('TEST',-160,86,25,ink)
  if(ms<1010){
    const p=clamp(ms/480)
    const q=clamp((ms-650)/360)
    sprite(c,5,-154+197*q,-140+146*p*p-65*Math.sin(q*Math.PI),57-q*38,p*3)
  }
  if(ms>1540){
    c.save()
    const p=ease(clamp((ms-1540)/390))
    c.translate(130-287*p,121-45*p)
    c.rotate(-.29)
    box(-80,-16,160,32,2,'#ebe3edeb',3)
    c.restore()
  }
  if(ms>1940){
    for(let i=0;i<108;i++){
      const p=clamp((ms-1940-i*13)/510)
      if(!p)continue
      const x=-156+(-235+i*181%470+156)*p
      const y=-155+(335-Math.floor(i/12)*24+11*Math.sin(i*11))*p*p
      sprite(c,i%6,x,y,84+12*Math.sin(i),i+p*7)
    }
  }
  c.restore()
  if(ms>3200){
    const p=ease(clamp((ms-3200)/620))
    const pull=clamp((ms-4250)/450)
    c.save()
    c.translate(4,-292+286*p+pull*135)
    c.rotate(-.1+.23*pull)
    box(-132,-100,264,213,3,'#fff6d6')
    label('SUGAR LAB   #003',0,-64,18,ink)
    label('LOAD TEST',0,-17,35,ink)
    c.strokeStyle='#087964'
    c.lineWidth=5
    c.strokeRect(-100,1,200,50)
    label('PASSED',0,39,39,'#087964')
    for(let i=0;i<42;i++)c.fillRect(-92+i*4.4,68,i%3+1,21)
    if(ms>3950){
      const y=192-ease(clamp((ms-3950)/300))*105
      box(-39,y,78,99,35,'#ff9521')
      box(-43,y-4,86,48,21,'#fff6df',5)
      for(const x of [-14,14])box(x,y+21,1,20,1,ink,3)
    }
    c.restore()
  }
  c.restore()
}
