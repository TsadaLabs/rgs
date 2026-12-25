import {box,cat,cream,disc,ink,lime,path,text} from './art.js'

const icons = {
  ROCK:'M3 19 8 8 19 4 28 11 30 21 21 28 8 27Z M3 19 13 14 19 4 M13 14 21 28 M13 14 28 11',
  PAPER:'M6 3H20L27 10V29H6Z M20 3V10H27 M11 16H22 M11 21H20',
  SCISSORS:'M4 6 Q6 17 4 28 Q14 16 4 6Z M13 3 Q17 17 13 29 Q26 15 13 3Z M23 5 Q27 17 23 26 Q35 15 23 5Z'
}
const sign = key => key==='SCISSORS'?'Claws':key[0]+key.slice(1).toLowerCase()
export const fields = [{key:'name',label:'Your move',format:sign,icon:k=>icons[k]}]
export const duration = 850
export const rules = 'Rock beats claws, claws shred paper, paper covers rock. Claws play as scissors. Each opposing move is equally likely. Win ×2.00, tie ×1.00, loss ×0.'
export const prompt = m => sign(m.name)+' selected'
export const hint = () => 'One move each · Ties return your stake'
export function describe(e) {
  if(e.result==='tie') return 'Tie · Both chose '+sign(e.player)
  const winner = e.result==='win' ? e.player : e.opponent
  const reason = {ROCK:'Rock beats claws',PAPER:'Paper covers rock',SCISSORS:'Claws shred paper'}
  return (e.result==='win'?'Win':'Loss')+' · '+reason[winner]
}

function tile(c,x,side,hand,lit) {
  const paint = lit?lime:x<0?'#ff9258':'#bf90ff'
  c.save()
  c.translate(x,55)
  c.rotate(x<0 ? -.09 : .09)
  box(c,0,8,157,202,21,ink)
  box(c,0,0,157,202,21,paint,ink,6)
  text(c,side,0,-74,17,ink)
  text(c,hand?sign(hand):'Opponent',0,74,22,ink)
  if(hand){
    c.scale(3.5,3.5)
    c.translate(-16,-16)
    path(c,icons[hand],cream,ink,2.3)
  }else text(c,'?',0,3,94,ink)
  c.restore()
}
export function draw(c,m,e,t) {
  cat(c,0,-76,241)
  const bounce=17*Math.sin(t*Math.PI*5)*(1-t)
  tile(c,-119+bounce,'YOU',e?.player||m.name,t===1&&e?.result==='win')
  const hand=t===1 ? e?.opponent : Object.keys(icons)[Math.floor(t*12)%3]
  tile(c,119-bounce,'HOUSE',hand,t===1&&e?.result==='loss')
  disc(c,0,69,33,ink,cream,4)
  text(c,'VS',0,70,22)
}
