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
  return Object.fromEntries(['authenticate','resume','play','balance','event','end'].map(name=>[name,invoke(name)]))
}
