// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Typed algebra beside the answer box as the book prints it, and the keys for it (kinds expr, exprset, eq, ineq, point; the geometry fields keep theirs).
   The reading is that of the server (p2/server-go/algebra.go): 1/2x is one half times x, and it is shown that way, so that the child sees what will be marked.
   A field with fns ("log", "trig", "abs", or several) has ln, e, sin …, °, |x| too, read as p2/server-go/algfuncs.go does; without it letters stay letters.
   No marking here. The fields that belong here carry data-fx, and data-fns. */

const KINDS = ['expr', 'exprset', 'eq', 'ineq', 'point', 'none', 'undef'];
/** @param {any} f a field of a question */
export const isFx = f => !!f && KINDS.includes(f.kind);

/** t: TeX, in: the same without its own brackets. @typedef {{t:string, in?:string}} Bit */
/** k: n number, h ½, v letter, r root, f function (fns), p small raised number, o a sign; sp: a space before it. @typedef {{k:string, s:string, sp:boolean}} Tok */
const SUP = '⁰¹²³⁴⁵⁶⁷⁸⁹', PLAIN = /** @type {Record<string, string>} */ ({ '−': '-', '–': '-', '—': '-', '×': '*', '·': '*', '⋅': '*', '•': '*', '÷': '/', '[': '(', '{': '(', ']': ')', '}': ')' });
const HALF = /** @type {Record<string, string>} */ ({ '½': '1/2', '⅓': '1/3', '⅔': '2/3', '¼': '1/4', '¾': '3/4', '⅕': '1/5', '⅛': '1/8' });

/* the names typed, the longer ones first */
const NAMES = /** @type {[RegExp, string][]} */ ([[/^a(?:rc)?(sin|cos|tan)/i, 'trig'], [/^(sin|cos|tan|cot|sec|csc)/i, 'trig'], [/^(log|ln)/i, 'log'], [/^(abs)/i, 'abs']]);
const GREEK = /** @type {Record<string, string>} */ ({ θ: '\\theta ', α: '\\alpha ', β: '\\beta ', φ: '\\varphi ', ϕ: '\\varphi ', ω: '\\omega ' });
/** up: capitals are letters of their own (the question has capitals). @param {string} text @param {boolean} up @param {string} fns @returns {?Tok[]} */
function read(text, up, fns) {
  const s = text.replace(/\*\*/g, '^');
  /** @type {Tok[]} */
  const o = []; let i = 0, sp = false;
  const add = (/** @type {string} */ k, /** @type {string} */ t) => { o.push({ k, s: t, sp }); sp = false };
  while (i < s.length) {
    const own = NAMES.find(([re, f]) => fns.includes(f) && re.test(s.slice(i)));
    if (own) { const x = /** @type {RegExpExecArray} */ (own[0].exec(s.slice(i))); add('f', (/^a(rc)?[sct]/i.test(x[0]) && x[0].length > 3 ? 'arc' : '') + x[1].toLowerCase()); i += x[0].length; continue }
    if (fns.includes('trig') && GREEK[s[i]]) { add('v', GREEK[s[i]]); i++; continue }
    if (fns.includes('trig') && '°º'.includes(s[i]) || fns.includes('abs') && s[i] === '|') { add('o', s[i] === 'º' ? '°' : s[i]); i++; continue }
    const c = PLAIN[s[i]] || s[i], rest = s.slice(i), m = /^(\d+([.,]\d+)*|\.\d+)\.?/.exec(rest), w = /^(sqrt|cbrt|pi|log|ln)/i.exec(rest);
    if (/\s/.test(c)) { sp = true; i++ }
    else if (m) { add('n', m[1]); i += m[0].length }
    else if (HALF[c]) { add('h', HALF[c]); i++ }
    else if (SUP.includes(c) || c === '⁻') { let t = ''; while (i < s.length && (SUP.includes(s[i]) || s[i] === '⁻')) { t += s[i] === '⁻' ? '-' : String(SUP.indexOf(s[i])); i++ } add('p', t) }
    else if (w) { const x = w[0].toLowerCase(); if (x === 'pi') add('v', '\\pi '); else if (x[0] === 'l') add('l', x); else add('r', x === 'cbrt' ? '3' : '2'); i += x.length }
    else if (c === '√' || c === '∛') { add('r', c === '√' ? '2' : '3'); i++ }
    else if (c === 'π') { add('v', '\\pi '); i++ }
    else if (/[a-z]/i.test(c)) { add('v', up ? c : c.toLowerCase()); i++ }
    else if ('+-*/^()_±'.includes(c)) { add('o', c); i++ }
    else return null;
  }
  return o;
}
const BOX = '\\square ';
/** One expression without = , or ≤. What is not typed yet is an empty box; a bracket that is still open is closed. @param {string} s @param {boolean} up @param {string} fns @returns {?string} */
function expr(s, up, fns) {
  const l = read(s, up, fns); if (!l) return null;
  const t = l; let i = 0, bars = false;      // bars: inside | |, the next | closes it
  const is = (/** @type {string} */ c) => i < t.length && t[i].k === 'o' && t[i].s === c, begins = () => i < t.length && ('nvrhlf'.includes(t[i].k) || is('(') || is('|') && !bars);
  /** @returns {Bit} */
  const sum = () => {
    let o = '', first = true;
    for (; ; first = false) {
      let g = '';
      if (is('+') || is('-') || is('±')) { g = t[i].s === '±' ? '\\pm ' : t[i].s; i++ } else if (!first) break;
      o += (first && g === '+' ? '' : g) + term().t;
    }
    return { t: o };
  };
  /** @returns {Bit} */
  const term = () => {
    let a = factor();
    for (; ;) {
      if (is('*')) { i++; a = { t: a.t + ' \\cdot ' + factor().t } }
      else if (is('/')) { i++; const b = factor(); a = { t: `\\dfrac{${a.in || a.t}}{${b.in || b.t}}` } }
      else if (begins()) { const n = t[i].k === 'n' || t[i].k === 'h', b = factor(); a = { t: a.t + (n ? ' \\cdot ' : ' ') + b.t } }
      else return a;
    }
  };
  /** @returns {Bit} */
  const factor = () => {
    if (is('-')) { i++; return { t: '-' + factor().t } }
    let b = prim(); if (is('°')) { i++; b = { t: b.t + '^{\\circ}' } }
    if (i < t.length && t[i].k === 'p') { const e = t[i].s; i++; return { t: `{${b.t}}^{${e}}` } }
    if (is('^')) { i++; const e = expo(); return { t: `{${b.t}}^{${e.in || e.t}}` } }
    return b;
  };
  /** @returns {Bit} */
  const expo = () => { if (is('-')) { i++; return { t: '-' + expo().t } } return prim() };
  /* sin 2x is sin(2x); it ends at a sign, a bracket or the next function */
  /** @returns {Bit} */
  const argument = () => {
    if (is('(')) return prim();
    if (is('-')) { i++; return { t: '-' + argument().t } }
    if (i >= t.length || !('nvrh'.includes(t[i].k) || is('|'))) return { t: BOX };
    let a = factor().t; while (i < t.length && ('vr'.includes(t[i].k) || is('|') && !bars)) a += ' ' + factor().t;
    return { t: a };
  };
  /** @param {string} n @returns {Bit} */
  const fn = n => {
    if (n === 'abs') { const a = is('(') ? prim() : { t: BOX }; return { t: `\\left|${a.in || a.t}\\right|` } }
    let b = '', e = '';
    if (n === 'log' && is('_')) { i++; const x = prim(); b = `_{${x.in || x.t}}` }
    if (i < t.length && t[i].k === 'p') e = t[i++].s; else if (is('^')) { i++; const x = expo(); e = x.in || x.t }
    return { t: `\\${n}${b}${e ? `^{${e}}` : ''} ${argument().t}` };
  };
  /** @returns {Bit} */
  const prim = () => {
    if (i >= t.length || (t[i].k === 'o' && !is('(') && !is('|'))) return { t: BOX };
    const x = t[i++];
    if (x.k === 'n') {
      if (!/[.,]/.test(x.s) && i + 2 < t.length && t[i].k === 'n' && t[i].sp && t[i + 1].s === '/' && t[i + 2].k === 'n' && +t[i].s < +t[i + 2].s) { i += 3; return { t: `${x.s}\\tfrac{${t[i - 3].s}}{${t[i - 1].s}}` } }
      return { t: x.s.replace(/,/g, '{,}') };
    }
    if (x.k === 'h') { const [a, b] = x.s.split('/'); return { t: `\\tfrac{${a}}{${b}}` } }
    if (x.k === 'r') { const a = is('(') ? prim() : factor(); return { t: `\\sqrt${x.s === '3' ? '[3]' : ''}{${a.in || a.t}}` } }
    if (x.k === 'f') return fn(x.s);
    if (x.k === 'l') { let b = ''; if (is('_')) { i++; const e = prim(); b = `_{${e.in || e.t}}` } const a = factor(); return { t: `\\${x.s}${b} ${a.t}` } }
    if (x.k === 'p') return { t: `${BOX}^{${x.s}}` };
    if (x.s === '|') { if (is('|') && !(i + 1 < t.length && ('nvrhlf'.includes(t[i + 1].k) || '(|'.includes(t[i + 1].s)))) { i++; return { t: `\\left|${BOX}\\right|` } }      // the key was pressed, nothing is in it yet
      const was = bars; bars = true; const a = sum(); if (is('|')) i++; bars = was; return { t: `\\left|${a.t}\\right|` } }
    if (x.k === 'o') { const was = bars; bars = false; const a = sum(); if (is(')')) i++; bars = was; return { t: `\\left(${a.t}\\right)`, in: a.t } }
    return { t: x.s };
  };
  const r = sum();
  return i === t.length ? r.t : null;
}
/** [−2, ∞): two ends, a round or a square bracket on each side. @param {string} s @param {boolean} up @param {string} fns @returns {?string} */
function interval(s, up, fns) {
  const m = /^\s*([[(])([^,]*),([^,]*?)([\])])?\s*$/.exec(s); if (!m || !/[[\]∞]/.test(s)) return null;
  const end = (/** @type {string} */ x) => { const y = x.trim(); return !y ? BOX : /^[+-]?∞$/.test(y) ? (y[0] === '-' ? '-' : '') + '\\infty ' : expr(y, up, fns) }, a = end(m[2]), b = end(m[3]);
  return a === null || b === null ? null : `\\left${m[1]}${a},\\, ${b}\\right${m[4] || '.'}`;
}
/** The typed answer as TeX; '' = nothing to show (empty, one plain number, or signs that are not known here). @param {any} v @param {boolean} [up] @param {string} [fns] */
export function formula(v, up = false, fns = '') {
  const s = String(v == null ? '' : v).trim(); if (!s || s.length > 200 || /^-?[\d.]+$/.test(s)) return '';
  if (/^none$/i.test(s)) return '\\text{none}';
  let o = '', d = 0, at = 0;
  const put = (/** @type {number} */ to, /** @type {string} */ sign) => { const p = s.slice(at, to), x = p.trim() ? expr(p, up, fns) ?? interval(p, up, fns) : ''; if (x === null) return false; o += x + sign; return true };
  for (let i = 0; i < s.length; i++) {
    if ('([{'.includes(s[i])) d++; else if (')]}'.includes(s[i])) d--;
    const two = s.slice(i, i + 2);
    const sep = d > 0 ? '' : two === '<=' || s[i] === '≤' ? ' \\le ' : two === '>=' || s[i] === '≥' ? ' \\ge ' : s[i] === '<' ? ' \\lt ' : s[i] === '>' ? ' \\gt ' : s[i] === '=' ? ' = ' : s[i] === '∪' ? ' \\cup ' : s[i] === ',' || s[i] === ';' ? ',\\; ' : '';
    const or = d > 0 ? null : /^\s+or(\s+|$)/i.exec(s.slice(i));      // x < 1 or x > 4
    if (or) { if (!put(i, ' \\text{ or } ')) return ''; i += or[0].length - 1; at = i + 1; continue }
    if (!sep) continue;
    if (!put(i, sep)) return '';
    if (two === '<=' || two === '>=') i++;
    at = i + 1;
  }
  return put(s.length, '') ? o : '';
}

/** @param {string} v @param {string} l what the key shows @param {string} [c] class @param {string} [al] its name */
const key = (v, l, c, al) => `<button type="button" data-ins="${v}"${c ? ` class="${c}"` : ''} aria-label="${al || l}">${l}</button>`;
const X2 = '<span class="fx-b"></span><sup>2</sup>', XN = '<span class="fx-b"></span><sup>n</sup>', XB = '<span class="fx-b"></span><sub>n</sub>', FR = '<span class="fx-f"><span class="fx-b"></span><span class="fx-b"></span></span>';
/* every letter of the question has a key; a question told in many words has many, there the usual ones come first */
const first = (/** @type {string} */ c) => { const i = 'xyzntabcdkmprsfgh'.indexOf(c); return i < 0 ? 99 : i };
/* the rows of a question with functions; a function comes with its brackets */
const FN = (/** @type {string} */ n, /** @type {string} */ al) => key('§f:' + n, n, 'op word', al);
const TRIG = FN('sin', 'sine') + FN('cos', 'cosine') + FN('tan', 'tangent') + FN('cot', 'cotangent') + FN('sec', 'secant') + FN('csc', 'cosecant') + key('°', '°', 'op', 'degrees') + key('θ', '<i>θ</i>', 'let', 'theta') + FN('arcsin', 'arcsine') + FN('arccos', 'arccosine') + FN('arctan', 'arctangent');
const LOG = FN('ln', 'natural logarithm') + FN('log', 'logarithm') + key('_', XB, 'op', 'base of the logarithm') + key('e', '<i>e</i>', 'let', 'the number e'), ABS = key('§abs', '|<span class="fx-b"></span>|', 'op', 'absolute value');
/** The keys: numbers, signs, the letters of the question; none where a box asks for that word, log where the question can have one, the rows of its functions. @param {any[]} fields */
export function keys(fields) {
  const fns = fields.map(f => f.fns || '').join(' '), rows = (fns.includes('trig') ? TRIG : '') + (fns.includes('abs') ? ABS : '') + (fns.includes('log') ? LOG : '');
  const v = [...new Set(fields.map(f => f.vars || '').join(''))].filter(c => /[a-zαβφω]/i.test(c) && !(c === 'e' && fns.includes('log'))).sort((a, b) => first(a) - first(b)), n = (/** @type {string[]} */ l) => l.map(x => key(x, x)).join('');
  // a row more where an inequality or an interval is asked: the iPad keys have these signs nowhere else
  const ineq = !fields.some(f => f.kind === 'ineq') ? '' : `<div class="fx-i">${key('&lt;', '&lt;', 'op', 'less than')}${key('&gt;', '&gt;', 'op', 'greater than')}${key('∞', '∞', 'op', 'infinity')}${key('[', '[', 'op', 'open square bracket')}${key(']', ']', 'op', 'close square bracket')}${key(' or ', 'or', 'op', 'or')}${key('∪', '∪', 'op', 'union')}</div>`, log = !rows && 'log'.split('').every(c => v.includes(c)), none = fields.some(f => /\bnone\b/i.test(f.label || ''));
  return `<div class="k-key fx" role="group" aria-label="Maths keys">${n(['7', '8', '9'])}${key('+', '+', 'op', 'plus')}${key('§sq', X2, 'op', 'squared')}${key('§fr', FR, 'op', 'fraction')}${key('§rt', '√', 'op', 'square root')}${key('π', 'π', 'op', 'pi')}`
    + `${n(['4', '5', '6'])}${key('-', '−', 'op', 'minus')}${key('^', XN, 'op', 'power')}${key('(', '(', 'op', 'open bracket')}${key(')', ')', 'op', 'close bracket')}${key('=', '=', 'op', 'equals')}`
    + `${n(['1', '2', '3'])}${key('*', '·', 'op', 'times')}${key('/', '/', 'op', 'divided by')}${key('≤', '≤', 'op', 'less than or equal')}${key('≥', '≥', 'op', 'greater than or equal')}${key('BS', '⌫', 'op', 'delete')}`
    + `${n(['0'])}${key('.', '.', 'op', 'point')}${key(',', ',', 'op', 'comma')}${key('±', '±', 'op', 'plus or minus')}${key('§cb', '∛', 'op', 'cube root')}${log ? key('log', 'log', 'op word', 'logarithm') + key('_', XB, 'op', 'base of the logarithm') : ''}${v.map(x => key(x, `<i>${x}</i>`, 'let', x)).join('')}${none ? key('§none', 'none', 'op word', 'none') : ''}${key('§go', '→', 'op', 'move right')}${key('NEXT', 'Next box', 'op wide', 'next box')}${rows ? `<div class="fx-i">${rows}</div>` : ''}${ineq}</div>`;
}
/** What the special keys do in an answer box of maths (geometry has √ and → of them); false = an ordinary key, math.js does it. @param {HTMLInputElement} i @param {string} k */
export function press(i, k) {
  const v = i.value, s = i.selectionStart ?? v.length, e = i.selectionEnd ?? s, mid = v.slice(s, e), before = v.slice(0, s), after = v.slice(e);
  const set = (/** @type {string} */ x, /** @type {number} */ at) => { i.value = x; i.focus(); try { i.setSelectionRange(at, at) } catch (z) { } i.dispatchEvent(new Event('input', { bubbles: true })); return true };
  if (k === '§sq') return set(before + mid + '²' + after, e + 1);
  if (k === '§go') return set(v, Math.min(v.length, e + 1));
  if (k === '§rt' || k === '§cb') return set(`${before}${k === '§rt' ? '√' : '∛'}(${mid})${after}`, s + 2 + mid.length);
  if (k.startsWith('§f:')) return set(`${before}${k.slice(3)}(${mid})${after}`, s + k.length - 2 + mid.length);
  if (k === '§abs') return set(`${before}|${mid}|${after}`, s + 1 + mid.length);
  if (k === '§none') return set('none', 4);
  if (k === '§fr') return mid ? set(`${before}(${mid})/()${after}`, s + mid.length + 4) : /[\w)²³π°θ]\s*$/.test(before) ? set(`${before}/()${after}`, s + 2) : set(`${before}()/()${after}`, s + 1);
  if (k === ')' && !mid && after[0] === ')') return set(v, s + 1);                                   // over the bracket that a key has closed already
  if (k === 'BS' && !mid && 'fns' in i.dataset) {      // a function goes with its empty brackets, or as one word
    const f = /((arc)?(sin|cos|tan)|cot|sec|csc|ln|log|abs)(\()?$/.exec(before);
    if (f && !(f[4] && after[0] !== ')')) return set(before.slice(0, -f[0].length) + after.slice(f[4] ? 1 : 0), s - f[0].length);
    if (before.endsWith('|') && after[0] === '|') return set(before.slice(0, -1) + after.slice(1), s - 1);
  }
  if (k === 'BS' && !mid && before.endsWith('(') && after[0] === ')') return set(before.slice(0, -1) + after.slice(1), s - 1);
  const w = k === 'BS' && !mid && /( or |none|log)$/.exec(before); if (w) return set(before.slice(0, -w[0].length) + after, s - w[0].length);      // a word key goes as one
  return false;
}
