// Serves build/ the way GitHub Pages does: a folder serves its index.html and an unknown path
// gets 404.html with a 404 status. `vite preview` can't be used for tests, it serves the
// SvelteKit output and not what pagefind added to build/.
//
// Built with BASE_PATH=/<repo>, the site is served under that path, as on Pages.
import { createReadStream, existsSync, statSync } from 'node:fs';
import { createServer } from 'node:http';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'build');
const port = Number(process.argv[2] ?? 4173);
const base = (process.env.BASE_PATH ?? '').replace(/\/$/, '');

const types = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript',
  '.mjs': 'text/javascript',
  '.css': 'text/css',
  '.json': 'application/json',
  '.svg': 'image/svg+xml',
  '.wasm': 'application/wasm',
  '.yaml': 'text/yaml'
};

/** The file for a request path inside the base path, or nothing. */
function resolve(pathname) {
  if (base && pathname !== base && !pathname.startsWith(`${base}/`)) return null;

  const file = path.join(root, decodeURIComponent(pathname.slice(base.length)));
  if (!file.startsWith(root)) return null;
  if (existsSync(file) && statSync(file).isFile()) return file;

  const index = path.join(file, 'index.html');

  return existsSync(index) ? index : null;
}

createServer((req, res) => {
  const { pathname } = new URL(req.url ?? '/', 'http://localhost');
  const file = resolve(pathname);
  const send = file ?? path.join(root, '404.html');

  res.writeHead(file ? 200 : 404, {
    'content-type': types[path.extname(send)] ?? 'application/octet-stream'
  });
  createReadStream(send).pipe(res);
}).listen(port, () => console.log(`serving build/ on http://localhost:${port}${base}/`));
