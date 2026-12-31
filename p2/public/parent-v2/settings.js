// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Settings: the list on the left, one block on the right. What needs the server is read when its block is opened. */
import { h, html, useState } from './view.js';
import { t, comma, day, getLang } from './text.js';
import { addKid, deleteKid, getAuto, getBooks, getChanged, getCheck, getGoals, getMathBooks, getOpenAnswers, getPhrases, getWeight, giveAnswer, keepOld, markAgain, saveAuto, saveCheck, saveGoals, saveKid, saveLang, saveOwnPin, savePhrases, saveWeight } from './api.js';
import { Choice, Failure, Loading, Note, useLoad } from './ui.js';
import { link } from './nav.js';
import { week } from './home.js';
import { questionName } from './progress.js';
import { forgetPhrases } from './comment.js';
import { AiBlock } from './settings-ai.js';
import { FigsBlock, ReportsBlock } from './settings-maths.js';
import { OpenAnswers } from './settings-answers.js';
import { BooksBlock, ChangedAnswers, Goals, KidAccount, PhrasesBlock, RulesBlock, SettingsMenu, TwoFields } from './settings-parts.js';

/** @typedef {import('./app.js').PageProps} PageProps */
/** Run a change: ok = the words when it worked, after = optional refresh after save succeeded. @typedef {(f:()=>Promise<any>, ok:string, after?:()=>Promise<any>)=>Promise<boolean>} Run */
/** @typedef {PageProps & {run:Run, busy:boolean}} BlockProps */

const SAVED = () => t('已保存。', 'Saved.');

/** Loads what a block needs, then shows it. @template T @param {{ask:()=>Promise<T>, deps:any[], show:(o:T, again:()=>any)=>any}} p */
function Ask({ ask, deps, show }) {
  const { o, error, reload } = useLoad(ask, deps);
  return o === undefined ? (error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})) : show(/** @type {T} */ (o), () => reload(true));
}

/** @param {BlockProps} p */
const Kids = ({ kids, onKids, run, busy }) => html`<h1>${t('孩子和 PIN', 'Children and PIN')}</h1>${kids.map(k => h(KidAccount, { key: k.id + k.name, name: k.name,
  onSave: (name, pin) => { run(async () => { try { await saveKid(k.id, { ...(name !== k.name ? { name } : {}), ...(pin ? { pin } : {}) }) } catch (e) { if (/** @type {any} */ (e).status === 400) throw new Error(t('没有保存：名字不能空着，PIN 至少 4 位。', 'Not saved: a name is needed, and a PIN of at least 4 characters.')); throw e } }, t(`${name}：已保存。`, `${name}: saved.`), () => onKids()) },
  onDelete: () => { run(() => deleteKid(k.id), t(`${k.name} 的账户已删除。`, `The account of ${k.name} is deleted.`), () => onKids()) } }))}
  ${h(TwoFields, { key: 'new', title: t('添加孩子', 'Add a child'), labels: [t('名字', 'Name'), t('PIN，至少 4 位', 'PIN, at least 4 characters')], secret: false, button: t('添加', 'Add'), busy, onSave: (a, b) => run(async () => { try { await addKid(a, b) } catch (e) { if (/** @type {any} */ (e).status === 400) throw new Error(t('没有保存：名字不能空着，PIN 至少 4 位。', 'Not saved: a name is needed, and a PIN of at least 4 characters.')); throw e } }, t(`已添加 ${a}。`, `${a} is added.`), () => onKids()) })}
  ${h(TwoFields, { key: 'own', title: t('你自己的 PIN', 'Your own PIN'), labels: [t('新 PIN，至少 4 位', 'New PIN, at least 4 characters'), t('再输入一次', 'Once more')], secret: true, button: t('修改', 'Change'), busy, onSave: (a, b) => run(async () => { if (a !== b) throw new Error(t('两次输入的 PIN 不一样。', 'The two PINs differ.')); try { await saveOwnPin(a) } catch (e) { if (/** @type {any} */ (e).status === 400) throw new Error(t('没有保存：PIN 至少 4 位。', 'Not saved: PIN must be at least 4 characters.')); throw e } }, t('PIN 已改。', 'The PIN is changed.')) })}`;

/** @param {BlockProps} p */
const GoalsBlock = ({ kid, overview, run }) => h(Ask, { ask: () => getGoals(kid.id), deps: [kid.id], show: (/** @type {{goals:Record<string, number>}} */ o, /** @type {() => any} */ again) => {
  const v = overview.o, days = v ? week(v).days : [], done = Object.fromEntries(['fr', 'ma'].map(s => [s, Math.round(days.reduce((a, d) => a + d.what.reduce((b, w) => b + (w.s === s ? w.n : 0), 0), 0) / 7 * 10) / 10]));
  return h(Goals, { key: JSON.stringify(o.goals), name: kid.name, goals: o.goals, done, onSave: g => { run(() => saveGoals(kid.id, g), SAVED(), () => again()) } });
} });

/** @param {BlockProps} p */
const Rules = ({ kid, run }) => h(Ask, { ask: async () => {
  const mb = await getMathBooks(), [c, w, ...auto] = await Promise.all([getCheck(kid.id), mb.length ? getWeight(mb[0].id) : { more: 0.5 }, ...mb.map(b => getAuto(kid.id, b.id))]);
  return { check: c.check, sets: c.sets, delf: c.delf, more: String(w.more), books: mb.map((b, i) => ({ id: b.id, t: b.title, auto: auto[i] })) };
}, deps: [kid.id], show: (/** @type {import('./settings-parts.js').Rules} */ o, /** @type {() => any} */ again) => h(RulesBlock, { name: kid.name, rules: o, onSet: (k, v) => {
  if (k === 'more' && !o.books.length) return;
  run(() => (k === 'check' || k === 'sets' || k === 'delf' ? saveCheck(kid.id, { [k]: v }) : k === 'more' ? saveWeight(o.books[0].id, +v) : saveAuto(kid.id, k.slice(5), v === '1')), SAVED(), () => again());
} }) });

/** @param {BlockProps} p */
const Changes = ({ kid, overview, run, busy, reload: count }) => h(Ask, { ask: () => getChanged(kid.id), deps: [kid.id], show: (/** @type {{list:import('./api.js').Changed[]}} */ o, /** @type {() => any} */ again) => {
  const c = (overview.o?.subjects || []).flatMap(s => s.courses), name = (/** @type {import('./api.js').Changed} */ x) => questionName(/** @type {any} */ (x));
  return h(ChangedAnswers, { list: o.list, busy, name, where: x => [c.find(y => y.id === x.book)?.t, day(x.day, overview.o?.today)].filter(Boolean).join(comma()),
    onMark: x => { run(() => markAgain(kid.id, x), t(`${name(x)}：已按新答案重判。`, `${name(x)}: marked again.`), async () => { await again(); count() }) }, onKeep: x => { run(() => keepOld(kid.id, x), t(`${name(x)}：保持原来的。`, `${name(x)}: kept as it was.`), () => again()) } });
} });

/** @param {BlockProps} p */
const Answers = ({ run, busy }) => h(Ask, { ask: getOpenAnswers, deps: [], show: (/** @type {{list:import('./api.js').OpenAnswer[]}} */ o, /** @type {() => any} */ again) => h(OpenAnswers, { list: o.list, busy, onSend: (x, b) => {
  run(async () => {
    try { await giveAnswer(x, b) } catch (e) { if (/** @type {any} */ (e).status === 400) throw new Error(t('没有保存：答案不能空着。', 'Not saved: an answer is empty.')); throw e }
  }, SAVED(), () => again());
} }) });

/** @type {Record<string, (p:BlockProps) => any>} */
const BLOCKS = {
  kids: p => h(Kids, p), goals: p => h(GoalsBlock, p), rules: p => h(Rules, p), changed: p => h(Changes, p), answers: p => h(Answers, p),
  books: ({ kid, run, busy, onKids }) => h(Ask, { ask: () => Promise.all([getBooks(), getMathBooks()]), deps: [], show: (/** @type {[any[], any[]]} */ [l, m]) => h(BooksBlock, { key: kid.id + JSON.stringify([kid.books, kid.math]), name: kid.name, books: l, value: kid.books, maths: kid.math, mathBooks: m, busy, onMaths: v => { run(() => saveKid(kid.id, { math: v }), SAVED(), () => onKids()) }, onSave: v => { run(() => saveKid(kid.id, { books: v }), SAVED(), () => onKids()) } }) }),
  phrases: ({ run, busy }) => h(Ask, { ask: getPhrases, deps: [], show: (/** @type {{list:string[]}} */ o, /** @type {() => any} */ again) => h(PhrasesBlock, { key: o.list.join('|'), list: o.list, busy, onSave: l => { run(async () => { await savePhrases(l); forgetPhrases() }, SAVED(), () => again()) } }) }),
  ai: ({ kid }) => h(AiBlock, { kid: kid.id }),
  export: ({ kid }) => html`<h1>${t('导出', 'Export')}</h1><div class="setting"><h2>${t('全部作答明细，用 Excel 打开', 'Every answer, for Excel')}</h2><p class="muted">${t('所有孩子在一个文件里，写成“孩子 A”“孩子 B”，没有名字。', 'All children in one file, as “Child A”, “Child B”, without names.')}</p><div class="row"><a class="btn btn-main" href="/api/stats/attempts.csv" download>${t('下载 CSV', 'Download CSV')}</a></div></div>
    <div class="setting"><h2>${t('数学题 PDF', 'Maths questions as PDF')}</h2><p class="muted">${t('在批改页的数学清单里勾选题目，再点清单下面的“存成 PDF，手动导出和导入”。PDF 上不印名字。', 'Tick questions in the maths list of the marking page, then open “Save as PDF” below it. No name is printed.')}</p><div class="row"><a class="btn btn-edge" href=${link('grade', kid.id, { s: 'ma' })}>${t('打开数学批改', 'Open the maths marking')}</a></div></div>`,
  reports: ({ kid, overview, run, busy }) => h(ReportsBlock, { key: kid.id, kid, today: overview.o?.today, run, busy }),
  figs: () => h(FigsBlock, {}),
  english: () => html`<h1>${t('英语存档', 'English archive')}</h1><div class="setting"><p class="muted">${t('英语考试的答卷、写作和口语报告在单独的批改台看。', 'The papers of the English exams and the writing and speaking reports are on a marking desk of their own.')}</p><div class="row"><a class="btn btn-edge" href="./#desk">${t('打开原来的批改台', 'Open the old marking desk')}</a></div></div>`,
  look: ({ run, onLang }) => html`<h1>${t('界面语言', 'Language')}</h1><div class="setting"><h2>${t('家长页面的语言', 'Language of the parent pages')}</h2>
      <p class="muted">${t('孩子的页面不变。给孩子的评语另外有中文、英文、法文。', 'The pages of the children stay as they are. Comments for the child have Chinese, English and French of their own.')}</p>
      ${h(Choice, { label: t('家长页面的语言', 'Language of the parent pages'), value: getLang(), onPick: v => { const l = /** @type {import('./text.js').Lang} */ (v); run(async () => { await saveLang(l); onLang(l) }, SAVED()) }, list: [['zh', '中文'], ['en', 'English'], ['both', '中英双语']] })}</div>`,
};

/** @param {PageProps} p */
export function SettingsPage(p) {
  const [busy, setBusy] = useState(false), [said, setSaid] = useState(/** @type {?{bad:boolean, text:string}} */ (null)), k = BLOCKS[p.q.k] ? p.q.k : 'kids';
  /** @type {Run} */
  const run = async (f, ok, after) => {
    if (busy) return false;
    setBusy(true); setSaid(null);
    let good = true;
    try { await f() } catch (e) {
      const x = /** @type {any} */ (e); good = false;
      setSaid({ bad: true, text: x.status === undefined ? x.message : x.status === 400 ? (x.message ? t(`没有保存：${x.message}`, `Not saved: ${x.message}`) : t('没有保存，请检查输入。', 'Not saved. Check what you entered.')) : t('没有保存，请重试。', 'Not saved. Try again.') });
      setBusy(false);
      return false;
    }
    if (after) {
      try { await after(); setSaid({ bad: false, text: ok }) } catch (e) {
        setSaid({ bad: true, text: t(`${ok} 但刷新显示失败，请刷新页面。`, `${ok} Could not refresh; reload the page.`) });
      }
    } else {
      setSaid({ bad: false, text: ok });
    }
    setBusy(false);
    return good;
  };
  return html`<div class="card split" onClick=${(/** @type {any} */ e) => { if (e.target.closest('.list a')) setSaid(null) }}>${h(SettingsMenu, { value: k, href: x => link('settings', p.kid.id, { k: x }) })}
    <section class="one">${said ? h(Note, { kind: said.bad ? 'bad' : 'ok' }, said.text) : ''}<div key=${k + p.kid.id}>${BLOCKS[k]({ ...p, run, busy })}</div></section></div>`;
}
