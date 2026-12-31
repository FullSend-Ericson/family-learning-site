// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Marking of French: the list on the left, and the answers on the right. */
import { h, html } from './view.js';
import { t, one, result } from './text.js';
import { Button, Empty, Tabs } from './ui.js';
import { Marks } from './question.js';

/** @typedef {import('./question.js').Place} Place */
/** @typedef {import('./api.js').QueueItem} QueueItem */
/** @param {NonNullable<QueueItem['essay']>} e */
const essayState = e => { const n = typeof e.total === 'number' ? ` ${e.total} / 25` : ''; return e.st === 'queued' ? t('AI 正在批', 'With the AI') : e.st === 'done' ? (n ? n.trim() : t('批过了', 'Marked')) : e.st === 'sug' ? t('AI 建议', 'AI:') + n : e.st === 'fail' ? t('AI 没批成', 'AI failed') : t('等 AI 批改', 'Waits for the AI') };
/** @param {QueueItem} i */
const stateOf = i => (i.essay ? essayState(i.essay) : i.state === 'mark' ? (i.check > 1 ? t('订正，未批', 'Correction') : t('未批', 'To mark')) : i.state === 'wait' ? t('等 AI 批改', 'Waits for the AI') : i.state === 'done' ? result(i.res) || t('看过了', 'Seen')
  : i.res ? t('孩子判', 'Child') + ' ' + result(i.res) : i.left < i.n ? t('孩子没判完', 'Partly marked') : t('孩子没判', 'Not marked'));
/** What an AI has to do with an exercise, in the words of the list of maths. @param {QueueItem} i */
const aiOf = i => (i.ai ? { queued: t('在等批', 'Waits'), sug: t('有建议，请确认', 'Please confirm'), fail: t('没批成', 'Failed') }[i.ai.st] || '' : '');
/** @typedef {'mark'|'wait'|'look'|'done'} Filter */
/** An open answer as the server names it. @param {QueueItem} i @returns {string[]} */
export const refsOf = i => (i.open || []).map(k => `${i.book}|${i.ex}|${k}`);
/** What is left to do, in one line: "all marked" is said only of what waits for the parent. @param {QueueItem[]} items */
export function headline(items) {
  const n = (/** @type {Filter} */ f) => items.filter(i => i.state === f).length, look = n('look'), wait = n('wait');
  if (n('mark')) return t(`还有 ${n('mark')} 份等你批`, `${n('mark')} left to mark`);
  const more = [look ? t(`还有 ${look} 份可以抽查`, `${look} to check if you like`) : '', wait ? t(`${wait} 篇作文等 AI 批`, `${wait} pieces of writing wait for the AI`) : ''].filter(Boolean);
  return more.length ? [wait ? t('练习都批完了', 'All exercises are marked') : t('作业都批完了', 'All work is marked'), ...more].join(one('，', '; ')) : t('都批完了', 'All marked');
}
/** @param {{items:QueueItem[], filter:Filter, current:string, name:(i:QueueItem)=>string, where:(i:QueueItem)=>string, onFilter:(f:Filter)=>void, onPick:(id:string)=>void, ticks:string[], setTicks:(l:string[])=>void, children?:any}} p children: the choice of the subject; ticks: open answers for the AI */
export const Queue = ({ items, filter, current, name, where, onFilter, onPick, ticks, setTicks, children }) => {
  const n = (/** @type {Filter} */ f) => items.filter(i => i.state === f).length, list = items.filter(i => i.state === filter), all = list.flatMap(refsOf), full = all.length > 0 && all.every(r => ticks.includes(r));
  const flip = (/** @type {string[]} */ l, /** @type {boolean} */ on) => setTicks(on ? [...new Set([...ticks, ...l])] : ticks.filter(r => !l.includes(r)));
  /** @type {[Filter, string][]} */
  const tabs = [['mark', t('等你批', 'To mark')], ['look', t(`抽查 ${n('look')}`, `Check ${n('look')}`)], ['done', t('批过的', 'Marked')]];
  if (n('wait') || filter === 'wait') tabs.splice(-2, 0, ['wait', t(`作文 ${n('wait')}`, `Writing ${n('wait')}`)]);
  return html`<section class="list"><h1>${t('批改', 'Marking')}</h1><p class="lead">${headline(items)}</p>${children || ''}
  ${h(Tabs, { label: t('看哪些', 'Show'), value: filter, onPick: v => onFilter(/** @type {Filter} */ (v)), list: tabs })}
  ${all.length ? html`<label class="check queue-all"><input type="checkbox" checked=${full} onChange=${(/** @type {any} */ e) => flip(all, e.target.checked)} />${t('全选，送 AI 批改', 'All, for the AI')}</label>` : ''}
  <div class="gap-small queue">${list.map(i => { const r = refsOf(i), on = r.filter(x => ticks.includes(x)).length, ai = aiOf(i); return html`<div class="line" key=${i.id}>${all.length ? html`<label class="check tick">${r.length ? html`<input type="checkbox" checked=${on === r.length} ref=${(/** @type {any} */ e) => { if (e) e.indeterminate = on > 0 && on < r.length }} aria-label=${t(`选 ${name(i)}`, `Choose ${name(i)}`)} onChange=${(/** @type {any} */ e) => flip(r, e.target.checked)} />` : ''}</label>` : ''}
    <button type="button" class="item" aria-current=${i.id === current ? 'true' : undefined} onClick=${() => onPick(i.id)}>
    <span><span class="name">${name(i)}</span><span class="under">${where(i)}</span></span><span class=${'end ' + (ai ? (i.ai?.st === 'sug' ? 'ai-text' : 'res-self') : 'res-' + (i.state === 'done' && i.res ? i.res : 'self'))}>${ai || stateOf(i)}</span></button></div>` })}</div></section>`;
};

/* ---------- one exercise: every answer stands under its item ---------- */
/** @param {{fr:{head:any, items:{n:string, text:any}[]}, places:Place[], line:(p:Place)=>any}} p */
export const InPlace = ({ fr, places, line }) => html`<div class="q-text">${fr.head}</div>${fr.items.map(i => html`<div class="fr-item" key=${i.n} data-item=${i.n}><div class="q-text">${i.text}</div>${places.filter(p => p.item === i.n).map(line)}</div>`)}${places.filter(p => !p.item).map(line)}`;

/** An answer the program has compared with the key: the answer, the key and the result; onRight: another way of writing can be put right. @param {{p:Place, onRight?:(id:string, right:boolean)=>void}} p */
export const Compared = ({ p, onRight }) => html`<div class="place" data-place=${p.id}><b class="strong place-no">${p.label}</b>
  <span><span class="label">${t('孩子', 'Child')}</span> <span class=${p.res ? 'strong res-' + p.res : ''} lang=${p.his ? 'fr' : undefined}>${p.his || t('没答', 'No answer')}</span></span>
  ${p.fix ? html`<span><span class="label">${t('订正', 'Correction')}</span> <span class=${p.fixRes ? 'strong res-' + p.fixRes : ''} lang="fr">${p.fix}</span></span>` : ''}
  <span><span class="label">${t('参考答案', 'Key')}</span> <span lang="fr">${p.key}</span></span>
  <b class=${'strong res-' + (p.fixRes || p.res)}>${result(p.fixRes || p.res)}</b>
  ${onRight ? (p.byParent ? html`<span class="row"><span class="res-c">${t('你判对', 'Right, by you')}</span>${h(Button, { kind: 'text', onClick: () => onRight(p.id, false) }, t('撤销', 'Undo'))}</span>`
    : (p.fixRes || p.res) === 'c' ? '' : h(Button, { onClick: () => onRight(p.id, true), label: t(`${p.label}：判对`, `${p.label}: right`) }, t('判对', 'Right'))) : ''}</div>`;

/** A French exercise handed in: the machine compares, the parent decides. round 1 = first marking, 2 = after the corrections. @param {{round:number, places:Place[]}} p */
export function FrenchMark({ round, places }) {
  const right = places.filter(p => !p.self && (p.fixRes || p.res) === 'c').length, of = places.filter(p => !p.self).length;
  return html`<div class="row between"><h3>${round === 1 ? t('第一次批改', 'First marking') : t('第二次批改，订正以后', 'Second marking, after the corrections')}</h3><span>${t('对', 'Right')} <b class="strong">${right} / ${of}</b></span></div>
    <p class="muted">${t('已经和答案对过。写法不同但也对的，点“判对”。', 'Compared with the key. If another way of writing is right too, press “Right”.')}${round === 1 ? t(' 第一次的结果就是成绩。', ' The first result is the score.') : ''}</p>`;
}
/** @typedef {Record<string, number>} Points of the open answers: 0, 0.5 or 1 */
export const POINTS = /** @type {Record<string, number>} */ ({ c: 1, p: 0.5, w: 0 });
/** An answer in own words beside the model answer. One that is not decided yet: v undefined. st: what the AI has to do with it; onPick missing: only to look at; tick: it can be handed to the AI
 * @param {{p:Place, v:number|undefined, onPick?:(m:number)=>void, tick?:?{on:boolean, set:(on:boolean)=>void}, st?:string, why?:string, ask?:boolean, children?:any}} p children: the sentence beside the mark */
export const OpenAnswer = ({ p, v, onPick, tick, st, why, ask, children }) => html`<div class="open-one" data-place=${p.id}><div class="row between">${tick ? html`<label class="check"><input type="checkbox" checked=${tick.on} onChange=${(/** @type {any} */ e) => tick.set(e.target.checked)} /><b class="strong">${p.label}</b></label>` : html`<b class="strong">${p.label}</b>`}
    ${ask ? html`<span class="look">${t('请你看', 'For you')}</span>` : ''}</div>
  <div class="two-col"><div><div class="label">${t('孩子写的', 'Answer')}</div><p class="key-text" lang=${p.his ? 'fr' : undefined}>${p.his || t('没答', 'No answer')}</p></div><div><div class="label">${t('参考答案', 'Model answer')}</div><p class="key-text" lang=${p.key ? 'fr' : undefined}>${p.key || t('书里没有给', 'The book gives none')}</p></div></div>
  <div class="row">${onPick ? h(Marks, { value: v === undefined ? null : v === 1 ? 'c' : v === 0 ? 'w' : 'p', onPick: m => onPick(POINTS[m]), label: t(`${p.label}：判定`, `${p.label}: mark`) }) : p.res ? html`<b class=${'strong res-' + p.res}>${result(p.res)}</b>` : html`<span class="muted">${t('还没有判', 'Not marked yet')}</span>`}
    ${onPick && p.res ? html`<span class="muted">${t('孩子判：', 'Child: ')}${result(p.res)}</span>` : ''}</div>
  ${st === 'queued' ? html`<p class="muted small">${t('在等 AI 批。', 'Waits for the AI.')}</p>` : st === 'fail' ? html`<p class="look-text small">${t('AI 试了三次都批不了，请你自己判。', 'The AI tried three times and could not mark it. Please decide yourself.')} ${why || ''}</p>` : ''}${children || ''}</div>`;
/** @param {{items:QueueItem[]}} p */
export const NothingToMark = ({ items }) => h(Empty, { title: headline(items) }, t('孩子交了新的手写题，会出现在这里。', 'New handwritten answers of the child appear here.'));
