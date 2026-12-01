import {defineConfig} from '../../../.cache/web/node_modules/@playwright/test/index.mjs';
import path from 'node:path';
import {fileURLToPath} from 'node:url';
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../..');
export default defineConfig({
  testDir: '.', testMatch: '*.spec.js', timeout: 45000,
  outputDir: path.join(root, '.cache/web/test-results'),
  workers: 2,
  use: {baseURL: 'http://127.0.0.1:8017', viewport: {width: 1400, height: 900}},
  projects: ['chromium', 'firefox', 'webkit'].map(browserName => ({name: browserName, use: {browserName}})),
  webServer: {command: 'node cmd/go-yaml/web/serve.mjs', cwd: root,
    env: {PORT: '8017', TEST_SUBPATH: '1'}, port: 8017, reuseExistingServer: false},
});
