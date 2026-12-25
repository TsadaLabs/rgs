// Use Pixi's CSP-safe uniform upload routines, including the particle path.
import 'pixi.js/unsafe-eval'
import 'pixi.js/filters'
import {Container, Filter, GlProgram, Rectangle, Sprite, Texture, WebGLRenderer} from 'pixi.js'

const vertex = `
in vec2 aPosition;
uniform vec4 uInputSize, uOutputFrame, uOutputTexture;
out vec2 uv;
void main(){
  vec2 p=aPosition*uOutputFrame.zw+uOutputFrame.xy;
  gl_Position=vec4(p.x*2./uOutputTexture.x-1.,p.y*2.*uOutputTexture.z/uOutputTexture.y-uOutputTexture.z,0.,1.);
  uv=aPosition*uOutputFrame.zw*uInputSize.zw;
}`
const fragment = `
in vec2 uv;
uniform sampler2D uTexture;
uniform float time, power;
void main(){
  vec4 c=texture(uTexture,uv);
  float sweep=pow(max(0.,cos(uv.x*6.+uv.y*3.-time*1.6)),32.);
  float halo=1.-smoothstep(.0,.68,length(uv-vec2(.5)));
  c.rgb+=c.a*(vec3(.11,.085,.035)*sweep+power*vec3(.06,.22,.33)*halo);
  gl_FragColor=c;
}`

function texture(size,draw){
  const c=document.createElement('canvas')
  c.width=c.height=size
  const ctx=c.getContext('2d')
  ctx.translate(size/2,size/2)
  draw(ctx)
  return Texture.from(c)
}

// One sprite pool per board. Only active cells and particles get new transforms.
export async function createStage(canvas,count,drawTile){
  const renderer=new WebGLRenderer()
  await renderer.init({canvas,backgroundAlpha:0,antialias:false,preference:'webgl',
    skipExtensionImports:true,width:1,height:1,resolution:1})
  const scene=new Container(), layer=scene.addChild(new Container())
  const cells=Array.from({length:count},()=>{
    const s=layer.addChild(new Sprite())
    s.anchor.set(.5)
    return s
  })
  const textures=new Map()
  const light=new Filter({glProgram:GlProgram.from({vertex,fragment}),
    resources:{lighting:{time:{value:0,type:'f32'},power:{value:0,type:'f32'}}}})
  layer.filters=[light]
  layer.filterArea=new Rectangle(0,0,720,600)
  const flare=texture(32,c=>{
    const g=c.createRadialGradient(0,0,0,0,0,16)
    g.addColorStop(0,'white')
    g.addColorStop(.24,'#ffffffdd')
    g.addColorStop(1,'#ffffff00')
    c.fillStyle=g
    c.fillRect(-16,-16,32,32)
  })
  // Batch additive sprites. The CSP polyfill in Pixi 8.9's ParticleContainer
  // expects an array of attributes while that renderer passes a dictionary.
  const stars=scene.addChild(new Container())
  const pool=Array.from({length:384},()=>{
    const p=stars.addChild(new Sprite(flare))
    p.blendMode='add'
    p.anchor.set(.5)
    p.visible=false
    return p
  })
  let last=0
  let used=0
  return {
    resize(w,h){
      renderer.resize(w,h)
      scene.scale.set(w/720,h/600)
    },
    cell(i,id,value,x,y,sx,sy,angle,alpha){
      const key=id+':'+(value??'')
      if(!textures.has(key))textures.set(key,texture(288,c=>{c.scale(2,2);drawTile(c,id,value)}))
      const s=cells[i]
      s.texture=textures.get(key)
      s.position.set(x,y)
      s.scale.set(sx*.5,sy*.5)
      s.rotation=angle
      s.alpha=alpha
    },
    particle(x,y,r,angle,tint,alpha){
      if(used===pool.length)return
      const p=pool[used++]
      p.x=x;p.y=y;p.rotation=angle;p.tint=tint;p.alpha=alpha
      p.visible=true
      p.scale.set(r/8,r/21)
    },
    render(time,power){
      for(let i=used;i<last;i++)pool[i].visible=false
      last=used
      stars.visible=used>0
      used=0
      Object.assign(light.resources.lighting.uniforms,{time,power})
      renderer.render(scene)
    }
  }
}
