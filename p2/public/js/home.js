// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The child's home page (README 1): homework, where to go on, today's goal, weak points to practise, the books.
   Data: GET /api/me, /api/home, /api/books, /api/math/books. Every text from the server goes through esc(). Written in English; the French comes from kid-top.js. */
import { start, keep, leave, tell } from './kid-top.js';
import { fold } from './kid-menu.js';
import { load as progress, book as shelf, recent } from './kid-progress.js';
/** @param {any} s */
const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, c => /** @type {Record<string,string>} */ ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
const $ = (/** @type {string} */ s) => /** @type {HTMLElement} */ (document.querySelector(s));
/** @param {string} u @param {RequestInit} [o] */
async function api(u, o) {
  const r = await fetch(u, Object.assign({ credentials: 'same-origin', headers: { 'Content-Type': 'application/json' } }, o || {}));
  if (r.status === 401) { location.replace('/'); throw new Error('sign in') }
  let d = null; try { d = await r.json() } catch (e) { }
  if (!r.ok) throw new Error((d && d.error) || 'HTTP ' + r.status);
  return d;
}
const SUB = /** @type {Record<string,string>} */ ({ ma: 'Maths', fr: 'French', en: 'English' }), LIB = /** @type {Record<string,string>} */ ({ Maths: 'math', French: 'fr', English: 'en' }), ROW = 4, MANY = 6;   // more than MANY books of a subject: the ROW used last, the others are in the library
const pad2 = (/** @type {number} */ n) => String(n).padStart(2, '0');
const dayOf = (/** @type {Date} */ d) => `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
const bar = (/** @type {number} */ d, /** @type {number} */ n, /** @type {string} */ l) => `<div class="k-bar" role="progressbar" aria-label="${esc(l)}" aria-valuemin="0" aria-valuemax="${n}" aria-valuenow="${Math.min(d, n)}"><i style="width:${n ? Math.min(100, Math.round(100 * d / n)) : 0}%"></i></div>`;
const tag = (/** @type {string} */ c, /** @type {string} */ s, /** @type {string} */ t) => `<span class="k-tag ${c}"><span aria-hidden="true">${s}</span>${t}</span>`;
/** a link to a maths page: math.html opens the book kept in math.book */
const mathLink = (/** @type {string} */ b, /** @type {string} */ h) => `<a class="k-btn main big" href="math.html#${esc(h)}" data-mbook="${esc(b)}">`;
const H = { me: /** @type {any} */ (null), home: /** @type {any} */ (null), books: /** @type {any[]} */ ([]), mbooks: /** @type {any[]} */ ([]), msg: '', rmsg: '' };

async function boot() {
  let me;
  try { me = await api('/api/me') } catch (e) { fail(); return }
  if (!me) { fail(); return }   // the answer was cut off (e.g. the page is being left): no data, not signed out
  if (!me.user) { location.replace('/'); return }
  if (me.user.role !== 'kid') { location.replace('parent-v2.html'); return }
  if (me.banner && !document.getElementById('tbanner')) { const b = document.createElement('div'); b.id = 'tbanner'; b.className = 'k-tbanner'; b.textContent = me.banner; $('.k-app').prepend(b) }
  H.me = me.user;
  keep(H.me); document.documentElement.dataset.ui = H.me.lang || 'en';
  top();
  start('[data-h=out]', () => { top(); draw() });
  await load(); progress(H.me.id);
}
document.addEventListener('kidprogress', () => { if (H.home && !document.querySelector('.k-dash :focus')) draw() });   // the books used last, how far they are
const top = () => {
  $('#top').innerHTML = `<span class="k-brand">Home</span><span class="k-grow"></span><button class="k-btn" data-h="out">Sign out</button>`; fold($('#top'), H.me.name);
};
async function load() {
  try { [H.home, H.books, H.mbooks] = await Promise.all([api('/api/home'), api('/api/books'), api('/api/math/books')]); draw() } catch (e) { fail(e) }
}
/** @param {any} [e] */
function fail(e) { $('#main').innerHTML = `<div class="k-col"><div class="k-status bad" role="alert">${e ? esc(e.message) : 'The server cannot be reached. Check that this device is on the home network.'}</div><div><button class="k-btn main" data-h="retry">Try again</button></div></div>` }

/* ---------- the parts of the page ---------- */
function homework() {
  const T = H.home.tasks || [], open = T.filter((/** @type {any} */ t) => !t.done); if (!open.length) return '';
  const today = dayOf(new Date());
  let first = true;   // one main button on the page: the homework to do first
  const row = (/** @type {any} */ t) => {
    const late = t.due && t.due < today, go = t.done ? tag('ok', '✓', 'Done') : `${first ? link(t) : link(t).replace('k-btn main big', 'k-btn big')}${begun(t) ? 'Continue' : 'Start'}</a>`; if (!t.done) first = false;
    return `<li class="k-plain k-card k-hw ${esc(t.s)}"><div class="k-row"><div class="k-grow"><span class="k-s">${esc(SUB[t.s] || '')}</span><h3 class="k-h3">${esc(t.title)}</h3>${t.due ? `<span class="k-due${late && !t.done ? ' late' : ''}">${late && !t.done ? '<span aria-hidden="true">! </span>Late: was due ' : 'Due '}${esc(niceDay(t.due))}</span>` : ''}</div>${go}</div>${t.note ? `<p class="k-note"><span class="k-s">From your parent: </span><span>${esc(t.note)}</span></p>` : ''}</li>`;
  };
  return `<section aria-labelledby="hw"><h2 class="k-h2" id="hw" style="margin-bottom:var(--space-3)"><span class="k-ruled">Homework</span></h2><ul class="k-list">${open.concat(T.filter((/** @type {any} */ t) => t.done)).map(row).join('')}</ul></section>`;
}
const niceDay = (/** @type {string} */ d) => { const x = new Date(d + 'T12:00:00'); return isNaN(+x) ? d : x.toLocaleDateString('en-GB', { weekday: 'short', day: 'numeric', month: 'short' }) };
/** where a homework item opens */
function link(/** @type {any} */ t) {
  if (t.kind === 'set') return mathLink(t.b, 'ex:' + t.ref);
  if (t.kind === 'lesson') return `<a class="k-btn main big" href="./#open=${encodeURIComponent(t.b)}&les=${encodeURIComponent(t.ref)}">`;
  if (t.s === 'ma') return mathLink(String(t.b || '').replace(/^math:/, '') || firstMath(), 'know:' + t.ref);
  return `<a class="k-btn main big" href="./#open=${encodeURIComponent(frBook(t.b))}&set=${encodeURIComponent(t.ref)}">`;
}
const begun = (/** @type {any} */ t) => t.kind === 'set' && (H.home.math || []).some((/** @type {any} */ m) => m.set === t.ref && m.done > 0);
const firstMath = () => (H.mbooks[0] || {}).id || '';
const frBooks = () => H.books.filter(b => b.subject === 'fr');
const frBook = (/** @type {string} */ b) => H.books.some(x => x.id === b) ? b : ((H.home.last || {}).fr || {}).b || (frBooks().find(x => x.kind === 'course') || frBooks()[0] || {}).id || '';
/** homework that is still open has the main button; then the rest is quiet */
const anyMain = () => (H.home.tasks || []).some((/** @type {any} */ t) => !t.done);
const mainOnce = (/** @type {string} */ a) => anyMain() ? a.replace('k-btn main big', 'k-btn big') : a;
/** notes for the parent in Chinese brackets are not shown to the child */
const title = (/** @type {string} */ s) => String(s || '').replace(/（[^）]*）/g, '').trim();
/** old mistakes that come back today (server: again.go), at most five questions in all */
function review() {
  const V = H.home.review || {}, L = V.list || []; if (!L.length && !V.done) return '';
  const row = (/** @type {any} */ r) => `<li class="k-item"><span class="k-grow"><b>${SUB[r.s]}</b><span class="k-s" style="display:block">${r.n} ${r.n === 1 ? 'question' : 'questions'}</span></span><button class="k-btn" data-h="review" data-s="${esc(r.s)}" aria-label="${r.set ? 'Continue' : 'Start'}: ${SUB[r.s]}">${r.set ? 'Continue' : 'Start'}</button></li>`;
  return `<section class="k-plain k-card k-rev" aria-labelledby="rev"><h2 class="k-h3" id="rev">Today's review</h2>${L.length ? `<p class="k-s">Old mistakes, once more. Your first results do not change.</p><ul class="k-list">${L.map(row).join('')}</ul>` : `<p>${tag('ok', '✓', 'Done for today')}</p>`}${H.rmsg ? `<p class="k-msg err" role="alert">${esc(H.rmsg)}</p>` : ''}</section>`;
}
/** "Learn first": where the weak point is taught */
function learn(/** @type {any} */ w) {
  const l = w.learn; if (!l) return '';
  if (w.s === 'ma') return l.k === 'sec' ? `<a class="k-btn" href="math.html#sec:${encodeURIComponent(l.m)}" data-mbook="${esc(String(l.book || '').replace(/^math:/, ''))}">Learn first</a>` : '';
  if (l.k === 'les') return `<a class="k-btn" href="./#open=${encodeURIComponent(l.book)}&les=${encodeURIComponent(l.m)}">Learn first</a>`;
  return `<a class="k-btn" href="./#open=${encodeURIComponent(frBook(w.b))}&point=${encodeURIComponent(w.tag)}">Learn first</a>`;
}
function going() {
  let h = '';
  for (const m of H.home.math || []) h += `<section class="k-paper k-card k-go" aria-label="Continue learning, maths"><div><span class="k-s">Continue learning · Maths</span><h2 class="k-h2">${esc(m.title)}</h2><div class="k-row"><div class="k-grow">${bar(m.done, m.of, 'Questions done')}</div><span class="k-num">${esc(m.done)} of ${esc(m.of)} done</span></div></div><div>${mainOnce(mathLink(m.b, 'ex:' + m.set))}${m.done ? 'Continue' : 'Start'}</a></div></section>`;
  const fr = (H.home.last || {}).fr, fb = fr && H.books.find(b => b.id === fr.b) || frBooks().find(b => b.kind === 'course') || frBooks()[0];
  if (fb) h += `<section class="k-plain k-card k-go" aria-label="Continue learning, French"><div><span class="k-s">Continue learning · French</span><h2 class="k-h2" lang="fr">${esc(title(fb.title))}</h2></div><div><a class="k-btn big ${anyMain() || (H.home.math && H.home.math.length) ? '' : 'main'}" href="./#open=${encodeURIComponent(fb.id)}">${fr ? 'Continue' : 'Start'}</a></div></section>`;
  return h;
}
function goal() {
  const G = H.home.goals || {}, S = ['ma', 'fr', 'en'].filter(s => +G[s] > 0); if (!S.length) return '';
  const today = dayOf(new Date()), n = /** @type {Record<string,number>} */ ({}), on = new Set();
  for (const [s, at, k] of H.home.acts || []) { const d = dayOf(new Date(at)); on.add(d); if (d === today) n[s] = (n[s] || 0) + (+k || 0) }
  const now = new Date(), mon = new Date(now.getFullYear(), now.getMonth(), now.getDate() - (now.getDay() + 6) % 7), D = [];
  for (let i = 0; i < 7; i++) { const x = new Date(mon.getFullYear(), mon.getMonth(), mon.getDate() + i); D.push([dayOf(x), x.toLocaleDateString('en-GB', { weekday: 'long' })]) }
  const lit = D.filter(([d]) => on.has(d)).length;
  return `<section class="k-plain k-card" aria-labelledby="goal"><h2 class="k-h3" id="goal">Today's goal</h2>${S.map(s => `<div class="k-goal"><div class="k-row"><span class="k-grow">${SUB[s]}</span><b class="k-num">${n[s] || 0} / ${+G[s]}</b><span>questions</span>${(n[s] || 0) >= +G[s] ? tag('ok', '✓', 'Reached') : ''}</div>${bar(n[s] || 0, +G[s], SUB[s] + ' questions today')}</div>`).join('')}<div class="k-days" role="list" aria-label="Days of this week with work">${D.map(([d, w]) => `<span role="listitem" class="${on.has(d) ? 'on' : ''}${d === today ? ' today' : ''}" aria-label="${esc(w)}: ${on.has(d) ? 'worked' : 'no work'}">${esc(w[0])}</span>`).join('')}</div><p class="k-s">${lit} ${lit === 1 ? 'day' : 'days'} this week</p></section>`;
}
function weak() {
  const W = H.home.weak || []; if (!W.length) return '';
  return `<section class="k-plain k-card" aria-labelledby="weak"><h2 class="k-h3" id="weak">Practise weak points</h2><ul class="k-list">${W.map((/** @type {any} */ w, /** @type {number} */ i) => `<li class="k-item"><span class="k-grow"><b>${w.s === 'ma' ? esc((w.n ? w.n + ' ' : '') + (w.en || w.tag)) : `<span lang="fr">${esc(w.fr || w.en || w.tag)}</span>`}</b><span class="k-s" style="display:block">${SUB[w.s] || ''}${w.left ? `, ${esc(w.left)} ${w.left === 1 ? 'question' : 'questions'} left` : ''}</span></span>${learn(w)}${w.set ? `<a class="k-btn" href="${w.s === 'ma' ? 'math.html#know:' + encodeURIComponent(w.set) : './#open=' + encodeURIComponent(frBook(w.b)) + '&set=' + encodeURIComponent(w.set)}"${w.s === 'ma' ? ` data-mbook="${esc(String(w.b || '').replace(/^math:/, ''))}"` : ''}>Continue</a>` : `<button class="k-btn" data-h="practise" data-i="${i}">Practise</button>`}</li>`).join('')}</ul>${H.msg ? `<p class="k-msg err" role="alert">${esc(H.msg)}</p>` : ''}</section>`;
}
/** how far a book is */
const far = (/** @type {string} */ s, /** @type {string} */ id) => { const x = shelf(s, id); return x && x.done ? `<span class="k-s k-num" style="display:block">${x.done} of ${x.of} done</span>` : '' };
const PAPER = /(19|20)\d\d/;   // a past paper has its year in the title: after the textbooks, unless it was used
/** @param {any[]} l @param {string} s */
const used = (l, s) => l.length > MANY ? recent([...l].sort((a, b) => +PAPER.test(a.title) - +PAPER.test(b.title)), b => { const x = ((H.home.last || {})[s] || {}); return (shelf(s, b.id) || {}).last || (x.b === b.id ? '1' : '') }).slice(0, ROW) : l;
function books() {
  const en = H.books.filter(b => b.subject !== 'fr');
  const G = [['Maths', used(H.mbooks, 'ma').map(b => `<a class="k-book" href="math.html" data-mbook="${esc(b.id)}"><img src="mathbooks/${encodeURIComponent(b.id)}/cover.jpg" alt="" loading="lazy" data-ico="△"><span><b>${esc(b.title)}</b><span class="k-s" style="display:block">${esc(b.sub || 'Maths')}</span>${far('ma', b.id)}</span></a>`), H.mbooks.length],
    ['French', used(frBooks(), 'fr').map(b => book(b, 'fr')), frBooks().length], ['English', used(en, 'en').map(b => book(b, 'en')), en.length]].filter(g => g[2]);
  if (!G.length) return '';
  return `<section aria-labelledby="bk"><div class="k-row" style="margin-bottom:var(--space-3)"><h2 class="k-h2 k-grow" id="bk"><span class="k-ruled">My books</span></h2><a class="k-btn" href="./#lib">Find a book</a></div>${G.map(([t, L, n]) => `<div class="k-row k-subrow"><h3 class="k-sub k-grow">${t}</h3>${+n > MANY ? `<a class="k-btn quiet" href="./#lib=${LIB[/** @type {string} */ (t)]}">All ${n} books</a>` : ''}</div><div class="k-books">${/** @type {string[]} */ (L).join('')}</div>`).join('')}</section>`;
}
const book = (/** @type {any} */ b, /** @type {string} */ l) => `<a class="k-book" href="./#open=${encodeURIComponent(b.id)}">${b.cover ? `<img src="books/${encodeURIComponent(b.id)}/${encodeURIComponent(b.cover)}" alt="" loading="lazy">` : `<span class="k-ico" aria-hidden="true">${l === 'fr' ? 'Fr' : 'En'}</span>`}<span><b${l === 'fr' ? ' lang="fr"' : ''}>${esc(title(b.title))}</b><span class="k-s" style="display:block">${l === 'fr' ? 'French' : 'English'}</span>${far(l, b.id)}</span></a>`;
function draw() {
  const side = goal() + weak();   // wide screens: the work on the left, the goal and the weak points beside it
  $('#main').innerHTML = `<div class="k-col k-dash${side ? ' two' : ''}"><div class="k-work">${homework()}${review()}<section class="k-goes">${going()}</section></div>${side ? `<aside class="k-side">${side}</aside>` : ''}<div class="k-shelf">${books()}</div></div>`;
}

/* ---------- actions ---------- */
document.addEventListener('click', async e => {
  const t = /** @type {HTMLElement|null} */ (e.target instanceof Element ? e.target.closest('[data-h],[data-mbook]') : null); if (!t) return;
  if (t.dataset.mbook !== undefined) { try { if (t.dataset.mbook) localStorage.setItem('math.book', t.dataset.mbook) } catch (x) { } return }   // the link opens math.html with that book
  const a = t.dataset.h;
  if (a === 'out') { const why = await leave(async () => ''); if (why) tell(t, why) }   // nothing is written on this page
  else if (a === 'retry') { $('#main').innerHTML = '<p class="k-load" role="status">Loading…</p>'; H.me ? load() : boot() }
  else if (a === 'review') {
    /** @type {HTMLButtonElement} */ (t).disabled = true; H.rmsg = ''; const s = t.dataset.s || '';
    try {
      const r = await api('/api/review', { method: 'POST', body: JSON.stringify({ s }) });
      if (s === 'ma') { try { if (!H.mbooks.some(b => b.id === localStorage.getItem('math.book'))) localStorage.setItem('math.book', firstMath()) } catch (x) { } location.href = 'math.html#know:' + encodeURIComponent(r.id) }
      else location.href = './#open=' + encodeURIComponent(frBook('')) + '&set=' + encodeURIComponent(r.id);
    } catch (x) { H.rmsg = /** @type {Error} */ (x).message; draw() }
  }
  else if (a === 'practise') {
    const w = (H.home.weak || [])[+(t.dataset.i || 0)]; if (!w) return; /** @type {HTMLButtonElement} */ (t).disabled = true; H.msg = '';
    try {
      const r = await api('/api/retry', { method: 'POST', body: JSON.stringify({ tag: w.tag, all: false, book: '' }) });
      if (w.s === 'ma') { try { localStorage.setItem('math.book', String(w.b || '').replace(/^math:/, '') || firstMath()) } catch (x) { } location.href = 'math.html#know:' + encodeURIComponent(r.id) }
      else location.href = './#open=' + encodeURIComponent(frBook(w.b)) + '&set=' + encodeURIComponent(r.id);
    } catch (x) { H.msg = /** @type {Error} */ (x).message; draw() }
  }
});
/* a cover that is not there: the sign of the subject */
document.addEventListener('error', e => { const i = e.target; if (i instanceof HTMLImageElement && i.dataset.ico) { const s = document.createElement('span'); s.className = 'k-ico'; s.setAttribute('aria-hidden', 'true'); s.textContent = i.dataset.ico; i.replaceWith(s) } }, true);
addEventListener('pageshow', e => { if (e.persisted && H.me) { load(); progress(H.me.id) } });   // back from a lesson: fresh numbers
boot();
