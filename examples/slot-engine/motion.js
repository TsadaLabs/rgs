// Fixed-length two-link wing and independently articulated flight feathers.
// Child transforms inherit their parent's shoulder and elbow rotations.
export function wings(c,time,charge){
  for(const side of [-1,1]){
    c.save()
    c.scale(side,1)
    c.translate(62,-83)
    const beat=Math.sin(time*2.7)
    c.rotate(-.8-.18*beat-.58*charge)
    const bone=(length,width)=>{
      c.beginPath()
      c.moveTo(-width,0)
      c.quadraticCurveTo(-width,length*.8,0,length+width)
      c.quadraticCurveTo(width*1.6,length*.5,width,0)
      c.closePath()
      c.strokeStyle='#ffce6b'
      c.lineWidth=1.6
      c.fillStyle='#65328d'
      c.fill();c.stroke()
    }
    bone(48,12)
    c.translate(0,48)
    c.rotate(.58+.12*Math.sin(time*2.7-.7)+.18*charge)
    bone(37,9)
    c.translate(0,34)
    for(let i=0;i<8;i++){
      c.save()
      c.rotate(-.28+i*(.118+.032*charge)+.06*Math.sin(time*2.7-i*.23))
      const length=82+i*9
      const g=c.createLinearGradient(0,0,0,length)
      g.addColorStop(0,'#ffecaa')
      g.addColorStop(.24,'#633295')
      g.addColorStop(.7,charge>.35?'#21d5fd':'#1544a2')
      g.addColorStop(1,'#fff6bb')
      c.fillStyle=g
      c.beginPath()
      c.moveTo(-7,0)
      c.bezierCurveTo(-22,30,-15,length*.75,0,length)
      c.quadraticCurveTo(13,length*.6,7,0)
      c.fill();c.stroke()
      c.restore()
    }
    c.restore()
  }
}

// Each result uses the same permutation for the opening board and every refill.
// Only whole columns move, so gravity and counts are invariant.
export function columns(seed,width=6){
  const pool=Array.from({length:width},(_,i)=>i),order=[]
  while(pool.length){
    const n=pool.length
    order.push(pool.splice(seed%n,1)[0])
    seed=Math.floor(seed/n)
  }
  return order
}
export function arrange(board,order){
  return Array.from(board,(_,i)=>board[i-i%order.length+order[i%order.length]]).join('')
}
export function align(tiles,order){
  const out=[]
  for(let i=0;i<tiles.length;i++){
    const col=i%order.length,delta=order[col]-col
    const tile=tiles[i+delta]
    out.push({id:tile.id,from:tile.from-delta})
  }
  return out
}

export function pose(id,t,win){
  const wave=Math.sin(t*2.4),pulse=Math.sin(win*Math.PI)
  let rotation=0,scale=1,y=0
  switch(id){
    case '0':scale+=.05*Math.pow(Math.max(0,Math.sin(t*4)),6)+.16*pulse;break
    case '1':rotation=.04*wave+win*Math.PI*.5;break
    case '2':y=2*wave-12*pulse;break
    case '3':rotation=.09*wave+win*Math.PI;break
    case '4':rotation=.11*Math.cos(t*1.8)-.5*pulse;break
    case '5':rotation=.08*wave+.38*pulse;y=3*Math.cos(t*2.4);break
    case '6':rotation=.08*Math.sin(t*3);y=-7*pulse;break
    case '7':scale+=.03*Math.sin(t*7);y=2*wave-10*pulse;break
    case '8':scale+=.19*pulse;rotation=.045*wave;break
    default:scale+=.05*wave
  }
  return {rotation,scale,y}
}
