// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Ticked maths questions by hand (docs/plan-3e.md): as a PDF to print or keep, as a file for a Claude project, and the result back in.
   The file is made by math/know-export.js, as on the old page; an imported result is only a suggestion. */
import { h, html, useState } from './view.js';
import { t } from './text.js';
import { importResult, wasExported } from './api.js';
import { Button, Note } from './ui.js';
import { handOut } from './maths.js';
import { markable } from './marklist.js';

/** Why the server did not take a line of the file. */
const WHY = () => /** @type {Record<string, string>} */ ({
  'this id is not a question of the export of this child': t('编号不是这个孩子的题，请看看左上角选的是不是这个孩子', 'not a question of this child: check which child is chosen'),
  'this question is in the file twice': t('同一题出现两次', 'the question is there twice'), 'this question is marked as right': t('这题已经判对了', 'marked as right already'), 'q and id are different questions': t('题号和编号不一致', 'number and id do not match'),
  'this question is not marked yet: the result needs a verdict': t('这题还没批改，结果里缺少判定', 'not marked yet: the verdict is missing'), 'verdict must be correct, partial, wrong or unclear': t('判定的写法不对', 'the verdict is not valid'),
  'confidence must be high, medium or low': t('把握程度的写法不对', 'the confidence is not valid'), 'type must be knowledge, slip, misread or unclear': t('错误类型的写法不对', 'the kind of mistake is not valid'),
  'step must be the number of the first wrong step (1, 2, 3 ...)': t('没有写清是第几步', 'the number of the step is missing'), 'not an object': t('格式不对', 'not valid') });
/** @param {string} text */
const parse = text => { const m = /\{[\s\S]*\}/.exec(text); try { return JSON.parse(m ? m[0] : text) } catch { return null } };

/** @param {{kid:string, book:string, on:import('./marklist.js').Item[], onImport:()=>void}} p on: what is ticked */
export function ByHand({ kid, book, on, onImport }) {
  const [open, setOpen] = useState(false), [busy, setBusy] = useState(''), [said, setSaid] = useState(/** @type {?{ok:boolean, text:string, more?:string[]}} */ (null)), send = on.filter(markable);
  /** @param {'pdf'|'zip'} what @param {import('./marklist.js').Item[]} l */
  const out = async (what, l) => {
    setBusy(what); setSaid(null);
    try {
      const x = await handOut(kid, book, what, l.map(i => ({ q: i.q, a: i.a.id, task: i.wait ? 'mark' : 'analyse' })));
      if (what === 'zip') await wasExported(kid, book, l.map(i => `${book}:${i.a.id}:${i.q}`));
      setSaid({ ok: true, text: t(`已存成 ${x.name}，${l.length} 题。`, `Saved as ${x.name}, ${l.length} questions.`) + (x.pdf ? '' : t('这个浏览器不能做 PDF，其他文件都在。', ' This browser cannot make the PDF; the other files are complete.')) });
    } catch (e) { setSaid({ ok: false, text: t('没有做成，请再试一次。', 'It did not work, try again.') + ' ' + String(/** @type {any} */ (e).message || e) }) }
    setBusy('');
  };
  const take = async (/** @type {any} */ e) => {
    const f = e.target.files[0], text = f && !/\.zip$/i.test(f.name) ? await f.text() : '';
    e.target.value = '';
    if (!f) return;
    if (!text) { setSaid({ ok: false, text: t('请选 result.json，不是导出的 zip。', 'Choose result.json, not the exported zip.') }); return }
    const got = parse(text);
    if (!got) { setSaid({ ok: false, text: t('这个文件不是有效的 JSON。', 'This file is not valid JSON.') }); return }
    setBusy('in'); setSaid(null);
    try {
      const r = await importResult(kid, book, got), n = r.done.length;
      setSaid({ ok: !r.bad.length, text: t(`读入 ${n} 题，在“AI 建议待确认”里等你确认。`, `${n} read; they wait for you under “From the AI”.`), more: r.bad.map(b => t(`第 ${b.i} 条（${b.q || b.id || '?'}）没有读入：`, `No. ${b.i} (${b.q || b.id || '?'}) refused: `) + (WHY()[b.why] || b.why)) });
      if (n) onImport();
    } catch (x) { setSaid({ ok: false, text: String(/** @type {any} */ (x).message || x) }) }
    setBusy('');
  };
  return html`<details class="byhand" open=${open} onToggle=${(/** @type {any} */ e) => setOpen(e.currentTarget.open)}><summary>${t('存成 PDF，手动导出和导入', 'Save as PDF, export and import by hand')}</summary>${open ? html`<div class="stack">
    <p class="muted">${t('先在上面勾选题目。文件里有题目、孩子的答案和手写、正确答案、官方解答，不带孩子的名字；请先看一下手写里有没有写名字。', 'Tick the questions above first. The file has the question, the answers and handwriting, the right answer and the official solution, without the name; check that there is none in the handwriting.')}</p>
    <div class="row">${h(Button, { disabled: !on.length || !!busy, onClick: () => out('pdf', on) }, busy === 'pdf' ? t('正在生成…', 'Working…') : t(`存成 PDF，${on.length} 题`, `Save as PDF, ${on.length}`))}
      ${h(Button, { disabled: !send.length || !!busy, onClick: () => out('zip', send) }, busy === 'zip' ? t('正在生成…', 'Working…') : t(`导出给 Claude 项目，${send.length} 题`, `Export for a Claude project, ${send.length}`))}
      <label class="btn btn-edge filepick">${busy === 'in' ? t('正在读入…', 'Reading…') : t('导入结果', 'Import a result')}<input type="file" accept=".json,.zip,application/json,text/plain" disabled=${!!busy} onChange=${take} /></label></div>
    ${said ? h(Note, { kind: said.ok ? 'ok' : 'bad' }, html`${said.text}${(said.more || []).map(x => html`<div key=${x}>${x}</div>`)}`) : ''}</div>` : ''}</details>`;
}
