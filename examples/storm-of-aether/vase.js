// The stage follows the grid in CSS pixels, even when the reels use WebGL.
const surface=document.getElementById('mischief')
const c=surface.getContext('2d')
const vessel=new Image(),paw=new Image()
for(const [image,name] of [[vessel,'vase'],[paw,'paw']]){
  image.crossOrigin='anonymous'
  image.src='./assets/'+name+'.webp'
}
export const vaseReady=Promise.all([vessel.decode(),paw.decode()])

const clamp=x=>Math.min(1,Math.max(0,x))
const ramp=(t,a,b)=>clamp((t-a)/(b-a))
const ease=u=>u*u*(3-2*u)
const fade=(t,a,b)=>ease(ramp(t,a,b))
const size=228,ledge=286
export const impact=.68

// Split each irregular quad into two shards. Adjacent pieces share their edges.
// Spin, launch velocity and gravity are deterministic for the replay.
const shards=[]
const points=Array.from({length:6},(_,y)=>Array.from({length:6},(_,x)=>[
  (x/5-.5)*size+(x===0||x===5?0:14*Math.sin(y*5+x*7)),
  (y/5-.5)*size+(y===0||y===5?0:13*Math.sin(y*7+x*13))
]))
function shard(a,b,d){
  const x=(a[0]+b[0]+d[0])/3,y=(a[1]+b[1]+d[1])/3
  const cut=new Path2D()
  cut.moveTo(...a);cut.lineTo(...b);cut.lineTo(...d);cut.closePath()
  const n=shards.length
  shards.push({cut,x,y,vx:x*2.7+88*Math.sin(n*19),vy:y*2.2-295+175*Math.cos(n*13),spin:Math.sin(n*17)*9})
}
for(let i=0;i<5;i++){
  for(let j=0;j<5;j++){
    const a=points[i][j],b=points[i][j+1],d=points[i+1][j],e=points[i+1][j+1]
    if((i+j)%2){shard(a,b,d);shard(b,d,e)}
    else{shard(a,b,e);shard(a,d,e)}
  }
}
function glow(x,y,r,colour){
  const light=c.createRadialGradient(x,y,0,x,y,r)
  light.addColorStop(0,colour)
  light.addColorStop(1,'transparent')
  c.fillStyle=light
  c.fillRect(x-r,y-r,r*2,r*2)
}
function band(x,y,w,h,...colours){
  const fill=c.createLinearGradient(0,y,0,y+h)
  colours.forEach((value,i)=>fill.addColorStop(i/(colours.length-1),value))
  c.fillStyle=fill
  c.fillRect(x,y,w,h)
}
function cornice(edge,w){
  c.save()
  c.translate(edge,ledge)
  band(34,55,w,228,'#8c6384','#fff2de','#b4a6c9','#655a91')
  for(let i=46;i<w;i+=45){
    const g=c.createLinearGradient(i,0,i+34,0)
    g.addColorStop(0,'#5a4684');g.addColorStop(.62,'#b9afd4');g.addColorStop(1,'#fffbe0')
    c.fillStyle=g
    c.beginPath()
    c.arc(i+17,106,17,Math.PI,Math.PI*2)
    c.lineTo(i+34,316);c.lineTo(i,316);c.fill()
  }
  const gold=['#ffffc1','#fca92c','#82310a','#ffeb7f']
  band(17,56,w,24,...gold)
  band(8,12,w,49,'#1b0b36','#602787','#2a1051')
  c.strokeStyle='#ffcf53'
  c.lineWidth=5
  c.beginPath()
  for(let i=18;i<w;i+=42){
    c.moveTo(i,53);c.lineTo(i,26);c.lineTo(i+24,26);c.lineTo(i+24,40)
    c.lineTo(i+12,40);c.moveTo(i,53);c.lineTo(i+35,53);c.lineTo(i+35,22)
  }
  c.stroke()
  band(0,0,w,17,...gold)
  band(4,58,w,9,...gold)
  const haze=c.createLinearGradient(0,70,0,290)
  haze.addColorStop(0,'#29174900');haze.addColorStop(1,'#15092be8')
  c.fillStyle=haze;c.fillRect(34,72,w,240)
  c.restore()
}

function drawPot(){
  c.drawImage(vessel,-size/2,-size/2,size,size)
}
function sparkle(x,y,r){
  c.beginPath()
  for(let i=0;i<8;i++){
    const a=i*Math.PI/4,s=i%2?r*.19:r
    c.lineTo(x+Math.cos(a)*s,y+Math.sin(a)*s)
  }
  c.closePath()
  c.fillStyle='#fffcce'
  c.fill()
}
function crack(x,y,dx,dy,seed){
  const length=Math.hypot(dx,dy)||1
  c.beginPath()
  for(let i=0;i<=12;i++){
    const n=i/12,k=Math.min(22,length*.15)*Math.sin(i*48.3+seed)*Math.sin(Math.PI*n)
    c.lineTo(x+dx*n+dy/length*k,y+dy*n-dx/length*k)
  }
  for(const [colour,width] of [['#3687ff77',13],['#00edff',5],['#fff',2]]){
    c.strokeStyle=colour;c.lineWidth=width;c.stroke()
  }
}

// The pot pivots on its foot, clears the edge, then accelerates towards the board.
function falling(w,edge,t){
  const tap=fade(t,.22,.27),push=fade(t,.386,.466)
  const pivot=ramp(t,.466,.55)**2
  const flight=ramp(t,.55,impact)
  const angle=-.065*Math.sin(ramp(t,.22,.36)*Math.PI*2)*(1-fade(t,.27,.36))-.53*pivot
  const foot=ledge+2
  const x=edge+60-19*tap-41*push+Math.sin(angle)*size/2-flight*98
  const y=foot-Math.cos(angle)*size/2+39*flight+206*flight*flight
  const rotation=angle-flight*1.72
  if(t<impact){
    c.save()
    c.globalAlpha*=1-pivot
    c.scale(1,.11)
    glow(x,ledge/.11,90,'#2c071c')
    c.restore()
    glow(x,y,192,'#ffbe4277')
    c.save()
    c.translate(x,y);c.rotate(rotation)
    drawPot()
    sparkle(-39,-95,Math.max(0,Math.sin(t*28))*17)
    c.restore()
  }
  // Two contacts with a comic pause. Rotate the whole foreleg around the wrist.
  const reach=fade(t,.09,.22)-.18*fade(t,.27,.32)+.18*fade(t,.35,.386)-fade(t,.49,.63)
  if(reach>0){
    const tip=edge+60-19*tap-41*push+86-15*pivot
    const width=Math.max(354,w-tip+102)
    c.save()
    c.translate(w+50+(tip-w-50)*reach,177-33*(1-reach)+10*push)
    c.rotate(-.12+.06*push-.15*(1-reach))
    c.drawImage(paw,-width*.055,-width*.37,width,width*2/3)
    c.restore()
  }
  return {x,y,rotation}
}

function smash(w,{x,y,rotation},targets,u){
  c.save()
  c.globalAlpha=1-fade(u,.54,1)
  for(const s of shards){
    const px=s.x*Math.cos(rotation)-s.y*Math.sin(rotation)
    const py=s.x*Math.sin(rotation)+s.y*Math.cos(rotation)
    c.save()
    c.translate(x+px+(s.vx-65)*u,y+py+s.vy*u+495*u*u)
    c.rotate(rotation+s.spin*u)
    c.scale(Math.cos(s.spin*u*1.4),1)
    c.translate(-s.x,-s.y)
    c.clip(s.cut)
    drawPot()
    c.restore()
  }
  c.globalCompositeOperation='lighter'
  glow(x,y,260*(1-u),'#ffc149')
  glow(x,y,130*(1-u),'#fff9cc')
  for(let i=0;i<55;i++){
    const a=i*2.4,r=(130+19*(i%14))*u
    sparkle(x+Math.cos(a)*r,y+Math.sin(a)*r-136*u+145*u*u,3+(i%7))
  }
  c.lineJoin='round'
  const seed=Math.floor(u*16)
  for(const [i,index] of targets.entries()){
    const p=ramp(u,i*.018,i*.018+.14)
    if(!p)continue
    const tx=(index%6+.5)*w/6,ty=(Math.floor(index/6)+.5)*120
    crack(x,y,(tx-x)*p,(ty-y)*p,seed+i*3)
    if(p===1){
      glow(tx,ty,62,'#33cdff')
      c.strokeStyle='#fff9bd';c.lineWidth=3
      c.beginPath();c.arc(tx,ty,34+u*31,0,2*Math.PI);c.stroke()
    }
  }
  c.restore()
}

export function drawVase(t,targets){
  const w=600*surface.width/surface.height
  c.setTransform(surface.height/600,0,0,surface.height/600,0,0)
  c.clearRect(0,0,w,600)
  if(t<=0||t>=1)return
  c.save()
  const edge=w*.49
  const fadeIn=fade(t,0,.105)
  c.fillStyle='rgba(12,4,42,'+(.84*fadeIn*(1-fade(t,.64,.94)))+')'
  c.fillRect(0,0,w,600)
  c.globalAlpha=fadeIn*(1-fade(t,.56,.75))
  c.save()
  c.translate((1-fadeIn)*w*.55+fade(t,.56,.75)*w*.45,0)
  cornice(edge,w)
  c.restore()
  c.globalAlpha=fadeIn
  const pos=falling(w,edge+(1-fadeIn)*w*.55,Math.min(t,impact))
  if(t>=impact)smash(w,pos,targets,ramp(t,impact,1))
  c.restore()
}
