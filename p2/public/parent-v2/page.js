// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Marking of maths: the page of exercises as the child did it (math/sheet.js draws it, the same code as on the child's page), with a box, ✓ and ✗ and one sentence
   beside every question (D-067). Nothing counts and the child sees nothing before "confirm" is pressed for the whole page; until then it is kept on this device. */
import { h, html, useEffect, useMemo, useRef, useState } from './view.js';
import { t, comma, day, one, plain } from './text.js';
import { dropSug, getMarking, getPoint, givePage } from './api.js';
import { Back, Button, Empty, Failure, LinkButton, Loading, Note, useLoad } from './ui.js';
import { link } from './nav.js';
import { CommentBox } from './comment.js';
import { Suggestion, causeOf, useAi } from './ai.js';
import { AiBar, Sentence, keep, kept } from './aibar.js';
import { loadMaths, loadSheet } from './maths.js';
import { MarkList, filtered, itemsOf, markable } from './marklist.js';
import { ByHand } from './byhand.js';
import { pointName } from './maps.js';
import { drawViews, forgetAll, head, oneTry, question } from '../math/sheet.js';

/** @typedef {import('./comment.js').Tri} Tri */
/** @typedef {import('./api.js').SheetAi} SheetAi */
/** What the parent has decided and not given yet, for one check of one question. was: the mark that was there then. @typedef {{v?:string, note?:Tri, cause?:import('./ai.js').CauseDraft, was?:string}} Draft */
/** One check of one question. v: the mark as it is shown, '' = nobody has decided. ask: the AI has looked and leaves it to the parent
 * @typedef {{q:string, n:number, was:string, v:string, ask:boolean, sug:?import('./api.js').Sug, note:Tri, own:boolean, type:string, point:string, draft:Draft}} Check */

/** What math/sheet.js made. @param {{text:string, cls?:string}} p */
const Drawn = ({ text, cls = '' }) => html`<div class=${cls} dangerouslySetInnerHTML=${{ __html: text }}></div>`;
/** The words of math/sheet.js. */
const words = () => ({ first: t('第一次的答案', 'First answer'), fix: (/** @type {number} */ n) => (n > 1 ? t(`第 ${n} 次订正`, `Correction ${n}`) : t('订正', 'Correction')), wait: t('等批', 'To mark'), right: t('对', 'right'), half: t('部分对', 'partly right'), wrong: t('错', 'wrong'), empty: t('空着', 'empty'), form: t('值对，但还没写成要求的形式', 'right value, another form is asked for') });
/** @param {?Tri} x */
const some = x => !!x && [x.zh, x.en, x.fr].some(Boolean);
/** The day here on which something was handed in. @param {string} s */
const localDay = s => { const d = new Date(s); return isNaN(+d) ? '' : `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}` };
/** @param {any} a */
const doneAt = a => (a.rounds && a.rounds[0] && a.rounds[0].at) || a.createdAt || '';

/** @param {any} a @param {string} q @param {number} n @param {?SheetAi} e @param {Draft} d @returns {Check} */
export function checkOf(a, q, n, e, d) {
  const was = String(eff(a, q, n) || ''), sug = e && e.st === 'sug' && e.a === a.id && e.n === n ? e.sug : null, draft = d && d.was === was ? d : {};
  const c = sug ? causeOf(sug, draft.cause || {}) : { type: '', point: '' }, lost = !!sug && (sug.conf === 'low' || sug.verdict === 'unclear' || (!sug.verdict && sug.type === 'unclear'));
  const v = draft.v || (sug ? (lost ? '' : sug.verdict || was) : was === 'pending' ? '' : was), noPoint = !!sug && v !== 'c' && c.type === 'knowledge' && !c.point;
  const old = a.notes && a.notes[n ? q + '|' + n : q], tr = (old && old.tr) || {}, there = old ? { zh: old.t === tr.en || old.t === tr.fr ? '' : old.t, en: tr.en || '', fr: tr.fr || '' } : {};
  const said = sug ? (some(sug.comment) ? sug.comment : sug.error) : null;
  return { q, n, was, v, ask: !!sug && (!v || noPoint), sug, note: draft.note || (said && some(said) ? said : there), own: !!draft.note, type: c.type, point: c.point, draft };
}
/** What goes to the server for this check, null = nothing to say. @param {Check} c @returns {?import('./api.js').PageItem} */
export const itemOf = c => (!c.v || (c.v === c.was && !c.sug && !c.own) ? null : { q: c.q, n: c.n, was: c.was, v: c.v, ...(c.own ? { note: c.note } : {}), ...(c.sug ? { at: c.sug.at } : {}), ...(c.sug && c.draft.cause ? { type: c.type, point: c.point } : {}) });

/** @param {import('./app.js').PageProps & {tabs:any}} p */
export function MathsPage({ kid, q, overview, reload: count, ver, tabs }) {
  const courses = (overview.o?.subjects || []).find(s => s.s === 'ma')?.courses || [], wait = useLoad(() => getMarking(kid.id), [kid.id, ver]), [turn, setTurn] = useState(0), [ticks, setTicks] = useState(/** @type {string[]} */ ([]));
  const items = (wait.o?.items || []).filter(i => i.s === 'ma'), first = items.find(i => i.state === 'mark') || items.find(i => i.state === 'cause') || items[0], name = q.b || first?.book || courses[0]?.id || '';
  const { o, error, reload } = useLoad(async () => { if (!name) return null; forgetAll(); return { ...await loadSheet(kid.id, name), name } }, [kid.id, name, ver, turn]);
  const pt = useLoad(async () => (q.tag ? getPoint(kid.id, 'ma', q.tag) : null), [kid.id, q.tag, ver]);
  const ai = useAi(kid.id, () => { reload(true).catch(() => { }); wait.reload(true).catch(() => { }) });
  const go = (/** @type {Record<string, string>} */ x) => { location.hash = link('grade', kid.id, { s: 'ma', b: name, ...x }) };
  const frame = (/** @type {any} */ x) => html`<div class="card fill">${tabs}${x}</div>`;
  if (!wait.o || (name && (!o || o.name !== name))) return frame(wait.error || error ? h(Failure, { error: /** @type {any} */ (wait.error || error), onRetry: () => { wait.reload(); reload() } }) : h(Loading, {}));
  const done = o ? o.state.attempts.filter((/** @type {any} */ a) => !a.deleted && a.rounds && a.rounds.length) : [], sets = o ? allSets().filter((/** @type {any} */ s) => done.some((/** @type {any} */ a) => a.set === s.id)) : [];
  if (!o || !sets.length) return frame(html`${courses.length > 1 ? h(Picker, { courses, name, sets: [], set: null, times: [], a: null, items, go, today: '' }) : ''}${h(Empty, { title: t('还没有交过题', 'Nothing handed in yet') }, t('孩子交了题，那一页就会出现在这里。', 'The page appears here when the child has handed in an answer.'))}`);
  const byTime = [...done].sort((x, y) => String(doneAt(y)).localeCompare(String(doneAt(x)))), mine = items.filter(i => i.book === name), start = mine.find(i => i.state === 'mark') || mine.find(i => i.state === 'cause');
  const a = byTime.find(x => x.id === q.a) || (q.set && byTime.find(x => x.set === q.set)) || (start && byTime.find(x => x.id === start.att)) || byTime.find(x => sets.some((/** @type {any} */ s) => s.id === x.set)), set = sets.find((/** @type {any} */ s) => s.id === a.set) || sets[0];
  const times = byTime.filter(x => x.set === set.id), whole = !q.one && (q.a || q.set), given = async () => { await Promise.all([reload(true), wait.reload(true)]).catch(() => { }); count() }, stale = () => setTurn(turn + 1);
  const { a: _a, set: _s, one: _o, ...keepQ } = q, toList = link('grade', kid.id, { ...keepQ, s: 'ma', b: name });      // the filters stay when a question is opened and closed
  if (!whole) {
    if (q.tag && !pt.o) return frame(pt.error ? h(Failure, { error: pt.error, onRetry: () => pt.reload() }) : h(Loading, {}));
    const every = itemsOf(o.state, o.work, o.ai, sets, localDay), only = pt.o ? new Set(pt.o.wrong.filter(x => x.startsWith(name + '|')).map(x => x.split('|')[1])) : null, list = filtered(every, q, wait.o.today, only), at = list.findIndex(x => x.a.id === q.a && x.q === q.one);
    if (q.one && q.a && sets.some((/** @type {any} */ s) => s.id === a.set)) {
      const to = (/** @type {number} */ i) => (list[i] ? link('grade', kid.id, { ...keepQ, s: 'ma', b: name, a: list[i].a.id, one: list[i].q }) : ''), next = to(at + 1) || (at > 0 ? to(at - 1) : '');
      return html`<div class="card fill sheet">${tabs}<div class="row between gap-small">${h(Back, { href: toList }, t('回到清单', 'Back to the list'))}<div class="row"><span class="muted">${at < 0 ? '' : t(`第 ${at + 1} 题，共 ${list.length} 题`, `${at + 1} of ${list.length}`)}</span>${to(at - 1) && at > 0 ? h(LinkButton, { href: to(at - 1) }, t('上一题', 'Back')) : ''}${to(at + 1) ? h(LinkButton, { href: to(at + 1) }, t('下一题', 'Next')) : ''}${h(LinkButton, { href: link('grade', kid.id, { s: 'ma', b: name, a: a.id }) }, t('看整页', 'Whole page'))}</div></div>
        ${h(Sheet, { key: a.id + q.one, only: q.one, next, kid, name, title: courses.find(c => c.id === name)?.t || '', set, a, o, ai, today: wait.o.today, onGiven: given, onStale: stale })}</div>`;
    }
    const on = every.filter(x => ticks.includes(x.key)), ref = (/** @type {import('./marklist.js').Item} */ x) => `${name}:${x.a.id}:${x.q}`;
    return html`<div class="card fill sheet"><h1>${t('批改', 'Marking')}</h1>${tabs}${courses.length > 1 ? h(Picker, { courses, name, sets: [], set: null, times: [], a: null, items, go: x => { setTicks([]); go(x) }, today: '' }) : ''}
      ${h(MarkList, { all: every, list, q, kid: kid.id, today: wait.o.today, chapters: o.meta.chapters, point: pt.o ? (pt.o.point ? pointName(pt.o.point) : q.tag) : '', ticks, setTicks, go: x => { location.hash = link('grade', kid.id, { ...keepQ, s: 'ma', b: name, ...x }) },
        bar: h(AiBar, { ai, kid: kid.id, on: on.map(ref), all: null, full: false, onAll: () => setTicks([]), onStarted: () => { setTicks([]); stale() }, markable: on.filter(markable).map(ref), give: '', confirm: '' }) })}
      ${h(ByHand, { kid: kid.id, book: name, on, onImport: stale })}</div>`;
  }
  return html`<div class="card fill sheet">${tabs}<div class="gap-small">${h(Back, { href: link('grade', kid.id, { s: 'ma', b: name }) }, t('回到清单', 'Back to the list'))}</div>${h(Picker, { courses, name, sets, set, times, a, items, go, today: wait.o.today })}
    ${h(Sheet, { key: a.id, kid, name, title: courses.find(c => c.id === name)?.t || '', set, a, o, ai, today: wait.o.today, onGiven: given, onStale: stale })}</div>`;
}

/** Book, section, day. The number is what waits for the parent. @param {{courses:{id:string, t:string}[], name:string, sets:any[], set:any, times:any[], a:any, items:import('./api.js').QueueItem[], go:(x:Record<string, string>)=>void, today:string}} p */
function Picker({ courses, name, sets, set, times, a, items, go, today }) {
  const waits = (/** @type {(i:import('./api.js').QueueItem)=>boolean} */ f) => { const l = items.filter(f), m = l.filter(i => i.state === 'mark').length, k = l.filter(i => i.state === 'cause').length; return m || k ? one(`（${[m ? `${m} 题待批` : '', k ? `${k} 题待确认` : ''].filter(Boolean).join('，')}）`, ` (${[m ? `${m} to mark` : '', k ? `${k} to confirm` : ''].filter(Boolean).join(', ')})`) : '' };
  const box = (/** @type {string} */ label, /** @type {string} */ value, /** @type {[string, string][]} */ list, /** @type {(v:string)=>void} */ on) => html`<label class="field">${label}<select class="input" value=${value} onChange=${(/** @type {any} */ e) => on(e.target.value)}>${list.map(([v, x]) => html`<option key=${v} value=${v}>${x}</option>`)}</select></label>`;
  return html`<div class="sheet-pick">${box(t('书', 'Book'), name, courses.map(c => [c.id, c.t + waits(i => i.book === c.id)]), v => go({ b: v }))}
    ${set ? box(t('章节', 'Section'), set.id, sets.map(s => [s.id, setName(s) + waits(i => i.book === name && i.set === s.id)]), v => go({ set: v })) : ''}
    ${a ? box(t('日期', 'Day'), a.id, times.map((x, i) => [x.id, plain(day(localDay(doneAt(x)), today)) + (times.length > 1 && times.filter(y => localDay(doneAt(y)) === localDay(doneAt(x))).length > 1 ? one(`，第 ${times.length - i} 次`, `, time ${times.length - i}`) : '')]), v => go({ a: v })) : ''}</div>`;
}
/** @param {any} s a set of the book */
const section = s => (s.ch != null && S.chs[s.ch] ? S.chs[s.ch].sections.find((/** @type {any} */ x) => x.id === s.id) : null);
/** @param {any} s */
const setName = s => { const x = section(s); return x ? `${s.id} ${x.title}` : s.title };

/** @param {{kid:import('./api.js').Kid, name:string, title:string, set:any, a:any, o:{state:any, work:any, ai:Record<string, SheetAi>, meta:any}, ai:ReturnType<typeof useAi>, today:string, onGiven:()=>Promise<void>, onStale:()=>void, only?:string, next?:string}} p only: this question alone, next: the address of the one after it */
function Sheet({ kid, name, title, set, a, o, ai, today, onGiven, onStale, only, next }) {
  const KEY = `exp.sheet.${kid.id}.${name}.${a.id}`, [drafts, setDrafts] = useState(/** @returns {Record<string, Draft>} */ () => kept(KEY, {})), [ticks, setTicks] = useState(/** @type {string[]} */ (only ? [only] : [])), [open, setOpen] = useState(''), [busy, setBusy] = useState(false), [said, setSaid] = useState(/** @type {?{kind:'ok'|'bad', text:string}} */ (null)), root = useRef(/** @type {any} */ (null));
  useEffect(() => { if (root.current) drawViews(root.current) });
  // a decision about a mark that has been changed since is over for good: it must not come back when the mark changes once more
  useEffect(() => { const d = Object.fromEntries(Object.entries(drafts).filter(([k, x]) => { const [q, n] = k.split('|'); return x.was === String(eff(a, q, +n) || '') })); if (Object.keys(d).length < Object.keys(drafts).length) { setDrafts(d); keep(KEY, d) } }, [a]);
  const put = (/** @type {Check} */ c, /** @type {Draft} */ x) => { const k = `${c.q}|${c.n}`, d = { ...drafts, [k]: { ...c.draft, ...x, was: c.was } }; setDrafts(d); keep(KEY, d); setSaid(null) };
  const L = set.qids.filter((/** @type {string} */ q) => !only || q === only).map((/** @type {string} */ q) => { const n = triesOf(a, q), e = o.ai[q] || null; return { q, x: exBlock(q), n, e: e && e.a === a.id ? e : null, checks: Array.from({ length: n }, (_, i) => checkOf(a, q, i, e, drafts[`${q}|${i}`] || {})) } });
  /** @type {Check[]} */
  const checks = L.flatMap((/** @type {any} */ l) => l.checks), ask = checks.filter(c => c.ask), items = checks.map(itemOf).filter(Boolean), stay = checks.filter(c => c.was === 'pending' && !c.v && !c.ask).length;
  const st = o.state.lessons || {}, give = Object.fromEntries(set.qids.filter((/** @type {string} */ q) => (!only || q === only) && st[q] && st[q].st === 'ready' && st[q].a === a.id && !st[q].share).map((/** @type {string} */ q) => [q, st[q].at])), nGive = Object.keys(give).length;
  const can = L.filter((/** @type {any} */ l) => l.n && l.x).map((/** @type {any} */ l) => l.q), on = can.filter((/** @type {string} */ q) => ticks.includes(q)), full = can.length > 0 && on.length === can.length, ref = (/** @type {string} */ q) => `${name}:${a.id}:${q}`;
  const send = async () => {
    if (busy || ask.length) return;
    setBusy(true); setSaid(null);
    try {
      await givePage(kid.id, name, { attempt: a.id, items: /** @type {any} */ (items), lessons: give }); const rest = only ? Object.fromEntries(Object.entries(drafts).filter(([k]) => k.split('|')[0] !== only)) : {}; setDrafts(rest); keep(KEY, rest); setOpen(''); await onGiven();
      if (only && next) { location.hash = next; return }
      setSaid({ kind: 'ok', text: nGive ? t(`已给孩子看：批改结果和 ${nGive} 题讲解。`, `Given to the child: the marks and ${nGive} explanations.`) : t('批改结果已给孩子看。', 'The marks are given to the child.') });
    } catch (e) {
      const s = /** @type {import('./api.js').ApiError} */ (e);
      if (s.status === 409) { await onGiven(); setSaid({ kind: 'bad', text: t('有一题刚在另一台设备上改过，或者 AI 又交了新的结果。什么都没有给出去，页面已经更新，请再看一遍。', 'A question was changed on another device, or the AI has handed in something new. Nothing was given; the page is up to date, please look again.') }) }
      else setSaid({ kind: 'bad', text: t('没有保存，请重试。你判的和写的都还在。', 'Not saved. Try again; what you decided and wrote is still here.') });
    }
    setBusy(false);
  };
  const right = checks.filter(c => c.n === 0 && c.v === 'c').length, wrong = checks.filter(c => c.n === 0 && (c.v === 'w' || c.v === 'p')).length, sec = section(set), ch = set.ch != null ? o.meta.chapters.find((/** @type {any} */ c) => c.n === set.ch) : null, W = words();
  const can1 = !busy && !ask.length && !!(items.length || nGive), press = useRef(/** @type {(e:any)=>void} */ (() => { }));
  press.current = e => {      // 1, 2, 3: the mark of what was handed in last; Enter: save; n: the next one
    if (e.metaKey || e.ctrlKey || e.altKey || e.isComposing || document.querySelector('dialog[open]') || /^(INPUT|SELECT|TEXTAREA|BUTTON|A|SUMMARY)$/.test(e.target.tagName)) return;
    const c = checks[checks.length - 1], v = { 1: 'c', 2: 'p', 3: 'w' }[/** @type {'1'} */ (e.key)];
    if (v && c) put(c, { v }); else if (e.key === 'Enter' && can1) send(); else if (e.key === 'n' && next) location.hash = next;
  };
  useEffect(() => { if (!only) return; const f = (/** @type {any} */ e) => press.current(e); addEventListener('keydown', f); return () => removeEventListener('keydown', f) }, [only]);
  return html`<header class="sheet-head"><p class="muted">${[title, ch ? `${ch.n} ${ch.title}` : '', setName(set)].filter(Boolean).join(' › ')}</p><h1>${t(`${kid.name}，${day(localDay(doneAt(a)), today)}做的`, `${kid.name}, ${day(localDay(doneAt(a)), today)}`)}</h1>
      ${only ? '' : html`<p class="row sheet-sum"><span class="right-text strong">✓ ${t(`${right} 题`, `${right}`)}</span><span class="wrong-text strong">✗ ${t(`${wrong} 题`, `${wrong}`)}</span>${ask.length ? html`<span class="look">${t(`请你看 ${ask.length} 处`, `${ask.length} for you`)}</span>` : ''}${stay ? html`<span class="muted">${t(`等批 ${stay} 处`, `${stay} to mark`)}</span>` : ''}</p>`}</header>
    <div class=${only ? 'one-q' : ''}><div class="sheet-paper" ref=${root}>${L.map((/** @type {any} */ l) => h(Exercise, { half: !!only, key: l.q, l, a, work: o.work, words: W, kid: kid.id, name, lesson: st[l.q] && st[l.q].a === a.id ? st[l.q] : null, ticked: ticks.includes(l.q), onTick: (/** @type {boolean} */ y) => setTicks(y ? [...ticks, l.q] : ticks.filter(x => x !== l.q)), put, open, setOpen, onDrop: async () => { await dropSug(kid.id, name, l.q).catch(() => { }); onStale() } }))}</div>${only ? h(Official, { kid: kid.id, name, set: set.id, a: a.id, q: only }) : ''}</div>
    ${h(AiBar, { ai, kid: kid.id, on: on.map(ref), all: only ? null : can.map(ref), full, onAll: () => setTicks(full ? [] : can), onStarted: () => { setTicks([]); onStale() }, markable: on.filter((/** @type {string} */ q) => { const n = triesOf(a, q), s0 = eff(a, q, 0); return s0 !== 'c' && n > 0 }).map(ref),
      give: html`${said ? h(Note, { kind: said.kind }, said.text) : ''}`, confirm: h(Button, { kind: 'main', disabled: busy || !!ask.length || !(items.length || nGive), onClick: send }, busy ? t('正在保存…', 'Saving…') : ask.length ? t(`还有 ${ask.length} 处请你看`, `${ask.length} left for you`) : only ? (next ? t('保存，下一题', 'Save, next') : t('保存', 'Save')) : t('确认并给孩子看', 'Confirm and give to the child')) })}`;
}

/** @param {{l:{q:string, x:any, n:number, e:?SheetAi, checks:Check[]}, a:any, work:any, words:any, kid:string, name:string, lesson:any, ticked:boolean, onTick:(on:boolean)=>void, put:(c:Check, d:Draft)=>void, open:string, setOpen:(k:string)=>void, onDrop:()=>void, half?:boolean}} p half: ½ can always be chosen */
function Exercise({ half, l, a, work, words: W, kid, name, lesson, ticked, onTick, put, open, setOpen, onDrop }) {
  const { q, x, n, checks } = l;
  // the question never changes while the page is open; the formulas are drawn once
  const top = useMemo(() => { if (x) S.chN = x.ch.n; return x ? [head(x.b, ''), question(x.b)] : ['', ''] }, [q]);
  if (!x) return html`<section class="sheet-q"><p class="muted">${t(`${q} 不在书里了。`, `${q} is not in the book any more.`)}</p></section>`;
  const more = (/** @type {Check} */ c) => h(Said, { key: 'say' + c.n, c, put, open, setOpen, onDrop });
  return html`<section class="sheet-q" data-q=${q}><label class="check tick sheet-tick">${n ? html`<input type="checkbox" checked=${ticked} aria-label=${t(`选 ${q}`, `Choose ${q}`)} onChange=${(/** @type {any} */ e) => onTick(e.target.checked)} />` : ''}</label>
    <div class="sheet-in"><div class="sheet-top">${h(Drawn, { text: top[0], cls: 'grow' })}${n ? h(Judge, { c: checks[0], label: q, put, half }) : html`<span class="muted small">${t('没做', 'Not done')}</span>`}</div>
      ${h(Drawn, { text: top[1] })}
      ${checks.map(c => html`<div key=${c.n} class=${'tr' + (c.n ? ' fixed' : '')} data-try=${c.n}><div class="sheet-top"><span class="tr-h grow">${c.n ? W.fix(c.n) : W.first}</span>${c.n ? h(Judge, { c, label: `${q}, ${plain(W.fix(c.n))}`, put, half }) : ''}</div>${h(Drawn, { text: plain(oneTry(x.b, a, c.n, work, W)) })}${more(c)}</div>`)}
      ${l.e && l.e.st === 'queued' ? html`<p class="muted small">${t('在等 AI 批。', 'Waits for the AI.')}</p>` : l.e && l.e.st === 'fail' ? html`<p class="look-text small">${t('AI 试了三次都批不了，请你自己判。', 'The AI tried three times and could not mark it. Please decide yourself.')} ${l.e.why}</p>` : ''}
      ${n && !half ? html`<div><a class="link-btn" href=${link('grade', kid, { ...Object.fromEntries(new URLSearchParams(location.hash.split('?')[1] || '')), kid, open: `ma|${name}|${q}` })}>${t('答案和官方解答', 'Answer and official solution')}</a></div>` : ''}
      ${lesson ? h(LessonLine, { x: lesson, href: `lesson.html?${new URLSearchParams({ book: name, q, kid })}` }) : ''}</div></section>`;
}
/** ✓ and ✗, always both there; ½ only where the AI or an old mark says so. @param {{c:Check, label:string, put:(c:Check, d:Draft)=>void, half?:boolean}} p */
function Judge({ c, label, put, half }) {
  const b = (/** @type {string} */ v, /** @type {string} */ s, /** @type {string} */ name) => html`<button type="button" class=${'judge-' + v} aria-pressed=${String(c.v === v)} aria-label=${name} onClick=${() => put(c, { v })}>${s}</button>`;
  return html`<span class="judge" role="group" aria-label=${t(`${label} 的判定`, `Mark of ${label}`)}>${c.ask ? html`<span class="look">${t('请你看', 'For you')}</span>` : !c.v ? html`<span class="muted small">${t('等批', 'To mark')}</span>` : ''}${b('c', '✓', t('对', 'Right'))}${half || [c.was, c.v, c.sug?.verdict].includes('p') ? b('p', '½', t('部分对', 'Partly right')) : ''}${b('w', '✗', t('错', 'Wrong'))}</span>`;
}
/** One sentence beside the mark, and everything behind it. @param {{c:Check, put:(c:Check, d:Draft)=>void, open:string, setOpen:(k:string)=>void, onDrop:()=>void}} p */
function Said({ c, put, open, setOpen, onDrop }) {
  const k = `${c.q}|${c.n}`;
  const lost = c.ask ? (c.v ? t('AI 说是没掌握，但没有说是哪个知识点，请选一个。', 'The AI says it was not known, but not which point. Please choose one.') : t('AI 没有把握，请你判。', 'The AI is not sure. Please decide.')) : '';
  return h(Sentence, { v: c.v, ask: c.ask, lost, note: c.note, sug: !!c.sug, math: true, always: c.own, here: open === k, onOpen: y => setOpen(y ? k : '') },
    html`${c.sug ? h(Suggestion, { sug: c.sug, mark: c.v || null, value: c.draft.cause || {}, onCause: d => put(c, { cause: d }) }) : ''}${c.sug ? html`<div>${h(Button, { onClick: onDrop }, t('不要 AI 的这条', 'Discard what the AI says'))}</div>` : ''}${h(CommentBox, { key: c.sug?.at || '', value: c.note, onChange: v => put(c, { note: v }) })}`);
}
/** @param {{x:any, href:string}} p */
function LessonLine({ x, href }) {
  if (x.st === 'queued') return html`<p class="muted small">${t('详细讲解：在等 Mac 写。', 'Full explanation: waits for the Mac.')}</p>`;
  if (x.st === 'ready') return html`<p class="row"><span class="right-text strong">${t('详细讲解已写好', 'Full explanation is ready')}</span><a class="link-btn" href=${href} target="_blank">${t('先看一遍', 'Read it')}</a><span class="muted small">${x.share ? t('孩子能看', 'The child can read it') : t('确认后给孩子', 'Given with the confirmation')}</span></p>`;
  return html`<div class="said amber"><p class="strong">${t('详细讲解没有写好，不会给孩子看。要重写就再勾上它。', 'The explanation is not good enough and is not shown to the child. Tick the question to have it written again.')}</p><p class="small">${x.st === 'bad' ? (x.bad || []).slice(0, 4).join('; ') : String(x.why || '')}</p></div>`;
}

/** Beside one question: the right answer, the official solution, what a full answer needs. @param {{kid:string, name:string, set:string, a:string, q:string}} p */
function Official({ kid, name, set, a, q }) {
  const { o, error, reload } = useLoad(() => loadMaths(kid, { ex: q, set }, name, a), [kid, name, a, q]);
  if (!o) return html`<aside class="official">${error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})}</aside>`;
  return html`<aside class="official">${o.places.length ? html`<h2>${t('正确答案', 'Right answer')}</h2>${o.places.map(p => html`<p key=${p.id} class="answer">${o.places.length > 1 ? html`<span class="muted">${p.label}</span> ` : ''}${p.key}</p>`)}` : ''}
    ${o.solution ? html`<h2>${t('官方解答', 'Official solution')}</h2><div class="q-text">${o.solution.text}</div>` : ''}${o.needs.length ? html`<h2>${t('评分要点', 'What a full answer needs')}</h2><ol class="needs">${o.needs.map((/** @type {any} */ x, /** @type {number} */ i) => html`<li key=${i}>${x}</li>`)}</ol>` : ''}</aside>`;
}
