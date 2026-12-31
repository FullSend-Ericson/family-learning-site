// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* A maths question for the parent pages. Text, formulas, answers and handwriting are drawn by the functions of math/math.js, which is loaded
   when the first maths question is opened (it keeps one book and one child at a time, in S). */
import { h, html, useEffect } from './view.js';
import { t } from './text.js';
import { getHandOut, getJSON, getMaths, getSheet } from './api.js';

/** @typedef {import('./question.js').Place} Place */
/** Text that math.js made; it escapes what comes from the book and the child. @param {{text:string, cls?:string}} p */
export const Rich = ({ text, cls = '' }) => html`<div class=${'mq ' + cls} dangerouslySetInnerHTML=${{ __html: text }}></div>`;

/** One line of an AI, with formulas; math.js is loaded by then. @param {{text:string}} p */
export const MathLine = ({ text }) => h(Rich, { text: md(text), cls: 'inline' });

/** @type {?Promise<any>} */
let ready = null;
/** @param {string} src */
const script = src => new Promise((ok, no) => { const s = document.createElement('script'); s.src = src; s.onload = ok; s.onerror = () => { s.remove(); no(new Error(src)) }; document.head.append(s) });
function engine() {
  if (!ready) {
    /** @type {any} */ (window).PARENT_APP = true;   // math.js then only gives its functions and does not start its own page
    const css = document.createElement('link'); css.rel = 'stylesheet'; css.href = 'lib/katex/katex.min.css'; document.head.append(css);
    ready = script('lib/katex/katex.min.js').then(() => script('math/math.js')).then(async () => { S.fx = await import('../math/formula.js'); S.me = { role: 'parent' }; S.lang = 'zh' });
    ready.catch(() => { ready = null });
  }
  return ready;
}
/** @type {Record<string, Promise<{meta:any, chs:Record<string, any>}>>} */
const books = {};
/** @param {string} id */
const book = id => {
  if (!books[id]) {
    books[id] = getJSON(`mathbooks/${id}/book.json`).then(async meta => {
      const l = await Promise.all(meta.chapters.map((/** @type {any} */ c) => getJSON(`mathbooks/${id}/${c.file}`)));
      for (const [i, c] of meta.chapters.entries()) if (c.xfile) { const x = await getJSON(`mathbooks/${id}/${c.xfile}`); l[i].sections.push(...x.sections); c.sections.push(...x.sections.map((/** @type {any} */ s) => ({ id: s.id, title: s.title, kind: s.kind }))) }      // the extra questions, also when the child does not see them
      return { meta, chs: Object.fromEntries(meta.chapters.map((/** @type {any} */ c, /** @type {number} */ i) => [c.n, l[i]])) };
    });
    books[id].catch(() => { delete books[id] });
  }
  return books[id];
};

/** Only the text of a question, for a list. @param {string} name of the book @param {string} qid */
export async function mathsText(name, qid) {
  const [b] = await Promise.all([book(name), engine()]);
  Object.assign(S, { bookId: name, meta: b.meta, chs: b.chs });
  const ex = exBlock(qid) || probBlock(qid);
  if (ex) S.chN = ex.ch.n;
  return ex ? h(Rich, { text: blocks(ex.b.b, {}) }) : '';
}
/** The pages of exercises of one book, as the child sees them (math/sheet.js draws them). @param {string} kid @param {string} name of the book */
export async function loadSheet(kid, name) {
  const [b, x] = await Promise.all([book(name), getSheet(kid, name), engine()]);
  Object.assign(S, { bookId: name, meta: b.meta, chs: b.chs, st: x.state, work: x.work, kid }); INKS.clear();
  return { ...x, meta: b.meta };
}
/** Everything about one question. The attempt is the one of its first answer. @param {string} kid @param {{ex:string, set?:string}} first @param {string} name of the book in the statistics @param {string} [att] this attempt */
export async function loadMaths(kid, first, name, att) {
  const [b, x] = await Promise.all([book(name), getMaths(kid, name, first.ex), engine()]), qid = first.ex;
  Object.assign(S, { bookId: name, meta: b.meta, chs: b.chs, keys: x.keys, st: x.state, kid }); INKS.clear();
  const ex = exBlock(qid), key = x.keys[qid], own = x.state.attempts.filter((/** @type {any} */ a) => !a.deleted && a.rounds?.[0]?.q?.[qid]);
  S.chN = ex ? ex.ch.n : b.meta.chapters[0].n;
  const a = own.find((/** @type {any} */ z) => z.id === att) || (own.filter((/** @type {any} */ z) => z.set === first.set).sort((/** @type {any} */ y, /** @type {any} */ z) => String(y.createdAt).localeCompare(String(z.createdAt))))[0] || own[0], n = checksOf(a, qid);
  /** @param {number} r */
  const round = r => (n > r ? { ans: a.rounds[r].ans?.[qid] || {}, q: a.rounds[r].q[qid] } : null);
  const one = round(0), two = round(1), fields = (key ? key.parts : []).flatMap((/** @type {any} */ p) => (p.mode === 'auto' ? p.fields.map((/** @type {any} */ f) => ({ p, f })) : []));
  /** Algebra as the book prints it; the geometry answers stay as they were typed. @param {any} f @param {any} v @returns {any} */
  const drawn = (f, v) => { const x = isFx(f) ? nice(f, v) : ''; return x ? html`<span class="mq inline" title=${v} dangerouslySetInnerHTML=${{ __html: x }}></span>` : v == null ? '' : String(v) };
  /** @type {Place[]} */
  const places = fields.map((/** @type {any} */ { p, f }) => {
    const unit = f.unit === '°' ? '°' : f.unit ? ' ' + f.unit : '', say = (/** @type {any} */ r) => (r && !r.q.blank && r.ans[f.fid] ? r.ans[f.fid] + (f.unit === '°' ? '°' : '') : ''), mine = !!a?.parts?.[qid + '|0']?.right?.[f.fid], right = mine || !!one?.q.res?.[f.fid];
    const label = (p.part ? `(${p.part}) ` : '') + (f.label || '');
    return { id: f.fid, label: label ? h(Rich, { text: md(label), cls: 'inline' }) : t('答案', 'Answer'), name: label.replace(/[$\\{}]/g, ''), byParent: mine, his: drawn(f, say(one)), fix: !right && two ? drawn(f, say(two)) : '', key: isFx(f) ? drawn(f, f.vs ? f.vs.join(', ') : f.v) : (f.kind === 'set' ? f.vs.join(', ') : String(f.v)) + unit, res: right ? 'c' : one?.q.res?.[f.fid] === null ? 'wait' : 'w' };
  });
  const k = a ? `${a.id}-${qid}` : '', ink = x.work.ink || {}, photos = (x.work.photos || {})[k] || [], sol = x.solution, rel = a ? (a.rel == null ? !!x.state.autoRel : a.rel) : false;
  const hand = [...(ink[k + '.first'] ? [[k + '.first', two ? t('第一次', 'First') : '']] : []), ...(ink[k] || (a && a.inked && a.inked[qid]) ? [[k, ink[k + '.first'] ? t('订正后', 'After correction') : '']] : [])];
  const note = a?.notes?.[qid], tr = note?.tr || {}, ana = (x.analysis.q || {})[`${name}:${a?.id}:${qid}`], last = ana && ana.hist && ana.hist[ana.hist.length - 1];
  return {
    attempt: a ? a.id : '', many: a ? Object.keys(a.rounds[0].q).length : 0, needs: (sol?.rubric?.points || []).map((/** @type {any} */ p) => h(Rich, { text: md(typeof p === 'string' ? p : t(p.zh || p.en || '', p.en || p.zh || '')), cls: 'inline' })), places, text: ex ? h(Rich, { text: blocks(ex.b.b, {}) }) : '', seenSolution: !!(a && a.afterSol),
    work: hand.length || photos.length ? h(Work, { hand, photos: photos.map((/** @type {any} */ p) => `/api/math/work?book=${encodeURIComponent(name)}&kid=${encodeURIComponent(kid)}&file=${encodeURIComponent(p.f)}`) }) : null,
    marks: Array.from({ length: Math.min(n, 2) }, (_, r) => ({ now: eff(a, qid, r), mine: !!(a.marks && a.marks[qid + '|' + r]) })),
    // the main text is Chinese; when there was none the server put the first other language there
    note: note ? { zh: note.t === tr.en || note.t === tr.fr ? '' : note.t, en: tr.en || '', fr: tr.fr || '' } : {},
    cause: last && last.type !== 'unclear' ? { kind: last.type, step: t(`第 ${last.step} 步`, `Step ${last.step}`), error: tri(last, 'error'), should: tri(last, 'should') } : null,
    solution: sol?.b ? { text: h(Rich, { text: blocks(sol.b, {}, sol.figs) }), open: rel } : null,
    explain: sol?.explain?.text ? h(Rich, { text: mdLong(sol.explain.text) }) : null, open: !!sol?.explain?.share,
  };
}
/** @param {any} o @param {string} k @returns {import('./comment.js').Tri} */
const tri = (o, k) => ({ zh: o[k] || '', ...((o.tr || {})[k] || {}) });

/** @type {?Promise<any>} */
let exporter = null;
/** The ticked questions as one file, saved by the browser; made by math/know-export.js. @param {string} kid @param {string} name of the book @param {'pdf'|'zip'} what @param {{q:string, a:string, task:string}[]} list a: the attempt
 * @returns {Promise<{name:string, pdf:boolean}>} */
export async function handOut(kid, name, what, list) {
  const [b, x, more, points] = await Promise.all([book(name), getSheet(kid, name), getHandOut(kid, name), getJSON(`mathbooks/${name}/points.json`), engine()]);
  if (!exporter) { exporter = script('math/know-shim.js').then(() => script('math/know-export.js')); exporter.catch(() => { exporter = null }) }
  await exporter;
  Object.assign(S, { bookId: name, meta: b.meta, chs: b.chs, st: x.state, work: x.work, kid, keys: more.keys, ana: more.analysis, chN: b.meta.chapters[0].n }); INKS.clear();
  Object.assign(window, {
    qFields: (/** @type {string} */ id) => { const f = exBlock(id); return f ? f.b.parts.filter((/** @type {any} */ p) => p.mode === 'auto').flatMap((/** @type {any} */ p) => p.fields.map((/** @type {any} */ z) => ({ part: p.part, ...z }))) : [] },
    photoUrl: (/** @type {string} */ f) => `/api/math/work?book=${encodeURIComponent(name)}&kid=${encodeURIComponent(kid)}&file=${encodeURIComponent(f)}` });
  EX.pts = points.tags;
  if (what === 'zip') return anaExport(list);
  const c = await anaCollect(list), file = `math-questions-${c.data.created}.pdf`, a = document.createElement('a');
  a.href = URL.createObjectURL(await anaPdf(c)); a.download = file; a.click(); setTimeout(() => URL.revokeObjectURL(a.href), 60000);
  return { name: file, pdf: true };
}

/** @param {{hand:string[][], photos:string[]}} p */
function Work({ hand, photos }) {
  useEffect(() => { mountInks() }, [hand]);
  return html`${hand.map(([k, label]) => html`<div key=${k}>${label ? html`<div class="label">${label}</div>` : ''}<div dangerouslySetInnerHTML=${{ __html: inkHTML(k, false, '') }}></div></div>`)}
    ${photos.map(p => html`<img key=${p} class="figure" src=${p} alt=${t('孩子的草稿照片', 'Photo of the working')} />`)}`;
}
