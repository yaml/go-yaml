import {iconButton} from './icons.js';
import {Terminal} from '@xterm/xterm';
import {FitAddon} from '@xterm/addon-fit';
import '@xterm/xterm/css/xterm.css';
import {Compartment, EditorState} from '@codemirror/state';
import {EditorView, keymap, lineNumbers} from '@codemirror/view';
import {defaultKeymap, history, historyKeymap} from '@codemirror/commands';
import {yaml} from '@codemirror/lang-yaml';
import {vim, Vim} from '@replit/codemirror-vim';

const assetURL = name => {
  const url = new URL(name, import.meta.url);
  url.searchParams.set('v', __BUILD_ID__);
  return url;
};
const $ = id => document.getElementById(id);
const terminal = new Terminal({fontSize: 15, fontFamily: 'monospace', cursorBlink: true,
  scrollback: 0, theme: {background: '#240d20', foreground: '#eeeeee'}, allowProposedApi: false});
const fit = new FitAddon();
terminal.loadAddon(fit);
terminal.open($('terminal'));
const repositoryLink = $('repository-link');
repositoryLink.href = __REPOSITORY_URL__;
function positionRepositoryLink() {
  const rect = $('terminal').querySelector('.xterm-screen').getBoundingClientRect();
  repositoryLink.hidden = !terminal.buffer.active.getLine(0)?.translateToString(true).startsWith('go-yaml  ');
  Object.assign(repositoryLink.style, {
    left: `${rect.left}px`, top: `${rect.top}px`,
    width: `${7 * rect.width / terminal.cols}px`, height: `${rect.height / terminal.rows}px`,
  });
}
terminal.onRender(positionRepositoryLink);

let running = false;
let volatileSession;
const sessionKey = `go-yaml:${new URL('.', location.href).pathname}:session`;
const status = text => {$('status').textContent = text;};
const action = (name, text = '') => {if (running) window.yamlAction(name, text);};
const input = text => {if (running) window.yamlInput(text);};
const control = letter => input(String.fromCharCode(letter.charCodeAt(0) - 96));
const refocus = () => {if (running) terminal.focus();};
const resize = () => {fit.fit(); positionRepositoryLink(); if (running) window.yamlResize(terminal.cols, terminal.rows);};
new ResizeObserver(resize).observe($('terminal'));
terminal.onData(input);
terminal.attachCustomKeyEventHandler(event => {
  if (!running) return false;
  if (event.type === 'keydown' && event.ctrlKey && !event.altKey && !event.metaKey) {
    const key = event.key.toLowerCase();
    if (key === 'c' || key === 'n' || key === 'q' || key === 'v') return false;
    if ('ghloprst x'.replaceAll(' ', '').includes(key)) {
      event.preventDefault(); event.stopPropagation(); control(key === 'l' ? 'n' : key); return false;
    }
  }
  return true;
});

const helpButton = document.createElement('button');
iconButton(helpButton, 'help', 'Help');
helpButton.title = 'go-yaml Broswer CLI Guide';
helpButton.setAttribute('aria-haspopup', 'dialog');
helpButton.setAttribute('aria-controls', 'help-dialog');
helpButton.onclick = () => $('help-dialog').showModal();
$('help-actions').append(helpButton);
$('help-close').onclick = () => $('help-dialog').close();
$('help-dialog').addEventListener('close', () => {
  if (running) refocus(); else helpButton.focus();
});

const actions = [
  ['Clear input', 'l', 'clear'], ['Next layout', 'n', 'layout'],
  ['Option settings', 'o', 'options'],
  ['Show CLI command', 's', 'command'], ['Insert tab', 't', 'tab'],
  ['Open pane in editor', 'v', 'edit'], ['Maximize pane', 'x', 'maximize'],
];
for (const [label, key, icon] of actions) {
  const button = document.createElement('button');
  iconButton(button, icon, label, key === 'l' || key === 'v' ? '' : key === 'n' ? 'Ctrl-L' : `Ctrl-${key.toUpperCase()}`);
  button.onclick = () => {control(key); refocus();};
  $('actions').append(button);
}
iconButton($('session-menu-button'), 'menu', 'Session menu');
$('session-menu').addEventListener('beforetoggle', event => {
  if (event.newState !== 'open') return;
  const bounds = $('session-menu-button').getBoundingClientRect();
  $('session-menu').style.left = `${bounds.left}px`;
  $('session-menu').style.top = `${bounds.bottom + 4}px`;
});
for (const name of ['import', 'export']) {
  $(name).onclick = () => {
    $('session-menu').hidePopover();
    action(name);
    refocus();
  };
}

const editorModeKey = sessionKey + ':editor-mode';
let editorMode = 'normal';
try {if (localStorage.getItem(editorModeKey) === 'vim') editorMode = 'vim';} catch {}
const editorModeConfig = new Compartment();
let editor, finishEdit;
$('editor-mode').value = editorMode;
$('editor-mode').onchange = () => {
  editorMode = $('editor-mode').value;
  try {localStorage.setItem(editorModeKey, editorMode);} catch {
    $('editor-error').textContent = 'Editor mode could not be saved in this browser.';
  }
  if (editor) {
    editor.dispatch({effects: editorModeConfig.reconfigure(editorMode === 'vim' ? vim() : [])});
    editor.focus();
  }
};
function edit(kind, text, readonly, validate) {
  return new Promise(resolve => {
    $('editor-title').textContent = kind === 'preview' ? 'Pane preview' : kind === 'settings' ? 'Session settings' : kind;
    $('editor-error').textContent = '';
    $('apply').hidden = readonly;
    const original = text;
    const finish = apply => {
      const value = editor.state.doc.toString();
      if (apply && !readonly) {const error = validate(value); if (error) {$('editor-error').textContent = error; return false;}}
      editor.destroy(); editor = null; finishEdit = null; $('editor-dialog').close();
      resolve({text: value, apply: apply && !readonly}); refocus(); return true;
    };
    finishEdit = (apply, force = false) => {
      if (!apply && !force && !readonly && editor.state.doc.toString() !== original) {
        $('editor-error').textContent = 'Unsaved changes. Use :q! or Cancel to discard.'; return false;
      }
      return finish(apply);
    };
    editor = new EditorView({parent: $('editor'), state: EditorState.create({doc: text,
      extensions: [lineNumbers(), editorModeConfig.of(editorMode === 'vim' ? vim() : []), history(), keymap.of([...defaultKeymap, ...historyKeymap]), yaml(),
        EditorState.readOnly.of(readonly), EditorView.theme({}, {dark: true})]})});
    $('apply').onclick = () => finish(true);
    $('cancel').onclick = () => finish(false);
    $('editor-dialog').oncancel = event => {event.preventDefault();};
    $('editor-dialog').showModal(); editor.focus();
  });
}
Vim.defineEx('write', 'w', () => finishEdit?.(true));
Vim.defineEx('wq', 'wq', () => finishEdit?.(true));
Vim.defineEx('quit', 'q', (_cm, params) => finishEdit?.(false, params.argString?.trim() === '!'));
Vim.defineEx('xit', 'x', () => finishEdit?.(true));

function file(options, kind) {
  return new Promise(resolve => {
    const writing = kind === 'write to file';
    $('file-title').textContent = kind === 'session' ? 'Import session' : `${options ? 'Option' : 'Plugin'} settings`;
    $('file-hint').textContent = writing ? 'Select an existing file to merge, or export a new file.' : 'Select a YAML file to import.';
    $('file-new').hidden = !writing; $('file-input').value = ''; $('file-error').textContent = '';
    const finish = result => {$('file-dialog').close(); resolve(result); refocus();};
    $('file-input').onchange = async () => {
      const selected = $('file-input').files[0]; if (!selected) return;
      try {finish({text: await selected.text(), apply: true});}
      catch (error) {$('file-error').textContent = String(error);}
    };
    $('file-new').onclick = () => finish({text: '', apply: true});
    $('file-cancel').onclick = () => finish({text: '', apply: false});
    $('file-dialog').oncancel = event => {event.preventDefault(); finish({text: '', apply: false});};
    $('file-dialog').showModal();
  });
}
function download(name, text) {
  const url = URL.createObjectURL(new Blob([text], {type: 'application/yaml'}));
  const a = document.createElement('a'); a.href = url; a.download = name; a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
async function copy(text) {
  try {await navigator.clipboard.writeText(text); status('Copied');}
  catch {status('Clipboard unavailable. Select and copy the preview.'); await edit('preview', text, true, () => '');}
}

const workerModule = WebAssembly.compileStreaming(fetch(assetURL('./worker.wasm')));
// Handle preload failure even if no processing job has been requested yet.
workerModule.catch(error => status(`Unable to load processor: ${error}`));
const slots = new Map();
function cancelRun(slot, id) {
  const job = slots.get(slot);
  if (!job || (id !== undefined && job.id !== id)) return;
  job.worker?.terminate(); job.resolve({text: '', error: 'Cancelled'}); slots.delete(slot);
}
function run(slot, input, args, id) {
  cancelRun(slot);
  return new Promise(resolve => {
    const job = {id, resolve}; slots.set(slot, job);
    workerModule.then(module => {
      if (slots.get(slot) !== job) return;
      const worker = new Worker(assetURL('./worker.js')); job.worker = worker;
      worker.onerror = event => {status(event.message); finish({text: '', error: event.message});};
      const finish = result => {if (slots.get(slot) === job) {slots.delete(slot); worker.terminate(); resolve(result);}};
      worker.onmessage = ({data}) => {if (data.ready) worker.postMessage({input, args}); else finish(data);};
      worker.postMessage({module});
    }).catch(error => {if (slots.get(slot) === job) {slots.delete(slot); resolve({text: '', error: String(error)});}});
  });
}
window.addEventListener('hashchange', () => {
  if (running && location.hash.startsWith('#session=')) action('paste', location.href);
});
window.yamlBrowser = {
  shareLoaded: link => {
    if (location.href === link && location.hash.startsWith('#session=')) {
      const clean = new URL(location.href);
      clean.hash = '';
      clean.searchParams.delete('refresh');
      window.history.replaceState(window.history.state, '', clean.pathname + clean.search);
    }
  },
 shareBase: () => location.origin + location.pathname,
  phoneOrientation: () => {
    if (matchMedia('(max-width: 600px) and (orientation: portrait)').matches) return 'portrait';
    if (matchMedia('(max-width: 1000px) and (max-height: 600px) and (orientation: landscape)').matches) return 'landscape';
    return '';
  },
  write: text => terminal.write(text), run, cancelRun, edit, file, download, copy, status,
  load: () => {if (location.hash.startsWith("#session=")) return location.href;if (volatileSession !== undefined) return volatileSession; try {return localStorage.getItem(sessionKey);} catch (error) {status(`Storage unavailable: ${error}`); return null;}},
  save: text => {volatileSession = text; try {localStorage.setItem(sessionKey, text); return '';} catch (error) {status(`Session could not be saved: ${error}`); return String(error);}},
  ready: () => {running = true; status(''); resize(); refocus();},
  stopped: () => {running = false; for (const slot of slots.keys()) cancelRun(slot); status('Session stopped. Reload the page to continue.');},
  screen: () => Array.from({length: terminal.buffer.active.length}, (_, i) => terminal.buffer.active.getLine(i)?.translateToString(true) || '').join('\n'),
};
try {
  const go = new Go();
  const result = await WebAssembly.instantiateStreaming(fetch(assetURL('./ui.wasm')), go.importObject);
  go.run(result.instance).catch(error => status(`CLI stopped: ${error}`));
} catch (error) {status(`Unable to load CLI: ${error}`);}
