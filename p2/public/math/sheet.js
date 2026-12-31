// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* One page of exercises, the same for the child and the parent (phase 3, D-067): the question of the book, what the child answered at each try with ✓ or ✗ beside it,
   and the handwriting. The question comes from chNN.json through blocks() of math.js; there is no other place that draws it. Only strings are made here:
   kid.js and parent-v2/sheet.js put them on the page and then call drawViews. */

/** @typedef {{ink?:Record<string, any>, photos?:Record<string, {f:string}[]>}} Work */
/** Words around the answers. @typedef {{first:string, fix:(n:number)=>string, wait:string, right:string, half:string, wrong:string, empty:string, form:string}} Words */

/** @type {Words} */
export const EN = { first: 'Your answer', fix: n => (n > 1 ? 'Correction ' + n : 'Correction'), wait: 'Waiting for your parent', right: 'right', half: 'partly right', wrong: 'not right', empty: 'empty', form: 'right value, another form is asked for' };

/** ✓ ½ ✗, never the colour alone. @param {string} st @param {Words} w @param {boolean} [big] */
export const sign = (st, w, big) => { const s = { c: ['ok', '✓', w.right], p: ['half', '½', w.half], w: ['bad', '✗', w.wrong] }[st]; return s ? `<span class="sg ${s[0]}${big ? ' big' : ''}" role="img" aria-label="${esc(s[1] + ' ' + s[2])}">${s[1]}</span>` : st === 'pending' ? `<span class="sg-wait">${esc(w.wait)}</span>` : '' };

/** Number, stars and source. right: what stands at the end of the line. @param {any} b @param {string} right @param {string} [id] of the heading */
export const head = (b, right, id) => `<div class="kx-head"><h2${id ? ` id="${esc(id)}"` : ''}>Exercise ${esc(b.id)}${b.star ? `<span class="star" aria-label="harder">${'★'.repeat(b.star === true ? 1 : +b.star || 1)}</span>` : ''}</h2>${right}</div>${b.source ? `<p class="kx-src">Source: ${esc(b.source)}</p>` : ''}`;
/** The question itself; below it "Original page" and "Report" (js/orig.js). @param {any} b */
export const question = b => `<div class="kx-q">${blocks(b.b, {})}</div><q-orig book="${esc(S.bookId)}" q="${esc(b.id)}"></q-orig>`;

/** The typed answers of one try. res: which of them were right, null = without marks. @param {any} b @param {any} ans @param {any} res @param {Words} w @param {any} [hint] why a ✗: form = the value is right */
export function given(b, ans, res, w, hint) {
  const l = b.parts.filter((/** @type {any} */ p) => p.mode === 'auto' && p.fields && p.fields.length); if (!l.length) return '';
  return `<div class="gv">${l.map((/** @type {any} */ p) => `<div class="gp">${p.part ? `<span class="pl">(${esc(p.part)})</span>` : ''}${p.fields.map((/** @type {any} */ f) => {
    const v = String((ans || {})[f.fid] || '').trim(), drawn = f.kind === 'choice' ? '' : nice(f, v), L = f.kind === 'choice' ? f.choices || [] : [], at = L.indexOf(v);
    const rest = (/** @type {string[]} */ l) => l.map(c => `<span class="gvo">${esc(c)}</span>`).join('');      // the choices that were not taken, in their order around the one that was
    return `<span class="gf">${f.label ? `<span class="flab">${md(f.label)}${f.label.endsWith('?') || f.kind === 'choice' ? '' : ' ='}</span>` : ''}${at > 0 ? rest(L.slice(0, at)) : ''}<span class="gvv${v ? '' : ' none'}">${v ? (drawn ? drawn.replace(/^= /, '') : esc(v)) + (f.unit ? `<span class="gu">${f.unit === '°' ? '°' : ' ' + esc(f.unit)}</span>` : '') : esc(w.empty)}</span>${rest(L.slice(at + 1))}${res && f.fid in res ? sign(res[f.fid] === null ? 'pending' : res[f.fid] ? 'c' : 'w', w) : ''}${res && res[f.fid] === false && hint && hint[f.fid] === 'form' ? `<span class="gform">${esc(w.form)}</span>` : ''}</span>` }).join('')}</div>`).join('')}</div>`;
}

/** The board of try n (0 = first): its copy, or the open board as long as nothing was written after it. @param {any} a @param {string} q @param {number} n @param {Work} work */
export function boardOf(a, q, n, work) {
  const key = `${a.id}-${q}`, kept = key + (n ? '.n' + (n + 1) : '.first'), I = work.ink || {};
  return I[kept] ? kept : n === triesOf(a, q) - 1 && (I[key] || (a.inked && a.inked[q])) ? key : '';
}
/** A picture of a board; drawViews fills it. was: the board of the try before; when nothing new was written the picture is not shown twice. @param {string} key @param {string} [was] */
export const view = (key, was) => (key ? `<div class="hv" data-hv="${esc(key)}"${was ? ` data-was="${esc(was)}"` : ''}></div>` : '');
/** @param {string} key @param {Work} work */
export const photos = (key, work) => { const l = (work.photos || {})[key] || []; return l.length ? `<div class="photos">${l.map(p => `<img src="/api/math/work?${B()}&file=${encodeURIComponent(p.f)}" alt="Photo of the working" loading="lazy">`).join('')}</div>` : '' };

/** What was handed in at one try: the handwriting, the typed answers. @param {any} b @param {any} a @param {number} i @param {Work} work @param {Words} w */
export function oneTry(b, a, i, work, w) {
  const t = tryOf(a, b.id, i), key = boardOf(a, b.id, i, work);
  return view(key, i ? boardOf(a, b.id, i - 1, work) : '') + (i === triesOf(a, b.id) - 1 ? photos(`${a.id}-${b.id}`, work) : '') + given(b, t.ans, t.res, w, t.hint);
}
/** The first n tries, one below the other; the first ✗ stays. after: what stands below try i. @param {any} b @param {any} a @param {number} n @param {Work} work @param {Words} w @param {(i:number)=>string} after */
export function tries(b, a, n, work, w, after) {
  let o = '';
  for (let i = 0; i < n; i++) o += `<div class="tr${i ? ' fixed' : ''}" data-try="${i}"><div class="tr-h"><span>${esc(i ? w.fix(i) : w.first)}</span>${i || eff(a, b.id, 0) === 'pending' ? sign(eff(a, b.id, i), w, true) : ''}</div>${oneTry(b, a, i, work, w)}${after(i)}</div>`;
  return o;
}

/* ---------- the pictures of the boards ---------- */
/** @type {Map<string, Promise<any>>} */
const docs = new Map();
/** Read it again the next time (the child has written on it). @param {string} key */
export const forget = key => { docs.delete(key) };
export const forgetAll = () => docs.clear();
/** @param {string} key */
const doc = key => { if (!docs.has(key)) { const p = api(`/api/math/ink?${B()}&key=${encodeURIComponent(key)}`); docs.set(key, p); p.catch(() => docs.delete(key)) } return /** @type {Promise<any>} */ (docs.get(key)) };
/** @param {any} d */
const text = d => JSON.stringify([(d.strokes || []).map((/** @type {any} */ s) => [s.p, s.s]), d.text || '']);
/** @param {ParentNode} root */
export async function drawViews(root) {
  await Promise.all([...root.querySelectorAll('.hv[data-hv]')].map(async x => {
    const el = /** @type {HTMLElement} */ (x), key = el.dataset.hv || ''; if (el.dataset.done) return; el.dataset.done = '1';
    const open = INKS.get(key); let d = open && open.got ? open : null;
    if (!d) {
      try { d = await doc(key); if (el.dataset.was && text(await doc(el.dataset.was)) === text(d)) { el.hidden = true; return } } catch (e) { el.textContent = 'The handwriting cannot be loaded. Reload the page.'; el.classList.add('err'); return }
    }
    const S1 = d.strokes || []; let y = 0; for (const s of S1) for (let i = 1; i < s.p.length; i += 3) y = Math.max(y, s.p[i]);
    if (S1.length) {
      const SLICE = 3600, MAX_H = 36000, totalH = Math.ceil(y + 40), showH = Math.min(totalH, MAX_H), k = 1.5;
      for (let top = 0; top < showH; top += SLICE) {
        const h = Math.min(SLICE, showH - top);
        const c = document.createElement('canvas'); c.width = 1000 * k; c.height = Math.round(h * k); c.setAttribute('role', 'img'); c.setAttribute('aria-label', 'Handwriting');
        const g = c.getContext('2d');
        if (g) {
          const part = totalH <= SLICE ? S1 : S1.filter((/** @type {any} */ s) => {
            let minY = Infinity, maxY = -Infinity;
            for (let i = 1; i < s.p.length; i += 3) { const py = s.p[i]; if (py < minY) minY = py; if (py > maxY) maxY = py }
            return maxY >= top - 24 && minY <= top + h + 24;
          });
          g.scale(k, k); g.translate(0, -top); drawStrokes(g, part, 1);
        }
        el.append(c);
      }
      if (totalH > MAX_H) { const p = document.createElement('p'); p.className = 'hv-t'; p.textContent = 'Handwriting is very long; lower part omitted.'; el.append(p) }
    }
    if (d.text) { const p = document.createElement('p'); p.className = 'hv-t'; p.textContent = d.text; el.append(p) }
    if (!S1.length && !d.text) el.hidden = true;
  }));
}
