// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The top right of the child's pages: the language of buttons and explanations (kept with the account, /api/prefs) and the way out, which waits until everything written is
   on the server. Home and maths: the pages are written in English; here every text of the program is given its French (kid-fr.js), in French only or French with the English below.
   Questions, texts of a book and answers are never touched. The French course says both itself (js/01-core.js zF); there this file only keeps the choice. */
import { french, dayLetter } from './kid-fr.js';

/** @typedef {{id:string, role:string, lang?:string}} User */
const LANGS = [['both', 'FR + EN'], ['fr', 'FR'], ['en', 'EN']], html = document.documentElement;
export const uiLang = () => html.dataset.ui || 'en';
/** The choice of this child for the French course, which reads it from this browser. Nothing chosen: what was chosen in this browser stays, but never the choice of another child. @param {User|null|undefined} u */
export function keep(u) {
  if (!u || u.role !== 'kid') return;
  try {
    const of = localStorage.getItem('ex.lang.of');
    if (u.lang) localStorage.setItem('ex.lang', u.lang); else if (of && of !== u.id) localStorage.removeItem('ex.lang');
    localStorage.setItem('ex.lang.of', u.id);
  } catch (e) { }
}
/** With the account: the same on every device. @param {string} lang */
export async function saveLang(lang) {
  const r = await fetch('/api/prefs', { method: 'PATCH', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ lang }) });
  if (!r.ok) throw new Error('HTTP ' + r.status);
}
let tries = 0;
const french2 = (/** @type {string} */ t) => (french(t) ? french(t) + '\n\n' : '') + t;
/** First everything is saved, then signed out. save: '' = all of it is on the server, else the words for the child, who stays; from the second time on the child is asked (what the server refuses would keep it here for ever). @param {() => Promise<string>} save @returns {Promise<string>} */
export async function leave(save) {
  const why = await save().catch(() => 'Not signed out: your last work is not saved yet. Check the connection, then try again.'); if (why && !(tries++ && confirm(french2('Your last work is still not saved and can be lost. Sign out anyway?')))) return why;
  try { const r = await fetch('/api/logout', { method: 'POST', credentials: 'same-origin' }); if (!r.ok && r.status !== 401) throw new Error() } catch (e) { return 'Not signed out: the server does not answer. Try again.' }
  location.replace('/'); return '';
}

/* ---------- the French of home and maths ---------- */
const NEVER = '.kx-q,.mq,.hand,.hv,.gv,.k-note :not(.k-s),.katex,.itype,.k-book b,.kx-src,svg,textarea,script,style,[contenteditable]', ATTRS = ['aria-label', 'title', 'placeholder'];
/** @param {Element|null} e */
const own = e => { const l = e && e.closest('[lang]'); return !!e && (!l || l === html) && !e.closest(NEVER) };
/** @param {Text} x */
function say(x) {
  const m = /^([^\p{L}\p{N}]*)([\s\S]*?)([\s→›▾↵]*)$/u.exec(x.data), e = x.parentElement; if (!m || !m[2] || !own(e) || !e || e.matches('.k-note')) return;
  const day = e.closest('.k-days') && dayLetter(e.getAttribute('data-day') || e.getAttribute('aria-label') || '');
  const [, a, en, z] = m, fr = day || french(en); if (!fr) return;
  if (day || fr === en || e.tagName === 'OPTION') { if (fr !== en) x.data = a + fr + z; return }
  const f = document.createElement('span'); f.lang = 'fr';
  if (uiLang() === 'fr') { f.textContent = a + fr + z; x.replaceWith(f); return }
  const o = document.createElement('span'), s = document.createElement('span'); o.className = 'bi'; o.lang = 'fr'; s.className = 'cn'; s.lang = 'en'; f.textContent = (a + fr + z).trim(); s.textContent = en; o.append(f, s); x.replaceWith(o);
}
/** @param {Node} n */
function walk(n) {
  if (n instanceof Text) { say(n); return }
  if (!(n instanceof Element) || !own(n)) return;
  for (const e of [n, ...n.querySelectorAll('[aria-label],[title],[placeholder]')]) for (const k of ATTRS) { const v = e.getAttribute(k); if (v && own(e)) { const f = french(v); if (f && f !== v) { if (e.closest('.k-days')) e.setAttribute('data-day', v); e.setAttribute(k, f) } } }
  const l = [], w = document.createTreeWalker(n, NodeFilter.SHOW_TEXT); while (w.nextNode()) l.push(/** @type {Text} */ (w.currentNode)); l.forEach(say);
}
const picker = () => `<select class="k-lang" data-klang aria-label="Language">${LANGS.map(([k, t]) => `<option value="${k}"${uiLang() === k ? ' selected' : ''}>${t}</option>`).join('')}</select>`;
/** Watches the page: the choice stands before "Sign out" whenever the bar is drawn, and new texts get their French. @param {string} out where to sign out @param {() => void} redraw draws the page again, in English */
export function start(out, redraw) {
  const place = () => { const b = document.querySelector(out); if (b && uiLang() && html.dataset.ui && !document.querySelector('[data-klang]')) b.insertAdjacentHTML('beforebegin', picker()) };
  const see = new MutationObserver(l => { place(); if (uiLang() !== 'en') for (const m of l) { if (m.type === 'attributes') continue; if (m.type === 'characterData') walk(m.target); else m.addedNodes.forEach(n => { if (n.isConnected) walk(n) }) } see.takeRecords() });
  see.observe(document.body, { childList: true, subtree: true, characterData: true }); place(); if (uiLang() !== 'en') walk(document.body);
  document.addEventListener('change', async e => {
    const t = /** @type {HTMLSelectElement} */ (e.target); if (!t.matches || !t.matches('[data-klang]')) return;
    const was = uiLang(), old = document.querySelector('.k-lang-msg'); if (old) old.remove(); t.disabled = true;
    try { await saveLang(t.value); html.dataset.ui = t.value; try { localStorage.setItem('ex.lang', t.value) } catch (x) { } t.remove(); redraw(); place(); const n = /** @type {HTMLElement|null} */ (document.querySelector('[data-klang]')); if (n) n.focus() }
    catch (x) { t.value = was; t.disabled = false; tell(t, 'The language is not saved. Try again.') }
  });
}
/** A message beside a control of the bar. @param {Element} at @param {string} text */
export function tell(at, text) { const old = document.querySelector('.k-lang-msg'); if (old) old.remove(); const s = document.createElement('span'); s.className = 'k-lang-msg'; s.setAttribute('role', 'alert'); s.textContent = text; at.before(s) }
