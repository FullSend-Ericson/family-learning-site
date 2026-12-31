// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Stars, points and books of the child (GET /api/progress), shared by the home page, the maths pages and the French course; and where a lesson video stopped.
   Every page writes its own languages: say(en, fr). Home and maths pass English only, the French comes from kid-top.js. Colour is never alone: there are always words.
   window.KP: the pages of the French course and math.js are plain scripts. A fresh answer: event "kidprogress" on the document. */

/** @typedef {{s:string, tag:string, n?:string, en?:string, fr?:string, grade:string}} Point */
/** @typedef {{done:number, of:number, last?:string}} Shelf */
/** @type {{stars:Record<string,Record<string,Record<string,number>>>, books:Record<string,Record<string,Shelf>>, points:Point[]}} */
const none = { stars: {}, books: {}, points: [] };
let data = none, at = 0, busy = false, who = '';
const esc = (/** @type {any} */ s) => String(s == null ? '' : s).replace(/[&<>"']/g, c => '&#' + c.charCodeAt(0) + ';');
/** @type {(en:string, fr?:string) => string} */
const plain = en => en;

/** Asks the server again when the numbers are older than 20 s. Without an answer nothing is shown: the pages work without it. @param {string} id the child */
export async function load(id) {
  if (id !== who) { who = id; data = none; at = 0 }
  if (!id || busy || Date.now() - at < 20000) return;
  busy = true;
  try {
    const r = await fetch('/api/progress', { credentials: 'same-origin' }), j = r.ok ? await r.json() : null;
    if (j && id === who) { const was = JSON.stringify(data); data = Object.assign({}, none, j); if (JSON.stringify(data) !== was) document.dispatchEvent(new Event('kidprogress')) }
  } catch (e) { }
  busy = false; at = Date.now();
}
/** something was checked: ask again the next time */
export const stale = () => { at = 0 };

/* ---------- stars ---------- */
export const starsOf = (/** @type {string} */ sub, /** @type {string} */ book, /** @type {string} */ id) => ((data.stars[sub] || {})[book] || {})[id] || 0;
/** three small stars; nothing when there is none @param {number} n */
export const stars = (n, say = plain) => n ? `<span class="k-stars" role="img" aria-label="${esc(say(`${n} of 3 stars`, `${n} étoile${n > 1 ? 's' : ''} sur 3`))}">${'★'.repeat(n)}<i>${'☆'.repeat(3 - n)}</i></span>` : '';
/** @param {string} sub @param {string} book @param {string} id */
export const starsAt = (sub, book, id, say = plain) => stars(starsOf(sub, book, id), say);

/* ---------- points: colour and words, no numbers ---------- */
const GRADES = [['weak', 'Needs practice', 'À retravailler'], ['fair', 'Getting there', 'En progrès'], ['good', 'Good', 'Bien'], ['secure', 'Mastered', 'Maîtrisé']];
/** @param {string} sub ma | fr @param {(tag:string) => boolean} has is the point known on this page @param {string} head the heading */
export function points(sub, has, head, show = plain) {
  const L = data.points.filter(p => p.s === sub && has(p.tag)); if (!L.length) return '';
  return `<section class="k-map">${head}${GRADES.map(([g, en, fr]) => { const l = L.filter(p => p.grade === g); return l.length ? `<div class="k-map-g"><h4><span class="k-map-c ${g}" aria-hidden="true"></span>${show(en, fr)}</h4><div class="k-map-l">${l.map(p => `<button class="k-map-p ${g}" data-x="ktag" data-t="${esc(p.tag)}"${sub === 'fr' ? ' lang="fr"' : ''}>${esc(sub === 'fr' ? p.fr || p.en : (p.n ? p.n + ' ' : '') + (p.en || p.tag))}</button>`).join('')}</div></div>` : '' }).join('')}</section>`;
}

/* ---------- books ---------- */
/** @param {string} sub @param {string} id @returns {Shelf|null} */
export const book = (sub, id) => (data.books[sub] || {})[id] || null;
/** the books used last come first; the others keep their order @template T @param {T[]} l @param {(b:T) => string} last */
export const recent = (l, last) => l.map((b, i) => ({ b, i, t: last(b) || '' })).sort((x, y) => x.t < y.t ? 1 : x.t > y.t ? -1 : x.i - y.i).map(x => x.b);

/* ---------- a lesson video goes on where it stopped (this device, per child) ---------- */
const KEY = 'video.at', MIN = 10, END = 15, KEEP = 80;
/** @returns {Record<string, [number, number]>} */
const read = () => { try { return JSON.parse(localStorage.getItem(KEY) || '{}') || {} } catch (e) { return {} } };
const write = (/** @type {Record<string, [number, number]>} */ o) => { try { localStorage.setItem(KEY, JSON.stringify(Object.fromEntries(Object.entries(o).sort((a, b) => b[1][1] - a[1][1]).slice(0, KEEP)))) } catch (e) { } };
const keyOf = (/** @type {HTMLVideoElement} */ v) => who + '|' + (v.getAttribute('src') || '');
/** @param {HTMLVideoElement} v */
function save(v) {
  if (!who || !v.duration) return; const o = read(), k = keyOf(v), t = Math.floor(v.currentTime);
  if (t < MIN || t > v.duration - END) { if (!o[k]) return; if (t < MIN && !v.dataset.moved) return; delete o[k] } else o[k] = [t, Date.now()];
  write(o);
}
/** the lesson video of a page: call it when the video is on the page @param {HTMLVideoElement|null} v @param {(time:string) => string} text @param {string} again */
export function resume(v, text, again) {
  if (!v || v.dataset.res) return; v.dataset.res = '1';
  const p = read()[keyOf(v)]; let go = p ? p[0] : 0, last = 0;
  const box = document.createElement('p'); box.className = 'k-resume'; box.setAttribute('role', 'status');
  const jump = () => { if (go && v.currentTime < 1) try { v.currentTime = go } catch (e) { } };
  if (go) {
    const m = Math.floor(go / 60), s = String(go % 60).padStart(2, '0');
    box.innerHTML = `<span>${text(`${m}:${s}`)}</span><button class="btn" type="button">${again}</button>`; (v.closest('.cvid') || v).after(box);
    /** @type {HTMLButtonElement} */ (box.querySelector('button')).addEventListener('click', () => { go = 0; v.dataset.moved = '1'; v.currentTime = 0; v.play().catch(() => { }); box.remove() });
    if (v.readyState >= 1) jump(); else v.addEventListener('loadedmetadata', jump, { once: true });
  }
  v.addEventListener('play', () => { jump(); go = 0 });
  v.addEventListener('timeupdate', () => { if (!v.paused && Date.now() - last > 4000) { last = Date.now(); save(v); if (box.isConnected && last) setTimeout(() => box.remove(), 6000) } });
  v.addEventListener('pause', () => save(v));
  addEventListener('pagehide', () => { if (v.isConnected) save(v) });
}

Object.assign(window, { KP: { load, stale, starsAt, starsOf, stars, points, book, recent, resume } });
document.dispatchEvent(new Event('kidprogress'));
