import { lab, randomSource } from '../engine/lab/scene.js';
import { solve } from './kernel.js';

// [camera x,z, direction, half-FOV tangent, far plane, switches, counters],
// 512 occlusion bins, then eight numbers per building. The center lane is open.
export const sceneDefinition = lab({
  name: 'example-culling',
  title: 'Visibility · City blocks',
  entityLabel: 'buildings',
  counts: [256, 1024, 4096, 16384],
  length: (n) => 528 + n * 8,
  init(d, n, config) {
    const random = randomSource(config.seed);
    const side = Math.sqrt(n);
    d.set([0, -side, Math.sin(0.32), Math.cos(0.32), Math.tan(Math.PI / 5), side * 2, 1, 1, 1]);
    for (let i = 0; i < n; i++) {
      const col = (i % side) - side / 2 + 0.5;
      const row = Math.floor(i / side) - side / 2 + 0.5;
      d.set([col * 5 + Math.sign(col) * 1.8, row * 5, 0.7 + random() * 1.3], 528 + i * 8);
    }
  },
  step: solve,
});
