// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Shared blocks of the parent pages. A block is written as h(Button, {...}, words), a plain tag as html`...`. */
import { h, html, useEffect, useRef, useState } from './view.js';
import { t, comma, subject } from './text.js';

/** @param {{onClick?:()=>void, kind?:'main'|'edge'|'text'|'danger', disabled?:boolean, pressed?:boolean, label?:string, wide?:boolean, children?:any}} p */
export const Button = ({ onClick, kind = 'edge', disabled, pressed, label, wide, children }) => html`<button type="button" class="btn ${'btn-' + kind} ${wide ? 'wide' : ''}"
  disabled=${disabled} aria-pressed=${pressed === undefined ? undefined : String(pressed)} aria-label=${label} onClick=${onClick}>${children}</button>`;
/** A link that looks like a button. @param {{href:string, label?:string, kind?:'main'|'edge'|'light', children?:any}} p */
export const LinkButton = ({ href, kind = 'edge', label, children }) => html`<a class="btn ${'btn-' + kind}" href=${href} aria-label=${label}>${children}</a>`;

/** Tabs with a line below. @param {{label:string, list:[string, any][], value:string, onPick:(v:string)=>void}} p */
export const Tabs = ({ label, list, value, onPick }) => html`<div class="tabs" role="group" aria-label=${label}>${list.map(([v, name]) =>
  html`<button type="button" key=${v} data-two aria-pressed=${String(v === value)} onClick=${() => onPick(v)}>${name}</button>`)}</div>`;
/** One of a few: a row of round buttons. @param {{label:string, list:[string, string][], value:string, onPick:(v:string)=>void, disabled?:boolean}} p */
export const Choice = ({ label, list, value, onPick, disabled }) => html`<div class="choice" role="group" aria-label=${label}>${list.map(([v, name]) =>
  html`<button type="button" key=${v} disabled=${disabled} aria-pressed=${String(v === value)} onClick=${() => onPick(v)}>${name}</button>`)}</div>`;

/** @param {{s:string}} p */
export const SubjectTag = ({ s }) => html`<span class="tag" data-one>${subject(s)}</span>`;
/** @param {{part:number, again?:boolean}} p part 0..1 */
export const Bar = ({ part, again }) => html`<span class="bar" aria-hidden="true"><i class=${again ? 'again' : ''} style=${{ width: Math.round(100 * Math.max(0, Math.min(1, part))) + '%' }}></i></span>`;
/** How much is finished. @param {{done:number, of:number}} p */
export function Ring({ done, of }) {
  const p = of ? done / of : 0, all = 2 * Math.PI * 34;
  return html`<svg class="ring" role="img" aria-label=${t(`完成 ${Math.round(100 * p)}%`, `${Math.round(100 * p)}% finished`)} width="84" height="84" viewBox="0 0 84 84" fill="none">
    <circle cx="42" cy="42" r="34" class="ring-all"></circle>${p > 0 ? html`<circle cx="42" cy="42" r="34" class="ring-done" stroke-dasharray=${`${all * p} ${all}`} transform="rotate(-90 42 42)"></circle>` : ''}</svg>`;
}

/** @typedef {'none'|'few'|'fix'|'fair'|'good'|'master'|'made'} CellState */
/** @type {Record<CellState, [string, string]>} */
const CELLS = { fix: ['要补', 'Needs work'], fair: ['一般', 'Fair'], good: ['良好', 'Good'], master: ['掌握', 'Mastered'], made: ['补好了', 'Made good'], few: ['题少', 'Few questions'], none: ['没开始', 'Not started'] };
/** @type {Record<import('./api.js').Grade, CellState>} */
const GRADES = { weak: 'fix', fair: 'fair', good: 'good', secure: 'master', '': 'none' };
/** What the server says about a lesson, as one state of the map. @param {import('./api.js').Cell} c @returns {CellState} */
export const cellState = c => (!c.n ? 'none' : c.made ? 'made' : !c.colour ? 'few' : GRADES[c.grade]);
/** @param {CellState} s */
export const cellName = s => t(...CELLS[s]);
/** One square of the map. @param {{state:CellState, title:string, href?:string, id?:string}} p */
export const MapCell = ({ state, title, href, id }) => {
  const text = `${title}${title ? comma() : ''}${cellName(state)}`, c = 'cell ' + 'cell-' + state;
  return href ? html`<a class=${c} href=${href} title=${text} aria-label=${text}></a>` : html`<span class=${c} data-id=${id} title=${text}></span>`;
};
export const Legend = () => html`<div class="legend">${/** @type {CellState[]} */ (['fix', 'fair', 'good', 'master', 'made', 'few', 'none']).map(s =>
  html`<span key=${s}>${h(MapCell, { state: s, title: '' })}${cellName(s)}</span>`)}</div>`;

/** Right and wrong in the order of time, 12 at most. @param {{list:string[]}} p */
export const Dots = ({ list }) => {
  const l = list.slice(-12), n = l.filter(x => x === 'w').length;
  return html`<span class="dots" role="img" aria-label=${t(`最近 ${l.length} 题，错 ${n} 题`, `last ${l.length} questions, ${n} wrong`)}>${l.map((x, i) => html`<i key=${i} class=${'dot-' + x}></i>`)}</span>`;
};

/* ---------- states of a page ---------- */
/** Asks the server; an answer that comes after the page has moved on is dropped. @template T @param {()=>Promise<T>} ask @param {any[]} deps
 * @returns {{o?:T, error?:import('./api.js').ApiError, reload:(keep?:boolean)=>any}} */
export function useLoad(ask, deps) {
  const [x, set] = useState(/** @type {{o?:T, error?:any}} */ ({})), [n, again] = useState(0), gen = useRef(0), askRef = useRef(ask);
  askRef.current = ask;
  useEffect(() => {
    const id = ++gen.current;
    askRef.current().then(o => { if (gen.current === id) set({ o }) }, error => { if (gen.current === id) set(z => ({ o: z.o, error })) });
    return () => { gen.current++ };
  }, [...deps, n]);
  /** @param {boolean} [keep] go on showing what is there, and say when the new answer has come */
  const reload = async keep => {
    if (!keep) { set({}); again(k => k + 1); return }
    const id = ++gen.current;
    const o = await askRef.current();
    if (gen.current === id) set({ o });
  };
  return { ...x, reload };
}
export const Loading = () => html`<p class="muted" role="status">${t('正在载入…', 'Loading…')}</p>`;
/** Nothing here, and what will bring something. @param {{title:string, children?:any}} p */
export const Empty = ({ title, children }) => html`<div class="state"><h2>${title}</h2><p>${children}</p></div>`;
/** @param {{error:{status:number, message:string}, onRetry:()=>void}} p */
export const Failure = ({ error, onRetry }) => html`<div class="state" role="alert"><h2>${t('没有载入', 'Not loaded')}</h2>
  <p>${error.status === 0 ? t('连不上网站。请看一下 NAS 是不是开着，或者网络断了。', 'The site does not answer. Is the NAS on, or is the network down?') : t(`网站回答了错误：${error.message}`, `The site reported: ${error.message}`)}</p>
  ${h(Button, { kind: 'main', onClick: onRetry }, t('重试', 'Try again'))}</div>`;
/** A line under something that was just done. @param {{kind:'ok'|'bad'|'wait', children?:any}} p */
export const Note = ({ kind, children }) => html`<div class="note ${'note-' + kind}" role=${kind === 'bad' ? 'alert' : 'status'}>${children}</div>`;

/** Slides in from the right; Escape, the cross and the shade close it, the focus stays inside and returns afterwards.
 * keep = what would be lost by closing now, in words: then it asks first, without a second window. @param {{title:string, onClose:()=>void, keep?:string, children?:any}} p */
export function Drawer({ title, onClose, keep, children }) {
  const box = useRef(/** @type {any} */ (null)), gone = useRef(false), [ask, setAsk] = useState(false);
  const leave = () => { if (keep && !ask) setAsk(true); else if (ask) setAsk(false); else onClose() };
  useEffect(() => {
    const before = /** @type {any} */ (document.activeElement), d = box.current;
    d.showModal();
    return () => { gone.current = true; d.close(); if (before && before.focus) before.focus() };
  }, []);
  // the browser can close it by itself (Escape twice): it is opened again when something would be lost
  const shut = () => { if (gone.current) return; if (keep) { box.current.showModal(); setAsk(true) } else onClose() };
  return html`<dialog class="drawer" ref=${box} aria-label=${title} onClose=${shut} onCancel=${(/** @type {Event} */ e) => { e.preventDefault(); leave() }}
    onClick=${(/** @type {any} */ e) => { if (e.target === box.current) leave() }}><div class="drawer-in">
    <button type="button" class="close" aria-label=${t('关闭', 'Close')} onClick=${leave}><svg aria-hidden="true" width="20" height="20" viewBox="0 0 20 20" class="stroke"><path d="M5 5l10 10M15 5L5 15"></path></svg></button>
    ${children}${ask && keep ? html`<div class="foot ask" role="alert"><p class="strong">${keep}</p><div class="row">${h(Button, { kind: 'main', onClick: () => setAsk(false) }, t('回去继续', 'Go on'))}${h(Button, { onClick: onClose }, t('不要了', 'Discard'))}</div></div>` : ''}</div></dialog>`;
}
export const Back = (/** @type {{href:string, children?:any}} */ { href, children }) => html`<a class="back" href=${href}><svg aria-hidden="true" width="18" height="18" viewBox="0 0 18 18" class="stroke"><path d="M11 3L5 9l6 6"></path></svg>${children}</a>`;

/* Every table (.scroll): its head stays below the top bar while the page is scrolled (parent.css). A table that is wider than the page scrolls to the side in a frame (.over); a sticky
   head would stay in that frame, so it is moved down here as far as the frame has gone up behind the top bar. */
/** @type {Set<HTMLElement>} */
const frames = new Set();
const heads = () => {
  const bar = document.querySelector('.topbar'), y = bar ? bar.getBoundingClientRect().bottom : 0;
  for (const f of frames) {
    if (!f.isConnected) { frames.delete(f); continue }
    const h = f.querySelector('thead'); if (!h || !f.classList.contains('over')) continue;
    const r = f.getBoundingClientRect(), top = f.closest('.drawer') ? 0 : y; f.style.setProperty('--down', Math.max(0, Math.min(top - r.top, r.height - h.offsetHeight * 2)) + 'px');
  }
};
const sizes = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(l => requestAnimationFrame(() => {      // in the next frame: a size changed while sizes are being told is an error of the browser
  for (const e of l) { const x = /** @type {any} */ (e.target.closest('.scroll')), t = x && x.firstElementChild; if (t) x.classList.toggle('over', t.offsetWidth > x.offsetWidth + 1) }
  heads();
}));
addEventListener('scroll', heads, { passive: true, capture: true });
/** The words of the head on each cell: on a phone a row is a card and shows them (parent.css). Chinese only when the head has two languages. @param {HTMLElement} f */
const words = f => {
  const T = f.querySelector('table'), H = T && T.tHead && T.tHead.rows[0]; if (!T || !H) return;
  const w = [...H.cells].map(c => ((c.querySelector('.dual-1') || c).textContent || '').trim());
  for (const b of T.tBodies) for (const r of b.rows) [...r.cells].forEach((c, i) => { if (c.tagName !== 'TD') return; if (w[i] && c.colSpan === 1 && !c.querySelector('label.tick')) { if (c.dataset.h !== w[i]) c.dataset.h = w[i] } else delete c.dataset.h });
};
const rows = typeof MutationObserver === 'undefined' ? null : new MutationObserver(l => { for (const f of new Set(l.map(m => { const n = m.target, e = n instanceof Element ? n : n.parentElement; return e && e.closest('.scroll') }))) if (f) words(/** @type {HTMLElement} */ (f)) });
/** ref of a .scroll @param {any} e */
export const fit = e => { if (e && rows) { words(e); rows.observe(e, { childList: true, subtree: true, characterData: true }) }
   if (e && sizes) { frames.add(e); sizes.observe(e); if (e.firstElementChild) sizes.observe(e.firstElementChild) } };
