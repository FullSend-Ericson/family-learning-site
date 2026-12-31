// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Marking of maths: the list of everything the child handed in (all, not marked, wrong), to tick for the AI or to open one after the other. The page of exercises itself is page.js. */
import { h, html, useState } from './view.js';
import { t, comma, day, one, result } from './text.js';
import { Button, Empty, Tabs, fit } from './ui.js';
import { link } from './nav.js';

/** One question as it was handed in at one time. first: the first mark; wait: a mark is missing; n: how often it was handed in; e: what the AI says; lesson: the full explanation
 * @typedef {{key:string, a:any, q:string, set:any, day:string, at:string, first:string, last:string, wait:boolean, n:number, hand:boolean, e:?import('./api.js').SheetAi, lesson:any}} Item */
export const KINDS = /** @type {const} */ (['', 'm', 'w', 's']);
const PAGE = 60;
/** E = exercises of a section, R = review, C = challenge. @param {string} id */
const kindOf = id => (/^[RC]/.test(id) ? id[0] : 'E');

/** Everything that was handed in, newest first. @param {any} state @param {any} work @param {Record<string, import('./api.js').SheetAi>} ai @param {any[]} sets @param {(s:string)=>string} dayOf @returns {Item[]} */
export function itemsOf(state, work, ai, sets, dayOf) {
  const by = Object.fromEntries(sets.map(s => [s.id, s])), ink = work.ink || {}, photos = work.photos || {}, o = /** @type {Item[]} */ ([]);
  for (const a of state.attempts) {
    const set = by[a.set];
    if (a.deleted || !a.rounds || !a.rounds.length || !set) continue;
    for (const q of set.qids) {
      const n = triesOf(a, q);
      if (!n) continue;
      const k = `${a.id}-${q}`, marks = Array.from({ length: n }, (_, i) => String(eff(a, q, i) || '')), at = String((a.rounds[0].at) || a.createdAt || ''), e = ai[q] && ai[q].a === a.id ? ai[q] : null, x = (state.lessons || {})[q];
      o.push({ key: `${a.id}|${q}`, a, q, set, at, day: dayOf(at), first: marks[0], last: marks[n - 1], wait: marks.includes('pending'), n, hand: !!((a.inked && a.inked[q]) || ink[k] || ink[k + '.first'] || (photos[k] || []).length), e, lesson: x && x.a === a.id ? x : null });
    }
  }
  return o.sort((x, y) => y.at.localeCompare(x.at) || x.set.qids.indexOf(x.q) - y.set.qids.indexOf(y.q));
}
const wrong = (/** @type {Item} */ x) => x.first === 'w' || x.first === 'p';
/** @param {Item} x @param {string} k */
export const isKind = (x, k) => (k === 'm' ? x.wait : k === 'w' ? wrong(x) : k === 's' ? !!x.e && x.e.st === 'sug' : true);
/** @param {Item[]} l @param {Record<string, string>} q @param {string} today @param {?Set<string>} only the mistakes of one point */
export function filtered(l, q, today, only) {
  const from = q.d ? new Date(Date.parse(today + 'T12:00:00Z') - (+q.d - 1) * 864e5).toISOString().slice(0, 10) : '';
  return l.filter(x => isKind(x, q.t || '') && (!q.c || String(x.set.ch) === q.c) && (!q.k || kindOf(x.set.id) === q.k) && (!from || x.day >= from) && (!only || only.has(x.q)));
}
/** What an AI may still mark or look at: not what is right already. @param {Item} x */
export const markable = x => x.first !== 'c';

/** @param {{all:Item[], list:Item[], q:Record<string, string>, kid:string, today:string, chapters:any[], point:string, ticks:string[], setTicks:(l:string[])=>void, go:(x:Record<string, string>)=>void, bar:any}} p */
export function MarkList({ all, list, q, kid, today, chapters, point, ticks, setTicks, go, bar }) {
  const [max, setMax] = useState(PAGE), num = (/** @type {string} */ k) => all.filter(x => isKind(x, k)).length, on = new Set(ticks), full = list.length > 0 && list.every(x => on.has(x.key));
  const box = (/** @type {string} */ label, /** @type {string} */ k, /** @type {[string, string][]} */ l) => html`<label class="field">${label}<select class="input" data-k=${k} value=${q[k] || ''} onChange=${(/** @type {any} */ e) => { setMax(PAGE); go({ [k]: e.target.value }) }}>${l.map(([v, x]) => html`<option key=${v} value=${v}>${x}</option>`)}</select></label>`;
  const name = (/** @type {string} */ zh, /** @type {string} */ en, /** @type {string} */ k) => t(`${zh} ${num(k)}`, `${en} ${num(k)}`), chs = chapters.filter(c => all.some(x => x.set.ch === c.n));
  return html`<div class="gap-top">${h(Tabs, { label: t('显示哪些题', 'Which questions'), value: q.t || '', onPick: v => { setMax(PAGE); go({ t: v }) }, list: [['', name('全部', 'All', '')], ['m', name('未批改', 'To mark', 'm')], ['w', name('错题', 'Wrong', 'w')], ...(num('s') ? [/** @type {[string, any]} */ (['s', name('AI 建议待确认', 'From the AI', 's')])] : [])] })}</div>
    <div class="filters gap-small">${box(t('章节', 'Chapter'), 'c', [['', one('全部章节', 'All chapters')], ...chs.map(c => /** @type {[string, string]} */ ([String(c.n), `${c.n} ${c.title}`]))])}${box(t('题型', 'Kind'), 'k', [['', one('全部题型', 'All kinds')], ['E', one('练习', 'Exercises')], ['R', one('复习题', 'Review')], ['C', one('挑战题', 'Challenge')]])}${box(t('日期', 'Day'), 'd', [['', one('全部日期', 'Any day')], ['7', one('最近 7 天', 'Last 7 days')], ['30', one('最近 30 天', 'Last 30 days')]])}</div>
    ${point ? html`<p class="row gap-small"><span class="tag">${t('只看这个知识点的错题', 'Mistakes of one point')}${one('：', ': ')}${point}</span>${h(Button, { kind: 'text', onClick: () => go({ tag: '' }) }, t('看全部', 'Show all'))}</p>` : ''}
    ${!list.length ? h(Empty, { title: q.t === 'm' ? t('没有等你批的题', 'Nothing to mark') : t('没有符合条件的题', 'No questions match') }, t('换一个条件，或者点“全部”。', 'Change the filters, or choose All.')) : html`<div class="scroll gap-small" ref=${fit}><table class="t mid marklist"><thead><tr><th scope="col"><label class="check tick"><input type="checkbox" checked=${full} aria-label=${t('全选', 'All')} onChange=${() => setTicks(full ? ticks.filter(k => !list.some(x => x.key === k)) : [...new Set([...ticks, ...list.map(x => x.key)])])} /><span class="phone-only" aria-hidden="true">${t('全选', 'All')}</span></label></th>
      ${[t('题目', 'Question'), t('第一次', 'First'), t('订正后', 'Corrected'), t('日期', 'Day'), t('过程', 'Working'), t('AI', 'AI')].map((x, i) => html`<th scope="col" key=${i}>${x}</th>`)}</tr></thead><tbody>${list.slice(0, max).map(x => html`<tr key=${x.key} data-key=${x.key}>
        <td><label class="check tick"><input type="checkbox" checked=${on.has(x.key)} aria-label=${t(`选 ${x.q}`, `Choose ${x.q}`)} onChange=${(/** @type {any} */ e) => setTicks(e.target.checked ? [...ticks, x.key] : ticks.filter(k => k !== x.key))} /></label></td>
        <th scope="row"><a href=${link('grade', kid, { ...q, a: x.a.id, one: x.q })}>${x.q}</a></th><td>${h(Res, { v: x.first })}</td><td>${x.n > 1 && x.first !== 'c' ? h(Res, { v: x.last }) : html`<span class="muted">—</span>`}</td><td class="nowrap">${day(x.day, today)}</td><td class="muted">${x.hand ? t('有手写', 'By hand') : t('没有', 'None')}</td><td>${h(AiState, { x })}</td></tr>`)}</tbody></table></div>`}
    ${list.length > max ? html`<div class="gap-small">${h(Button, { onClick: () => setMax(max + 200) }, t(`再显示一些，还有 ${list.length - max} 题`, `Show more, ${list.length - max} left`))}</div>` : ''}${bar}`;
}
/** @param {{v:string}} p */
const Res = ({ v }) => (v === 'pending' ? html`<span class="res-wait">${t('未批', 'To mark')}</span>` : v === 'c' || v === 'p' || v === 'w' ? html`<b class=${'strong res-' + v}>${result(v)}</b>` : html`<span class="muted">—</span>`);
/** @param {{x:Item}} p */
function AiState({ x }) {
  const st = x.e ? x.e.st : '', l = [st === 'queued' ? t('在等批', 'Waits') : st === 'sug' ? t('有建议，请确认', 'Please confirm') : st === 'fail' ? t('没批成', 'Failed') : '',
    x.lesson ? (x.lesson.st === 'queued' ? t('在等讲解', 'Explanation waits') : x.lesson.st === 'ready' ? (x.lesson.share ? t('讲解已给孩子', 'Explanation given') : t('讲解已写好', 'Explanation ready')) : t('讲解没写好', 'Explanation failed')) : ''].filter(Boolean);
  return l.length ? html`<span class=${st === 'sug' ? 'ai-text strong' : 'muted'}>${l.map((s, i) => html`${i ? comma() : ''}${s}`)}</span>` : html`<span class="muted">—</span>`;
}
