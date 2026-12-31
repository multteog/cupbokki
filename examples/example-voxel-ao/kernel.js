// The offsets, normals and density grid use the same fixed-point units as scene.bokki.
export function step(d,n) {
  const bytes = new Uint8Array(d.buffer,d.byteOffset,d.byteLength);
  const grid = 622592*4;
  bytes.copyWithin(grid,98304*4,grid);
  const cx=(d[2]+8)>>4, cz=(d[3]+8)>>4;
  const center = cx+40*128+cz*16384;
  for(let z=-8;z<=8;z++) for(let y=-8;y<=8;y++) for(let x=-8;x<=8;x++) {
    const dx=(cx+x)*16-d[2], dz=(cz+z)*16-d[3];
    const alpha = (18496-dx*dx-y*y*256-dz*dz)>>4;
    const k = grid+center+x+128*y+16384*z;
    if(alpha>bytes[k]) bytes[k]=Math.min(alpha,255);
  }
  const offset = center-(48+40*128+80*16384);
  for(let i=0;i<d[0];i++) {
    const v = 4096+i*4;
    const base = grid+d[v]+(i>=d[1]?offset:0);
    const x=d[v+1],y=d[v+2],z=d[v+3];
    let ao=0, total=0, direct=0;
    for(let ray=0;ray<n+16;ray++) {
      const k=16+ray*16;
      const dot=x*d[k]+y*d[k+1]+z*d[k+2];
      if(dot<=0) continue;
      let blocked=0;
      for(let j=0;j<12;j++) {
        const density=bytes[base+d[k+3+j]];
        if(density>0) {
          const weight=ray<n ? 12-j : 12;
          blocked=Math.max(blocked,density*weight);
          if(density===255) break;
        }
      }
      // Scale down before accumulating to stay within signed i32.
      const energy=(dot*(3060-blocked))>>8;
      if(ray<n) {ao+=energy;total+=dot;}
      else direct+=energy;
    }
    d[1146880+i*2]=Math.trunc(ao*256/total);
    d[1146881+i*2]=direct>>8;
  }
  // A separable tent on the floor only, so adjacent objects never bleed.
  const first=1146880, temp=first+2*d[0], length=87*87*2;
  for(let i=0;i<length;i++){
    const row=i%174;
    d[temp+i]=(d[first+i]*2+d[first+i-(row>=2?2:0)]+d[first+i+(row<172?2:0)])>>2;
  }
  for(let i=0;i<length;i++){
    d[first+i]=(d[temp+i]*2+d[temp+i-(i>=174?174:0)]+d[temp+i+(i<length-174?174:0)])>>2;
  }
}
