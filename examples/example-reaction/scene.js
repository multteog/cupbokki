import { lab } from '../engine/lab/scene.js';
// Two explicit Euler passes, alternating the source and destination planes.
function step(d, n) {
  let w = Math.trunc(d[0]);
  let pass = 0;
  while (pass < 2) {
    let i = 0;
    while (i < n) {
      let j = 4 + 2 * (i + pass * n);
      let k = 4 + 2 * (i + (1 - pass) * n);
      let l = j;
      let r = j;
      let t = j;
      let b = j;
      if (i % w > 0) {
        l -= 2;
      }
      if (i % w < w - 1) {
        r += 2;
      }
      if (i >= w) {
        t -= 2 * w;
      }
      if (i < n - w) {
        b += 2 * w;
      }
      let a = d[j];
      let v = d[j + 1];
      let reaction = a * v * v;
      d[k] = a + 0.2 * (d[l] + d[r] + d[t] + d[b] - 4.0 * a) - reaction + d[1] * (1.0 - a);
      d[k + 1] =
        v + 0.1 * (d[l + 1] + d[r + 1] + d[t + 1] + d[b + 1] - 4.0 * v) + reaction - (d[1] + d[2]) * v;
      i += 1;
    }
    pass += 1;
  }
}
export const sceneDefinition = lab({
  name: 'example-reaction',
  title: 'Reaction diffusion',
  step,
  entityLabel: 'cells',
  counts: [16384, 65536, 147456, 262144],
  length: (n) => 4 * n + 4,
  init(d, n) {
    let w = Math.sqrt(n);
    d.set([w, 0.0545, 0.062]);
    for (let i = 0; i < n; i++) {
      let x = i % w,
        y = Math.floor(i / w);
      let b = Math.sin((x * 27) / w + Math.cos((y * 12) / w)) * Math.cos((y * 25) / w) > 0.78;
      d[4 + 2 * i] = b ? 0.45 : 1;
      d[5 + 2 * i] = b ? 0.88 : 0;
    }
  },
});
