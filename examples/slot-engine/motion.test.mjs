import {test} from 'node:test'
import assert from 'node:assert/strict'
import {columns,arrange,align} from './motion.js'

test('all constellations preserve columns, falling origins and tile identities',()=>{
  const board='012345678SAX012345678SAX012345'
  const tiles=Array.from(board,(id,i)=>({id,from:i-6*(i%3)}))
  const orders=new Set()
  for(let seed=0;seed<3125;seed++){
    const order=columns(seed)
    orders.add(order.join(''))
    assert.deepEqual(order.toSorted(),[0,1,2,3,4,5])
    const displayed=arrange(board,order)
    const shifted=align(tiles,order)
    for(const [i,tile] of shifted.entries()){
      const source=i-i%6+order[i%6]
      assert.equal(tile.id,displayed[i])
      assert.equal(tile.id,board[source])
      assert.equal(tile.from-i,tiles[source].from-source)
    }
  }
  assert.equal(orders.size,720)
})
