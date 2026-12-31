// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Settings, maths: reports that the parent gives the child as a PDF, and the figures of the book beside the originals (both were on the old maths page). */
import { h, html, useState } from './view.js';
import { t, comma, day } from './text.js';
import { addReport, deleteReport, getFigures, getMathBooks, getReports, showReport } from './api.js';
import { Button, Choice, Empty, Failure, Loading, Note, useLoad } from './ui.js';

const MAX = 40e6;      // the server takes no more (math.go)

/** One report. @param {{r:import('./api.js').Report, today?:string, busy:boolean, onShow:(on:boolean)=>void, onDelete:()=>void}} p */
function ReportRow({ r, today, busy, onShow, onDelete }) {
  const [ask, setAsk] = useState(false);
  return html`<div class="setting report"><a class="tap strong" href=${r.href} target="_blank" rel="noopener">${r.title || r.name}</a>
    <p class="muted">${[r.title ? r.name : '', day(r.at.slice(0, 10), today), r.hidden ? t('孩子看不到', 'hidden from the child') : t('孩子能看到', 'the child can see it')].filter(Boolean).join(comma())}</p>
    ${ask ? html`<div class="danger-box"><b class="strong wrong-text">${t('删除这份报告', 'Delete this report')}</b><p>${t('文件会从网站上删掉，不能恢复。只是不想让孩子看到，选“不给孩子看”就行。', 'The file is removed from the site and cannot be brought back. To keep it from the child only, hide it.')}</p>
      <div class="row">${h(Button, { kind: 'danger', disabled: busy, onClick: onDelete }, t('删除报告', 'Delete the report'))}${h(Button, { onClick: () => setAsk(false) }, t('不删除', 'Cancel'))}</div></div>`
    : html`<div class="row">${h(Button, { disabled: busy, onClick: () => onShow(r.hidden) }, r.hidden ? t('给孩子看', 'Show to the child') : t('不给孩子看', 'Hide from the child'))}${h(Button, { kind: 'text', disabled: busy, onClick: () => setAsk(true) }, t('删除…', 'Delete…'))}</div>`}</div>`;
}

/** @param {{kid:import('./api.js').Kid, today?:string, busy:boolean, run:import('./settings.js').Run}} p */
export function ReportsBlock({ kid, today, busy, run }) {
  const { o, error, reload } = useLoad(async () => { const [books, list] = await Promise.all([getMathBooks(), getReports(kid.id)]); return { books, list } }, [kid.id]);
  const [title, setTitle] = useState(''), [pick, setPick] = useState('');
  if (!o) return error ? h(Failure, { error, onRetry: reload }) : h(Loading, {});
  const book = pick || (o.books[0] || {}).id;
  const send = async (/** @type {any} */ e) => {
    const f = /** @type {File|undefined} */ (e.target.files[0]);
    e.target.value = '';
    if (!f) return;
    const good = await run(async () => {
      if (f.size > MAX) throw new Error(t('没有上传：文件超过 40 MB。', 'Not uploaded: the file is larger than 40 MB.'));
      if (await f.slice(0, 5).text() !== '%PDF-') throw new Error(t('没有上传：请选 PDF 文件。', 'Not uploaded: choose a PDF file.'));
      await addReport(kid.id, book, f, title.trim()); await reload(true);
    }, t(`已上传，${kid.name} 能看到。`, `Uploaded; ${kid.name} can see it.`));
    if (good) setTitle('');
  };
  return html`<h1>${t('分析报告', 'Reports')}</h1><p class="muted">${t(`把 Claude、其他 AI 或老师写的 PDF 交给 ${kid.name}。上传后孩子马上能在数学页面打开；不想让孩子看，再点“不给孩子看”。`, `Give ${kid.name} a PDF by Claude, another AI or a teacher. It can be opened on the maths page at once; hide it if you do not want that.`)}</p>
    <div class="setting"><h2>${t('上传一份', 'Upload one')}</h2>
      ${o.books.length > 1 ? h(Choice, { label: t('哪本书', 'Book'), value: book, onPick: setPick, list: o.books.map((/** @type {any} */ b) => /** @type {[string, string]} */ ([b.id, b.title])) }) : ''}
      <label class="field gap-top">${t('标题，可以不写', 'Title, optional')}<input class="input" type="text" maxlength="120" value=${title} onInput=${(/** @type {any} */ e) => setTitle(e.target.value)} /></label>
      <div class="row"><label class="btn btn-main filepick">${busy ? t('请稍等…', 'Working…') : t('选择 PDF 并上传', 'Choose a PDF and upload')}<input type="file" accept="application/pdf,.pdf" disabled=${busy || !book} onChange=${send} /></label></div></div>
    ${o.list.length ? o.list.map(r => h(ReportRow, { key: r.id, r, today, busy,
      onShow: on => { run(async () => { await showReport(kid.id, r.book, r.id, on); await reload(true) }, on ? t(`${kid.name} 能看到了。`, `${kid.name} can see it now.`) : t(`${kid.name} 看不到了。`, `Hidden from ${kid.name}.`)) },
      onDelete: () => { run(async () => { await deleteReport(kid.id, r.book, r.id); await reload(true) }, t('报告已删除。', 'The report is deleted.')) } }))
    : h(Empty, { title: t('还没有报告', 'No reports yet') }, t('上传以后会列在这里。', 'What you upload is listed here.'))}`;
}

/** Figures of one book. @param {{book:string}} p */
function Figures({ book }) {
  const { o, error, reload } = useLoad(() => getFigures(book), [book]), [all, setAll] = useState(false), [ch, setCh] = useState(0);
  if (!o) return error ? h(Failure, { error, onRetry: reload }) : h(Loading, {});
  const drawn = o.figs.filter(f => f.redrawn), n = ch || (o.chapters[0] || { n: 0 }).n, l = all ? o.figs.filter(f => f.ch === n) : drawn;
  return html`${h(Choice, { label: t('看哪些图', 'Which figures'), value: all ? 'all' : 'drawn', onPick: v => setAll(v === 'all'), list: [['drawn', t(`重画的 ${drawn.length} 张`, `Redrawn, ${drawn.length}`)], ['all', t('按章看全部', 'All, by chapter')]] })}
    ${all ? html`<label class="field gap-top">${t('章', 'Chapter')}<select class="input" value=${String(n)} onChange=${(/** @type {any} */ e) => setCh(+e.target.value)}>${o.chapters.map(c => html`<option key=${c.n} value=${String(c.n)}>${c.n}. ${c.title}</option>`)}</select></label>` : ''}
    ${l.length ? html`<div class="figs">${l.map(f => html`<div class="figpair" key=${f.id}><p><b class="strong">${f.id}</b> <span class="muted">${f.redrawn ? t(`重画，重合 ${f.fit}%`, `redrawn, overlay ${f.fit}%`) : t('用原书的图', 'the original is used')}</span></p>
      <div class="pair"><img loading="lazy" src=${f.orig} alt=${t(`原书的图 ${f.id}`, `Figure ${f.id} in the book`)} /><img loading="lazy" src=${f.shown} alt=${t(`网页上的图 ${f.id}`, `Figure ${f.id} on the page`)} /></div></div>`)}</div>` : h(Empty, { title: t('没有图', 'No figures') }, t('选别的章看看。', 'Choose another chapter.'))}`;
}
export function FigsBlock() {
  const { o, error, reload } = useLoad(getMathBooks, []), [pick, setPick] = useState('');
  if (!o) return error ? h(Failure, { error, onRetry: reload }) : h(Loading, {});
  const book = pick || (o[0] || {}).id;
  return html`<h1>${t('教材配图', 'Figures')}</h1><p class="muted">${t('左边是原书的图，右边是孩子看到的图。发现不对，按图号到书的文件里改。', 'Left: the figure in the book. Right: what the child sees. If one is wrong, correct it in the files of the book.')}</p>
    ${o.length > 1 ? h(Choice, { label: t('哪本书', 'Book'), value: book, onPick: setPick, list: o.map((/** @type {any} */ b) => /** @type {[string, string]} */ ([b.id, b.title])) }) : ''}${book ? h(Figures, { key: book, book }) : h(Note, { kind: 'wait' }, t('还没有数学书。', 'There is no maths book yet.'))}`;
}
