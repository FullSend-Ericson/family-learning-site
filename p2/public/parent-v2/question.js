// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* One question with everything about it. The same block in the drawer of every page and, without the frame, on the marking page. */
import { h, html, useState } from './view.js';
import { t, seconds, result } from './text.js';
import { Button, Choice, Drawer, SubjectTag, fit } from './ui.js';
import { CommentBox, TriText, useTongue } from './comment.js';

/** @typedef {import('./api.js').Mark} Mark */
/** One place to answer: a gap in French, a part of a question in maths.
 * self = the child marked it, '' = not marked yet.
 * @typedef {{id:string, label:any, his:any, fix?:any, fixRes?:string, key:any, res:Mark|''|'wait', byParent?:boolean, self?:boolean, name?:string, item?:string}} Place name: the label without formulas; item: French, the item of the exercise it belongs to */
/** @typedef {{at:string, res:string, what?:any, sec?:number, note?:string}} Try */
/** @typedef {import('./comment.js').Tri} Tri */
/** @typedef {{s:string, title:string, where:string, day:string, sec?:number, text:any, res:string, fixed?:?Mark, seenSolution?:boolean, places:Place[], official:boolean, key?:string, work?:any,
 *   note?:Tri, cause?:?{kind:string, step:string, error:Tri, should?:Tri}, explain?:any, open?:boolean, before?:Try[],
 *   orig?:string[], first?:any, later?:any, marks?:{now:string, mine:boolean}[], solution?:?{text:any, open:boolean}, desk?:string[], locked?:boolean}} Question first, later: the results in words; locked = an earlier time, nothing can be changed; orig: book and question, for the page of the original book */

/** @type {Record<string, [string, string]>} */
const CAUSES = { knowledge: ['不懂', 'Did not know'], slip: ['算错', 'Slip'], misread: ['没看清题', 'Misread'] };
/** @param {string} k */
export const causeName = k => (CAUSES[k] ? t(...CAUSES[k]) : k);

/** Right, partly, wrong. @param {{value:?Mark, onPick:(m:Mark)=>void, label:string}} p */
export const Marks = ({ value, onPick, label }) => html`<div class="marks" role="group" aria-label=${label}>${/** @type {Mark[]} */ (['c', 'p', 'w']).map(m =>
  html`<button type="button" key=${m} class=${'mark-' + m} aria-pressed=${String(value === m)} onClick=${() => onPick(m)}>${result(m)}</button>`)}</div>`;

/** The answers of a question with several places; each can be put right: in French the newest answer, in maths the first one. @param {{s:string, places:Place[], locked?:boolean, busy?:boolean, onRight:(id:string, right:boolean)=>void}} p */
export const Places = ({ s, places, locked, busy, onRight }) => {
  const change = !locked && (s === 'fr' || places.length > 1) && places.some(p => !p.self), fixes = places.some(p => p.fix);
  return html`<div class="scroll" ref=${fit}><table class="gaps"><thead><tr><th scope="col">${s === 'fr' ? t('题', 'Item') : t('小题', 'Part')}</th><th scope="col">${t('孩子的答案', 'Answer')}</th>
  ${fixes ? html`<th scope="col">${t('订正', 'Correction')}</th>` : ''}<th scope="col">${places.every(p => p.self) ? t('参考答案', 'Model answer') : t('正确答案', 'Right answer')}</th>${change ? html`<th scope="col"><span class="label">${t('改判', 'Change')}</span></th>` : ''}</tr></thead><tbody>${places.map(p =>
  html`<tr key=${p.id}><th scope="row">${p.label}</th><td class=${p.res ? 'strong res-' + p.res : ''} lang=${s === 'fr' ? 'fr' : undefined}><span class="lines">${p.his || (s === 'fr' ? t('没答', 'No answer') : t('（空着）', '(empty)'))}</span>${p.self ? html`<span class="small block muted">${p.res ? t('孩子自评：', 'By the child: ') + result(p.res) : t('孩子还没有自评', 'Not marked by the child yet')}</span>` : ''}</td>
    ${fixes ? html`<td class=${p.fixRes ? 'strong res-' + p.fixRes : ''} lang=${s === 'fr' ? 'fr' : undefined}>${p.fix || ''}</td>` : ''}<td lang=${s === 'fr' ? 'fr' : undefined}><span class="lines">${p.key}</span></td>
    ${change ? html`<td>${p.self ? '' : p.byParent ? html`<span class="row"><span class="res-c">${t('你判对', 'Right, by you')}</span>${h(Button, { kind: 'text', disabled: busy, onClick: () => onRight(p.id, false) }, t('撤销', 'Undo'))}</span>`
      : (s === 'fr' && p.fixRes || p.res) === 'c' ? '' : h(Button, { disabled: busy, onClick: () => onRight(p.id, true), label: t(`${p.name || p.label}：判对`, `${p.name || p.label}: right`) }, t('判对', 'Right'))}</td>` : ''}</tr>`)}</tbody></table></div>`;
};

/** Question, answers, working: the part that is also on the marking page. @param {{q:Question, busy?:boolean, onRight:(id:string, right:boolean)=>void}} p */
export function QuestionBody({ q, busy, onRight }) {
  const one = q.places.length === 1 && q.s === 'ma' && q.places[0], notOfficial = q.official ? '' : html`<p class="small muted">${t('非官方，由 AI 整理；只给你看', 'Not official, made by AI; only for you')}</p>`;
  return html`<div class="q-text">${q.text}</div>${q.orig ? html`<q-orig key=${q.orig.join()} book=${q.orig[0]} q=${q.orig[1]}></q-orig>` : ''}
    <div class="gap-top">${one ? html`<div class="two-col three"><div><div class="label">${t('孩子的答案', 'Answer')}</div><div class=${'answer res-' + one.res}>${one.his || t('（空着）', '(empty)')}</div>
        </div>${one.fix ? html`<div><div class="label">${t('订正', 'Correction')}</div><div class="answer">${one.fix}</div></div>` : ''}
        <div><div class="label">${t('正确答案', 'Right answer')}</div><div class="answer">${one.key}</div>${notOfficial}</div></div>`
      : q.places.length ? html`${h(Places, { s: q.s, places: q.places, locked: q.locked, busy, onRight })}${notOfficial}` : ''}</div>
    ${q.work ? html`<div class="gap-top two-col"><div class="big"><h3>${t('孩子写的', 'Working')}</h3><div class="hand">${q.work}</div></div>${q.key ? html`<div><h3>${t('参考答案', 'Model answer')}</h3><p class="key-text">${q.key}</p>${notOfficial}</div>` : ''}</div>` : ''}`;
}

/** What the analysis of the steps says. @param {{cause:NonNullable<Question['cause']>}} p */
function Cause({ cause }) {
  const [tongue, bar] = useTongue(), more = cause.error.en || cause.error.fr;
  return html`<div class="part"><div class="row between"><h3>${t('错在哪里', 'Where it went wrong')}</h3>${more ? bar : ''}</div><div class="row"><span class="tag">${causeName(cause.kind)}</span><b class="strong">${cause.step}</b></div>
    <div class="gap-small">${h(TriText, { text: cause.error, tongue })}${cause.should && (cause.should.zh || cause.should.en) ? html`<h4 class="label">${t('应该这样', 'It should be')}</h4>${h(TriText, { text: cause.should, tongue })}` : ''}</div></div>`;
}
/** Shown to the child or not. @param {{open:boolean, label:string, busy?:boolean, onPick:(open:boolean)=>void}} p */
const Shown = ({ open, label, busy, onPick }) => html`<div class="row between"><span class="muted">${open ? t('孩子现在看得到', 'The child sees it') : t('孩子现在看不到', 'The child does not see it')}</span>${h(Choice, { label, value: open ? '1' : '0',
  list: [['1', t('给孩子看', 'Show')], ['0', t('不给看', 'Hide')]], onPick: v => { if (!busy) onPick(v === '1') } })}</div>`;

/** @typedef {{q:Question, busy?:boolean, alert?:any, runs?:any, onMark:(round:number, m:?Mark)=>void, onRight:(id:string, right:boolean)=>void, onNote:(v:Tri)=>void, onDirty?:(d:boolean)=>void, onOpen:(open:boolean)=>void,
 *   onSolution?:(open:boolean)=>void, onRedo?:()=>void, many?:number, onDelete?:()=>void}} DetailProps many: questions done that time; runs = the switch between the times it was done; without onRedo it cannot be started again */
/** @param {DetailProps} p */
export function QuestionDetail({ q, busy, alert, runs, onMark, onRight, onNote, onOpen, onSolution, onRedo, onDirty, many = 0, onDelete }) {
  const [asking, setAsking] = useState(false), [away, setAway] = useState(false), marks = q.marks || [];
  return html`<div class="row">${h(SubjectTag, { s: q.s })}<span class="muted">${q.where}</span></div><h1 class="gap-top">${q.title}</h1>
    <div class="facts"><span>${t('第一次', 'First')}：${q.first || html`<b class=${'strong res-' + q.res}>${result(q.res)}</b>`}</span>${q.later || q.fixed ? html`<span>${t('订正或重练后', 'Later')}：${q.later || html`<b class=${'strong res-' + q.fixed}>${result(q.fixed || '')}</b>`}</span>` : ''}
      <span>${q.day}</span>${q.sec ? html`<span>${t('用时', 'Time')} ${seconds(q.sec)}</span>` : ''}${q.seenSolution ? html`<span class="res-p strong">${t('看过解答后才做', 'Done after seeing the solution')}</span>` : ''}</div>
    ${runs ? html`<div class="gap-top">${runs}</div>` : ''}${alert || ''}
    <div class="part">${h(QuestionBody, { q, busy, onRight })}</div>
    ${q.desk && q.desk.length ? html`<div class="part"><h3>${t('给你的说明', 'Notes for you')}</h3>${q.desk.map(x => html`<p key=${x} class="muted">${x}</p>`)}</div>` : ''}
    ${q.cause ? h(Cause, { cause: q.cause }) : ''}
    ${q.s === 'ma' && marks.length ? html`<div class="part stack"><h3>${t('改判', 'Change the mark')}</h3><p class="muted">${t('第一次的机器判定会留着，随时能撤回。', 'The first mark by the machine is kept; you can undo this at any time.')}</p>
      ${marks.map((m, r) => html`<div class="row" key=${r}>${marks.length > 1 ? html`<span class="mark-name">${r ? t('订正后', 'After correction') : t('第一次', 'First')}</span>` : ''}${h(Marks, { value: /** @type {?Mark} */ (m.now), onPick: v => { if (!busy) onMark(r, v) }, label: r ? t('改判订正', 'Change the mark of the correction') : t('改判', 'Change the mark') })}
        ${m.mine ? h(Button, { kind: 'text', disabled: busy, onClick: () => onMark(r, null) }, t('撤回', 'Undo')) : ''}</div>`)}</div>` : ''}
    ${q.locked ? (Object.values(q.note || {}).some(Boolean) ? h(OldNote, { note: q.note || {} }) : '') : html`<div class="part">${h(CommentBox, { s: q.s, onDirty, value: q.note || {}, onSave: onNote, busy })}</div>`}
    ${q.explain ? html`<div class="part"><h3>${t('讲解', 'Explanation')}</h3>${h(Shown, { open: !!q.open, busy, label: t('讲解给孩子看', 'Show the explanation to the child'), onPick: onOpen })}<details><summary>${t('打开讲解', 'Read it')}</summary><div class="q-text">${q.explain}</div></details></div>` : ''}
    ${q.solution && onSolution ? html`<div class="part"><h3>${t('官方解答', 'Official solution')}</h3><p class="muted">${t('这一组题的解答一起开放。孩子做完一题，才看得到那一题的。', 'The solutions of the whole set open together. The child sees one when that question is finished.')}</p>${h(Shown, { open: q.solution.open, busy, label: t('官方解答给孩子看', 'Show the solutions to the child'), onPick: onSolution })}
      <details><summary>${t('打开解答', 'Read it')}</summary><div class="q-text">${q.solution.text}</div></details></div>` : ''}
    ${q.before && q.before.length ? html`<div class="part"><h3>${t('每次作答', 'Each time')}</h3><table class="gaps"><tbody>${q.before.map((b, i) => html`<tr key=${i}><th scope="row">${b.at}</th><td>${b.what || html`<b class=${'strong res-' + b.res}>${result(b.res)}</b>`}</td><td>${seconds(b.sec)}</td><td class="muted">${b.note || ''}</td></tr>`)}</tbody></table></div>` : ''}
    ${onRedo ? html`<div class="part">${asking ? html`<div class="danger-box"><b class="strong">${t('让孩子从空白重新做？', 'Let the child start again from blank?')}</b><p>${t('现在的答案和成绩会留着，第一次的成绩不变。', 'The present answers and marks are kept. The first mark stays.')}</p>
      <div class="row">${h(Button, { kind: 'main', disabled: busy, onClick: onRedo }, t('重新做', 'Start again'))}${h(Button, { onClick: () => setAsking(false) }, t('不改', 'Cancel'))}</div></div>` : h(Button, { onClick: () => setAsking(true) }, t('让孩子从空白重做', 'Start again from blank'))}</div>` : ''}
    ${onDelete ? html`<div class="part">${away ? html`<div class="danger-box"><b class="strong">${t(`删除这一次作答？这一次一起做的有 ${many} 题。`, `Delete this time? ${many} questions were done together.`)}</b><p>${t('这些题的答案和成绩不再算进统计，孩子也看不到。删除以后可以马上撤销。', 'Their answers and marks leave the statistics and the child no longer sees them. It can be undone right after.')}</p>
      <div class="row">${h(Button, { kind: 'danger', disabled: busy, onClick: onDelete }, t('删除', 'Delete'))}${h(Button, { onClick: () => setAway(false) }, t('不删除', 'Cancel'))}</div></div>` : h(Button, { kind: 'text', onClick: () => setAway(true) }, t('删除这一次作答…', 'Delete this time…'))}</div>` : ''}`;
}
/** @param {{note:Tri}} p */
function OldNote({ note }) {
  const [tongue, bar] = useTongue();
  return html`<div class="part"><div class="row between"><h3>${t('那一遍的点评', 'Comment of that time')}</h3>${bar}</div>${h(TriText, { text: note, tongue })}</div>`;
}
/** @param {DetailProps & {onClose:()=>void}} p */
export const QuestionDrawer = ({ onClose, ...p }) => h(Drawer, { title: p.q.title, onClose }, h(QuestionDetail, p));
