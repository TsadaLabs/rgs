// The parent owns the SDK and its session. Every response goes to the
// requesting port, even if the frame has navigated in the meantime.
export function connect() {
  const invoke = method => (...args) => new Promise((resolve,reject) => {
    const {port1,port2} = new MessageChannel()
    const timer = setTimeout(() => {
      port1.close()
      reject(Error('PENDING'))
    },36000)
    port1.onmessage = ({data}) => {
      clearTimeout(timer)
      port1.close()
      if (data.error) reject(Error(data.error))
      else resolve(data.value)
    }
    parent.postMessage({method,args},new URL(import.meta.url).origin,[port2])
  })
  return Object.fromEntries(['authenticate','resume','play','balance','event','end','exit'].map(name=>[name,invoke(name)]))
}

// Expose only controls implemented by this game. The message port carries
// fixed actions and booleans, never markup, links or session credentials.
const buttons = {
  info: document.querySelector('#info, details > summary'),
  sound: document.querySelector('#sound, #audio'),
  fast: document.querySelector('#fast')
}
if (Object.values(buttons).some(Boolean)) {
  const {port1,port2} = new MessageChannel()
  parent.postMessage({method:'controls'},new URL(import.meta.url).origin,[port2])
  const sync = () => {
    const state = {}
    for (const [id,button] of Object.entries(buttons)) {
      if (button) state[id] = {disabled:!!button.disabled,pressed:button.getAttribute('aria-pressed')==='true'}
    }
    port1.postMessage(state)
  }
  const observer = new MutationObserver(sync)
  for (const button of Object.values(buttons)) {
    if (button) observer.observe(button,{attributeFilter:['disabled','aria-pressed']})
  }
  port1.onmessage = ({data}) => {
    if (!Object.hasOwn(buttons,data)) return
    const button = buttons[data]
    button?.click()
    if (button?.matches('summary')) button.scrollIntoView({block:'center'})
  }
  sync()
}
