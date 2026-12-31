// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* html`...` for the parent pages. With both languages on, names and titles are two lines: Chinese, and the English or French original smaller below it. Everything else (buttons,
   explanations, states, numbers) is said once, in Chinese (owner, D-070). t() and name() in text.js mark where the two languages are; here every run of words in a tag
   becomes one or two lines. A title is a heading, the head of a table, or a tag with data-two (menu, tabs); data-one: always one line. The look: .dual in parent.css. */
import { h, html as raw } from './preact.js';
import { broken, HAN } from './breaks.js';
import { isName, marked, pick, said, twice } from './text.js';
export { h, render, useEffect, useMemo, useRef, useState } from './preact.js';

/** Tags that belong to a sentence. The others stand on their own. */
const PHRASE = new Set(['b', 'strong', 'i', 'em', 'small', 'code', 'br']), ONE_TEXT = new Set(['option', 'title', 'textarea']);
const TITLE = new Set(['h1', 'h2', 'h3', 'h4', 'th']);
/** What was inside a tag before it was split. @type {WeakMap<object, any>} */
const before = new WeakMap();
/** @param {any} x */
const isText = x => typeof x === 'string' || typeof x === 'number';
/** @param {any} x */
const isPhrase = x => !!x && typeof x === 'object' && PHRASE.has(x.type) && (x.type === 'br' || inside(x) != null);   // an empty <i> is a drawn dot
/** @param {any} v */
const inside = v => (before.has(v) ? before.get(v) : v.props.children);
/** Words, or a list with nothing else in it. @param {any} x @returns {boolean} */
const isRun = x => x == null || typeof x === 'boolean' || isText(x) || isPhrase(x) || (Array.isArray(x) && x.every(isRun));
/** Is something in it said in two languages? @param {any} x @returns {boolean} */
const hasTwo = x => (Array.isArray(x) ? x.some(hasTwo) : isPhrase(x) ? hasTwo(inside(x)) : typeof x === 'string' && twice(x));
/** A French name. @param {any} x @returns {boolean} */
const hasName = x => (Array.isArray(x) ? x.some(hasName) : isPhrase(x) ? hasName(inside(x)) : typeof x === 'string' && x.includes('\uFDD4'));
/** A copy in one language. @param {any} x @param {0|1} n @returns {any} */
function only(x, n) {
  if (Array.isArray(x)) return x.map(y => only(y, n));
  if (!isPhrase(x)) return typeof x === 'string' ? pick(x, n) : x;
  words(x);
  const v = h(x.type, { ...x.props, key: x.key, children: only(inside(x), n) });
  before.set(v, v.props.children);
  return v;
}
/** All words of a run. @param {any} x @returns {string} */
const textOf = x => (Array.isArray(x) ? x.map(textOf).join('') : isPhrase(x) ? textOf(inside(x)) : isText(x) ? String(x) : '');
/** @typedef {'two'|'one'|'name'} Mode two: a title, one: a button or a tag, name: anything else, where only a name has two lines */
/** @param {any[]} run @param {Mode} mode @returns {any[]} */
function lines(run, mode) {
  if (!hasTwo(run)) return run.map(x => { walk(x); return typeof x === 'string' ? pick(x, 0) : Array.isArray(x) ? only(x, 0) : x });
  const text = textOf(run), zh = pick(text, 0), en = pick(text, 1), no = new Set(en.match(/\d+/g));
  const single = mode === 'one' || (mode === 'name' && !isName(text)) || zh === en || (zh.match(/\d+/g) || []).some(x => no.has(x));   // a number is said once
  if (single) return only(run, 0);
  const first = only(run, 0).flatMap((/** @type {any} */ x) => (typeof x === 'string' ? broken(x) : [x])), lang = hasName(run) ? 'fr' : 'en';
  return [raw`<span class="dual"><span class="dual-1" lang=${HAN.test(zh) ? 'zh-Hans' : lang}>${first}</span><span class="dual-2" lang=${lang}>${only(run, 1)}</span></span>`];
}
/** @param {any[]} list @param {Mode} mode @returns {any[]} */
function split(list, mode) {
  const out = /** @type {any[]} */ ([]);
  let run = /** @type {any[]} */ ([]);
  const end = () => { if (run.length) out.push(...lines(run, mode)); run = [] };
  for (const x of list) {
    if (isRun(x)) { run.push(x); continue }
    end();
    if (Array.isArray(x)) out.push(split(x, mode)); else { walk(x); out.push(x) }
  }
  end();
  return out;
}
/** Texts in the attributes (label, title, value) stay one text. @param {any} v */
function words(v) {
  for (const k of Object.keys(v.props)) if (k !== 'children' && typeof v.props[k] === 'string' && marked(v.props[k])) v.props[k] = said(v.props[k]);
  const x = v.props.dangerouslySetInnerHTML;
  if (x && marked(x.__html)) v.props.dangerouslySetInnerHTML = { __html: said(x.__html) };
}
/** @param {any} x @returns {boolean} */
const anyMark = x => (Array.isArray(x) ? x.some(anyMark) : isPhrase(x) ? anyMark(inside(x)) : typeof x === 'string' && marked(x));
/** @param {any} v */
function walk(v) {
  if (Array.isArray(v)) { v.forEach(walk); return }
  if (!v || typeof v !== 'object' || typeof v.type !== 'string' || before.has(v)) return;   // a component does this for itself when it is drawn
  const c = v.props.children;
  before.set(v, c); words(v);
  if (!anyMark(c)) walk(c);
  else if (ONE_TEXT.has(v.type)) v.props.children = said([c].flat(Infinity).filter(isText).join(''));
  else v.props.children = split(Array.isArray(c) ? c : [c], 'data-two' in v.props || TITLE.has(v.type) ? 'two' : 'data-one' in v.props || v.type === 'button' || /\bbtn\b/.test(v.props.class || '') ? 'one' : 'name');
}
/** @type {typeof raw} */
export const html = (...a) => { const v = raw(...a); walk(v); return v };
