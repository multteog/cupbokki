import { compare } from './compare.js';
self.onmessage = async ({ data: n }) => {
  try {
    const response = await fetch(new URL('./scene.wasm', import.meta.url));
    if (!response.ok) throw Error(response.statusText);
    postMessage({ rows: await compare(await response.arrayBuffer(), n) });
  } catch (e) {
    postMessage({ error: e.message });
  }
};
