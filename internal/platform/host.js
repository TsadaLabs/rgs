import {connect} from './client.js'
const args = new URLSearchParams(location.search)
const {api, lobby, parent:parentOrigin, ref} = document.body.dataset
const token = args.get('sessionID')
history.replaceState(null, '', location.pathname)
const frame = document.querySelector('iframe')
const byID = id => document.getElementById(id)
const status = document.querySelector('[role=status]')
const screenButton = byID('fullscreen')
let controls
let closed = false

function stop(message) {
  closed = true
  controls?.close()
  frame.remove()
  byID('info').hidden = byID('settings').hidden = screenButton.hidden = true
  byID('options').hidePopover?.()
  status.textContent = message
  status.hidden = false
}
function leave() {
  stop('Game closed.')
  if (parent !== window && parentOrigin) {
    if (document.fullscreenElement) document.exitFullscreen().catch(()=>{})
    parent.postMessage({type:'igsp:close'}, parentOrigin)
  } else {
    location.replace(lobby)
  }
}
byID('lobby').onclick = leave
// On phones the embedding casino provides navigation and the game has its own controls.
if (parent !== window && parentOrigin) {
  const compact = matchMedia('(max-width: 767px), (max-width: 1024px) and (max-height: 480px)')
  const toolbar = document.querySelector('nav')
  function updateToolbar() {
    toolbar.hidden = compact.matches && !document.fullscreenElement
    if (toolbar.hidden) byID('options').hidePopover?.()
  }
  compact.addEventListener('change', updateToolbar)
  document.addEventListener('fullscreenchange', updateToolbar)
  updateToolbar()
}
if (document.fullscreenEnabled) {
  screenButton.hidden = false
  document.addEventListener('fullscreenchange', () => {
    const full = !!document.fullscreenElement
    screenButton.title = full ? 'Exit full screen' : 'Full screen'
    screenButton.setAttribute('aria-label', screenButton.title)
    screenButton.querySelector('path').setAttribute('d', full
      ? 'M4 10h6V4m4 0v6h6m0 4h-6v6m-4 0v-6H4'
      : 'M4 10V4h6m4 0h6v6m0 4v6h-6m-4 0H4v-6')
  })
  screenButton.onclick = async () => {
    try {
      if (document.fullscreenElement) await document.exitFullscreen()
      else await document.documentElement.requestFullscreen()
    } catch { screenButton.hidden = true }
  }
}

function bindControls(port) {
  controls?.close()
  controls = port
  port.onmessage = ({data}) => {
    if (closed || port !== controls) return
    for (const id of ['info','sound','fast']) {
      const button = byID(id)
      button.hidden = !data?.[id]
      button.disabled = !!data?.[id]?.disabled
      if (id !== 'info') button.setAttribute('aria-pressed',String(!!data?.[id]?.pressed))
      button.onclick = () => port.postMessage(id)
    }
    byID('settings').hidden = !('popover' in HTMLElement.prototype) || (byID('sound').hidden && byID('fast').hidden)
  }
}

function start() {
  const client = connect(api, token, location.pathname.split('/')[2], localStorage, fetch, leave)
  byID('lobby').onclick = () => closed ? leave() : client.exit()
  const calls = new Map([
    ['authenticate', () => client.authenticate()],
    ['balance', () => client.balance()],
    ['resume', () => client.resume()],
    ['play', (mode,amount) => client.play(mode,amount)],
    ['event', value => client.event(value)],
    ['end', () => client.end()],
    ['exit', () => client.exit()]
  ])
  addEventListener('message', async event => {
    if (closed || event.source !== frame.contentWindow || event.origin !== 'null' || event.ports.length !== 1) return
    const port = event.ports[0]
    if (event.data?.method === 'controls') return bindControls(port)
    const call = calls.get(event.data?.method)
    try {
      if (!call) throw Error('Unsupported game command')
      port.postMessage({value: await call(...event.data.args)})
    } catch (error) {
      port.postMessage({error: error.message || 'Command failed'})
    } finally { port.close() }
  })
  const params = new URLSearchParams()
  for (const key of ['currency','lang','device','demo','social','rgs_url']) params.set(key,args.get(key))
  if (ref) params.set('embed',ref)
  frame.src = './index.html?' + params
}
try {
  if (!token || args.get('rgs_url') !== new URL(api).host) throw Error()
  start()
} catch {
  stop('Session unavailable. Launch this game from the lobby.')
}
