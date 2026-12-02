import {createHash} from 'node:crypto';
import fs from 'node:fs/promises';
import path from 'node:path';
import {execFileSync} from 'node:child_process';
import {fileURLToPath} from 'node:url';

const source = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(source, '../../..');
const cache = path.join(root, '.cache/web');
const site = path.join(cache, 'site');
let repositoryURL = 'https://github.com/yaml/go-yaml';
try {
  const remote = execFileSync('git', ['remote', 'get-url', 'origin'], {cwd: root, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore']}).trim();
  const match = /^(?:git@github\.com:|https:\/\/github\.com\/|ssh:\/\/git@github\.com\/)([\w.-]+)\/([\w.-]+?)(?:\.git)?\/?$/.exec(remote);
  if (match) repositoryURL = `https://github.com/${match[1]}/${match[2]}`;
} catch {}

const go = (args, env = {}) => execFileSync('go', args, {
  cwd: root, encoding: 'utf8', env: {...process.env, ...env},
});
const workspace = path.join(root, '.cache/cli-work/go.work');
await fs.mkdir(cache, {recursive: true});
async function writableDirectories(dir) {
  try {await fs.chmod(dir, 0o755);} catch (error) {if (error.code === 'ENOENT') return; throw error;}
  for (const entry of await fs.readdir(dir, {withFileTypes: true})) {
    if (entry.isDirectory()) await writableDirectories(path.join(dir, entry.name));
  }
}
const replacements = [];
for (const [module, addition] of [
  ['github.com/charmbracelet/bubbletea', 'tty_js.go'],
  ['github.com/atotto/clipboard', 'clipboard_js.go'],
]) {
  const info = JSON.parse(go(['list', '-m', '-json', module], {GOWORK: workspace}));
  const target = path.join(cache, 'deps', `${path.basename(module)}-${info.Version}`);
  await writableDirectories(target);
  await fs.rm(target, {recursive: true, force: true});
  await fs.cp(info.Dir, target, {recursive: true});
  await writableDirectories(target);
  await fs.copyFile(path.join(source, 'compat', addition + '.in'), path.join(target, addition));
  replacements.push(`replace ${module} => ${JSON.stringify(target)}`);
}
const version = go(['env', 'GOVERSION']).trim().replace(/^go/, '');
const work = path.join(cache, 'go.work');
await fs.writeFile(work, `go ${version}\nuse (\n${JSON.stringify(root)}\n${JSON.stringify(path.join(root, 'cmd/go-yaml'))}\n)\n${replacements.join('\n')}\n`);
// Build in a staging directory; never serve or publish partial artifacts.
const staging = await fs.mkdtemp(path.join(cache, 'build-'));
try {
  for (const entry of ['ui', 'worker']) {
    go(['build', '-trimpath', '-ldflags=-s -w', '-o', path.join(staging, `${entry}.wasm`),
      `./cmd/go-yaml/web/${entry}`], {GOWORK: work, GOOS: 'js', GOARCH: 'wasm'});
  }
  const goroot = go(['env', 'GOROOT']).trim();
  await fs.copyFile(path.join(goroot, 'lib/wasm/wasm_exec.js'), path.join(staging, 'wasm_exec.js'));
  const {build} = await import(path.join(cache, 'node_modules/esbuild/lib/main.js'));
  await build({entryPoints: [path.join(source, 'app.js'), path.join(source, 'worker.js')],
    bundle: true, format: 'esm', define: {__BUILD_ID__: JSON.stringify('__GO_YAML_BUILD_ID__'), __REPOSITORY_URL__: JSON.stringify(repositoryURL)}, outdir: staging, minify: true,
    nodePaths: [path.join(cache, 'node_modules')], legalComments: 'linked'});
  for (const name of ['index.html', 'style.css']) {
    await fs.copyFile(path.join(source, name), path.join(staging, name));
  }
  const notices = [await fs.readFile(path.join(root, 'LICENSE'), 'utf8')];
  const entries = await fs.readdir(path.join(cache, 'node_modules'), {withFileTypes: true});
  const packages = [];
  for (const entry of entries) {
    if (entry.name.startsWith('.')) continue;
    const dir = path.join(cache, 'node_modules', entry.name);
    if (entry.name.startsWith('@')) {
      for (const child of await fs.readdir(dir)) packages.push(path.join(dir, child));
    } else packages.push(dir);
  }
  for (const dir of packages) {
    for (const name of await fs.readdir(dir)) {
      if (/^licen[cs]e(?:\.|$)/i.test(name)) {
        const file = path.join(dir, name);
        if ((await fs.stat(file)).isFile()) notices.push(`${path.basename(dir)}\n${await fs.readFile(file, 'utf8')}`);
      }
    }
  }
  // Include Go dependency licenses, including the browser compatibility copies.
  const modules = go(['list', '-m', '-json', 'all'], {GOWORK: workspace});
  for (const chunk of modules.split(/\n(?=\{)/)) {
    const info = JSON.parse(chunk);
    if (!info.Dir || info.Main) continue;
    for (const name of await fs.readdir(info.Dir)) {
      if (/^licen[cs]e(?:\.|$)/i.test(name)) {
        const file = path.join(info.Dir, name);
        if ((await fs.stat(file)).isFile()) notices.push(`${info.Path}\n${await fs.readFile(file, 'utf8')}`);
      }
    }
  }
  await fs.writeFile(path.join(staging, 'LICENSES.txt'), notices.join('\n\n'));
  await fs.writeFile(path.join(staging, '.nojekyll'), '');
  // All runtime requests carry a deterministic version for this exact build.
  const hash = createHash('sha256');
  for (const name of (await fs.readdir(staging)).sort()) {
    hash.update(name); hash.update(await fs.readFile(path.join(staging, name)));
  }
  const buildID = hash.digest('hex').slice(0, 20);
  for (const name of ['app.js', 'worker.js']) {
    const file = path.join(staging, name);
    await fs.writeFile(file, (await fs.readFile(file, 'utf8')).replaceAll('__GO_YAML_BUILD_ID__', buildID));
  }
  const html = path.join(staging, 'index.html');
  await fs.writeFile(html, (await fs.readFile(html, 'utf8')).replace(/(\.\/(?:app\.css|style\.css|wasm_exec\.js|app\.js))"/g, `$1?v=${buildID}"`));
  await fs.rm(site, {recursive: true, force: true});
  await fs.rename(staging, site);
  console.log(`Built ${site}`);
} finally {
  await fs.rm(staging, {recursive: true, force: true});
}
