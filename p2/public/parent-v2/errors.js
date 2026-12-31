// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Mistakes (docs/parent-v2/Errors3): the points that go wrong again, where the mistakes are and why; one point with its questions and practice.
   #/errors?kid=  [s=ma|fr]  [tag=<point> | g=<group> | cause=slip&s=ma]  [open=<question>] */
import { h, html, useState, useEffect } from './view.js';
import { t, one, comma, day, pct, result, subject, name } from './text.js';
import { getCause, getErrors, getPoint, mixed, setPractice, dropTask, taskBack } from './api.js';
import { link } from './nav.js';
import { Back, Bar, Button, Dots, Drawer, Empty, Failure, LinkButton, Loading, Note, SubjectTag, Tabs, useLoad, fit } from './ui.js';
import { pointName } from './maps.js';
import { Questions, lines, questionName } from './progress.js';
import { causeName } from './question.js';
import { Causes, ChoosePractice } from './causes.js';
import { loadMaths, mathsText } from './maths.js';
import { frenchText, loadFrench } from './french.js';

/** @typedef {import('./api.js').Point} Point */
/** @typedef {import('./api.js').Row} Row */
/** @typedef {import('./api.js').ErrorGroup & {s:string}} Group */
/** @typedef {Point & {s:string}} SPoint */
const MAX = 15;   // the server takes no more in one practice (know.go retryMax)

/** @type {Record<string, [string, string]>} */
export const FRENCH = { 'g.': ['语法', 'Grammar'], 'v.': ['词汇', 'Vocabulary'], 's.': ['听说读写', 'Skills'] };
/** @param {Group} g */
export const groupName = g => {
  if (!g.id) return t('没有归到知识点', 'No point known');
  if (g.s === 'fr') { const [zh, en] = FRENCH[g.id] || [g.id, g.id]; return name(zh, en) }
  const zh = g.zh || g.en || g.id, en = g.en || g.zh || g.id;
  return g.no ? name(`第 ${g.no} 章 ${zh}`, en, `Chapter ${g.no} ${en}`) : name(zh, en);
};
/** @param {SPoint} p @param {Group[]} groups */
const under = (p, groups) => { const g = groups.find(x => x.s === p.s && x.id === p.group); return g && p.group !== p.tag ? groupName(g) : '' };
const rate = (/** @type {Point} */ p) => (p.againN ? p.againWrong / p.againN : 0), percent = (/** @type {number} */ x) => Math.round(100 * x) + '%';

/** @param {{list:SPoint[], groups:Group[], kid:string, again?:boolean}} p again = with the numbers after the first mistake */
function Points({ list, groups, kid, again }) {
  return html`<div class="scroll" ref=${fit}><table class="t mid points"><thead><tr><th scope="col">${t('知识点', 'Point')}</th><th scope="col">${again ? t('又错比率', 'Wrong again') : t('第一次正确率', 'Right the first time')}</th>
    <th scope="col">${again ? t('又错题数', 'Questions') : t('错题数', 'Mistakes')}</th><th scope="col">${t('每题对错，按时间', 'Each answer, by time')}</th><th scope="col"></th></tr></thead>
    <tbody>${list.map(p => html`<tr key=${p.s + p.tag}><th scope="row"><span class="row">${h(SubjectTag, { s: p.s })}<span class="grow"><a class="name" href=${link('errors', kid, { s: p.s, tag: p.tag })}>${pointName(p)}</a><span data-one class="block small muted">${under(p, groups)}</span></span></span></th>
      <td>${again ? html`<span class="rate"><b class="strong">${percent(rate(p))}</b>${h(Bar, { part: rate(p), again: true })}</span>` : html`<b class="strong">${pct(p.pct)}</b>`}</td>
      <td class="nowrap">${again ? `${p.againWrong} / ${p.againN}` : `${p.wrong} / ${p.n}`}</td>
      <td>${h(Dots, { list: p.seq })}${p.better === null ? '' : html`<span class="block small muted">${p.better ? t('最近在好转', 'Better lately') : t('最近还没好转', 'Not better yet')}</span>`}</td>
      <td class="end">${h(LinkButton, { href: link('errors', kid, { s: p.s, tag: p.tag }), label: t(`看“${pointName(p)}”的错题`, `Mistakes: ${pointName(p)}`) }, t('看错题', 'Show'))}</td></tr>`)}</tbody></table></div>`;
}

const rowId = (/** @type {Row} */ r) => [r.book, r.ex, r.n || ''].join('|');
/** The questions that can be practised, with their text, for the drawer. @param {import('./api.js').PointRows} o @param {string} s @param {string} today */
function choices(o, s, today) {
  const first = Object.fromEntries(o.rows.filter(r => r.kind === 'first').map(r => [rowId(r), r]));
  return o.can.map(x => first[x]).filter(Boolean).map(r => ({ id: rowId(r), src: day(r.day, today) + comma() + questionName(r) + (s === 'fr' && r.n ? comma() + t(`第 ${r.n} 题`, `item ${r.n}`) : ''), res: r.res, tags: r.points, taken: o.taken.includes(rowId(r)),
    text: h(Text, { id: rowId(r), ask: () => (s === 'ma' ? mathsText(r.book, r.ex) : frenchText(r.book, r.ex, r.n || '')) }) }));
}
/** Questions of several points in one practice. @param {{kid:string, s:string, today:string, points:SPoint[], onClose:()=>void, onDone:()=>void}} p */
function Mixed({ kid, s, today, points, onClose, onDone }) {
  const tag = mixed(s), { o, error, reload } = useLoad(() => getPoint(kid, s, tag), [kid, s]), [busy, setBusy] = useState(false), [bad, setBad] = useState(''), title = t('自己挑题重练', 'Choose questions');
  if (!o) return h(Drawer, { title, onClose }, error ? h(Failure, { error, onRetry: reload }) : h(Loading, {}));
  const list = choices(o, s, today), has = new Set(list.flatMap(x => x.tags));
  if (!list.length) return h(Drawer, { title, onClose }, h(Empty, { title: t('现在没有能重练的题', 'Nothing to practise now') }, o.open ? t(`有 ${o.open} 题孩子还没订正完，做完以后才能重练。`, `${o.open} are not corrected yet; they can be practised afterwards.`) : t('孩子做错的题会列在这里。', 'The mistakes will be listed here.')));
  const send = async (/** @type {string[]} */ ids, /** @type {string} */ due) => {
    if (busy) return;
    setBusy(true); setBad('');
    try { await setPractice(kid, tag, ids, due); onDone() } catch (e) { setBad(/** @type {import('./api.js').ApiError} */ (e).status === 409 ? t('有的题已经安排过，还没做完。', 'Some of them are set already.') : t('没有保存，请重试。', 'Not saved. Try again.')); reload(true).catch(() => { }) }
    setBusy(false);
  };
  return h(ChoosePractice, { point: subject(s), list, max: MAX, busy, bad, today, points: points.filter(p => p.s === s && has.has(p.tag)).map(p => /** @type {[string, string]} */ ([p.tag, pointName(p)])), onSend: send, onClose });
}

/** @param {{kid:string, name:string, s:string, g?:string, today:string, ver:number}} p */
function All({ kid, name, s, g, today, ver }) {
  const [mix, setMix] = useState(''), [sent, setSent] = useState(false);
  const want = s ? [s] : ['ma', 'fr'], { o, error, reload } = useLoad(() => Promise.all(want.map(async x => ({ s: x, e: await getErrors(kid, x) }))), [kid, s, ver]);
  if (!o) return error ? h(Failure, { error, onRetry: reload }) : h(Loading, {});
  const points = /** @type {SPoint[]} */ (o.flatMap(x => x.e.points.map(p => ({ ...p, s: x.s })))), groups = o.flatMap(x => x.e.groups.map(y => ({ ...y, s: x.s }))).sort((a, b) => b.wrong - a.wrong);
  const min = o[0].e.min, total = o.reduce((a, x) => a + x.e.wrong, 0), again = points.filter(p => p.ranked && p.againN >= min && p.againWrong > 0).sort((a, b) => rate(b) - rate(a)), ma = o.find(x => x.s === 'ma');
  const damaged = o.reduce((a, x) => Math.max(a, x.e.damaged), 0);
  if (g) {
    const cur = groups.find(x => x.id === g), l = points.filter(p => p.group === g && p.wrong > 0 && (p.tag !== g || !points.some(z => z.group === g && z.tag !== g && z.wrong > 0)));
    return html`${h(Back, { href: link('errors', kid, { s: s }) }, t('全部错题', 'All mistakes'))}<h1>${cur ? groupName(cur) : g}</h1>
      <p class="muted">${t(`错 ${cur ? cur.wrong : 0} 题。一道题可以属于几个知识点。`, `${cur ? cur.wrong : 0} mistakes. A question can belong to several points.`)}</p>${h(Points, { list: l, groups, kid })}`;
  }
  return html`<div class="row between"><h1>${t('错题', 'Mistakes')}</h1><div class="row">${ma && ma.e.wrong ? h(LinkButton, { href: link('grade', kid, { s: 'ma', t: 'w' }) }, t('让 AI 讲解错题', 'Explanations by the AI')) : ''}${o.filter(x => x.e.wrong).map(x => h(Button, { key: x.s, onClick: () => { setSent(false); setMix(x.s) } }, t('自己挑题重练', 'Choose questions') + (s ? '' : one('：', ': ') + subject(x.s))))}</div></div>
    ${sent ? h(Note, { kind: 'ok' }, html`${t('已安排，孩子会在首页看到。', 'Set; the child sees it on the home page.')} ${h(LinkButton, { href: link('practice', kid) }, t('看任务', 'Show tasks'))}`) : ''}
    ${mix ? h(Mixed, { key: mix, kid, s: mix, today, points, onClose: () => setMix(''), onDone: () => { setMix(''); setSent(true) } }) : ''}
    ${h(Tabs, { label: t('科目', 'Subject'), value: s, onPick: v => { location.hash = link('errors', kid, { s: v }) }, list: [['', t('全部', 'All')], ['ma', t('数学', 'Maths')], ['fr', t('法语', 'French')]] })}
    ${damaged ? h(Note, { kind: 'bad' }, t(`有 ${damaged} 个文件读不出来，下面的数字不全。`, `${damaged} files cannot be read; the numbers are not complete.`)) : ''}
    ${!total ? h(Empty, { title: t('还没有错题', 'No mistakes yet') }, t(`${name} 做题以后，错题会按知识点列在这里。一个知识点做满 ${min} 题后开始统计。`, `The mistakes will be listed here by point, once a point has ${min} questions.`)) : html`
    <h2 class="gap-top">${t('反复错的知识点', 'Wrong again and again')}</h2><p class="muted">${t('第一次错以后，再做这个知识点的题，又错了多少', 'After the first mistake: how many of the next questions were wrong')}</p>
    ${again.length ? html`${h(Points, { list: again, groups, kid, again: true })}<div class="legend"><span><i class="dot-w dot"></i>${result('w')}</span><span><i class="dot-p dot"></i>${result('p')}</span><span><i class="dot"></i>${result('c')}</span></div>`
      : html`<p class="gap-small">${t(`现在没有。一个知识点错过以后，再做满 ${min} 题还有错的，会列在这里。`, `None now. A point is listed when there are mistakes in ${min} or more questions after the first one.`)}</p>`}
    <h2 class="gap-top">${t('全部错题分布', 'Where the mistakes are')}</h2><p class="muted">${t(`共错 ${total} 题`, `${total} mistakes`)}${comma()}${t(`${percent(groups[0].wrong / total)} 在“${groupName(groups[0])}”`, `${percent(groups[0].wrong / total)} in ${groupName(groups[0])}`)}</p>
    <div class="stack gap-small">${groups.map(x => html`<div class="dist wide" key=${x.s + x.id}><span>${x.id ? html`<a href=${link('errors', kid, { s: x.s, g: x.id })}>${groupName(x)}</a>` : groupName(x)}</span>${h(Bar, { part: x.wrong / groups[0].wrong })}<span><b class="strong">${x.wrong}</b>${one(' 题', '')}${comma()}${percent(x.wrong / total)}</span></div>`)}</div>
    ${ma && ma.e.wrong ? h(Causes, { causes: ma.e.causes, unknown: ma.e.unknown, onPick: k => { location.hash = link('errors', kid, { s: 'ma', cause: k }) } }) : ''}`}`;
}

/** The mistakes with one reason. @param {{kid:string, cause:string, today:string, ver:number}} p */
function ByCause({ kid, cause, today, ver }) {
  const { o, error, reload } = useLoad(() => getCause(kid, 'ma', cause), [kid, cause, ver]);
  return html`${h(Back, { href: link('errors', kid, { s: 'ma' }) }, t('全部错题', 'All mistakes'))}<h1>${causeName(cause)}</h1>
    ${!o ? (error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})) : h(Questions, { rows: o.rows, kid, q: { s: 'ma', cause }, today, page: 'errors' })}`;
}

/** What the confirmed analyses say, on the marking page. @param {{kid:string, today:string, ver:number}} p */
export function Analyses({ kid, today, ver }) {
  const { o, error, reload } = useLoad(async () => { const e = await getErrors(kid, 'ma'), l = await Promise.all(Object.keys(e.causes).filter(k => e.causes[k]).map(async k => ({ k, rows: (await getCause(kid, 'ma', k)).rows }))); return { e, l } }, [kid, ver]);
  if (!o) return error ? h(Failure, { error, onRetry: reload }) : h(Loading, {});
  if (!o.l.length) return h(Empty, { title: t('还没有分析过错题', 'No analyses yet') }, t('在“数学”里勾选错题交给 AI，确认以后，错在哪里会汇总在这里。', 'Tick wrong questions under Maths, hand them to the AI and confirm: the reasons are put together here.'));
  return html`${h(Causes, { causes: o.e.causes, unknown: o.e.unknown, onPick: k => { location.hash = link('errors', kid, { s: 'ma', cause: k }) } })}
    ${o.l.map(x => html`<section key=${x.k}><h2 class="gap-top">${causeName(x.k)}</h2>${h(Questions, { rows: x.rows, kid, q: { s: 'rep' }, today, page: 'grade' })}</section>`)}`;
}

/** Loads what a list shows, when it is shown. @param {{ask:()=>Promise<any>, id:string}} p */
function Text({ ask, id }) {
  const { o, error } = useLoad(ask, [id]);
  return o === undefined ? html`<span class="muted">${error ? t('题目没有载入', 'The question is not loaded') : t('正在载入…', 'Loading…')}</span>` : o;
}
/** One mistake: question, the child's answer, the right answer. @param {{r:Row, s:string, tag:string, kid:string, today:string, ver:number}} p */
function Wrong({ r, s, tag, kid, today, ver }) {
  const { o, error, reload } = useLoad(async () => (s === 'ma' ? loadMaths(kid, r, r.book) : loadFrench(kid, r.ex, r.book, 'first', r.n || '')), [kid, r.book, r.ex, r.n, ver]), fr = s === 'fr' ? 'fr' : undefined;
  return html`<article class="wrong"><div class="row between"><a href=${link('errors', kid, { s, tag, open: [s, r.book, r.ex].join('|') })}><b>${questionName(r)}${s === 'fr' && r.n ? comma() + t(`第 ${r.n} 题`, `item ${r.n}`) : ''}</b></a><span class="muted">${day(r.day, today)}</span></div>
    ${!o ? (error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})) : html`<div class="q-text">${o.text}</div>
      ${o.places.length ? o.places.map(p => html`<div class="two-col" key=${p.id}><div><div class="label">${o.places.length > 1 ? html`${p.label} ` : ''}${t('孩子的答案', 'Answer')}</div><div class=${'answer res-' + p.res} lang=${fr}>${p.his || t('（空着）', '(empty)')}</div></div>
        <div><div class="label">${t('正确答案', 'Right answer')}</div><div class="answer" lang=${fr}>${p.key}</div></div></div>`) : html`<p class="muted">${t('这道题是手写的，点题号看孩子写的。', 'Written by hand: open the question to see the working.')}</p>`}`}</article>`;
}

/** from: 'points' = opened there, Back goes there @param {{kid:string, s:string, tag:string, today:string, ver:number, from?:string}} p */
function OnePoint({ kid, s, tag, today, ver, from }) {
  const { o, error, reload } = useLoad(() => getPoint(kid, s, tag), [kid, s, tag, ver]), [max, setMax] = useState(3), [choose, setChoose] = useState(false), [busy, setBusy] = useState(false), [bad, setBad] = useState(''), [off, setOff] = useState('');
  useEffect(() => { setMax(3) }, [tag]);
  const back = h(Back, { href: from === 'points' ? link('points', kid, { s, at: tag }) : link('errors', kid, { s }) }, t('全部知识点', 'All points'));
  if (!o) return html`${back}${error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})}`;
  const p = o.point, id = rowId, first = Object.fromEntries(o.rows.filter(r => r.kind === 'first').map(r => [id(r), r])), list = o.wrong.map(x => first[x]).filter(Boolean);
  /** @param {() => Promise<any>} f */
  const run = async f => {
    if (busy) return;
    setBusy(true); setBad(''); setOff('');
    try { await f(); setChoose(false); await reload(true).catch(() => { }) } catch (e) { const x = /** @type {import('./api.js').ApiError} */ (e); setBad(x.status === 409 ? t('这个知识点已经有一组重练没做完。', 'A practice of this point is not finished yet.') : t('没有保存，请重试。', 'Not saved. Try again.')) }
    setBusy(false);
  };
  const can = choices(o, s, today);
  return html`${back}<div class="row between top"><div><h1>${p ? pointName(p) : tag}</h1>
      ${p ? html`<p class="muted">${p.againN ? html`${t('又错', 'Wrong again')} <b class="strong ink">${percent(rate(p))}</b>${one('（', ' (')}${p.againWrong} / ${p.againN}${one('）', ')')}${comma()}` : ''}${t('第一次正确率', 'right the first time')} <b class="strong ink">${pct(p.pct)}</b>${one('（', ' (')}${p.n - p.wrong} / ${p.n}${one('）', ')')}</p>${h(Dots, { list: p.seq })}` : ''}</div>
      <div>${o.busy ? html`<div class="row" role="status"><b class="res-c">${t('已安排重练，还没做完', 'Practice is set, not finished')}</b>${h(Button, { disabled: busy, onClick: () => run(async () => { await dropTask(kid, o.busy); setOff(o.busy) }) }, t('取消', 'Remove'))}</div>`
        : h(Button, { kind: 'main', disabled: busy || !can.length, onClick: () => setChoose(true) }, t('安排重练', 'Set practice'))}${s === 'ma' && list.length ? html` ${h(LinkButton, { href: link('grade', kid, { s: 'ma', b: list[0].book, t: 'w', tag }) }, t('让 AI 讲解错题', 'Explanations by the AI'))}` : ''}</div></div>
    ${o.weeks.length > 1 ? html`<details><summary>${t('每周的正确率', 'Week by week')}</summary><table class="gaps weeks"><thead><tr><th scope="col">${t('从星期一起', 'Week from')}</th><th scope="col">${t('新做的题', 'New questions')}</th><th scope="col">${t('第一次正确率', 'Right the first time')}</th></tr></thead><tbody>${o.weeks.slice(-12).map(w =>
      html`<tr key=${w.week}><th scope="row">${day(w.week, today)}</th><td>${w.n}</td><td><span class="rate"><span>${pct(w.pct)}</span>${h(Bar, { part: w.pct / 100 })}</span></td></tr>`)}</tbody></table></details>` : ''}
    ${bad ? h(Note, { kind: 'bad' }, bad) : ''}${off ? h(Note, { kind: 'ok' }, html`${t('重练已取消。', 'The practice is removed.')} ${h(Button, { disabled: busy, onClick: () => run(() => taskBack(kid, off)) }, t('撤销', 'Undo'))}`) : ''}
    ${!o.busy && !can.length && list.length ? html`<p class="small muted">${o.open ? t(`有 ${o.open} 题孩子还没订正完，做完以后才能重练。`, `${o.open} are not corrected yet; they can be practised afterwards.`) : t('这里没有能在网页上重练的题（例如手写的证明题）。', 'None of these can be practised on the page (a proof by hand, for example).')}</p>` : ''}
    ${list.length ? '' : h(Empty, { title: t('这个知识点没有错题', 'No mistakes here') }, t('第一次就做错的题会列在这里。', 'Questions that were wrong the first time are listed here.'))}
    ${list.slice(0, max).map(r => h(Wrong, { key: id(r), r, s, tag, kid, today, ver }))}
    ${list.length > max ? html`<div class="gap-top">${h(Button, { onClick: () => setMax(max + 10) }, t(`再显示一些，还有 ${list.length - max} 题`, `Show more, ${list.length - max} left`))}</div>` : ''}
    ${choose && p ? h(ChoosePractice, { point: pointName(p), list: can, max: MAX, busy, today, onSend: (ids, due) => run(() => setPractice(kid, tag, ids, due)), onClose: () => setChoose(false) }) : ''}`;
}

/** @param {import('./app.js').PageProps} p */
export function ErrorsPage({ kid, q, overview, ver }) {
  const today = overview.o?.today || '', s = q.s === 'ma' || q.s === 'fr' ? q.s : '';
  return html`<div class="card fill">${q.tag ? h(OnePoint, { from: q.from, key: q.tag, kid: kid.id, s: q.tag.startsWith('m.') ? 'ma' : 'fr', tag: q.tag, today, ver }) : q.cause ? h(ByCause, { kid: kid.id, cause: q.cause, today, ver })
    : h(All, { key: s, kid: kid.id, name: kid.name, s, g: s ? q.g : '', today, ver })}</div>`;
}
