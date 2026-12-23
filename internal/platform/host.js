import {connect} from './client.js'
const args = new URLSearchParams(location.search)
const api = document.body.dataset.api
const token = args.get('sessionID')
history.replaceState(null, '', location.pathname)
if (!token || args.get('rgs_url') !== new URL(api).host) {
  document.body.textContent = 'Session unavailable. Launch this game from the lobby.'
} else {
  const frame = document.querySelector('iframe')
  const client = connect(api, token, location.pathname.split('/')[2])
  const calls = new Map([
    ['authenticate', () => client.authenticate()],
    ['balance', () => client.balance()],
    ['resume', () => client.resume()],
    ['play', (mode,amount) => client.play(mode,amount)],
    ['event', value => client.event(value)],
    ['end', () => client.end()]
  ])
  addEventListener('message', async event => {
    if (event.source !== frame.contentWindow || event.origin !== 'null' || event.ports.length !== 1) return
    const port = event.ports[0]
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
  frame.src = './index.html?' + params
}
