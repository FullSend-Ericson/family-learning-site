// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
'use strict';
/* Math module client. Child: reads the chapter, tries each in-text Problem before its solution opens, does exercise sets
   (first marking -> corrections -> second marking, all automatic, handwritten answers marked by a parent).
   Parent: same book view with keys, solutions and the child's work, overrides, wrong-question book, PDF export, reports. */
const $ = s => document.querySelector(s);
const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const S = { me: null, lang: 'both', kids: [], kid: null, books: [], bookId: null, meta: null, chs: {}, st: null, keys: null,
  view: { t: null, id: null }, psol: {}, esol: {}, open: {}, hintN: {}, msg: null, saving: 0, att: {}, wsel: {}, wf: 'all', fs: 18 };

/* ---------- language: the parent's setting; a child has its own (js/kid-top.js: <html data-ui>), fr = the French of a text ---------- */
const kidL = () => S.me && S.me.role === 'kid' && !S.forceEn ? document.documentElement.dataset.ui || 'en' : 'en';
const inFr = (fr, en) => fr !== undefined && fr !== en && kidL() !== 'en';
const lang = () => S.forceEn ? 'en' : S.me && S.me.role === 'parent' ? S.lang : 'en';  /* the exported PDF is always English */
const zI = (en, zh, fr) => { if (inFr(fr, en)) return kidL() === 'fr' ? `<span lang="fr">${fr}</span>` : `<span class="bi" lang="fr"><span class="en">${fr}</span><span class="cn" lang="en">${en}</span></span>`; const L = lang(); return L === 'zh' ? zh : L === 'en' ? en : `<span class="bi"><span class="en">${en}</span><span class="cn">${zh}</span></span>` };
/* plain text (option labels, placeholders, messages): two lines, shown with white-space:pre-line */
const zP = (en, zh, fr) => { if (inFr(fr, en)) return kidL() === 'fr' ? fr : `${fr} / ${en}`; const L = lang(); return L === 'zh' ? zh : L === 'en' ? en : `${en}\n${zh}` };
const zO = (en, zh) => { const L = lang(); return L === 'zh' ? zh : L === 'en' ? en : `${en} · ${zh}` };
const zB = (en, zh) => { const L = lang(); return L === 'zh' ? esc(zh) : L === 'en' ? esc(en) : `<span class="bb"><span class="en">${esc(en)}</span><span class="cn">${esc(zh)}</span></span>` };
const isP = () => S.me && S.me.role === 'parent';
const TOUCH = 'ontouchstart' in window;
try { S.kbd = localStorage.getItem('math.kbd') || 'sys' } catch (e) { S.kbd = 'sys' }
const usePad = () => TOUCH && S.kbd === 'pad';

/* ---------- server ---------- */
async function api(u, opt) {
  const o = Object.assign({ headers: {} }, opt || {});
  if (o.json !== undefined) { o.body = JSON.stringify(o.json); o.headers['Content-Type'] = 'application/json'; delete o.json }
  const r = await fetch(u, o);
  if (r.status === 401) { location.href = '/'; throw new Error('sign in') }
  const ct = r.headers.get('content-type') || '';
  const d = ct.includes('json') ? await r.json() : await r.text();
  if (!r.ok) { const e = new Error((d && d.error) || ('HTTP ' + r.status)); e.status = r.status; e.data = d; throw e }
  return d;
}
const B = () => 'book=' + encodeURIComponent(S.bookId) + (isP() && S.kid ? '&kid=' + encodeURIComponent(S.kid) : '');

/* ---------- rich text: $..$, $$..$$, **bold**, *italic* ---------- */
function tex(t, display) { try { return katex.renderToString(t, { displayMode: !!display, throwOnError: false, strict: 'ignore', trust: false }) } catch (e) { return esc(t) } }
function md(h) {
  if (h == null) return '';
  const store = [], long = [];      // long: may go on in the next line, the full stop does not hold it together
  let t = String(h).replace(/\\\$/g, '\u0003').replace(/\$\$[\s\S]+?\$\$|\$[^$]+\$/g, m => { long.push(m.replace(/\\[a-z]+/gi, '').length > 40); store.push(m.startsWith('$$') ? `<div class="math-d">${tex(m.slice(2, -2), true)}</div>` : tex(m.slice(1, -1), false)); return '\u0001' + (store.length - 1) + '\u0002' });
  t = esc(t).replace(/\*\*([^*]+)\*\*/g, '<b>$1</b>').replace(/\*([^*]+)\*/g, '<i>$1</i>').replace(/□\s*$/, '<span style="float:right">□</span>');
  return t.replace(/\u0001(\d+)\u0002([.,;:!?)]+)/g, (_, n, p) => long[+n] ? store[+n] + p : `<span class="nw">${store[+n]}${p}</span>`).replace(/\u0001(\d+)\u0002/g, (_, n) => store[+n]).replace(/\u0003/g, '$');
}

/* ---------- book data ---------- */
const chapterList = () => S.meta ? S.meta.chapters : [];
const curCh = () => S.chs[S.chN];
const chMeta = () => chapterList().find(c => c.n === S.chN);
function figSrc(id, priv) {
  if (priv && priv[id]) { const v = priv[id]; return v.startsWith('data:') ? v : 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(v) }
  let k = (chMeta().figs || {})[id]; if (!k) for (const c of chapterList()) if (c.figs && c.figs[id]) { k = c.figs[id]; break } if (!k) return '';
  return `mathbooks/${S.bookId}/fig/${id}.${k}`;
}
/* width and height from the figure files (book data w, h): the space is kept before the picture loads, so nothing below it moves */
function figSize(b) { const w = figWidth(b); return b.w > 0 && b.h > 0 ? `width="${w}" height="${Math.round(w * b.h / b.w)}" style="width:${w}px;aspect-ratio:${b.w} / ${b.h}"` : `style="width:${w}px"` }
function figWidth(b) { const sm = /^SM/.test(b.id); return Math.round(b.w * (sm ? 0.55 : 1.3)) }
function allSets() {
  const o = [];
  for (const c of chapterList()) for (const s of c.sets) o.push(Object.assign({ ch: c.n }, s));
  for (const c of (S.st && S.st.custom) || []) o.push({ id: c.id, title: c.title, kind: 'practice', qids: c.qids, ch: null });
  return o;
}
const setById = id => allSets().find(s => s.id === id);
const setOfQ = qid => allSets().find(s => s.kind !== 'practice' && s.qids.includes(qid));
function exBlock(qid) { // find the exercise block anywhere in loaded chapters
  for (const ch of Object.values(S.chs)) for (const sec of ch.sections) { const f = findIn(sec.b, b => b.t === 'ex' && b.id === qid); if (f) return { b: f, sec, ch } }
  return null;
}
function probBlock(qid) { for (const ch of Object.values(S.chs)) for (const sec of ch.sections) { const f = findIn(sec.b, b => b.t === 'problem' && b.id === qid); if (f) return { b: f, sec, ch } } return null }
function findIn(bl, fn) { for (const b of bl || []) { if (fn(b)) return b; if (b.b) { const r = findIn(b.b, fn); if (r) return r } } return null }

/* ---------- attempts ---------- */
const attemptsOf = set => (S.st ? S.st.attempts : []).filter(a => a.set === set && !a.deleted).sort((x, y) => String(y.createdAt).localeCompare(String(x.createdAt)));
const latest = set => attemptsOf(set)[0] || null;
function viewAttempt(set) { if (isP() && S.att[set]) { const a = attemptsOf(set).find(x => x.id === S.att[set]); if (a) return a } return latest(set) }
const eff = (a, qid, r) => { if (!a) return null; const m = a.marks && a.marks[qid + '|' + r]; if (m) return m; if (r >= 2) { const x = moreOf(a, qid)[r - checksOf(a, qid)]; if (x) return x.st } const R = a.rounds[r]; return R && R.q[qid] ? R.q[qid].st : null };
/* each:true attempts hand in one question at a time; the rules are those of each.go (checksOf, closedQ, handedIn). Without each a round holds the whole set, as before. */
const checksOf = (a, qid) => { if (!a) return 0; const L = a.rounds || []; if (!a.each) return L.length; let n = 0; for (const R of L) { if (!R || !R.q || !R.q[qid]) break; n++ } return n };
/* corrections after the second check (correct.go): a.more; the tries are counted on through both */
const moreOf = (a, qid) => (a && a.more && a.more[qid]) || [];
const triesOf = (a, qid) => checksOf(a, qid) + moreOf(a, qid).length;
const tryOf = (a, qid, n) => { const c = checksOf(a, qid); if (n >= c) return moreOf(a, qid)[n - c] || {}; const R = a.rounds[n], e = R.q[qid] || {}; return { st: e.st, res: e.res, hint: e.hint, at: e.at, ans: (R.ans && R.ans[qid]) || {} } };
const canCorrect = (a, qid) => { const n = triesOf(a, qid) - 1, st = eff(a, qid, n); return checksOf(a, qid) >= 2 && moreOf(a, qid).length < 20 && eff(a, qid, 0) !== 'c' && (st === 'w' || st === 'p') };
const closedQ = (a, qid) => { const n = checksOf(a, qid); return n >= 2 || (n === 1 && !!a.each && eff(a, qid, 0) === 'c') };
const handedIn = (a, qid) => !!a && (closedQ(a, qid) || (!!a.each && waitingQ(a, qid)));
const finalSt = (a, qid) => { const n = checksOf(a, qid); return n >= 2 ? eff(a, qid, 1) : n === 1 ? eff(a, qid, 0) : null };
const editable = (a, qid) => { const n = checksOf(a, qid); return n === 0 || (n === 1 && eff(a, qid, 0) !== 'c' && !(a.each && eff(a, qid, 0) === 'pending')) || canCorrect(a, qid) };
/* with a question: its solution (each.go released); without: the whole attempt, as the parent's set bar asks */
const released = (a, qid) => !!a && (qid !== undefined ? closedQ(a, qid) : a.each || a.rounds.length >= 2) && (a.rel === true || (a.rel == null && !!(S.st && S.st.autoRel)));
const waitingQ = (a, qid) => { const r = triesOf(a, qid) - 1; return r >= 0 && eff(a, qid, r) === 'pending' };
/* a mark belongs to the answer that was checked, never to another one that is shown (the child may have checked on another device, or have changed
   the answer since). S.own: the last check made on this device, by question: the number of checks of an exercise, the time of the try of a Problem */
S.own = {};
const autoF = b => (b.parts || []).filter(p => p.mode === 'auto').flatMap(p => p.fields || []);
const ansTx = v => String(v == null ? '' : v).slice(0, 120).trim();
const sameAns = (b, x, y) => autoF(b).every(f => ansTx((x || {})[f.fid]) === ansTx((y || {})[f.fid]));
const lastCheck = (a, b) => { const n = triesOf(a, b.id); if (!n) return null; const t = tryOf(a, b.id, n - 1); return { n, res: t.res, hint: t.hint, ans: Object.keys(t.ans || {}).length ? t.ans : (a.draft || {})[b.id] || {}, own: S.own[a.id + '|' + b.id] === n } };
/* the words beside an answer that is not the checked one. other: checked on another device; closed: nothing can be checked any more */
function checkedNote(b, ans, res, st, other, closed) {
  const t = { c: 'Right.', p: 'Partly right.', w: 'Not right.' }[st] || 'Handed in.';
  return `<p class="k-status" role="status"><b>${other ? 'Checked on another device' : 'The answer checked last'}:</b> ${ansRes(b, ans, res)} ${t}${other ? ` <br>${closed ? 'Your answer on this device is still shown here. It is not marked.' : 'Your answer on this device is kept. It is not checked yet.'}` : ''}</p>`;
}
function score(a, set, r) {
  let c = 0, w = 0, pend = 0, open = 0;
  for (const q of set.qids) { if (a.each && checksOf(a, q) <= r) { open++; continue } const s = eff(a, q, r); if (s === 'c') c++; else if (s === 'w' || s === 'p') w++; else pend++ }
  return { c, w, pend, open, n: set.qids.length };
}
function setChip(set) {
  const a = latest(set.id);
  if (!a) return '';
  if (a.rounds.length === 0) return `<span class="chip">${isP() ? zI('in progress', '在做') : 'in progress'}</span>`;
  if (a.each) { // question by question: right in the end, handed in, waiting
    let c = 0, done = 0, pend = 0; for (const q of set.qids) { if (finalSt(a, q) === 'c') c++; if (handedIn(a, q)) done++; if (waitingQ(a, q)) pend++ }
    const n = set.qids.length; return `<span class="chip ${c === n ? 'ok' : done < n ? 'fix' : 'bad'}"${pend ? ` title="${pend} waiting for a parent"` : ''}>${isP() ? `${c}/${n}${done < n ? ` · ${done} ${zI('handed in', '已交')}` : ''}` : `${done}/${n}`}${pend ? ` · ✎${pend}` : ''}</span>`;
  }
  const r = a.rounds.length - 1, s = score(a, set, r);
  const cls = s.c === s.n ? 'ok' : r === 0 ? 'fix' : 'bad';
  return `<span class="chip ${cls}"${s.pend ? ` title="${s.pend} waiting for a parent"` : ''}>${s.c}/${s.n}${r === 0 ? ' · 1st' : ''}${s.pend ? ` · ✎${s.pend}` : ''}</span>`;
}

/* ---------- boot ---------- */
async function boot() {
  try { S.fs = +localStorage.getItem('math.fs') || 18 } catch (e) { }
  document.documentElement.style.setProperty('--fs', S.fs + 'px');
  let me; try { me = await api('/api/me') } catch (e) { $('#main').innerHTML = '<div class="desk"><h2>Cannot reach the server</h2><p class="inst">Check that this device is on the home network, then reload.</p></div>'; return }
  if (!me.user) { location.href = '/'; return }
  if (me.banner && !document.getElementById('tbanner')) { const b = document.createElement('div'); b.id = 'tbanner'; b.className = 'k-tbanner'; b.textContent = me.banner; document.body.prepend(b); document.body.classList.add('hasban') }
  S.me = me.user; S.lang = me.user.lang || 'both'; if (me.user.role === 'kid') document.documentElement.dataset.ui = me.user.lang || 'en';
  S.fx = await import('./formula.js');
  S.books = await api('/api/math/books');
  if (!S.books.length) { $('#main').innerHTML = '<div class="desk"><h2>No math books yet</h2></div>'; return }
  const qBook = new URLSearchParams(location.search).get('book');
  let pick = qBook; if (!pick) try { pick = localStorage.getItem('math.book') } catch (e) { }
  S.bookId = (S.books.find(b => b.id === pick) || S.books[0]).id;
  if (qBook && S.bookId === qBook) try { localStorage.setItem('math.book', S.bookId) } catch (e) { }
  if (isP()) { S.kids = await api('/api/kids'); let k = null; try { k = localStorage.getItem('math.kid') } catch (e) { } S.kid = (S.kids.find(x => x.id === k) || S.kids[0] || {}).id || null }
  await loadBook();
  window.addEventListener('hashchange', () => { readHash(); render() });
  /* the 8 s poll: never while a board is in use (checked before AND after the fetch: a stroke can begin while it waits) */
  const busy = () => document.hidden || S.saving || document.body.classList.contains('inkbig') || S.drawing;
  setInterval(async () => {
    if (busy()) return;
    try {
      const st = await api('/api/math/state?' + B()); if (busy() || JSON.stringify(st) === JSON.stringify(S.st)) return;
      const kx = !isP() && window.KID && S.view.t === 'ex' && KID.sig ? KID.sig() : null;   /* the child's exercise page: state and footer only, unless the open question itself changed */
      S.st = st; await EX.reSide();
      if (kx !== null) { if (KID.sig() === kx) KID.upFoot(); else if (!S.drawing && !inkBusy() && !textOpen()) render(true); else { KID.upFoot(); render.owed(true) } return }   /* S.st is the new state now: the next poll sees no change, so the render is owed */
      if (!document.activeElement || document.activeElement.tagName !== 'INPUT') render(true);
      else document.querySelectorAll('[data-pres]').forEach(el => { const f = probBlock(el.dataset.pres); if (f) el.innerHTML = probRes(f.b) });   /* an answer is being typed: only the words about the last check */
    } catch (e) { }
  }, 8000);
}
async function loadBook() {
  S.meta = await (await fetch(`mathbooks/${S.bookId}/book.json`, { cache: 'no-cache' })).json();
  let lc = null; try { lc = +localStorage.getItem('math.ch') } catch (e) { }
  S.chN = (S.meta.chapters.find(c => c.n === lc) || S.meta.chapters[0]).n;
  const chReq = Promise.all(S.meta.chapters.map(c => fetch(`mathbooks/${S.bookId}/${c.file}`, { cache: 'no-cache' }).then(r => r.json())));
  const keyReq = isP() ? api('/api/math/keys?book=' + encodeURIComponent(S.bookId)) : null;
  const [chs, keys] = await Promise.all([chReq, keyReq]);
  S.meta.chapters.forEach((c, i) => { S.chs[c.n] = chs[i] });
  if (isP()) S.keys = keys;
  await loadState(); await addExtra();
  readHash(); render(); EX.weakLoad();
}
/* the extra questions of a chapter are in a file of their own, which the server gives only when a parent opened them */
async function addExtra() {
  const need = S.meta.chapters.filter(c => c.xfile && (isP() || (S.st && S.st.extra)));
  const extras = new Map(await Promise.all(need.map(async c => [c.n, await (await fetch(`mathbooks/${S.bookId}/${c.xfile}`, { cache: 'no-cache' })).json()])));
  for (const c of S.meta.chapters) {
    if (extras.has(c.n)) { const x = extras.get(c.n); S.chs[c.n].sections.push(...x.sections); c.sections.push(...x.sections.map(s => ({ id: s.id, title: s.title, kind: s.kind }))) }
    else c.sets = c.sets.filter(s => !s.extra);
  }
}
async function loadState() { if (isP() && !S.kid) { S.st = { problems: {}, attempts: [], custom: [], reports: [] }; await EX.side(); return } S.st = await api('/api/math/state?' + B()); await EX.side() }
function readHash() {
  const h = decodeURIComponent(location.hash.slice(1));
  const [t, id] = h.split(':');
  if (t && id !== undefined) S.view = { t, id }; else if (t) S.view = { t, id: null };
  if (S.view.t === 'sec' && S.view.id) { const c = chapterList().find(c => c.sections.some(x => x.id === S.view.id)); if (c) S.chN = c.n; else S.view.id = null }
  if (S.view.t === 'set' && S.view.id) { const st = setById(S.view.id); if (st && st.ch) S.chN = st.ch }
  try { localStorage.setItem('math.ch', S.chN) } catch (e) { }
  if (!S.view.t) S.view = { t: 'home', id: null };
  if (S.view.t === 'sec' && !S.view.id) S.view = { t: 'sec', id: curCh().sections[0].id };
}
function go(t, id) { location.hash = t + (id != null ? ':' + id : ''); document.body.classList.remove('navopen') }

/* ---------- render ---------- */
function render(keepScroll) {
  /* a board in use is never replaced: a touch keeps going to the element it started on, so the rest of the stroke would land on a
     canvas that is no longer on the page (saved, not drawn). The render runs once when the stroke ends (setupInk: end). */
  if (S.drawing && S.drawCv && S.drawCv.isConnected) { render.later = { k: (render.later ? render.later.k : true) && !!keepScroll }; return }
  S.drawing = false; render.later = null; S.owe = false;
  if (render.keep) { keepScroll = true; render.keep = false }
  const m = $('#main'), y = m.scrollTop;
  renderBar(); renderNav();
  const v = S.view;
  let html = '';
  if (v.t === 'sec' || v.t === 'set') html = rSection(v.t === 'set' ? secOfSet(v.id) : v.id, v.t === 'set' ? v.id : null);
  else if (v.t === 'home') html = rHome();
  else if (v.t === 'progress') html = rProgress();
  else if (v.t === 'wrong') html = rWrong();
  else if (v.t === 'reports') html = rReports();
  else if (v.t === 'figs') html = rFigs();
  else if (v.t === 'practice') html = rPractice();
  else if (v.t === 'know') html = EX.page(v.id);
  else if (v.t === 'analysis') html = isP() ? rAnalysis() : rHome();
  if (!isP() && window.KID && KID.owns(v)) html = KID.page(v);  /* the child's contents, exercise page and summary: math/kid.js */
  document.body.classList.toggle('kx-page', !isP() && !!window.KID && v.t === 'ex'); document.body.classList.toggle('kh-page', !isP() && !!window.KID && v.t === 'home');
  for (const off of INK_OFF) off(); INK_OFF.clear();   /* the old boards: end a stroke, drop their listeners */
  m.innerHTML = html;
  mountInks();
  if (!isP() && window.KID) KID.after(v);
  if (keepScroll) m.scrollTop = y; else if (render.anchor) { const el = document.getElementById(render.anchor); if (el) el.scrollIntoView({ block: 'start' }); render.anchor = null } else m.scrollTop = 0;
}
function secOfSet(id) { const s = setById(id); if (!s) return curCh().sections[0].id; if (s.kind === 'practice') return 'P:' + id; return s.id }

function renderBar() {
  const kidSeg = isP() && S.kids.length ? `<div class="seg" role="group" aria-label="Child">${S.kids.map(k => `<button data-act="kid" data-v="${k.id}" aria-pressed="${S.kid === k.id}">${esc(k.name)}</button>`).join('')}</div>` : '';
  const bookSel = S.books.length > 1 ? `<select class="sel" data-book>${S.books.map(b => `<option value="${b.id}"${b.id === S.bookId ? ' selected' : ''}>${esc(b.title)}</option>`).join('')}</select>` : `<span class="brand">${esc(S.meta.title)}</span>`;
  /* the child: the same Books button as the English and French pages (cover, title, "Books"); it opens the library there (./#lib, js/kid-links.js) */
  const kidBooks = `<a class="bookbtn" href="./#lib=math" aria-label="Change book: ${esc(S.meta.title)}">${S.meta.cover ? `<img src="mathbooks/${S.bookId}/${S.meta.cover}" alt="">` : ''}<span class="bbt">${esc(S.meta.title)}</span><span class="bbc">Books</span></a>`;
  const langSel = isP() ? `<select class="sel" data-lang aria-label="Language">${[['both', '中英'], ['en', 'EN'], ['zh', '中文']].map(([k, l]) => `<option value="${k}"${S.lang === k ? ' selected' : ''}>${l}</option>`).join('')}</select>` : '';
  $('#bar').innerHTML = `<button class="tool" id="navbtn" data-act="nav" aria-label="Contents">☰</button><span class="brand">${isP() ? zI('Math desk', '数学批改台') : 'Math'}</span>${isP() ? bookSel : kidBooks}${kidSeg}<span class="grow"></span><button class="tool${PROT.on ? ' on' : ''}" data-act="prot" title="Protractor" aria-label="Protractor">${PROT_ICON} <span class="pw">${isP() ? zI('Protractor', '量角器') : 'Protractor'}</span></button>${isP() ? `<a class="tool subj" href="./#library">${zI('Books', '书库')}</a>` : '<a class="tool subj home" href="home.html"><span aria-hidden="true">⌂</span> <span>Home</span></a>'}${langSel}<button class="tool" data-act="fs" data-v="-1" aria-label="Smaller text">A−</button><button class="tool" data-act="fs" data-v="1" aria-label="Larger text">A+</button><button class="tool" data-act="out">${isP() ? zI('Sign out', '退出') : esc(S.me.name || '') + ' · Sign out'}</button>`;
  if (!isP() && window.KID) KID.menu();
}
function navI(t, id, num, title, chip, cur) { return `<button class="nav-i" data-go="${t}" data-id="${esc(id)}" aria-current="${cur}"><span class="num">${num}</span><span class="t">${title}</span>${chip || ''}</button>` }
function renderNav() {
  const ch = curCh(), cm = chMeta(), v = S.view;
  let h = `<button class="nav-i bookhome" data-go="home" aria-current="${v.t === 'home'}">${S.meta.cover ? `<img src="mathbooks/${S.bookId}/${S.meta.cover}" alt="">` : ''}<span class="t"><b>${esc(S.meta.title)}</b><small>${isP() ? zI('Contents', '目录') : 'Contents'}</small></span></button><select class="sel chsel" data-ch aria-label="Chapter">${chapterList().map(c => `<option value="${c.n}"${c.n === ch.n ? ' selected' : ''}>${c.n}. ${esc(c.title)}</option>`).join('')}</select><div class="navh">${isP() ? zI('Chapter ' + ch.n, '第 ' + ch.n + ' 章') : 'Chapter ' + ch.n}</div>`;
  for (const s of ch.sections) {
    const set = cm.sets.find(x => x.id === s.id);
    const probs = []; walkB(s.b, b => { if (b.t === 'problem') probs.push(b.id) });
    const tried = probs.filter(q => S.st.problems[q] && (S.st.problems[q].tries.length || S.st.problems[q].shown)).length;
    const pchip = probs.length ? `<span class="chip${tried === probs.length ? ' ok' : ''}">${tried}/${probs.length}</span>` : '';
    const num = s.kind === 'section' ? s.id : s.kind === 'review' ? 'R' : 'C';
    const cur = (v.t === 'sec' && v.id === s.id) || (v.t === 'set' && set && v.id === set.id);
    h += navI('sec', s.id, num, esc(s.title), set ? setChip(set) || pchip : pchip, cur);
  }
  if (EX.pts && !isP()) h += '<div class="navh">Practise again</div>' + navI('know', '', '◔', 'My points to practise', '', v.t === 'know');
  const prac = (S.st.custom || []);
  if (prac.length) { h += `<div class="navh">${isP() ? zI('Practice sets', '错题练习') : 'Practice sets'}</div>`; for (const c of prac) h += navI('set', c.id, '✎', esc(c.title), setChip(setById(c.id)), v.t === 'set' && v.id === c.id) }
  if ((S.st.reports || []).length || isP()) { h += `<div class="navh">${isP() ? zI('Reports', '分析报告') : 'Reports'}</div>`; h += navI('reports', '', '📄', isP() ? zI('Analysis reports', '分析报告') : 'Analysis reports', `<span class="chip">${(S.st.reports || []).filter(r => isP() || !r.hidden).length}</span>`, v.t === 'reports') }
  if (isP()) {
    h += `<div class="navh">${zI('Parent', '家长')}</div>`;
    h += navI('progress', '', '▦', zI('Progress', '学习进度'), '', v.t === 'progress');
    if (EX.pts) { h += navI('know', '', '◔', zI('Knowledge points', '知识点分析'), '', v.t === 'know'); const an = Object.values(S.ana.q).filter(e => e.queued).length; h += navI('analysis', '', '🔍', zI('Step analysis', '步骤分析'), an ? `<span class="chip fix">${an}</span>` : '', v.t === 'analysis') }
    const wn = wrongList().length;
    h += navI('wrong', '', '✗', zI('Wrong-question book', '错题本'), `<span class="chip ${wn ? 'bad' : ''}">${wn}</span>`, v.t === 'wrong');
    h += navI('practice', '', '✎', zI('Practice sets', '错题练习卷'), `<span class="chip">${prac.length}</span>`, v.t === 'practice');
  }
  $('#nav').innerHTML = h;
}
function walkB(bl, fn) { for (const b of bl || []) { fn(b); if (b.b) walkB(b.b, fn) } }

/* ---------- book page ---------- */
function rSection(id, setId) {
  if (String(id).startsWith('P:')) return rPracticeSet(setId);
  const ch = curCh(), sec = ch.sections.find(s => s.id === id) || ch.sections[0];
  let h = '<article class="page">';
  if (sec === ch.sections[0]) {
    h += `<div class="chap"><span class="n">${ch.n}</span><div><span class="lab">Chapter</span><h1>${esc(ch.title)}</h1></div></div>`;
    if (ch.quote) h += `<div class="cquote">${md(ch.quote.h)}<span>— ${esc(ch.quote.who)}</span></div>`;
  }
  h += `<h2>${sec.kind === 'section' ? `<span class="sn">${esc(sec.id)}</span>` : ''}${esc(sec.title)}</h2>`;
  const set = chMeta().sets.find(x => x.id === sec.id);
  h += blocks(sec.b, { sec, set });
  if (set) h += !isP() && window.KID ? KID.card(set) : setBar(set);
  h += pager(sec);
  return h + '</article>';
}
function rHome() {
  const m = S.meta;
  let h = `<article class="page home"><div class="hero">${m.cover ? `<img class="cover" src="mathbooks/${S.bookId}/${m.cover}" alt="Book cover">` : ''}<div>${m.series ? `<div class="lab">${esc(m.series)}</div>` : ''}<h1>${esc(m.title)}</h1><p class="by">${esc(m.author || '')} · ${esc(m.sub || '')}</p><p class="hint">${isP() ? zB('Chapters are added one at a time as they are prepared.', '章节会逐章加入。') : 'Read each section, try every Problem before its solution, then do the exercises.'}</p></div></div>${isP() ? '' : EX.weakBox()}<h2>${isP() ? zI('Contents', '目录') : 'Contents'}</h2><div class="toc">`;
  for (const c of m.chapters) {
    const ch = S.chs[c.n]; let np = 0, tried = 0;
    for (const s of ch.sections) walkB(s.b, b => { if (b.t === 'problem') { np++; const pr = S.st.problems[b.id]; if (pr && (pr.tries.length || pr.shown)) tried++ } });
    const sets = c.sets.map(st => setChip(st)).filter(Boolean).length;
    h += `<button class="tocch" data-go="sec" data-id="${esc(c.sections[0].id)}"><span class="n">${c.n}</span><span class="t"><b>${esc(c.title)}</b><small>${c.sections.filter(s => s.kind === 'section').length} sections · ${np} problems · ${c.sets.reduce((a, s) => a + s.qids.length, 0)} exercises</small></span><span class="chip${tried === np && np ? ' ok' : ''}">${tried}/${np}</span>${sets ? `<span class="chip fix">${sets}/${c.sets.length} sets</span>` : ''}</button>`;
  }
  return h + '</div></article>';
}
function pager(sec) {
  const L = curCh().sections, i = L.indexOf(sec), ci = chapterList().findIndex(c => c.n === curCh().n);
  let p = L[i - 1], n = L[i + 1];
  if (!p && ci > 0) { const pc = chapterList()[ci - 1], ps = pc.sections[pc.sections.length - 1]; p = Object.assign({}, ps, { title: `Ch ${pc.n}: ${ps.title}` }) }
  if (!n && ci < chapterList().length - 1) { const nc = chapterList()[ci + 1], ns = nc.sections[0]; n = Object.assign({}, ns, { kind: 'chap', title: `Chapter ${nc.n}: ${nc.title}` }) }
  return `<div class="acts" style="justify-content:space-between;margin-top:30px;clear:both">${p ? `<button class="btn" data-go="sec" data-id="${p.id}">← ${esc(p.kind === 'section' ? p.id + ' ' + p.title : p.title)}</button>` : '<span></span>'}${n ? `<button class="btn pri" data-go="sec" data-id="${n.id}">${esc(n.kind === 'section' ? n.id + ' ' + n.title : n.title)} →</button>` : ''}</div>`;
}
function blocks(bl, ctx, priv) { return (bl || []).map(b => block(b, ctx, priv)).join('') }
function block(b, ctx, priv) {
  switch (b.t) {
    case 'p': return `<p>${md(b.h)}</p>`;
    case 'clear': return '<div class="clear"></div>';
    case 'math': return `<div class="math-d">${tex(b.h, true)}</div>`;
    case 'h': return `<h3>${md(b.h)}</h3>`;
    case 'right': return `<p class="rq">${md(b.h)}</p>`;
    case 'fig': { const src = figSrc(b.id, priv); if (!src) return ''; return `<figure class="fig ${b.float || 'center'}"><img src="${src}" alt="Figure ${esc(b.id)}" ${figSize(b)} loading="lazy">${b.cap ? `<figcaption>${md(b.cap)}</figcaption>` : ''}</figure>` }
    case 'ol': return `<ol class="blist">${b.items.map(i => `<li>${md(i)}</li>`).join('')}</ol>`;
    case 'ul': return `<ul class="blist">${b.items.map(i => `<li>${md(i)}</li>`).join('')}</ul>`;
    case 'box': return `<div class="box ${esc(b.k)}">${blocks(b.b, ctx, priv)}<div class="clear"></div></div>`;
    case 'quoteblock': return `<div class="qblock">${blocks(b.b, ctx, priv)}</div>`;
    case 'center': return `<div class="centered">${blocks(b.b, ctx, priv)}</div>`;
    case 'problem': return rProblem(b);
    case 'exhead': if (!isP() && window.KID) return ''; { const st = chMeta().sets.find(x => x.id === b.set); return `<div class="exhead" id="ex-${esc(b.set)}"><h3>Exercises</h3>${st ? `<span class="chip">${st.qids.length} questions · ${esc(st.qids[0])}–${esc(st.qids[st.qids.length - 1])}</span>` : ''}</div>` }
    case 'ex': return !isP() && window.KID ? '' : rEx(b, ctx && ctx.set);   /* the child does exercises on their own page; the lesson shows a card */
  }
  return '';
}

/* ---------- answer fields ---------- */
function fieldHTML(f, scope, qid, val, mark, dis) {
  const id = `${scope}|${qid}|${f.fid}`, cls = mark === true ? ' ok' : mark === false ? ' bad' : '';
  const lab = f.label ? `<span class="flab">${md(f.label)}${f.label.endsWith('?') || f.kind === 'choice' ? '' : ' ='}</span>` : '';
  const mk = mark === true ? '<span class="mk">✓</span>' : mark === false ? '<span class="mk">✗</span>' : '';
  if (f.kind === 'choice') return `<span class="fld${cls}">${lab}<span class="choice">${f.choices.map(c => `<button data-choice="${esc(id)}" data-v="${esc(c)}" aria-pressed="${val === c}"${dis ? ' disabled' : ''}>${esc(c)}</button>`).join('')}</span>${mk}</span>`;
  const ph = f.kind === 'set' ? 'e.g. 30, 60, 90' : '', fx = isFx(f);
  return `<span class="fld${cls}">${lab}<input data-fld="${esc(id)}" class="${fx ? 'fx' : f.kind === 'set' ? 'set' : ''}"${fx ? ' data-fx' : ''}${fx && /[A-Z]/.test(f.vars || '') ? ' data-up' : ''}${fx && f.fns ? ` data-fns="${esc(f.fns)}"` : ''} value="${esc(val || '')}" placeholder="${ph}" autocomplete="off" autocapitalize="off" spellcheck="false"${usePad() ? ' inputmode="none"' : ''}${dis ? ' disabled' : ''}>${f.unit ? `<span class="unit">${esc(f.unit === '°' ? '°' : f.unit)}</span>` : ''}<span class="pv" data-pv="${esc(id)}">${fx ? nice(f, val) : preview(val)}</span>${mk}</span>`;
}
/* algebra: the typed answer as the book prints it (formula.js) */
const isFx = f => !!S.fx && S.fx.isFx(f);
const nice = (f, v) => { if (!isFx(f)) return preview(v); const t = S.fx.formula(v, /[A-Z]/.test(f.vars || ''), f.fns); return t ? tex('\\displaystyle ' + t, false) : '' };
function preview(v) {
  if (!v || !/sqrt|√|pi|π|\/|[²³^×*]/i.test(v)) return '';
  const w = S.fx && !/[a-z]/i.test(String(v).replace(/sqrt|pi/gi, '')) ? S.fx.formula(v) : ''; if (w) return '= ' + tex(w, false);   /* read as the server reads it: a bracket left open is closed */
  let t = String(v).replace(/√\s*\(([^)]*)\)/g, '\\sqrt{$1}').replace(/sqrt\s*\(([^)]*)\)/gi, '\\sqrt{$1}').replace(/√\s*(\d+)/g, '\\sqrt{$1}').replace(/sqrt\s*(\d+)/gi, '\\sqrt{$1}').replace(/π|pi/gi, '\\pi ').replace(/\*/g, '\\cdot ');
  t = t.replace(/([\w.\\{}]+)\s*\/\s*([\w.\\{}]+)/g, '\\frac{$1}{$2}');
  return '= ' + tex(t, false);
}
function partsHTML(parts, scope, qid, ans, marks, dis, noKeys) {
  let h = '';
  for (const p of parts) {
    if (p.mode !== 'auto') continue;
    h += `<div class="part">${p.part ? `<span class="pl">(${esc(p.part)})</span>` : ''}${p.fields.map(f => fieldHTML(f, scope, qid, ans && ans[f.fid], marks ? marks[f.fid] : undefined, dis)).join('')}</div>`;
  }
  if (!h) return '';
  if (dis || noKeys || !parts.some(p => p.mode === 'auto' && p.fields.some(f => f.kind !== 'choice'))) return `<div class="ans">${h}</div>`;
  const F = parts.flatMap(p => p.fields || []); if (F.some(isFx)) return `<div class="ans">${h}<div class="keys">${S.fx.keys(F)}</div></div>`;
  const k = (v, l, c) => `<button data-ins="${v}"${c ? ` class="${c}"` : ''}>${l || v}</button>`;
  const pad = usePad()
    ? `<div class="keys pad">${['7', '8', '9'].map(x => k(x)).join('')}${k('+', '+', 'op')}${k('-', '−', 'op')}${k('BS', '⌫', 'op')}${['4', '5', '6'].map(x => k(x)).join('')}${k('§rt', '√', 'op')}${k('§sq', 'x²', 'op')}${k('π', 'π', 'op')}${['1', '2', '3'].map(x => k(x)).join('')}${k('(', '(', 'op')}${k(')', ')', 'op')}${k('/', '/', 'op')}${k('0')}${k('.', '.', 'op')}${k(',', ',', 'op')}${k('×', '×', 'op')}${k('^', 'xⁿ', 'op')}${k('§go', '→', 'op')}${k('NEXT', 'Next ↵', 'op wide')}<button data-kbd="sys" class="op" title="Use the iPad keyboard">⌨</button></div><div class="kbdsw"><button data-kbd="sys">⌨ Switch to iPad keyboard</button></div>`
    : `<div class="keys">${k('§rt', '√')}${k('§sq', 'x²')}${k('^', 'xⁿ')}${k('π')}${k('+')}${k('×')}${k('/')}${k('(')}${k(')')}${k('-', '−')}${k('.')}${TOUCH ? '<button data-kbd="pad" class="padsw" title="Big number pad">123 Number pad</button>' : ''}</div>`;
  return `<div class="ans">${h}${pad}</div>`;
}
const needsInk = q => q.parts.some(p => p.mode !== 'auto' || p.explain);
function inkHTML(key, editable, label) { return `<div class="ink${editable ? '' : ' ro'}" data-ink="${esc(key)}" data-ed="${editable ? 1 : 0}"><div class="itools"><span class="lbl">${label || 'Your working'}</span><span class="tgrp"><button data-t="pen" aria-pressed="true" title="Pen">✎ Pen</button><button data-t="line" title="Straight line (drag)">╱ Line</button><button data-t="circle" title="Circle (drag from the centre)">◯ Circle</button><button data-t="text" title="Text (tap where to type)">T Text</button><button data-t="erase" title="Eraser">⌫ Eraser</button></span>${INK_COLORS.map(([c, n]) => `<button data-t="col" data-v="${c}" class="sw" title="${n}" style="--sw:${c}"><i></i></button>`).join('')}${INK_WIDTHS.map(([w, n]) => `<button data-t="wid" data-v="${w}" class="wd" title="${n}"><i style="height:${Math.max(2, w * 1.3)}px"></i></button>`).join('')}<button data-t="undo" title="Undo">↶</button><button data-t="clear">Clear</button><button data-t="more">+ Space</button><button data-t="big">⤢ Big</button><button data-t="prot" title="Protractor" aria-label="Protractor">${PROT_ICON}</button><button data-t="ruler" title="Ruler" aria-label="Ruler">📏</button><button data-t="setsq" title="Set square" aria-label="Set square"><svg width="18" height="18" viewBox="0 0 18 18" aria-hidden="true"><path d="M3 2v13h13z" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"/></svg></button><button data-t="penonly" title="Ignore fingers and palm">Pencil only</button><span class="st"></span></div><div class="msym" hidden>${MATH_SYMS.map(x => `<button data-s="${esc(x)}">${esc(x)}</button>`).join('')}<button class="tdone" data-s="">✓ Done</button></div><div class="icv"><canvas></canvas></div><div class="itype" hidden></div></div>` }
const MATH_SYMS = ['√', 'π', '°', '∠', '△', '≅', '∼', '∥', '⊥', '≠', '≈', '≤', '≥', '±', '×', '÷', '·', '²', '³', '½', '⅓', '¼', 'θ', 'α', 'β', 'γ', '⌒', '∴', '∵', '→', '⇒', '(', ')', '[', ']', '+', '−', '=', '<', '>', '∞', '∛', '∪', '′'];

/* ---------- in-text Problem ---------- */
/* is the answer shown the one of the last try */
const probSame = (b, last) => { const k = 'p|' + b.id; return sameAns(b, S.drafts[k] || last.ans, last.ans) && !(S.dirty[k] && S.own[k] === last.at) };
/* why there is no ✓ (algebra): the value is right in another form; or the program is not sure how to read it */
const FORM = 'The value is right, but it is not written the way the question asks for yet.', ASK = 'The program is not sure how to read your answer. Compare it with the solution.';
const onlyForm = t => { const w = Object.entries((t && t.res) || {}).filter(([, v]) => v === false); return w.length > 0 && w.every(([k]) => (t.hint || {})[k] === 'form') };
function probRes(b) {
  const pr = S.st.problems[b.id], last = pr && pr.tries[pr.tries.length - 1], k = 'p|' + b.id; if (!last) return '';
  if (!probSame(b, last)) return S.own[k] === last.at ? '' : checkedNote(b, last.ans, last.res, last.st, true, pr.shown);
  if (last.st === 'c') return `<div class="res ok">✓ Correct!${b.mode === 'mixed' ? ' Now read the solution to check your explanation.' : ''}</div>`;
  if (last.st === 'w' && onlyForm(last)) return `<div class="res bad">✗ ${FORM}</div>`;
  if (last.st === 'pending' && Object.values(last.hint || {}).includes('ask')) return `<div class="res wait">✎ ${ASK}</div>`;
  if (last.st === 'w') return `<div class="res bad">✗ Not yet. ${pr.shown ? '' : 'Try again, or open the solution.'}</div>`;
  return '<div class="res wait">✎ Done. Compare your work with the solution.</div>';
}
function rProblem(b) {
  const pr = S.st.problems[b.id] || { tries: [], shown: false };
  const last = pr.tries[pr.tries.length - 1];
  const done = pr.shown;
  const lastOk = last && last.st === 'c';
  const solved = pr.tries.some(t => t.st === 'c');
  let h = `<section class="prob${solved ? ' done' : done ? ' seen' : ''}" id="q-${esc(b.id)}"><div class="ph"><span>Problem ${esc(b.id)}</span><span class="grow"></span>${solved ? '<span class="pst">✓ solved</span>' : done ? '<span class="pst">solution read</span>' : pr.tries.length ? `<span class="pst">${last.st === 'pending' ? 'done' : 'not yet'}</span>` : ''}</div><div class="pb">`;
  h += `<div class="stmt">${blocks(b.b, {})}</div><q-orig book="${esc(S.bookId)}" q="${esc(b.id)}"></q-orig>`;
  if (b.hints && b.hints.length && !done) { const n = S.hintN['p' + b.id] || 0; h += `<div class="hints">${b.hints.slice(0, n).map((x, i) => `<div class="hint"><b>Hint ${i + 1}.</b> ${md(x)}</div>`).join('')}${n < b.hints.length ? `<button class="lnk" data-act="hint" data-q="p${esc(b.id)}">💡 ${n ? 'Another hint' : 'Hint'}</button>` : ''}</div>` }
  if (isP()) return h + parentProblem(b, pr) + '</div></section>';
  const ans = S.drafts ? (S.drafts['p|' + b.id] || (last && last.ans) || {}) : {};
  const marks = last && probSame(b, last) ? last.res : null;
  h += partsHTML(b.parts, 'p', b.id, ans, marks, done);
  if (needsInk(b)) h += inkHTML('p-' + b.id, !done, b.mode === 'auto' ? 'Working (optional)' : 'Write your answer here');
  h += `<div data-pres="${esc(b.id)}">${probRes(b)}</div>`;
  if (!done) {
    h += `<div class="acts">${b.mode !== 'write' ? `<button class="btn pri" data-act="ptry" data-q="${esc(b.id)}">Check my answer</button>` : `<button class="btn pri" data-act="ptry" data-q="${esc(b.id)}">I'm done</button>`}`;
    h += S.confirmGiveUp === b.id ? `<button class="btn warn" data-act="pshow" data-q="${esc(b.id)}">Show it anyway</button><span class="msg">Have a real go first — that's how this book works.</span>` : `<button class="btn" data-act="pshow" data-q="${esc(b.id)}">${pr.tries.length ? 'Show the solution' : "I'm stuck — show the solution"}</button>`;
    h += '</div>';
  }
  if (done) h += solBox('psol', b.id, 'Solution for Problem ' + b.id);
  return h + '</div></section>';
}
/* an official solution on the page (kind: psol or esol) is fetched by itself, also after a reload or when it was opened on another device. Only its own
   box is written again when it comes, so nothing on the page moves or loses the focus. Not reached: the reason and "Try again", never "Loading" for ever */
const SOLW = {};   /* book, child, kind, question -> 1 on its way, or {t: why it did not come} */
const solKey = (kind, q) => [B(), kind, q].join('|');
function solBox(kind, q, title) { solLoad(kind, q); return `<div data-sol="${kind}|${esc(q)}" data-title="${esc(title)}">${solInner(kind, q, title)}</div>` }
function solInner(kind, q, title) {
  const w = SOLW[solKey(kind, q)]; if (S[kind][q] || !w || w === 1) return solHTML(S[kind][q], title);
  return `<div class="sol"><div class="sh">${esc(title)}</div><p class="empty" role="alert">${zI('The solution could not be opened: ', '解答打不开：')}${esc(w.t)}</p><div class="acts"><button class="btn" data-act="solagain" data-q="${esc(q)}" data-k="${kind}">${zI('Try again', '重试')}</button></div></div>`;
}
function solLoad(kind, q, again) {
  const k = solKey(kind, q); if (S[kind][q] || SOLW[k] === 1 || (SOLW[k] && !again)) return; SOLW[k] = 1;
  const show = () => document.querySelectorAll(`[data-sol="${CSS.escape(kind + '|' + q)}"]`).forEach(el => { el.innerHTML = solInner(kind, q, el.dataset.title) });
  api(`/api/math/${kind}?${B()}&qid=${encodeURIComponent(q)}`).then(d => { delete SOLW[k]; if (solKey(kind, q) === k) S[kind][q] = d }, e => { SOLW[k] = { t: e.status ? e.message : zP('there is no connection.', '没有连接。') } }).then(show);
  if (again) show();
}
function solHTML(sol, title) { if (!sol) return `<div class="sol"><div class="sh">${esc(title)}</div><p class="empty">Loading…</p></div>`; return `<div class="sol"><div class="sh">${esc(title)}</div>${blocks(sol.b, {}, sol.figs)}<div class="clear"></div></div>${sol.explain && sol.explain.text ? `<div class="sol"><div class="sh">${zI('Detailed explanation', '详细讲解')}</div>${mdLong(sol.explain.text)}</div>` : ''}` }
/* a longer text: headings, lists, formulas on their own line; everything else goes through md(), which escapes it */
function mdLong(t) {
  let h = '', li = '', buf = []; const par = () => { if (buf.length) h += `<p>${md(buf.join(' '))}</p>`; buf = [] }, end = () => { par(); if (li) h += `</${li}>`; li = '' };
  String(t).replace(/\r/g, '').replace(/\$\$[\s\S]+?\$\$/g, m => '\n' + m.replace(/\s*\n\s*/g, ' ') + '\n').split('\n').forEach(s => { let m; s = s.trim(); if (!s) par(); else if (/^(-{3,}|\*{3,})$/.test(s)) end(); else if (m = /^(#{1,6})\s+(.*)$/.exec(s)) { end(); h += m[1].length < 3 ? `<h3>${md(m[2])}</h3>` : `<h4>${md(m[2])}</h4>` } else if (/^\$\$.*\$\$$/.test(s)) { par(); h += md(s) } else if (m = /^(?:([-*•])|(\d+)[.)])\s+(.*)$/.exec(s)) { const k = m[1] ? 'ul' : 'ol'; par(); if (li !== k) { end(); li = k; h += k === 'ol' && +m[2] > 1 ? `<ol start="${+m[2]}">` : `<${k}>` } h += `<li>${md(m[3])}</li>` } else { if (li && !buf.length) end(); buf.push(s) } }); end(); return `<div class="mdl">${h}</div>` }
function keyText(key) {
  if (!key) return '';
  return key.parts.map(p => {
    const pre = p.part ? `(${p.part}) ` : '';
    if (p.mode !== 'auto') return pre + ({ proof: zI('proof — mark by hand', '证明题，家长批改'), manual: zI('drawing / written — mark by hand', '作图或文字题，家长批改'), open: zI('discussion — no fixed answer', '开放讨论，无固定答案') })[p.mode];
    return pre + p.fields.map(f => `${f.label ? md(f.label) + (f.label.endsWith('?') ? ' ' : ' = ') : ''}${f.kind === 'set' ? esc(f.vs.join(', ')) + (f.unit === '°' ? '°' : '') : esc(f.v) + (f.unit === '°' ? '°' : f.unit ? ' ' + esc(f.unit) : '')}${f.tol ? ` (±${f.tol})` : ''}`).join('; ') + (p.explain ? ' ' + zI('+ explanation', '＋说明') : '');
  }).join(' &nbsp;·&nbsp; ');
}
function parentProblem(b, pr) {
  const key = S.keys[b.id];
  let h = `<div class="keyline"><span class="kl">${zI('Answer', '答案')}</span><span>${keyText(key)}</span></div>`;
  if (!S.kid) return h;
  if (!pr.tries.length && !pr.shown) h += `<div class="tries">${zI('Not tried yet', '还没做')}</div>`;
  else {
    h += `<div class="tries">${pr.tries.map((t, i) => `${i + 1}. ${t.st === 'c' ? '✓' : t.st === 'w' ? '✗' : '✎'} ${esc(Object.values(t.ans || {}).join(', '))} <span style="color:var(--faint)">${when(t.at)}</span>`).join('<br>')}${pr.shown ? `<br>${pr.gaveUp ? zI('Opened the solution without trying', '没尝试就看了讲解') : zI('Opened the solution', '已看讲解')} · ${when(pr.shownAt)}` : ''}</div>`;
  }
  if (needsInk(b)) h += inkHTML('p-' + b.id, false, zI("Child's handwriting", '孩子的手写'));
  h += `<button class="lnk" data-act="psol" data-q="${esc(b.id)}">${S.open['p' + b.id] ? '▾' : '▸'} ${zI('Solution', '讲解')}</button>`;
  if (S.open['p' + b.id]) h += solBox('psol', b.id, 'Solution for Problem ' + b.id);
  return h;
}
function when(t) { if (!t) return ''; const d = new Date(t); return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric' }) + ' ' + d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }) }

/* ---------- exercises ---------- */
function rEx(b, set) {
  set = set || setOfQ(b.id);
  const a = viewAttempt(set.id) || null;
  const st = finalSt(a, b.id);
  const r0 = a && a.rounds[0] && a.rounds[0].q[b.id], r1 = a && a.rounds[1] && a.rounds[1].q[b.id];
  let h = `<div class="ex st-${st || ''}" id="q-${esc(b.id)}"><div class="en">${esc(b.id)}${b.star ? '<span class="star">★</span>' : ''}</div><div class="eb">`;
  if (b.source) h += `<div class="src">(Source: ${esc(b.source)})</div>`;
  h += `<div class="stmt">${blocks(b.b, {})}</div>`;
  const n = S.hintN[b.id] || 0;
  if (b.hints && b.hints.length) {
    h += `<div class="hints">${b.hints.slice(0, n).map((x, i) => `<div class="hint"><b>Hint ${i + 1}.</b> ${md(x)}</div>`).join('')}${n < b.hints.length ? `<button class="lnk" data-act="hint" data-q="${esc(b.id)}">💡 ${n ? 'Another hint' : 'Hint'}</button>` : ''}</div>`;
  }
  if (isP()) return h + parentEx(b, set, a) + '</div></div>';
  const ed = editable(a, b.id);
  const ans = (S.drafts[(a ? a.id : 'new') + '|' + b.id]) || (a && a.draft[b.id]) || {};
  const lastR = r1 || r0;
  const ck = lastCheck(a, b), marks = !ck || !sameAns(b, ans, ck.ans) || S.dirty[a.id + '|' + b.id] ? null : lastR.keep ? r0 && r0.res : lastR.res;
  h += partsHTML(b.parts, a ? a.id : 'new', b.id, ans, marks, !ed);
  if (needsInk(b)) h += inkHTML((a ? a.id : 'new') + '-' + b.id, ed, b.mode === 'auto' ? 'Working (optional)' : 'Write your answer here');
  h += workHTML((a ? a.id : 'new') + '-' + b.id, ed, { ink: needsInk(b) });
  const nC = checksOf(a, b.id);
  if (nC && !sameAns(b, ans, ck.ans)) h += checkedNote(b, ck.ans, ck.res, eff(a, b.id, nC - 1), false, !ed);
  else if (nC) {
    const s0 = eff(a, b.id, 0), s1 = eff(a, b.id, 1);
    const blank0 = a.rounds[0].q[b.id] && a.rounds[0].q[b.id].blank;
    if (nC === 1 && blank0 && s0 === 'w') h += '<div class="res bad">✗ Not answered — write your answer, then submit your corrections.</div>';
    else if (nC === 1 && a.each) h += s0 === 'c' ? '<div class="res ok">✓ Correct</div>' : s0 === 'pending' ? '<div class="res wait">✎ Waiting for a parent to mark</div>' : `<div class="res bad">✗ ${s0 === 'p' ? 'Partly right' : 'Not yet'}. Try once more.</div>`;
    else if (nC === 1) h += s0 === 'c' ? '<div class="res ok">✓ Correct</div>' : s0 === 'pending' ? '<div class="res wait">✎ Waiting for a parent to mark</div>' : `<div class="res bad">✗ ${s0 === 'p' ? 'Partly right — ' : ''}Correct this one, then submit your corrections.</div>`;
    else h += s1 === 'c' ? `<div class="res ok">✓ Correct${s0 !== 'c' ? ' after correction' : ''}</div>` : s1 === 'pending' ? '<div class="res wait">✎ Waiting for a parent to mark</div>' : `<div class="res bad">✗ ${s1 === 'p' ? 'Partly right' : 'Still not right'}</div>`;
  }
  if (nC === 2 && a.rounds[0].q[b.id] && eff(a, b.id, 0) !== 'c') { const fa = kidAns(a, b, 0); if (fa) h += `<div class="firstans">First answer: ${fa}</div>` }
  h += anaBox(b.id);
  if (released(a, b.id) && a === latest(set.id) && !waitingQ(a, b.id)) {
    h += `<button class="lnk" data-act="esol" data-q="${esc(b.id)}">${S.open['e' + b.id] ? '▾' : '▸'} Solution</button>`;
    if (S.open['e' + b.id]) h += solBox('esol', b.id, 'Solution');
  }
  return h + '</div></div>';
}
/* the child's own answers in one round, from the public question (no keys on the child's side) */
function kidAns(a, b, r) {
  const R = a.rounds[r]; if (!R || (a.each && !R.q[b.id])) return '';
  if (R.q[b.id] && R.q[b.id].blank) return '<span class="bad">not answered ✗</span>';
  return ansRes(b, R.ans && R.ans[b.id], R.q[b.id] && R.q[b.id].res);
}
function ansRes(b, ans, res) { ans = ans || {}; res = res || {}; return autoF(b).map(f => `${f.label ? md(f.label) + (f.label.endsWith('?') ? ' ' : ' = ') : ''}<span class="${res[f.fid] ? 'ok' : res[f.fid] === null ? 'wait' : 'bad'}">${(isFx(f) && nice(f, ans[f.fid])) || esc(ans[f.fid] || '—')}${ans[f.fid] && f.unit === '°' ? '°' : ''} ${res[f.fid] ? '✓' : res[f.fid] === null ? '✎' : '✗'}</span>`).join(' &nbsp; ') }
function roundAns(a, qid, r, key) {
  const R = a.rounds[r]; if (!R || (a.each && !R.q[qid])) return '';
  if (R.q[qid] && R.q[qid].blank) return '<span class="bad">not answered</span>';
  const ans = (R.ans && R.ans[qid]) || a.draft[qid] || {}, res = (R.q[qid] && R.q[qid].res) || (r === 1 && a.rounds[0].q[qid] && a.rounds[0].q[qid].res) || {};
  const out = key.parts.filter(p => p.mode === 'auto').flatMap(p => p.fields.map(f => `${p.part ? '(' + p.part + ') ' : ''}${f.label ? md(f.label) + (f.label.endsWith('?') ? ' ' : ' = ') : ''}<span class="${res[f.fid] ? 'ok' : res[f.fid] === null ? 'wait' : 'bad'}">${(isFx(f) && nice(f, ans[f.fid])) || esc(ans[f.fid] || '—')}${ans[f.fid] && f.unit === '°' ? '°' : ''} ${res[f.fid] ? '✓' : res[f.fid] === null ? '✎' : '✗'}</span>`));
  return out.join(' &nbsp; ') || '(handwritten)';
}
function parentEx(b, set, a) {
  const key = S.keys[b.id];
  let h = `<div class="keyline"><span class="kl">${zI('Answer', '答案')}</span><span>${keyText(key)}</span></div>`;
  if (S.kid && a) {
    const ans = a.draft[b.id] || {};
    const hasAuto = key.parts.some(p => p.mode === 'auto');
    const nC = checksOf(a, b.id);
    if (hasAuto && !nC) h += `<div class="tries">${zI("Child's answer (not submitted)", '孩子的答案（未提交）')} <b>${key.parts.filter(p => p.mode === 'auto').flatMap(p => p.fields.map(f => (p.part ? `(${p.part}) ` : '') + esc(ans[f.fid] || '—'))).join(' &nbsp; ')}</b></div>`;
    for (let r = 0; r < nC; r++) {
      if (hasAuto) h += `<div class="tries">${roundAns(a, b.id, r, key)}</div>`;
      const auto = a.rounds[r].q[b.id] ? a.rounds[r].q[b.id].st : null, m = a.marks[b.id + '|' + r];
      h += `<div class="pmark"><span class="r">${r === 0 ? zI('1st marking', '第一次批改') : zI('2nd marking', '第二次批改')}</span>${['c', 'p', 'w'].map(v => `<button class="${v}" data-act="mark" data-a="${a.id}" data-q="${esc(b.id)}" data-r="${r}" data-v="${v}" aria-pressed="${(m || auto) === v}">${{ c: '✓', p: '½', w: '✗' }[v]}</button>`).join('')}<span class="auto">${m ? zI('set by parent', '家长改判') + ` · <button class="lnk" data-act="mark" data-a="${a.id}" data-q="${esc(b.id)}" data-r="${r}" data-v="">${zI('undo', '撤销')}</button>` : auto === 'pending' ? zI('waiting for you', '等你批改') : zI('automatic', '自动批改')}</span></div>`;
    }
    const own = needsInk(b) || (a.inked && a.inked[b.id]), fw = firstWrong(b.id) === a;
    if (own) h += inkHTML(a.id + '-' + b.id, false, zI("Child's handwriting", '孩子的手写'));
    h += workHTML(a.id + '-' + b.id, false, { ink: own, add: fw });
    if (fw) h += anaBtn(b.id) + anaBox(b.id);
  } else if (S.kid) h += `<div class="tries">${zI('Not attempted yet', '还没做')}</div>`;
  h += `<button class="lnk" data-act="esol" data-q="${esc(b.id)}">${S.open['e' + b.id] ? '▾' : '▸'} ${zI('Solution', '解答')}</button>`;
  if (S.open['e' + b.id]) h += solBox('esol', b.id, 'Solution');
  return h;
}
function setBar(set) {
  const a = viewAttempt(set.id);
  const span = set.qids.length > 1 ? `${set.qids[0]}–${set.qids[set.qids.length - 1]}` : set.qids[0];
  let h = `<div class="setbar" id="setbar-${esc(set.id)}"><div class="row"><span class="title">${esc(set.kind === 'section' ? 'Exercises ' + span : set.title + ' · ' + span)}</span>`;
  if (isP()) {
    if (!S.kid) return h + '</div></div>';
    const all = attemptsOf(set.id);
    if (!a) return h + `<span class="grow"></span><span class="chip">${zI('not started', '还没开始')}</span></div></div>`;
    if (all.length > 1) h += `<select class="sel" data-att="${esc(set.id)}">${all.map((x, i) => `<option value="${x.id}"${x.id === a.id ? ' selected' : ''}>${lang() === 'zh' ? `第 ${all.length - i} 次` : lang() === 'en' ? `Attempt ${all.length - i}` : `Attempt ${all.length - i} · 第 ${all.length - i} 次`} · ${when(x.createdAt)}</option>`).join('')}</select>`;
    h += '<span class="grow"></span>';
    for (let r = 0; r < a.rounds.length; r++) { const s = score(a, set, r); h += `<span class="score chip ${r ? 'bad' : 'fix'}">${r ? zI('2nd', '第二次') : zI('1st', '第一次')} ${s.c}/${s.n}${s.pend ? ` · ${s.pend} ${zI('to mark', '待批')}` : ''}</span>` }
    if (!a.rounds.length) h += `<span class="chip">${zI('in progress', '在做')}</span>`;
    if (a.afterSol) h += `<span class="chip key">${zI('Started after reading the solutions', '看过解答后重做')}</span>`;
    h += '</div><div class="row" style="margin-top:8px">';
    if (a.each || a.rounds.length >= 2) h += `<button class="btn sm${released(a) ? ' ok' : ''}" data-act="rel" data-a="${a.id}" data-v="${released(a) ? 0 : 1}">${released(a) ? zI('Solutions open to the child — hide', '孩子可看解答 — 点此隐藏') : zI('Solutions hidden — open for the child', '解答未开放 — 点此给孩子看')}</button>`;
    h += `<span class="grow"></span>${S.confirmDel === a.id ? `<button class="btn sm warn" data-act="adel" data-a="${a.id}">${zI('Tap again to delete this attempt', '再点一次删除这次作答')}</button>` : `<button class="btn sm" data-act="adel" data-a="${a.id}">${zI('Delete attempt', '删除这次作答')}</button>`}`;
    return h + '</div></div>';
  }
  h += '<span class="grow"></span>';
  if (!a || a.rounds.length === 0) {
    const filled = set.qids.filter(q => { const d = S.drafts[(a ? a.id : 'new') + '|' + q] || (a && a.draft[q]); return d && Object.values(d).some(v => v) }).length;
    h += `<span class="score">${filled}/${set.qids.length} answered</span><button class="btn pri" data-act="submit" data-set="${esc(set.id)}">Submit for marking</button>`;
  } else if (a.rounds.length === 1) {
    const s = score(a, set, 0);
    h += `<span class="score chip fix">1st marking ${s.c}/${s.n}</span>${s.c < s.n ? `<button class="btn pri" data-act="submit" data-set="${esc(set.id)}">Submit corrections</button>` : `<button class="btn pri" data-act="submit" data-set="${esc(set.id)}">Finish</button>`}`;
  } else {
    const s0 = score(a, set, 0), s1 = score(a, set, 1);
    h += `<span class="score chip fix">1st ${s0.c}/${s0.n}</span><span class="score chip ${s1.c === s1.n ? 'ok' : 'bad'}">2nd ${s1.c}/${s1.n}</span>${released(a) ? '' : '<span class="chip">Solutions open when a parent allows it</span>'}<button class="btn" data-act="again" data-set="${esc(set.id)}">Start again</button>`;
  }
  if (S.msg && S.msg.set === set.id) h += `</div><div class="msg${S.msg.err ? ' err' : ''}">${esc(S.msg.t)}`;
  return h + '</div></div>';
}

/* practice set page: exercises gathered from the book, marked the same way */
function rPracticeSet(id) {
  const set = setById(id); if (!set) return '<div class="desk"><p class="empty">This practice set was removed.</p></div>';
  let h = `<article class="page"><h2>${esc(set.title)}</h2><p style="font-family:var(--ui);color:var(--soft)">${set.qids.length} questions from the book.</p>`;
  for (const q of set.qids) { const f = exBlock(q); if (f) h += rEx(f.b, set) }
  return h + setBar(set) + '</article>';
}

/* ---------- parent pages ---------- */
function rProgress() {
  if (!S.kid) return `<div class="desk"><h2>${zI('Progress', '学习进度')}</h2><p class="inst">${zB('Add a child on the English marking desk first.', '请先在英语批改台添加孩子。')}</p></div>`;
  let h = `<div class="desk"><h2>${zI('Progress', '学习进度')}</h2><p class="inst">${zB('Problems in the text are tried first and then the solution opens. Exercise sets are marked automatically twice; handwritten answers wait for you.', '正文 Problems 先做再看讲解；练习题自动批改两次，手写题等你批改。')}</p>`;
  const ar = !!S.st.autoRel;
  h += `<div class="relset"><div class="rl">${zI('Exercise solutions, after the second marking', '练习题解答（第二次批改之后）')}</div><div class="seg"><button data-act="autorel" data-v="0" aria-pressed="${!ar}">${zI('I open each set', '由我逐套开放')}</button><button data-act="autorel" data-v="1" aria-pressed="${ar}">${zI('Open automatically', '自动开放')}</button></div><p class="inst">${zB('Answers you still have to mark stay closed either way. If the child starts a set again after reading its solutions, the new attempt is labelled.', '无论哪种方式，等你批改的题在批改前都不开放解答。孩子看过解答后再重做，这次作答会有标记。')}</p></div>`;
  h += `<table class="t"><thead><tr><th>${zI('Section', '小节')}</th><th>${zI('Problems tried', '正文题已做')}</th><th>${zI('Exercises', '练习')}</th><th>${zI('1st marking', '第一次')}</th><th>${zI('2nd marking', '第二次')}</th><th>${zI('To mark', '待批')}</th><th>${zI('Last', '最近')}</th></tr></thead><tbody>`;
  for (const cm of chapterList()) for (const s of S.chs[cm.n].sections) {
    if (s === S.chs[cm.n].sections[0]) h += `<tr><th colspan="7" style="background:var(--accent-soft);color:var(--accent)">${zI('Chapter ' + cm.n + ' · ' + esc(cm.title), '第 ' + cm.n + ' 章 · ' + esc(cm.title))}</th></tr>`;
    const probs = []; walkB(s.b, b => { if (b.t === 'problem') probs.push(b.id) });
    const tried = probs.filter(q => S.st.problems[q] && S.st.problems[q].tries.length).length, gave = probs.filter(q => S.st.problems[q] && S.st.problems[q].gaveUp).length;
    const set = cm.sets.find(x => x.id === s.id), a = set && latest(set.id);
    const s0 = a && a.rounds[0] ? score(a, set, 0) : null, s1 = a && a.rounds[1] ? score(a, set, 1) : null;
    const pend = a ? set.qids.filter(q => waitingQ(a, q)).length : 0;
    h += `<tr><td><button class="lnk" data-go="sec" data-id="${s.id}">${s.kind === 'section' ? s.id + ' ' : ''}${esc(s.title)}</button></td><td class="n">${probs.length ? `${tried}/${probs.length}${gave ? ` · ${gave} ${zI('gave up', '直接看讲解')}` : ''}` : '—'}</td><td class="n">${set ? set.qids.length : '—'}</td><td class="n">${s0 ? `${s0.c}/${s0.n}` : '—'}</td><td class="n">${s1 ? `${s1.c}/${s1.n}` : '—'}</td><td class="n">${pend || ''}</td><td class="n">${a ? when(a.updatedAt) : ''}</td></tr>`;
  }
  return h + '</tbody></table></div>';
}
/* wrong-question book: from every non-deleted attempt, the newest result per question */
function wrongList() {
  if (!S.st || !S.kid) return [];
  const seen = new Map();
  const atts = S.st.attempts.filter(a => !a.deleted && a.rounds.length).sort((x, y) => String(y.createdAt).localeCompare(String(x.createdAt)));
  for (const a of atts) {
    const set = setById(a.set); if (!set) continue;
    for (const q of set.qids) {
      if (seen.has(q)) continue;
      const nC = checksOf(a, q); if (!nC) continue;
      const s0 = eff(a, q, 0), s1 = nC >= 2 ? eff(a, q, 1) : null;
      if (s0 === 'c' && (s1 === null || s1 === 'c')) { seen.set(q, null); continue }
      const status = s1 === null ? (s0 === 'pending' ? 'pending' : s0 === 'p' ? 'partial' : 'first') : (s1 === 'c' ? 'fixed' : s1 === 'pending' ? 'pending' : s1 === 'p' ? 'partial' : 'still');
      seen.set(q, { qid: q, kind: 'ex', a, set, s0, s1, status, at: a.updatedAt });
    }
  }
  const o = [...seen.values()].filter(Boolean);
  for (const [q, pr] of Object.entries(S.st.problems || {})) {
    const first = pr.tries[0];
    if (pr.gaveUp || (first && first.st === 'w')) o.push({ qid: q, kind: 'prob', pr, status: pr.gaveUp ? 'gaveup' : 'probwrong', at: (first && first.at) || pr.shownAt });
  }
  return o;
}
const WST = { partial: ['Partly right', '部分正确', 'key'], still: ['Still wrong after correction', '订正后仍错', 'bad'], fixed: ['Corrected in 2nd marking', '订正后改对', 'fix'], first: ['Wrong in 1st marking', '第一次批改错', 'bad'], pending: ['Waiting for your marking', '等待家长批改', 'key'], gaveup: ['Problem: opened solution without trying', '正文题：没做就看讲解', 'key'], probwrong: ['Problem: first try wrong', '正文题：第一次做错', 'fix'] };
function rWrong() {
  if (!S.kid) return rProgress();
  const L = wrongList().filter(w => S.wf === 'all' || (S.wf === 'ex' ? w.kind === 'ex' : S.wf === 'still' ? ['still', 'first', 'partial'].includes(w.status) : w.kind === 'prob'));
  const sel = Object.keys(S.wsel).filter(k => S.wsel[k] && L.some(w => w.qid === k));
  let h = `<div class="desk"><h2>${zI('Wrong-question book', '错题本')}</h2><p class="inst">${zB('Tick questions, then export them as a PDF for Claude (or another AI or a teacher), or turn them into a practice set for the child. Upload the analysis you get back under Analysis reports.', '勾选题目后，可以导出成 PDF 交给 Claude（或其他 AI、老师）讲解，也可以生成一份错题练习卷给孩子再做。拿到的分析报告在「分析报告」里上传。')}</p>`;
  h += `<div class="filters"><div class="seg">${[['all', 'All', '全部'], ['still', 'Not yet right', '仍未做对'], ['ex', 'Exercises', '练习题'], ['prob', 'Text problems', '正文题']].map(([k, e, z]) => `<button data-act="wf" data-v="${k}" aria-pressed="${S.wf === k}">${zI(e, z)}</button>`).join('')}</div><button class="btn sm" data-act="wall">${zI('Select all', '全选')}</button><button class="btn sm" data-act="wnone">${zI('Clear', '清空')}</button><span style="flex:1"></span><label style="font-size:14px"><input type="checkbox" id="xsol" ${S.xsol !== false ? 'checked' : ''}> ${zI('include official solutions', '附官方解答')}</label><button class="btn pri" data-act="export"${sel.length ? '' : ' disabled'}>${zI('Export PDF', '导出 PDF')} (${sel.length})</button><button class="btn" data-act="mkprac"${sel.some(q => L.find(w => w.qid === q && w.kind === 'ex')) ? '' : ' disabled'}>${zI('Make practice set', '生成练习卷')}</button></div>`;
  if (S.msg && S.msg.set === 'wrong') h += `<div class="msg${S.msg.err ? ' err' : ''}">${esc(S.msg.t)}</div>`;
  if (!L.length) return h + `<p class="empty">${zI('Nothing here yet.', '暂时没有错题。')}</p></div>`;
  h += `<table class="t"><thead><tr><th></th><th>${zI('Question', '题号')}</th><th>${zI('Where', '位置')}</th><th>${zI('Status', '状态')}</th><th>${zI("Child's answers", '孩子的答案')}</th><th>${zI('Date', '日期')}</th></tr></thead><tbody>`;
  for (const w of L) {
    const [e, z, c] = WST[w.status];
    const where = w.kind === 'ex' ? esc(w.set.title) : esc((probBlock(w.qid) || { sec: { id: '' } }).sec.id + ' · Problem');
    let kidAns = '';
    if (w.kind === 'ex') { const ra = r => { const R = w.a.rounds[r]; if (!R || (w.a.each && !(R.q && R.q[w.qid]))) return null; if (R.q[w.qid] && R.q[w.qid].blank) return lang() === 'zh' ? '未作答' : 'blank'; const v = Object.values((R.ans && R.ans[w.qid]) || {}).filter(Boolean); return v.length ? esc(v.join(', ')) : (w.a.inked && w.a.inked[w.qid]) ? '✎' : (lang() === 'zh' ? '未作答' : 'blank') }; const a0 = ra(0), a1 = ra(1); kidAns = a1 != null && a1 !== a0 && !(w.a.rounds[1].q[w.qid] || {}).keep ? `<span class="bad">${a0}</span> → ${a1}` : (a0 || '—') }
    else kidAns = w.pr.tries.map(t => esc(Object.values(t.ans || {}).join(', ')) || '✎').join(' → ') || '—';
    h += `<tr><td><input type="checkbox" data-wsel="${esc(w.qid)}" ${S.wsel[w.qid] ? 'checked' : ''}></td><td class="n"><button class="lnk" data-act="jump" data-q="${esc(w.qid)}" data-k="${w.kind}">${w.kind === 'prob' ? 'Problem ' : ''}${esc(w.qid)}</button></td><td>${where}</td><td><span class="chip ${c}">${zI(e, z)}</span></td><td>${kidAns}</td><td class="n">${when(w.at)}</td></tr>`;
  }
  return h + '</tbody></table></div>';
}
function rPractice() {
  const L = S.st.custom || [];
  let h = `<div class="desk"><h2>${zI('Practice sets', '错题练习卷')}</h2><p class="inst">${zB('Practice sets are made from the wrong-question book. They appear in the child\u2019s contents and are marked the same way.', '练习卷从错题本生成，会出现在孩子的目录里，批改方式一样。')}</p>`;
  if (!L.length) return h + `<p class="empty">${zI('None yet.', '还没有。')}</p></div>`;
  h += `<table class="t"><thead><tr><th>${zI('Title', '名称')}</th><th>${zI('Questions', '题目')}</th><th>${zI('Created', '创建')}</th><th>${zI('Result', '结果')}</th><th></th></tr></thead><tbody>`;
  for (const c of L) { const set = setById(c.id); h += `<tr><td><button class="lnk" data-go="set" data-id="${c.id}">${esc(c.title)}</button></td><td>${c.qids.map(esc).join(', ')}</td><td class="n">${when(c.createdAt)}</td><td>${setChip(set) || '—'}</td><td>${S.confirmDel === c.id ? `<button class="btn sm warn" data-act="pdel" data-id="${c.id}">${zI('Tap again to delete', '再点一次删除')}</button>` : `<button class="btn sm" data-act="pdel" data-id="${c.id}">${zI('Delete', '删除')}</button>`}</td></tr>` }
  return h + '</tbody></table></div>';
}
function rReports() {
  const L = (S.st.reports || []).filter(r => isP() || !r.hidden).slice().reverse();
  let h = `<div class="desk"><h2>${isP() ? zI('Analysis reports', '分析报告') : 'Analysis reports'}</h2>`;
  if (isP()) {
    if (!S.kid) return h + '</div>';
    h += `<p class="inst">${zB('Upload the PDF you got back from Claude, another AI or a teacher. The child can open it unless you hide it.', '上传 Claude、其他 AI 或老师给的 PDF 分析报告。默认孩子能看，可以手动隐藏。')}</p><div class="panel"><div class="acts" style="align-items:center"><input id="rtitle" placeholder="${zO('Title (optional)', '标题（可选）')}" style="min-height:42px;border:1px solid var(--line);border-radius:9px;padding:0 10px;min-width:240px"><input type="file" id="rfile" accept="application/pdf"><button class="btn pri" data-act="rup">${zI('Upload', '上传')}</button></div>${S.msg && S.msg.set === 'rep' ? `<div class="msg${S.msg.err ? ' err' : ''}">${esc(S.msg.t)}</div>` : ''}</div>`;
  }
  if (!L.length) return h + `<p class="empty">${isP() ? zI('No reports yet.', '还没有报告。') : 'No reports yet.'}</p></div>`;
  h += '<table class="t"><tbody>';
  for (const r of L) h += `<tr><td><a href="/api/math/report?${B()}&id=${r.id}" target="_blank" rel="noopener">${esc(r.title || r.name)}</a>${r.title ? `<div style="font-size:13px;color:var(--faint)">${esc(r.name)}</div>` : ''}</td><td class="n">${when(r.at)}</td>${isP() ? `<td><button class="btn sm" data-act="rhide" data-id="${r.id}" data-v="${r.hidden ? 0 : 1}">${r.hidden ? zI('Hidden · show to child', '已隐藏 · 给孩子看') : zI('Visible · hide', '孩子可见 · 隐藏')}</button> ${S.confirmDel === r.id ? `<button class="btn sm warn" data-act="rdel" data-id="${r.id}">${zI('Tap again to delete', '再点一次删除')}</button>` : `<button class="btn sm" data-act="rdel" data-id="${r.id}">${zI('Delete', '删除')}</button>`}</td>` : ''}</tr>`;
  return h + '</tbody></table></div>';
}
function rFigs() {
  if (!S.figcheck) { api('/api/math/figcheck?book=' + encodeURIComponent(S.bookId)).then(d => { S.figcheck = d; render(true) }); return `<div class="desk"><p class="empty">Loading…</p></div>` }
  const ids = Object.keys(S.figcheck).filter(id => !id.startsWith('S'));
  let h = `<div class="desk"><h2>${zI('Figure check', '配图核对')}</h2><p class="inst">${zB('Left: the original from the book. Right: what the page shows. Redrawn figures passed an automatic overlay check (score shown) and a side-by-side look; the rest use the original.', '左边是原书图，右边是网页上显示的图。重画的图都通过了自动重合度比对（显示分数）和人工并排检查，其余用原图。')}</p><div class="figgrid">`;
  for (const id of ids) {
    const d = S.figcheck[id];
    h += `<div class="figcard"><div class="cap"><b>${esc(id)}</b><span>${d.use === 'svg' ? zI('redrawn', '重画') + ` · ${Math.round(d.f1 * 100)}%` : zI('original', '原图')}</span></div><div class="pair"><img src="/api/math/orig?book=${encodeURIComponent(S.bookId)}&fid=${encodeURIComponent(id)}" alt="original"><img src="${figSrc(id)}" alt="shown"></div></div>`;
  }
  return h + '</div></div>';
}

/* ---------- PDF export (print view -> "Save as PDF") ---------- */
async function exportPdf(qids) { S.forceEn = true; try { return await exportPdf0(qids) } finally { S.forceEn = false } }
async function exportPdf0(qids) {
  const withSol = S.xsol !== false;
  const L = wrongList().filter(w => qids.includes(w.qid));
  const out = [];
  out.push(`<div class="ph1">Wrong-question review</div><div class="meta">${esc(S.meta.title)} (${esc(S.meta.sub)}) · Chapters ${[...new Set(L.map(w => parseInt(w.qid)))].sort((a, b) => a - b).join(', ')} · ${new Date().toLocaleDateString()} · ${L.length} question${L.length === 1 ? '' : 's'}</div>`);
  out.push(`<div class="claude"><b>For the tutor (Claude):</b> Below are questions my child got wrong or could not do, from the textbook. Each one shows the question with its figure, my child's answers at the first marking and after correcting, their handwritten working where there is any, and the correct answer${withSol ? ' with the official solution' : ''}. For each question: (1) work out from the child's answers and working what the misunderstanding is; (2) explain the key idea step by step at a level suitable for a school student; (3) give one new similar problem with its answer. Refer to questions by their ID. Finish with a short summary of the patterns you see.</div>`);
  for (const w of L) {
    let h = `<div class="q"><div class="qh"><span>${w.kind === 'prob' ? 'Problem ' : 'Exercise '}${esc(w.qid)}</span><span class="st">${esc(w.kind === 'ex' ? w.set.title : 'In-text problem')} · ${esc(WST[w.status][0])}</span></div>`;
    const blk = w.kind === 'ex' ? exBlock(w.qid) : probBlock(w.qid);
    h += blocks(blk.b.b, {});
    const key = S.keys[w.qid];
    h += '<div class="lab">Child\u2019s answers</div><div class="kid">';
    if (w.kind === 'ex') {
      const s0 = w.s0, s1 = w.s1;
      h += `1st marking: <b>${s0 === 'c' ? '✓ correct' : s0 === 'pending' ? 'handwritten' : s0 === 'p' ? '½ partly right' : '✗ wrong'}</b><br>${roundAns(w.a, w.qid, 0, key)}`;
      if (checksOf(w.a, w.qid) >= 2) h += `<br>After correcting: <b>${s1 === 'c' ? '✓ correct' : s1 === 'pending' ? 'handwritten' : s1 === 'p' ? '½ partly right' : '✗ still wrong'}</b><br>${roundAns(w.a, w.qid, 1, key)}`;
    } else {
      h += w.pr.tries.length ? w.pr.tries.map((t, i) => `Try ${i + 1}: ${esc(Object.values(t.ans || {}).join(', ')) || '(handwritten)'} ${t.st === 'c' ? '✓' : t.st === 'w' ? '✗' : ''}`).join('<br>') : 'Opened the solution without trying.';
    }
    h += '</div>';
    const ik = w.kind === 'ex' ? w.a.id + '-' + w.qid : 'p-' + w.qid;
    const iw = await inkImage(ik);
    if (iw && iw.img) h += `<div class="lab">Child\u2019s handwritten working</div><img class="inkimg" src="${iw.img}">`;
    if (iw && iw.text) h += `<div class="lab">Child\u2019s typed working</div><div class="kid typed">${esc(iw.text).replace(/\n/g, '<br>')}</div>`;
    h += `<div class="lab">Correct answer</div><div class="keyline">${keyText(key)}</div>`;
    if (withSol) {
      try { const sol = w.kind === 'ex' ? (S.esol[w.qid] || (S.esol[w.qid] = await api(`/api/math/esol?${B()}&qid=${encodeURIComponent(w.qid)}`))) : (S.psol[w.qid] || (S.psol[w.qid] = await api(`/api/math/psol?${B()}&qid=${encodeURIComponent(w.qid)}`))); h += `<div class="lab">Official solution</div>${blocks(sol.b, {}, sol.figs)}<div class="clear"></div>` } catch (e) { }
    }
    out.push(h + '</div>');
  }
  const P = $('#print'); P.innerHTML = out.join(''); P.querySelectorAll('img[loading]').forEach(i => i.removeAttribute('loading'));
  await Promise.all([...P.querySelectorAll('img')].map(i => i.complete ? 0 : new Promise(r => { i.onload = i.onerror = r })));
  const t = document.title; document.title = `Wrong questions ${new Date().toISOString().slice(0, 10)}`;
  window.print(); setTimeout(() => { document.title = t }, 1000);
}
async function inkImage(key) {
  try {
    const d = await api(`/api/math/ink?${B()}&key=${encodeURIComponent(key)}`);
    if (!d.strokes || !d.strokes.length) return d.text ? { img: null, text: d.text } : null;
    let maxY = 0; for (const s of d.strokes) for (let i = 1; i < s.p.length; i += 3) maxY = Math.max(maxY, s.p[i]);
    const rawH = Math.max(200, Math.ceil(maxY + 30)), maxH = 12000, scale = rawH > 4000 ? 4000 / Math.min(rawH, maxH) : 1;
    const W = Math.round(1000 * scale), H = Math.round(Math.min(rawH, maxH) * scale), c = document.createElement('canvas'); c.width = W; c.height = H;
    const g = c.getContext('2d'); g.fillStyle = '#fff'; g.fillRect(0, 0, W, H); drawStrokes(g, d.strokes, scale);
    return { img: c.toDataURL('image/png'), text: d.text || '' };
  } catch (e) { return null }
}

/* ---------- handwriting ---------- */
function drawStrokes(g, strokes, k, color) {
  g.lineCap = 'round'; g.lineJoin = 'round';
  for (const s of strokes) {
    const p = s.p; g.strokeStyle = color || s.c || '#111827';
    if (s.k === 't') { drawText(g, s, k, color); continue }
    if (p.length < 6) { g.beginPath(); g.arc(p[0] * k, p[1] * k, (s.w || 2.2) * k * .6, 0, 7); g.fillStyle = g.strokeStyle; g.fill(); continue }
    for (let i = 3; i < p.length; i += 3) { g.beginPath(); g.lineWidth = (s.w || 2.2) * k * (0.55 + (p[i + 2] || 50) / 100 * 0.9); g.moveTo(p[i - 3] * k, p[i - 2] * k); g.lineTo(p[i] * k, p[i + 1] * k); g.stroke() }
  }
}
const TXT_SIZE = 30, TXT_LH = 1.4, TXT_FONT = '"Iowan Old Style","Palatino",Georgia,"Times New Roman",serif';
function drawText(g, s, k, color) {
  g.fillStyle = color || s.c || '#111827'; g.textBaseline = 'top';
  g.font = `${(s.z || TXT_SIZE) * k}px ${TXT_FONT}`;
  (Array.isArray(s.l) ? s.l : String(s.s || '').split('\n')).forEach((ln, i) => g.fillText(ln, s.x * k, (s.y + i * (s.z || TXT_SIZE) * TXT_LH) * k));   /* l: the lines as wrapped when typed (the same on every device) */
}
const TXT_MINW = 40;   /* the narrowest text box, board units */
let TXT_G = null;
const txtW = (t, z) => { if (!TXT_G) TXT_G = document.createElement('canvas').getContext('2d'); TXT_G.font = `${z}px ${TXT_FONT}`; return TXT_G.measureText(t).width };
/* the lines of a text in a box bw wide: the child's own line breaks and the spaces stay (a space where a line breaks ends that line), a word
   longer than the box is cut between characters. The lines of each paragraph put together give the paragraph again: no text gets lost. */
function wrapText(str, bw, z) {
  const out = [];
  for (const para of String(str).split('\n')) {
    let line = '';
    for (const tok of para.match(/\s+|\S+/g) || []) {
      if (/^\s/.test(tok) || txtW((line + tok).replace(/\s+$/, ''), z) <= bw) { line += tok; continue }
      if (line) { out.push(line); line = '' }
      let ch = [...tok];
      while (ch.length > 1 && txtW(ch.join(''), z) > bw) { let i = 1; while (i < ch.length - 1 && txtW(ch.slice(0, i + 1).join(''), z) <= bw) i++; out.push(ch.slice(0, i).join('')); ch = ch.slice(i) }
      line = ch.join('');
    }
    out.push(line);
  }
  return out;
}
/* a typed text: bounding points go in p (from the lines as drawn), so height, eraser and PDF code treat it like a stroke. bw: the width of
   its box; a new or changed text that would run out of the board on the right gets a box up to the right edge; otherwise none (as before) */
function textItem(x, y, str, c, bw, z) {
  z = z || TXT_SIZE;
  if (!bw && x + Math.max(...String(str).split('\n').map(l => txtW(l, z))) > 1000) bw = Math.max(TXT_MINW, Math.floor(1000 - x));
  const L = bw ? wrapText(str, bw, z) : String(str).split('\n');
  const w = Math.max(10, ...L.map(l => txtW(bw ? l.replace(/\s+$/, '') : l, z))), h = L.length * z * TXT_LH;
  const it = { k: 't', x, y, s: str, c, z };
  if (bw) { it.bw = bw; it.l = L }
  it.p = [x, y, 50, x + w, y, 50, x + w / 2, y + h / 2, 50, x, y + h, 50, x + w, y + h, 50];
  return it;
}
const r1 = v => Math.round(v * 10) / 10;
/* moved: only x, y and p change, as a new item (Undo and the handed-in copy share the old one) */
const movedText = (q, dx, dy) => Object.assign({}, q, { x: r1(q.x + dx), y: r1(q.y + dy), p: q.p.map((v, i) => i % 3 === 0 ? r1(v + dx) : i % 3 === 1 ? r1(v + dy) : v) });
function circlePts(cx, cy, r) { const p = []; const n = Math.max(24, Math.min(120, Math.round(r / 3))); for (let i = 0; i <= n; i++) { const a = i / n * Math.PI * 2; p.push(Math.round((cx + r * Math.cos(a)) * 10) / 10, Math.round((cy + r * Math.sin(a)) * 10) / 10, 50) } return p }
const INKS = new Map();
const INK_COLORS = [['#111827', 'Black'], ['#1d4ed8', 'Blue'], ['#c81e3a', 'Red'], ['#15803d', 'Green']];
const INK_WIDTHS = [[1.6, 'Thin'], [2.6, 'Medium'], [4.2, 'Thick']];
try { S.inkC = localStorage.getItem('math.inkc') || '#111827'; S.inkW = +localStorage.getItem('math.inkw') || 2.6 } catch (e) { S.inkC = '#111827'; S.inkW = 2.6 }
const INK_OFF = new Set();   /* one function per board on the page: ends its stroke and removes its listeners when the board leaves */
function mountInks() {
  for (const el of document.querySelectorAll('.ink[data-ink]')) {
    const key = el.dataset.ink; let ink = INKS.get(key);
    if (!ink) { ink = { key, strokes: [], h: 0, undo: [], loaded: false, rev: 0, done: 0 }; INKS.set(key, ink) }
    ink.el = el; ink.ed = el.dataset.ed === '1'; ink.tool = ink.tool || 'pen';
    setupInk(ink);
  }
  for (const i of INKS.values()) i.resel = null;   /* a board that left the page (another question) forgets its selection */
}
function setupInk(ink) {
  const el = ink.el, cv = el.querySelector('canvas'), stEl = el.querySelector('.st');
  const minH = ink.ed ? 220 : 120;
  let place = () => { };   /* the frame of the selected text box (Text tool), set below for a board the child writes on */
  const size = () => { if (!cv.isConnected || !cv.clientWidth) return;   /* a board no longer on the page (or not laid out) has no width: never guess one, ink.k is shared with the board on the page */
    const W = cv.clientWidth; const k = W / 1000; let maxY = 0; for (const s of ink.strokes) for (let i = 1; i < s.p.length; i += 3) maxY = Math.max(maxY, s.p[i]); const hL = Math.max(ink.h || 0, ink.ed ? 260 : 0, maxY + 40); const hp = Math.max(minH, Math.round(hL * k), ink.big ? window.innerHeight - 80 : 0); const dpr = window.devicePixelRatio || 1; cv.style.height = hp + 'px'; const nw = Math.round(W * dpr), nh = Math.round(hp * dpr); if (cv.width !== nw || cv.height !== nh) { cv.width = nw; cv.height = nh } const g = cv.getContext('2d'); g.setTransform(dpr, 0, 0, dpr, 0, 0); g.clearRect(0, 0, W, hp); drawStrokes(g, ink.hide ? ink.strokes.filter(q => q !== ink.hide) : ink.strokes, k); ink.k = k; place() };
  const sync = () => { el.querySelectorAll('[data-t]').forEach(b => { if (['pen', 'line', 'circle', 'text', 'erase'].includes(b.dataset.t)) b.setAttribute('aria-pressed', ink.tool === b.dataset.t); if (b.dataset.t === 'penonly') b.setAttribute('aria-pressed', !!S.penOnly); if (b.dataset.t === 'col') b.setAttribute('aria-pressed', b.dataset.v === S.inkC); if (b.dataset.t === 'wid') b.setAttribute('aria-pressed', +b.dataset.v === S.inkW) }) };
  const tbox = el.querySelector('.itype'), sym = el.querySelector('.msym'), wrap = el.querySelector('.icv');
  let save = null;
  ink.save = null; ink.st = stEl;
  /* one answer area: pen, straight line, circle and text boxes all live on the same canvas. Older answers typed
     in the separate box (ink.text) are shown under the canvas for the parent, and moved onto the canvas when the child edits. */
  const showText = () => {
    tbox.hidden = !ink.text; tbox.textContent = ink.text || '';
    if (!ink.ed) { cv.hidden = !ink.strokes.length && !!ink.text; return }
    if (ink.text) { let maxY = 0; for (const q of ink.strokes) for (let i = 1; i < q.p.length; i += 3) maxY = Math.max(maxY, q.p[i]); ink.strokes.push(textItem(20, ink.strokes.length ? maxY + 30 : 12, ink.text, '#111827')); ink.text = ''; tbox.hidden = true; size(); if (save) save() }
  };
  /* the answer may come after the page was rendered again: it draws on the board that is on the page then (ink.size / showText / save of the latest setupInk) */
  ink.size = size; ink.showText = showText;
  if (!ink.loaded) { ink.loaded = true; ink.pull = () => ink.pulling || (ink.pulling = api(`/api/math/ink?${B()}&key=${encodeURIComponent(ink.key)}`).then(d => { ink.got = true; const mine = inkOpen(ink, d); ink.h = Math.max(d.h || 0, ink.h || 0); ink.text = ink.text || d.text || ''; if (mine && ink.save) { if (ink.key.startsWith('new-') && ink.strokes.length) ink.rev = (ink.rev || 0) + 1; ink.save() }   /* strokes drawn before the saved ones arrived are kept, and what this device could not save when it left */ if (!ink.ed && !ink.strokes.length && !ink.text && ink.el) ink.el.hidden = true; ink.size(); ink.showText() }).finally(() => { ink.pulling = null })); ink.pull().catch(() => { }) }   /* not reached: inkPush asks again before it saves, or the new strokes would replace the old ones */
  else showText();
  const applyBig = () => { el.classList.toggle('big', !!ink.big); document.body.classList.toggle('inkbig', !!ink.big); const b = el.querySelector('[data-t=big]'); if (b) b.textContent = ink.big ? '✓ Done' : '⤢ Big' };
  if (ink.ed) { applyBig(); if (S.tools) S.tools.mark() }
  size(); sync();
  const ro = typeof ResizeObserver !== 'undefined' && wrap ? new ResizeObserver(() => { if (cv.isConnected && cv.clientWidth && Math.abs(cv.clientWidth / 1000 - (ink.k || 0)) > 1e-4) size() }) : null;
  if (ro) ro.observe(wrap);
  if (!ink.ed) { if (ro) { const offRo = () => { ro.disconnect(); INK_OFF.delete(offRo) }; INK_OFF.add(offRo) } return }
  ink.joined = () => { if (sel && !ink.strokes.includes(sel)) unselect(); size() };   /* the writing of another device has come in (inkJoin) */
  /* a change: counted (ink.rev) and saved 900 ms later, one save at a time (inkPush) */
  save = ink.save = () => { ink.rev = (ink.rev || 0) + 1; clearTimeout(ink.t); ink.t = setTimeout(() => inkPush(ink), 900); inkSt(ink) };
  ink.stop = () => { if (cur) end(); dEnd(true) };   /* a hand-in ends the stroke (or the drag of a text box) in progress first */
  el.querySelector('.itools').onclick = e => {
    const t = e.target.closest('[data-t]'); if (!t) return;
    const a = t.dataset.t;
    if (['pen', 'line', 'circle', 'text', 'erase'].includes(a)) { commitText(); unselect(); ink.tool = a }
    else if (a === 'col') { S.inkC = t.dataset.v; if (ink.tool === 'erase') ink.tool = 'pen'; if (ed) ed.ta.style.color = ed.c = S.inkC; try { localStorage.setItem('math.inkc', S.inkC) } catch (x) { } document.querySelectorAll('.ink').forEach(x => x.querySelectorAll('[data-t=col]').forEach(b => b.setAttribute('aria-pressed', b.dataset.v === S.inkC))) }
    else if (a === 'wid') { S.inkW = +t.dataset.v; if (ink.tool === 'erase' || ink.tool === 'text') { ink.tool = 'pen'; unselect() } try { localStorage.setItem('math.inkw', S.inkW) } catch (x) { } document.querySelectorAll('.ink').forEach(x => x.querySelectorAll('[data-t=wid]').forEach(b => b.setAttribute('aria-pressed', +b.dataset.v === S.inkW))) }
    else if (a === 'undo') { if (ed) { ed.ta.value = ed.item ? ed.item.s : ''; commitText() } else { unselect(); const u = ink.undo.pop(); if (u) { ink.strokes = u; size(); save() } } }   /* while typing: the typing is undone */
    else if (a === 'clear') { unselect(); if (ink.strokes.length) { ink.undo.push(ink.strokes.slice()); ink.strokes = []; size(); save() } }
    else if (a === 'more') { ink.h = Math.max(ink.h || 260, cv.clientHeight / ink.k) + 220; size(); save() }
    else if (a === 'prot') { protToggle(); renderBar() }
    else if (a === 'ruler' || a === 'setsq') { if (S.tools) S.tools.toggle(a) }   /* math/tools.js */
    else if (a === 'big') { ink.big = !ink.big; applyBig(); requestAnimationFrame(size) }
    else if (a === 'penonly') { S.penOnly = !S.penOnly; try { localStorage.setItem('math.penonly', S.penOnly ? '1' : '') } catch (e) { } }
    sync();
  };
  /* text boxes (Text tool only): tap a text to select it, double tap it (or Edit) to type, tap an empty place for a new text */
  let ed = null;
  const undoPush = before => { ink.undo.push(before); if (ink.undo.length > 40) ink.undo.shift() };
  const openText = (p, item) => {   /* on the iPad the keyboard opens only when focus() runs in the touch handler itself: no timer here */
    commitText(); unselect();
    if (item) { ink.hide = item; size() }   /* the item stays in the list (and in every save) until the typing is committed */
    const x = item ? item.x : p[0], y = item ? item.y : Math.max(0, p[1] - TXT_SIZE * 0.6), bw = item && item.bw;
    const ta = document.createElement('textarea'); ta.className = 'tedit'; ta.rows = 1; ta.value = item ? item.s : '';
    ta.setAttribute('autocapitalize', 'off'); ta.setAttribute('autocorrect', 'off'); ta.spellcheck = false;
    ta.style.left = (x * ink.k) + 'px'; ta.style.top = (y * ink.k) + 'px'; ta.style.fontSize = ((item ? item.z : TXT_SIZE) * ink.k) + 'px'; ta.style.lineHeight = TXT_LH; ta.style.color = item ? item.c : S.inkC;
    if (bw) { ta.style.whiteSpace = 'pre-wrap'; ta.style.overflowWrap = 'anywhere'; ta.style.width = (bw * ink.k + 11) + 'px' }   /* a box with a width: the text wraps in it as on the board */
    const grow = () => { ta.style.height = 'auto'; ta.style.height = ta.scrollHeight + 'px'; if (bw) return; ta.style.width = '40px'; ta.style.width = Math.min(wrap.clientWidth - x * ink.k - 4, Math.max(140, ta.scrollWidth + 16)) + 'px' };
    ta.oninput = () => { grow(); inkSt(ink) }; ta.onblur = () => setTimeout(() => { if (ed && ed.ta === ta && document.activeElement !== ta) commitText() }, 200);
    ta.onkeydown = e => { if (e.key === 'Escape') ta.blur() };
    wrap.appendChild(ta); ed = { ta, x, y, c: item ? item.c : S.inkC, item }; sym.hidden = false; grow(); ta.focus();
  };
  /* an open text box with a change typed counts as a change not saved yet; a hand-in commits it */
  ink.typing = () => !!ed && (ed.item ? ed.ta.value.replace(/\s+$/, '') !== ed.item.s : ed.ta.value.trim() !== '');
  const commitText = () => {
    if (!ed) return; const { ta, x, y, c, item } = ed; ed = null; sym.hidden = true; ink.hide = null;
    const v = ta.value.replace(/\s+$/, ''); ta.remove(); setTimeout(() => render.owed(), 0);   /* the render that waited for the typing */
    if (item ? v === item.s : !v) { size(); inkSt(ink); return }   /* opened and closed without a change: exactly as it was, no Undo step, no save */
    undoPush(ink.strokes.slice());
    const nu = v ? textItem(x, y, v, c, item && item.bw, item && item.z) : null;   /* a changed text is a new item: Undo and the handed-in copy keep the old one */
    if (item && ink.strokes.includes(item)) ink.strokes = nu ? ink.strokes.map(q => q === item ? nu : q) : ink.strokes.filter(q => q !== item);
    else if (nu) ink.strokes = ink.strokes.concat(nu);
    let maxY = 0; for (const q of ink.strokes) for (let i = 1; i < q.p.length; i += 3) maxY = Math.max(maxY, q.p[i]); if (maxY > (cv.clientHeight / ink.k) - 60) ink.h = maxY + 160;
    size(); save();
  };
  const tbw = q => q.bw || (q.p[3] - q.p[0]), tbh = q => q.p[13] - q.p[1];   /* the box of a text: its width (bw, or as drawn) and height */
  const hitText = p => { for (let i = ink.strokes.length - 1; i >= 0; i--) { const q = ink.strokes[i]; if (q.k === 't' && p[0] >= q.x - 8 && p[0] <= q.x + tbw(q) + 8 && p[1] >= q.y - 8 && p[1] <= q.y + tbh(q) + 8) return q } return null };
  /* the selected text: a frame, a handle on its right side for the width, Edit and Delete. Elements over the canvas, never drawn into it, so
     never in the export. Only a drag that begins on the selected box (or its handle) moves something; every other drag scrolls as before. */
  const frame = document.createElement('div'); frame.className = 'tsel'; frame.hidden = true;
  frame.innerHTML = '<div class="tsel-box" role="button" aria-label="Selected text: drag to move it, double tap to type"></div><div class="tsel-h" role="button" aria-label="Drag to change the width of the text box"><i></i></div><div class="tsel-btns"><button type="button" data-ts="edit" aria-label="Edit the text">Edit</button><button type="button" data-ts="del" aria-label="Delete the text">Delete</button></div>';
  wrap.appendChild(frame);
  const fBox = frame.firstChild, fH = fBox.nextSibling, fB = fH.nextSibling;
  let sel = null, dg = null, lastTap = null;
  place = () => {
    if (!sel || ed || ink.tool !== 'text' || !ink.k) { frame.hidden = true; return }
    const k = ink.k, W = wrap.clientWidth, x = sel.x * k, y = sel.y * k, w = tbw(sel) * k, h = tbh(sel) * k, px = Math.max(4, (44 - w) / 2), py = Math.max(4, (44 - h) / 2);
    frame.hidden = false;
    Object.assign(fBox.style, { left: (x - px) + 'px', top: (y - py) + 'px', width: (w + 2 * px) + 'px', height: (h + 2 * py) + 'px' });
    Object.assign(fH.style, { left: Math.max(0, Math.min(x + w + px - 22, W - 44)) + 'px', top: (y + h / 2 - 22) + 'px' });
    const bw = fB.offsetWidth || 190, up = y - py - 52 >= 0;   /* the buttons above the box (below when there is no room), inside the board */
    Object.assign(fB.style, { left: Math.max(0, Math.min(x - px, W - bw)) + 'px', top: (up ? y - py - 52 : y + h + py + 6) + 'px' });
  };
  const select = q => { sel = q; place() };
  const unselect = () => { lastTap = null; if (sel) { sel = null; place() } };   /* a tap after this is never the second of a double tap */
  ink.commit = () => { commitText(); unselect() };   /* a hand-in: the typing is committed, the selection ends */
  const editSel = q => { if (q) openText(null, q) };
  const tapAt = p => {   /* a tap on the canvas with the Text tool */
    const q = hitText(p), now = Date.now();
    if (q) { const dbl = lastTap && lastTap.q === q && now - lastTap.t < 450; lastTap = dbl ? null : { q, t: now }; if (dbl) editSel(q); else select(q); return }
    lastTap = null; if (sel) { unselect(); return }   /* a box is selected: an empty place only ends the selection */
    openText(p, null);
  };
  const dStart = (kind, cx, cy, id) => { if (!sel || dg || ed) return false; dg = { kind, id, cx, cy, q0: sel, cur: sel, moved: false, before: ink.strokes }; S.drawing = true; S.drawCv = cv; return true };
  const dMove = (cx, cy) => {
    if (!dg) return; if (!cv.isConnected) { dEnd(true); return }
    if (!dg.moved && Math.hypot(cx - dg.cx, cy - dg.cy) < 5) return; dg.moved = true;
    const q = dg.q0, k = ink.k, dx = (cx - dg.cx) / k, dy = (cy - dg.cy) / k;
    const nu = dg.kind === 'move' ? movedText(q, Math.min(Math.max(0, q.x + dx), Math.max(0, 1000 - tbw(q))) - q.x, Math.max(0, q.y + dy) - q.y)   /* not off the board left, right or top */
      : textItem(q.x, q.y, q.s, q.c, Math.round(Math.min(Math.max(TXT_MINW, tbw(q) + dx), 1000 - q.x)), q.z);   /* the width: the text wraps, the height follows */
    ink.strokes = ink.strokes.map(z => z === dg.cur ? nu : z); dg.cur = sel = nu;   /* a new list each time: dg.before stays the Undo step */
    if (nu.p[13] > cv.clientHeight / k - 60) ink.h = nu.p[13] + 160;   /* dragged down: the board grows as it does for writing */
    size();
  };
  const dEnd = cancel => {   /* touchcancel: the text stays whole, at the last place */
    if (!dg) return; const d = dg; dg = null; if (S.drawCv === cv) { S.drawing = false; S.drawCv = null }
    if (d.moved) { undoPush(d.before); size(); save() }
    else if (!cancel && d.kind === 'move') { const now = Date.now(); if (lastTap && lastTap.q === sel && now - lastTap.t < 450) { lastTap = null; editSel(sel) } else lastTap = { q: sel, t: now } }   /* the second tap of a double tap */
    if (cv.isConnected && render.later) { const k = render.later.k; render.later = null; render(k) }   /* the render that waited for the drag */
  };
  for (const [elm, kind] of [[fBox, 'move'], [fH, 'size']]) {
    elm.addEventListener('touchstart', e => { const t = e.changedTouches[0]; e.preventDefault(); e.stopPropagation(); dStart(kind, t.clientX, t.clientY, t.identifier) }, { passive: false });
    elm.addEventListener('touchmove', e => { if (!dg) return; for (const t of e.changedTouches) if (t.identifier === dg.id) { e.preventDefault(); dMove(t.clientX, t.clientY) } }, { passive: false });
    elm.addEventListener('touchend', e => { if (!dg) return; for (const t of e.changedTouches) if (t.identifier === dg.id) { e.preventDefault(); dEnd(false) } }, { passive: false });
    elm.addEventListener('touchcancel', e => { if (dg) for (const t of e.changedTouches) if (t.identifier === dg.id) dEnd(true) });
    elm.onpointerdown = e => { if ('ontouchstart' in window && e.pointerType !== 'mouse') return; e.preventDefault(); if (dStart(kind, e.clientX, e.clientY, 'm')) try { elm.setPointerCapture(e.pointerId) } catch (x) { } };
    elm.onpointermove = e => { if (dg && dg.id === 'm') { e.preventDefault(); dMove(e.clientX, e.clientY) } };
    elm.onpointerup = e => { if (dg && dg.id === 'm') dEnd(false) };
    elm.onpointercancel = e => { if (dg && dg.id === 'm') dEnd(true) };
  }
  const fAct = b => {
    if (!b || !sel) return;
    if (b.dataset.ts === 'edit') editSel(sel);
    else { const q = sel; unselect(); undoPush(ink.strokes.slice()); ink.strokes = ink.strokes.filter(z => z !== q); size(); save() }
  };
  fB.addEventListener('touchend', e => { const b = e.target.closest('[data-ts]'); if (!b) return; e.preventDefault(); fAct(b) }, { passive: false });   /* Edit: focus() in the touch handler, so the iPad keyboard opens */
  fB.onclick = e => fAct(e.target.closest('[data-ts]'));
  /* symbol keys keep the focus in the text box; on touch screens preventing touchstart also cancels the click, so act on touchend */
  const symAct = b => { if (!b || !ed) return; if (b.classList.contains('tdone')) { const t2 = ed.ta; commitText(); t2.blur(); return } const ta = ed.ta, a0 = ta.selectionStart, a1 = ta.selectionEnd; ta.value = ta.value.slice(0, a0) + b.dataset.s + ta.value.slice(a1); ta.selectionStart = ta.selectionEnd = a0 + b.dataset.s.length; ta.oninput(); ta.focus() };
  let symT = null;
  sym.addEventListener('mousedown', e => { if (e.target.closest('[data-s]')) e.preventDefault() });
  sym.addEventListener('touchstart', e => { const b = e.target.closest('[data-s]'); if (!b) return; e.preventDefault(); symT = b; b.classList.add('on') }, { passive: false });
  sym.addEventListener('touchend', e => { if (!symT) return; e.preventDefault(); const b = symT; symT = null; b.classList.remove('on'); const t = e.changedTouches[0], u = document.elementFromPoint(t.clientX, t.clientY); if (u && u.closest('[data-s]') === b) symAct(b) }, { passive: false });
  sym.addEventListener('touchcancel', () => { if (symT) symT.classList.remove('on'); symT = null });
  sym.onclick = e => symAct(e.target.closest('[data-s]'));
  let cur = null, tid = null, pid = null;
  const HAS_TOUCH = 'ontouchstart' in window, ac = new AbortController(), L = { passive: false, signal: ac.signal };
  const at = (x, y, f) => { const r = cv.getBoundingClientRect(); return [Math.round((x - r.left) / ink.k * 10) / 10, Math.round((y - r.top) / ink.k * 10) / 10, Math.round((f > 0 ? f : 0.5) * 100)] };
  const begin = (p, kind) => {
    if (ink.tool !== 'erase' && !inkRoom(ink)) { inkSt(ink, true); return }
    ink.undo.push(ink.strokes.slice()); if (ink.undo.length > 40) ink.undo.shift();
    S.drawing = true; S.drawCv = cv; stEl.textContent = kind;
    if (ink.tool === 'erase') { cur = { erase: true }; eraseAt(p); return }
    const edge = ink.tool !== 'circle' && S.tools ? S.tools.edge(cv, ink.k, p) : null;   /* the pen begins at the ruler or the set square: a line along it */
    if (!edge && (ink.tool === 'line' || ink.tool === 'circle')) { cur = { shape: ink.tool, a: p, s: { w: S.inkW, c: S.inkC, p: [p[0], p[1], 50] } }; ink.strokes.push(cur.s); return }
    if (edge) { const q = edge(p); cur = { shape: 'edge', on: edge, a: q, s: { w: S.inkW, c: S.inkC, p: [q[0], q[1], 50] } }; ink.strokes.push(cur.s); return }
    cur = { w: S.inkW, c: S.inkC, p }; ink.strokes.push(cur);
    const g = cv.getContext('2d'); drawStrokes(g, [cur], ink.k);
  };
  const extend = p => {
    if (!cur) return;
    if (cur.erase) { eraseAt(p); return }
    if (cur.shape) { const [x0, y0] = cur.a; let [x1, y1] = cur.on ? cur.on(p) : p;
      if (cur.on) { cur.s.p = [x0, y0, 50, x1, y1, 50]; size(); return }
      if (cur.shape === 'line') { const a = Math.atan2(y1 - y0, x1 - x0); // snap to horizontal / vertical within 5°
        if (Math.abs(Math.sin(a)) < 0.087) y1 = y0; else if (Math.abs(Math.cos(a)) < 0.087) x1 = x0;
        cur.s.p = [x0, y0, 50, x1, y1, 50] }
      else { const r = Math.hypot(x1 - x0, y1 - y0); cur.s.p = r < 2 ? [x0, y0, 50] : circlePts(x0, y0, r) }
      size(); if (cur.shape === 'circle') { const g = cv.getContext('2d'); g.fillStyle = cur.s.c; g.beginPath(); g.arc(x0 * ink.k, y0 * ink.k, 2.2 * ink.k, 0, 7); g.fill() }
      return }
    const L = cur.p.length; if (Math.hypot(p[0] - cur.p[L - 3], p[1] - cur.p[L - 2]) < 1) return;
    cur.p.push(...p); const g = cv.getContext('2d'); drawStrokes(g, [{ w: cur.w, c: cur.c, p: cur.p.slice(-6) }], ink.k);
  };
  const end = gone => {
    if (S.drawCv === cv) { S.drawing = false; S.drawCv = null } tid = null;
    if (pid !== null) { try { cv.releasePointerCapture(pid) } catch (x) { } pid = null }
    if (cur) { if (cur.shape && cur.s.p.length < 6) ink.strokes = ink.strokes.filter(x => x !== cur.s); cur = null; let maxY = 0; for (const s of ink.strokes) for (let i = 1; i < s.p.length; i += 3) maxY = Math.max(maxY, s.p[i]); if (!gone && maxY > (cv.clientHeight / ink.k) - 60) ink.h = maxY + 160; if (!gone) size(); save() }
    if (!gone && render.later) { const k = render.later.k; render.later = null; render(k) }   /* the render that waited for the stroke */
  };
  /* the board leaves the page (render): a stroke in progress ends here and is saved, nothing of this board listens any more */
  const off = () => { if (ro) ro.disconnect(); commitText(); dEnd(true); ink.resel = sel; sel = null; end(true); ac.abort(); cv.onpointerdown = cv.onpointermove = cv.onpointerup = cv.onpointercancel = null; INK_OFF.delete(off) };
  INK_OFF.add(off);
  if (ink.resel && ink.strokes.includes(ink.resel)) select(ink.resel);   /* drawn again (first save, poll) with a text selected: it stays selected */
  /* iPad / touch screens: native touch events (Apple Pencil = touchType "stylus"). Fingers scroll the page when
     "Pencil only" is on; otherwise fingers write too. Mouse and trackpad use pointer events below. */
  cv.addEventListener('touchstart', e => {
    const t = e.changedTouches[0], stylus = t.touchType === 'stylus';
    if (stylus && !S.penSeen) { S.penSeen = true; S.penOnly = true; sync() }
    if (ink.tool === 'text') { ink.tap = { x: t.clientX, y: t.clientY, id: t.identifier }; if (stylus) e.preventDefault(); return }
    if (S.penOnly && !stylus) return;          // let a finger scroll
    e.preventDefault();
    if (cur) return;
    tid = t.identifier; begin(at(t.clientX, t.clientY, t.force), stylus ? '✎ pencil' : '✋ finger');
  }, L);
  cv.addEventListener('touchmove', e => {
    if (tid === null) return; if (!cv.isConnected) { end(true); return }
    for (const t of e.changedTouches) if (t.identifier === tid) { e.preventDefault(); extend(at(t.clientX, t.clientY, t.force)) }
  }, L);
  const tend = e => { if (ink.tap) { const tp = ink.tap; ink.tap = null; for (const t of e.changedTouches) if (t.identifier === tp.id && Math.hypot(t.clientX - tp.x, t.clientY - tp.y) < 12) { e.preventDefault(); tapAt(at(t.clientX, t.clientY, 0.5)) } return }
    if (tid === null) return; for (const t of e.changedTouches) if (t.identifier === tid) { e.preventDefault(); end() } };
  cv.addEventListener('touchend', tend, L);
  cv.addEventListener('touchcancel', tend, L);
  cv.addEventListener('contextmenu', e => e.preventDefault(), L);
  cv.onpointerdown = e => {
    if (HAS_TOUCH && e.pointerType !== 'mouse') return;   // handled by the touch events
    e.preventDefault();
    if (ink.tool === 'text') { const p = at(e.clientX, e.clientY, 0.5); setTimeout(() => tapAt(p), 0); return }
    try { cv.setPointerCapture(e.pointerId); pid = e.pointerId } catch (x) { }
    begin(at(e.clientX, e.clientY, e.pressure), e.pointerType === 'pen' ? '✎ pen' : '🖱 mouse');
  };
  cv.onpointermove = e => {
    if (!cur || tid !== null) return; if (HAS_TOUCH && e.pointerType !== 'mouse') return; e.preventDefault(); if (!cv.isConnected) { end(true); return }
    const list = e.getCoalescedEvents ? e.getCoalescedEvents() : null;
    for (const ev of (list && list.length ? list : [e])) extend(at(ev.clientX, ev.clientY, ev.pressure));
  };
  cv.onpointerup = e => { try { cv.releasePointerCapture(e.pointerId) } catch (x) { } if (tid === null && cur) end() };
  cv.onpointercancel = cv.onpointerup;
  function eraseAt(p) {
    const r = 14, r2 = r * r, before = ink.strokes.length;
    const hitSeg = (ax, ay, bx, by) => { const dx = bx - ax, dy = by - ay, d2 = dx * dx + dy * dy; const u = d2 > 0 ? Math.max(0, Math.min(1, ((p[0] - ax) * dx + (p[1] - ay) * dy) / d2)) : 0; const ex = ax + u * dx - p[0], ey = ay + u * dy - p[1]; return ex * ex + ey * ey < r2 };
    ink.strokes = ink.strokes.filter(s => {
      if (s.k === 't') { const w = tbw(s), h = tbh(s); return !(p[0] >= s.x - r && p[0] <= s.x + w + r && p[1] >= s.y - r && p[1] <= s.y + h + r) }
      if (s.p.length < 6) return Math.hypot(s.p[0] - p[0], s.p[1] - p[1]) >= r;
      for (let i = 3; i < s.p.length; i += 3) if (hitSeg(s.p[i - 3], s.p[i - 2], s.p[i], s.p[i + 1])) return false;
      return true;
    });
    if (ink.strokes.length !== before) size();
  }
}
/* a full render that had to wait because a board was in use (the poll, or a newer attempt in an answer): done once when the stroke has
   ended and the handwriting is saved, never while writing. owe: remember it; called without: do it now if it is owed and nothing is busy */
render.owed = owe => { if (owe) S.owe = true; if (S.owe && !S.drawing && !inkBusy() && !S.saving && !textOpen()) { S.owe = false; render(true) } }
/* a text box is being typed in: a render that comes by itself (poll, first save) waits for Done, it would close the box and the iPad keyboard */
const textOpen = () => !!document.querySelector('.ink textarea.tedit');
/* a board is busy from a change until exactly that state is on the server (ink.rev: changes counted, ink.done: the change the server has),
   and while a text box is open with something typed. A board the server locked (409) cannot be saved any more: shown, not waited for. */
const inkDirty = i => !!i && ((i.rev || 0) !== (i.done || 0) || !!(i.typing && i.typing()));
const inkBusy = () => [...INKS.values()].some(i => inkDirty(i) && !i.lock && !i.full);  /* handwriting not saved yet */
/* a board takes INK_MAX strokes and 4 MB; the server refuses more (413) and keeps what it has. The pen stops before that, so nothing is written that
   cannot be saved. When it happens all the same (a text, strokes that came together after a slow start), everything stays on the board and is saved
   once something is erased. */
const INK_MAX = 4000, INK_ROOM = 3600000, INK_FULL = 'Not saved: this board is full. Erase something.', INK_STOP = 'This board is full. Erase something to write more.';
const inkRoom = i => i.strokes.length < INK_MAX && i.strokes.reduce((n, s) => n + s.p.length * 6 + 40, 0) < INK_ROOM;
function inkSt(i, stop) { if (!i.st) return; const full = i.full && inkDirty(i); i.st.classList.toggle('full', !!(stop || full)); i.st.textContent = stop ? INK_STOP : full ? INK_FULL : i.lock ? 'Not saved: ' + i.lock : inkDirty(i) ? (i.err ? 'Not saved yet, trying again…' : '…') : 'saved' }
/* ---------- one board on two devices ----------
   Every save has an id and names the one it goes on from (ink.ver). When another device has saved in between, the server refuses it (409) with the
   board as it is there, and the two are joined, stroke by stroke, against what the server had when this device last heard from it (ink.base):
   strokes new on either side stay, strokes erased on either side stay away (Clear: the strokes that were on this board). A stroke is known by its
   content; a text that was changed is a new one, so a text changed on both devices is there twice, and the child takes one away. */
const inkId = s => JSON.stringify(Object.keys(s).sort().map(k => [k, s[k]]));
const inkBase = ink => typeof ink.base === 'string' ? JSON.parse(ink.base).strokes : ink.base || [];   /* a string: the save that was taken, as it was sent */
const inkVer = d => (d.ids && d.ids[d.ids.length - 1]) || '';
const rndId = () => Math.random().toString(36).slice(2, 10).padEnd(8, '0');
function inkJoin(ink, d) {
  const memo = new Map(), id = s => { let k = memo.get(s); if (!k) memo.set(s, k = inkId(s)); return k };
  const L = d.strokes || [], base = new Set(inkBase(ink).map(id)), there = new Set(L.map(id));
  const join = mine => { const M = new Map(mine.map(s => [id(s), s])); return L.filter(s => !base.has(id(s)) || M.has(id(s))).map(s => M.get(id(s)) || s).concat(mine.filter(s => !base.has(id(s)) && !there.has(id(s)))) };
  ink.strokes = join(ink.strokes); ink.undo = ink.undo.map(join);   /* Undo takes back steps of this device only */
  ink.h = Math.max(d.h || 0, ink.h || 0); ink.base = L; ink.ver = inkVer(d); if (ink.joined) ink.joined();
}
/* the board as the server has it, with what was drawn here before it came. Answers whether there is something to save */
function inkOpen(ink, d) {
  const mine = ink.strokes, L = d.strokes || [], k = ink.save && inkLeft(ink);
  const qid = /^a[0-9a-f]+-(.+)$/.exec(ink.key)?.[1], kn = ink.save && qid ? inkLeft(ink, undefined, 'new-' + qid) : null;
  let old = L;
  ink.base = L; ink.ver = inkVer(d);
  for (const x of [k, kn]) {
    if (x && !(d.ids || []).includes(x.id)) { const del = new Set(x.del), there = new Set(L.map(inkId)); old = old.filter(s => !del.has(inkId(s))).concat(x.add.filter(s => !there.has(inkId(s)) && !old.some(o => inkId(o) === inkId(s)))) }
  }
  inkLeft(ink, null); if (kn && qid) inkLeft(ink, null, 'new-' + qid);
  ink.strokes = old.concat(mine); ink.undo = ink.undo.map(u => old.concat(u)); return mine.length > 0 || old.length !== L.length || old.some((s, i) => s !== L[i]);
}
/* what is not on the server for sure when the page goes: the strokes added and erased since the last answer, and the id of the save that was sent with
   them. Opened again on this device: when that save did not arrive (no connection, or refused because of another device) they are joined to the board */
function inkLeftKey(key) { return `ink-left|${(S.me || {}).id}|${S.bookId}|${key}` }
function inkLeft(ink, v, key) {
  const k = inkLeftKey(key || ink.key);
  try { if (v) localStorage.setItem(k, JSON.stringify(v)); else if (v === null) localStorage.removeItem(k); else return JSON.parse(localStorage.getItem(k) || 'null') } catch (e) { } return null;
}
/* save a board now: one save at a time per board, a change made during a save is saved right after it. A failed save is tried again by
   itself (1, 2, 4 … 30 s); 409 (locked) is shown and not tried again. The page hidden or leaving: keepalive, so the browser still sends it. */
function inkPush(ink) {
  clearTimeout(ink.t); ink.t = null;
  if (ink.run) return ink.run;
  if ((ink.rev || 0) === (ink.done || 0) || ink.lock) { inkSt(ink); return Promise.resolve() }
  S.saving++;
  return ink.run = (async () => {
    try {
      while ((ink.rev || 0) !== (ink.done || 0) && !ink.lock) {
        if (ink.key.startsWith('new-')) { const qid = ink.key.slice(4), sid = currentSetId() || setOfQ(qid).id; const at = await api('/api/math/set?' + B(), { method: 'PUT', json: { set: sid } }); upsertAttempt(at, [qid]); inkLeft(ink, null, ink.key); INKS.delete(ink.key); ink.key = at.id + '-' + qid; INKS.set(ink.key, ink); setTimeout(() => textOpen() ? render.owed(true) : render(true), 50) }
        if (!ink.got && ink.pull) await ink.pull();
        const s = ink.sent || (ink.sent = inkBody(ink, ink.ver || ''));   /* a save without an answer is sent again as it was: the server knows it by its id */
        let r; try { r = await api(`/api/math/ink?${B()}&key=${encodeURIComponent(ink.key)}`, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: s.body, keepalive: inkKeep(s.body) }) }
        catch (e) {
          if (e.status && e.status < 500) ink.sent = null;   /* refused: surely not saved */
          if (e.status !== 409 || !e.data || !e.data.cur) throw e;
          while (S.drawing && ink.el && ink.el.contains(S.drawCv)) await new Promise(z => setTimeout(z, 50));   /* a stroke or a drag is finished first */
          inkJoin(ink, e.data.cur); continue;
        }
        ink.sent = null; ink.base = s.body; ink.ver = s.id; ink.done = s.rev; if (r.cur) inkJoin(ink, r.cur); if (ink.left && ink.rev === ink.done) { ink.left = false; inkLeft(ink, null) }
        ink.err = ''; ink.tries = 0; ink.full = false; S.work.ink[ink.key] = true; markInked(ink.key);
      }
    } catch (e) {
      ink.err = e.message || 'error';
      if (e.status === 409) ink.lock = ink.err;
      else if (e.status === 413) ink.full = true;   /* tried again after the next change, not by itself */
      else { ink.tries = (ink.tries || 0) + 1; ink.t = setTimeout(() => inkPush(ink), Math.min(30000, 1000 * 2 ** (ink.tries - 1))) }
    } finally { ink.run = null; S.saving--; inkSt(ink); render.owed() }
  })();
}
const inkBody = (ink, on) => { const id = rndId(); return { id, rev: ink.rev, body: JSON.stringify({ strokes: ink.strokes, h: ink.h, text: ink.text || '', on, id }) } };
const inkKeep = body => (document.visibilityState === 'hidden' || S.leaving) && new TextEncoder().encode(body).length < 63000;   /* keepalive bodies: about 64 KB at most */
/* every hand-in (KID's check in kid.js, submit here, the check of a knowledge practice in know-math.js): end the stroke, commit an open text
   box, save at once (not after 900 ms) and wait for the server's answer. want(key): the boards of what is handed in (all when left out).
   Answers '' when all of it is on the server, otherwise the words for the child: then nothing is handed in, the board keeps everything. */
const INK_NOT_FULL = 'Not handed in: this board is full and its last writing is not saved. Erase something, then tap the button again.';
const INK_NOT_SAVED = 'Not handed in: your handwriting is not saved yet. It stays on the board and is saved again by itself. Check the connection, then tap the button again.';
async function inkReady(want) {
  const L = [...INKS.values()].filter(i => i.save && (!want || want(i.key)));
  for (const i of L) { if (i.stop) i.stop(); if (i.commit) i.commit() }
  const until = Date.now() + 20000;
  for (const i of L) for (let k = 0; inkDirty(i) && k < 20; k++) {
    if (i.lock) return 'Not handed in: this handwriting cannot be saved (' + i.lock + ')';
    const left = until - Date.now(); if (left <= 0) return INK_NOT_SAVED;
    i.err = ''; await Promise.race([inkPush(i), new Promise(z => setTimeout(z, left))]);
    if (inkDirty(i) && !i.run && i.err) return i.full ? INK_NOT_FULL : i.lock ? 'Not handed in: this handwriting cannot be saved (' + i.lock + ')' : INK_NOT_SAVED;
  }
  return L.some(i => inkDirty(i)) ? INK_NOT_SAVED : '';
}
/* leaving the page (reload, Home, closing; hidden: the iPad goes to another app): every board with a change is saved at once, with keepalive.
   What did not arrive (no connection, more than about 64 KB, refused because another device had saved) is kept on this device and joined when the
   board is opened here again (inkLeft). Not covered: a board of a new attempt that has no id yet (key new-<qid>: its attempt must be made first,
   an answer the leaving page does not get). */
function inkLeave(gone) {
  for (const i of INKS.values()) {
    if (!i.save || i.lock || i.full) continue;
    if (gone) { if (i.stop) i.stop(); if (i.commit) i.commit() }
    if (!inkDirty(i)) continue;
    const isNew = i.key.startsWith('new-');
    if (!isNew && !i.run) inkPush(i);
    let last = i.sent && i.sent.rev === i.rev ? i.sent.id : '';
    if (!isNew && gone && i.got && i.sent && !last) {      /* a save is on its way with an older state: send the newest too, going on from that one */
      const { id, body } = inkBody(i, i.sent.id); last = id;
      if (new TextEncoder().encode(body).length < 63000) try { fetch(`/api/math/ink?${B()}&key=${encodeURIComponent(i.key)}`, { method: 'PUT', keepalive: true, credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body }).catch(() => { }) } catch (e) { }
    }
    const base = inkBase(i), was = new Set(base.map(inkId)), now = new Set(i.strokes.map(inkId));
    i.left = true; inkLeft(i, { id: last || rndId(), add: i.strokes.filter(s => !was.has(inkId(s))), del: [...was].filter(k => !now.has(k)) });
  }
}
addEventListener('pagehide', () => { S.leaving = true; inkLeave(true) });   /* pagehide can come while the page still counts as visible */
addEventListener('pageshow', () => { S.leaving = false });
document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden') inkLeave(false) });
function markInked(key) { // tell the server which exercise has handwriting, so the parent sees it
  const m = /^(a[0-9a-f]+)-(.+)$/.exec(key); if (!m) return;
  const a = S.st.attempts.find(x => x.id === m[1]); if (!a || (a.inked && a.inked[m[2]])) return;
  api('/api/math/set?' + B(), { method: 'PUT', json: { set: a.set, attempt: a.id, ink: { [m[2]]: true } } }).then(x => { const kx = !isP() && window.KID && S.view.t === 'ex' && KID.sig ? KID.sig() : null; Object.assign(a, x); if (kx !== null && KID.sig() !== kx) render.owed(true) }).catch(() => { });   /* the answer is the whole attempt: a parent's new mark in it is shown too */
}

/* ---------- drafts ---------- */
S.drafts = {}; S.dirty = {};
function setVal(id, v) {
  const [scope, qid, fid] = id.split('|'); const k = scope + '|' + qid;
  if (scope.startsWith('r.')) { EX.setVal(scope, fid, v); return }
  const d = S.drafts[k] || (S.drafts[k] = Object.assign({}, scope === 'p' ? (lastTry(qid) || {}) : ((S.st.attempts.find(a => a.id === scope) || { draft: {} }).draft[qid] || {})));
  d[fid] = v; S.dirty[k] = true;
  if (scope !== 'p') queueSave(scope, qid);
}
const lastTry = q => { const pr = S.st.problems[q]; const t = pr && pr.tries[pr.tries.length - 1]; return t ? Object.assign({}, t.ans) : null };
let saveT = null, saveQ = {};
function queueSave(scope, qid) { saveQ[scope + '|' + qid] = 1; clearTimeout(saveT); saveT = setTimeout(flushDrafts, 700) }
async function flushDrafts() {
  const q = saveQ; saveQ = {}; const by = {};
  for (const k of Object.keys(q)) { const [scope, qid] = k.split('|'); (by[scope] = by[scope] || {})[qid] = S.drafts[k] }
  for (const [scope, d] of Object.entries(by)) {
    const set = scope === 'new' ? setOfQ(Object.keys(d)[0]) : setById((S.st.attempts.find(a => a.id === scope) || {}).set);
    const sid = set ? (scope === 'new' ? currentSetId() || set.id : set.id) : null; if (!sid) continue;
    S.saving++; const kx = scope !== 'new' && window.KID && S.view.t === 'ex' && !KID.K.busy ? KID.sig() : null;
    try { const a = await api('/api/math/set?' + B(), { method: 'PUT', json: { set: sid, attempt: scope === 'new' ? undefined : scope, draft: d } }); upsertAttempt(a, scope === 'new' ? Object.keys(d) : null); if (scope === 'new') { for (const qid of Object.keys(d)) { S.drafts[a.id + '|' + qid] = S.drafts['new|' + qid]; delete S.drafts['new|' + qid] } if (textOpen()) render.owed(true); else render(true) } else if (kx !== null && !KID.K.busy && KID.sig() !== kx) S.owe = true }   /* the answer is the whole attempt: a check made on another device meanwhile is shown (finally) */
    catch (e) { S.msg = { set: sid, t: 'Not saved: ' + e.message, err: true }; if (!e.status || e.status >= 500) for (const qid of Object.keys(d)) saveQ[scope + '|' + qid] = saveQ[scope + '|' + qid] || 1 /* no connection: sent again with the next save, never forgotten */ } finally { S.saving--; render.owed() }
  }
}
function currentSetId() { return S.view.t === 'set' ? S.view.id : S.view.t === 'ex' ? String(S.view.id || '').split('~')[0] : (chMeta().sets.find(x => x.id === S.view.id) || {}).id }
/* newQ: the questions whose key turns from new-<qid> into <attempt id>-<qid> here; their open boxes (kw: working box, w: photos) stay open */
function upsertAttempt(a, newQ) { const L = S.st.attempts; const i = L.findIndex(x => x.id === a.id); if (i >= 0) L[i] = a; else L.push(a); for (const q of newQ || []) for (const p of ['kw', 'w']) { const o = S.open[p + 'new-' + q]; if (o !== undefined) { S.open[p + a.id + '-' + q] = o; delete S.open[p + 'new-' + q] } } }

/* ---------- events ---------- */
document.addEventListener('input', e => {
  const t = e.target;
  if (t.dataset && t.dataset.fld) { setVal(t.dataset.fld, t.value); const pv = document.querySelector(`[data-pv="${CSS.escape(t.dataset.fld)}"]`); if (pv) pv.innerHTML = 'fx' in t.dataset ? nice({ kind: 'expr', vars: 'up' in t.dataset ? 'A' : '', fns: t.dataset.fns }, t.value) : preview(t.value); const f = t.closest('.fld'); if (f) { f.classList.remove('ok', 'bad'); const mk = f.querySelector('.mk'); if (mk) mk.remove() } }
});
document.addEventListener('change', async e => {
  const t = e.target;
  if (t.matches('[data-book]')) { S.bookId = t.value; try { localStorage.setItem('math.book', t.value) } catch (x) { } S.chs = {}; S.psol = {}; S.esol = {}; await loadBook() }
  if (t.matches('[data-lang]')) { S.lang = t.value; try { await api('/api/prefs', { method: 'PATCH', json: { lang: t.value } }) } catch (x) { } render(true) }
  if (t.matches('[data-ch]')) { const c = chapterList().find(c => c.n === +t.value); if (c) go('sec', c.sections[0].id); return }
  if (t.matches('[data-att]')) { S.att[t.dataset.att] = t.value; render(true) }
  if (t.matches('[data-wsel]')) { S.wsel[t.dataset.wsel] = t.checked; render(true) }
  if (t.id === 'xsol') S.xsol = t.checked;
});
let lastFocus = null;
document.addEventListener('focusin', e => { if (e.target.dataset && e.target.dataset.fld) { lastFocus = e.target; document.querySelectorAll('.ans.focus').forEach(x => x.classList.remove('focus')); const a = e.target.closest('.ans'); if (a) a.classList.add('focus') } });
document.addEventListener('touchstart', e => { if (e.target.closest('[data-ins],[data-kbd]')) e.preventDefault() }, { passive: false });
document.addEventListener('touchend', e => { const b = e.target.closest('[data-ins],[data-kbd]'); if (b) { e.preventDefault(); b.click() } }, { passive: false });
document.addEventListener('pointerdown', e => { if (e.target.closest('[data-ins]')) e.preventDefault() });
document.addEventListener('click', async e => {
  const kb = e.target.closest('[data-kbd]'); if (kb) { S.kbd = kb.dataset.kbd; try { localStorage.setItem('math.kbd', S.kbd) } catch (x) { } const id = lastFocus && lastFocus.dataset.fld; render(true); if (id) { const n = document.querySelector(`input[data-fld="${CSS.escape(id)}"]`); if (n) { n.focus(); lastFocus = n } } return }
  const t = e.target.closest('[data-act],[data-go],[data-choice],[data-ins]'); if (!t) return;
  if (t.dataset.ins) {
    const box = t.closest('.ans'); const inputs = [...(box || document).querySelectorAll('input[data-fld]:not(:disabled)')];
    const i = lastFocus && box && box.contains(lastFocus) ? lastFocus : inputs[0]; if (!i) return;
    const v = t.dataset.ins;
    if (v === 'NEXT') { const n = inputs[inputs.indexOf(i) + 1]; if (n) { n.focus(); lastFocus = n } else i.blur(); return }
    if (S.fx && S.fx.press(i, v)) return;
    let s = i.selectionStart ?? i.value.length, en = i.selectionEnd ?? s;
    if (v === 'BS') { if (s === en && s > 0) s--; i.value = i.value.slice(0, s) + i.value.slice(en); en = s }
    else { i.value = i.value.slice(0, s) + v + i.value.slice(en); s = en = s + v.length }
    i.focus(); try { i.setSelectionRange(s, s) } catch (x) { } i.dispatchEvent(new Event('input', { bubbles: true })); return
  }
  if (t.dataset.choice) { setVal(t.dataset.choice, t.dataset.v); t.parentNode.querySelectorAll('button').forEach(b => b.setAttribute('aria-pressed', b === t)); const f = t.closest('.fld'); if (f) { f.classList.remove('ok', 'bad'); const mk = f.querySelector('.mk'); if (mk) mk.remove() } return }
  if (t.dataset.go) { go(t.dataset.go, t.dataset.id || null); return }
  const a = t.dataset.act, q = t.dataset.q;
  try {
    if (EX.acts[a]) await EX.acts[a](t);
    else if (a === 'nav') document.body.classList.toggle('navopen');
    else if (a === 'prot') { protToggle(); renderBar() }
    else if (a === 'out' && !isP()) KID.out(t);
    else if (a === 'out') { try { await api('/api/logout', { method: 'POST' }) } catch (x) { } location.href = '/' }
    else if (a === 'fs') { S.fs = Math.max(14, Math.min(26, S.fs + (+t.dataset.v) * 2)); document.documentElement.style.setProperty('--fs', S.fs + 'px'); try { localStorage.setItem('math.fs', S.fs) } catch (x) { } render(true) }
    else if (a === 'kid') { S.kid = t.dataset.v; try { localStorage.setItem('math.kid', S.kid) } catch (x) { } S.att = {}; S.wsel = {}; S.anaR = null; INKS.clear(); await loadState(); if (S.view.t === 'know') S.view.id = null; render(true) }
    else if (a === 'hint') { S.hintN[q] = (S.hintN[q] || 0) + 1; render(true) }
    else if (a === 'ptry') {
      const b = probBlock(q).b; const k = 'p|' + q; const ans = S.drafts[k] || lastTry(q) || {};
      const autoFields = b.parts.filter(p => p.mode === 'auto').flatMap(p => p.fields);
      if (autoFields.length && autoFields.some(f => !ans[f.fid])) { if (!confirmBlank(t)) return }
      const ink = INKS.get('p-' + q); const pr = await api('/api/math/problem?' + B(), { method: 'POST', json: { qid: q, ans, ink: !!(ink && ink.strokes.length) } });
      S.st.problems[q] = pr; S.own[k] = (pr.tries[pr.tries.length - 1] || {}).at; delete S.dirty[k]; S.confirmGiveUp = null; render(true);
    }
    else if (a === 'pshow') {
      const pr = S.st.problems[q];
      if ((!pr || !pr.tries.length) && S.confirmGiveUp !== q) { S.confirmGiveUp = q; render(true); return }
      S.st.problems[q] = await api('/api/math/problem?' + B(), { method: 'POST', json: { qid: q, giveUp: true } });
      S.confirmGiveUp = null; render(true);
    }
    else if (a === 'psol') { S.open['p' + q] = !S.open['p' + q]; render(true) }
    else if (a === 'esol') { S.open['e' + q] = !S.open['e' + q]; render(true) }
    else if (a === 'solagain') solLoad(t.dataset.k, q, true);
    else if (a === 'submit') {
      const sid = t.dataset.set, set = setById(sid); await flushDrafts();
      const why = await inkReady(k => !k.startsWith('p-') && set.qids.includes(k.slice(k.indexOf('-') + 1)));
      if (why) { S.msg = { set: sid, t: why, err: true }; render(true); return }
      const at = latest(sid);
      if (!at || at.rounds.length === 0) { const blank = set.qids.filter(x => { const b = exBlock(x).b; if (b.mode === 'write') return false; const d = (at && at.draft[x]) || {}; return !Object.values(d).some(v => v) }).length; if (blank && S.confirmSubmit !== sid) { S.confirmSubmit = sid; S.msg = { set: sid, t: `${blank} question${blank > 1 ? 's are' : ' is'} still blank. Tap Submit again to send anyway.` }; render(true); return } }
      S.confirmSubmit = null;
      const r = await api('/api/math/set?' + B(), { method: 'POST', json: { set: sid, attempt: at ? at.id : undefined, action: 'submit' } });
      upsertAttempt(r, at ? null : set.qids); for (const k of Object.keys(S.dirty)) if (k.startsWith(r.id + '|')) delete S.dirty[k];
      S.msg = { set: sid, t: r.rounds.length === 1 ? 'Marked! Fix the ones with ✗, then submit your corrections.' : 'Second marking done.' };
      render(true);
    }
    else if (a === 'again') { const r = await api('/api/math/set?' + B(), { method: 'POST', json: { set: t.dataset.set, action: 'new' } }); upsertAttempt(r); S.msg = null; render(true) }
    else if (a === 'mark') { const r = await api('/api/math/attempt?' + B(), { method: 'PATCH', json: { attempt: t.dataset.a, mark: { qid: q, round: +t.dataset.r, v: t.dataset.v || null } } }); upsertAttempt(r); render(true) }
    else if (a === 'autorel') { const r = await api('/api/math/settings?' + B(), { method: 'PATCH', json: { autoRel: t.dataset.v === '1' } }); S.st.autoRel = r.autoRel; render(true) }
    else if (a === 'rel') { const r = await api('/api/math/attempt?' + B(), { method: 'PATCH', json: { attempt: t.dataset.a, rel: t.dataset.v === '1' } }); upsertAttempt(r); render(true) }
    else if (a === 'adel') { if (S.confirmDel !== t.dataset.a) { S.confirmDel = t.dataset.a; render(true); return } const r = await api('/api/math/attempt?' + B(), { method: 'PATCH', json: { attempt: t.dataset.a, del: true } }); upsertAttempt(r); S.confirmDel = null; render(true) }
    else if (a === 'wf') { S.wf = t.dataset.v; render(true) }
    else if (a === 'wall') { for (const w of wrongList()) S.wsel[w.qid] = true; render(true) }
    else if (a === 'wnone') { S.wsel = {}; render(true) }
    else if (a === 'jump') { const f = t.dataset.k === 'prob' ? probBlock(q) : exBlock(q); if (f) { render.anchor = 'q-' + q; go('sec', f.sec.id) } }
    else if (a === 'export') { t.disabled = true; const qs = Object.keys(S.wsel).filter(k => S.wsel[k]); await exportPdf(qs); t.disabled = false }
    else if (a === 'mkprac') {
      const qs = Object.keys(S.wsel).filter(k => S.wsel[k] && S.keys[k] && S.keys[k].type === 'exercise');
      const c = await api('/api/math/custom?' + B(), { method: 'POST', json: { qids: qs, title: `Wrong questions · ${new Date().toLocaleDateString()}` } });
      S.st.custom.push(c); S.msg = { set: 'wrong', t: zP(`Practice set made with ${qs.length} exercises. It is now in the child's contents.`, `已生成练习卷（${qs.length} 题），孩子的目录里能看到。`) }; render(true);
    }
    else if (a === 'pdel') { if (S.confirmDel !== t.dataset.id) { S.confirmDel = t.dataset.id; render(true); return } await api('/api/math/custom?' + B(), { method: 'DELETE', json: { id: t.dataset.id } }); S.st.custom = S.st.custom.filter(c => c.id !== t.dataset.id); S.confirmDel = null; render(true) }
    else if (a === 'rup') {
      const f = $('#rfile').files[0]; if (!f) { S.msg = { set: 'rep', t: zP('Choose a PDF first.', '请先选择 PDF 文件。'), err: true }; render(true); return }
      const r = await fetch(`/api/math/report?${B()}`, { method: 'PUT', body: f, headers: { 'X-Name': encodeURIComponent(f.name), 'X-Title': encodeURIComponent($('#rtitle').value || '') } });
      const d = await r.json(); if (!r.ok) throw new Error(d.error || 'upload failed'); S.st.reports = d; S.msg = { set: 'rep', t: zP('Uploaded.', '已上传。') }; render(true);
    }
    else if (a === 'rhide') { S.st.reports = await api(`/api/math/report?${B()}&id=${t.dataset.id}`, { method: 'PATCH', json: { hidden: t.dataset.v === '1' } }); render(true) }
    else if (a === 'rdel') { if (S.confirmDel !== t.dataset.id) { S.confirmDel = t.dataset.id; render(true); return } S.st.reports = await api(`/api/math/report?${B()}&id=${t.dataset.id}`, { method: 'DELETE' }); S.confirmDel = null; render(true) }
  } catch (err) { const set = t.dataset.set || (S.view.t === 'wrong' ? 'wrong' : S.view.t === 'reports' ? 'rep' : currentSetId()); S.msg = { set, t: err.message, err: true }; render(true) }
});
function confirmBlank(btn) { if (btn.dataset.sure) return true; btn.dataset.sure = '1'; btn.textContent = 'Some boxes are blank — tap again to check'; return false }

/* ---------- on-screen protractor ----------
   A see-through protractor floating above the page (and above an enlarged figure). Drag "move" to put the red centre
   on the vertex, drag ⟳ (or the buttons) to lay the base line on one side of the angle, then drag the blue arm onto
   the other side and read the scale where the arm crosses it. The body lets touches through to the writing area. */
/* half a disc with its marks (📐 is a set square) */
const PROT_ICON = '<svg class="pi" width="24" height="18" viewBox="0 0 24 18" aria-hidden="true"><path d="M2 14.5a10 10 0 0 1 20 0zM8.5 14.5a3.5 3.5 0 0 1 7 0M12 4.5v3M4.9 7.4l2.2 2.2M19.1 7.4l-2.2 2.2" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" stroke-linecap="round"/></svg>';
const PROT = { on: false, x: 300, y: 300, rot: 0, R: 150, arm: 60, val: true };
function protSVG() {
  const R = PROT.R, RO = R + 14, out = [], fs = Math.max(8, Math.min(13, R / 13));
  out.push(`<path d="M${-RO},0 A${RO},${RO} 0 0 1 ${RO},0 L${RO},18 L${-RO},18 Z" fill="rgba(255,236,170,.22)" stroke="rgba(120,85,10,.85)" stroke-width="1"/>`);
  out.push(`<path d="M${-R * .22},0 A${R * .22},${R * .22} 0 0 1 ${R * .22},0" fill="none" stroke="rgba(120,85,10,.55)" stroke-width="1"/>`);
  for (let d = 0; d <= 180; d++) {
    const a = d * Math.PI / 180, c = Math.cos(a), sn = -Math.sin(a), L = d % 10 === 0 ? 16 : d % 5 === 0 ? 11 : 6;
    if (R < 100 && d % 5) continue;
    out.push(`<line x1="${RO * c}" y1="${RO * sn}" x2="${(RO - L) * c}" y2="${(RO - L) * sn}" stroke="#5a3c00" stroke-width="${d % 10 ? .7 : 1.1}"/>`);
    if (d % 10 === 0 && (R >= 100 || d % 30 === 0)) {
      const r1 = R - fs, r2 = R - fs * 2.6;
      out.push(`<text x="${r1 * c}" y="${r1 * sn}" font-size="${fs}" text-anchor="middle" dominant-baseline="central" fill="#3b2800" transform="rotate(${90 - d} ${r1 * c} ${r1 * sn})">${180 - d}</text>`);
      out.push(`<text x="${r2 * c}" y="${r2 * sn}" font-size="${fs * .9}" text-anchor="middle" dominant-baseline="central" fill="#a3361b" transform="rotate(${90 - d} ${r2 * c} ${r2 * sn})">${d}</text>`);
    }
  }
  out.push(`<line x1="${-RO - 60}" y1="0" x2="${RO + 60}" y2="0" stroke="#e11d48" stroke-width=".6" stroke-dasharray="4 3"/><line x1="${-RO}" y1="0" x2="-6" y2="0" stroke="#e11d48" stroke-width=".8"/><line x1="6" y1="0" x2="${RO}" y2="0" stroke="#e11d48" stroke-width=".8"/>`);
  out.push(`<line x1="0" y1="${-R * .3}" x2="0" y2="-6" stroke="#e11d48" stroke-width=".8"/><line x1="0" y1="6" x2="0" y2="14" stroke="#e11d48" stroke-width=".8"/><circle cx="0" cy="0" r="6" fill="none" stroke="#e11d48" stroke-width=".7"/><circle cx="0" cy="0" r=".9" fill="#e11d48"/>`);
  out.push(`<g id="parm"></g>`);
  out.push(`<g class="grip" data-pg="move"><rect x="-50" y="16" width="100" height="48" rx="12" fill="rgba(0,0,0,0.001)"/><rect x="-34" y="22" width="68" height="34" rx="10" fill="rgba(43,54,72,.92)"/><text x="0" y="39" font-size="13" text-anchor="middle" dominant-baseline="central" fill="#fff" font-family="sans-serif">✥ move</text></g>`);
  out.push(`<g class="rot" data-pg="rot"><circle cx="${-RO - 36}" cy="0" r="28" fill="rgba(0,0,0,0.001)"/><circle cx="${-RO - 36}" cy="0" r="17" fill="rgba(43,54,72,.92)"/><text x="${-RO - 36}" y="1" font-size="16" text-anchor="middle" dominant-baseline="central" fill="#fff">⟳</text></g>`);
  const W = R + 160;
  return `<svg width="${2 * W}" height="${2 * W}" viewBox="${-W} ${-W} ${2 * W} ${2 * W}">${out.join('')}</svg>`;
}
function protArm() {
  const g = document.getElementById('parm'); if (!g) return;
  if (!g.firstChild) g.innerHTML = `<line class="al" stroke="#2a4db0" stroke-width="1.6"/><g class="rot" data-pg="arm"><line class="ah" stroke="rgba(0,0,0,0.001)" stroke-width="34" stroke-linecap="round"/><circle class="ak2" r="30" fill="rgba(0,0,0,0.001)"/><circle class="ak" r="17" fill="rgba(42,77,176,.92)"/><text class="at" font-size="13" text-anchor="middle" dominant-baseline="central" fill="#fff" font-family="sans-serif">↔</text></g><g class="av"><rect x="-36" y="-15" width="72" height="30" rx="8" fill="#fff" stroke="#2a4db0"/><text class="avt" x="0" y="1" font-size="15" font-weight="700" text-anchor="middle" dominant-baseline="central" fill="#2a4db0" font-family="sans-serif"></text></g>`;
  const L = PROT.R + 110, a = PROT.arm * Math.PI / 180, x = L * Math.cos(a), y = -L * Math.sin(a);
  const set = (sel, o) => { const e = g.querySelector(sel); for (const k in o) e.setAttribute(k, o[k]) };
  set('.al', { x1: 0, y1: 0, x2: x, y2: y });
  set('.ah', { x1: x * 0.35, y1: y * 0.35, x2: x, y2: y });
  set('.ak', { cx: x, cy: y }); set('.ak2', { cx: x, cy: y }); set('.at', { x, y: y + 1 });
  const tx = (L + 40) * Math.cos(a), ty = -(L + 40) * Math.sin(a), v = ((PROT.arm % 360) + 360) % 360;
  const av = g.querySelector('.av'); av.style.display = PROT.val ? '' : 'none';
  av.setAttribute('transform', `translate(${tx} ${ty}) rotate(${-PROT.rot})`);
  g.querySelector('.avt').textContent = `${Math.round(v * 2) / 2}°`;
}
function protPlace() {
  const el = $('#prot'); if (!el) return; const W = PROT.R + 160;
  el.style.transform = `translate(${PROT.x}px,${PROT.y}px) rotate(${PROT.rot}deg) translate(${-W}px,${-W}px)`;
  protArm();
}
function protToggle() {
  PROT.on = !PROT.on;
  const old = $('#prot'), oldb = $('#protbar'); if (old) old.remove(); if (oldb) oldb.remove();
  if (S.tools) { S.tools.dot(null); if (PROT.on) S.tools.close(); S.tools.mark() }
  if (!PROT.on) return;
  PROT.rot = 0; PROT.arm = 60;
  const z = $('#zoom .zimg'), m = (z || $('#main')).getBoundingClientRect();
  PROT.x = m.left + m.width / 2; PROT.y = m.top + Math.min(m.height * .6, 440);
  const el = document.createElement('div'); el.id = 'prot'; el.innerHTML = protSVG(); document.body.appendChild(el);
  const bar = document.createElement('div'); bar.id = 'protbar';
  bar.innerHTML = `<button data-pn="l" title="Nudge left">←</button><button data-pn="u" title="Nudge up">↑</button><button data-pn="d" title="Nudge down">↓</button><button data-pn="r" title="Nudge right">→</button><span class="sep"></span><button data-pr="-0.5" title="Turn">↺½°</button><button data-pr="0.5" title="Turn">↻½°</button><button data-pr="-15">↺15°</button><button data-pr="15">↻15°</button><button data-pr="flip">Flip</button><span class="sep"></span><button data-pr="small" title="Smaller">−</button><button data-pr="big" title="Larger">+</button><span class="sep br"></span><button data-pr="val" aria-pressed="${PROT.val}" title="Show the arm's reading">123</button>${S.tools ? '<span class="sep"></span><button data-pr="mark" title="Put a point at this angle">• Mark</button><button data-pr="line" title="Draw a line at this angle">╱ Draw line</button><span class="sep"></span>' : ''}<button data-pr="close" title="Close" aria-label="Close">✕</button><span class="pm" role="status"></span>`;
  document.body.appendChild(bar);
  bar.onclick = e => { const n = e.target.closest('[data-pn]'); if (n) { const d = { l: [-1, 0], r: [1, 0], u: [0, -1], d: [0, 1] }[n.dataset.pn]; PROT.x += d[0] * .5; PROT.y += d[1] * .5; protPlace(); return }
    const b = e.target.closest('[data-pr]'); if (!b) return; const v = b.dataset.pr;
    if (v === 'close') { protToggle(); renderBar(); return }
    if (v === 'mark' || v === 'line') { S.tools.angle(v); return }   /* tools.js */
    if (v === 'flip') PROT.rot += 180;
    else if (v === 'small' || v === 'big') { PROT.R = Math.max(60, Math.min(420, PROT.R + (v === 'big' ? 30 : -30))); el.innerHTML = protSVG() }
    else if (v === 'val') { PROT.val = !PROT.val; b.setAttribute('aria-pressed', PROT.val) }
    else PROT.rot += +v;
    protPlace() };
  let drag = null;
  const local = (cx, cy) => { const s = Math.atan2(cy - PROT.y, cx - PROT.x) * 180 / Math.PI; return -(s - PROT.rot) };
  const mv = (cx, cy) => {
    if (drag.tap) { if (Math.hypot(cx - drag.sx, cy - drag.sy) < 6) return; drag.tap = false }   /* a tap on the blue line puts a point there, it does not move the arm */
    if (drag.kind === 'move') { PROT.x = drag.x + cx - drag.sx; PROT.y = drag.y + cy - drag.sy; const p = S.tools && S.tools.pin(PROT.x, PROT.y); if (p) { PROT.x = p[0]; PROT.y = p[1] } }   /* near a point of the drawing: exactly there (tools.js) */
    else if (drag.kind === 'rot') { const s = Math.atan2(cy - PROT.y, cx - PROT.x) * 180 / Math.PI; PROT.rot = Math.round((s - 180) * 2) / 2; const l = S.tools ? S.tools.dirs(PROT.x, PROT.y) : []; if (l.length) PROT.rot += S.tools.turn(PROT.rot, l) || S.tools.turn(PROT.rot + 180, l) }
    else { let a = local(cx, cy); a = ((a % 360) + 360) % 360; PROT.arm = Math.round(a * 2) / 2;   /* the steps of the number shown */
      if (S.tools) PROT.arm = (PROT.arm - S.tools.turn(PROT.rot - PROT.arm, S.tools.dirs(PROT.x, PROT.y)) + 360) % 360 }
    protPlace();
  };
  const startDrag = (g, id, cx, cy, line) => { drag = { kind: g.dataset.pg, id, sx: cx, sy: cy, x: PROT.x, y: PROT.y, tap: !!line && !!S.tools }; if (drag.kind === 'arm') mv(cx, cy) };
  el.addEventListener('touchstart', e => { const g = e.target.closest('[data-pg]'); if (!g || drag) return; e.preventDefault(); const t = e.changedTouches[0]; startDrag(g, 't' + t.identifier, t.clientX, t.clientY, e.target.closest('.ah')) }, { passive: false });
  el.addEventListener('mousedown', e => { if (e.button) return; const g = e.target.closest('[data-pg]'); if (!g) return; e.preventDefault(); startDrag(g, 'm', e.clientX, e.clientY, e.target.closest('.ah')) });
  if (!protToggle.wired) {   // window-level tracking: keeps working even if the finger leaves the handle
    protToggle.wired = true;
    window.addEventListener('touchmove', e => { const d = protToggle.drag(); if (!d) return; for (const t of e.changedTouches) if ('t' + t.identifier === d.id) { e.preventDefault(); protToggle.mv(t.clientX, t.clientY) } }, { passive: false });
    const tend = e => { const d = protToggle.drag(); if (d) for (const t of e.changedTouches) if ('t' + t.identifier === d.id) protToggle.stop(e.type === 'touchend') };
    window.addEventListener('touchend', tend); window.addEventListener('touchcancel', tend);
    window.addEventListener('mousemove', e => { const d = protToggle.drag(); if (d && d.id === 'm') { e.preventDefault(); protToggle.mv(e.clientX, e.clientY) } });
    window.addEventListener('mouseup', () => { const d = protToggle.drag(); if (d && d.id === 'm') protToggle.stop(true) });
  }
  protToggle.drag = () => drag; protToggle.mv = mv; protToggle.stop = up => { const d = drag; drag = null; if (S.tools) { S.tools.dot(null); if (up && d && d.tap) S.tools.angle('mark', d.sx, d.sy) } };
  protPlace();
}
/* tap a figure to see it large; the protractor stays on top of it */
function zoomFig(img) {
  const z = document.createElement('div'); z.id = 'zoom';
  const nw = img.naturalWidth || img.width, nh = img.naturalHeight || img.height;
  const k = Math.min((window.innerWidth - 40) / nw, (window.innerHeight - 120) / nh, 4.5);
  z.innerHTML = `<div class="zbar"><span>Tap ✕ to close</span><button class="tool" data-z="prot">${PROT_ICON} Protractor</button>${S.tools ? '<button class="tool" data-z="ruler">📏 Ruler</button>' : ''}<button class="tool" data-z="close">✕</button></div><img class="zimg" src="${img.src}" style="width:${Math.round(nw * k)}px;height:${Math.round(nh * k)}px" alt="">`;
  document.body.appendChild(z);
  z.onclick = e => { const b = e.target.closest('[data-z]'); if (!b) return; if (b.dataset.z === 'close') { z.remove(); if (S.tools) S.tools.close(); if (PROT.on) { protToggle(); renderBar() } } else if (b.dataset.z === 'ruler') S.tools.toggle('ruler'); else { if (PROT.on) protToggle(); protToggle(); renderBar() } };
}
document.addEventListener('click', e => { const i = e.target.closest('.page .fig img, .sol .fig img, .kx-page .fig img'); if (i) zoomFig(i) });
try { S.penOnly = !!localStorage.getItem('math.penonly') } catch (e) { }
/* a text with translations {en, fr}: every language it has is in the page; <html data-exp> holds the chosen ones (D-061: "en", "zh fr", ..., one at least).
   When none of the chosen ones is there, the first one shows. The main text is Chinese, or the only language there is. */
const EXPS = ['zh', 'en', 'fr'], expNow = () => document.documentElement.dataset.exp.split(' ');
const expShow = has => { const l = has.filter(x => expNow().includes(x)); return l.length ? l : has.slice(0, 1) };
const t3 = (t, tr, plain) => { const f = plain ? esc : md; if (!t) return ''; if (!tr) return `<span>${f(t)}</span>`; const all = [['zh', t === tr.en || t === tr.fr ? '' : t], ['en', tr.en], ['fr', tr.fr]].filter(x => x[1]), on = expShow(all.map(x => x[0]));
  return `<span class="t3${on.length > 1 ? ' multi' : ''}">${all.map(([l, x]) => `<span lang="${l}"${on.includes(l) ? '' : ' hidden'}><i>${{ zh: '中文', en: 'EN', fr: 'FR' }[l]}</i>${f(x)}</span>`).join('')}</span>` };
const expSet = l => { document.documentElement.dataset.exp = l; document.querySelectorAll('[data-expl]').forEach(b => b.setAttribute('aria-pressed', expNow().includes(b.dataset.expl)));
  document.querySelectorAll('.t3').forEach(e => { const c = [...e.children], on = expShow(c.map(x => x.lang)); c.forEach(x => { x.hidden = !on.includes(x.lang) }); e.classList.toggle('multi', on.length > 1) }) };
const expSeg = () => { const c = expNow(); return `<div class="u-seg exps" role="group" aria-label="${window.PARENT_APP ? '说明的语言' : 'Language of the comments'}">${[['zh', '中文'], ['en', 'English'], ['fr', 'Français']].map(([l, n]) => `<button type="button" data-expl="${l}" aria-pressed="${c.includes(l)}">${n}</button>`).join('')}</div>` };
{ const k = window.PARENT_APP ? 'exp.parent' : 'exp.math'; let l; try { l = localStorage.getItem(k) } catch (e) { } document.documentElement.dataset.exp = (l === 'all' ? EXPS : EXPS.filter(x => (l || '').split(' ').includes(x))).join(' ') || (window.PARENT_APP ? 'zh' : 'en'); document.addEventListener('click', e => { const b = e.target.closest && e.target.closest('[data-expl]'); if (b) { const n = EXPS.filter(x => expNow().includes(x) !== (x === b.dataset.expl)).join(' '); if (n) { expSet(n); try { localStorage.setItem(k, n) } catch (x) { } } } }) }
if (!window.PARENT_APP) boot().catch(e => { $('#main').innerHTML = `<div class="desk"><h2>This page cannot be opened</h2><p class="inst">${e instanceof SyntaxError ? 'A part of the book did not load. Reload the page; if it stays like this, tell your parent.' : esc(e.message)}</p></div>` });  /* the parent pages use only the functions of this file */
