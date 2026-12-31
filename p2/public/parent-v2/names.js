// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* A name or a title of the parent pages, the one way to show it (owner): Chinese first, the English or French original smaller below it; with one language chosen only that one.
   The look is in parent.css (.dual), the colours are in css/tokens.css. Numbers and explanations are never said twice: they use one() of text.js. */
import { html } from './view.js';
import { getLang } from './text.js';
import { HAN, broken } from './breaks.js';

/** no: the number of the book, said once, before the first line; two texts when it has words ("第 2 章", "Chapter 2") @typedef {{no?:string|[string, string], zh?:?string, sub?:?string, lang?:'en'|'fr'}} NameParts */
const even = (/** @type {string} */ s) => s.toLowerCase().replace(/\.\.\./g, '…').replace(/\s+/g, ' ').trim();

/** @param {NameParts} p */
export function Name({ no, zh, sub, lang = 'en' }) {
  const l = getLang(), first = l === 'en' ? sub || zh || '' : zh || sub || '', han = HAN.test(first), n = Array.isArray(no) ? no[l === 'en' ? 1 : 0] : no;
  const second = l === 'both' && zh && sub && !even(zh).includes(even(sub)) ? sub : '';   // "depuis（持续至今）" has its French words already
  return html`<span class="dual"><span class="dual-1" lang=${han ? 'zh-Hans' : lang}>${n ? n + '\u00a0' : ''}${han ? broken(first) : first}</span>${second ? html`<span class="dual-2" lang=${lang}>${second}</span>` : ''}</span>`;
}
/** A knowledge point. @param {{tag:string, no?:?string, zh:?string, en:?string, fr:?string}} p @returns {NameParts} */
export const pointParts = p => (p.tag.startsWith('m.') ? { no: p.no || '', zh: p.zh, sub: p.en || p.tag } : { zh: p.zh, sub: p.fr || p.tag, lang: 'fr' });
