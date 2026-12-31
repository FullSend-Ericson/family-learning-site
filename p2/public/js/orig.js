// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* "Original page" and "Report" beside a question (docs/book-finish.md, steps 1 and 2): <q-orig book="math-geo" q="7.8"></q-orig>, the same on the pages of the child and of the
   parent. The server says which questions have a picture this person may see; the page only asks for it. The words follow the language of the page and are never Chinese for a child. */

/** @typedef {{q:Record<string, any>, a?:Record<string, number>, mine:string[]}} Index */
/** @type {Record<string, Promise<Index>>} */
const asked = {};
/** @param {string} path @param {any} [body] */
async function call(path, body) {
  const r = await fetch(path, body ? { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : { credentials: 'same-origin' });
  if (!r.ok) throw new Error(String(r.status));
  return r.json();
}
/** Which questions of a book have a picture; asked for once. @param {string} book @returns {Promise<Index>} */
export function index(book) {
  if (!asked[book]) { asked[book] = call('/api/orig?book=' + encodeURIComponent(book)); asked[book].catch(() => { delete asked[book] }) }
  return asked[book];
}
/** The address of a picture. @param {string} book @param {string} q @param {number} [page] with it: the official answer, that page @returns {string} */
export const src = (book, q, page) => `/api/orig/img?book=${encodeURIComponent(book)}&q=${encodeURIComponent(q)}${page === undefined ? '' : `&a=1&n=${page}`}`;

/* ---------- words ---------- */
/** @type {Record<string, [string, string, string]>} en, fr, zh */
const W = { see: ['Original page', 'Page du livre', '看原书'], report: ['Report', 'Signaler', '报错'], done: ['Reported', 'Signalé', '已报错'], close: ['Close', 'Fermer', '关闭'], bigger: ['Larger', 'Agrandir', '放大'], smaller: ['Smaller', 'Réduire', '缩小'],
  thanks: ['Thank you, it is reported.', 'Merci, c’est signalé.', '已经记下。'], what: ['What is wrong? (you may leave it empty)', 'Qu’est-ce qui ne va pas ? (facultatif)', '哪里不对？（可以不填）'], send: ['Send', 'Envoyer', '发送'],
  sent: ['Sent.', 'Envoyé.', '已发送。'], failed: ['Not sent. Try again.', 'Pas envoyé. Réessaie.', '没有发出去，请重试。'], none: ['The picture does not load. Try again.', 'L’image ne se charge pas. Réessaie.', '图没有载入，请重试。'],
  first: ['Finish the exercise before this one first.', 'Termine d’abord l’exercice précédent.', '先做完前一道练习。'] };
/** The language: a parent page says it itself, the French course and the maths pages keep the child's choice in two places. @returns {string} zh, en, fr, both */
const tongue = () => {
  const d = document.documentElement; if (d.dataset.orig) return d.dataset.orig;
  if (d.dataset.ui) return d.dataset.ui;
  try { return localStorage.getItem('ex.lang') || 'both' } catch (e) { return 'both' }
};
/** @param {string} k */
const plain = k => { const [en, fr, zh] = W[k], l = tongue(); return l === 'zh' ? zh : l === 'en' ? en : l === 'fr' ? fr : `${fr} / ${en}` };
/** @param {string} k */
const text = k => { const [en, fr, zh] = W[k], l = tongue(); return l === 'zh' ? zh : l === 'en' ? en : l === 'fr' ? fr : `<span class="bi" lang="fr"><span class="en" lang="fr">${fr}</span><span class="cn" lang="en">${en}</span></span>` };

/* ---------- the picture, large ---------- */
/** from: the button that opened it; it has the focus again afterwards (WebKit does not give it to a button that is pressed). @param {string[]} pics @param {string} title @param {?Element} [from] */
export function show(pics, title, from) {
  const old = from || document.activeElement, box = document.createElement('dialog'); box.className = 'og-view'; box.lang = 'en'; box.setAttribute('aria-label', plain('see') + ' ' + title);
  box.innerHTML = `<div class="og-bar"><b></b><button type="button" data-og="-" aria-label="${plain('smaller')}">−</button><button type="button" data-og="+" aria-label="${plain('bigger')}">+</button><button type="button" data-og="x" aria-label="${plain('close')}">✕</button></div><div class="og-pics"></div>`;
  const name = box.querySelector('b'), area = /** @type {HTMLElement} */ (box.querySelector('.og-pics')); if (name) name.textContent = title;
  let z = 1;
  /** Keeps the point under the fingers where it is. @param {number} v @param {number} [x] @param {number} [y] */
  const zoom = (v, x = area.clientWidth / 2, y = area.clientHeight / 2) => {
    const n = Math.min(5, Math.max(1, v)), px = (area.scrollLeft + x) / z, py = (area.scrollTop + y) / z; z = n; area.style.setProperty('--og-z', String(z)); area.scrollLeft = px * z - x; area.scrollTop = py * z - y;
  };
  for (const p of pics) {
    const i = document.createElement('img'); i.src = p; i.alt = plain('see') + ' ' + title; i.draggable = false;
    i.onerror = async () => { const m = document.createElement('p'); m.setAttribute('role', 'alert'); const s = await fetch(p, { credentials: 'same-origin' }).then(r => r.status, () => 0); m.innerHTML = text(s === 403 ? 'first' : 'none'); i.replaceWith(m) }; area.append(i);
  }
  box.addEventListener('click', e => { const b = /** @type {Element} */ (e.target).closest('[data-og]'), v = b && b.getAttribute('data-og'); if (v === 'x') box.close(); else if (v) zoom(z * (v === '+' ? 1.5 : 1 / 1.5)) });
  area.addEventListener('dblclick', e => { const r = area.getBoundingClientRect(); zoom(z > 1 ? 1 : 2.5, e.clientX - r.left, e.clientY - r.top) });
  let d0 = 0, z0 = 1; const two = (/** @type {TouchEvent} */ e) => Math.hypot(e.touches[0].clientX - e.touches[1].clientX, e.touches[0].clientY - e.touches[1].clientY);
  area.addEventListener('touchstart', e => { if (e.touches.length === 2) { d0 = two(e); z0 = z; e.preventDefault() } }, { passive: false });
  area.addEventListener('touchmove', e => { if (e.touches.length === 2 && d0) { e.preventDefault(); const r = area.getBoundingClientRect(); zoom(z0 * two(e) / d0, (e.touches[0].clientX + e.touches[1].clientX) / 2 - r.left, (e.touches[0].clientY + e.touches[1].clientY) / 2 - r.top) } }, { passive: false });
  box.addEventListener('close', () => { box.remove(); if (old instanceof HTMLElement && old.isConnected) old.focus() });
  document.body.append(box); box.showModal();
}

/* ---------- the two buttons ---------- */
class QOrig extends HTMLElement {
  connectedCallback() {
    this.book = this.getAttribute('book') || ''; this.q = this.getAttribute('q') || ''; this.lang = 'en'; this.translate = false;      // "lang": the page does not translate it a second time
    if (!this.book || !this.q) return;
    if (!this.on) { this.on = true; this.addEventListener('click', e => { const b = /** @type {Element} */ (e.target).closest('[data-og]'); if (b) { e.stopPropagation(); this.act(String(b.getAttribute('data-og'))) } }); this.addEventListener('keydown', e => e.stopPropagation()) }
    index(this.book).then(x => { this.x = x; if (this.isConnected) this.draw() }, () => { this.x = { q: {}, mine: [] }; if (this.isConnected) this.draw() });
  }
  draw() {
    const x = /** @type {Index} */ (this.x), said = x.mine.includes(this.q || '');
    this.innerHTML = `<span class="og-row">${x.q[this.q || ''] ? `<button type="button" data-og="see">${text('see')}</button>` : ''}<button type="button" data-og="report"${said ? ' class="said"' : ''}>${said ? '✓ ' : ''}${text(said ? 'done' : 'report')}</button></span>`;
  }
  /** @param {string} what */
  async act(what) {
    const book = this.book || '', q = this.q || '';
    if (what === 'see') { show([src(book, q)], q.replace(/^.*-(livre|cahier)-p(\d+)-/, 'p. $2 · '), this.querySelector('[data-og=see]')); return }
    if (this.busy) return; this.busy = true;
    const old = this.querySelector('.og-note'), i = /** @type {HTMLInputElement|null} */ (this.querySelector('.og-note input')), v = what === 'send' && i ? i.value.trim() : '';
    const note = old || this.appendChild(Object.assign(document.createElement('div'), { className: 'og-note' }));
    try {
      if (what !== 'send' || v) await call('/api/orig/report', { book, q, text: v });
      const x = /** @type {Index} */ (this.x); if (!x.mine.includes(q)) x.mine.push(q);
      this.draw(); const n = this.appendChild(Object.assign(document.createElement('div'), { className: 'og-note' }));
      n.innerHTML = what === 'send' ? `<p role="status">${text(v ? 'sent' : 'thanks')}</p>` : `<p role="status">${text('thanks')}</p><div class="og-say"><input type="text" maxlength="500" enterkeyhint="send" aria-label="${plain('what')}" placeholder="${plain('what')}"><button type="button" data-og="send">${text('send')}</button></div>`;
      const f = n.querySelector('input'); if (f) f.addEventListener('keydown', e => { if (e.key === 'Enter') { e.preventDefault(); this.act('send') } });
    } catch (e) { note.querySelector('[role=alert]')?.remove(); const m = document.createElement('p'); m.setAttribute('role', 'alert'); m.innerHTML = text('failed'); note.append(m) }
    this.busy = false;
  }
}
if (!customElements.get('q-orig')) customElements.define('q-orig', QOrig);
