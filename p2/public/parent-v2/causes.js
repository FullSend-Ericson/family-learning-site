// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Mistakes: why they happen (from the confirmed analysis), and choosing questions for practice. */
import { h, html, useState } from './view.js';
import { t } from './text.js';
import { Bar, Button, Drawer, Note } from './ui.js';
import { causeName } from './question.js';

/** @param {{causes:Record<string, number>, unknown:number, onPick:(k:string)=>void}} p unknown: mistakes without a confirmed analysis */
export function Causes({ causes, unknown, onPick }) {
  const all = Object.values(causes).reduce((a, b) => a + b, 0), max = Math.max(1, ...Object.values(causes));
  return html`<h2 class="gap-top">${t('为什么错', 'Why')}</h2><p class="muted">${t(`${all} 道错题已经确认了原因，还有 ${unknown} 道没有分析`, `The reason is confirmed for ${all} mistakes, ${unknown} are not analysed`)}</p>
    ${all ? html`<div class="stack gap-top">${['knowledge', 'slip', 'misread'].map(k => html`<div class="dist" key=${k}><span>${causeName(k)}</span>${h(Bar, { part: causes[k] / max })}<span><b class="strong">${causes[k]}</b> ${t('题', '')}</span>
      ${h(Button, { onClick: () => onPick(k), disabled: !causes[k], label: t(`看“${causeName(k)}”的题`, `Questions: ${causeName(k)}`) }, t('看题', 'Show'))}</div>`)}</div>` : ''}`;
}

/** @typedef {{id:string, src:string, text:any, res:string, tags?:string[], taken?:boolean}} Wrong taken = in a practice that is not finished */
const PAGE = 20;
/** Choose questions for a practice. With points the questions are of several points and nothing is ticked at first.
 * @param {{point:string, list:Wrong[], max:number, busy?:boolean, bad?:string, points?:[string, string][], today:string, onSend:(ids:string[], due:string)=>void, onClose:()=>void}} p */
export function ChoosePractice({ point, list, max, busy, bad, points, today, onSend, onClose }) {
  const [on, setOn] = useState(() => new Set(points ? [] : list.slice(0, 5).map(x => x.id))), [only, setOnly] = useState(''), [n, setN] = useState(PAGE), [due, setDue] = useState(''), [none, setNone] = useState(false), [touched, setTouched] = useState(false), full = on.size >= max;
  const flip = (/** @type {string} */ id) => { setTouched(true); setNone(false); setOn(o => { const n = new Set(o); n.has(id) ? n.delete(id) : n.size < max && n.add(id); return n }) };
  const l = only ? list.filter(x => (x.tags || []).includes(only)) : list, hint = t('成绩不算进第一次正确率。', 'It does not change the first results.');
  return h(Drawer, { title: t('安排重练', 'Practice'), onClose, keep: touched && on.size ? t(`还没安排。关掉的话，勾好的 ${on.size} 题就没了。`, `Not set yet. Closing loses the ${on.size} ticked questions.`) : '' }, html`<h1>${points ? t('自己挑题重练', 'Choose questions') : t('安排重练', 'Practice')}</h1>
    <p class="muted">${points ? t(`${point}的错题，可以跨知识点挑，最多 ${max} 题。`, `Mistakes in ${point}, of any points, ${max} at most. `) : html`${point}${t(`。先勾好了最近错的 ${Math.min(5, list.length)} 题，可以改，最多 ${max} 题。`, `. The ${Math.min(5, list.length)} latest mistakes are ticked; change them as you like, ${max} at most. `)}`}${hint}</p>
    ${points ? html`<label class="field gap-top">${t('只看这个知识点', 'Only this point')}<select class="input" value=${only} onChange=${(/** @type {any} */ e) => { setOnly(e.target.value); setN(PAGE) }}><option value="">${t('全部', 'All')}</option>${points.map(([v, name]) => html`<option key=${v} value=${v}>${name}</option>`)}</select></label>` : ''}
    <div class="gap-top">${l.slice(0, n).map(x => html`<label class="check line at-top" key=${x.id}><input type="checkbox" checked=${on.has(x.id)} disabled=${x.taken || (full && !on.has(x.id))} onChange=${() => flip(x.id)} /><span class="grow"><b class="strong">${x.src}</b>${x.taken ? html` <span class="small">${t('已安排，还没做完', 'set, not finished')}</span>` : ''}<span class="block muted">${x.text}</span></span></label>`)}</div>
    ${l.length > n ? html`<div class="gap-small">${h(Button, { onClick: () => setN(n + PAGE) }, t(`再显示一些，还有 ${l.length - n} 题`, `Show more, ${l.length - n} left`))}</div>` : ''}
    <label class="field gap-top">${t('要在哪天前做完，可以不填', 'Due, may be empty')}<input class="input" type="date" min=${today} value=${due} onInput=${(/** @type {any} */ e) => setDue(e.target.value)} /></label>
    <div class="foot">${none ? h(Note, { kind: 'bad' }, t('先勾要重练的题。', 'Tick the questions first.')) : ''}${bad ? h(Note, { kind: 'bad' }, bad) : ''}<div class="row">${h(Button, { kind: 'main', disabled: busy, onClick: () => { if (on.size) onSend([...on], due); else setNone(true) } }, t(`安排 ${on.size} 题`, `Set ${on.size} questions`))}${h(Button, { onClick: onClose }, t('不安排', 'Cancel'))}${full ? html`<span class="muted" role="status">${t(`已经选满 ${max} 题`, `${max} is the most`)}</span>` : ''}</div></div>`);
}
