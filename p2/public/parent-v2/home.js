// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The home page (Option A cockpit, 12-28): one summary block per subject with top-level domain mastery bars, what waits for the parent, the last seven days, what goes wrong again. */
import { h, html } from './view.js';
import { t, one, comma, name, subject, pct, hours } from './text.js';
import { link } from './nav.js';
import { Bar, Ring, LinkButton, SubjectTag, Loading, Failure, Note, Button } from './ui.js';
import { nowText, pointName } from './maps.js';
import { inRow } from './progress.js';

/** @typedef {import('./api.js').Overview} Overview */

/** @param {{x:import('./api.js').Subject, kid:string}} p */
const SubjectBlock = ({ x, kid }) => html`<section class="subject"><a class="subject-side" href=${link('progress', kid, { s: x.s })}>
    <span class="row between top"><span class="subject-name">${subject(x.s)}</span>${h(Ring, { done: x.doneN, of: x.of })}</span>
    <span><b class="big">${pct(x.pct)}</b><span class="block">${x.n ? t('第一次做对', 'right the first time') : t('还没有做题', 'no questions yet')}</span>
      ${x.courses.filter(c => c.now).map(c => html`<span class="block" key=${c.id}>${nowText(x.s, c)}</span>`)}</span></a>
  <div class="domains">${x.domains.length ? x.domains.map(d => html`<a key=${d.id} class="dom-row" href=${link('points', kid, { s: x.s })}>
      <span class="dom-name" data-two>${name(d.zh, d.en)}</span>${h(Bar, { part: d.pct / 100 })}
      <span class="dom-meta"><b class="strong">${pct(d.pct)}</b><span class="small muted">${one(`${d.n} 题`, `${d.n} q`)}</span></span></a>`)
    : html`<p class="muted">${t('还没有做过带知识点的题。', 'No tagged questions yet.')}</p>`}
    <div class="dom-links">${h(LinkButton, { href: link('points', kid, { s: x.s }) }, t('看知识点分析', 'Knowledge points'))}${h(LinkButton, { href: link('progress', kid, { s: x.s }) }, t('看教材进度', 'Course progress'))}</div></div></section>`;

/** The last seven days, today included. @param {Overview} o */
export function week(o) {
  const d = new Date(o.today + 'T00:00:00Z'); d.setUTCDate(d.getUTCDate() - 6);
  const from = d.toISOString().slice(0, 10), l = o.days.filter(x => x.d >= from && x.d <= o.today);
  const n = l.reduce((a, x) => a + x.n, 0), score = l.reduce((a, x) => a + x.score, 0);
  return { days: l, n, pct: n ? Math.round(100 * score / n) : -1, sec: l.reduce((a, x) => a + o.subjects.reduce((b, s) => b + (x.sec[s.s] || 0), 0), 0) };
}
/** @param {{o:Overview, kid:string}} p */
function Waiting({ o, kid }) {
  const w = week(o), parts = o.subjects.filter(x => x.wait).map(x => one(`${subject(x.s)} ${x.wait} 题`, `${subject(x.s)}: ${x.wait}`)).join(comma());
  const streak = inRow(o.days.filter(d => d.n > 0 || d.what.length > 0).map(d => d.d), o.today);
  return html`<section class="dark"><div><h2>${o.wait ? t(`${o.wait} 题等你批`, `${o.wait} to mark`) : t('都批完了', 'Nothing to mark')}</h2>
      <p>${o.wait ? parts : t('孩子交了新的手写题，会出现在这里。', 'New handwritten answers will show up here.')}</p></div>
    <div class="stack"><p class="week">${w.n ? html`${t('这七天', 'Last 7 days:')} <b>${w.n}</b> ${t('题，做对', 'questions, right:')} <b>${w.pct}%</b>` : t('这七天没有做新题', 'No new questions in the last 7 days')}
        ${w.sec >= 60 ? html`<span class="block">${t('学习', 'Study time')} ${hours(w.sec)}</span>` : ''}${streak > 1 ? html`<span class="block">${t(`连续打卡 ${streak} 天`, `${streak}-day streak`)}</span>` : ''}</p>
      ${o.wait ? h(LinkButton, { kind: 'light', href: link('grade', kid) }, t('去批改', 'Mark now')) : ''}</div></section>`;
}

/** @param {{p:import('./api.js').Point, kid:string}} p */
function AgainRow({ p, kid }) {
  const ma = p.s === 'ma', no = p.no || '';
  const under = [ma && no ? t(`第 ${no.split('.')[0]} 章`, `Chapter ${no.split('.')[0]}`) + (no.includes('.') ? comma() + no : '') : '', p.better ? t('最近好转了', 'better lately') : ''].filter(Boolean).join(comma());
  return html`<a class="again-row" href=${link('errors', kid, { s: p.s || '', tag: p.tag })}>${h(SubjectTag, { s: p.s || '' })}
    <span class="grow"><b>${pointName(p)}</b>${under ? html`<span class="block small muted">${under}</span>` : ''}</span>
    <span class="muted nowrap">${one(`${p.againN} 题错 ${p.againWrong}`, `${p.againWrong} of ${p.againN} wrong`)}</span><span class="again-pct">${Math.round(100 * p.againWrong / p.againN)}%</span></a>`;
}
/** @param {{o:Overview, kid:string}} p */
const Again = ({ o, kid }) => html`<section class="again-box"><div class="row between"><h2>${t('反复错的知识点', 'Wrong again and again')}</h2><a class="all" href=${link('errors', kid)}>${t('查看全部', 'See all')}</a></div>
  ${o.again.length ? html`<p class="small muted">${t('第一次做错以后，又做的题里错了多少', 'After the first mistake: how many of the next questions were wrong')}</p>${o.again.map(p => h(AgainRow, { key: p.tag, p, kid }))}`
    : html`<p class="muted">${t('现在没有。一个知识点错过以后，再做满 5 题还有错的，会出现在这里。', 'None now. A point shows up here when there are mistakes in 5 or more questions after the first one.')}</p>`}</section>`;

/** @param {import('./app.js').PageProps} p */
export function HomePage({ kid, overview, reload }) {
  const { o, error } = overview;
  if (!o) return html`<div class="card">${error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})}</div>`;
  return html`<div class="row between home-head"><h1>${t(`${kid.name} 的学习概览`, `${kid.name}: overview`)}</h1></div>
    ${error ? h(Note, { kind: 'bad' }, t('没有更新，下面是刚才的数字。', 'Not updated: these are the numbers from before.'), h(Button, { kind: 'text', onClick: reload }, t('重试', 'Try again'))) : ''}
    ${o.damaged ? h(Note, { kind: 'bad' }, t(`有 ${o.damaged} 份记录读不出来，没有算进去。`, `${o.damaged} records could not be read and are not counted.`)) : ''}
    ${o.subjects.map(x => h(SubjectBlock, { key: x.s, x, kid: kid.id }))}
    <div class="home-foot">${h(Waiting, { o, kid: kid.id })}${h(Again, { o, kid: kid.id })}</div>`;
}
