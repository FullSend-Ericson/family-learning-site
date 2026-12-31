// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Settings: one block for each thing that can be set. Every change is saved at once or with its own button, and says so. */
import { h, html, useState } from './view.js';
import { t, subject } from './text.js';
import { Button, Choice, Empty, Note, SubjectTag, fit } from './ui.js';

export const SECTIONS = () => /** @type {[string, string][]} */ ([['kids', t('孩子和 PIN', 'Children and PIN')], ['books', t('课程和书', 'Books')], ['goals', t('每天目标', 'Daily goals')], ['rules', t('批改规则', 'Marking rules')], ['phrases', t('常用评语', 'Comments')],
  ['ai', t('AI 批改', 'AI marking')], ['export', t('导出', 'Export')], ['reports', t('分析报告', 'Reports')], ['figs', t('教材配图', 'Figures')], ['answers', t('待确认的答案', 'Answers to confirm')], ['changed', t('答案改动', 'Changed answers')], ['english', t('英语存档', 'English archive')], ['look', t('界面语言', 'Language')]]);
/** @param {{value:string, href:(k:string)=>string}} p */
export const SettingsMenu = ({ value, href }) => html`<section class="list narrow"><h1>${t('设置', 'Settings')}</h1><nav class="gap-small" aria-label=${t('设置', 'Settings')}>${SECTIONS().map(([k, n]) =>
  html`<a class="item low" key=${k} href=${href(k)} aria-current=${k === value ? 'page' : undefined}><span class="name">${n}</span></a>`)}</nav></section>`;

/** @param {{name:string, goals:Record<string, number>, done:Record<string, number>, onSave:(g:Record<string, number>)=>void}} p done: questions a day in the last 7 days */
export function Goals({ name, goals, done, onSave }) {
  const [g, setG] = useState(/** @type {Record<string, string>} */ (Object.fromEntries(['fr', 'ma'].map(s => [s, String(goals[s] || '')]))));
  const same = ['fr', 'ma'].every(s => (+g[s] || 0) === (goals[s] || 0));
  return html`<h1>${t(`${name} 每天做多少题`, `${name}: questions a day`)}</h1><p class="muted">${t('每个孩子、每一科自己填。空着就是没有目标，孩子首页不显示。', 'Your own number for each child and subject. Empty = no goal, nothing on the child’s page.')}</p>
    ${['fr', 'ma'].map(s => html`<div class="setting" key=${s}><label class="row"><span class="grow"><h2>${subject(s)}</h2><span class="muted">${t(`最近 7 天，平均每天做 ${done[s]} 题`, `Last 7 days: ${done[s]} a day`)}</span></span>
      <input class="input short" type="number" min="0" max="500" inputmode="numeric" value=${g[s]} onInput=${(/** @type {any} */ e) => setG({ ...g, [s]: e.target.value })} /><span>${t('题', '')}</span></label></div>`)}
    <div class="gap-top">${h(Button, { kind: 'main', disabled: same, onClick: () => onSave({ fr: +g.fr || 0, ma: +g.ma || 0 }) }, t('保存', 'Save'))}</div>`;
}
/** @typedef {{check:string, sets:string, delf:string, more:string, books:{id:string, t:string, auto:boolean}[]}} Rules */
/** @param {{name:string, rules:Rules, note?:any, onSet:(k:string, v:string)=>void}} p */
export const RulesBlock = ({ name, rules, onSet, note }) => html`<h1>${t('批改规则', 'Marking rules')}</h1>${note || ''}
  <div class="setting"><h2>${t(`${name} 的法语练习谁来检查`, `Who checks ${name}’s French`)}</h2><p class="muted">${t('选“孩子自己”，做完马上看到对错。选“只有家长”，交上来由你批。', '“The child”: the result is shown at once. “Only a parent”: it comes to you.')}</p>
    ${h(Choice, { label: t('谁来检查', 'Who checks'), value: rules.check, onPick: v => onSet('check', v), list: [['self', t('孩子自己', 'The child')], ['parent', t('只有家长', 'Only a parent')]] })}</div>
  <div class="setting"><h2>${t('法语练习整套一起检查', 'French: check a whole set together')}</h2><p class="muted">${t('一套是一份作业，或教材的一页。整套都写好才能检查，整套做完才能看答案和讲评视频。', 'A set is one homework, or one page of the book. It is checked when all of it is written; answers and videos open when all of it is finished.')}</p>
    ${h(Choice, { label: t('怎么检查', 'How to check'), value: rules.sets, onPick: v => onSet('sets', v), list: [['on', t('整套一起', 'Whole set')], ['off', t('一道一道', 'One by one')]] })}</div>
  <div class="setting"><h2>${t('法语作文和口语', 'French writing and speaking')}</h2><p class="muted">${t('作文由 AI 先批，你确认以后孩子才看到分数和点评。评分按 DELF B2 官方评分表，这里选哪一种考试。口语由孩子自己对照。', 'The AI marks writing first; the child sees score and comment after you confirm. The grid is that of the DELF B2; choose the version here. Speaking: the child compares.')}</p>
    ${h(Choice, { label: t('哪一种 DELF B2', 'Which DELF B2'), value: rules.delf, onPick: v => onSet('delf', v), list: [['junior', t('学生（junior / scolaire）', 'Student (junior / scolaire)')], ['adult', t('成人（tout public）', 'Adult (tout public)')]] })}</div>
  <div class="setting"><h2>${t('做完的数学题，自动打开官方解答', 'Open the official solution of finished maths questions')}</h2><p class="muted">${t('等你批的题，批完才打开。', 'Answers that wait for you stay closed until you mark them.')}</p>${rules.books.map(b =>
    html`<div class="row between" key=${b.id}><span>${b.t}</span>${h(Choice, { label: b.t, value: b.auto ? '1' : '0', onPick: v => onSet('auto:' + b.id, v), list: [['1', t('自动打开', 'Open')], ['0', t('不打开', 'Keep closed')]] })}</div>`)}</div>
  <div class="setting"><h2>${t('数学题的次要知识点怎么算', 'Secondary points of a maths question')}</h2><p class="muted">${t('一道题常常用到几个知识点。这里定次要的那几个算多少。所有孩子用同一个设置。', 'A question often needs several points. This is the weight of the others, the same for all children.')}</p>
    ${h(Choice, { label: t('次要知识点', 'Secondary points'), value: rules.more, onPick: v => onSet('more', v), list: [['0', t('不算', 'None')], ['0.25', '25%'], ['0.5', '50%'], ['0.75', '75%'], ['1', t('一样算', 'Full')]] })}</div>`;

/** @typedef {import('./api.js').Changed} Changed */
/** @param {{list:Changed[], busy:boolean, name:(x:Changed)=>string, where:(x:Changed)=>string, onMark:(x:Changed)=>void, onKeep:(x:Changed)=>void}} p */
export const ChangedAnswers = ({ list, busy, name, where, onMark, onKeep }) => html`<h1>${t('答案改动', 'Changed answers')}</h1><p class="muted">${t('答案文件改过以后，这些作答按新答案会得到不同的结果。成绩不会自己变，每一条由你决定。', 'After a change of the key these answers would be marked differently. Nothing changes by itself; you decide each one.')}</p>
  ${list.length ? list.map(x => html`<div class="setting" key=${x.key}><div class="row">${h(SubjectTag, { s: x.s })}<b class="strong">${name(x)}</b><span class="muted">${where(x)}</span></div>
    <div class="scroll" ref=${fit}><table class="gaps"><thead><tr><th scope="col">${t('小题', 'Part')}</th><th scope="col">${t('孩子的答案', 'Answer')}</th><th scope="col">${t('现在的正确答案', 'Key now')}</th><th scope="col">${t('现在的判定', 'Mark now')}</th><th scope="col">${t('重判以后', 'Marked again')}</th></tr></thead>
    <tbody>${x.places.map((p, i) => html`<tr key=${i}><th scope="row">${p.n || t('答案', 'Answer')}${p.check > 1 ? html`<span class="block small muted">${t('订正', 'Correction')}</span>` : ''}</th><td class="strong">${p.his || t('（空着）', '(empty)')}</td><td>${p.key}</td><td class=${'strong res-' + p.old}>${t(...RES[p.old])}</td><td class=${'strong res-' + p.res}>${t(...RES[p.res])}</td></tr>`)}</tbody></table></div>
    <div class="row">${h(Button, { disabled: busy, onClick: () => onMark(x) }, t('按新答案重判', 'Mark again'))}${h(Button, { kind: 'text', disabled: busy, onClick: () => onKeep(x) }, t('保持原来的', 'Keep the old mark'))}</div></div>`)
  : h(Empty, { title: t('没有受影响的作答', 'Nothing affected') }, t('以后改了答案，受影响的作答会列在这里。', 'If a key changes later, the answers it affects are listed here.'))}`;
/** @type {Record<string, [string, string]>} */
const RES = { c: ['对', 'Right'], p: ['部分对', 'Partly'], w: ['错', 'Wrong'] };

/** Account of one child; deleting says first what it does and asks for the name. @param {{name:string, onSave:(name:string, pin:string)=>void, onDelete:()=>void, startOpen?:boolean}} p */
export function KidAccount({ name, onSave, onDelete, startOpen }) {
  const [n, setN] = useState(name), [pin, setPin] = useState(''), [ask, setAsk] = useState(!!startOpen), [typed, setTyped] = useState('');
  const on = (/** @type {(s:string)=>void} */ f) => (/** @type {any} */ e) => f(e.target.value);
  return html`<div class="setting"><h2>${name}</h2><div class="two-col"><label class="field">${t('名字', 'Name')}<input class="input" maxlength="40" value=${n} onInput=${on(setN)} /></label>
    <label class="field">${t('新 PIN，不改就空着', 'New PIN, empty = no change')}<input class="input" type="password" autocomplete="new-password" value=${pin} onInput=${on(setPin)} /></label></div>
    <div class="row">${h(Button, { kind: 'main', disabled: (n === name || !n.trim()) && !pin, onClick: () => onSave(n, pin) }, t('保存', 'Save'))}${ask ? '' : h(Button, { kind: 'text', onClick: () => setAsk(true) }, t('删除这个账户…', 'Delete this account…'))}</div>
    ${ask ? html`<div class="danger-box"><b class="strong wrong-text">${t(`删除 ${name} 的账户`, `Delete the account of ${name}`)}</b><p>${t('这个孩子不能再登录，作答和成绩也不再显示。记录文件还留在 NAS 上，但网站上没有恢复的按钮。', 'This child can no longer sign in, and the answers and marks are no longer shown. The files stay on the NAS, but there is no button to bring them back.')}</p>
      <label class="field">${t(`要删除，请输入名字：${name}`, `To delete, type the name: ${name}`)}<input class="input" value=${typed} onInput=${on(setTyped)} /></label>
      <div class="row">${h(Button, { kind: 'danger', disabled: typed !== name, onClick: onDelete }, t('删除账户', 'Delete the account'))}${h(Button, { onClick: () => { setAsk(false); setTyped('') } }, t('不删除', 'Cancel'))}</div></div>` : ''}</div>`;
}
/** A new child, or the parent's own PIN: two fields and a button. @param {{title:string, labels:[string, string], secret:boolean, button:string, busy:boolean, onSave:(a:string, b:string)=>Promise<boolean>}} p secret: the first field is a PIN too */
export function TwoFields({ title, labels, secret, button, busy, onSave }) {
  const [a, setA] = useState(''), [b, setB] = useState('');
  return html`<div class="setting"><h2>${title}</h2><div class="two-col"><label class="field">${labels[0]}<input class="input" type=${secret ? 'password' : 'text'} autocomplete=${secret ? 'new-password' : 'off'} maxlength="40" value=${a} onInput=${(/** @type {any} */ e) => setA(e.target.value)} /></label>
    <label class="field">${labels[1]}<input class="input" type="password" autocomplete="new-password" value=${b} onInput=${(/** @type {any} */ e) => setB(e.target.value)} /></label></div>
    <div class="row">${h(Button, { disabled: busy, onClick: async () => { if (await onSave(a, b)) { setA(''); setB('') } } }, button)}</div></div>`;
}
/** Which books the child sees; the work in a hidden book is kept. value null = all French and English books; maths: each book and, as id+extra, its extra questions
 * @param {{name:string, books:{id:string, title:string}[], value:?string[], maths:Record<string, boolean>, mathBooks:{id:string, title:string}[], busy:boolean, onSave:(l:?string[])=>void, onMaths:(m:Record<string, boolean>)=>void}} p */
export function BooksBlock({ name, books, value, maths, mathBooks, busy, onSave, onMaths }) {
  const all = books.map(b => b.id), [on, setOn] = useState(value || all), [none, setNone] = useState(false), [ma, setMa] = useState(maths), sameMa = Object.keys(maths).every(k => !!ma[k] === !!maths[k]), same = all.every(x => on.includes(x) === (value || all).includes(x));
  return html`<h1>${t(`${name} 能看到的书和课程`, `Books ${name} can see`)}</h1><p class="muted">${t('去掉勾，孩子就看不到，直接输入网址也打不开。已经做的都留着，再勾上就回来。', 'Without a tick the child does not see it and cannot open it by its address. The work is kept and comes back with the tick.')}</p>
    <fieldset class="plain gap-top" aria-label=${t('书和课程', 'Books')}>${books.map(b => html`<label class="check" key=${b.id}><input type="checkbox" checked=${on.includes(b.id)} onChange=${() => { setNone(false); setOn(l => (l.includes(b.id) ? l.filter(x => x !== b.id) : [...l, b.id])) }} /><span>${b.title}</span></label>`)}</fieldset>
    <div class="foot">${none ? h(Note, { kind: 'bad' }, t('至少留一本。', 'Leave at least one.')) : ''}${h(Button, { kind: 'main', disabled: busy || same, onClick: () => { if (on.length) onSave(all.every(x => on.includes(x)) ? null : on); else setNone(true) } }, t('保存', 'Save'))}</div>
    ${mathBooks.length ? html`<div class="setting"><h2>${t('数学书', 'Maths books')}</h2><fieldset class="plain gap-top" aria-label=${t('数学书', 'Maths books')}>${mathBooks.flatMap(b => [[b.id, b.title, ''], ...(b.id + '+extra' in maths ? [[b.id + '+extra', t('补充题', 'Extra questions'), t('不算进完成度。', 'They do not count as part of the book.')]] : [])]).map(([id, title, note]) => html`<label class="check" key=${id}><input type="checkbox" checked=${!!ma[id]} disabled=${id.endsWith('+extra') && !ma[id.slice(0, -6)]} onChange=${() => setMa({ ...ma, [id]: !ma[id] })} /><span>${title}${note ? html`<span class="small block muted">${note}</span>` : ''}</span></label>`)}</fieldset>
      <div class="foot">${h(Button, { kind: 'main', disabled: busy || sameMa, onClick: () => onMaths(Object.fromEntries(Object.keys(maths).filter(k => !!ma[k] !== !!maths[k]).map(k => [k, !!ma[k]]))) }, t('保存数学书', 'Save maths books'))}</div></div>` : ''}`;
}
/** @param {{list:string[], busy:boolean, onSave:(l:string[])=>void}} p */
export function PhrasesBlock({ list, busy, onSave }) {
  const [v, setV] = useState(list.join('\n')), now = v.split('\n').map(x => x.trim()).filter(Boolean);
  return html`<h1>${t('常用评语', 'Common comments')}</h1><p class="muted">${t('每行一条，最多 30 条，批改时点一下就能加上。空着就用网站自带的四条，它们有中英法三种。', 'One on each line, 30 at most; one click adds it while marking. Empty = the four that come with the site, in three languages.')}</p>
    <textarea class="input gap-top" rows="8" aria-label=${t('常用评语', 'Common comments')} value=${v} onInput=${(/** @type {any} */ e) => setV(e.target.value)}></textarea><div class="gap-top">${h(Button, { kind: 'main', disabled: busy || now.join('\n') === list.join('\n'), onClick: () => onSave(now) }, t('保存', 'Save'))}</div>`;
}
