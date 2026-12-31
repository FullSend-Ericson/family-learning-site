// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* One piece of French writing on the marking page (docs/plan-3e.md): the AI marks first, the parent second. The scores are those of the official grid of the DELF B2.
   The child sees nothing before the parent has confirmed. The server counts the words and applies the official rules. */
import { h, html, useState } from './view.js';
import { t, comma, named } from './text.js';
import { giveEssay } from './api.js';
import { Button, Choice, Note } from './ui.js';
import { useAi, why } from './ai.js';
import { LEVELS } from './aibar.js';
import { CommentBox, TriText, useTongue } from './comment.js';

/** @typedef {import('./api.js').Essay} Essay */
/** @typedef {import('./comment.js').Tri} Tri */
/** @typedef {Record<string, number>} Pts */
export const CRIT = ['task', 'coherence', 'socio', 'lexis', 'grammar'];
const NAMES = /** @type {Record<string, [string, string]>} */ ({ task: ['完成任务', 'Réalisation de la tâche'], coherence: ['连贯和衔接', 'Cohérence et cohésion'], socio: ['社会语言得体', 'Adéquation sociolinguistique'], lexis: ['词汇', 'Lexique'], grammar: ['语法和句法', 'Morphosyntaxe'] });
/** @param {Pts} p */
export const sum = p => CRIT.reduce((n, k) => n + (p[k] || 0), 0);
/** The mistakes of a text, each with its correction and the reason. @param {{list:import('./api.js').Fix[], tongue:import('./comment.js').Tongue[]}} p */
export const Fixes = ({ list, tongue }) => html`<ol class="essay-fixes">${list.map((x, i) => html`<li key=${i}><p lang="fr">${x.kind ? html`<span class="tag" lang="zh-Hans">${{ grammar: t('语法', 'Grammar'), spelling: t('拼写', 'Spelling'), accent: t('重音', 'Accent') }[x.kind] || ''}</span> ` : ''}<span class="wrong-text">${x.from}</span> <span aria-hidden="true">→</span> <b class="strong right-text">${x.to}</b></p>${h(TriText, { text: x.why, tongue })}</li>`)}</ol>`;

/** Which official rule has lowered the scores. @param {Essay} e @param {string} rule */
const ruleText = (e, rule) => ({
  short: t(`只有 ${e.words} 词，不到要求的 ${e.need} 词的一半。按官方规则，五项都是 0 分。`, `Only ${e.words} words, less than half of the ${e.need} the task asks for. By the official rules every score is 0.`),
  blank: t('没有写字，五项都是 0 分。', 'Nothing written: every score is 0.'),
  theme: t('写的不是题目的主题。按官方规则，“完成任务”和“词汇”最高 3 分。', 'Another theme than the task. By the official rules the task and the vocabulary get 3 at most.'),
  genre: t('写的不是题目要求的文体。按官方规则，“完成任务”和“连贯和衔接”最高 1 分。', 'Another kind of text than the task asks for. By the official rules the task and the coherence get 1 at most.'),
  off: t('主题和文体都不对。按官方规则，前三项是 0 分，后两项最高 1 分。', 'Neither the theme nor the kind of text. By the official rules the first three get 0, the other two 1 at most.'),
}[rule] || '');

/** Hands this text to Claude, and says how far it is. @param {{ai:ReturnType<typeof useAi>, id:string, e:Essay}} p id: "book|exercise" */
function Ask({ ai, id, e }) {
  const [effort, setEffort] = useState('high'), { run, agent } = ai, works = run?.state === 'running', stopped = run?.state === 'offline' || run?.state === 'stopped';
  const m = (agent?.models || []).find(x => x.mark && (!x.ai || x.ai === 'claude')), queued = e.st === 'queued', say = run && stopped ? why(run) : ['', ''], old = !!e.sug || e.st === 'done';
  if (queued) return stopped ? h(Note, { kind: 'wait' }, html`<div class="row"><span class="grow"><b class="strong">${say[0]}</b> ${say[1]}</span>${h(Button, { disabled: ai.busy, onClick: () => ai.start('claude') }, t('重试', 'Try again'))}</div>`)
    : h(Note, { kind: 'wait' }, works ? t('Claude 正在批，批好会自动出现在这里。', 'Claude is marking; the result will appear here.') : t('已经交给 Claude，等 Mac 来取。', 'Handed to Claude, waiting for the Mac.'));
  return html`<div class="stack">${e.st === 'fail' ? h(Note, { kind: 'bad' }, t('Claude 没有批成。可以再试一次，也可以自己打分。', 'Claude could not mark it. Try again, or give the scores yourself.')) : ''}
    ${agent && !agent.on ? h(Note, { kind: 'wait' }, t('Mac 上还没有准备好。请看设置里的“AI 批改”。', 'The Mac is not ready. See “AI marking” in the settings.')) : ''}
    <div class="row">${h(Choice, { label: t('思考档位', 'Level of thinking'), value: effort, onPick: setEffort, list: LEVELS() })}
    ${h(Button, { kind: old ? 'edge' : 'main', disabled: ai.busy || !agent?.on || !m, onClick: () => { if (m) ai.start('claude', [id], { model: m.id, effort, kind: 'essay' }) } }, old ? t('让 Claude 重新批', 'Let Claude mark it again') : t('让 Claude 批这篇', 'Let Claude mark it'))}</div>
    <p class="small muted">${t('用你的 Claude 订阅。会发给它作文、题目和官方评分表，不带名字。', 'Uses your Claude subscription. It gets the text, the task and the official grid, no name.')}</p>${ai.bad ? h(Note, { kind: 'bad' }, ai.bad) : ''}</div>`;
}

/** What the parent has chosen and not saved yet. @typedef {{pts?:Pts, own?:boolean, note?:Tri}} EssayDraft */
/** @param {{ai:ReturnType<typeof useAi>, kid:string, book:string, ex:string, e:Essay, note:Tri, draft:EssayDraft, more:boolean, set:(d:EssayDraft)=>void, save:(f:()=>Promise<any>)=>Promise<boolean>}} p note: the comment that is stored */
export function EssayMark({ ai, kid, book, ex, e, note, draft, more, set, save }) {
  const [busy, setBusy] = useState(false), [miss, setMiss] = useState(''), [tongue, bar] = useTongue(), sug = e.sug, done = e.st === 'done' || e.total !== undefined || !!e.at;
  const pts = { ...(e.pts || sug?.pts || {}), ...draft.pts }, none = !!sug?.noScore && !e.delf && !draft.own && !e.pts, crit = sug?.crit || e.crit || {}, fixes = sug?.fixes || e.fixes || [], rule = sug?.rule || (!sug && e.rule) || '';
  const some = (/** @type {?Tri|undefined} */ x) => !!x && !!(x.zh || x.en || x.fr), said = draft.note || (some(note) ? note : sug?.comment || {}), show = !!sug || done || e.st === 'fail', full = CRIT.every(k => pts[k] !== undefined);
  const send = async () => {
    if (busy) return;
    if (!none && !full) { setMiss(t('五项都要打分。', 'Give all five scores.')); return }
    setBusy(true); setMiss('');
    await save(() => giveEssay(kid, book, ex, e.key || '', none ? null : pts, said));
    setBusy(false);
  };
  return html`<div class="part"><h3>${t('AI 批改', 'Marking by the AI')}</h3><p class="muted">${[e.need ? t(`${e.words} 词，要求 ${e.need} 词`, `${e.words} words, the task asks for ${e.need}`) : t(`${e.words} 词，题目没有写要多少`, `${e.words} words, the task names no length`),
      e.first !== undefined ? t(`第一次 ${e.first} / 25`, `first time ${e.first} / 25`) : ''].filter(Boolean).join(comma())}</p><div class="gap-small">${h(Ask, { ai, id: `${book}|${ex}`, e })}</div></div>
    ${show ? html`<div class="part"><div class="row between"><h3>${e.delf ? t('DELF B2 评分', 'Score, DELF B2') : t('参考分', 'Indicative score') + (e.level ? t(`（${e.level} 级别）`, ` (level ${e.level})`) : '')}${none ? '' : html` <b class="strong essay-sum">${full ? sum(pts) : '—'} / 25</b>`}</h3>${bar}</div>
      <p class="small muted">${e.delf ? t('按 DELF B2 官方评分表，每项只能是 0、1、3、5。', 'Official grid of the DELF B2: each score is 0, 1, 3 or 5.') : e.level ? t(`这是课堂写作，按这本书的级别 ${e.level} 打的参考分，不按 B2 的要求扣分，不计入正确率。`, `Writing in class, scored for the level of the book, ${e.level}, not for B2; it is in no statistics.`) : t('这是课堂写作，用 DELF B2 评分表打的参考分，不计入正确率。', 'Writing in class, scored with the grid of the DELF B2 as an indication; it is in no statistics.')}</p>
      ${rule ? h(Note, { kind: 'wait' }, html`${ruleText(e, rule)} ${sug?.raw ? t(`不算这条规则，AI 给 ${sum(sug.raw)} 分。`, `Without this rule the AI gives ${sum(sug.raw)}.`) : ''}`) : ''}
      ${none ? html`<p>${t('这道题只要求写单句，AI 建议不打分，只给点评和改错。', 'The task asks for single sentences only: the AI suggests no score, only a comment and corrections.')} ${h(Button, { kind: 'text', onClick: () => set({ own: true }) }, t('我来打分', 'Give a score'))}</p>`
        : CRIT.map(k => html`<div class="essay-crit" key=${k}><div class="row between"><h4>${named(...NAMES[k])}</h4>${h(Choice, { label: NAMES[k][0], value: pts[k] === undefined ? '' : String(pts[k]), onPick: v => { setMiss(''); set({ pts: { ...draft.pts, [k]: +v } }) }, list: ['0', '1', '3', '5'].map(x => /** @type {[string, string]} */([x, x])) })}</div>
          ${crit[k] ? html`${h(TriText, { text: crit[k].why, tongue })}${crit[k].quotes.map((/** @type {string} */ x) => html`<p class="essay-quote" key=${x} lang="fr">${x}</p>`)}` : ''}</div>`)}</div>` : ''}
    ${sug?.needs?.length ? html`<div class="part"><h3>${t('题目要求的，写到了没有', 'What the task asks for')}</h3><ul class="essay-needs">${sug.needs.map(x => html`<li key=${x.need}><span class=${'tag need-' + x.st}>${{ yes: t('写到了', 'Yes'), partly: t('写了一部分', 'Partly'), no: t('没写', 'No') }[x.st] || ''}</span> <span lang="fr">${x.need}</span></li>`)}</ul></div>` : ''}
    ${show && fixes.length ? html`<div class="part"><h3>${t(`改错，${fixes.length} 处`, `Corrections, ${fixes.length}`)}</h3>${h(Fixes, { list: fixes, tongue })}</div>` : ''}
    ${sug?.note ? html`<div class="part"><h3>${t('AI 写给你的话', 'A note for you')}</h3><p>${sug.note}</p></div>` : ''}
    ${show ? html`<div class="part stack">${h(CommentBox, { s: 'fr', value: said, onChange: v => set({ note: v }) })}</div>
      <div class="foot">${miss ? h(Note, { kind: 'bad' }, miss) : ''}<div class="row">${h(Button, { kind: 'main', disabled: busy, onClick: send }, (busy ? t('正在保存…', 'Saving…') : done ? t('保存修改', 'Save the change') : t('确认，给孩子看', 'Confirm and show the child')) + (more && !busy ? t('，看下一份', ', next') : ''))}</div></div>` : ''}`;
}
