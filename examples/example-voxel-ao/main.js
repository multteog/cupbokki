import { show, clamp } from '../engine/lab/display.js';
import { sceneDefinition, model, setLight, output } from './scene.js';

// Lighting comes entirely from the CPU. The GPU projects the mesh and
// interpolates the two visibility values across each triangle.
function renderer(gl) {
  const program = gl.createProgram();
  function attach(type, source) {
    const shader = gl.createShader(type);
    gl.shaderSource(shader, '#version 300 es\n'+source);
    gl.compileShader(shader);
    if(!gl.getShaderParameter(shader,gl.COMPILE_STATUS)) throw Error(gl.getShaderInfoLog(shader));
    gl.attachShader(program,shader);
  }
  attach(gl.VERTEX_SHADER,`
    layout(location=0) in vec3 position;
    layout(location=1) in vec3 tint;
    layout(location=2) in float moving;
    layout(location=3) in vec2 lighting;
    uniform vec3 right, up, depth;
    uniform vec2 shift;
    uniform float zoom;
    out vec3 color;
    out vec2 visibility;
    void main(){
      vec3 p=position-vec3(64,43,64)+moving*vec3(shift.x,0,shift.y);
      gl_Position=vec4(dot(p,right)*zoom/1.6,dot(p,up)*zoom,-dot(p,depth)/100.,1.);
      color=tint;
      visibility=lighting/3060.;
    }`);
  attach(gl.FRAGMENT_SHADER,`
    precision highp float;
    in vec3 color;
    in vec2 visibility;
    uniform int mode;
    out vec4 pixel;
    void main(){
      float ao=clamp(visibility.x,0.,1.);
      float direct=clamp(visibility.y,0.,1.);
      if(mode==1){pixel=vec4(vec3(ao),1.);return;}
      if(mode==2){pixel=vec4(vec3(direct),1.);return;}
      if(mode==3) ao=1.;
      vec3 sky=vec3(.55,.61,.72)*ao*ao+vec3(.075,.064,.055);
      vec3 key=vec3(.76,.69,.60)*direct;
      pixel=vec4(color*sqrt(sky+key),1.);
    }`);
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program,gl.LINK_STATUS)) throw Error(gl.getProgramInfoLog(program));
  gl.useProgram(program);
  gl.enable(gl.DEPTH_TEST);
  gl.clearColor(.976,.971,.96,1);
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER,gl.createBuffer());
  gl.bufferData(gl.ELEMENT_ARRAY_BUFFER,model.indices,gl.STATIC_DRAW);
  gl.bindBuffer(gl.ARRAY_BUFFER,gl.createBuffer());
  gl.bufferData(gl.ARRAY_BUFFER,model.mesh,gl.STATIC_DRAW);
  for(const [i,size,start] of [[0,3,0],[1,3,3],[2,1,6]]) {
    gl.enableVertexAttribArray(i);
    gl.vertexAttribPointer(i,size,gl.FLOAT,false,28,start*4);
  }
  gl.bindBuffer(gl.ARRAY_BUFFER,gl.createBuffer());
  gl.enableVertexAttribArray(3);
  gl.vertexAttribPointer(3,2,gl.INT,false,8,0);
  const loc = name=>gl.getUniformLocation(program,name);
  const right=loc('right'), up=loc('up'), depth=loc('depth'), zoom=loc('zoom'), shift=loc('shift'), mode=loc('mode');
  return (d,view,pass)=>{
    gl.viewport(0,0,gl.drawingBufferWidth,gl.drawingBufferHeight);
    gl.clear(gl.COLOR_BUFFER_BIT|gl.DEPTH_BUFFER_BIT);
    gl.uniform3fv(right,view.right);
    gl.uniform3fv(up,view.up);
    gl.uniform3fv(depth,view.depth);
    gl.uniform1f(zoom,view.zoom);
    gl.uniform2f(shift,d[2]/16-48,d[3]/16-80);
    gl.uniform1i(mode,pass);
    gl.bufferData(gl.ARRAY_BUFFER,d.subarray(output,output+d[0]*2),gl.DYNAMIC_DRAW);
    gl.drawElements(gl.TRIANGLES,model.indices.length,gl.UNSIGNED_SHORT,0);
  };
}

function setup({ctx,canvas,data,count,slider,select,panel}) {
  if (!ctx) throw new Error('WebGL2 is required to draw this scene.');
  const render=renderer(ctx);
  let dirty=true;
  let yaw=0.36, pitch=0.51, zoom=1/36, pass=0, held;
  function camera() {
    const a=Math.cos(yaw), b=Math.sin(yaw), c=Math.cos(pitch), s=Math.sin(pitch);
    return {right:[a,0,-b],up:[-s*b,c,-s*a],depth:[b*c,s,a*c],zoom};
  }
  select('Lighting pass',['Combined lighting','Ambient occlusion','Direct lighting','Without AO'],v=>pass=v);
  slider('Light angle',0,360,1,155,v=>{setLight(data(),count(),v); dirty=true;});
  panel.addButton('Reset view',()=>{
    yaw=0.36; pitch=0.51; zoom=1/36;
    dirty=true;
    data().set([48*16,80*16,1,0],2);
  });
  canvas.onwheel=e=>{
    e.preventDefault();
    zoom=clamp(zoom*Math.exp(-e.deltaY*.001),1/60,1/16);
  };
  return {
    dragHint:'Coral sphere · orbit background · wheel zoom',
    reset(){dirty=true;canvas.width=1440;canvas.height=900;held=null;},
    pointer(x,y,start) {
      const d=data(), {right,up}=camera();
      const u=(x-.5)*3.2/zoom, v=(.5-y)*2/zoom;
      if(start) {
        const dx=d[2]/16-64, dz=d[3]/16-64;
        const du=u-right[0]*dx-right[2]*dz;
        const dv=v-up[0]*dx+3*up[1]-up[2]*dz;
        const drag=du*du+dv*dv<70;
        if(drag) d[4]=0;
        held={drag,x,y,du,dv};
      } else if(held?.drag) {
        // Intersect the orthographic pointer ray with the sphere center plane.
        const across=u-held.du, along=(held.dv-v-3*up[1])/Math.sin(pitch);
        const nextX=clamp(64+across*right[0]-along*right[2],38,60);
        const nextZ=clamp(64+across*right[2]+along*right[0],74,90);
        const gap=Math.sqrt(Math.max(0,13*13-3*3-(82-nextZ)**2));
        dirty=true;
        d[2]=Math.floor(Math.min(nextX,69-gap)*16);
        d[3]=Math.round(nextZ*16);
      } else if(held) {
        yaw-=(x-held.x)*5;
        pitch=clamp(pitch+(y-held.y)*3,.18,1.35);
        held.x=x;held.y=y;
      }
    },
    release(){held=null;},
    draw(d,n,{backend,paused,stepIndex}) {
      // A paused scene can still be edited. Relight it without advancing motion.
      if (dirty && (paused || !stepIndex)) {
        const motion=d[4];
        d[4]=0;
        try { backend.step(); } finally { d[4]=motion; }
      }
      dirty=false;
      render(d,camera(),pass);
    },
  };
}
show(sceneDefinition,import.meta.url,setup,'webgl2');
