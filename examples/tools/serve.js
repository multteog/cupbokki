// serve.js: a static file server for the examples/ folder.
//
//   node examples/tools/serve.js          http://127.0.0.1:8377/
//   PORT=9000 node examples/tools/serve.js
//
// Nothing is cached, so a rebuilt .wasm or an edited module is picked up by a reload.
// The cross-origin isolation headers make the page `crossOriginIsolated`, which gives
// performance.now() its fine resolution (5 µs in Chrome instead of 100 µs) — the
// status panel and the benchmark measure with it.

import { createReadStream, existsSync, statSync } from 'node:fs';
import { createServer } from 'node:http';
import { extname, join, normalize, sep } from 'node:path';
import { examplesFolder } from './paths.js';

const DEFAULT_PORT = 8377;

const MIME_TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.wasm': 'application/wasm',
  '.wat': 'text/plain; charset=utf-8',
  '.bokki': 'text/plain; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.ico': 'image/x-icon',
  '.txt': 'text/plain; charset=utf-8',
  '.md': 'text/plain; charset=utf-8',
};

/**
 * Maps a request path to a file inside examples/, or null when it points outside.
 *
 * @param {string} requestPath decoded URL path
 * @returns {string | null}
 */
function resolveFile(requestPath) {
  if (/^\/previews\/[a-z0-9-]+\.png$/.test(requestPath)) {
    return join(examplesFolder, '..', 'docs', 'screenshots', requestPath.slice(10));
  }
  const filePath = normalize(join(examplesFolder, requestPath));
  if (filePath !== examplesFolder && !filePath.startsWith(examplesFolder + sep)) {
    return null;
  }
  if (existsSync(filePath) && statSync(filePath).isDirectory()) {
    return join(filePath, 'index.html');
  }
  return filePath;
}

const server = createServer((request, response) => {
  const url = new URL(request.url ?? '/', 'http://localhost');
  let requestPath;
  try {
    requestPath = decodeURIComponent(url.pathname);
  } catch {
    requestPath = '/';
  }
  const send = (status, headers, body) => {
    response.writeHead(status, headers);
    response.end(body);
    console.log(`${status} ${request.method} ${url.pathname}`);
  };

  if (request.method !== 'GET' && request.method !== 'HEAD') {
    send(405, { 'Content-Type': 'text/plain' }, 'method not allowed');
    return;
  }
  const filePath = resolveFile(requestPath);
  if (filePath === null || !existsSync(filePath) || !statSync(filePath).isFile()) {
    send(404, { 'Content-Type': 'text/plain; charset=utf-8' }, `not found: ${url.pathname}`);
    return;
  }
  // A folder must be addressed with a trailing slash, or relative module paths break.
  if (!requestPath.endsWith('/') && statSync(join(examplesFolder, requestPath), {throwIfNoEntry:false})?.isDirectory()) {
    send(302, { Location: `${url.pathname}/${url.search}` }, '');
    return;
  }
  response.writeHead(200, {
    'Content-Type': MIME_TYPES[extname(filePath).toLowerCase()] ?? 'application/octet-stream',
    'Content-Length': statSync(filePath).size,
    'Cache-Control': 'no-store, max-age=0',
    'Cross-Origin-Opener-Policy': 'same-origin',
    'Cross-Origin-Embedder-Policy': 'require-corp',
    'Cross-Origin-Resource-Policy': 'same-origin',
  });
  console.log(`200 ${request.method} ${url.pathname}`);
  if (request.method === 'HEAD') {
    response.end();
    return;
  }
  createReadStream(filePath).pipe(response);
});

const port = Number(process.env.PORT) || DEFAULT_PORT;
const host = process.env.CUPBOKKI_HOST || '127.0.0.1';
server.listen(port, host, () => {
  console.log(`serving ${examplesFolder} at http://${host.includes(':') ? '[' + host + ']' : host}:${port}/`);
});
