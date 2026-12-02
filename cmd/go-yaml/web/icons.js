// Local SVG icons keep toolbar rendering independent of fonts and emoji sets.
const paths = {
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5"/>',
  moon: '<path d="M20 14a8 8 0 0 1-10-10 9 9 0 1 0 10 10Z"/>',
  menu: '<path d="M3 6h18M3 12h18M3 18h18"/>',
  help: '<circle cx="12" cy="12" r="9"/><path d="M9.5 9a2.5 2.5 0 1 1 4 2l-1.5 1v2m0 3h.01"/>',
  clear: '<path d="m14 3 7 7-10 10H7l-4-4L14 3ZM8 11l7 7m-4 2h10"/>',
  layout: '<rect x="3" y="4" width="18" height="16" rx="1"/><path d="M10 4v16m0-8h11"/>',
  options: '<path d="M4 6h5m4 0h7M4 12h9m4 0h3M4 18h3m4 0h9"/><circle cx="11" cy="6" r="2"/><circle cx="15" cy="12" r="2"/><circle cx="9" cy="18" r="2"/>',
  run: '<path d="m7 4 13 8-13 8Z"/>',
  command: '<path d="m4 6 6 6-6 6m9 0h7"/>',
  tab: '<path d="M3 12h14m-5-5 5 5-5 5M21 5v14"/>',
  edit: '<path d="m16 3 5 5-12 12-6 1 1-6L16 3Zm-3 3 5 5M4 15l5 5"/>',
  maximize: '<path d="M8 3H3v5m13-5h5v5M3 16v5h5m13-5v5h-5"/>',
  quit: '<path d="M10 4H4v16h6m4-12 4 4-4 4m-5-4h12"/>',
  settings: '<path d="M14 3H5v18h14V8ZM14 3v5h5M8 12h8M8 16h8m-5-6v4m2 0v4"/>',
  copy: '<rect x="8" y="8" width="12" height="13" rx="1"/><path d="M16 8V3H3v13h5"/>',
  paste: '<rect x="8" y="3" width="8" height="4" rx="1"/><path d="M8 5H4v16h16V5h-4M8 12h8m-8 4h6"/>',
  import: '<path d="M5 4H3v17h18V4h-2M12 3v12m-5-5 5 5 5-5"/>',
  export: '<path d="M5 10H3v11h18V10h-2M12 16V3m-5 5 5-5 5 5"/>',
  resume: '<path d="M4 9a8 8 0 1 1 0 6M4 3v6h6m0 0 6 3-6 3Z"/>',
};

export function iconButton(button, name, label, shortcut = '') {
  const pane = /^pane([0-6])$/.exec(name);
  const content = pane
    ? `<rect x="2" y="3" width="20" height="18" rx="2"/><path d="M2 7h20"/><text x="12" y="18" text-anchor="middle" stroke="none" fill="currentColor" font-size="12" font-family="monospace">${pane[1]}</text>`
    : paths[name];
  button.type = 'button';
  button.classList.add('icon-button');
  button.setAttribute('aria-label', label);
  button.title = shortcut ? `${label} (${shortcut})` : label;
  button.innerHTML = `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">${content}</svg>`;
}
