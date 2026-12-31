// Compare simulation states throughout a run. Keep checkpoint reads and
// backend setup outside the step timer. This is a CPU test, not frame FPS.
import {execFileSync} from 'node:child_process';
import {existsSync, mkdtempSync, readFileSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join, resolve} from 'node:path';
import {createConfiguration, resolveVariant} from '../../examples/engine/core/backend.js';
import {loadWasmModule} from '../../examples/engine/core/wasm_loader.js';
import {summarizeSamples} from '../../examples/engine/status/benchmark.js';
import {loadSceneDefinition, variantNamesOf} from '../../examples/tools/benchmark_runner.js';
import {checkSceneOutputs} from './scene-outputs.mjs';

const [cli, length = '600'] = process.argv.slice(2);
const steps = Number(length);
if (!cli || !Number.isSafeInteger(steps) || steps < 1 || steps > 100000)
  throw Error('Expected compiler path and optionally 1–100000 steps');
const dir = mkdtempSync(join(tmpdir(), 'cupbokki-stability-'));
const output = join(dir, 'scene.wasm');
try {
  for (const id of ['fft','smoke','crowd-2d','hills-3d','physics-2d','physics-3d','raycasting-2d','raycasting-3d']) {
    const name = 'example-' + id;
    const scene = await loadSceneDefinition(name);
    const folder = join('examples', name);
    const file = join(folder, 'build.json');
    const flags = existsSync(file) ? JSON.parse(readFileSync(file)).flags : [];
    if (flags.includes('--optimize')) flags.splice(flags.indexOf('--optimize'), 2);
    const programs = ['1','2'].map(level => {
      execFileSync(resolve(cli), [join(folder,'scene.bokki'), '--library','examples/common',
        '--library','examples/engine', ...flags, '--optimize',level,'--validate','--output',output]);
      return readFileSync(output);
    });
    for (const variant of variantNamesOf(scene)) {
      const def = resolveVariant(scene, variant);
      const count = (def.benchmarkCounts ?? def.counts)[1];
      const delta = def.fixedDeltaSeconds ?? 1/60;
      const modules = await Promise.all(programs.map(bytes => loadWasmModule(bytes)));
      const engines = [];
      try {
        for (const module of modules) {
          const engine = await scene.createWasmBackend(module);
          engines.push(engine);
          engine.initialize(createConfiguration(def, {count, seed: 37}));
        }
        const initial = modules.map(m => m.memoryBytes());
        const samples = engines.map(() => new Float64Array(steps));
        const compare = i => checkSceneOutputs(name, engines[0], engines[1], [name,variant,i].join('/'));
        compare(0);
        for (let i=0; i<steps; i++) {
          const checkpoint = i === 7 && (id === 'crowd-2d' || id === 'hills-3d')
            ? engines[0].exportState() : null;
          if (checkpoint) {
            checkpoint.buffers = Object.fromEntries(Object.entries(checkpoint.buffers).map(([k, v]) => [k, v.slice()]));
          }
          for (let j=0; j<2; j++) {
            const k = (i+j)%2;
            const start = performance.now();
            engines[k].step(delta);
            samples[k][i] = performance.now()-start;
          }
          // A backend switch between staggered route updates must preserve
          // earlier density snapshots. Keep both timed trajectories intact.
          if (checkpoint) {
            const resumed = await scene.createWasmBackend(await loadWasmModule(programs[1]));
            try {
              resumed.initialize(createConfiguration(def, {count, seed: 37}));
              resumed.importState(checkpoint);
              resumed.step(delta);
              checkSceneOutputs(name, engines[0], resumed, [name,variant,'resume'].join('/'));
            } finally {
              resumed.dispose?.();
            }
          }
          if ((i+1)%60===0 || i+1===steps) compare(i+1);
        }
        const levels = samples.map((times,i) => ({
          ...summarizeSamples(times, times.reduce((a,b)=>a+b,0)),
          initial:initial[i], final:modules[i].memoryBytes(),
          over16ms:times.filter(t=>t>1000/60).length,
        }));
        console.log(JSON.stringify({name,variant,count,steps,levels}));
      } finally {
        for (const engine of engines) engine.dispose?.();
      }
    }
  }
} finally {
  rmSync(dir, {recursive:true,force:true});
}
