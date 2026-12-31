// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* "Something is wrong here" (docs/book-finish.md, step 2): what the children and the parent have reported, each with the question as the site shows it beside the picture of the
   original book. #/reports?kid=[&st=fixed|fine]. Reports are of the books, not of a child: the list is the same for all children. */
import { h, html, useState } from './view.js';
import { t, day } from './text.js';
import { getBooks, getMathBooks, getWrong, setWrong } from './api.js';
import { link } from './nav.js';
import { Button, Choice, Empty, Failure, Loading, Note, useLoad } from './ui.js';
import { mathsText } from './maths.js';
import { frenchWhole } from './french.js';
import { index, src } from '../js/orig.js';

/** @typedef {import('./api.js').Wrong} Report */
/** @type {Record<string, () => string>} */
const STATE = { open: () => t('待处理', 'Open'), fixed: () => t('已改', 'Corrected'), fine: () => t('网站没错', 'The site is right') };

/** The question on the site and in the original book. @param {{r:Report, maths:boolean}} p */
function Both({ r, maths }) {
  const { o, error, reload } = useLoad(async () => { const [text, x] = await Promise.all([maths ? mathsText(r.book, r.q) : frenchWhole(r.book, r.q), index(r.book)]); return { text, pic: x.q[r.q], answers: (x.a || {})[r.q] || 0 } }, [r.id]);
  if (!o) return error ? h(Failure, { error, onRetry: reload }) : h(Loading, {});
  return html`<div class="two-col gap-top"><div><h3>${t('网站上的内容', 'On the site')}</h3><div class="q-text">${o.text || t('网站上找不到这道题。', 'The site does not have this question.')}</div></div>
    <div><h3>${t('原书截图', 'Original book')}</h3>${o.pic ? html`<img class="figure" src=${src(r.book, r.q)} alt=${t('原书里的这道题', 'This question in the original book')} />${o.pic.kid ? '' : html`<p class="small muted">${t('这张图可能带出答案，孩子看不到。', 'It may show an answer; the child does not see it.')}</p>`}` : html`<p class="muted">${t('这道题没有截图。', 'No picture of this question.')}</p>`}
      ${o.answers ? html`<details><summary>${t('原书的答案（只给你看）', 'The official answer (only for you)')}</summary>${Array.from({ length: o.answers }, (_, n) => html`<img class="figure" key=${n} src=${src(r.book, r.q, n)} alt=${t('原书的答案', 'The official answer')} />`)}</details>` : ''}</div></div>`;
}

/** @param {import('./app.js').PageProps} p */
export function ReportsPage({ kid, q, kids, overview }) {
  const { o, error, reload } = useLoad(async () => {
    const [r, b, m] = await Promise.all([getWrong(), getBooks(), getMathBooks()]);
    return { items: r.items, title: /** @type {Record<string, string>} */ (Object.fromEntries([...b, ...m].map((/** @type {any} */ x) => [x.id, x.title]))), maths: m.map((/** @type {any} */ x) => x.id) };
  }, []);
  const [busy, setBusy] = useState(''), [bad, setBad] = useState(false), [seen, setSeen] = useState(/** @type {string[]} */ ([]));
  if (!o) return html`<div class="card fill">${error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})}</div>`;
  const st = STATE[q.st] ? q.st : 'open', list = o.items.filter(r => r.state === st), who = (/** @type {Report} */ r) => (r.role === 'parent' ? t('你', 'you') : kids.find(k => k.id === r.who)?.name || t('以前的孩子账户', 'a former child account'));
  const put = async (/** @type {Report} */ r, /** @type {string} */ s) => { if (busy) return; setBusy(r.id); setBad(false); try { await setWrong(r.id, s); await reload(true) } catch { setBad(true) } setBusy('') };
  return html`<div class="card fill"><h1>${t('报错', 'Reports')}</h1><p class="muted">${t('孩子或你觉得网站上哪道题不对，就会出现在这里。处理这些不会改动作答和成绩。', 'Questions that a child or you found wrong on the site. Nothing here changes answers or marks.')}</p>
    ${h(Choice, { label: t('看哪些', 'Which'), value: st, onPick: v => { location.hash = link('reports', kid.id, { st: v === 'open' ? '' : v }) }, list: Object.keys(STATE).map(k => /** @type {[string, string]} */ ([k, `${STATE[k]()} ${o.items.filter(r => r.state === k).length}`])) })}
    ${bad ? h(Note, { kind: 'bad' }, t('没有保存，请重试。', 'Not saved. Try again.')) : ''}
    ${list.length ? list.map(r => { const open = seen.includes(r.id); return html`<section class="part" key=${r.id}><div class="row between"><h2><span lang="fr">${o.title[r.book] || r.book}</span> · ${r.q}</h2><span class="muted">${who(r)}，${day(r.at.slice(0, 10), overview.o?.today || '')}</span></div>
        ${r.text ? html`<p>“${r.text}”</p>` : html`<p class="muted">${t('没有写说明。', 'No words.')}</p>`}
        <div class="row">${h(Button, { pressed: open, onClick: () => setSeen(open ? seen.filter(i => i !== r.id) : [...seen, r.id]) }, open ? t('收起', 'Close') : t('对照原书', 'Compare with the book'))}
          ${Object.keys(STATE).filter(k => k !== st).map(k => h(Button, { key: k, kind: k === 'open' ? 'text' : 'edge', disabled: !!busy, onClick: () => put(r, k) }, k === 'open' ? t('退回待处理', 'Back to open') : STATE[k]()))}</div>
        ${open ? h(Both, { r, maths: o.maths.includes(r.book) }) : ''}</section>` })
      : h(Empty, { title: st === 'open' ? t('没有待处理的报错', 'No open report') : t('这里还没有', 'Nothing here yet') }, t('孩子在题目下面点“报错”，就会出现在这里。', 'A child reports with the button below a question.'))}</div>`;
}
