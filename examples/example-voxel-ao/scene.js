import { lab } from '../engine/lab/scene.js';
import { step } from './kernel.js';

// Arena of 32-bit words. Two 128³ opacity grids use one byte per cell.
// The first grid contains the static scene. Each step stamps the moving
// sphere into a fresh copy, then evaluates the same surface samples.
export const vertices = 4096, fixed = 98304, live = fixed + 524288, output = live + 524288;
export const stride = 16, lightRays = 16;
const distances = [1,2,3,4,5,7,9,11,14,17,21,25];
const index = (x,y,z) => x + 128*y + 16384*z;
const tau = Math.PI*2;
const objects = [
  {center:[56,50,55], radius:4.7, ring:14, color:[0.29,0.72,0.68]},
  {center:[80,43,65], radius:11, color:[0.60,0.64,0.92]},
  {center:[69,37,82], radius:5, color:[1,0.73,0.26]},
  {center:[39,38,58], radius:6, color:[0.99,0.81,0.57]},
  {center:[48,40,80], radius:8, color:[1,0.48,0.39], moving:true},
];

function geometry() {
  const samples = [], mesh = [], triangles = [];
  function patch(u,v,color,moving,point) {
    const base = samples.length/4;
    for(let j=0;j<=v;j++) for(let i=0;i<=u;i++) {
      const [x,y,z,a,b,c] = point(i/u,j/v);
      const offset = index(Math.round(x+a),Math.round(y+b),Math.round(z+c));
      samples.push(offset, Math.round(a*64), Math.round(b*64), Math.round(c*64));
      mesh.push(x,y,z,...color,Number(moving));
      if(i && j) {
        const k = base + j*(u+1)+i;
        triangles.push(k-u-2,k-u-1,k, k-u-2,k,k-1);
      }
    }
  }
  patch(86,86,[0.94,0.89,0.80],false,(u,v)=>[29+70*u,32,29+70*v,0,1,0]);
  for(const o of objects) {
    const [x,y,z] = o.center;
    if(o.ring) {
      patch(72,24,o.color,false,(u,v)=>{
        const a = Math.cos(u*tau), b = Math.sin(u*tau), c = Math.cos(v*tau), e = Math.sin(v*tau);
        const r = o.ring+o.radius*c;
        return [x+a*r,y+b*r,z+o.radius*e,a*c,b*c,e];
      });
    } else {
      patch(44,24,o.color,!!o.moving,(u,v)=>{
        const h = Math.sin(v*Math.PI);
        const a = h*Math.cos(u*tau), b = Math.cos(v*Math.PI), c = h*Math.sin(u*tau);
        return [x+o.radius*a,y+o.radius*b,z+o.radius*c,a,b,c];
      });
    }
  }
  if(vertices+samples.length>fixed) throw RangeError('Geometry exceeds the vertex arena');
  return {samples:new Int32Array(samples), mesh:new Float32Array(mesh), indices:new Uint16Array(triangles)};
}
export const model = geometry();

function direction(d,i,x,y,z) {
  const k = 16+i*stride;
  const scale = 1/Math.hypot(x,y,z);
  d[k]=Math.round(64*x*scale);
  d[k+1]=Math.round(64*y*scale);
  d[k+2]=Math.round(64*z*scale);
  for (const [j,r] of distances.entries()) {
    d[k+3+j] = index(Math.round(r*x*scale), Math.round(r*y*scale), Math.round(r*z*scale));
  }
}

export function setLight(d,n,degrees) {
  const angle = degrees*Math.PI/180;
  d[6] = degrees;
  for(let i=0;i<lightRays;i++) {
    const p = i*2.39996323, r = 0.38*Math.sqrt((i+0.5)/lightRays);
    direction(d,n+i,Math.cos(angle)+r*Math.cos(p),1.3,Math.sin(angle)+r*Math.sin(p));
  }
}

function init(d,n) {
  d[0] = model.samples.length/4;
  d[1] = d[0]-45*25;
  d[2] = 48*16;
  d[3] = 80*16;
  d[4] = 1;
  d.set(model.samples,vertices);
  for(let i=0;i<n;i++) {
    const y = (2*i+1)/n-1, h = Math.sqrt(1-y*y);
    direction(d,i,h*Math.cos(i*2.39996323),y,h*Math.sin(i*2.39996323));
  }
  setLight(d,n,155);
  const volume = new Uint8Array(d.buffer,d.byteOffset+fixed*4,128**3);
  for(let z=29;z<=99;z++) for(let y=29;y<=31;y++) volume.fill(255,index(29,y,z),index(100,y,z));
  for(const o of objects) {
    if(o.moving) continue;
    const [cx,cy,cz] = o.center, r = Math.ceil((o.ring||0)+o.radius+1);
    for(let z=-r;z<=r;z++) for(let y=-r;y<=r;y++) for(let x=-r;x<=r;x++) {
      const dist = o.ring ? Math.hypot(Math.hypot(x,y)-o.ring,z) : Math.hypot(x,y,z);
      const at = index(cx+x,cy+y,cz+z);
      volume[at] = Math.max(volume[at], Math.round(Math.min(1,o.radius+0.5-dist)*255));
    }
  }
}

export const sceneDefinition = lab({
  name:'example-voxel-ao', title:'Voxel ambient occlusion', counts:[32,64,128],
  entityLabel:'AO directions', Type:Int32Array, length:()=>output+model.samples.length/2+87*87*2,
  init, beforeStep(d) {
    if(d[4]) {
      d[5]=(d[5]+1)%240;
      d[2]=48*16+Math.round(128*Math.sin(tau*d[5]/240));
    }
  }, step,
});
