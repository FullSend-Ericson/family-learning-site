// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Marking. Maths: the page the child did (page.js). French: a list; what is written on the right stays when another answer is chosen; nothing counts before it is saved. */
import { h, html, useState } from './view.js';
import { t, comma, day, one, result } from './text.js';
import { checkFrench, getMarking, giveOpen, noteFrench } from './api.js';
import { Button, Empty, Failure, LinkButton, Loading, Note, SubjectTag, Tabs, useLoad } from './ui.js';
import { link } from './nav.js';
import { questionName } from './progress.js';
import { CommentBox, TriText, useTongue } from './comment.js';
import { useAi } from './ai.js';
import { AiBar, Sentence } from './aibar.js';
import { QuestionBody } from './question.js';
import { Compared, FrenchMark, InPlace, NothingToMark, OpenAnswer, POINTS, Queue, refsOf } from './grade-parts.js';
import { loadFrench } from './french.js';
import { MathsPage } from './page.js';
import { Analyses } from './errors.js';
import { EssayMark, Fixes } from './essay.js';

/** @typedef {import('./api.js').QueueItem} QueueItem */
/** @typedef {import('./grade-parts.js').Filter} Filter */
/** @typedef {import('./question.js').Place} Place */
/** What the parent has chosen and written for one answer and not saved yet. right: gaps put right; pts: marks of open answers; notes: the sentences beside them
 * @typedef {{right?:string[], pts?:Record<string, number>, notes?:Record<string, import('./comment.js').Tri>, note?:import('./comment.js').Tri, essay?:import('./essay.js').EssayDraft}} Draft */

const name = (/** @type {QueueItem} */ i) => questionName(/** @type {any} */ (i));

/** @param {import('./app.js').PageProps} p */
export function GradePage(p) {
  const { overview: { o, error }, q, kid } = p, n = (/** @type {string} */ s) => o?.subjects.find(x => x.s === s)?.wait || 0;
  if (!o) return html`<div class="card fill">${error ? h(Failure, { error, onRetry: p.reload }) : h(Loading, {})}</div>`;
  const s = q.s === 'ma' || q.s === 'fr' || q.s === 'rep' ? q.s : q.f || q.i || (n('fr') && !n('ma')) ? 'fr' : 'ma', name = (/** @type {string} */ zh, /** @type {string} */ en, /** @type {number} */ k) => (k ? t(`${zh} ${k}`, `${en} ${k}`) : t(zh, en));
  const tabs = h(Tabs, { label: t('科目', 'Subject'), value: s, onPick: v => { location.hash = link('grade', kid.id, { s: v }) }, list: [['ma', name('数学', 'Maths', n('ma'))], ['fr', name('法语', 'French', n('fr'))], ['rep', t('分析报告', 'Analyses')]] });
  if (s === 'rep') return html`<div class="card fill"><h1>${t('批改', 'Marking')}</h1>${tabs}${h(Analyses, { kid: kid.id, today: o.today, ver: p.ver })}</div>`;
  return s === 'ma' ? h(MathsPage, { ...p, tabs }) : h(FrenchList, { ...p, tabs });
}

/** @param {import('./app.js').PageProps & {tabs:any}} p */
function FrenchList({ kid, q, overview, reload: count, ver, tabs }) {
  const { o, error, reload } = useLoad(() => getMarking(kid.id), [kid.id, ver]), [drafts, setDrafts] = useState(/** @type {Record<string, Draft>} */ ({})), [said, setSaid] = useState(/** @type {?{kind:'ok'|'bad', text:string, open?:string}} */ (null)), [refused, setRefused] = useState(0), [picked, setTicks] = useState(/** @type {string[]} */ ([]));
  const ai = useAi(kid.id, () => { reload(true).catch(() => { }); count() });
  if (!o) return html`<div class="card fill">${error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})}</div>`;
  const books = Object.fromEntries((overview.o?.subjects || []).flatMap(s => s.courses).map(c => [c.id, c.t])), items = o.items.filter(i => i.s !== 'ma');
  const filter = /** @type {Filter} */ (['mark', 'wait', 'look', 'done'].includes(q.f) ? q.f : items.some(i => i.state === 'mark') || !items.length ? 'mark' : items.some(i => i.state === 'look') ? 'look' : items.some(i => i.state === 'wait') ? 'wait' : 'done');
  const list = items.filter(i => i.state === filter), one = list.find(i => i.id === q.i) || list[0], can = new Set(items.flatMap(refsOf)), ticks = picked.filter(r => can.has(r));
  const go = (/** @type {string} */ f, /** @type {string} */ i = '') => { location.hash = link('grade', kid.id, { s: 'fr', f, i }) };
  const where = (/** @type {QueueItem} */ i) => day(i.day, o.today);
  const set = (/** @type {string} */ id, /** @type {Draft} */ d) => setDrafts(a => ({ ...a, [id]: { ...a[id], ...d } }));
  /** Save one, then show the next. @param {QueueItem} i @param {() => Promise<any>} f @returns {Promise<boolean>} */
  const save = async (i, f) => {
    setSaid(null);
    try { await f() } catch (e) {
      if (/** @type {import('./api.js').ApiError} */ (e).status !== 409) { setSaid({ kind: 'bad', text: t('没有保存，请重试。你选的和写的都还在。', 'Not saved. Try again; what you chose and wrote is still here.') }); return false }
      await reload(true).catch(() => { }); count(); setRefused(refused + 1);
      setDrafts(a => { const n = a[i.id]?.note, b = { ...a }; if (n) b[i.id] = { note: n }; else delete b[i.id]; return b });   // it is looked at again; what was written stays
      setSaid({ kind: 'bad', text: t(`另一台设备刚改过“${name(i)}”，这次没有保存。列表已经更新。`, `Another device has just changed “${name(i)}”. Nothing was saved; the list is up to date.`) }); return false;
    }
    const at = list.indexOf(i), next = list[at + 1] || list[at - 1];
    setDrafts(a => { const b = { ...a }; delete b[i.id]; return b });
    await reload(true).catch(() => { }); count();
    setSaid({ kind: 'ok', text: t(`已保存：${name(i)}`, `Saved: ${name(i)}`), open: `${i.s}|${i.book}|${i.ex}` });
    go(filter, next ? next.id : '');
    return true;
  };
  return html`<div class="card split">${h(Queue, { items, filter, current: one ? one.id : '', name, where, onFilter: f => { setSaid(null); go(f) }, onPick: i => { setSaid(null); go(filter, i) }, ticks, setTicks }, tabs)}
    <section class=${'one' + (one && (filter === 'mark' || filter === 'look') && !one.essay ? ' has-bar' : '')}>${said ? h(Note, { kind: said.kind }, html`${said.text} ${said.open ? h(LinkButton, { href: link('grade', kid.id, { ...q, open: said.open }) }, t('再看或修改', 'Look again or change')) : ''}`) : ''}
      ${one ? h(One, { key: one.id + one.state + one.at + refused, i: one, kid: kid.id, where: [books[one.book], day(one.day, o.today)].filter(Boolean).join(comma()), draft: drafts[one.id] || {}, more: list.length > 1, set: d => set(one.id, d), save: f => save(one, f), ai, ticks, setTicks, onStarted: () => { setTicks([]); reload(true).catch(() => { }) }, href: link('grade', kid.id, { ...q, open: `${one.s}|${one.book}|${one.ex}` }) })
        : filter === 'mark' ? h(NothingToMark, { items }) : h(Empty, { title: t('这里没有', 'Nothing here') }, filter === 'look' ? t('孩子对照参考答案自己判的法语题，会列在这里，你可以抽查。', 'French answers the child marked itself are listed here for you to check.') : t('批过的会列在这里。', 'What is marked is listed here.'))}</section></div>`;
}

/** @typedef {{i:QueueItem, kid:string, where:string, draft:Draft, more:boolean, set:(d:Draft)=>void, save:(f:()=>Promise<any>)=>Promise<boolean>, href:string, ai:ReturnType<typeof useAi>, ticks:string[], setTicks:(l:string[])=>void, onStarted:()=>void}} OneProps */
/** @param {OneProps} p */
function One({ i, kid, where, draft, more, set, save, href, ai, ticks, setTicks, onStarted }) {
  const [busy, setBusy] = useState(false), [miss, setMiss] = useState(''), [look1, setLook1] = useState('');
  const { o: fr, error, reload } = useLoad(() => loadFrench(kid, i.ex, i.book, i.essay ? 'now' : i.state === 'mark' ? 'next' : i.state === 'done' ? 'first' : 'now'), [i.id, i.at, i.essay?.st, i.ai?.st, ai.run?.done]);
  const head = html`<div class="row">${h(SubjectTag, { s: i.s })}<span class="muted">${where}</span></div><h2 class="gap-top big-name">${name(i)}</h2>`;
  if (!fr) return html`${head}${error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})}`;
  if (fr.essay) return html`${head}<div class="part">${h(QuestionBody, { q: /** @type {any} */ ({ s: 'fr', places: [], text: fr.text, work: fr.work, key: '', official: true, locked: true }), onRight: () => { } })}</div>
    ${h(EssayMark, { ai, kid, book: i.book, ex: i.ex, e: fr.essay, note: fr.note, draft: draft.essay || {}, more, set: d => set({ essay: { ...draft.essay, ...d } }), save })}`;
  const mark = i.state === 'mark', look = i.state === 'look', auto = mark && fr.auto, note = draft.note || fr.note || {}, right = draft.right || [];
  // the answer to a whole exercise is one open answer
  const places = [...(fr.places || []), ...(fr.whole && !fr.places.some(p => p.self) ? [{ id: 'x', label: t('全文', 'The whole answer'), his: fr.whole, key: fr.key, res: fr.wholeRes, self: true }] : [])];
  const open = places.filter(p => p.self), judge = !auto && (mark || look), k = (/** @type {string} */ id) => (id.startsWith('i') ? id.slice(1) : id), was = (/** @type {Place} */ p) => (p.res ? POINTS[p.res] : undefined);
  /** What stands beside one open answer: the choice of the parent, else the AI, else the child. @param {Place} p */
  const of = p => {
    const e = fr.opens?.items[k(p.id)], sug = judge && e?.st === 'sug' && e.sug ? e.sug : null, lost = !!sug && (sug.conf === 'low' || sug.verdict === 'unclear'), mine = draft.pts?.[p.id];
    const v = mine !== undefined ? mine : sug ? (lost ? undefined : POINTS[sug.verdict]) : was(p);
    return { e, sug, v, ask: !!sug && v === undefined, note: draft.notes?.[p.id] || sug?.comment || {}, own: !!draft.notes?.[p.id] };
  };
  const all = open.map(p => ({ p, ...of(p) })), left = judge ? all.filter(x => x.v === undefined).length : 0, sugs = all.filter(x => x.sug).length, same = look && !sugs && !draft.note && all.every(x => x.v === was(x.p) && !x.own);
  const refs = (judge && fr.opens ? fr.opens.can : []).map(x => `${i.book}|${i.ex}|${x}`), ref = (/** @type {Place} */ p) => `${i.book}|${i.ex}|${k(p.id)}`, on = refs.filter(r => ticks.includes(r)), full = refs.length > 0 && on.length === refs.length, papers = new Set(ticks.map(r => r.slice(0, r.lastIndexOf('|')))).size;
  const send = async () => {
    if (busy || left) return;
    setBusy(true); setMiss('');
    await save(async () => {
      if (!auto) return giveOpen(kid, { book: i.book, id: i.ex, v: fr.v || 0, key: fr.opens?.key || '', marks: Object.fromEntries(all.map(x => [k(x.p.id), x.v || 0])), sugs: Object.fromEntries(all.flatMap(x => (x.sug ? [[k(x.p.id), x.sug.at]] : []))), notes: Object.fromEntries(all.filter(x => x.own).map(x => [k(x.p.id), x.note])), ...(draft.note ? { comment: note } : {}) });
      if (draft.note) await noteFrench(kid, i.book, i.ex, note);   // it changes no version
      return checkFrench(kid, i.book, i.ex, fr.v || 0, right);
    });
    setBusy(false);
  };
  const shown = auto ? places.map(p => (right.includes(p.id) ? { ...p, ...(p.fix ? { fixRes: /** @type {'c'} */ ('c') } : { res: /** @type {'c'} */ ('c') }), byParent: true } : p.self ? p : { ...p, byParent: false })) : places;
  /** @param {Place} p */
  const line = p => {
    if (!p.self) return h(Compared, { key: p.id, p, onRight: auto ? (id, yes) => set({ right: yes ? [...right, id] : right.filter(x => x !== id) }) : undefined });
    const { e, sug, v, ask, note: said, own } = of(p), r = ref(p);
    return h(OpenAnswer, { key: p.id, p, v, ask, st: judge ? e?.st : '', why: e?.why, onPick: judge ? m => { setMiss(''); set({ pts: { ...draft.pts, [p.id]: m } }) } : undefined, tick: refs.includes(r) ? { on: ticks.includes(r), set: y => setTicks(y ? [...ticks, r] : ticks.filter(x => x !== r)) } : null },
      judge ? h(Sentence, { v: v === undefined ? '' : v === 1 ? 'c' : v === 0 ? 'w' : 'p', ask, lost: ask ? t('AI 没有把握，请你判。', 'The AI is not sure. Please decide.') : '', note: said, sug: !!sug, always: true, here: look1 === p.id, onOpen: y => setLook1(y ? p.id : '') },
        html`${sug ? h(OpenSaid, { sug }) : ''}${h(CommentBox, { key: sug?.at || '', s: 'fr', value: said, onChange: x => set({ notes: { ...draft.notes, [p.id]: x } }) })}`) : '');
  };
  const next = more && !busy ? t('，看下一份', ', next') : '', act = busy ? t('正在保存…', 'Saving…') : same ? t('同意', 'Agree') : auto ? t('保存', 'Save') : t('确认并给孩子看', 'Confirm and give to the child');
  return html`${head}
    ${auto ? html`<div class="part">${h(FrenchMark, { round: i.check, places: shown })}</div>` : ''}
    <div class="part">${h(InPlace, { fr, places: shown, line })}</div>
    ${fr.desk.length ? html`<div class="part"><h3>${t('给你的说明', 'Notes for you')}</h3>${fr.desk.map((/** @type {string} */ x) => html`<p key=${x} class="muted">${x}</p>`)}</div>` : ''}
    ${i.state === 'done' ? html`<div class="part row">${i.res ? html`<b class=${'strong res-' + i.res}>${result(i.res)}</b>` : ''}${h(LinkButton, { href }, t('改判或写点评', 'Change the mark or comment'))}</div>`
      : html`<div class="part stack">${h(CommentBox, { s: 'fr', value: note, onChange: v => set({ note: v }) })}</div>
      ${h(AiBar, { ai, kid, kind: 'open', on, all: refs.length ? refs : null, full, whole: t('整份练习', 'The whole exercise'), markable: ticks, onAll: () => setTicks(full ? ticks.filter(r => !refs.includes(r)) : [...new Set([...ticks, ...refs])]), onStarted,
        chosen: ticks.length ? html`<span class="muted">${t(`共选了 ${papers} 份，${ticks.length} 题`, `${ticks.length} chosen, from ${papers} exercises`)}</span>${h(Button, { kind: 'text', onClick: () => setTicks([]) }, t('不选了', 'Clear'))}` : html`<span class="muted">${refs.length ? '' : t('这一份没有要送 AI 的题。', 'Nothing here for the AI.')}</span>`,
        give: html`${miss ? h(Note, { kind: 'bad' }, miss) : ''}${left ? html`<p class="look-text small">${t(`还有 ${left} 题没有对错，判了才能确认。`, `${left} without a mark. Mark them first.`)}</p>` : ''}`, confirm: h(Button, { kind: 'main', disabled: busy || left > 0, onClick: send }, act + next) })}`}`;
}
/** What the AI says about one open answer: how sure it is, the mistakes of language, its words for the parent. @param {{sug:import('./api.js').OpenSug}} p */
function OpenSaid({ sug }) {
  const [tongue, bar] = useTongue(), sure = { high: t('高', 'high'), medium: t('中', 'medium'), low: t('低', 'low') }[sug.conf];
  return html`<div class="part ai-part"><div class="row between"><h3 class="ai-text">${t('AI 建议', 'Suggestion of the AI')}${sug.verdict !== 'unclear' ? one('：', ': ') + result(sug.verdict) : ''}</h3>${bar}</div><p class="small muted">${['Claude', t('把握', 'sure') + one('：', ': ') + sure].join(comma())}</p>
    ${h(TriText, { text: sug.comment, tongue })}${sug.fixes.length ? html`<div class="gap-small"><h4 class="label">${t(`语言上的错，${sug.fixes.length} 处`, `Mistakes of language, ${sug.fixes.length}`)}</h4>${h(Fixes, { list: sug.fixes, tongue })}</div>` : ''}
    ${sug.note ? html`<div class="gap-small"><h4 class="label">${t('AI 写给你的话', 'A note for you')}</h4><p>${sug.note}</p></div>` : ''}</div>`;
}
