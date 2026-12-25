// Coordinates are row-major. New symbols arrive in column order, top to bottom.
// The event contains every symbol. No client-side draws or payout decisions.
export function cascade(board,step,width=6) {
  const tiles=[], removed=[]
  let cursor=0
  for(let col=0;col<width;col++){
    const kept=[]
    for(let i=col;i<board.length;i+=width){
      if(step.symbols.includes(board[i])) removed.push(i)
      else kept.push({id:board[i],from:i})
    }
    const count=board.length/width-kept.length
    const incoming=Array.from({length:count},(_,j)=>({id:step.add[cursor++],from:col+(j-count)*width}))
    incoming.concat(kept).forEach((tile,j)=>{ tiles[col+j*width]=tile })
  }
  if(cursor!==step.add.length)throw Error('Invalid cascade')
  return {tiles,removed,board:tiles.map(t=>t.id).join('')}
}
