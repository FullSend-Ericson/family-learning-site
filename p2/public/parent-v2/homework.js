// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Progress, third tab: homework and practice with the server behind it, and the drawer that sets homework. The table itself is in tasks.js. */
import { h, html, useState } from './view.js';
import { t, one, comma, day, subject } from './text.js';
import { dropTask, getTasks, setTask, taskBack, taskDue } from './api.js';
import { Button, Choice, Drawer, Failure, Loading, Note, cellName, cellState, useLoad } from './ui.js';
import { lessonName, pointName, unitName } from './maps.js';
import { Tasks } from './tasks.js';

/** @typedef {import('./api.js').Overview} Overview */
/** @typedef {import('./api.js').TaskItem} TaskItem */

/** What the server says, in the words of the table. @param {Overview} o @param {TaskItem} x @returns {import('./tasks.js').Task} */
function shown(o, x) {
  const c = o.subjects.find(s => s.s === x.s)?.courses.find(c => c.id === x.b), u = c?.units?.find(u => (u.lessons || []).some(l => l.id === x.ref)), l = u?.lessons?.find(l => l.id === x.ref), at = day(x.at.slice(0, 10), o.today);
  const base = { id: x.id, s: x.s, kind: x.kind, at: x.at, due: x.due, late: !!x.due && !x.done && x.due < o.today, doneN: x.doneN, of: x.of, done: x.done, n: x.n, pct: x.pct, note: x.note };
  if (x.kind === 'retry') return { ...base, title: x.point ? pointName(x.point) : x.title, where: t(`${at}安排`, `set ${at}`), before: x.before };
  return { ...base, title: l ? lessonName(x.s, l) : x.title, where: [c?.t, u && unitName(x.s, u)].filter(Boolean).join(comma()) };
}

/** @param {{o:Overview, kid:string}} p */
export function TasksTab({ o, kid }) {
  const { o: list, error, reload } = useLoad(async () => { const x = await getTasks(kid); return [...x.tasks, ...x.own] }, [kid]), [form, setForm] = useState(false), [busy, setBusy] = useState(false), [bad, setBad] = useState(''), [said, setSaid] = useState(/** @type {?{text:string, id:string}} */ (null));
  if (!list) return error ? h(Failure, { error, onRetry: reload }) : h(Loading, {});
  /** @param {() => Promise<any>} f @param {string} failed @param {any} [note] what to say when it is done */
  const run = async (f, failed, note = null) => {
    if (busy) return false;
    setBusy(true); setBad(''); setSaid(null);
    let ok = true;
    try { await f(); setSaid(note) } catch (e) { ok = false; setBad(/** @type {import('./api.js').ApiError} */ (e).status === 409 ? t('同样的任务已经在列表里了。', 'The same task is on the list already.') : failed) }
    await reload(true).catch(() => { }); setBusy(false);
    return ok;
  };
  const tasks = list.map(x => shown(o, x)).sort((a, b) => (a.at < b.at ? 1 : -1)), title = (/** @type {string} */ id) => tasks.find(x => x.id === id)?.title || '';
  const drop = (/** @type {string} */ id) => run(() => dropTask(kid, id), t('没有取消，请重试。', 'Not removed. Try again.'), { text: t(`已取消：${title(id)}`, `Removed: ${title(id)}`), id });
  return html`${bad ? h(Note, { kind: 'bad' }, bad) : ''}${said ? h(Note, { kind: 'ok' }, html`${said.text} ${said.id ? h(Button, { onClick: () => run(() => taskBack(kid, said.id), t('没有恢复，请重试。', 'Not brought back. Try again.')) }, t('撤销', 'Undo')) : ''}`) : ''}
    ${h(Tasks, { tasks, today: o.today, onRemove: drop, onDue: (id, due) => run(() => taskDue(kid, id, due), t('日期没有保存，请重试。', 'The day is not saved. Try again.')), onNew: () => setForm(true) })}
    ${form ? h(NewHomework, { o, kid, list, onClose: () => setForm(false), onDone: n => { setForm(false); setBad(''); setSaid({ text: t(`已布置 ${n} 项，孩子会在首页看到。`, `${n} set; the child sees it on the home page.`), id: '' }); reload(true).catch(() => { }) } }) : ''}`;
}

/** @typedef {{s:string, b:string, ref:string, name:string}} Pick a lesson that was ticked; it stays when another unit or course is shown */
/** Choose lessons (or sets of maths), a day and a word to the child. @param {{o:Overview, kid:string, list:TaskItem[], onClose:()=>void, onDone:(n:number)=>void}} p */
function NewHomework({ o, kid, list, onClose, onDone }) {
  const subs = o.subjects.filter(s => s.courses.length);
  const [s, setS] = useState(subs[0]?.s || ''), sub = subs.find(x => x.s === s) || subs[0], [cid, setC] = useState(''), c = sub ? (sub.courses.find(x => x.id === cid) || sub.courses[0]) : null;
  const units = (c?.units || []).filter(u => (u.lessons || []).length), [uid, setU] = useState(''), u = units.find(x => x.id === uid) || units.find(x => x.id === c?.now?.unit) || units[0];
  const [on, setOn] = useState(/** @type {Pick[]} */ ([])), [none, setNone] = useState(false), [due, setDue] = useState(''), [note, setNote] = useState(''), [busy, setBusy] = useState(false), [bad, setBad] = useState('');
  if (!sub || !c) return h(Drawer, { title: t('布置作业', 'Set homework'), onClose }, html`<h1>${t('布置作业', 'Set homework')}</h1><p class="muted">${t('这个孩子还没有打开任何课程。', 'No course is open for this child yet.')}</p>`);
  const waits = (/** @type {string} */ id) => list.some(x => x.b === c.id && x.ref === id && !x.done && x.kind !== 'retry');
  const same = (/** @type {Pick} */ a, /** @type {Pick} */ b) => a.b === b.b && a.ref === b.ref;
  const flip = (/** @type {Pick} */ x) => { setNone(false); setOn(l => (l.some(y => same(x, y)) ? l.filter(y => !same(x, y)) : [...l, x])) };
  const send = async () => {
    if (busy) return;
    if (!on.length) { setNone(true); return }
    setBusy(true); setBad('');
    let left = on;
    try { for (const x of on) { await setTask(kid, { kind: x.s === 'ma' ? 'set' : 'lesson', b: x.b, ref: x.ref, due, note }).catch(e => { if (e.status !== 409) throw e }); left = left.filter(y => !same(x, y)); setOn(left) } onDone(on.length) }   // 409: on the list already
    catch (e) { setBad(t('没有全部布置好，还勾着的请再试一次。', 'Not everything was set. Try again with what is still ticked.')); setBusy(false) }
  };
  const elsewhere = on.filter(x => x.b !== c.id || !(u?.lessons || []).some(l => l.id === x.ref));
  return h(Drawer, { title: t('布置作业', 'Set homework'), onClose, keep: on.length ? t(`还没布置。关掉的话，勾好的 ${on.length} 项就没了。`, `Not set yet. Closing loses the ${on.length} ticked.`) : '' }, html`<h1>${t('布置作业', 'Set homework')}</h1><p class="muted">${t('孩子会在自己的首页看到。做完没有，按孩子的做题记录判断。做完的课不能再布置；要重练，去“错题”里安排。', 'The child sees it on the home page. The records say when it is done. A finished lesson cannot be set again; for practice go to Mistakes.')}</p>
    <div class="stack gap-top">${subs.length > 1 ? h(Choice, { label: t('科目', 'Subject'), value: s, onPick: v => { setS(v); setC(''); setU('') }, list: subs.map(x => /** @type {[string, string]} */ ([x.s, subject(x.s)])) }) : ''}
      <label class="field">${t('课程', 'Course')}<select class="input" value=${c.id} onChange=${(/** @type {any} */ e) => { setC(e.target.value); setU('') }}>${sub.courses.map(x => html`<option key=${x.id} value=${x.id}>${x.t}</option>`)}</select></label>
      ${u ? html`<label class="field">${t('单元', 'Unit')}<select class="input" value=${u.id} onChange=${(/** @type {any} */ e) => { setU(e.target.value) }}>${units.map(x => html`<option key=${x.id} value=${x.id}>${unitName(s, x)}</option>`)}</select></label>
      <fieldset class="plain"><legend class="label">${t('课，可以多选', 'Lessons, one or more')}</legend>${(u.lessons || []).map(l => html`<label class="check line" key=${l.id}><input type="checkbox" checked=${on.some(x => x.b === c.id && x.ref === l.id)} disabled=${waits(l.id) || l.done} onChange=${() => flip({ s, b: c.id, ref: l.id, name: lessonName(s, l) })} />
        <span class="grow">${lessonName(s, l)}${l.sub ? html`<span class="block small muted">${l.sub}</span>` : ''}</span><span class="small muted">${waits(l.id) ? t('已布置', 'Set already') : l.done ? t('做完了', 'Finished') : l.n ? cellName(cellState(l)) : ''}</span></label>`)}</fieldset>` : ''}
      ${elsewhere.length ? html`<div><div class="label">${t('别的单元里已经勾的', 'Ticked in other units')}</div>${elsewhere.map(x => html`<div class="row between" key=${x.b + x.ref}><span class="grow">${x.name}</span>${h(Button, { kind: 'text', onClick: () => flip(x), label: t(`去掉：${x.name}`, `Remove: ${x.name}`) }, t('去掉', 'Remove'))}</div>`)}</div>` : ''}
      <label class="field">${t('要在哪天前做完，可以不填', 'Due, may be empty')}<input class="input" type="date" min=${o.today} value=${due} onInput=${(/** @type {any} */ e) => setDue(e.target.value)} /></label>
      <label class="field">${t('给孩子的话，可以不填', 'A word to the child, may be empty')}<input class="input" maxlength="300" value=${note} onInput=${(/** @type {any} */ e) => setNote(e.target.value)} /></label></div>
    <div class="foot">${none ? h(Note, { kind: 'bad' }, t('先勾要布置的课。', 'Tick a lesson first.')) : ''}${bad ? h(Note, { kind: 'bad' }, bad) : ''}<div class="row">${h(Button, { kind: 'main', disabled: busy, onClick: send }, on.length > 1 ? one(`布置 ${on.length} 项`, `Set ${on.length}`) : t('布置', 'Set'))}${h(Button, { onClick: onClose }, t('不布置', 'Cancel'))}</div></div>`);
}
