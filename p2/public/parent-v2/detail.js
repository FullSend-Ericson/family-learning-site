// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The drawer with one question. Every page opens it with open=<subject>|<book>|<question> in the address; closing takes only that away. */
import { h, useState } from './view.js';
import { t, comma, day } from './text.js';
import { attemptBack, deleteAttempt, getQuestion, markMaths, markMathsLater, openExplain, openSolution, partMaths, rightFrench, noteFrench, redoFrench } from './api.js';
import { Button, Choice, Drawer, Failure, Loading, Note, useLoad } from './ui.js';
import { lessonName, unitName } from './maps.js';
import { Outcome, after, lines, questionName } from './progress.js';
import { QuestionDetail } from './question.js';
import { loadMaths } from './maths.js';
import { loadFrench } from './french.js';

/** @typedef {import('./api.js').Row} Row */
/** @type {Record<string, () => string>} */
const KIND = { first: () => t('第一次', 'First'), fix: () => t('订正', 'Correction'), retry: () => t('重练', 'Practised again') };

/** The answers of the question in the order of time, one line for each time. @param {Row[]} rows @param {string} today */
function tries(rows, today) {
  /** @type {Map<string, Row[]>} */
  const m = new Map();
  for (const r of rows) { const k = r.kind + r.at; m.set(k, [...(m.get(k) || []), r]) }
  return m.size < 2 ? [] : [...m.values()].map(l => ({ at: day(l[0].day, today), res: '', what: h(Outcome, { l }), sec: l[0].sec, note: KIND[l[0].kind]?.() || '' }));
}

/** @param {{open:string, kid:string, today:string, onClose:()=>void, onChanged:()=>void}} p */
export function Detail({ open, kid, today, onClose, onChanged }) {
  const [s, book, ex] = open.split('|'), [which, setWhich] = useState(/** @type {'first'|'now'} */ ('first')), [busy, setBusy] = useState(false), [bad, setBad] = useState(''), [dirty, setDirty] = useState(false), [gone, setGone] = useState('');
  const { o, error, reload } = useLoad(async () => {
    const x = await getQuestion(kid, s, book, ex);
    return { x, ma: s === 'ma' ? await loadMaths(kid, x.rows[0], book) : null, fr: s === 'fr' ? await loadFrench(kid, ex, book, which) : null };
  }, [open, kid, which]);
  if (gone) {
    const back = async () => { if (busy) return; setBusy(true); setBad(''); try { await attemptBack(kid, book, gone); await reload(true); setGone(''); onChanged() } catch { setBad(t('没有保存，请重试。', 'Not saved. Try again.')) } setBusy(false) };
    return h(Drawer, { title: ex, onClose }, [h(Note, { key: 'ok', kind: 'ok' }, [t('这一次作答已删除。', 'This time is deleted.'), ' ', h(Button, { key: 'b', disabled: busy, onClick: back }, t('撤销', 'Undo'))]), bad ? h(Note, { key: 'bad', kind: 'bad' }, bad) : '']);
  }
  if (!o) return h(Drawer, { title: ex, onClose }, error ? h(Failure, { error, onRetry: reload }) : h(Loading, {}));
  if (!o.x.rows.length) return h(Drawer, { title: ex, onClose }, h(Note, { kind: 'wait' }, t('没有找到这道题的记录。', 'No record found for this question.')));
  const { x, ma, fr } = o, line = lines(x.rows)[0], one = line.first.length ? line.first : x.rows.filter(r => r.at === x.rows[0].at), unit = x.unit && unitName(s, { id: x.unit, t: x.unitT });
  /** Send a change, then read everything again: what is shown is always what the server has. @param {() => Promise<any>} f */
  const run = async f => {
    if (busy) return;
    setBusy(true); setBad('');
    try { await f() } catch (e) {
      if (/** @type {import('./api.js').ApiError} */ (e).status === 409) { await reload(true).catch(() => { }); setBad(t('另一台设备刚改过这道题。现在显示的是最新的，请看过再改。', 'Another device changed this question. This is the newest state; look at it, then change it.')) }
      else setBad(t('没有保存，请重试。', 'Not saved. Try again.'));
      setBusy(false);
      return;
    }
    onChanged();
    try { await reload(true) } catch (e) { setBad(t('已保存，但刷新显示失败，请刷新页面。', 'Saved, but could not refresh; reload the page.')) }
    setBusy(false);
  };
  /** @type {import('./question.js').Question} */
  const q = {
    s, orig: [book, ex], title: questionName(x.rows[0]), where: [x.courseT, unit, x.lesson && lessonName(s, /** @type {any} */ ({ id: x.lesson, t: x.lessonT }))].filter(Boolean).join(comma()), day: day(x.rows[0].day, today), sec: one[0].sec,
    res: '', first: h(Outcome, { l: one }), later: Object.keys(line.later).length && line.first.length ? h(Outcome, { l: after(line) }) : null, official: true, before: tries(x.rows, today),
    ...(ma ? { places: ma.places, text: ma.text, seenSolution: ma.seenSolution, work: ma.work, marks: ma.marks, note: ma.note, cause: ma.cause, solution: ma.solution, explain: ma.explain, open: ma.open } : {}),
    .../** @type {any} */ (fr ? { places: fr.places, text: fr.text, work: fr.work, key: fr.key, note: fr.note, desk: fr.desk, locked: !fr.editable } : {}),
  };
  const mine = /** @type {?import('./api.js').Mark} */ (ma && ma.marks[0]?.mine ? ma.marks[0].now : null);
  return h(Drawer, { title: q.title, onClose, keep: dirty ? t('点评还没保存。关掉的话，写的字就没了。', 'The comment is not saved. Closing loses it.') : '' }, h(QuestionDetail, {
    onDirty: setDirty,
    key: open + which, q, busy, alert: bad ? h(Note, { kind: 'bad' }, bad) : '',
    runs: fr && fr.again && fr.nowBegun ? h(Choice, { label: t('第几遍', 'Which time'), value: which, onPick: v => setWhich(/** @type {'first'|'now'} */ (v)), list: [['first', t('计分的那一遍', 'The one that counts')], ['now', t('现在这一遍', 'The present one')]] }) : '',
    onMark: (r, m) => run(() => (r ? markMathsLater(kid, book, ma?.attempt || '', ex, m, ma?.marks[1]?.now || '') : markMaths(kid, book, ma?.attempt || '', ex, m, ma?.note || {}, ma?.marks[0]?.now || ''))),
    onRight: (id, right) => run(() => (ma ? partMaths(kid, book, ma.attempt, ex, id, right) : rightFrench(kid, book, ex, id, right, fr?.v || 0))),
    onNote: v => run(() => (ma ? markMaths(kid, book, ma.attempt, ex, mine, v, ma.marks[0]?.now || '') : noteFrench(kid, book, ex, v))),
    onOpen: v => run(() => openExplain(kid, book, ex, v)), onSolution: v => run(() => openSolution(kid, book, ma?.attempt || '', v)),
    many: ma?.many, onDelete: ma?.attempt ? async () => {
      if (busy) return;
      setBusy(true); setBad('');
      try { await deleteAttempt(kid, book, ma.attempt); setDirty(false); setGone(ma.attempt); onChanged() } catch { setBad(t('没有保存，请重试。', 'Not saved. Try again.')) }
      setBusy(false);
    } : undefined,
    onRedo: fr && fr.editable ? () => run(async () => { await redoFrench(kid, book, ex); setWhich('first') }) : undefined,
  }));
}
/** Is it a question this drawer can show? @param {string} [v] */
export const canOpen = v => /^(fr|ma)\|[^|]+\|[^|]+$/.test(v || '');
