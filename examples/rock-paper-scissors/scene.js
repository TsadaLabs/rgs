import {disc, gradient, name, path, text} from './art.js'

const icons = {
  ROCK:'M3 19 8 8 19 4 28 11 30 21 21 28 8 27Z M3 19 13 14 19 4 M13 14 21 28 M13 14 28 11',
  PAPER:'M6 3H20L27 10V29H6Z M20 3V10H27 M11 16H22 M11 21H20',
  SCISSORS:'M12 24A4.5 4.5 0 1 1 3 24A4.5 4.5 0 1 1 12 24 M29 24A4.5 4.5 0 1 1 20 24A4.5 4.5 0 1 1 29 24 M10 20L26 3 M22 20L6 3'
}
export const fields = [{key:'name',label:'Your hand',format:name,icon:k=>icons[k]}]
export const duration = 850
export const rules = 'Rock crushes scissors, scissors cut paper, paper covers rock. Each opposing hand is equally likely. Win ×1.85, tie ×1.00, loss ×0.'
export const prompt = m => name(m.name)+' selected'
export const hint = () => 'One hand each · Ties return your stake'
export function describe(e) {
  if(e.result==='tie') return 'Tie · Both chose '+name(e.player)
  const winner = e.result==='win' ? e.player : e.opponent
  const reason = {ROCK:'Rock crushes scissors',PAPER:'Paper covers rock',SCISSORS:'Scissors cut paper'}
  return (e.result==='win'?'Win':'Loss')+' · '+reason[winner]
}

function tile(c,x,side,hand,lit) {
  const paint = x<0 ? '#ff957d' : '#74deef'
  c.save()
  c.translate(x,0)
  c.rotate(x<0 ? -.1 : .1)
  c.fillStyle=gradient(c,-60,-100,55,110,paint+'60','#152036')
  c.strokeStyle=lit ? '#ffeb9e' : paint
  c.lineWidth=lit?5:2
  c.beginPath()
  c.roundRect(-91,-122,182,244,22)
  c.fill()
  c.stroke()
  text(c,side,0,-90,17,paint)
  text(c,hand?name(hand):'Opponent',0,88,21)
  if(hand){
    c.scale(4.6,4.6)
    c.translate(-16,-16)
    path(c,icons[hand],'#08132f44',paint,1.9)
  }else text(c,'?',0,0,98,paint)
  c.restore()
}
export function draw(c,m,e,t) {
  const bounce=18*Math.sin(t*Math.PI*5)*(1-t)
  tile(c,-123+bounce,'YOU',e?.player||m.name,t===1&&e?.result==='win')
  const hand=t===1 ? e?.opponent : Object.keys(icons)[Math.floor(t*12)%3]
  tile(c,123-bounce,'HOUSE',hand,t===1&&e?.result==='loss')
  disc(c,0,0,30,'#101827','#ffffff50',2)
  text(c,'VS',0,0,19)
}
