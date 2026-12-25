// Two loop buses and a small effect pool. No requests before sound is enabled.
export function mixer(){
  const tracks=new Map()
  let enabled=false,bonus=false,fade,duckUntil=0
  function voice(key,loop){
    const track=new Audio('./assets/'+key+'.mp3')
    track.loop=loop
    track.volume=0
    tracks.set(key,track)
    return track
  }
  function mix(){
    cancelAnimationFrame(fade)
    if(!enabled||document.hidden){
      for(const track of tracks.values())track.pause()
      return
    }
    const key=bonus?'eclipse':'sky'
    const active=tracks.get(key)??voice(key,true)
    if(active.paused)active.play().catch(()=>{})
    const start=performance.now()
    let last=start
    const update=now=>{
      const level=now<duckUntil ? .07 : .18
      const step=Math.min(1,Math.max(0,now-last)/125)
      last=now
      for(const track of tracks.values()){
        if(!track.loop)continue
        const target=track===active?level:0
        track.volume=Math.max(0,Math.min(1,track.volume+(target-track.volume)*step))
        if(!target&&track.volume<.001)track.pause()
      }
      if(now<Math.max(duckUntil,start)+800)fade=requestAnimationFrame(update)
    }
    fade=requestAnimationFrame(update)
  }
  function effect(key,pitch=1){
    if(!enabled||document.hidden)return
    const track=tracks.get(key)??voice(key,false)
    track.currentTime=0
    track.volume=.42
    track.playbackRate=pitch
    track.play().catch(()=>{})
    if(key==='bolt'||key==='reward'){
      duckUntil=performance.now()+450
      mix()
    }
  }
  return {effect,refresh:mix,set(value,scene){enabled=value;bonus=scene;mix()}}
}
