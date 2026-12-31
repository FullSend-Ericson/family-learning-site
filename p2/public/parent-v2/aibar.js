// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* What maths (page.js) and French (grade.js) share on the marking page: the bar at the bottom with the model, the level of thinking and the buttons, and the sentence beside a mark. */
import { h, html, useEffect, useRef, useState } from './view.js';
import { t, getLang } from './text.js';
import { Button, Choice, LinkButton, Note } from './ui.js';
import { link } from './nav.js';
import { AI, useAi, why } from './ai.js';
import { MathLine } from './maths.js';

/** @typedef {import('./comment.js').Tri} Tri */
export const LEVELS = () => /** @type {[string, string][]} */ ([['medium', t('标准', 'Standard')], ['high', t('高', 'High')], ['xhigh', t('超高', 'Very high')]]);
/** @param {string} k @param {any} other */
export const kept = (k, other) => { try { return JSON.parse(localStorage.getItem(k) || '') || other } catch (e) { return other } };
/** @param {string} k @param {any} v */
export const keep = (k, v) => { try { if (v && Object.keys(v).length) localStorage.setItem(k, JSON.stringify(v)); else localStorage.removeItem(k) } catch (e) { } };

/** One sentence beside the mark, and everything behind it (children). lost: why the parent has to decide. always: also beside a right answer. sug: it comes from an AI. math: the sentence can have formulas
 * @param {{v:string, ask:boolean, lost:string, note:Tri, sug:boolean, always:boolean, here:boolean, math?:boolean, onOpen:(open:boolean)=>void, children?:any}} p */
export function Sentence({ v, ask, lost, note, sug, always, here, math, onOpen, children }) {
  const l = getLang() === 'en' ? ['en', 'zh', 'fr'] : ['zh', 'en', 'fr'], text = /** @type {any} */ (note)[l.find(x => /** @type {any} */ (note)[x]) || 'zh'] || '';
  if (v === 'c' && !here && !always && !ask) return '';
  return html`<div class=${text || here || lost ? 'said' + (ask ? ' amber' : v === 'w' || v === 'p' ? ' red' : '') : ''}>${lost ? html`<p class="strong">${lost}</p>` : ''}${text && !here ? html`<p>${math ? h(MathLine, { text }) : text}</p>` : ''}
    <div class="row"><button type="button" class="link-btn" aria-expanded=${String(here)} onClick=${() => onOpen(!here)}>${here ? t('收起', 'Close') : sug ? t('细看，改这句话', 'Look closer, change this') : text ? t('改这句话', 'Change this') : t('写一句话', 'Write a sentence')}</button></div>
    ${here ? children : ''}</div>`;
}

/** The bar at the bottom. on, markable: what is ticked, as the server names it ("book:attempt:question", French "book|exercise|answer"). all: null = no box for everything on the screen; whole: its words.
 * kind open: French, marking only. chosen: words for what is ticked, beside the box
 * @param {{ai:ReturnType<typeof useAi>, kid:string, on:string[], all:?string[], full:boolean, markable:string[], onAll:()=>void, onStarted:()=>void, give:any, confirm:any, kind?:'open', whole?:string, chosen?:any}} p */
export function AiBar({ ai, kid, on, all, full, markable, onAll, onStarted, give, confirm, kind, whole, chosen }) {
  const [how, setHow] = useState(() => ({ model: '', effort: 'medium', ...kept('exp.ai.how', {}) })), box = useRef(/** @type {any} */ (null)), { run, agent } = ai;
  useEffect(() => { if (box.current) box.current.indeterminate = !full && (all ? all.some(x => on.includes(x)) : on.length > 0) });
  const models = agent?.models || [], m = models.find(x => x.id === how.model) || models[0], to = m?.ai || 'claude', works = run?.state === 'running' || run?.state === 'calling', stopped = run?.state === 'offline' || run?.state === 'stopped', say = run && stopped ? why(run) : ['', ''];
  const set = (/** @type {any} */ x) => { const v = { ...how, ...x }; setHow(v); keep('exp.ai.how', v) }, go = async (/** @type {string[]} */ l, /** @type {'lesson'|'open'|undefined} */ what) => { if (m && await ai.start(to, l, { model: m.id, effort: how.effort, ...(what ? { kind: what } : {}) })) onStarted() };
  return html`<div class="sheet-bar">${give}
    ${works ? html`<p role="status" class="ai-text strong">${run?.state === 'calling' ? t('正在叫 Mac…', 'Calling the Mac…') : t(`${AI[run?.ai || 'claude']} 正在做，完成 ${run?.done} / ${run?.n}。可以先离开。`, `${AI[run?.ai || 'claude']} is working, ${run?.done} of ${run?.n} done. You can leave this page.`)}</p>` : ''}
    ${stopped ? html`<div role="status" class="row"><span class="grow"><b class="strong">${say[0]}</b> <span class="small muted">${say[1]}</span></span>${h(Button, { disabled: ai.busy, onClick: () => ai.start(run?.ai || 'claude', undefined, run?.model ? { model: run.model, effort: run.effort || '' } : undefined) }, t('重试', 'Try again'))}</div>` : ''}
    ${ai.bad ? h(Note, { kind: 'bad' }, ai.bad) : ''}${ai.left.length ? h(Note, { kind: 'wait' }, ai.left.map(x => html`<p key=${x}>${x}</p>`)) : ''}
    ${agent && !agent.on ? html`<div class="row"><p class="muted grow">${kind ? t('要让 AI 先批，先在设置里把 Mac 接好。你也可以自己判。', 'To let an AI mark first, connect the Mac in the settings. You can also mark it yourself.') : t('要让 AI 先批，先在设置里把 Mac 接好。你也可以直接点 ✓ ✗。', 'To let an AI mark first, connect the Mac in the settings. You can also press ✓ and ✗ yourself.')}</p>${h(LinkButton, { href: link('settings', kid, { k: 'ai' }) }, t('去设置', 'Settings'))}</div>` : ''}
    ${agent?.on && m ? html`<div class="row"><label class="sheet-model"><select class="input" aria-label=${t('模型', 'Model')} value=${m.id} onChange=${(/** @type {any} */ e) => set({ model: e.target.value })}>${models.map(x => html`<option key=${x.id} value=${x.id}>${x.name}${x.mark ? '' : t('（只写讲解）', ' (explanations only)')}</option>`)}</select></label>
      ${h(Choice, { label: t('思考档位', 'Level of thinking'), value: how.effort, onPick: v => set({ effort: v }), list: LEVELS() })}<span class="small muted sheet-hint">${m.mark ? (to === 'gemini' ? t('用你的 Gemini 订阅。档位越高越慢，用量越多。', 'Uses your Gemini subscription. A higher level is slower and uses more.') : t('用你的 Claude 订阅。档位越高越慢，用量越多。', 'Uses your Claude subscription. A higher level is slower and uses more.')) : t('这个模型没有通过批改自检，只能写讲解。', 'This model has not passed the check for marking; it can only write explanations.')}</span></div>` : ''}
    <div class="row">${all ? html`<label class="check"><input type="checkbox" ref=${box} checked=${full} onChange=${onAll} />${whole || t('全选这一页', 'Whole page')}</label>${chosen || ''}` : chosen || (on.length ? html`<b class="strong">${t(`已选 ${on.length} 题`, `${on.length} chosen`)}</b>${h(Button, { kind: 'text', onClick: onAll }, t('不选了', 'Clear'))}` : html`<span class="muted">${t('先勾选要批或要讲解的题。', 'Tick the questions first.')}</span>`)}
      ${agent?.on && m ? html`${h(Button, { disabled: ai.busy || !markable.length || !m.mark, onClick: () => go(markable, kind) }, kind ? t(`AI 批改选中的 ${markable.length} 题`, `Mark the ${markable.length} chosen with AI`) : t(`批改选中的 ${markable.length} 题`, `Mark the ${markable.length} chosen`))}${kind ? '' : h(Button, { disabled: ai.busy || !on.length, onClick: () => go(on, 'lesson') }, t(`讲解选中的 ${on.length} 题`, `Explain the ${on.length} chosen`))}` : ''}
      <span class="grow"></span>${confirm}</div>${!kind && on.length > markable.length && agent?.on ? html`<p class="small muted">${t(`选中的有 ${on.length - markable.length} 题已经是对的，不用批，可以写讲解。`, `${on.length - markable.length} of the chosen are right already: nothing to mark, but they can be explained.`)}</p>` : ''}</div>`;
}
