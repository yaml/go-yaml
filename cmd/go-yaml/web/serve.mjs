import http from 'node:http';
import fs from 'node:fs/promises';
import path from 'node:path';
import {fileURLToPath} from 'node:url';
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../.cache/web/site');
const host = process.env.HOST || '127.0.0.1';
const port = Number(process.env.PORT || 8000);
const types = {'.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.wasm': 'application/wasm', '.txt': 'text/plain'};
const server = http.createServer(async (req, res) => {
  try {
    if (!['GET', 'HEAD'].includes(req.method)) {res.writeHead(405).end(); return;}
    const url = new URL(req.url, 'http://localhost');
    let name = decodeURIComponent(url.pathname);
    // The test prefix exercises the same assets below a Pages project path.
    if (process.env.TEST_SUBPATH && name.startsWith('/go-yaml/')) name = name.slice(8);
    if (name.endsWith('/')) name += 'index.html';
    const file = path.resolve(root, '.' + name);
    if (!file.startsWith(root + path.sep)) {res.writeHead(403).end(); return;}
    const real = await fs.realpath(file);
    if (!real.startsWith(root + path.sep)) {res.writeHead(403).end(); return;}
    const data = await fs.readFile(real);
    res.writeHead(200, {'Content-Type': types[path.extname(file)] || 'application/octet-stream', 'Cache-Control': 'no-store'});
    res.end(req.method === 'HEAD' ? undefined : data);
  } catch {res.writeHead(404).end('Not found');}
});
server.on('error', error => {console.error(error.message); process.exitCode = 1;});
server.listen(port, host, () => console.log(`Serving http://${host}:${port}`));
