// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The learning map of a course and the names of its units: the home page and the page of progress. */
import { h, html } from './view.js';
import { t, one, comma, name, named } from './text.js';
import { link } from './nav.js';
import { MapCell, cellState } from './ui.js';

/** @typedef {import('./api.js').Node} Node */
/** @typedef {{no:string, name:string, unit:string, now:boolean, lessons:Node[]}} Column one column of the map */

/** @param {string} s @param {{id:string, t:string}} u */
export const unitName = (s, u) => (s === 'ma' ? one(`第 ${u.id} 章`, `Chapter ${u.id}`) + ' ' + u.t : u.t || name('入门', 'First steps'));
/** @param {string} s @param {Node} l */
export const lessonName = (s, l) => (s === 'ma' && !l.t.includes(l.id) ? l.id + ' ' + l.t : l.t);
/** The number of a unit: chapter 2, "Unité 3 : …", "1. Dossier 1"; '' for the rest (annexes, first steps). @param {string} s @param {Node} u */
const unitNo = (s, u) => (s === 'ma' ? u.id : (/(?:Dossier|Unité)\s*(\d+)/.exec(u.t) || [])[1] || '');
/** Textbook and workbook have the same Dossier twice: it is one column. @param {string} s @param {Node} c @returns {Column[]} */
export function columns(s, c) {
  /** @type {Column[]} */
  const o = [];
  for (const u of c.units || []) {
    const no = unitNo(s, u), now = !!c.now && c.now.unit === u.id, same = no && o.find(x => x.no === no);
    if (same) { same.lessons.push(...(u.lessons || [])); same.now = same.now || now }
    else o.push({ no, unit: u.id, now, name: unitName(s, u), lessons: [...(u.lessons || [])] });
  }
  return o;
}
/** Where the child is, in words. @param {string} s @param {Node} c */
export function nowText(s, c) {
  const u = (c.units || []).find(x => x.id === c.now?.unit);
  return !u ? '' : s === 'ma' ? one(`第 ${u.id} 章`, `Chapter ${u.id}`) + comma() + u.t : unitName(s, u);
}
/** @param {string} s @param {Node} l */
const cellText = (s, l) => lessonName(s, l) + (l.n ? one(`，${l.n} 题，${l.pct}%`, `, ${l.n} questions, ${l.pct}%`) : l.done ? t('，学完了，没有题', ', finished, no questions') : '');

/** A column opens its unit; with a mouse a square opens its lesson. @param {{s:string, c:Node, kid:string}} p */
export function CourseMap({ s, c, kid }) {
  const l = columns(s, c), two = l.some(u => u.lessons.length > 10), wrap = l.length > 24;
  const pick = (/** @type {any} */ e) => {
    const id = e.target.dataset.id;
    if (id && e.pointerType === 'mouse' && !e.metaKey && !e.ctrlKey) { e.preventDefault(); location.hash = link('progress', kid, { course: c.id, lesson: id }) }
  };
  const style = wrap ? { flex: '1 1 100%', maxWidth: 'none' } : { flex: `${l.length} 1 ${l.length * 22}px`, maxWidth: l.length * 56 + 'px' };
  return html`<div class="course" style=${style}><div class="units ${wrap ? 'wrap' : ''}">${l.map(u =>
    html`<a key=${u.unit} class="unit" href=${link('progress', kid, { course: c.id, unit: u.unit })} onClick=${pick} aria-label=${u.name + (u.now ? t('，学到这里', ', here now') : '')}>
      <span class="cells ${two ? 'two' : ''}">${u.lessons.map(x => h(MapCell, { key: x.id, id: x.id, state: cellState(x), title: cellText(s, x) }))}</span>
      <em class=${u.now ? 'now' : ''}>${u.no || '·'}</em></a>`)}</div><p class="small">${c.t}</p></div>`;
}

/** A knowledge point: French ones with their French name, maths in the language of the page. @param {{tag:string, zh:?string, en:?string, fr:?string}} p */
export const pointName = p => (p.tag.startsWith('m.') ? name(p.zh || p.en || '', p.en || p.zh || '') : named(p.zh || '', p.fr || '')) || p.tag;
