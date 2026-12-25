import {connect} from './sdk.js'
import game from './config.js'
import {backdrop, loadMascot, x} from './art.js'
import * as scene from './scene.js'

const $ = id => document.getElementById(id)
const canvas = document.querySelector('canvas')
const ctx = canvas.getContext('2d')
const params = new URLSearchParams(location.search)
if (self === top) history.replaceState(null, '', location.pathname)
const client = connect(location.protocol === 'https:' ? 'https://tsadargs.com' : 'http://127.0.0.1:18089',
  params.get('sessionID'), game.id)
const reduced = matchMedia('(prefers-reduced-motion: reduce)')
const money = n => (n / 1e6).toFixed(2) + ' ' + currency
const amount = () => Number($('stake').value)
const settings = []
let currency, busy = false, reconnect = true, last, finish
let mode = game.modes[scene.initial ?? 0]

document.title = game.title + ' · BrokeCatBet'
document.body.dataset.game = game.id
document.documentElement.style.setProperty('--accent', game.color)
$('title').textContent = game.title
$('rules').textContent = scene.rules

// Every combination displayed here maps to a prevalidated server mode.
for (const {key, label, format, icon} of scene.fields) {
  const values = [...new Set(game.modes.map(m => m[key]))]
  const group = document.createElement('div')
  group.className = 'group'
  group.setAttribute('role','group')
  group.setAttribute('aria-label', label)
  const heading = document.createElement('div')
  heading.className = 'label'
  heading.textContent = label
  const choices = document.createElement('div')
  choices.className = 'choices' + (values.length > 3 ? ' grid' : '')
  group.append(heading, choices)
  $('options').append(group)
  for (const value of values) {
    const button = document.createElement('button')
    if (icon) {
      const svg = document.createElementNS('http://www.w3.org/2000/svg','svg')
      svg.setAttribute('viewBox','0 0 32 32')
      svg.setAttribute('aria-hidden','true')
      const path = document.createElementNS(svg.namespaceURI,'path')
      path.setAttribute('d',icon(value))
      svg.append(path)
      button.append(svg)
    }
    button.append(format(value))
    button.onclick = () => {
      if (busy) return
      mode = game.modes.find(m => scene.fields.every(f => m[f.key] === (f.key === key ? value : mode[f.key])))
      preview()
    }
    settings.push({button,key,value})
    choices.append(button)
  }
}

function quote() {
  settings.forEach(({button,key,value}) => button.setAttribute('aria-pressed',mode[key] === value))
  $('table').textContent = scene.table?.(mode) || ''
  const rows = [
    ['Profit chance', (mode.profit*100).toFixed(2)+'%'],
    [scene.multiple ? 'Top payout' : 'Win payout', x(mode.maximum)+' · '+money(amount()*mode.maximum/100)]
  ]
  $('quote').replaceChildren(...rows.map(([label, value]) => {
    const row = document.createElement('div')
    const b = document.createElement('b')
    b.textContent = value
    row.append(label,b)
    return row
  }))
}

function draw(event, progress=1, previous) {
  if (!ctx) return
  ctx.save()
  try {
    ctx.setTransform(2,0,0,2,540,400)
    ctx.clearRect(-270,-200,540,400)
    ctx.lineJoin = ctx.lineCap = 'round'
    if (!scene.clearBoard) backdrop(ctx, game.color)
    scene.draw(ctx, mode, event, progress, previous)
  } finally { ctx.restore() }
}

function preview() {
  last = undefined
  quote()
  $('motion').hidden = true
  $('round').textContent = 'Practice'
  $('status').textContent = scene.prompt(mode)
  $('receipt').textContent = scene.hint(mode)
  try { draw() } catch { canvas.hidden = true }
}

function animate(event, previous) {
  if (!ctx || reduced.matches || document.hidden) { draw(event); return }
  return new Promise(resolve => {
    const start = performance.now()
    let frame
    finish = () => {
      cancelAnimationFrame(frame)
      finish = undefined
      resolve()
    }
    $('motion').textContent = 'Skip'
    $('motion').hidden = false
    function step(now) {
      const t = Math.max(0, (now-start)/scene.duration)
      if (t >= 1) return finish()
      try { draw(event,t,previous) } catch { return finish() }
      frame = requestAnimationFrame(step)
    }
    frame = requestAnimationFrame(step)
  })
}

function lock(value) {
  busy = value
  $('controls').disabled = value || reconnect
  $('play').disabled = value
  $('play').textContent = reconnect ? 'Reconnect' : game.action
}

async function reveal(round, previous) {
  const event = round.state[0]
  $('round').textContent = 'Round #'+round.betID
  $('status').textContent = 'Revealing result…'
  $('receipt').textContent = ''
  try {
    await animate(event, previous)
    draw(event)
  } catch { canvas.hidden = true }
  const net = round.payout - round.amount
  $('status').textContent = scene.describe(event,mode)
  $('receipt').textContent = 'Paid '+money(round.payout)+' · Net '+(net>0?'+':'')+money(net)
  $('motion').textContent = 'Replay'
  $('motion').hidden = false
}

async function run() {
  if (busy) return
  lock(true)
  $('motion').hidden = true
  $('status').textContent = reconnect ? 'Connecting…' : 'Confirming round…'
  $('receipt').textContent = ''
  try {
    let result
    if (reconnect) {
      const state = await client.authenticate()
      const {gameModes,betLevels} = state.config
      const valid = game.modes.every(m => gameModes.some(g => g.mode === m.name && g.costMultiplier === 1))
      if (!valid || !betLevels.length) throw Error('CONFIG')
      currency = state.balance.currency
      const old = amount()
      $('stake').replaceChildren(...betLevels.map(n => new Option(money(n),n)))
      if (betLevels.includes(old)) $('stake').value = old
      result = await client.resume() || state
    } else {
      result = await client.play(mode.name,amount())
    }
    if (!result.round) {
      preview()
    } else {
      const round = result.round
      const selected = game.modes.find(m => m.name === round.mode)
      if (!selected || round.active || !round.state?.[0]) throw Error('CONFIG')
      const previous = last?.state[0]
      mode = selected
      $('stake').value = round.amount
      quote()
      last = round
      await reveal(round, previous)
    }
    $('balance').textContent = money(result.balance.amount)
    reconnect = false
  } catch (error) {
    const known = {ERR_IPB:'Insufficient test funds', ERR_VAL:'Check the stake or launch',
      CONFIG:'Incompatible release', REFUNDED:'Stake returned'}
    $('status').textContent = known[error.message] || 'Round unconfirmed'
    reconnect = reconnect || !['ERR_IPB','ERR_VAL'].includes(error.message)
    $('receipt').textContent = reconnect ? 'Reconnect to check the previous request.' : 'Choose another stake.'
  } finally { lock(false) }
}

$('motion').onclick = async () => {
  if (finish) return finish()
  if (busy || !last) return
  lock(true)
  try { await reveal(last,last.state[0]) } finally { lock(false) }
}
document.addEventListener('visibilitychange', () => { if (document.hidden) finish?.() })
reduced.addEventListener('change', () => finish?.())
$('stake').onchange = preview
$('play').onclick = run
// A missing illustration must never block account recovery or text results.
loadMascot().then(() => { if (!busy) draw(last?.state[0]) }).catch(() => {})
run()
