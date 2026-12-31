// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The full explanation of one question in Chinese, English and French (phase 3, D-067), for the child and the parent: lesson.html?book=&q=  (kid= for the parent, back= for the child).
   The text comes from the server in one piece for all three languages (p2/server-go/lesson.go): every formula stands once in F and the texts name it, {name}. The question itself is
   the one of the book, drawn by the same code as on the exercise page (math/sheet.js). Nothing of the text is ever put on the page as code. */
import { question } from './sheet.js';

/** @typedef {'zh'|'en'|'fr'} Tongue */
/** @typedef {Record<Tongue, string>} Tri */
/** One of these. @typedef {{p?:Tri, ul?:Tri[], ol?:Tri[], m?:string, orig?:any, tr?:{zh:string[], fr:string[]}, aux?:Tri, step?:Tri, b?:Block[]}} Block */
/** @typedef {{F:Record<string, string>, parts:{h:Tri, own?:boolean, b:Block[]}[], svg?:string}} Lesson */
const LANGS = /** @type {[Tongue, string][]} */ ([['zh', '中文'], ['en', 'English'], ['fr', 'Français']]);
const UI = {
  zh: { back: '返回', print: '打印 / 存为 PDF', orig: '原题', tr: '题目翻译', step: (/** @type {number} */ n) => `第 ${n} 步　`, by: '讲解', ex: '练习', level: { medium: '标准', high: '高', xhigh: '超高' } },
  en: { back: 'Back', print: 'Print / save as PDF', orig: 'From the book', tr: '', step: (/** @type {number} */ n) => `Step ${n}. `, by: 'Explanation by', ex: 'Exercise', level: { medium: 'standard', high: 'high', xhigh: 'very high' } },
  fr: { back: 'Retour', print: 'Imprimer / enregistrer en PDF', orig: 'Énoncé du livre', tr: 'Traduction', step: (/** @type {number} */ n) => `Étape ${n}. `, by: 'Explication de', ex: 'Exercice', level: { medium: 'standard', high: 'élevé', xhigh: 'très élevé' } },
};
/** @param {string} s @param {boolean} [line] */
const form = (s, line) => katex.renderToString(s, { displayMode: !!line, throwOnError: true, strict: 'ignore', trust: false });
/** One text: formulas by name, **bold**. A sign after a formula stays on its line. @param {string} s @param {Record<string, string>} F @param {Tongue} lang */
export function words(s, F, lang) {
  let o = esc(s).replace(/\*\*([^*]+)\*\*/g, '<b>$1</b>');
  if (lang === 'fr') o = o.replace(/ ([:;?!»])/g, '\u00a0$1').replace(/« /g, '«\u00a0');
  return o.replace(/([(（]?)\{(\w+)\}([.,;:?!。，；：？！、）)]*)/g, (_, a, k, p) => { if (!F[k]) throw new Error('formula ' + k); return `<span class="nw">${a}${form(F[k])}${p}</span>` });
}
/** @param {Lesson} d @param {Tongue} lang @param {any} b the question of the book */
export function lessonHTML(d, lang, b) {
  const u = UI[lang], say = (/** @type {Tri} */ x) => words(x[lang], d.F, lang); let n = 0;
  /** @param {Block} x @returns {string} */
  const one = x => {
    if (x.p) return `<p>${say(x.p)}</p>`;
    if (x.ul) return `<ul>${x.ul.map(i => `<li>${say(i)}</li>`).join('')}</ul>`;
    if (x.ol) return `<ol>${x.ol.map(i => `<li>${say(i)}</li>`).join('')}</ol>`;
    if (x.m) return `<div class="lm">${form(d.F[x.m], true)}</div>`;
    if (x.orig) return `<div class="lq" lang="en"><p class="cap">${u.orig}</p>${question(b)}</div>`;
    if (x.tr) { const l = lang === 'en' ? [] : x.tr[lang]; return l.length ? `<div class="lq"><p class="cap">${u.tr}</p><div class="kx-q">${l.map(i => `<p>${words(i, d.F, lang)}</p>`).join('')}</div></div>` : '' }
    if (x.aux) return `<figure class="aux"><img src="data:image/svg+xml;charset=utf-8,${encodeURIComponent(d.svg || '')}" alt="${esc(x.aux[lang].replace(/\{\w+\}|\*\*/g, ''))}"><figcaption>${say(x.aux)}</figcaption></figure>`;
    if (x.step) return `<section class="step"><h3>${u.step(++n)}${say(x.step)}</h3>${(x.b || []).map(one).join('')}</section>`;
    return '';
  };
  return d.parts.map((p, i) => `<section class="lp${p.own ? ' own' : ''}"><h2><span>${i + 1}</span><span>${say(p.h)}</span></h2>${p.b.map(one).join('')}</section>`).join('');
}

async function main() {
  const root = /** @type {HTMLElement} */ (document.getElementById('root')), q = new URLSearchParams(location.search), name = q.get('book') || '', qid = q.get('q') || '';
  /** @param {string} s */
  const stop = s => { root.innerHTML = `<main class="lesson"><article><p role="alert">${esc(s)}</p><p><button class="lb" data-back>Back</button></p></article></main>` };
  const back = () => { if (q.get('back')) location.href = `math.html?book=${encodeURIComponent(name)}#ex:${q.get('back')}~${qid}`; else if (window.opener || history.length < 2) window.close(); else history.back() };
  root.addEventListener('click', e => {
    const x = /** @type {HTMLElement} */ (e.target).closest('button'); if (!x) return;
    if ('back' in x.dataset) back(); else if ('print' in x.dataset) print(); else if (x.dataset.lang) { lang = /** @type {Tongue} */ (x.dataset.lang); try { localStorage.setItem(KEY, lang) } catch (_) { } draw() }
  });
  let KEY = '', lang = /** @type {Tongue} */ ('en'), draw = () => { };
  root.innerHTML = '<p class="load" role="status">Loading…</p>';
  try {
    if (!/^[\w.-]+$/.test(name) || name.includes('..')) { stop('This book does not exist.'); return }
    const me = (await api('/api/me')).user; if (!me) { stop('Please sign in first.'); return }
    S.bookId = name; S.kid = me.role === 'parent' ? q.get('kid') : null; S.me = me;
    const r = await fetch(`/api/math/lesson?${B()}&qid=${encodeURIComponent(qid)}`), d = await r.json().catch(() => ({}));
    if (!r.ok) { stop(r.status === 403 ? 'Correct your answer once first. Then you can read the explanation.' : r.status === 404 ? 'There is no explanation for this question yet.' : d.error || 'The explanation cannot be loaded.'); return }
    const meta = await (await fetch(`mathbooks/${name}/book.json`)).json(), c = meta.chapters.find((/** @type {any} */ x) => x.sets.some((/** @type {any} */ s) => s.qids.includes(qid)));
    S.meta = meta; S.chs = c ? { [c.n]: await (await fetch(`mathbooks/${name}/${c.sets.some((/** @type {any} */ s) => s.extra && s.qids.includes(qid)) ? c.xfile : c.file}`)).json() } : {}; S.chN = c ? c.n : null;
    const x = exBlock(qid); if (!x) { stop('This question is not in the book any more.'); return }
    KEY = 'exp.lesson.' + me.id; const l = localStorage.getItem(KEY); lang = l === 'zh' || l === 'en' || l === 'fr' ? l : me.role === 'parent' ? 'zh' : 'en';
    const model = String(d.model || 'Claude').replace(/^claude-(\w)(\w*)-(\d+)(?:-(\d+))?.*$/, (_, a, b2, m, n) => `Claude ${a.toUpperCase()}${b2} ${m}${n ? '.' + n : ''}`);
    draw = () => {
      const u = UI[lang], y = scrollY; document.documentElement.lang = lang === 'zh' ? 'zh-CN' : lang; document.title = `${u.ex} ${qid}`;
      root.innerHTML = `<main class="lesson"><header class="ltop"><button class="lb quiet" data-back>‹ ${u.back}</button><div class="seg" role="group" aria-label="Language">${LANGS.map(([v, n]) => `<button data-lang="${v}" lang="${v}" aria-pressed="${v === lang}">${n}</button>`).join('')}</div><button class="lb" data-print>${u.print}</button></header>
        ${me.role === 'parent' && d.proof ? '<p class="lnote">这一题没有电脑能核对的答案。结论是 AI 自己和官方解答对过的，给孩子以前请你看一眼。<br><span lang="en">The program has no answer to compare for this question. The AI compared it with the official solution itself; please look at it before the child does.</span></p>' : ''}
        <article><p class="cap">${esc(meta.title)} › ${esc(x.sec.id)} ${esc(x.sec.title)}</p><h1>${u.ex} ${esc(qid)}</h1>${lessonHTML(d.lesson, lang, x.b)}<p class="cap lend">${u.by} ${esc(model)}${lang === 'zh' ? '，' : ', '}${/** @type {any} */ (u.level)[d.effort] || u.level.medium}</p></article></main>`;
      scrollTo(0, y);
    };
    draw();
  } catch (e) { stop('The explanation cannot be shown. Reload the page.') }
}
if (document.getElementById('root') && !(/** @type {any} */ (window).LESSON_CHECK)) main();
