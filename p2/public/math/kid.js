// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* The child's maths pages (README 2-4): the contents (#home), the exercise page (#ex:<set> or #ex:<set>~<question>), the summary
   (#ex:<set>~end) and the card in the lesson that leads to the exercises. Built on the functions of math.js (render calls KID.page);
   the rules of a check are those of the server (p2/server-go/each.go, correct.go). Loaded after know-export.js on math.html only.
   The exercise page is the whole set from the first try on (D-067). One question is open (K.q, class kx, #kfoot): only it has the board, the keypad and the
   bar with Check. The others show the question, what was answered and the marks (sheet.js); a tap into one opens it. */
import { keep, leave, start, tell } from '../js/kid-top.js';
import { fold } from '../js/kid-menu.js';
import { EN, drawViews, forget, forgetAll, given, head, photos, question, sign, tries, view } from './sheet.js';
const KID = (() => {
  const K = { pop: false, msg: null, busy: false, at: '', to: '', act: null };
  let kbd = null; try { kbd = localStorage.getItem('math.kbd') } catch (e) { }
  const pad = () => TOUCH && kbd !== 'sys';               // touch screens use the big keypad unless the child chose the system keyboard
  const owns = v => v.t === 'home' || v.t === 'ex' || v.t === 'set';
  const pct = (d, n) => n ? Math.round(100 * d / n) : 0;
  const bar = (d, n, label) => `<div class="k-bar" role="progressbar" aria-label="${esc(label)}" aria-valuemin="0" aria-valuemax="${n}" aria-valuenow="${d}"><i style="width:${pct(d, n)}%"></i></div>`;
  const tag = (cls, sign, t) => `<span class="k-tag ${cls}"><span aria-hidden="true">${sign}</span>${t}</span>`;
  const qb = q => { const f = exBlock(q); return f && f.b };
  const hasAuto = b => !!b && b.parts.some(p => p.mode === 'auto' && p.fields && p.fields.length);
  const scopeOf = a => a ? a.id : 'new';
  const ansOf = (a, q) => S.drafts[scopeOf(a) + '|' + q] || (a && a.draft && a.draft[q]) || {};
  const doneOf = set => { const a = latest(set.id); return set.qids.filter(q => handedIn(a, q)).length };
  const hasWork = (a, set) => !!a && ((a.rounds && a.rounds.length > 0) || set.qids.some(q => (a.inked && a.inked[q]) || Object.values((a.draft || {})[q] || {}).some(v => String(v == null ? '' : v).trim() !== '')));
  const begun = set => { const a = latest(set.id); return !!a && (doneOf(set) > 0 || set.qids.some(q => (a.inked && a.inked[q]) || Object.values((a.draft || {})[q] || {}).some(v => String(v == null ? '' : v).trim() !== ''))) };
  const numOf = set => set.kind === 'section' ? set.id : set.kind === 'review' ? 'R' : set.kind === 'challenge' ? 'C' : set.extra ? '+' : '✎';
  const nameOf = set => set.kind === 'section' ? 'Exercises ' + set.id : set.title;
  /* the name of the section a set belongs to ("SSS Congruence"); practice sets keep their own title */
  const secTitle = set => { const ch = set.ch != null && S.chs[set.ch], sec = ch && ch.sections.find(x => x.id === set.id); return sec ? sec.title : set.title };
  /* the sets that count: not the extra questions a parent has opened */
  const bookSets = () => chapterList().flatMap(c => c.sets.filter(s => !s.extra).map(s => Object.assign({ ch: c.n }, s)));

  /* what the extra questions are (they are not in the book) */
  const noteOf = set => { const s = set.extra && S.chs[set.ch] && S.chs[set.ch].sections.find(x => x.id === set.id); return s && s.note ? `<p class="k-status">${esc(s.note.en)}</p>` : '' };
  const waits = b => b.parts.some(p => p.wait);   // an explanation that a parent reads belongs to the answer

  /* one question: a sign, a class and words (never colour alone) */
  function qState(a, q) {
    const n = checksOf(a, q), s0 = eff(a, q, 0), s1 = eff(a, q, 1);
    if (waitingQ(a, q)) return { k: 'wait', sign: '✎', st: 'h', t: 'Waiting for a parent' };
    if (n >= 1 && s0 === 'c') return { k: 'c1', sign: '✓', st: 'c', t: 'Right the first time' };
    if (triesOf(a, q) > 2) { const s = eff(a, q, triesOf(a, q) - 1); return s === 'c' ? { k: 'c3', sign: '✓', st: 'h', t: 'Right after more corrections' } : { k: 'w3', sign: s === 'p' ? '½' : '✗', st: 'w', t: s === 'p' ? 'Partly right' : 'Still not right' } }
    if (n >= 2) return s1 === 'c' ? { k: 'c2', sign: '✓', st: 'h', t: 'Right at the second try' } : s1 === 'p' ? { k: 'p2', sign: '½', st: 'h', t: 'Partly right' } : { k: 'w2', sign: '✗', st: 'w', t: 'Still not right' };
    if (n === 1) return { k: 'again', sign: '•', st: 'w', t: s0 === 'p' ? 'Partly right: one more try' : 'One more try' };
    if (Object.values(ansOf(a, q)).some(Boolean)) return { k: 'begun', sign: '•', st: 'h', t: 'Started' };
    return { k: 'new', sign: '○', st: 'n', t: 'Not started' };
  }
  function setTag(set) { const d = doneOf(set), n = set.qids.length; return d >= n ? tag('ok', '✓', 'Done') : begun(set) ? tag('acc', '•', 'Continue') : tag('', '○', 'Start') }
  /* where to go on: the set worked on last, or the next one of the book that is not finished (as the server's nextMath) */
  function nextSet() {
    const L = bookSets(); if (!L.length) return null; let best = 0, last = '';
    L.forEach((s, i) => { const a = latest(s.id), at = hasWork(a, s) ? ((a && a.updatedAt) || '') : ''; if (at > last) { best = i; last = at } });
    for (let k = 0; k < L.length; k++) { const s = L[(best + k) % L.length]; if (doneOf(s) < s.qids.length) return s }
    return null;
  }

  /* ---------- contents ---------- */
  document.addEventListener('kidprogress', () => { const v = S.view || {}; if (S.me && !isP() && (v.t === 'home' || (v.t === 'know' && !v.id) || (v.t === 'ex' && K.q === 'end'))) render(true) });
  function toc() {
    if (window.KP && S.me) KP.load(S.me.id);
    const m = S.meta, cont = nextSet(), curCh = cont ? cont.ch : S.chN;
    const reps0 = (S.st.reports || []).filter(r => !r.hidden).length;
    let h = `<div class="k-toc"><div class="k-row k-toc-h"><h1 class="k-h1 k-grow"><span class="k-ruled">${esc(m.title)}</span></h1>${EX.pts ? '<button class="k-btn" data-go="know">My points to practise</button>' : ''}${reps0 ? `<button class="k-btn" data-go="reports">Reports from your parent · ${reps0}</button>` : ''}</div>`;
    if (cont) { const d = doneOf(cont), n = cont.qids.length; h += `<section class="k-paper k-card" aria-labelledby="kcont"><span class="k-s">Continue learning</span><h2 class="k-h2" id="kcont">${esc(cont.kind === 'section' ? cont.id + ' ' + secTitle(cont) : secTitle(cont))}</h2><div class="k-row"><div class="k-grow">${bar(d, n, 'Questions done')}</div><span class="k-num">${d} of ${n} done</span></div><div><button class="k-btn big main" data-kx="go" data-id="${esc(cont.id)}">Continue</button></div></section>` }
    else h += `<section class="k-paper k-card"><h2 class="k-h2">Every exercise set is done</h2><p class="k-s">Open a section below to read it again or to start a set again.</p></section>`;
    h += EX.weakBox();
    const custom = (S.st.custom || []).map(c => setById(c.id)).filter(Boolean);
    if (custom.length) h += `<section class="k-plain k-card"><h2 class="k-h3">Practice sets from your parent</h2><ul class="k-list">${custom.map(s => row(s, false)).join('')}</ul></section>`;
    for (const c of chapterList()) {
      const own = c.sets.filter(s => !s.extra), Q = own.flatMap(s => s.qids), d = own.reduce((x, s) => x + doneOf(s), 0);
      h += `<details class="k-plain k-ch" data-kch="${c.n}"${(S.open['kch' + c.n] !== undefined ? S.open['kch' + c.n] : c.n === curCh) ? ' open' : ''}><summary><span class="n">${c.n}</span><span class="k-grow"><span class="k-h3">${esc(c.title)}</span><span class="k-row" style="margin-top:var(--space-1)"><span class="k-grow" style="max-width:320px">${bar(d, Q.length, 'Chapter ' + c.n + ' done')}</span><span class="k-s k-num">${d} of ${Q.length}</span></span></span><span class="arr" aria-hidden="true">›</span></summary><ul class="k-list">${c.sets.map(s => row(Object.assign({ ch: c.n }, s), true)).join('')}</ul></details>`;
    }
    return h + '</div>';
  }
  function row(s, read) {
    const d = doneOf(s), n = s.qids.length;
    return `<li class="k-sec"><button class="k-item" data-kx="go" data-id="${esc(s.id)}"><b>${esc(numOf(s))}</b><span class="k-grow">${esc(secTitle(s))}</span>${window.KP ? KP.starsAt('ma', S.bookId, s.id) : ''}<span class="k-num k-s">${d} / ${n}</span>${setTag(s)}</button>${read ? `<button class="k-btn" data-go="sec" data-id="${esc(s.id)}" aria-label="Read ${esc(secTitle(s))}">Read</button>` : ''}</li>`;
  }

  /* ---------- the card in the lesson ---------- */
  function card(set) {
    const d = doneOf(set), n = set.qids.length, all = d >= n;
    return `<section class="k-plain k-excard" id="setbar-${esc(set.id)}"><div class="k-grow"><b class="k-h3">${esc(nameOf(set))}</b><div class="k-s k-num">${d} of ${n} done</div></div>${bar(d, n, 'Questions done')}<button class="k-btn big ${all ? '' : 'main'}" data-kx="go" data-id="${esc(set.id)}">${all ? 'See the results' : begun(set) ? 'Continue' : 'Start'}</button></section>`;
  }

  /* ---------- the exercise page ---------- */
  function where(id) {
    const [sid, qx] = String(id || '').split('~'), set = setById(sid); if (!set) return {};
    const a = latest(set.id); let q = qx && (qx === 'end' || set.qids.includes(qx)) ? qx : null;
    if (!q) q = set.qids.find(x => !handedIn(a, x) && qState(a, x).k !== 'c1') || 'end';   // c1: an old whole-set attempt keeps a question right the first time open until its second round; nothing to do there
    return { set, a, q };
  }
  function page(v) {
    if (v.t === 'home') return toc();
    if (v.t === 'set') { setTimeout(() => location.replace('#ex:' + v.id)); return '<p class="k-load">Opening…</p>' }
    const { set, a, q } = where(v.id);
    if (!set) return `<div class="k-toc"><p class="k-status">This exercise set is not in the book any more.</p><div><button class="k-btn main" data-go="home">Back to contents</button></div></div>`;
    K.set = set; K.q = q;
    if (!String(v.id).includes('~') && q !== 'end') { v.id = set.id + '~' + q; try { window.history.replaceState(null, '', '#ex:' + v.id) } catch (e) { } }   // keep the question: after its check the child sees the result, not the next question or the summary
    const st = set.ch && chapterList().find(c => c.n === set.ch); if (st && S.chN !== st.n) { S.chN = st.n; try { localStorage.setItem('math.ch', S.chN) } catch (e) { } }
    if (K.at !== v.id) { if (!K.at.startsWith(set.id + '~')) forgetAll(); K.at = v.id; K.to = set.qids.indexOf(q) > 0 ? 'kq-' + q : '' }   // come here by a link: go down to this question
    const f = document.activeElement; K.act = f && f.dataset && f.dataset.fld ? { id: f.dataset.fld.replace(/^[^|]*/, ''), s: f.selectionStart, e: f.selectionEnd } : null;   // a render that comes by itself keeps the place of the cursor
    return q === 'end' ? summary(set, a) : sheet(set, a, q);
  }
  function top(set, a, q) {
    const Q = set.qids, d = Q.filter(x => handedIn(a, x)).length, i = Q.indexOf(q);
    const list = K.pop ? `<div class="kx-pop" id="kxpop" role="dialog" aria-label="Questions of this set"><ul class="k-list">${Q.map(x => { const s = qState(a, x); return `<li><button class="k-item" data-kx="q" data-q="${esc(x)}" aria-current="${x === q}"><span class="k-st ${s.st}" aria-hidden="true">${s.sign}</span><b class="k-num">${esc(x)}</b><span class="k-grow">${s.t}</span></button></li>` }).join('')}<li><button class="k-item" data-kx="q" data-q="end"><span class="k-st n" aria-hidden="true">Σ</span><span class="k-grow">Summary</span></button></li></ul></div>` : '';
    /* every question of the set in reach, with its state (the list with the words stays behind the button) */
    const strip = `<nav class="kx-strip" aria-label="Questions of this set">${Q.map(x => { const s = qState(a, x); return `<button class="kx-n ${s.st}" data-kx="q" data-q="${esc(x)}" aria-current="${x === q}" title="${s.t}"><span>${esc(x.split('.').pop())}</span><span class="s">${s.k === 'new' ? '' : s.sign}</span></button>` }).join('')}</nav>`;
    return `<header class="kx-top"><button class="k-btn ic quiet" data-kx="home" aria-label="Close, back to the contents">✕</button>${strip}${bar(d, Q.length, `${d} of ${Q.length} handed in`)}<div class="kx-list"><button class="k-btn" data-kx="list" aria-expanded="${K.pop}" aria-controls="kxpop" aria-label="Question ${i < 0 ? '' : i + 1} of ${Q.length}: show all questions"><span class="kx-pos">${i < 0 ? 'Σ' : i + 1} / ${Q.length}</span><span aria-hidden="true">▾</span></button>${list}</div><button class="k-btn pt" data-act="prot" aria-pressed="${typeof PROT !== 'undefined' && PROT.on}">Protractor</button><button class="k-btn rd" data-kx="read">Read the lesson</button></header>`;
  }
  function sheet(set, a, q) {
    K.seen = triesOf(a, q);   /* the checks the child has seen on this page: it goes with the next check, the server refuses when there are others */
    return top(set, a, q) + `<main class="kx-body"><h1 class="k-h2 kx-title">${esc(nameOf(set))}${set.kind === 'section' ? ' · ' + esc(secTitle(set)) : ''}</h1>${noteOf(set)}${set.qids.map(x => item(set, a, x, x === q)).join('')}<div class="k-row kx-end"><button class="k-btn" data-kx="q" data-q="end">Summary</button></div></main>`;
  }
  /* one question of the page; on: the open one */
  function item(set, a, q, on) {
    const b = qb(q), id = ` class="k-paper kq${on ? ' kx' : ''}" id="kq-${esc(q)}" data-kq="${esc(q)}"`; if (!b) return `<section${id}><p class="k-status">Question ${esc(q)} is not in the book any more.</p>${on ? footHTML(set, a, q) : ''}</section>`;
    const n = triesOf(a, q), ed = editable(a, q), scope = scopeOf(a), auto = hasAuto(b), hand = !auto, key = scope + '-' + q, mine = moved(a, b), c = lastCheck(a, b);
    const s0 = n ? eff(a, q, 0) : '', sN = n > 1 ? eff(a, q, n - 1) : '';
    /* wide screens: the question on the left stays in sight, the answer and its keys are on the right (css/kid-pages.css). A question answered only by hand keeps the whole width for the board */
    const two = auto || (n && !ed), inp = ed ? input(set, a, q, b, on, { n, scope, auto, hand, key, c, marks: n && !mine ? c.res : null, res: n && (!mine || c.own) ? c.res : null }) : '', cut = inp.indexOf('<details class="kx-work"'), ans = two && cut >= 0 ? inp.slice(0, cut) : inp, work = two && cut >= 0 ? inp.slice(cut) : '';
    let R = '';
    let h = `<section${id.replace('k-paper kq', 'k-paper kq' + (two ? ' two' : ''))} aria-labelledby="kxh-${esc(q)}"><div class="kq-pair"><div class="kq-l">` + head(b, n && s0 !== 'pending' ? `<span class="kq-r">${sign(s0, EN, true)}${sN === 'c' ? `<span class="kq-c">corrected ${sign('c', EN)}</span>` : ''}</span>` : '', 'kxh-' + q) + question(b);
    if (b.hints && b.hints.length && ed) { const k = S.hintN[q] || 0; h += `<div class="hints">${b.hints.slice(0, k).map((x, i) => `<div class="hint"><b>Hint ${i + 1}.</b> ${md(x)}</div>`).join('')}${k < b.hints.length ? `<div><button class="k-btn quiet" data-act="hint" data-q="${esc(q)}">💡 ${k ? 'Another hint' : 'Hint'}</button></div>` : ''}</div>` }
    { const T = n ? tries(b, a, n, S.work, EN, i => from(a, q, i)) : ''; if (ed) h += T; else R += T }
    /* an answer on this device that is not the one that was checked: another device was faster; it stays here, unmarked */
    if (n && mine && !ed && !Array.from({ length: n }, (_, i) => tryOf(a, q, i)).some(t => sameAns(b, ansOf(a, q), t.ans))) R += given(b, ansOf(a, q), null, EN);
    if (auto && c && !sameAns(b, ansOf(a, q), c.ans)) { const own = !!S.drafts[scope + '|' + q]; if (!(own && c.own)) R += checkedNote(b, c.ans, c.res, eff(a, q, n - 1), own, !ed) }
    if (ed) R += `<div class="${n ? 'redo' : 'kq-do'}">${n ? `<div class="tr-h"><span>${n > 1 ? 'Correct it again' : 'Correct it'}</span></div>` : ''}${ans}</div>`;
    h += `</div><div class="kq-a">${R}</div></div>${work}`;
    if (S.st.lessons && S.st.lessons[q]) { const ok = n >= 2 || s0 === 'c'; h += `<div class="k-row kq-full">${ok ? `<a class="k-btn" href="lesson.html?book=${encodeURIComponent(S.bookId)}&q=${encodeURIComponent(q)}&back=${encodeURIComponent(set.id)}">See the full explanation</a>` : '<button class="k-btn" disabled>See the full explanation</button><span class="k-s">Correct it once first.</span>'}</div>` }
    if (n && set.kind === 'section' && !set.extra && (s0 === 'w' || s0 === 'p') && sN !== 'c') h += `<div class="k-row"><button class="k-btn" data-go="sec" data-id="${esc(set.id)}">Learn first: ${esc(secTitle(set))}</button></div>`;   // before the correction
    h += anaBox(q);
    if (a && closedQ(a, q) && released(a, q) && !waitingQ(a, q) && a === latest(set.id)) { h += `<div><button class="k-btn" data-act="esol" data-q="${esc(q)}" aria-expanded="${!!S.open['e' + q]}">${S.open['e' + q] ? 'Hide the solution' : 'Solution'}</button></div>`; if (S.open['e' + q]) h += solBox('esol', q, 'Solution') }
    return h + (on ? footHTML(set, a, q) : '') + '</section>';
  }
  /* what a parent wrote to try i */
  function from(a, q, i) {
    const note = a.notes && a.notes[i ? q + '|' + i : q];
    return note && note.t ? `<section class="kx-from" aria-label="From your parent"><div class="k-row"><b class="k-grow">From your parent</b>${note.tr ? expSeg() : ''}</div><div class="hand">${t3(note.t, note.tr)}</div></section>` : '';
  }
  /* the place for the answer; a correction shows only the boxes that were not right. Open: boxes with the keypad, and the board; else the boxes (a tap opens the question) and a picture of the board */
  function input(set, a, q, b, on, x) {
    let h = '';
    if (x.auto) {
      const F = b.parts.filter(p => p.mode === 'auto').flatMap(p => p.fields), typed = F.some(f => f.kind !== 'choice'), fx = F.some(isFx), why = !!x.marks && onlyForm(x.c), comma = F.some(f => f.kind === 'set'), wrong = Object.values(x.marks || {}).filter(v => v === false).length;
      h += `<div class="ans kxans">${partsHTML(b.parts.map(p => p.mode === 'auto' && x.res ? Object.assign({}, p, { fields: p.fields.filter(f => x.res[f.fid] === false) }) : p).filter(p => p.mode !== 'auto' || p.fields.length), x.scope, q, ansOf(a, q), x.marks, false, true)}${on && typed && (pad() || !TOUCH) ? (fx ? S.fx.keys(F) : keypad(comma, F.filter(f => f.kind !== 'choice').length > 1)) : ''}${on && typed && TOUCH ? `<div class="kx-kbd"><button class="k-btn quiet" data-kx="kbd">${pad() ? '⌨ Use the iPad keyboard' : '123 Use the number pad'}</button></div>` : ''}</div>`;
      if (wrong) h += `<p class="kx-why"${on ? ' id="kxwhy"' : ''}>${why ? FORM : wrong === 1 ? 'The box with ✗ is not right yet.' : 'The boxes with ✗ are not right yet.'}</p>`;
    }
    const I = S.work.ink || {}, some = !!I[x.key] || !!((S.work.photos || {})[x.key] || []).length;
    if (!on) {
      const live = INKS.get(x.key), has = !x.n && (some || !!(live && live.strokes.length));
      return h + (has ? view(x.key) + photos(x.key, S.work) : '') + `<div class="k-row">${x.auto ? `<button class="k-btn" data-kx="open" data-q="${esc(q)}">${x.n ? 'Correct it' : 'Check'}</button>` : `<button class="k-btn" data-kx="open" data-q="${esc(q)}">✎ ${x.n ? 'Correct it' : has ? 'Go on writing' : 'Write your answer'}</button>`}</div>`;
    }
    const wOpen = S.open['kw' + x.key] !== undefined ? S.open['kw' + x.key] : x.hand || some || waits(b);
    return h + `<details class="kx-work" data-kw="${esc(x.key)}" data-wo="${wOpen ? 1 : 0}"${wOpen ? ' open' : ''}><summary><span aria-hidden="true">✎</span> ${x.hand ? 'Write your answer' : waits(b) ? 'Write your explanation too' : 'Show your working'}</summary><div class="in"><p class="k-status">Do not write your name here or on the photo.</p>${wOpen ? inkHTML(x.key, true, x.hand ? 'Your answer' : waits(b) ? 'Your explanation' : 'Your working (optional)') + workHTML(x.key, true, { bare: true }) : ''}</div></details>`;
  }
  /* the answer shown is not the one that was checked last: changed here since, or checked on another device */
  const moved = (a, b) => { const c = lastCheck(a, b); return !!c && (!sameAns(b, ansOf(a, b.id), c.ans) || (!!S.dirty[scopeOf(a) + '|' + b.id] && c.own)) };
  function keypad(comma, many) {
    const k = (v, l, c, al) => `<button type="button" data-ins="${esc(v)}"${c ? ` class="${c}"` : ''} aria-label="${esc(al || l || v)}">${esc(l || v)}</button>`;
    return `<div class="k-key" role="group" aria-label="Maths keys">${['7', '8', '9'].map(x => k(x)).join('')}${k('+', '+', 'op', 'plus')}${k('-', '−', 'op', 'minus')}${k('BS', '⌫', 'op', 'delete')}${['4', '5', '6'].map(x => k(x)).join('')}${k('§rt', '√', 'op', 'square root')}${k('§sq', 'x²', 'op', 'squared')}${k('π', 'π', 'op', 'pi')}${['1', '2', '3'].map(x => k(x)).join('')}${k('(', '(', 'op', 'open bracket')}${k(')', ')', 'op', 'close bracket')}${k('/', '/', 'op', 'divided by')}${k('0')}${k('.', '.', 'op', 'point')}${comma ? k(',', ',', 'op', 'comma') : ''}${k('×', '×', 'op', 'times')}${k('^', 'xⁿ', 'op', 'power')}${k('§go', '→', 'op', 'move right')}${many ? k('NEXT', 'Next box', 'op wide', 'next box') : ''}</div>`;
  }
  /* can the question be handed in now: an answer typed, or handwriting or a photo for a question a parent marks */
  function ready(set, a, q) {
    const b = qb(q); if (!b) return false;
    if (hasAuto(b)) return Object.values(ansOf(a, q)).some(v => String(v || '').trim());
    const key = scopeOf(a) + '-' + q, ink = INKS.get(key);
    return !!((ink && (ink.strokes.length || (ink.text || '').trim() || (ink.typing && ink.typing()))) || ((S.work.photos || {})[key] || []).length);
  }
  function foot(set, a, q) {
    const b = qb(q), n = triesOf(a, q), sN = n ? eff(a, q, n - 1) : '', hand = !hasAuto(b), ok = ready(set, a, q), dirty = !!b && moved(a, b), can = editable(a, q);
    const B = (t, act, main, dis) => `<button class="k-btn${main ? ' main' : ''}" data-kx="${act}"${dis ? ' disabled' : ''}>${t}</button>`, say = (sign, t) => `<span class="k-say" role="status"><span class="sign" aria-hidden="true">${sign}</span><span>${t}</span></span>`;
    const next = B('Next', 'next', true), skip = B('Skip', 'skip');
    if (!b) return { cls: '', h: say('', 'This question is missing.') + next };
    if (waitingQ(a, q)) return { cls: 'acc', h: say('✎', 'Handed in. A parent will mark it.') + next };
    if (n === 0) return { cls: '', h: `<span class="k-grow"></span>${skip}${B(hand ? 'Hand in' : 'Check', 'check', true, !ok || K.busy)}` };
    if (dirty && !can) return { cls: '', h: say('', 'This question is finished.') + next };
    if (sN === 'c') return { cls: 'ok', h: say('✓', hand || n === 1 ? 'Correct' : n === 2 ? 'Correct after a second try' : 'Correct now') + next };
    if (!can) return { cls: sN === 'p' ? 'half' : 'bad', h: say(sN === 'p' ? '½' : '✗', sN === 'p' ? 'Partly right' : 'Still not right') + next };
    if (hand) return { cls: sN === 'p' ? 'half' : 'bad', h: say(sN === 'p' ? '½' : '✗', sN === 'p' ? 'Partly right. Correct it and hand it in once more.' : 'Not right. Correct it and hand it in once more.') + skip + B('Hand in again', 'check', true, !ok || K.busy) };
    if (dirty) return { cls: '', h: say('', (n === 1 ? 'Second try: ' : 'Next try: ') + (lastCheck(a, b).own ? 'change your answer, then check.' : 'look at your answer, then check.')) + B('Check', 'check', true, !ok || K.busy) };
    return n === 1 ? { cls: 'bad', h: say('✗', 'Not yet. Try once more.') + B('Try again', 'again', true) } : { cls: 'bad', h: say('✗', 'Still not right. You can correct it again.') + skip + B('Try again', 'again', true) };
  }
  function footHTML(set, a, q) { const f = foot(set, a, q), m = K.msg && K.msg.q === q ? `<p class="k-msg${K.msg.err ? ' err' : ''}" role="alert">${esc(K.msg.t)}</p>` : S.msg && S.msg.err && S.msg.set === set.id ? `<p class="k-msg err" role="alert">Not saved yet (${esc(S.msg.t.replace(/^Not saved: /, ''))}). Your answer stays here and is saved when you check.</p>` : ''; return `<footer class="k-foot ${f.cls}" id="kfoot">${f.h}${m}</footer>` }
  function upFoot() { const el = document.getElementById('kfoot'); if (!el || S.view.t !== 'ex' || !K.set || K.q === 'end') return; const a = latest(K.set.id), f = foot(K.set, a, K.q), m = el.querySelector('.k-msg'); el.className = 'k-foot ' + f.cls; el.innerHTML = f.h + (m ? m.outerHTML : '') }
  /* what the stars are for: the first check of a finished set */
  function starLine(set) { if (!window.KP || !S.me) return ''; KP.load(S.me.id); const n = KP.starsOf('ma', S.bookId, set.id); return n ? `<p class="k-row k-starline">${KP.stars(n)}<span class="k-s">Right at the first check: 80% is one star, 90% two, 95% three.</span></p>` : '' }
  function summary(set, a) {
    const Q = set.qids, c3 = Q.filter(q => triesOf(a, q) > 2 && eff(a, q, 1) !== 'c' && eff(a, q, triesOf(a, q) - 1) === 'c').length, c1 = Q.filter(q => checksOf(a, q) >= 1 && eff(a, q, 0) === 'c').length, c2 = Q.filter(q => checksOf(a, q) >= 2 && eff(a, q, 0) !== 'c' && eff(a, q, 1) === 'c').length;
    const w = Q.filter(q => waitingQ(a, q)).length, left = Q.filter(q => !handedIn(a, q)), all = !left.length;
    const L = bookSets(), i = L.findIndex(s => s.id === set.id), nx = i >= 0 ? L.slice(i + 1).find(s => doneOf(s) < s.qids.length) || L[i + 1] : null;
    let h = top(set, a, 'end') + `<main class="kx-body"><section class="k-paper k-sum" aria-labelledby="ksum"><div class="kx-head"><h2 id="ksum">${esc(nameOf(set))}: summary</h2></div><dl><dt>${c1}</dt><dd>right the first time</dd><dt>${c2}</dt><dd>right at the second try</dd>${c3 ? `<dt>${c3}</dt><dd>right after more corrections</dd>` : ''}<dt>${w}</dt><dd>waiting for a parent to mark</dd>${left.length ? `<dt>${left.length}</dt><dd>not done yet</dd>` : ''}</dl>${all ? starLine(set) : ''}`;
    h += `<ul class="k-list">${Q.map(x => { const s = qState(a, x); return `<li><button class="k-item" data-kx="q" data-q="${esc(x)}"><span class="k-st ${s.st}" aria-hidden="true">${s.sign}</span><b class="k-num">${esc(x)}</b><span class="k-grow">${s.t}</span></button></li>` }).join('')}</ul>`;
    if (K.msg && K.msg.q === 'end') h += `<p class="k-msg${K.msg.err ? ' err' : ''}" role="alert">${esc(K.msg.t)}</p>`;
    h += `<div class="k-row">${left.length ? `<button class="k-btn big main" data-kx="q" data-q="${esc(left[0])}">Continue with ${esc(left[0])}</button>` : nx && set.kind !== 'practice' ? `<button class="k-btn big main" data-kx="go" data-id="${esc(nx.id)}">Next section</button>` : ''}<button class="k-btn big" data-go="home">Back to contents</button>${all ? '<button class="k-btn big" data-kx="new">Start again</button>' : ''}</div>`;
    return h + '</section></main>';
  }

  /* ---------- after each render ---------- */
  function after(v) {
    document.documentElement.classList.add('kid');
    if (v.t !== 'ex' || !K.set) { K.at = ''; return }
    drawViews(document); { const c = document.querySelector('.kx-strip [aria-current="true"]'); if (c) c.parentElement.scrollLeft = c.offsetLeft - c.parentElement.clientWidth / 2 }
    if (K.to) { const id = K.to; K.to = ''; Promise.resolve().then(() => { const e = document.getElementById(id); if (e) e.scrollIntoView({ block: 'start' }) }) }   // after render has set the scroll place
    for (const i of document.querySelectorAll('.kx input[data-fld]')) { if (pad()) i.setAttribute('inputmode', 'none'); else i.removeAttribute('inputmode'); const w = document.getElementById('kxwhy'); if (w && i.closest('.fld.bad')) i.setAttribute('aria-describedby', 'kxwhy') }
    if (K.act) { const e = document.querySelector(`.kq.kx input[data-fld$="${CSS.escape(K.act.id)}"]:not(:disabled)`); if (e) { e.focus({ preventScroll: true }); try { e.setSelectionRange(K.act.s, K.act.e) } catch (x) { } return } }
    if (!TOUCH && !K.pop && (!document.activeElement || document.activeElement === document.body || document.activeElement.id === 'main')) { const i = document.querySelector('.kx .fld.bad input:not(:disabled), .kx input[data-fld]:not(:disabled)'); if (i) i.focus({ preventScroll: true }) }
  }
  const go2 = (set, q) => { K.pop = false; K.msg = null; location.hash = 'ex:' + set + (q ? '~' + q : '') };
  /* open another question of the page where it is: nothing jumps under the finger */
  function openQ(q, fld) {
    const el = document.getElementById('kq-' + q), y = el ? el.getBoundingClientRect().top : 0; if (K.q !== q) forget(scopeOf(latest(K.set.id)) + '-' + K.q);
    K.pop = false; K.msg = null; K.q = q; S.view.id = K.at = K.set.id + '~' + q; try { window.history.replaceState(null, '', '#ex:' + K.at) } catch (e) { }
    render(true);
    const now = document.getElementById('kq-' + q), m = document.getElementById('main'); if (now && m) m.scrollTop += now.getBoundingClientRect().top - y;
    const i = now && (fld ? now.querySelector(`input[data-fld$="${CSS.escape(fld.replace(/^[^|]*/, ''))}"]`) : now.querySelector('.fld.bad input, input[data-fld]')); if (i && (fld || !TOUCH)) i.focus({ preventScroll: true });
  }
  function nextQ() { const Q = K.set.qids, i = Q.indexOf(K.q); go2(K.set.id, i >= 0 && i < Q.length - 1 ? Q[i + 1] : 'end') }
  const sleep = t => new Promise(r => setTimeout(r, t));
  /* what the timer counts now (js/timer.js): the open question while it can be answered, or the open practice question */
  const timeKey = (set, q) => `ma|${S.bookId}|${set}|${q}`;
  window.timerItem = () => {
    if (!S.me || isP()) return '';
    if (S.view.t === 'ex') return K.set && K.q && K.q !== 'end' && qb(K.q) && editable(latest(K.set.id), K.q) ? timeKey(K.set.id, K.q) : '';
    return S.view.t === 'know' && EX.K && EX.K.p && EX.K.p.state !== 'closed' ? EX.pTimeKey(EX.K) : '';
  };
  async function check() {
    const set = K.set, q = K.q, tk = timeKey(set.id, q); let sent = {}, sec; const seen = K.seen; if (K.busy || !set) return; K.busy = true; K.msg = null; upFoot();
    try {
      clearTimeout(saveT); await flushDrafts();
      const why = await inkReady(k => !k.startsWith('p-') && !k.endsWith('.first') && k.slice(k.indexOf('-') + 1) === q);   // the handwriting is on the server first, or nothing is handed in
      if (why) { K.msg = { q, err: true, t: why }; K.busy = false; render(true); return }
      for (let i = 0; S.saving && i < 150; i++) await sleep(100);   // drafts are on the server first
      const a = latest(set.id); sent = ansOf(a, q); sec = window.itemTime ? itemTime.get(tk) : undefined;
      const r = await api('/api/math/check?' + B(), { method: 'POST', json: { set: set.id, attempt: a ? a.id : undefined, qid: q, ans: sent, seen, sec } }); if (sec) itemTime.took(tk, sec); if (window.KP) KP.stale();
      upsertAttempt(r, a ? null : [q]); S.own[r.id + '|' + q] = triesOf(r, q); { const k = r.id + '-' + q, i = INKS.get(k); if ((i && i.strokes.length) || (S.work.ink || {})[k]) S.work.ink[k + (triesOf(r, q) > 1 ? '.n' + triesOf(r, q) : '.first')] = true } delete S.dirty[r.id + '|' + q]; delete S.dirty['new|' + q]; delete S.drafts['new|' + q]; EX.weakAt = 0; EX.weak = null; if (S.msg && S.msg.set === set.id) S.msg = null;
    } catch (e) {
      K.msg = { q, err: true, t: !e.status ? 'Not checked: there is no connection. Your answer is kept here. Try again in a moment.' : e.status === 409 ? 'Not checked: ' + e.message + ' The page shows the latest version now.' : 'Not checked: ' + e.message };
      if (e.status === 409) try {
        S.st = await api('/api/math/state?' + B()); const a = latest(set.id), b = qb(q), c = lastCheck(a, b);
        if (c && c.n > seen && hasAuto(b) && sameAns(b, sent, c.ans)) { if (sec) itemTime.took(tk, sec); K.msg = null; S.own[a.id + '|' + q] = c.n; delete S.dirty[a.id + '|' + q] }   // this very answer was checked (the result got lost on the way): it is shown
      } catch (x) { }
    }
    K.busy = false; render(true);
  }
  document.addEventListener('click', async e => {
    if (K.pop && !e.target.closest('.kx-list')) { K.pop = false; render(true) }
    const t = e.target.closest('[data-kx]'); if (!t || t.disabled) return;
    const x = t.dataset.kx;
    if (x === 'open') { openQ(t.dataset.q); return }
    if (x === 'go') { const s = setById(t.dataset.id); go2(t.dataset.id, s && doneOf(s) >= s.qids.length ? 'end' : null) }
    else if (x === 'home') { K.pop = false; go('home') }
    else if (x === 'list') { K.pop = !K.pop; render(true); if (K.pop) { const c = document.querySelector('#kxpop [aria-current="true"]'); if (c) c.focus() } }
    else if (x === 'q') go2(K.set.id, t.dataset.q);
    else if (x === 'read') { const f = exBlock(K.q === 'end' ? K.set.qids[0] : K.q); go('sec', K.set.kind === 'practice' ? (f ? f.sec.id : null) : (f ? f.sec.id : K.set.id)) }
    else if (x === 'next' || x === 'skip') nextQ();
    else if (x === 'check') check();
    else if (x === 'again') { const i = document.querySelector('.kx .fld.bad input:not(:disabled)') || document.querySelector('.kx input[data-fld]:not(:disabled)'); upFoot(); if (i) { i.focus(); try { i.select() } catch (y) { } } }
    else if (x === 'kbd') { kbd = pad() ? 'sys' : 'pad'; S.kbd = kbd; try { localStorage.setItem('math.kbd', kbd) } catch (y) { } render(true) }
    else if (x === 'new') { try { upsertAttempt(await api('/api/math/set?' + B(), { method: 'POST', json: { set: K.set.id, action: 'new' } })); go2(K.set.id, K.set.qids[0]) } catch (y) { K.msg = { q: 'end', err: true, t: y.message }; render(true) } }
  });
  document.addEventListener('click', e => { if (e.target.closest('[data-choice],[data-ins]')) setTimeout(upFoot) });
  /* a tap into an answer of another question opens that question */
  document.addEventListener('focusin', e => { const s = S.view.t === 'ex' && e.target.dataset && e.target.dataset.fld && e.target.closest('.kq:not(.kx)'); if (s && !e.target.disabled && !openQ.on) { openQ.on = true; try { openQ(s.dataset.kq, e.target.dataset.fld) } finally { openQ.on = false } } });
  document.addEventListener('click', e => { const t = S.view.t === 'ex' && e.target.closest('.kq:not(.kx) [data-choice]'); if (t) openQ(t.closest('.kq').dataset.kq) });
  document.addEventListener('input', e => { if (e.target.dataset && e.target.dataset.fld && S.view.t === 'ex') upFoot() });
  document.addEventListener('keydown', e => {
    if (S.view.t !== 'ex') return;
    if (e.key === 'Escape' && K.pop) { K.pop = false; render(true); const b = document.querySelector('[data-kx=list]'); if (b) b.focus(); return }
    if (e.key === 'Enter' && e.target.matches && e.target.matches('.kx input[data-fld]')) { e.preventDefault(); const b = document.querySelector('#kfoot .k-btn.main'); if (b && !b.disabled) b.click(); return }
    if (e.key === 'Enter' && !K.pop && (!document.activeElement || document.activeElement === document.body || document.activeElement.id === 'main')) { const b = document.querySelector('#kfoot [data-kx=next]'); if (b) { e.preventDefault(); b.click() } }   // after a right answer: Enter goes on
  });
  document.addEventListener('toggle', e => { const d = e.target; if (d.dataset && d.dataset.kch) { S.open['kch' + d.dataset.kch] = d.open; return } if (d.dataset && d.dataset.kw !== undefined) { const k = 'kw' + d.dataset.kw, was = S.open[k] !== undefined ? S.open[k] : d.dataset.wo === '1'; if (was !== d.open) { S.open[k] = d.open; render(true) } } /* a box rendered open fires toggle too: no second render */ }, true);
  setInterval(() => { if (S.view.t === 'ex' && !K.busy) { const b = document.querySelector('#kfoot [data-kx=check]'); if (b && K.set) { const ok = ready(K.set, latest(K.set.id), K.q); if (b.disabled === ok) upFoot() } } }, 700);
  /* what the page shows from the server: the poll of math.js renders the page again only when this changes */
  function sig() { if (!K.set) return ''; const a = latest(K.set.id); if (K.q === 'end') return JSON.stringify(a); return JSON.stringify([a && a.id, S.st.lessons, K.set.qids.map(q => { const n = triesOf(a, q); return [n, Array.from({ length: n }, (_, i) => [eff(a, q, i), a.notes && a.notes[i ? q + '|' + i : q]]), released(a, q)] })]) }
  /* signing out: the open answer, the drafts and every board are on the server first. A locked board can never be saved (it says so itself) and does not keep the child here */
  async function out(btn) {
    btn.disabled = true; const NOT = 'Not signed out: your last work is not saved yet. Check the connection, then try again.';
    const why = await leave(async () => {
      if (EX.K && EX.K.p && EX.K.dirty) await EX.pSave(EX.K);
      clearTimeout(saveT); await flushDrafts(); const ink = await inkReady(k => !(INKS.get(k) || {}).lock); for (let i = 0; S.saving && i < 100; i++) await sleep(100);
      if (ink === INK_NOT_FULL) return 'Not signed out: a board is full and its last writing is not saved. Erase something, then try again.';
      return ink || S.saving || Object.keys(saveQ).length || (EX.K && EX.K.dirty) ? NOT : '';
    });
    if (why) { btn.disabled = false; tell(btn, why) }
  }
  const menu = () => { if (S.me && !isP()) fold(document.getElementById('bar'), S.me.name) };   // renderBar of math.js calls it: the bar never stands without its menu
  return { out, menu, owns, page, after, card, qState, nextSet, K, sig, upFoot };
})();
window.KID = KID;
if (S.me) keep(S.me); start('#bar [data-act=out]', () => render(true));
if (S.meta && S.st && S.me && !isP()) render(true);  /* the book was there before this file */
