// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Words and dates of the parent pages. Chinese and English stand side by side in the code: t('中文', 'English'). */

/** @typedef {'zh'|'en'|'both'} Lang */
let lang = /** @type {Lang} */ ('zh');
/** @param {Lang} l */
export const setLang = l => { lang = l };
export const getLang = () => lang;
/** @param {string} zh @param {string} en */
export const t = (zh, en) => (lang === 'en' ? pick(String(en), 1) : lang === 'zh' ? pick(String(zh), 0) : pair(zh, en, '\uFDD0'));

/* Both languages: the two texts travel together between signs that no text contains (U+FDD0 to U+FDD5). U+FDD4 and U+FDD5 begin a name (its original is French, English);
   view.js shows names and titles as two lines and says everything else in Chinese only (owner, D-070). */
/** @param {string} zh @param {string} en @param {string} sign */
const pair = (zh, en, sign) => (zh || en ? `${sign}${pick(String(zh), 0)}\uFDD1${pick(String(en), 1)}\uFDD2` : '');
/** One language of a text. @param {string} s @param {0|1} n 0 Chinese, 1 English */
export const pick = (s, n) => s.replace(/[\uFDD0\uFDD3\uFDD4\uFDD5]([^\uFDD1]*)\uFDD1([^\uFDD2]*)\uFDD2/g, (_, zh, en) => (n ? en : zh));
/** @param {string} s */
export const marked = s => /[\uFDD0\uFDD3\uFDD4\uFDD5]/.test(s);
/** Not only dates and signs. @param {string} s */
export const twice = s => /[\uFDD0\uFDD4\uFDD5]/.test(s);
/** Has a name in it, and nothing else that is said in two languages. @param {string} s */
export const isName = s => /[\uFDD4\uFDD5]/.test(s) && !/\uFDD0/.test(s);
/** One text without signs for a label or a list to choose from: a name in two languages, the rest in Chinese. @param {string} s */
export const said = s => (isName(s) ? plain(s) : pick(s, 0));
/** One text without signs for the server. @param {string} s */
export const plain = s => { const zh = pick(s, 0), en = pick(s, 1); return twice(s) && zh !== en ? `${zh} / ${en}` : zh };

/** For dates, numbers and signs: alone they are shown in Chinese only, in a sentence each line has its own. @param {string} zh @param {string} en */
export const one = (zh, en) => (lang === 'en' ? pick(String(en), 1) : lang === 'zh' ? pick(String(zh), 0) : pair(zh, en, '\uFDD3'));
const even = (/** @type {string} */ s) => s.toLowerCase().replace(/\.\.\./g, '…').replace(/\s+/g, ' ').trim();
/** A name with its English original. alone: how it is said on an English page, with its number. @param {string} zh @param {string} en @param {string} [alone] */
export const name = (zh, en, alone = en) => (lang === 'en' ? alone : lang === 'zh' || !en || zh === en ? zh : pair(zh, en, '\uFDD5'));
/** A name with its French original: Chinese on the first line, French on the second. A name that has the French words in it already ("depuis（持续至今）") is one line.
 * @param {string} zh @param {string} fr */
export const named = (zh, fr) => (!zh || !fr ? zh || fr : lang === 'en' ? fr : lang === 'zh' || even(zh).includes(even(fr)) ? zh : pair(zh, fr, '\uFDD4'));
export const comma = () => one('，', ', ');

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
/** A day of the server ("2026-12-23") in words. @param {string} d @param {string} [today] */
export function day(d, today) {
  if (!d) return '';
  if (d === today) return t('今天', 'Today');
  const [y, m, n] = d.split('-').map(Number), other = today && String(y) !== today.slice(0, 4);
  return one(`${other ? y + ' 年 ' : ''}${m} 月 ${n} 日`, `${n} ${MONTHS[m - 1]}${other ? ' ' + y : ''}`);
}
/** @param {number|undefined} s seconds; nothing when it is not known */
export const seconds = s => (!s ? '' : s < 60 ? one(`${s} 秒`, `${s} s`) : one(`${Math.floor(s / 60)} 分 ${s % 60} 秒`, `${Math.floor(s / 60)} min ${s % 60} s`));
/** A longer time. @param {number} s seconds */
export const hours = s => { const m = Math.round(s / 60), h = Math.floor(m / 60); return h ? one(`${h} 小时 ${m % 60} 分`, `${h} h ${m % 60} min`) : one(`${m} 分钟`, `${m} min`) };
/** @param {number} p -1 = no question yet */
export const pct = p => (p < 0 ? '—' : p + '%');
/** @type {Record<string, [string, string]>} */
const SUBJECTS = { fr: ['法语', 'French'], ma: ['数学', 'Maths'], en: ['英语', 'English'] };
/** @param {string} s */
export const subject = s => (SUBJECTS[s] ? name(...SUBJECTS[s]) : s);
/** @type {Record<string, [string, string]>} */
const RESULTS = { c: ['对', 'Right'], p: ['部分对', 'Partly right'], w: ['错', 'Wrong'], n: ['没作答', 'No answer'], wait: ['等你批', 'To mark'], pending: ['等你批', 'To mark'], self: ['孩子自评', 'Marked by the child'] };
/** @param {string} r */
export const result = r => (RESULTS[r] ? t(...RESULTS[r]) : '');
