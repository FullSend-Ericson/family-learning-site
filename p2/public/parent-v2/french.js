// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* An exercise of French for the parent pages: its text from the book, the answers and the key from the server. */
import { h, html } from './view.js';
import { t } from './text.js';
import { getFrench, getText } from './api.js';

/** @typedef {import('./question.js').Place} Place */
/** @type {Record<string, Promise<Record<string, any>>>} */
const books = {};
/** The exercises of a book; book.js is a script, the part before the tags is JSON. @param {string} id */
const book = id => {
  if (!books[id]) {
    books[id] = getText(`books/${id}/book.js`).then(s => {
      const end = s.indexOf(';\nwindow.BOOK.tags=');
      return Object.fromEntries(JSON.parse(s.slice(s.indexOf('=') + 1, end < 0 ? s.lastIndexOf(';') : end)).flatMap((/** @type {any} */ u) => u.ex.map((/** @type {any} */ x) => [x.id, x])));
    });
    books[id].catch(() => { delete books[id] });
  }
  return books[id];
};
/** Text of the book: **bold**, new lines, and {{3}} for a gap. @param {string} s */
const fmt = s => String(s || '').split(/(\*\*[\s\S]+?\*\*|\{\{\d+\}\}|\n)/).map(p => {
  const gap = /^\{\{(\d+)\}\}$/.exec(p);
  return gap ? html`<span class="gap-no">${gap[1]}</span>` : p === '\n' ? html`<br />` : p.startsWith('**') && p.length > 4 ? html`<b>${p.slice(2, -2)}</b>` : p;
});
/** @param {any} v */
const optText = v => (typeof v === 'string' ? v : (v && v.text) || '');

/** What stands above the items. @param {any} x @param {string} name of the book */
const top = (x, name) => html`<p><b class="strong">${fmt(x.inst)}</b></p>${x.example ? html`<p class="muted">${fmt(x.example)}</p>` : ''}
  ${x.passage || (x.docs || []).length ? html`<details><summary>${t('课文', 'Text')}</summary>${x.passage ? html`<p>${fmt(x.passage)}</p>` : ''}${(x.docs || []).map((/** @type {string} */ d) => html`<img class="figure" key=${d} src=${`books/${name}/${d}`} alt=${t('书上的这一页', 'This page of the book')} loading="lazy" />`)}</details>` : ''}
  ${x.bank ? html`<p class="muted">${Object.entries(x.bank).map(([k, v]) => (/^\d+$/.test(k) ? optText(v) : `${k}. ${optText(v)}`)).join('　')}</p>` : ''}`;
/** One item: its text, picture and choices. @param {any} i @param {string} name */
const item = (i, name) => html`<p><span class="item-no">${i.n}</span>${fmt(i.text)}${i.img ? html`<img class="figure" src=${`books/${name}/${i.img}`} alt="" />` : ''}
    ${i.opts ? html`<span class="block muted">${Object.entries(i.opts).map(([k, v]) => `${k}. ${optText(v)}`).join('　')}</span>` : ''}</p>`;
/** @param {{x:any, name:string}} p */
const Text = ({ x, name }) => html`<div lang="fr">${top(x, name)}${(x.items || []).map((/** @type {any} */ i) => html`<div key=${i.n}>${item(i, name)}</div>`)}</div>`;

/** The exercise with one item only, for a list. @param {any} x @param {string} n */
const only = (x, n) => ({ ...x, items: (x.items || []).filter((/** @type {any} */ i) => String(i.n) === n) });
/** Only the text of one item. @param {string} name of the book @param {string} id @param {string} n */
export async function frenchText(name, id, n) {
  const x = (await book(name))[id];
  return x ? h(Text, { x: only(x, n), name }) : '';
}
/** The whole exercise, as the site shows it. @param {string} name of the book @param {string} id */
export async function frenchWhole(name, id) {
  const x = (await book(name))[id];
  return x ? h(Text, { x, name }) : '';
}
/** One time the exercise was done. which: 'first' = the one that counts, 'now' = the present one, 'next' = the present one with the check that waits for the parent. */
/** @param {string} kid @param {string} id @param {string} name of the book @param {'first'|'now'|'next'} which @param {string} [n] only this item */
export async function loadFrench(kid, id, name, which, n) {
  const [b, d] = await Promise.all([book(name), getFrench(kid, name, id)]), old = d.first.rounds?.length ? d.first : null, again = !!old;
  const run = which === 'first' && old ? old : d.now, all = d.now.content || b[id] || { items: [] }, x = n ? only(all, n) : all, info = d.now.ans?.info || {}, key = d.now.ans?.key || [], draft = run.draft || {}, self = run.self || {};
  const R = which === 'next' && d.now.next ? [...(run.rounds || []), d.now.next] : run.rounds || [], one = R[0], two = R.length > 1 ? R[R.length - 1] : null;
  /** @param {any} it @param {string} v */
  const show = (it, v) => { if (it.tap) return (v || '').split(/ ?#\d+ /).filter(Boolean).join(' · '); const o = it.opts || x.bank || x.choices; return v && o && o[v] ? `${v}. ${optText(o[v])}`.trim() : v || '' };
  const mark = (/** @type {number|undefined} */ v) => /** @type {''|'c'|'p'|'w'} */ (v === 1 ? 'c' : v === 0.5 ? 'p' : v === 0 ? 'w' : '');
  /** @type {Place[]} */
  const places = [];
  for (const it of x.items || []) {
    const slots = (it.slots || []).filter((/** @type {number} */ s) => one?.res?.[s]);
    slots.forEach((/** @type {number} */ s, /** @type {number} */ i) => {
      const r = one.res[s], later = two?.res?.[s], good = (/** @type {any} */ z) => z.m >= z.max;
      places.push({ id: String(s), item: String(it.n), label: `${it.n}${slots.length > 1 ? ` (${i + 1})` : ''}`, his: show(it, one.answers?.[s]), fix: !good(r) && later ? show(it, two.answers?.[s]) : '', fixRes: later && !good(r) ? (good(later) ? 'c' : 'w') : undefined,
        key: (key[s - 1] || []).slice(0, 3).map((/** @type {string} */ k) => (k === '' ? t('（空着）', '(empty)') : show(it, k))).join(' / '), res: good(r) ? 'c' : r.m > 0 ? 'p' : 'w', byParent: !!(later || r).mach && good(later || r) });
    });
    if (!slots.length && (it.mark === 'self' || info.items?.[it.n]?.mark === 'self')) {
      const his = (it.slots?.length ? it.slots : [it.n]).map((/** @type {any} */ s) => show(it, draft[s])).filter(Boolean).join('\n');
      places.push({ id: 'i' + it.n, item: String(it.n), label: String(it.n), his, key: info.items?.[it.n]?.model || '', res: mark(self[it.n]), self: true });
    }
    // the reason for a choice: the choice is marked by the program, the reason is an answer in own words
    if (it.justify) places.push({ id: 'j' + it.n, item: String(it.n), label: t(`${it.n} 理由`, `${it.n} reason`), his: draft['j' + it.n] || '', key: info.items?.[it.n]?.model || '', res: mark(self['j' + it.n]), self: true });
  }
  if (info.table && !n) info.table.forEach((/** @type {string[]} */ w, /** @type {number} */ i) => {
    places.push({ id: 't' + i, label: String(i + 1), his: Object.keys(draft).filter(k => k.startsWith(`t${i}.`)).sort((y, z) => Number(y.split('.')[1]) - Number(z.split('.')[1])).map(k => draft[k]).join(' / '), key: w.join(' / '), res: mark(self['t' + i]), self: true });
  });
  const begun = R.length > 0 || run.state === 'closed' || !!run.ready;
  return {
    v: /** @type {number} */ (d.now.v || 0), auto: !!d.now.next, again, nowBegun: (d.now.rounds || []).length > 0 || d.now.state === 'closed' || !!d.now.ready, editable: run === d.now && begun, places,
    whole: draft.x || '', wholeRes: mark(self.x), text: h(Text, { x, name }),
    head: html`<div lang="fr">${top(x, name)}</div>`, items: (x.items || []).map((/** @type {any} */ i) => ({ n: String(i.n), text: html`<div lang="fr">${item(i, name)}</div>` })), opens: /** @type {?import('./api.js').Opens} */ (run === d.now ? d.now.opens || null : null), work: draft.x ? html`<p class="written" lang="fr">${draft.x}</p>` : null, key: draft.x ? info.model || '' : '',
    desk: (info.desk || []).filter((/** @type {string} */ s) => !info.checked || !/^AI 参考答案/.test(s)), note: run.comment || {}, essay: /** @type {import('./api.js').Essay|undefined} */ (d.now.essay),
  };
}
