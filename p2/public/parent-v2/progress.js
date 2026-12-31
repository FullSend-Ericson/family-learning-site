// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Progress (docs/parent-v2/Progress3): by course -> units -> lessons -> questions, and by date.
   #/progress?kid=  [tab=date|tasks]  [course= [unit=|lesson=]]  [d=2026-12-22] */
import { h, html, useState, useEffect } from './view.js';
import { t, one, comma, day, hours, seconds, pct, subject, result } from './text.js';
import { getDay, getLesson } from './api.js';
import { link } from './nav.js';
import { Back, Bar, Button, Empty, Failure, Legend, LinkButton, Loading, SubjectTag, Tabs, cellName, cellState, useLoad, fit } from './ui.js';
import { CourseMap, lessonName, nowText, unitName } from './maps.js';

/** @typedef {import('./api.js').Node} Node */
/** @typedef {import('./api.js').Overview} Overview */
/** @typedef {import('./api.js').Row} Row */

/** @param {{heads:string[], cls?:string, children?:any}} p */
export const Table = ({ heads, cls = '', children }) => html`<div class="scroll" ref=${fit}><table class="t ${cls}"><thead><tr>${heads.map((x, i) => html`<th scope="col" key=${i}>${x}</th>`)}</tr></thead><tbody>${children}</tbody></table></div>`;
/** @param {{n:number, pct:number}} p */
const Rate = ({ n, pct: p }) => (n ? html`<span class="rate"><b class="strong">${p}%</b>${h(Bar, { part: p / 100 })}</span>` : html`<span class="muted">—</span>`);
/** @param {{n:number}} p */
const Waits = ({ n }) => (n ? html`<span class="small block muted">${t(`${n} 题等你批`, `${n} to mark`)}</span>` : '');

/* ---------- all courses ---------- */
/** @param {{o:Overview, kid:string, s?:string}} p */
function ByCourse({ o, kid, s }) {
  useEffect(() => { if (s) document.getElementById('sub-' + s)?.scrollIntoView({ block: 'start' }) }, [s]);
  return html`<div class="gap-small">${h(Legend, {})}</div>${o.subjects.map(x => html`<section class="gap-top" id=${'sub-' + x.s} key=${x.s}>
    <div class="row base"><h2>${subject(x.s)}</h2><span class="muted">${t(`合计 ${x.n} 题`, `${x.n} questions`)}${comma()}${t('第一次正确率', 'right the first time')} <b class="strong ink">${pct(x.pct)}</b>${comma()}${t(`完成 ${x.doneN} / ${x.of} 课`, `${x.doneN} of ${x.of} lessons finished`)}</span></div>
    ${h(Table, { cls: 'mid courses', heads: [t('课程', 'Course'), t('现在学到', 'Here now'), t('完成', 'Finished'), t('题数', 'Questions'), t('正确率', 'Right'), ''] }, x.courses.map(c => html`<tr key=${c.id}><th scope="row">${c.t}</th>
      <td>${nowText(x.s, c) || html`<span class="muted">${t('还没开始', 'Not started')}</span>`}</td><td><span class="rate"><span class="nowrap">${c.doneN} / ${c.of}</span>${h(Bar, { part: c.of ? c.doneN / c.of : 0 })}</span></td>
      <td>${c.n}${h(Waits, { n: c.wait })}</td><td><b class="strong">${pct(c.pct)}</b></td><td class="end">${h(LinkButton, { href: link('progress', kid, { course: c.id }) }, t('看单元', 'Units'))}</td></tr>`))}
    <div class="maps flat">${x.courses.map(c => h(CourseMap, { key: c.id, s: x.s, c, kid }))}</div></section>`)}`;
}

/* ---------- one course ---------- */
/** @param {{s:string, c:Node, kid:string, unit?:string}} p */
function Course({ s, c, kid, unit }) {
  const units = c.units || [], here = c.now?.unit, begun = (/** @type {Node} */ u) => u.n > 0 || u.wait > 0 || u.self > 0 || u.doneN > 0 || u.id === here || u.id === unit;
  const rest = units.filter(u => !begun(u));
  const state = (/** @type {Node} */ u) => (u.id === here ? html`<span class="now-text">${t('正在学', 'Here now')}</span>` : u.of && u.doneN === u.of ? t('已完成', 'Finished') : begun(u) ? t('做过一部分', 'Partly done') : t('没开始', 'Not started'));
  const row = (/** @type {Node} */ u) => {
    const open = u.id === unit;
    return html`<tr key=${u.id} class=${open ? 'open' : ''}><th scope="row"><a class="unit-link" aria-expanded=${String(open)} href=${link('progress', kid, { course: c.id, unit: open ? '' : u.id })}>
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 18 18" class="stroke"><path d=${open ? 'M4 7l5 5 5-5' : 'M7 4l5 5-5 5'}></path></svg>${unitName(s, u)}</a></th>
      <td class="muted">${state(u)}<span class="small block">${u.doneN} / ${u.of} ${t('课', 'lessons')}</span></td><td>${u.n}${h(Waits, { n: u.wait })}</td><td>${h(Rate, u)}</td></tr>
      ${open ? (u.lessons || []).map(l => html`<tr key=${u.id + l.id} class="lesson"><th scope="row"><a href=${link('progress', kid, { course: c.id, lesson: l.id })}>${lessonName(s, l)}</a>${l.sub ? html`<span class="small block muted">${l.sub}</span>` : ''}</th>
        <td>${l.n || !l.done ? cellName(cellState(l)) : t('学完了，没有题', 'Finished, no questions')}</td><td>${l.n}${h(Waits, { n: l.wait })}</td><td>${h(Rate, l)}</td></tr>`) : ''}`;
  };
  const heads = [t('单元', 'Unit'), t('状态', 'State'), t('题数', 'Questions'), t('第一次正确率', 'Right the first time')];
  return html`${h(Back, { href: link('progress', kid) }, t('全部课程', 'All courses'))}<h1>${c.t}</h1>
    <p class="muted">${t(`完成 ${c.doneN} / ${c.of} 课`, `${c.doneN} of ${c.of} lessons finished`)}${comma()}${t(`做过 ${c.n} 题`, `${c.n} questions`)}${comma()}${t('第一次正确率', 'right the first time')} ${pct(c.pct)}</p>
    ${rest.length < units.length ? h(Table, { cls: 'mid list-4', heads }, units.filter(begun).map(row)) : html`<p class="gap-top">${t('孩子还没有开始这门课。', 'The child has not begun this course.')}</p>`}
    ${rest.length ? html`<details class="gap-small"><summary>${t(`还没开始的 ${rest.length} 个单元`, `${rest.length} units not started`)}</summary>${h(Table, { cls: 'mid list-4', heads }, rest.map(row))}</details>` : ''}`;
}

/* ---------- questions: one lesson, or one day ---------- */
/** @type {Record<string, [string, string]>} */
const PRINTED = { PE: ['写作', 'Writing'], PO: ['口语', 'Speaking'], 'Conv.': ['会话', 'Conversation'] };
/** The number of a question as it is printed. @param {Row} r */
export function questionName(r) {
  if (r.s === 'ma') return r.ex;
  const no = r.no && PRINTED[r.no] ? t(...PRINTED[r.no]) : t(`练习 ${r.no || ''}`, `Exercise ${r.no || ''}`);
  return r.page ? t(`第 ${r.page} 页`, `Page ${r.page}`) + comma() + no : no;
}
/** One line for a question of maths or an exercise of French. first, later: its rows by item; later = the newest correction or practice.
 * @typedef {{key:string, r:Row, first:Row[], later:Record<string, Row>}} Line */
/** @param {Row[]} rows by time @returns {Line[]} */
export function lines(rows) {
  /** @type {Map<string, Line>} */
  const m = new Map();
  for (const r of rows) {
    const key = [r.s, r.book, r.ex].join('|'), x = m.get(key) || { key, r, first: [], later: {} };
    if (r.kind === 'first') x.first.push(r); else x.later[r.n || ''] = r;
    m.set(key, x);
  }
  return [...m.values()];
}
/** A result in words; several items as "right 3 of 5". @param {{l:Row[]}} p */
export function Outcome({ l }) {
  if (!l.length) return html`<span class="muted">—</span>`;
  if (l.every(r => r.res === 'wait')) return html`<span class="res-wait">${result('wait')}</span>`;
  const self = l.filter(r => r.res === 'self');
  if (self.length === l.length) { const m = self.filter(r => r.pt !== undefined); return html`<span class="muted">${t('孩子自评', 'Marked by the child')}${m.length ? ` ${Math.round(100 * m.reduce((a, r) => a + (r.pt || 0), 0) / m.length)}%` : ''}</span>` }
  const l2 = l.filter(r => r.res !== 'self' && r.res !== 'wait'), right = l2.filter(r => r.res === 'c').length;
  if (l2.length === 1) return html`<b class=${'strong res-' + l2[0].res}>${result(l2[0].res)}</b>`;
  return html`<span class=${right === l2.length ? 'res-c strong' : 'strong'}>${t('对', 'Right')} ${right} / ${l2.length}</span>`;
}
/** What the child did later: of a French exercise the first results with the corrections put in. @param {Line} x */
export function after(x) {
  const k = Object.keys(x.later);
  return !k.length ? [] : !x.first.length ? k.map(n => x.later[n]) : x.first.map(r => x.later[r.n || ''] || r);
}
/** @param {{rows:Row[], kid:string, q:Record<string, string>, today:string, byDay?:boolean, page?:string}} p */
export function Questions({ rows, kid, q, today, byDay, page = 'progress' }) {
  const [max, setMax] = useState(100), l = lines(rows);
  if (!l.length) return h(Empty, { title: t('还没有做题', 'No questions yet') }, t('孩子做过以后，每道题会列在这里。', 'Every question shows up here once the child has answered it.'));
  return html`${h(Table, { cls: 'mid list-5', heads: [t('题目', 'Question'), t('第一次', 'First'), t('订正或重练后', 'Later'), byDay ? t('科目', 'Subject') : t('日期', 'Date'), t('用时', 'Time')] }, l.slice(0, max).map(x => html`<tr key=${x.key}>
      <th scope="row"><a href=${link(page, kid, { ...q, open: x.key })}>${questionName(x.r)}</a></th><td>${h(Outcome, { l: x.first })}</td><td>${h(Outcome, { l: after(x) })}</td>
      <td>${byDay ? h(SubjectTag, { s: x.r.s }) : day(x.r.day, today)}</td><td class="muted nowrap">${seconds((x.first[0] || x.r).sec)}</td></tr>`))}
    ${l.length > max ? html`<div class="gap-small">${h(Button, { onClick: () => setMax(max + 200) }, t(`再显示一些，还有 ${l.length - max} 题`, `Show more, ${l.length - max} left`))}</div>` : ''}`;
}
/** @param {{s:string, c:Node, kid:string, id:string, today:string, ver:number}} p */
function Lesson({ s, c, kid, id, today, ver }) {
  const { o, error, reload } = useLoad(() => getLesson(kid, c.id, id), [kid, c.id, id, ver]), u = (c.units || []).find(x => (x.lessons || []).some(l => l.id === id));
  return html`${h(Back, { href: link('progress', kid, { course: c.id, unit: u ? u.id : '' }) }, u ? unitName(s, u) : c.t)}
    ${!o ? (error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})) : html`<h1>${lessonName(s, o.lesson)}</h1>
      <p class="muted">${o.lesson.n ? html`${cellName(cellState(o.lesson))}${comma()}${t(`${o.lesson.n} 题`, `${o.lesson.n} questions`)}${comma()}${t('第一次正确率', 'right the first time')} ${pct(o.lesson.pct)}` : o.lesson.done ? t('孩子已经学完这一课', 'The child has finished this lesson') : t('没开始', 'Not started')}${o.lesson.wait ? comma() + t(`${o.lesson.wait} 题等你批`, `${o.lesson.wait} to mark`) : ''}</p>
      ${h(Questions, { rows: o.rows, kid, q: { course: c.id, lesson: id }, today })}`}`;
}

/* ---------- by date ---------- */
/** @param {{o:Overview, d:import('./api.js').Day}} p */
const What = ({ o, d }) => {
  const list = d.what.map(w => { const c = o.subjects.flatMap(s => s.courses).find(c => c.id === w.course); return c ? `${c.t}${one('：', ': ')}${unitName(w.s, { id: w.unit, t: w.t })}` : subject(w.s) + t('，你组的练习', ', a set you made') });
  return list.length ? list.map(x => html`<span class="block" key=${x}>${x}</span>`) : html`<span class="muted">${t('看了课，没有做题', 'Studied, no questions')}</span>`;
};
/** Days of study one after the other, up to today or yesterday. @param {string[]} days newest first @param {string} today */
export function inRow(days, today) {
  const back = (/** @type {string} */ d) => new Date(Date.parse(d + 'T12:00:00Z') - 864e5).toISOString().slice(0, 10), on = new Set(days);
  let d = on.has(today) ? today : back(today), n = 0;
  for (; on.has(d); d = back(d)) n++;
  return n;
}
/** @param {{o:Overview, kid:string}} p */
function ByDate({ o, kid }) {
  const [max, setMax] = useState(30), l = o.days.filter(d => d.what.length || o.subjects.some(s => (d.sec[s.s] || 0) >= 60)), most = Math.max(1, ...l.map(d => d.n));
  if (!l.length) return h(Empty, { title: t('还没有记录', 'Nothing yet') }, t('孩子学过以后，每天做了什么会列在这里。', 'What the child did each day will be listed here.'));
  const time = (/** @type {import('./api.js').Day} */ d) => o.subjects.reduce((a, s) => a + (d.sec[s.s] || 0), 0);
  const run = inRow(l.map(d => d.d), o.today);
  return html`${run > 1 ? html`<p class="muted gap-small">${t(`连续学习 ${run} 天`, `${run} days in a row`)}</p>` : ''}${h(Table, { cls: 'mid dates', heads: [t('日期', 'Date'), t('做了什么', 'What'), t('新做的题', 'New questions'), t('第一次做对', 'Right the first time'), t('学习时间', 'Study time')] }, l.slice(0, max).map(d => html`<tr key=${d.d}>
      <th scope="row">${d.what.length ? html`<a href=${link('progress', kid, { tab: 'date', d: d.d })}>${day(d.d, o.today)}</a>` : day(d.d, o.today)}</th><td>${h(What, { o, d })}</td>
      <td><span class="rate"><span>${d.n}</span>${d.n ? h(Bar, { part: d.n / most }) : ''}</span>${h(Waits, { n: d.wait })}</td><td>${pct(d.pct)}</td><td class="nowrap">${time(d) >= 60 ? hours(time(d)) : ''}</td></tr>`))}
    ${l.length > max ? html`<div class="gap-small">${h(Button, { onClick: () => setMax(max + 60) }, t('显示更早的', 'Show earlier days'))}</div>` : ''}`;
}
/** @param {{o:Overview, kid:string, d:string, ver:number}} p */
function OneDay({ o, kid, d, ver }) {
  const { o: days, error, reload } = useLoad(() => getDay(kid, d), [kid, d, ver]), x = o.days.find(z => z.d === d);
  return html`${h(Back, { href: link('progress', kid, { tab: 'date' }) }, t('全部日期', 'All dates'))}<h1>${day(d, o.today)}</h1>${x ? html`<p class="muted">${h(What, { o, d: x })}</p>` : ''}
    ${!days ? (error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})) : h(Questions, { rows: days.days[0]?.rows || [], kid, q: { tab: 'date', d }, today: o.today, byDay: true })}`;
}

/** @param {import('./app.js').PageProps} p */
export function ProgressPage({ kid, q, overview, reload, ver }) {
  const { o, error } = overview, card = (/** @type {any} */ x) => html`<div class="card fill">${x}</div>`;
  if (!o) return card(error ? h(Failure, { error, onRetry: reload }) : h(Loading, {}));
  const s = o.subjects.find(x => x.courses.some(c => c.id === q.course)), c = s?.courses.find(x => x.id === q.course);
  if (s && c) return card(q.lesson ? h(Lesson, { key: q.lesson, s: s.s, c, kid: kid.id, id: q.lesson, today: o.today, ver }) : h(Course, { s: s.s, c, kid: kid.id, unit: q.unit }));
  if (q.d) return card(h(OneDay, { key: q.d, o, kid: kid.id, d: q.d, ver }));
  const tab = q.tab === 'date' ? 'date' : 'course';
  return card(html`<h1>${t('学习进度', 'Progress')}</h1>${h(Tabs, { label: t('查看方式', 'Show'), value: tab, onPick: v => { location.hash = link('progress', kid.id, { tab: v === 'course' ? '' : v }) }, list: [['course', t('按课程', 'By course')], ['date', t('按日期', 'By date')]] })}
    ${tab === 'date' ? h(ByDate, { o, kid: kid.id }) : h(ByCourse, { o, kid: kid.id, s: q.s })}`);
}
