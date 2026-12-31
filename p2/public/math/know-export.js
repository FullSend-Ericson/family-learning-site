// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
'use strict';
/* "Export for analysis": a zip with questions.json, questions.pdf and the pictures. Made in the browser. Format: pipeline/math_src/ANALYSIS-FORMAT.md. No name of the child anywhere. */
const blobUrl = b => new Promise((ok, no) => { const r = new FileReader(); r.onload = () => ok(r.result); r.onerror = no; r.readAsDataURL(b) });
const canvasBlob = (c, t) => new Promise((ok, no) => c.toBlob(b => b ? ok(b) : no(new Error('picture')), t || 'image/png', .9));
async function loadImg(src) { const i = new Image(); i.src = src; await i.decode(); return i }
/* every figure as PNG: not all programs can read SVG */
async function figPng(src, w) { const i = await loadImg(src), k = Math.max(1, 900 / (i.naturalWidth || w || 300)), c = document.createElement('canvas'); c.width = Math.round((i.naturalWidth || w || 300) * k); c.height = Math.round((i.naturalHeight || 200) * k); const g = c.getContext('2d'); g.fillStyle = '#fff'; g.fillRect(0, 0, c.width, c.height); g.drawImage(i, 0, 0, c.width, c.height); return canvasBlob(c) }

/* list: [{q, a, task}] from the parent pages (format math-questions/2, with the task and the rubric); without it the old queue */
async function anaCollect(list) {
  const files = new Map(), out = [], qs = list ? list.map(x => [x.q, x]) : Object.entries(S.ana.q).filter(([, e]) => e.queued);
  const plain = async (bl, pre, figs, priv) => { // the blocks as text; LaTeX stays LaTeX
    let t = ''; for (const b of bl || []) {
      if (b.t === 'fig') { const src = figSrc(b.id, priv); if (!src) continue; const n = `img/${pre}-${b.id}.png`.replace(/[^\w./-]/g, '_'); if (!files.has(n)) { files.set(n, await figPng(src, b.w)); figs.push(n) } t += `[figure ${n}]\n` }
      else if (b.t === 'math') t += `$$${b.h}$$\n`; else if (b.items) t += b.items.map((x, i) => `${b.t === 'ol' ? i + 1 + '.' : '-'} ${x}`).join('\n') + '\n'; else if (b.b) t += await plain(b.b, pre, figs, priv); else if (b.h) t += b.h + '\n'
    } return t
  };
  for (const [q, e] of qs) {
    const f = exBlock(q), set = setOfQ(q), a = S.st.attempts.find(x => x.id === e.a); if (!f || !a || !a.rounds.length) continue;
    const figs = [], F = qFields(q), tg = S.ana.tags[q] || { main: [], more: [] }, sol = await api(`/api/math/esol?${B()}&qid=${encodeURIComponent(q)}`), deg = x => x.unit === '°' ? '°' : x.unit ? ' ' + x.unit : '', lab = x => (x.part ? `(${x.part}) ` : '') + (x.label ? x.label + (x.label.endsWith('?') ? ' ' : ' = ') : '');
    const ans = r => { const R = a.rounds[r]; if (!R || checksOf(a, q) <= r) return null; const v = (R.ans || {})[q] || {}, res = ((R.q || {})[q] || {}).res || {}; return F.map(x => `${lab(x)}${v[x.fid] ? v[x.fid] + deg(x) : '(blank)'} ${res[x.fid] ? '✓' : '✗'}`).join('; ') };
    const work = async (key, when) => { // everything written under one key
      const o = [], had = new Set(), add = async (k, w) => { const d = await inkImage(k); if (!d || had.has(d.img + d.text)) return; had.add(d.img + d.text); if (d.img) { const n = `img/${q}-work${files.size + 1}.png`; files.set(n, await (await fetch(d.img)).blob()); o.push({ file: n, kind: 'handwriting', when: w }) } if (d.text) o.push({ kind: 'typed', text: d.text, when: w }) };
      const I = S.work.ink || {}, r1 = a.rounds[0].at;
      if (when) await add(key, when); else if (I[key + '.first']) { await add(key + '.first', 'first marking'); if (checksOf(a, q) > 1) await add(key, 'maybe after correction') } else if (I[key]) await add(key, 'maybe after correction');
      for (const p of (S.work.photos || {})[key] || []) { const r = await fetch(photoUrl(p.f)); if (!r.ok) continue; const n = `img/${q}-photo${files.size + 1}.jpg`; files.set(n, await r.blob()); o.push({ file: n, kind: 'photo', when: when || (p.at <= r1 ? 'first marking' : 'maybe after correction') }) }
      return o
    };
    const pr = []; for (const p of (S.ana.practice || {})[q] || []) { const w = await work(p.key, 'practice'), R = p.rounds || []; if (!R.length && !w.length) continue; const l = R[R.length - 1]; pr.push({ answers: R.map(r => F.map((x, i) => `${lab(x)}${r.answers[i + 1] || '(blank)'}`).join('; ')).join(' → '), right: !!l && Object.values(l.res).every(x => x.m >= x.max), work: w }) }
    out.push({ id: `${S.bookId}:${e.a}:${q}`, q, ...(list ? { task: e.task, rubric: ((sol.rubric || {}).points || []).map(p => p.zh || p) } : {}), place: `Chapter ${set.ch} · ${set.title}`, question: await plain(f.b.b, q, figs), solution: await plain(sol.b, q + '-solution', figs, sol.figs), rightAnswer: F.map(x => { const k = S.keys[q].parts.flatMap(p => p.fields || []).find(y => y.fid === x.fid) || {}; return lab(x) + (k.kind === 'set' ? (k.vs || []).join(', ') : k.v) + deg(x) }).join('; '), childAnswers: F.length || !list ? { first: ans(0), corrected: ans(1) } : { first: null, corrected: null }, mainPoints: tg.main, secondaryPoints: tg.more, work: await work(`${e.a}-${q}`), practice: pr, figures: figs });
  }
  if (!out.length) throw new Error(zP('There is nothing to export.', '没有可导出的题。'));
  const points = Object.entries(EX.pts).filter(([, t]) => t.parent).map(([id, t]) => ({ id, n: t.n || '', en: t.en, zh: t.zh }));
  return { files, data: { format: list ? 'math-questions/2' : 'math-questions/1', book: S.meta.title, created: new Date().toISOString().slice(0, 10), points, questions: out } };
}

/* ---------- PDF: the page draws each question, as a picture, on A4 sheets ---------- */
async function pageCss() { // the KaTeX style with its fonts inside, because a picture cannot load anything
  if (pageCss.css) return pageCss.css; let t = await (await fetch('lib/katex/katex.min.css')).text(); const F = [...new Set([...t.matchAll(/url\(([^)]+\.woff2)\)/g)].map(m => m[1]))];
  for (const f of F) { const r = await fetch('lib/katex/' + f.replace(/["']/g, '')); if (r.ok) t = t.split(`url(${f})`).join(`url(${await blobUrl(await r.blob())})`) }
  t = t.replace(/,url\([^)d]+\.(woff|ttf)\) format\("[^"]+"\)/g, '');
  return pageCss.css = t + '.xp{width:760px;padding:4px 10px;box-sizing:border-box;background:#fff;color:#000;font:17px/1.5 Georgia,"Songti SC",serif}.xp>*{margin:0 0 10px;display:flow-root}.xp h1{font:700 22px/1.2 sans-serif}.xp h4{font:700 13px/1.2 sans-serif;color:#555;margin:14px 0 4px;text-transform:uppercase}.xp p{margin:0 0 8px}.xp img{display:block;max-width:100%;max-height:980px;margin:4px auto}.xp figure{margin:0}.xp .math-d{text-align:center;margin:8px 0}';
}
async function drawHtml(html) {
  const css = await pageCss(), host = document.createElement('div'); host.style.cssText = 'position:fixed;left:-9999px;top:0;width:760px'; host.innerHTML = `<style>${css}</style><div class="xp">${html}</div>`; document.body.appendChild(host);
  try {
    await document.fonts.ready; const el = host.querySelector('.xp'); await Promise.all([...el.querySelectorAll('img')].map(i => i.decode().catch(() => 0)));
    const H = Math.ceil(el.getBoundingClientRect().height), top = el.getBoundingClientRect().top, cuts = [...el.children].map(x => Math.floor(x.getBoundingClientRect().top - top)), left = el.getBoundingClientRect().left, pics = [...el.querySelectorAll('img')].map(i => [i, i.getBoundingClientRect()]);
    const xml = new XMLSerializer().serializeToString(el), svg = `<svg xmlns="http://www.w3.org/2000/svg" width="760" height="${H}"><foreignObject width="760" height="${H}"><style xmlns="http://www.w3.org/1999/xhtml">${css.replace(/&/g, '&amp;').replace(/</g, '&lt;')}</style>${xml}</foreignObject></svg>`;
    const im = await loadImg('data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg)); await new Promise(r => setTimeout(r, 120)); // Safari needs a moment for the fonts and pictures inside
    const k = 2, c = document.createElement('canvas'); c.width = 760 * k; c.height = H * k; const g = c.getContext('2d'); g.fillStyle = '#fff'; g.fillRect(0, 0, c.width, c.height); g.drawImage(im, 0, 0, c.width, c.height); g.drawImage(im, 0, 0, c.width, c.height);
    for (const [i, r] of pics) if (i.naturalWidth) g.drawImage(i, (r.left - left) * k, (r.top - top) * k, r.width * k, r.height * k); // WebKit leaves out large pictures inside the SVG: here they are drawn for certain
    c.toDataURL('image/jpeg', .1);
    return { c, k, H, cuts };
  } finally { host.remove() }
}
async function anaPdf(x) {
  if (!window.jspdf) await new Promise((ok, no) => { const s = document.createElement('script'); s.src = 'lib/jspdf.umd.min.js'; s.onload = ok; s.onerror = () => no(new Error('jspdf')); document.head.appendChild(s) });
  const pdf = new jspdf.jsPDF({ unit: 'pt', format: 'a4', compress: true }), M = 34, W = 595 - 2 * M, s = W / 760, PH = Math.floor((842 - 2 * M) / s); let first = true;
  const url = new Map(); for (const [n, b] of x.files) url.set(n, await blobUrl(b));
  const text = t => t.trim().split('\n').map(l => { const m = /^\[figure (.+)\]$/.exec(l); return m ? `<div><img src="${url.get(m[1])}" style="width:min(340px,100%)"/></div>` : `<div>${md(l)}</div>` }).join(''), name = p => { const t = EX.pts[p] || {}; return esc(`${t.n || ''} ${t.en} ${t.zh}`) }, lab = { handwriting: 'handwriting', photo: 'photo', typed: 'typed' };
  const work = L => L.map(w => `<h4>Working (${lab[w.kind]}, ${w.when})</h4>` + (w.file ? `<div><img src="${url.get(w.file)}"/></div>` : `<div>${esc(w.text).replace(/\n/g, '<br/>')}</div>`)).join('');
  for (const q of x.data.questions) {
    const { c, k, H, cuts } = await drawHtml(`<h1>${esc(q.q)} <small>${esc(q.place)}</small></h1><div>id: ${esc(q.id)}${q.task ? ` · task: ${q.task}` : ''}</div><h4>Question</h4>${text(q.question)}${q.childAnswers.first ? `<h4>Child's answers</h4><div>first: ${md(q.childAnswers.first)}</div>` : ''}${q.childAnswers.corrected ? `<div>corrected: ${md(q.childAnswers.corrected)}</div>` : ''}${work(q.work)}${q.practice.map(p => `<h4>Practised again</h4><div>${md(p.answers)} ${p.right ? '✓' : '✗'}</div>${work(p.work)}`).join('')}${q.rightAnswer ? `<h4>Right answer</h4><div>${md(q.rightAnswer)}</div>` : ''}<h4>Official solution</h4>${text(q.solution)}${(q.rubric || []).length ? `<h4>A full answer needs</h4>${q.rubric.map((r, i) => `<div>${i + 1}. ${md(r)}</div>`).join('')}` : ''}<h4>Points</h4><div>main: ${q.mainPoints.map(name).join(' · ')}</div><div>secondary: ${q.secondaryPoints.map(name).join(' · ') || '–'}</div>`);
    for (let y = 0; y < H;) { let e = Math.min(H, y + PH); if (e < H) { const b = cuts.filter(v => v > y + 60 && v <= e).pop(); if (b) e = b } const p = document.createElement('canvas'); p.width = c.width; p.height = (e - y) * k; p.getContext('2d').drawImage(c, 0, -y * k); if (!first) pdf.addPage(); first = false; pdf.addImage(p.toDataURL('image/jpeg', .85), 'JPEG', M, M, W, (e - y) * s); y = e }
  }
  return pdf.output('blob');
}

/* ---------- zip without compression ---------- */
async function makeZip(L) {
  const T = makeZip.t || (makeZip.t = Array.from({ length: 256 }, (_, n) => { for (let k = 0; k < 8; k++) n = n & 1 ? 0xEDB88320 ^ (n >>> 1) : n >>> 1; return n >>> 0 })), crc = a => { let c = 0xFFFFFFFF; for (const b of a) c = T[(c ^ b) & 255] ^ (c >>> 8); return (c ^ 0xFFFFFFFF) >>> 0 }, enc = new TextEncoder(), out = [], dir = []; let at = 0;
  const num = L => { const b = new DataView(new ArrayBuffer(L.reduce((s, [, n]) => s + n, 0))); let p = 0; for (const [v, n] of L) { n === 4 ? b.setUint32(p, v, true) : b.setUint16(p, v, true); p += n } return new Uint8Array(b.buffer) };
  for (const [name, blob] of L) { const n = enc.encode(name), a = new Uint8Array(await blob.arrayBuffer()), c = crc(a), h = [[20, 2], [0x0800, 2], [0, 2], [0, 2], [33, 2], [c, 4], [a.length, 4], [a.length, 4], [n.length, 2], [0, 2]]; out.push(num([[0x04034b50, 4], ...h]), n, a); dir.push(num([[0x02014b50, 4], [20, 2], ...h, [0, 2], [0, 2], [0, 2], [0, 4], [at, 4]]), n); at += 30 + n.length + a.length }
  const size = dir.reduce((s, x) => s + x.length, 0); return new Blob([...out, ...dir, num([[0x06054b50, 4], [0, 2], [0, 2], [L.length, 2], [L.length, 2], [size, 4], [at, 4], [0, 2]])], { type: 'application/zip' });
}
async function anaExport(list) {
  const x = await anaCollect(list); let pdf = null; try { pdf = await anaPdf(x) } catch (e) { console.warn('pdf', e) }
  const L = [['questions.json', new Blob([JSON.stringify(x.data, null, 1)])]]; if (pdf) L.push(['questions.pdf', pdf]); for (const f of x.files) L.push(f);
  const name = `math-questions-${x.data.created}.zip`, a = document.createElement('a'); a.href = URL.createObjectURL(await makeZip(L)); a.download = name; a.click(); setTimeout(() => URL.revokeObjectURL(a.href), 60000); return { name, pdf: !!pdf };
}
