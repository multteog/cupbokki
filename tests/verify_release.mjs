// Consume go test -json output. CI must not silently lose Node or external fixtures.
import { createInterface } from 'node:readline';
import assert from 'node:assert/strict';

const optional = new Set(['TestDump', 'TestRegressionSuperLinearCompileTime', 'TestRegressionLongChainEndsTheProcess']);
const required = new Set(['TestSpecification', 'TestDifferential', 'TestExampleBinaryRoundTrip', 'TestReadmeQuickStart']);
let files = 0;
let commands = 0;
let binaries = 0;
let modules = 0;
let failures = 0;
const recent = new Map();
const packageTail = new Map();
for await (const line of createInterface({ input: process.stdin })) {
  if (!line.trim()) { continue; }
  const event = JSON.parse(line);
  const key = event.Package + '/' + event.Test;
  if (event.Action === 'output' || event.Action === 'build-output') {
    const output = event.Output;
    if (event.Action === 'build-output') {
      process.stderr.write(output);
      continue;
    }
    packageTail.set(event.Package, ((packageTail.get(event.Package) ?? '') + output).slice(-4096));
    recent.set(key, ((recent.get(key) ?? '') + output).slice(-4096));
    if (event.Test?.startsWith('TestSpecification/') && output.includes('counts ')) {
      files++;
      for (const [, status, count] of output.matchAll(/\/([\w-]+):(\d+)/g)) {
        commands += Number(count);
        if (status.startsWith('binary-')) { binaries += Number(count); }
      }
    }
    if (event.Test === 'TestExampleBinaryRoundTrip') {
      modules += Number(output.match(/compared (\d+) modules/)?.[1] ?? 0);
    }
  }
  if (event.Action === 'fail' || (event.Action === 'skip' && event.Test && !optional.has(event.Test))) {
    console.error(event.Action, event.Test ? key : event.Package,
      event.Test ? recent.get(key) : packageTail.get(event.Package));
    failures++;
  }
  if (event.Action === 'pass') {
    required.delete(event.Test);
    recent.delete(key);
    if (!event.Test) {
      packageTail.delete(event.Package);
      console.log('passed', event.Package);
    }
  }
}
assert.equal(failures, 0);
assert.deepEqual([...required], []);
assert.deepEqual({ files, commands, binaries, modules }, { files: 155, commands: 54099, binaries: 788, modules: 23 + 28 + 3 });
console.log({ files, commands, binaries, modules });
