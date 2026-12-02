import {test} from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import {execFileSync} from 'node:child_process';
import {publish, pagesURL} from './publish.mjs';

test('Pages publishing preserves history and CNAME and rejects failures', async () => {
  const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'yaml-pages-test-'));
  const git = (cwd, ...args) => execFileSync('git', args, {cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe']}).trim();
  try {
    const remote = path.join(dir, 'remote.git'), root = path.join(dir, 'source'), site = path.join(dir, 'site');
    for (const location of [remote, root, site]) await fs.mkdir(location);
    git(remote, 'init', '--bare', '-q'); git(root, 'init', '-q');
    git(root, 'config', 'user.name', 'Pages Test'); git(root, 'config', 'user.email', 'pages@example.invalid');
    await fs.writeFile(path.join(root, 'source'), 'source'); git(root, 'add', '.'); git(root, 'commit', '-qm', 'Initial source for test');
    git(root, 'remote', 'add', 'origin', remote);
    for (const file of ['index.html', 'ui.wasm', 'worker.wasm', '.nojekyll', 'stale.js']) await fs.writeFile(path.join(site, file), file);
    const initial = git(root, 'rev-parse', 'HEAD');
    await publish({root, site});
    const first = git(remote, 'rev-parse', 'gh-pages');
    assert.equal(await publish({root, site}), 'Site is unchanged');
    const checkout = path.join(dir, 'pages'); git(dir, 'clone', '-q', '-b', 'gh-pages', remote, checkout);
    git(checkout, 'config', 'user.name', 'Pages Test'); git(checkout, 'config', 'user.email', 'pages@example.invalid');
    await fs.writeFile(path.join(checkout, 'CNAME'), 'yaml.example.invalid');
    git(checkout, 'add', 'CNAME'); git(checkout, 'commit', '-qm', 'Configure test custom domain'); git(checkout, 'push', '-q');
    await fs.rm(path.join(site, 'stale.js')); await fs.writeFile(path.join(site, 'index.html'), 'updated');
    assert.match(await publish({root, site}), /\nhttps:\/\/yaml\.example\.invalid\/$/);
    assert.equal(await publish({root, site}), 'Site is unchanged\nhttps://yaml.example.invalid/');
    assert.equal(git(remote, 'show', 'gh-pages:CNAME'), 'yaml.example.invalid');
    assert.equal(git(remote, 'show', 'gh-pages:index.html'), 'updated');
    assert.throws(() => git(remote, 'show', 'gh-pages:stale.js'));
    git(remote, 'merge-base', '--is-ancestor', first, 'gh-pages');
    assert.equal(git(root, 'rev-parse', 'HEAD'), initial); assert.equal(git(root, 'status', '--porcelain'), '');
    await assert.rejects(publish({root, site, remote: 'missing'}));
    // Simulate a rejected publication without contacting any external service.
    const hook = path.join(remote, 'hooks/pre-receive');
    await fs.writeFile(hook, '#!/bin/sh\nexit 1\n', {mode: 0o755});
    await fs.writeFile(path.join(site, 'index.html'), 'rejected');
    await assert.rejects(publish({root, site}));
    assert.equal(git(remote, 'show', 'gh-pages:index.html'), 'updated');
  } finally {await fs.rm(dir, {recursive: true, force: true});}
});

test('Pages publishing accepts environment identities without user.name', async () => {
  const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'yaml-pages-identity-'));
  const identity = {
    GIT_AUTHOR_NAME: 'Pages Author', GIT_AUTHOR_EMAIL: 'author@example.invalid',
    GIT_COMMITTER_NAME: 'Pages Committer', GIT_COMMITTER_EMAIL: 'committer@example.invalid',
    GIT_CONFIG_NOSYSTEM: '1', GIT_CONFIG_GLOBAL: path.join(dir, 'empty-config'),
  };
  const previous = Object.fromEntries(Object.keys(identity).map(key => [key, process.env[key]]));
  const git = (cwd, ...args) => execFileSync('git', args, {cwd, encoding: 'utf8'}).trim();
  try {
    Object.assign(process.env, identity);
    await fs.writeFile(identity.GIT_CONFIG_GLOBAL, '');
    const root = path.join(dir, 'source'), remote = path.join(dir, 'remote.git'), site = path.join(dir, 'site');
    for (const location of [root, remote, site]) await fs.mkdir(location);
    git(remote, 'init', '--bare', '-q'); git(root, 'init', '-q');
    git(root, 'commit', '--allow-empty', '-qm', 'Initial source for test');
    git(root, 'remote', 'add', 'origin', remote);
    assert.throws(() => git(root, 'config', '--get', 'user.name'));
    for (const name of ['index.html', 'ui.wasm', 'worker.wasm', '.nojekyll']) await fs.writeFile(path.join(site, name), name);
    await publish({root, site});
    assert.equal(git(remote, 'log', '-1', '--format=%an <%ae>|%cn <%ce>', 'gh-pages'),
      'Pages Author <author@example.invalid>|Pages Committer <committer@example.invalid>');
  } finally {
    for (const [key, value] of Object.entries(previous)) {
      if (value === undefined) delete process.env[key]; else process.env[key] = value;
    }
    await fs.rm(dir, {recursive: true, force: true});
  }
});


test('Pages URLs follow GitHub remotes and custom domains', () => {
  assert.equal(pagesURL('git@github.com:yaml/go-yaml'), 'https://yaml.github.io/go-yaml/');
  assert.equal(pagesURL('https://github.com/ingydotnet/go-yaml.git'), 'https://ingydotnet.github.io/go-yaml/');
  assert.equal(pagesURL('ssh://git@github.com/demo/demo.github.io.git'), 'https://demo.github.io/');
  assert.equal(pagesURL('git@github.com:yaml/go-yaml', 'yaml.example.org\n'), 'https://yaml.example.org/');
  assert.equal(pagesURL('/tmp/local.git'), '');
});
