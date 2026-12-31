// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Where a line of a Chinese name may end: between words, never inside a term, never before "与" or "的", never one sign alone. */
import { html } from './preact.js';

const words = typeof Intl !== 'undefined' && 'Segmenter' in Intl ? new Intl.Segmenter('zh-Hans', { granularity: 'word' }) : null;
/** Terms that stay whole though they are made of two words. */
const TERMS = /(未完成过去时|复合过去时|简单过去时|过去条件式|过去分词|现在分词|关系代词|关系从句|时间连词|介词短语|间接引语|直接宾语|家庭成员|亲属关系|社会关系|等边三角形|直角三角形|全等三角形|相似三角形|垂直平分线|恒等变形)/;
const TAIL = /[与和的及或之]$/;
export const HAN = /(\p{Script=Han}+)/u;
/** Where a run of Chinese may be broken: between words, never before "与" or "的", never one sign alone. @param {string} s @returns {string[]} */
function run(s) {
  /** @type {string[]} */
  const o = [];
  for (const w of s.split(TERMS).flatMap((x, i) => (i % 2 || !words ? [x] : [...words.segment(x)].map(y => y.segment))).filter(Boolean)) {
    const last = o[o.length - 1];
    if (last && (last.length === 1 || (w.length === 1 && (TAIL.test(w) || !TAIL.test(last))))) o[o.length - 1] += w; else o.push(w);
  }
  if (o.length > 1 && o[o.length - 1].length === 1) o.push((o.splice(-2)).join(''));
  return o;
}
/** The pieces of a name; between two of them the line may end. @param {string} s @returns {string[]} */
export const pieces = s => s.split(HAN).flatMap((x, i) => (i % 2 ? run(x) : x ? [x] : [])).filter(Boolean);
/** A place to break only between two pieces of Chinese; next to other signs the browser knows by itself. @param {string} s */
export const broken = s => pieces(s).flatMap((x, i, l) => (i && HAN.test(x) && HAN.test(l[i - 1]) ? [html`<wbr key=${'w' + i} />`, x] : [x]));
