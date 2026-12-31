// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Knowledge points at one glance: a tile for every point the child has worked on, coloured by the first answers. The numbers are those of the page of mistakes
   (the same answer of the server), so the two can never differ. A tile opens the point there: its mistakes, week by week, practice. */
import { h, html, useEffect } from './view.js';
import { t, one } from './text.js';
import { getErrors } from './api.js';
import { Empty, Failure, Loading, Tabs, useLoad } from './ui.js';
import { FRENCH } from './errors.js';
import { Name, pointParts } from './names.js';
import { link } from './nav.js';

/** @typedef {import('./api.js').Point} Point */
/** @typedef {'low'|'mid'|'high'|'few'} Level the four colours of a card (--pv-tile-* in css/tokens.css) */
/** WEAK: so many at the top, and only when there are more cards than that (else the same cards twice). SURE: questions before a card gets a share and a colour; with fewer one mistake
 * moves it by more than 20 points. The map of the home page keeps its own five colours and its limit of three (owner). */
const WEAK = 6, LOW = 50, HIGH = 80, SURE = 5;
const sure = (/** @type {Point} */ p) => p.n >= SURE;
/** few = too few questions to judge. @param {Point} p @returns {Level} */
export const level = p => (!sure(p) ? 'few' : p.pct < LOW ? 'low' : p.pct < HIGH ? 'mid' : 'high');
/** The share is not the one of the two numbers beside it: a question that has the point only as a secondary one counts less (settings). @param {Point} p */
const weighed = p => sure(p) && Math.abs(100 * (p.n - p.wrong) / p.n - p.pct) > .501;
/** By the number of the book, then by name. @param {Point} a @param {Point} b */
const inBook = (a, b) => (a.no || '').localeCompare(b.no || '', 'en', { numeric: true }) || a.tag.localeCompare(b.tag, 'en', { numeric: true });

/** Points with a number: as in the book. Without: the lowest first, those with too few questions last. @param {Point} a @param {Point} b */
const inOrder = (a, b) => (a.no && b.no ? inBook(a, b) : a.no || b.no ? (a.no ? -1 : 1) : +sure(b) - +sure(a) || (sure(a) ? a.pct - b.pct : 0) || b.n - a.n || inBook(a, b));
const wrongOf = (/** @type {Point} */ p) => one(`错 ${p.wrong} / ${p.n}`, `${p.wrong} / ${p.n} wrong`);

/** @param {import('./app.js').PageProps} p */
export function PointsPage({ kid, q, overview, ver }) {
  const has = (overview.o?.subjects || []).filter(x => x.n).map(x => x.s), s = q.s === 'fr' || q.s === 'ma' ? q.s : has.includes('ma') || !has.length ? 'ma' : 'fr';
  const { o, error, reload } = useLoad(() => getErrors(kid.id, s), [kid.id, s, ver]), open = (/** @type {Point} */ p) => link('errors', kid.id, { s, tag: p.tag, from: 'points' }), at = q.at || '';
  useEffect(() => { if (o && at) document.querySelector('.tile[aria-current]')?.scrollIntoView({ block: 'nearest' }) }, [!!o, at]);
  const tiles = (/** @type {Point[]} */ list) => html`<div class="tiles gap-small">${list.map(p => h(Tile, { key: p.tag, p, href: open(p), picked: p.tag === at }))}</div>`;
  const top = html`<h1>${h(Name, { zh: '知识点分析', sub: 'Knowledge points' })}</h1><p class="muted gap-small">${one('只算第一次做的结果，重练不改变这里的数字。点一格看错题、安排重练。', 'The first answers only; practice does not change these numbers. Open a tile for the mistakes and practice.')}</p>
    ${h(Tabs, { label: t('科目', 'Subject'), value: s, onPick: v => { location.hash = link('points', kid.id, { s: v }) }, list: [['ma', h(Name, { zh: '数学', sub: 'Maths' })], ['fr', h(Name, { zh: '法语', sub: 'French' })]] })}`;
  if (!o) return html`<div class="card fill names">${top}${error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})}</div>`;
  const l = o.points.filter(p => p.n > 0), heads = new Set(l.filter(p => p.group !== p.tag).map(p => p.group)), cards = l.filter(p => !heads.has(p.tag)).length, weak = cards <= WEAK ? [] : l.filter(p => sure(p) && p.pct < HIGH && !heads.has(p.tag) && p.group !== p.tag).sort((a, b) => a.pct - b.pct || b.n - a.n).slice(0, WEAK).sort(inOrder), units = (overview.o?.subjects || []).find(x => x.s === s)?.courses.flatMap(c => c.units || []) || [];
  const alone = l.filter(p => p.group === p.tag && !heads.has(p.tag)).sort(inOrder);      // a field without points of its own
  const groups = [...heads].map(id => {
    const own = l.find(p => p.tag === id), known = o.groups.find(g => g.id === id) || own, same = s === 'ma' ? units.filter(u => id.replace(/^m\.[^-]+-/, '') === String(u.id)) : [], unit = same.length === 1 ? same[0] : undefined;   // m.<book>-6 = chapter 6
    return { id, own, name: groupParts(s, id, known, unit), list: l.filter(p => p.group === id && p.tag !== id).sort(inOrder) };
  }).sort((a, b) => a.id.localeCompare(b.id, 'en', { numeric: true }));
  if (!l.length) return html`<div class="card fill names">${top}${h(Empty, { title: t('还没有做过题', 'No questions yet') }, t(`${kid.name} 做题以后，每个知识点会在这里占一格。`, `Every point ${kid.name} works on gets a tile here.`))}</div>`;
  return html`<div class="card fill names">${top}
    <div class="legend tile-key gap-top">${KEY.map(([c, zh, en]) => html`<span key=${c}><i class=${'tile-' + c}></i>${one(zh, en)}</span>`)}</div>
    ${l.some(weighed) ? html`<p class="muted gap-small" data-note="weight">${one('带 * 的：有些题只是附带考到这个知识点，每题只算一部分（一般算半题），所以正确率和“错几题 / 共几题”直接算出来的不同。', 'With *: some questions have the point only as a secondary one and count in part (usually half), so the share differs from the plain numbers.')} <a class="tap" href=${link('settings', kid.id, { k: 'rules' })}>${one('看设置', 'Settings')}</a></p>` : ''}
    ${weak.length ? html`<h2 class="gap-top">${h(Name, { zh: '最需要加强', sub: 'Weakest points' })}</h2>${tiles(weak)}` : ''}
    ${groups.map(g => html`<section key=${g.id} data-group=${g.id}><div class="row between gap-top top"><h2>${h(Name, g.name)}</h2>${g.own && g.own.n ? html`<a class="tap" href=${open(g.own)}>${one('整体', 'All of it')} ${sure(g.own) ? html`${g.own.pct}%${weighed(g.own) ? '*' : ''}\u3000${wrongOf(g.own)}` : one(`做过 ${g.own.n} 题`, `${g.own.n} done`)}</a>` : ''}</div>
      ${tiles(g.list)}</section>`)}
    ${alone.length ? html`<section data-group="other"><h2 class="gap-top">${h(Name, { zh: '其他知识', sub: 'Other' })}</h2>${tiles(alone)}</section>` : ''}</div>`;
}
/** What the colours mean. @type {[Level, string, string][]} */
const KEY = [['low', '低于 50%', 'below 50%'], ['mid', '50%–79%', '50–79%'], ['high', '80% 以上', '80% or more'], ['few', '题数太少（不到 5 题）', 'too few questions (under 5)']];
/** The heading of a field or a chapter. @param {string} s @param {string} id @param {any} g @param {any} unit @returns {import('./names.js').NameParts} */
function groupParts(s, id, g, unit) {
  if (s === 'fr') return { zh: (FRENCH[id] || [id])[0], sub: (FRENCH[id] || [id, id])[1] };
  const no = g ? g.no : unit?.id;
  return { no: no ? [`第 ${no} 章`, `Chapter ${no}`] : '', zh: g?.zh, sub: g?.en || unit?.t || id };
}
/** @param {{p:Point, href:string, picked:boolean}} p picked = opened last, on the way back from it */
function Tile({ p, href, picked }) {
  const c = level(p);
  return html`<a class=${'tile tile-' + c} href=${href} data-tag=${p.tag} aria-current=${picked ? 'true' : undefined}>${h(Name, pointParts(p))}<span class="tile-n">${c === 'few' ? html`<small>${one(`做过 ${p.n} 题`, `${p.n} done`)}</small>` : html`<b>${p.pct}%${weighed(p) ? '*' : ''}</b><small>${wrongOf(p)}</small>`}</span></a>`;
}
