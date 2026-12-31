// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Progress, third tab: homework and practice sets, and choosing a new one. */
import { h, html, useState } from './view.js';
import { t, day, pct } from './text.js';
import { Bar, Button, Empty, SubjectTag, fit } from './ui.js';

/** @typedef {{id:string, s:string, kind:'lesson'|'set'|'retry', title:string, where:string, at:string, due?:string, late?:boolean, doneN:number, of:number, done:boolean, n?:number, pct?:number, before?:number, note?:string}} Task */
/** The day, and changing it on the spot. @param {{x:Task, today:string, onDue?:(id:string, due:string)=>Promise<boolean>}} p */
function Due({ x, today, onDue }) {
  const [v, setV] = useState(/** @type {?string} */ (null)), said = x.due ? day(x.due, today) : t('没定', 'None'), own = x.id.startsWith('r:');   // the child's own practice has no day
  if (v !== null) return html`<div class="stack tight"><input class="input" type="date" min=${today} value=${v} aria-label=${t(`要在哪天前做完：${x.title}`, `Due: ${x.title}`)} onInput=${(/** @type {any} */ e) => setV(e.target.value)} />
    <div class="row">${h(Button, { kind: 'main', onClick: async () => { if (!onDue || await onDue(x.id, v)) setV(null) } }, t('保存', 'Save'))}${h(Button, { onClick: () => setV(null) }, t('不改', 'Cancel'))}</div></div>`;
  return html`<span class=${x.late ? 'wrong-text strong' : x.due ? '' : 'muted'}>${said}${x.late ? html`<span class="block small">${t('过期了', 'Late')}</span>` : ''}</span>
    ${own || !onDue ? '' : html`<span class="block">${h(Button, { kind: 'text', onClick: () => setV(x.due || ''), label: t(`改日期：${x.title}`, `Change the day: ${x.title}`) }, x.due ? t('改日期', 'Change') : t('定日期', 'Set a day'))}</span>`}`;
}
/** @param {{tasks:Task[], today:string, onRemove:(id:string)=>void, onDue?:(id:string, due:string)=>Promise<boolean>, onNew:()=>void}} p */
export function Tasks({ tasks, today, onRemove, onDue, onNew }) {
  const open = tasks.filter(x => !x.done), done = tasks.filter(x => x.done);
  const name = (/** @type {Task} */ x) => html`<th scope="row"><span class="row">${h(SubjectTag, { s: x.s })}<span class="grow">${x.title}<span class="muted small block">${x.kind === 'retry' ? t('重练', 'Practice') : t('作业', 'Homework')}，${x.where}</span></span></span></th>`;
  const table = (/** @type {string[]} */ heads, /** @type {any[]} */ rows) => html`<div class="scroll" ref=${fit}><table class="t even"><thead><tr>${heads.map(x => html`<th scope="col" key=${x}>${x}</th>`)}</tr></thead><tbody>${rows}</tbody></table></div>`;
  const openRow = (/** @type {Task} */ x) => html`<tr key=${x.id}>${name(x)}
    <td>${h(Due, { x, today, onDue })}</td>
    <td><span class="nowrap">${x.doneN} / ${x.of}</span>${h(Bar, { part: x.of ? x.doneN / x.of : 0 })}</td>
    <td class="end">${h(Button, { onClick: () => onRemove(x.id), label: t(`取消：${x.title}`, `Remove: ${x.title}`) }, t('取消', 'Remove'))}</td></tr>`;
  const doneRow = (/** @type {Task} */ x) => html`<tr key=${x.id}>${name(x)}<td>${x.n || '—'}</td><td>${x.pct === undefined || !x.n ? '—' : html`<b class="strong">${pct(x.pct)}</b>`}</td><td>${x.before === undefined ? '' : pct(x.before)}</td></tr>`;
  return html`<div class="row between gap-top"><h2>${t('正在做', 'To do')}</h2>${h(Button, { kind: 'main', onClick: onNew }, t('布置作业', 'Set homework'))}</div>
    ${open.length ? table([t('任务', 'Task'), t('要在哪天前做完', 'Due'), t('完成', 'Done'), ''], open.map(openRow)) : h(Empty, { title: t('现在没有任务', 'No tasks now') }, t('点“布置作业”选一课，或者在“错题”里安排重练。孩子会在自己的首页看到。', 'Choose a lesson with “Set homework”, or practice under “Mistakes”. The child sees it on the home page.'))}
    ${done.length ? html`<h2 class="gap-top">${t('最近做完', 'Finished')}</h2>${table([t('任务', 'Task'), t('题数', 'Questions'), t('做对', 'Right'), t('重练前', 'Before')], done.map(doneRow))}` : ''}`;
}
