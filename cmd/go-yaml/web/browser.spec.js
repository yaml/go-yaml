import {test, expect} from '../../../.cache/web/node_modules/@playwright/test/index.mjs';

const screen = page => page.evaluate(() => window.yamlBrowser.screen());
const action = (page, name, text = '') => page.evaluate(([name, text]) => window.yamlAction(name, text), [name, text]);
const key = (page, text) => page.evaluate(text => window.yamlInput(text), text);
const sessionKey = 'go-yaml:/go-yaml/:session';
async function open(page) {
  await page.goto('/go-yaml/');
  await expect.poll(() => page.evaluate(() => window.yamlBrowser?.screen() || '')).toContain('OUTPUT-1');
}
async function editSession(page, source) {
  await action(page, 'settings');
  await expect(page.locator('#editor-dialog')).toBeVisible();
  // Use the editor's public DOM input, with Vim select-all replacement.
  await page.locator('#editor-mode').selectOption('vim');
  await page.locator('.cm-content').click();
  await page.keyboard.press('Escape');
  await page.keyboard.type('ggVG');
  await page.keyboard.type('c');
  await page.keyboard.insertText(source);
  await page.locator('#apply').click();
  await expect(page.locator('#editor-dialog')).not.toBeVisible();
}

test('shared CLI, processing, editor, persistence and tab rendering', async ({page}) => {
  const errors = []; page.on('pageerror', error => errors.push(error.message));
  await open(page);
  await key(page, '\x0c'); // clear
  await action(page, 'paste', 'a:\n\tb: 123\n');
  await expect.poll(() => screen(page)).toContain('⟶');
  await key(page, '\x16');
  await expect(page.locator('#editor-dialog')).toBeVisible();
  await page.locator('#cancel').click();
  await editSession(page, 'layout: columns\nlive: true\ninput: "a: b\\n"\noutputs:\n  1:\n    format: yaml\n  2:\n    format: json-pretty\n');
  await expect.poll(() => screen(page)).toContain('"a": "b"');
  await page.reload();
  await expect(page.locator('#status')).toBeEmpty();
  await expect.poll(() => screen(page)).toContain('"a": "b"');
  await page.setViewportSize({width: 1100, height: 720});
  await expect.poll(() => screen(page)).toContain('OUTPUT-2');
  expect(await page.evaluate(() => localStorage.getItem('go-yaml:/go-yaml/:session'))).toContain('plugins: {}');
  expect(errors).toEqual([]);
});

test('invalid edits and unsupported plugin settings', async ({page}) => {
  await open(page);
  await editSession(page, 'layout: columns\nlive: true\ninput: "a: b\\n"\noutputs:\n  1:\n    plugins:\n      alias-data:\n        file: missing.yaml\n    format: yaml\n');
  await expect.poll(() => screen(page)).toContain('file is unavailable');
  await action(page, 'settings');
  await page.locator('#editor-mode').selectOption('vim');
  await page.locator('.cm-content').click();
  await page.keyboard.press('Escape'); await page.keyboard.type('ggVGc');
  await page.keyboard.insertText('outputs: ['); await page.locator('#apply').click();
  await expect(page.locator('#editor-error')).not.toBeEmpty();
  await expect(page.locator('#editor-dialog')).toBeVisible();
  await page.locator('#cancel').click();
  expect(await page.evaluate(key => localStorage.getItem(key), sessionKey)).toContain('file: missing.yaml');
});

test('browser shortcut routing', async ({page}) => {
  await open(page);
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.evaluate(() => navigator.clipboard.writeText('pasted_text'));
  await page.locator('.xterm-helper-textarea').focus();
  await page.keyboard.press('Control+v');
  await expect(page.locator('#editor-dialog')).not.toBeVisible();
  await expect.poll(() => screen(page)).toContain('pasted_text');
  await editSession(page, 'layout: columns\nlive: true\ninput: keep me\noutputs:\n  1:\n    format: yaml\n  2:\n    format: json-pretty\n');
  await page.locator('.xterm-helper-textarea').focus();
  await page.keyboard.press('Control+l');
  await expect.poll(() => page.evaluate(key => localStorage.getItem(key), sessionKey)).toContain('layout: columns');
  await expect.poll(() => screen(page)).not.toContain('keep me');
  await page.keyboard.type('focused: input');
  await expect.poll(() => screen(page)).toContain('focused: input');
  await page.getByRole('button', {name: 'Next layout', exact: true}).click();
  await expect.poll(() => page.evaluate(key => localStorage.getItem(key), sessionKey)).not.toContain('layout: columns');
  await page.locator('.xterm-helper-textarea').focus();
  await page.keyboard.press('Control+c');
  await page.keyboard.press('Control+c');
  await expect(page.locator('#resume')).not.toBeVisible();
  await page.getByRole('button', {name: 'Open pane in editor', exact: true}).click();
  await expect(page.locator('#editor-dialog')).toBeVisible();
  await page.locator('#cancel').click();
  await expect(page.getByRole('button', {name: 'Give output to input'})).toHaveCount(0);
  await page.getByRole('button', {name: 'Help', exact: true}).click();
  await expect(page.getByRole('dialog', {name: 'go-yaml Broswer CLI Guide'})).toBeVisible();
  await expect(page.locator('#help-dialog')).toContainText('Save and exchange sessions');
  await page.keyboard.press('Escape');
  await expect(page.locator('#help-dialog')).not.toBeVisible();
  await expect(page.locator('.xterm-helper-textarea')).toBeFocused();
  await page.keyboard.press('Control+h');
  await expect.poll(() => screen(page)).toContain('Browser-reserved');
  await key(page, '\x1b');
  await expect(page.getByRole('button', {name: 'Save and quit', exact: true})).toHaveCount(0);
  await page.locator('.xterm-helper-textarea').focus();
  await page.keyboard.press('Control+q');
  await page.getByRole('button', {name: 'Open pane in editor', exact: true}).click();
  await expect(page.locator('#editor-dialog')).toBeVisible();
  await page.locator('#cancel').click();
});

test('Wasm output matches the native CLI and cancelled jobs cannot win', async ({page}, testInfo) => {
  const {execFileSync} = await import('node:child_process');
  const path = await import('node:path');
  const binary = path.resolve(`.cache/web/native-${testInfo.workerIndex}`);
  execFileSync('go', ['build', '-o', binary, './cmd/go-yaml'], {
    env: {...process.env, GOWORK: path.resolve('.cache/cli-work/go.work')},
  });
  await open(page);
  const cases = ['-y', '-Y', '-j', '-J', '-t', '-T', '-e', '-E', '-n', '-N'].map(flag => ({args: [flag], input: '---\na: &x [1, two]\nb: *x\n---\nc: 3\n'}));
  cases.push(
    {args: ['-y', '-o', 'indent=4,explicit-start'], input: 'a: {b: c}\n'},
    {args: ['-y', '--plugin', '{alias-data: {data: {name: value}}}'], input: 'a: *name\n'},
    {args: ['-y', '--plugin', '{tab-indent: {mode: tabs}}'], input: 'a:\n\tb: c\n'},
    {args: ['-y', '--plugin', 'merge-key'], input: 'a: &x {b: c}\nd: {<<: *x}\n'},
    {args: ['-y', '--plugin', 'yaml-parser=go-yaml'], input: 'a: b\n'},
    {args: ['-J', '--type', 'map[string]string'], input: 'a: b\n'},
  );
  for (const sample of cases) {
    const expected = execFileSync(binary, sample.args, {input: sample.input, encoding: 'utf8'});
    const result = await page.evaluate(sample => window.yamlBrowser.run(99, sample.input, JSON.stringify(sample.args), 42), sample);
    expect(result.error, JSON.stringify(sample.args)).toBe('');
    expect(result.text, JSON.stringify(sample.args)).toBe(expected);
  }
  for (const args of [['-y'], ['-y', '--plugin', '{loader-limits: {depth: 1}}'], ['-y', '--plugin', '{error-format: {v3: {}}}']]) {
    const input = args.length === 1 ? 'a: [' : '[[[a]]]';
    const result = await page.evaluate(({args, input}) => window.yamlBrowser.run(99, input, JSON.stringify(args), 43), {args, input});
    if (args.join('').includes('error-format')) expect(result.error).toBe('');
    else expect(result.error).not.toBe('');
  }
  const result = await page.evaluate(async () => {
    const obsolete = window.yamlBrowser.run(99, 'a: old\n', '["-y"]', 100);
    const current = window.yamlBrowser.run(99, 'a: current\n', '["-y"]', 101);
    window.yamlBrowser.cancelRun(99, 100);
    return [await obsolete, await current];
  });
  expect(result[0].error).toBe('Cancelled');
  expect(result[1].text).toBe('a: current\n');
});

test('storage failures do not prevent processing and clipboard fallback works', async ({page}) => {
  await page.addInitScript(() => {
    Storage.prototype.setItem = () => {throw new Error('storage denied');};
    Object.defineProperty(navigator, 'clipboard', {value: {readText: () => Promise.reject(new Error('denied')), writeText: () => Promise.reject(new Error('denied'))}});
  });
  await open(page);
  await key(page, '\x0c'); await action(page, 'paste', 'a: still works\n');
  await expect.poll(() => screen(page)).toContain('still works');
  await expect(page.locator('#status')).toContainText('could not be saved');
  await action(page, 'copy');
  await expect(page.locator('#editor-dialog')).toBeVisible();
  await expect(page.locator('#apply')).toBeHidden();
  await page.locator('#cancel').click();

});

test('Vim save and discard commands and CLI command preview', async ({page}) => {
  await open(page);
  await key(page, '\x16');
  await page.locator('#editor-mode').selectOption('vim');
  await page.locator('.cm-content').click();
  await page.keyboard.press('Escape'); await page.keyboard.type('ggVGc');
  await page.keyboard.insertText('vim: saved\n');
  await page.keyboard.press('Escape'); await page.keyboard.type(':wq'); await page.keyboard.press('Enter');
  await expect(page.locator('#editor-dialog')).not.toBeVisible();
  await expect.poll(() => screen(page)).toContain('vim: saved');
  await key(page, '\x16'); await page.locator('.cm-content').click();
  await page.keyboard.press('Escape'); await page.keyboard.type('ggVGc'); await page.keyboard.insertText('discarded: true\n');
  await page.keyboard.press('Escape'); await page.keyboard.type(':q'); await page.keyboard.press('Enter');
  await expect(page.locator('#editor-error')).toContainText('Unsaved changes');
  await page.keyboard.type(':q!'); await page.keyboard.press('Enter');
  await expect(page.locator('#editor-dialog')).not.toBeVisible();
  await key(page, '\x13');
  await expect.poll(() => screen(page)).toContain('go-yaml');
});

test('six-pane focus and mouse buttons use the shared TUI', async ({page}) => {
  await open(page);
  const outputs = Array.from({length: 6}, (_, i) => `  ${i + 1}:\n    format: ${i % 2 ? 'json-pretty' : 'yaml'}\n`).join('');
  await editSession(page, `layout: grid\nlive: true\ninput: "key: value\\n"\noutputs:\n${outputs}`);
  await expect.poll(() => screen(page)).toContain('OUTPUT-6');
  await expect.poll(async () => ((await screen(page)).match(/key: value/g) || []).length).toBe(4);
  await expect.poll(async () => ((await screen(page)).match(/"key": "value"/g) || []).length).toBe(3);
  for (let i = 1; i <= 6; i++) {
    await key(page, `\x10${i}\x16`);
    await expect(page.locator('#editor-dialog')).toBeVisible();
    await expect(page.locator('#apply')).toBeHidden();
    await expect(page.locator('.cm-content')).toContainText(i % 2 ? 'key: value' : '"key": "value"');
    await page.locator('#cancel').click();
  }
  await key(page, '\x100\x16');
  await expect(page.locator('#apply')).toBeVisible();
  await page.locator('#cancel').click();
  const target = await page.evaluate(() => {
    const line = window.yamlBrowser.screen().split('\n')[0];
    const rect = document.querySelector('.xterm-screen').getBoundingClientRect();
    const measure = document.querySelector('.xterm-char-measure-element');
    const cell = measure.getBoundingClientRect();
    return {x: rect.left + (line.indexOf('[Help]') + 2) * cell.width / measure.textContent.length, y: rect.top + cell.height / 2};
  });
  await page.mouse.click(target.x, target.y);
  await expect.poll(() => screen(page)).toContain('Shortcut keys:');
});

test('editor defaults to Normal and remembers mode without losing edits', async ({page}) => {
  await open(page);
  await key(page, '\x16');
  await expect(page.locator('#editor-mode')).toHaveValue('normal');
  await page.locator('.cm-content').click();
  await page.keyboard.press('Control+a');
  await page.keyboard.insertText('mode: normal\n');
  await page.locator('#editor-mode').selectOption('vim');
  await expect(page.locator('.cm-content')).toContainText('mode: normal');
  await page.locator('#editor-mode').selectOption('normal');
  await expect(page.locator('.cm-content')).toContainText('mode: normal');
  await page.locator('#apply').click();
  await expect.poll(() => screen(page)).toContain('mode: normal');
  await key(page, '\x16');
  await page.locator('#editor-mode').selectOption('vim');
  await page.locator('#cancel').click();
  await page.reload();
  await expect.poll(() => screen(page)).toContain('OUTPUT-1');
  await key(page, '\x16');
  await expect(page.locator('#editor-mode')).toHaveValue('vim');
  await page.locator('#editor-mode').selectOption('normal');
  await page.locator('#cancel').click();
  await page.reload();
  await expect.poll(() => screen(page)).toContain('OUTPUT-1');
  await key(page, '\x16');
  await expect(page.locator('#editor-mode')).toHaveValue('normal');
});

test('portrait panes and full-screen options close button', async ({page}) => {
  await page.setViewportSize({width: 390, height: 844});
  await open(page);
  await expect.poll(() => screen(page)).toContain('INPUT');
  await expect.poll(() => screen(page)).not.toContain('OUTPUT-2');
  await page.getByRole('button', {name: 'Option settings', exact: true}).click();
  await expect.poll(() => screen(page)).toMatch(/OPTIONS(?: OUTPUT-\d)? +\[Close\]/);
  await expect.poll(() => screen(page)).not.toContain('OUTPUT-1');
  const target = await page.evaluate(() => {
    const rect = document.querySelector('.xterm-screen').getBoundingClientRect();
    const measure = document.querySelector('.xterm-char-measure-element');
    const cell = measure.getBoundingClientRect();
    const column = window.yamlBrowser.screen().split('\n')[2].indexOf('[Close]');
    return {x: rect.left + (column + 3) * cell.width / measure.textContent.length, y: rect.top + 2.5 * cell.height};
  });
  await page.mouse.click(target.x, target.y);
  await expect.poll(() => screen(page)).toContain('INPUT');
  await expect.poll(() => screen(page)).toContain('OUTPUT-1');
  await expect.poll(() => screen(page)).not.toContain('[Close]');
  const outputTitle = await page.evaluate(() => {
    const lines = window.yamlBrowser.screen().split('\n');
    const row = lines.findIndex(line => line.includes('[OUTPUT-1'));
    const rect = document.querySelector('.xterm-screen').getBoundingClientRect();
    const measure = document.querySelector('.xterm-char-measure-element');
    const cell = measure.getBoundingClientRect();
    return {x: rect.left + 4 * cell.width / measure.textContent.length, y: rect.top + (row + .5) * cell.height};
  });
  await page.mouse.click(outputTitle.x, outputTitle.y);
  await expect.poll(() => screen(page)).toContain('Select:');
  await key(page, '\x1b[B\r');
  await expect.poll(() => screen(page)).toContain('[OUTPUT-2');
  await expect.poll(() => screen(page)).not.toContain('[OUTPUT-1');
  await page.setViewportSize({width: 844, height: 390});
  await expect.poll(async () => (await screen(page)).split('\n').some(line => line.includes('INPUT') && line.includes('[OUTPUT-2'))).toBe(true);
  await page.getByRole('button', {name: 'Option settings', exact: true}).click();
  await expect.poll(() => screen(page)).toMatch(/OPTIONS(?: OUTPUT-\d)? +\[Close\]/);
  await expect.poll(() => screen(page)).not.toContain('[OUTPUT-2');
  await key(page, '\x1b');
  await expect.poll(() => screen(page)).toContain('[OUTPUT-2');


  await page.setViewportSize({width: 1400, height: 900});
  await expect.poll(() => screen(page)).toContain('OUTPUT-2');
});

test('share links load across browser and native conversions', async ({page}) => {
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
  await open(page);
  await editSession(page, 'layout: columns\nlive: true\ninput: "who: *USER\\n"\noutputs:\n  1:\n    plugins:\n      alias-data:\n        env: true\n    format: yaml\n');
  await expect.poll(() => screen(page)).toContain('who: yaml');
  await action(page, 'share');
  await expect.poll(() => screen(page)).toContain('Session URL copied...');
  await expect.poll(() => screen(page)).toContain('OUTPUT-1');
  const link = await page.evaluate(() => navigator.clipboard.readText());
  expect(link).toContain('#session=v1.');
  await page.goto('about:blank');
  await page.goto(link);
  await expect.poll(() => new URL(page.url()).hash).toBe('');
  expect(new URL(page.url()).searchParams.has('refresh')).toBe(false);
  await page.reload();
  await expect.poll(() => screen(page)).toContain('who: yaml');
  const {execFileSync} = await import('node:child_process');
  const native = '.cache/web/share-native';
  execFileSync('go', ['build', '-o', native, './cmd/go-yaml'], {env: {...process.env, GOWORK: process.cwd() + '/.cache/cli-work/go.work'}});
  const {inflateSync} = await import('node:zlib');
  const yaml = inflateSync(Buffer.from(new URL(link).hash.split('v1.')[1], 'base64url')).toString();
  expect(yaml).toContain('*USER');
  const shared = execFileSync(native, ['--share', '-'], {input: yaml, encoding: 'utf8'}).trim();
  const nativeLink = new URL(link).origin + '/go-yaml/' + new URL(shared).search + new URL(shared).hash;
  await page.goto('/go-yaml/');
  await expect.poll(() => screen(page)).toContain('OUTPUT-1');
  await page.goto(nativeLink);
  await expect.poll(() => new URL(page.url()).hash).toBe('');
  expect(new URL(page.url()).searchParams.has('refresh')).toBe(false);
  await action(page, 'paste', nativeLink);
  await expect.poll(() => screen(page)).toContain('who: yaml');
});

test('runtime assets use one build version', async ({page}) => {
  const assets = [];
  page.on('request', request => {
    const url = new URL(request.url());
    if (/\.(js|css|wasm)$/.test(url.pathname)) assets.push(url);
  });
  await open(page);
  await expect.poll(() => assets.some(url => url.pathname.endsWith('/worker.js'))).toBe(true);
  await expect.poll(() => assets.some(url => url.pathname.endsWith('/worker.wasm'))).toBe(true);
  const versions = new Set(assets.map(url => url.searchParams.get('v')));
  expect(versions.size).toBe(1);
  expect([...versions][0]).toMatch(/^[a-f0-9]{20}$/);
});

test('repository title opens the build repository in a new tab', async ({page}) => {
  await page.context().route('https://github.com/**', route => route.fulfill({body: '<title>Repository</title>', contentType: 'text/html'}));
  await open(page);
  const link = page.getByRole('link', {name: 'go-yaml repository'});
  await expect(link).toBeVisible();
  await expect(link).toHaveAttribute('href', /^https:\/\/github\.com\/[\w.-]+\/[\w.-]+$/);
  const destination = await link.getAttribute('href');
  const opened = page.waitForEvent('popup');
  await link.click();
  const popup = await opened;
  await popup.waitForLoadState();
  expect(popup.url()).toBe(destination);
  await expect.poll(() => screen(page)).toContain('OUTPUT-1');
  await popup.close();
});

test('editor inserts literal tabs and displays arrows in both modes', async ({page}) => {
  await open(page);
  for (const mode of ['normal', 'vim']) {
    await page.getByRole('button', {name: 'Open pane in editor', exact: true}).click();
    await page.locator('#editor-mode').selectOption('normal');
    await page.locator('.cm-content').click();
    await page.keyboard.press('Control+a');
    await page.keyboard.insertText('a:\n');
    await page.locator('#editor-mode').selectOption(mode);
    if (mode === 'vim') {
      await page.keyboard.press('Escape');
      await page.keyboard.press('Tab');
      await expect(page.locator('.cm-hardTab')).toHaveCount(0);
      await page.keyboard.type('GA');
    }
    await page.keyboard.press('Tab');
    await page.keyboard.insertText('b: value');
    await expect(page.locator('.cm-hardTab')).toHaveCount(1);
    expect(await page.locator('.cm-hardTab').evaluate(el => getComputedStyle(el, '::before').content)).toBe('"⟶"');
    await page.locator('#apply').click();
    await expect.poll(() => page.evaluate(() => localStorage.getItem('go-yaml:/go-yaml/:session'))).toContain('\tb: value');
  }
});

test('mobile viewport keeps toolbar and terminal header visible', async ({browser}) => {
  const context = await browser.newContext({viewport: {width: 390, height: 844}, isMobile: true, hasTouch: true});
  const page = await context.newPage();
  try {
    await page.goto('http://127.0.0.1:8017/go-yaml/');
    await expect.poll(() => screen(page)).toContain('OUTPUT-1');
    const inputTarget = await page.locator('.xterm-screen').boundingBox();
    await page.touchscreen.tap(inputTarget.x + 80, inputTarget.y + 60);
    await expect(page.locator('.xterm-helper-textarea')).toHaveJSProperty('readOnly', false);
    await page.evaluate(() => window.scrollTo(0, 100));
    await expect.poll(() => page.locator('header').evaluate(el => el.getBoundingClientRect().top >= window.visualViewport.offsetTop)).toBe(true);
    await expect(page.getByRole('button', {name: 'Help', exact: true})).toBeInViewport();
    await expect(page.getByRole('link', {name: 'go-yaml repository'})).toBeInViewport();
    await page.setViewportSize({width: 390, height: 420});
    await page.locator('.xterm-helper-textarea').evaluate(el => {
      el.style.top = '2000px';
      el.style.left = '2000px';
    });
    await expect.poll(() => page.locator('.xterm-helper-textarea').evaluate(el => {
      const rect = el.getBoundingClientRect();
      return rect.top >= 0 && rect.bottom <= window.visualViewport.height;
    })).toBe(true);
    await page.keyboard.insertText('x');
    await expect.poll(() => screen(page)).toContain('x');

    await expect(page.getByRole('button', {name: 'Help', exact: true})).toBeInViewport();
    await expect.poll(() => screen(page)).toContain('OUTPUT-1');
  } finally {await context.close();}
});


test('clipboard notice fades and preserves newer messages', async ({page}) => {
  await open(page);
  await page.evaluate(() => window.yamlBrowser.status('Copied'));
  await expect(page.locator('#status')).toHaveText('Copied');
  await expect(page.locator('#status')).toBeEmpty({timeout: 4000});
  await page.evaluate(() => {
    window.yamlBrowser.status('Copied');
    window.yamlBrowser.status('Newer message');
  });
  await page.waitForTimeout(2500);
  await expect(page.locator('#status')).toHaveText('Newer message');
  await expect(page.locator('#status')).toHaveCSS('opacity', '1');
});

test('vertical touch swipes scroll the starting output pane', async ({page}) => {
  await page.setViewportSize({width: 390, height: 844});
  await open(page);
  const content = Array.from({length: 80}, (_, i) => `- row${String(i).padStart(3, '0')}`).join('\n') + '\n';
  await editSession(page, `layout: columns\nlive: true\ninput: ${JSON.stringify(content)}\noutputs:\n  1:\n    format: yaml\n`);
  await expect.poll(() => screen(page)).toContain('[OUTPUT-1');
  await expect.poll(async () => (await screen(page)).split('[OUTPUT-1')[1]).toContain('row000');
  const before = await screen(page);
  await page.evaluate(() => {
    const el = document.querySelector('.xterm-screen');
    const rect = el.getBoundingClientRect();
    const lines = window.yamlBrowser.screen().split('\n');
    const outputRow = lines.findIndex(line => line.includes('[OUTPUT-1'));
    const x = rect.left + 100;
    const y = rect.top + (outputRow + 4) * rect.height / lines.length;
    const send = (type, cy, ending = false) => {
      const touch = new Touch({identifier: 1, target: el, clientX: x, clientY: cy});
      el.dispatchEvent(new TouchEvent(type, {bubbles: true, cancelable: true, touches: ending ? [] : [touch], changedTouches: [touch]}));
    };
    send('touchstart', y);
    send('touchmove', y - 180);
    send('touchend', y - 180, true);
  });
  await expect.poll(async () => (await screen(page)).split('[OUTPUT-1')[1]).not.toContain('row000');
  const after = await screen(page);
  expect(after.split('[OUTPUT-1')[0]).toBe(before.split('[OUTPUT-1')[0]);
  expect(after.split('[OUTPUT-1')[1]).not.toContain('row000');
});

test('desktop options overlay dismisses on outside click', async ({page}) => {
  await open(page);
  const before = await screen(page);
  await page.getByRole('button', {name: 'Option settings', exact: true}).click();
  await expect.poll(() => screen(page)).toContain('[Close]');
  const box = await page.locator('.xterm-screen').boundingBox();
  await page.mouse.click(box.x + 2, box.y + 60);
  await expect.poll(() => screen(page)).not.toContain('[Close]');
  await expect.poll(() => screen(page)).toContain('INPUT');
  expect((await screen(page)).split('\n')[2]).toBe(before.split('\n')[2]);
  await page.getByRole('button', {name: 'Help', exact: true}).click();
  await expect(page.locator('#help-dialog')).toBeVisible();
  await page.mouse.click(1, 1);
  await expect(page.locator('#help-dialog')).not.toBeVisible();
});

test('phone navigation keeps terminal keyboard disabled', async ({browser}) => {
  const context = await browser.newContext({
    viewport: {width: 390, height: 844}, isMobile: true, hasTouch: true,
    baseURL: 'http://127.0.0.1:8017',
  });
  const page = await context.newPage();
  try {
    await open(page);
    const textarea = page.locator('.xterm-helper-textarea');
    await expect(textarea).toHaveJSProperty('readOnly', true);
    let box = await page.locator('.xterm-screen').boundingBox();
    await page.touchscreen.tap(box.x + 80, box.y + 60);
    await expect(textarea).toHaveJSProperty('readOnly', false);
    await page.keyboard.insertText('phone-input');
    await expect.poll(() => screen(page)).toContain('phone-input');
    await page.getByRole('button', {name: 'Option settings', exact: true}).tap();
    await expect.poll(() => screen(page)).toContain('[Close]');
    await expect(textarea).toHaveJSProperty('readOnly', true);
    await key(page, '\x1b');
    box = await page.locator('.xterm-screen').boundingBox();
    await page.touchscreen.tap(box.x + 80, box.y + box.height * .75);
    await expect(textarea).toHaveJSProperty('readOnly', true);
  } finally {await context.close();}
});

test('phone maximize expands and restores the focused pane', async ({page}) => {
  await open(page);
  for (const size of [{width: 390, height: 844}, {width: 844, height: 390}]) {
    await page.setViewportSize(size);
    await key(page, '\x10' + '0');
    const maximize = page.getByRole('button', {name: 'Maximize pane', exact: true});
    await maximize.click();
    await expect.poll(() => screen(page)).toContain('INPUT');
    await expect.poll(() => screen(page)).not.toContain('[OUTPUT-1');
    await maximize.click();
    await expect.poll(() => screen(page)).toContain('[OUTPUT-1');
    await key(page, '\x10' + '1');
    await maximize.click();
    await expect.poll(() => screen(page)).toContain('[OUTPUT-1');
    await expect.poll(() => screen(page)).not.toContain('INPUT');
    await maximize.click();
    await expect.poll(() => screen(page)).toContain('INPUT');
  }
});

test('Tab button follows input focus and has extra spacing', async ({page}) => {
  await open(page);
  const tab = page.getByRole('button', {name: 'Insert tab', exact: true});
  await key(page, '\x10' + '0');
  await expect(tab).toBeVisible();
  await expect(tab).toHaveCSS('margin-left', '8px');
  await key(page, '\x10' + '1');
  await expect(tab).toBeHidden();
  await key(page, '\x10' + '0');
  await expect(tab).toBeVisible();
  await page.getByRole('button', {name: 'Option settings', exact: true}).click();
  await expect(tab).toBeHidden();
});

test('editor Tab button inserts a hard tab', async ({page}) => {
  await open(page);
  await page.getByRole('button', {name: 'Open pane in editor', exact: true}).click();
  await page.locator('#editor-mode').selectOption('normal');
  await page.locator('.cm-content').click();
  await page.keyboard.press('Control+a');
  await page.keyboard.insertText('a:\n');
  await page.locator('#editor-tab').click();
  await page.keyboard.insertText('b: value');
  await expect(page.locator('.cm-hardTab')).toHaveCount(1);
  await page.locator('#apply').click();
  await expect.poll(() => page.evaluate(key => localStorage.getItem(key), sessionKey)).toContain('\tb: value');
});

test('theme toggle is first and remembers light mode', async ({page}) => {
  await open(page);
  const toggle = page.getByRole('button', {name: 'Switch to light mode'});
  await expect(page.locator('#actions button').first()).toHaveAttribute('aria-label', 'Switch to light mode');
  await toggle.click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  await expect(page.locator('html')).toHaveCSS('background-color', 'rgb(250, 247, 249)');
  await page.reload();
  await expect(page.getByRole('button', {name: 'Switch to dark mode'})).toBeVisible();
  await page.getByRole('button', {name: 'Open pane in editor', exact: true}).click();
  await expect(page.locator('.cm-editor')).toHaveCSS('background-color', 'rgb(255, 255, 255)');
  await page.locator('#cancel').click();
  await page.getByRole('button', {name: 'Switch to dark mode'}).click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
});

test('command preview closes by tapping Close', async ({page}) => {
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
  for (const size of [{width: 1400, height: 900}, {width: 390, height: 844}]) {
    await page.setViewportSize(size);
    await open(page);
    await key(page, '\x0c');
    await action(page, 'paste', 'a: b');
    await page.getByRole('button', {name: 'Show CLI command', exact: true}).click();
    await expect.poll(() => screen(page)).toContain('[Close]');
    expect(await screen(page)).not.toContain('Press any key');
    const button = await page.locator('.xterm-rows span').filter({hasText: '[Close]'}).first().evaluate(el => {
      const text = el.firstChild;
      const start = text.textContent.indexOf('[Close]');
      const range = document.createRange();
      range.setStart(text, start);
      range.setEnd(text, start + 7);
      const rect = range.getBoundingClientRect();
      return {x: rect.x + rect.width / 2, y: rect.y + rect.height / 2};
    });
    await page.mouse.click(button.x, button.y);

    await expect.poll(() => screen(page)).not.toContain('[Close]');
    await expect.poll(() => screen(page)).toContain('INPUT');
    await page.getByRole('button', {name: 'Show CLI command', exact: true}).click();
    await expect.poll(() => screen(page)).toContain('[Close]');
    const bounds = await page.locator('.xterm-screen').boundingBox();
    await page.mouse.click(bounds.x + 1, bounds.y + 1);
    await expect.poll(() => screen(page)).not.toContain('[Close]');
    await expect.poll(() => screen(page)).toContain('INPUT');
  }
});
