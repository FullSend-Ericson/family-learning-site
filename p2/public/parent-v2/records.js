// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* What the child did: every question on a line, or every piece of work on a line that opens. The rows are those of the statistics (by date), so they agree with progress and mistakes. */
import { h, html, useState } from './view.js';
import { t, one, comma, day, seconds, subject } from './text.js';
import { getRange } from './api.js';
import { Button, Empty, Failure, Loading, SubjectTag, Tabs, useLoad } from './ui.js';
import { Outcome, Table, after, lines, questionName } from './progress.js';
import { link } from './nav.js';

/** @typedef {import('./progress.js').Line} Line */
/** @typedef {import('./api.js').Overview} Overview */
const PAGE = 100;
/** @param {string} d @param {number} n */
const back = (d, n) => new Date(Date.parse(d + 'T12:00:00Z') - n * 864e5).toISOString().slice(0, 10);
/** The chapter of a set of maths: 2.4, R2 and C2 are chapter 2. @param {string} set */
const chapter = set => (/^[A-Z]?(\d+)/.exec(set) || [])[1] || '';
/** wait, w (something wrong), c (all right), '' (the child marked it itself, or nothing was marked). @param {Line} x */
export const state = x => { const l = x.first.map(r => r.res); return l.includes('wait') ? 'wait' : l.some(r => r === 'w' || r === 'p') ? 'w' : l.length && l.every(r => r === 'c') ? 'c' : '' };
/** One piece of work: a set of maths, or a page of French, on one day. @param {Line[]} l @returns {{key:string, r:import('./api.js').Row, list:Line[]}[]} */
export function works(l) {
  /** @type {Map<string, {key:string, r:import('./api.js').Row, list:Line[]}>} */
  const m = new Map();
  for (const x of l) { const key = [x.r.day, x.r.s, x.r.book, x.r.s === 'ma' ? x.r.set : x.r.page || x.r.ex].join('|'), w = m.get(key) || { key, r: x.r, list: [] }; w.list.push(x); m.set(key, w) }
  return [...m.values()];
}

/** @param {import('./app.js').PageProps} p */
export function RecordsPage({ kid, q, overview, reload: again, ver }) {
  const { o } = overview, days = ['7', '30', 'all'].includes(q.d) ? q.d : '30', from = o ? (days === 'all' ? '2000-01-01' : back(o.today, +days - 1)) : '', [max, setMax] = useState(PAGE);
  const { o: r, error, reload } = useLoad(async () => (from && o ? getRange(kid.id, from, o.today) : null), [kid.id, from, ver]);
  const go = (/** @type {Record<string, string>} */ x) => { setMax(PAGE); location.hash = link('records', kid.id, { ...q, ...x }) }, card = (/** @type {any} */ x) => html`<div class="card fill"><h1>${t('做题记录', 'Records')}</h1>${x}</div>`;
  if (!o) return card(overview.error ? h(Failure, { error: overview.error, onRetry: again }) : h(Loading, {}));
  const box = (/** @type {string} */ label, /** @type {string} */ k, /** @type {string} */ value, /** @type {[string, string][]} */ list) => html`<label class="field">${label}<select class="input" data-k=${k} value=${value} onChange=${(/** @type {any} */ e) => go({ [k]: e.target.value, ...(k === 's' ? { c: '' } : {}) })}>${list.map(([v, x]) => html`<option key=${v} value=${v}>${x}</option>`)}</select></label>`;
  const all = r ? lines(r.days.flatMap(d => d.rows || []).sort((a, b) => a.at.localeCompare(b.at))).reverse() : [], sub = o.subjects.find(x => x.s === q.s), course = (/** @type {string} */ b) => o.subjects.flatMap(x => x.courses).find(c => c.id === b)?.t || '';
  const places = /** @type {[string, string][]} */ (q.s === 'ma' ? (sub?.courses || []).flatMap(c => (c.units || []).map(u => [u.id, t(`第 ${u.id} 章`, `Chapter ${u.id}`) + ' ' + u.t])) : q.s === 'fr' ? [...new Set(all.filter(x => x.r.s === 'fr').map(x => x.r.book))].map(b => [b, course(b) || b]) : []);
  const list = all.filter(x => (!q.s || x.r.s === q.s) && (!q.c || (x.r.s === 'ma' ? chapter(x.r.set || '') : x.r.book) === q.c) && (!q.st || state(x) === q.st)), work = q.v === 'work', W = work ? works(list) : [];
  const row = (/** @type {Line} */ x, /** @type {boolean} */ short) => html`<tr key=${x.key}><th scope="row"><a href=${link('records', kid.id, { ...q, open: x.key })}>${questionName(x.r)}</a></th><td>${h(Outcome, { l: x.first })}</td><td>${h(Outcome, { l: after(x) })}</td>${short ? '' : html`<td>${h(SubjectTag, { s: x.r.s })}</td><td>${day(x.r.day, o.today)}</td>`}<td class="muted nowrap">${seconds((x.first[0] || x.r).sec)}</td></tr>`;
  const name = (/** @type {import('./api.js').Row} */ z) => (z.s === 'ma' ? t(`练习 ${z.set}`, `Exercises ${z.set}`) : [course(z.book), z.page ? t(`第 ${z.page} 页`, `Page ${z.page}`) : ''].filter(Boolean).join(comma()));
  return card(html`${h(Tabs, { label: t('查看方式', 'Show'), value: work ? 'work' : '', onPick: v => go({ v }), list: [['', t('每道题', 'Every question')], ['work', t('每次练习', 'Every piece of work')]] })}
    <div class="filters gap-top">${box(t('科目', 'Subject'), 's', q.s || '', [['', one('全部', 'All')], ['ma', one('数学', 'Maths')], ['fr', one('法语', 'French')]])}${places.length ? box(q.s === 'ma' ? t('章节', 'Chapter') : t('课程', 'Course'), 'c', q.c || '', [['', one('全部', 'All')], ...places]) : ''}
      ${box(t('时间', 'Time'), 'd', days, [['7', one('最近 7 天', 'Last 7 days')], ['30', one('最近 30 天', 'Last 30 days')], ['all', one('全部', 'All')]])}${box(t('结果', 'Result'), 'st', q.st || '', [['', one('全部', 'All')], ['w', one('有错', 'With mistakes')], ['wait', one('未批改', 'To mark')], ['c', one('全对', 'All right')]])}</div>
    ${!r ? (error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})) : !list.length ? h(Empty, { title: t('没有符合条件的记录', 'No records match') }, t('换一个时间或结果再看。', 'Try another time or result.'))
      : work ? html`<div class="works gap-top">${W.slice(0, max).map(w => { const n = w.list.length, ok = w.list.filter(x => state(x) === 'c').length, wait = w.list.filter(x => state(x) === 'wait').length; return html`<details key=${w.key}><summary><span class="grow"><b class="strong">${name(w.r)}</b> <span class="muted">${subject(w.r.s)}${comma()}${day(w.r.day, o.today)}</span></span>${wait ? html`<span class="res-wait">${t(`${wait} 题未批`, `${wait} to mark`)}</span>` : ''}<span>${t(`全对 ${ok} / ${n}`, `${ok} of ${n} all right`)}</span></summary>
          ${h(Table, { cls: 'mid list-4', heads: [t('题目', 'Question'), t('第一次', 'First'), t('订正或重练后', 'Later'), t('用时', 'Time')] }, w.list.map(x => row(x, true)))}</details>` })}</div>`
        : html`<p class="muted gap-top">${t(`${list.length} 条`, `${list.length} lines`)}</p>${h(Table, { cls: 'mid list-6', heads: [t('题目', 'Question'), t('第一次', 'First'), t('订正或重练后', 'Later'), t('科目', 'Subject'), t('日期', 'Date'), t('用时', 'Time')] }, list.slice(0, max).map(x => row(x, false)))}`}
    ${(work ? W.length : list.length) > max ? html`<div class="gap-small">${h(Button, { onClick: () => setMax(max + PAGE) }, t('显示更多', 'Show more'))}</div>` : ''}`);
}
