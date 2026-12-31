// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Marking by an AI, on the marking page: how far it is and why it stopped (docs/product-design.md 10), and one suggestion beside the answer.
   A suggestion counts only after the parent has confirmed it. */
import { h, html, useEffect, useRef, useState } from './view.js';
import { t, comma, one, result } from './text.js';
import { getAgent, getRun, saveSchedule, startRun } from './api.js';
import { Choice, Note } from './ui.js';
import { causeName } from './question.js';
import { useTongue } from './comment.js';
import { MathLine } from './maths.js';

/** @typedef {import('./api.js').AiName} AiName */
/** @typedef {import('./api.js').Sug} Sug */
/** @typedef {import('./comment.js').Tri} Tri */
/** The names are the same in every language. @type {Record<string, string>} */
export const AI = { claude: 'Claude', gemini: 'Gemini' };
const EVERY = 5000, FIRST = 1500;   // how often it is looked at while the AI works, and while the Mac is called
/** Why a question was not handed over. @returns {Record<string, string>} */
const LEFT = () => ({ gone: t('没有交过，或者那次作答已经删除', 'not handed in, or that attempt was deleted'), right: t('已经是对的，不用批', 'right already, nothing to mark'), other: t('同一题另一次作答的 AI 批改还没完成或还没确认，请先处理那一条', 'the AI has another attempt of the same question, or its suggestion waits for you: settle that one first'),
  empty: t('没有手写、没有照片，也没有打字的答案', 'no handwriting, no photo and no typed answer'), damaged: t('手写记录读不出来，没有改动它', 'the handwriting cannot be read; it was not changed') });
/** One line for each reason, with the numbers of the questions. @param {import('./api.js').LeftOut[]} l @returns {string[]} */
export function leftOut(l) {
  const by = /** @type {Record<string, string[]>} */ ({}), say = LEFT();
  for (const x of l) (by[x.why] = by[x.why] || []).push(x.id.split(/[:|]/).pop() || x.id);
  return Object.entries(by).map(([w, q]) => t(`${q.join('、')}：${say[w] || w}`, `${q.join(', ')}: ${say[w] || w}`));
}
/** Why nothing was started. @param {import('./api.js').ApiError} e @returns {string} */
export function refused(e) {
  switch (e.status === 0 ? 'net' : e.status === 401 ? 'login' : e.more.code) {
    case 'net': return t('没有开始：网站没有回应。请看 NAS 和家里的网络。', 'Not started: the site does not answer. Look at the NAS and the network at home.');
    case 'login': return t('没有开始：登录过期了，请重新登录。', 'Not started: you are signed out. Sign in again.');
    case 'pass': return t('没有开始：Mac 还没有接好。请在设置里生成通行证。', 'Not started: the Mac is not connected. Make a pass in the settings.');
    case 'key': return t('没有开始：Mac 上没有 Gemini 的 key。', 'Not started: there is no key for Gemini on the Mac.');
    case 'model': return t('没有开始：这个模型或档位不能用来批改。请换一个。', 'Not started: this model or level cannot mark. Choose another one.');
    case 'none': return t('没有开始：没有选中可以送出的内容。', 'Not started: nothing that can be handed over was chosen.');
    case 'skipped': return t('没有开始：选中的题都不能送出。', 'Not started: none of the chosen questions can be handed over.');
    default: return t(`没有开始：网站报错“${e.message}”。`, `Not started: the site says “${e.message}”.`);
  }
}

/** The run, looked at again only while something happens and the page can be seen. @param {string} kid @param {()=>void} onMore something new was handed in */
export function useAi(kid, onMore) {
  const [x, set] = useState(/** @type {{run?:import('./api.js').Run, agent?:import('./api.js').Agent}} */ ({})), [bad, setBad] = useState(''), [left, setLeft] = useState(/** @type {string[]} */ ([])), [busy, setBusy] = useState(false), [n, again] = useState(0), seen = useRef(-1), moreRef = useRef(onMore), lastKid = useRef(kid);
  moreRef.current = onMore;
  useEffect(() => {
    if (lastKid.current !== kid) { lastKid.current = kid; seen.current = -1 }
    let on = true, timer = 0;
    const look = async () => {
      clearTimeout(timer);
      if (document.hidden) return;   // visibilitychange looks again
      let wait = EVERY;
      try {
        const [run, agent] = await Promise.all([getRun(kid), getAgent()]);
        if (!on) return;
        set({ run, agent });
        const done = run.done || 0;
        if (seen.current >= 0 && done > seen.current) moreRef.current();
        seen.current = done;
        if (run.state !== 'running' && run.state !== 'calling') return;
        if (run.state === 'calling') wait = FIRST;
      } catch (e) { if (!on) return }   // the list itself says when the site does not answer
      timer = setTimeout(look, wait);
    };
    const back = () => { if (!document.hidden) look() };
    look(); document.addEventListener('visibilitychange', back);
    return () => { on = false; clearTimeout(timer); document.removeEventListener('visibilitychange', back) };
  }, [kid, n]);
  /** ids: these; without: what is left of the last time. @param {AiName} to @param {string[]} [ids] @param {{model:string, effort:string, kind?:'lesson'|'essay'|'open'}} [how] @returns {Promise<boolean>} */
  const start = async (to, ids, how) => {
    if (busy) return false;
    setBusy(true); setBad(''); setLeft([]); let ok = false;
    try {
      const r = await startRun(kid, to, ids, how), out = leftOut(r.skipped || []); ok = true; seen.current = 0; moreRef.current();
      setLeft([...(r.before ? [t(`上一批还有 ${r.before} 题没批完，这 ${r.n} 题排在后面。`, `${r.before} of the last batch are not finished; these ${r.n} come after them.`)] : []), ...(out.length ? [t(`${r.n} 题已送出，这些题跳过了：`, `${r.n} handed over; left out:`), ...out] : [])]);
    } catch (e) { const x = /** @type {import('./api.js').ApiError} */ (e); setBad(refused(x)); setLeft(leftOut((x.more && x.more.skipped) || [])) }
    setBusy(false); again(k => k + 1);
    return ok;
  };
  return { ...x, start, bad, left, busy };
}

/** Why it stopped, and what to do. @param {import('./api.js').Run} r @returns {[string, string]} */
export function why(r) {
  const n = r.left || 0, ai = AI[r.ai || 'claude'], rest = t(`还剩 ${n} 份没批。`, `${n} left.`);
  switch (r.state === 'offline' ? 'offline' : r.why) {
    case 'offline': return [t('Mac 没连上，题目已留在队列', 'The Mac does not answer; the questions stay in the queue'), t('Mac 要开着，而且你已经登录。', 'It must be on, with you signed in.')];
    case 'login': return r.ai === 'gemini' ? [t('Mac 上的 Gemini 没有登录', 'Gemini is not signed in on the Mac'), t('在 Mac 上重新登录 Gemini，然后重试。', 'Sign in to Gemini on the Mac, then try again.')] : [t('Mac 上的 Claude 没有登录', 'Claude is not signed in on the Mac'), t('在 Mac 的终端里运行 claude，再输入 /login，然后重试。', 'Run claude in the Terminal of the Mac, type /login, then try again.')];
    case 'limit': return [t(`${ai} 的额度用完了，剩 ${n} 份没批`, `The limit of ${ai} is used up, ${n} left`), r.text || t('过几个小时再试。', 'Try again in a few hours.')];
    case 'spend': return [t(`Gemini 到了这个月的花费上限，剩 ${n} 份没批`, `Gemini has reached the limit of the month, ${n} left`), t('上限在设置里改。', 'Change the limit in the settings.')];
    case 'key': return [t('Google 不接受 Mac 上的 key', 'Google does not accept the key on the Mac'), rest];
    case 'version': return [t('Mac 上的题目是旧的', 'The questions on the Mac are old'), t('把 Mac 上批改程序用的题目换成网站现在的，然后重试。', 'Give the marking program on the Mac the present questions of the site, then try again.')];
    case 'pass': return [t('Mac 上的通行证不对', 'The Mac has another pass'), t('在设置里生成一个新的，放到 Mac 上。', 'Make a new one in the settings and put it on the Mac.')];
    case 'silent': return [t('Mac 半个多小时没有动静', 'Nothing from the Mac for more than half an hour'), rest];
    default: return [t(`批改程序停下了，剩 ${n} 份没批`, `The program stopped, ${n} left`), r.text || ''];
  }
}

/** Marking by the clock: a switch and a time, stored at once. @param {{value:import('./api.js').Schedule, off?:boolean, onSaved:()=>void}} p */
export function Clock({ value, off, onSaved }) {
  const [bad, setBad] = useState(false);
  const save = async (/** @type {Partial<import('./api.js').Schedule>} */ x) => { setBad(false); try { await saveSchedule({ on: value.on, at: value.at, ai: value.ai, ...x }) } catch (e) { setBad(true) } onSaved() };
  return html`<div class="row clock"><label class="check"><input type="checkbox" checked=${value.on} disabled=${off} onChange=${(/** @type {any} */ e) => save({ on: e.target.checked })} />${t('每天定时批', 'Every day at')}</label>
    ${value.on ? html`<input type="time" class="input" aria-label=${t('定时批改的时间', 'Time of the marking')} value=${value.at} onChange=${(/** @type {any} */ e) => { if (e.target.value) save({ at: e.target.value }) }} />` : ''}
    ${value.on ? html`<p class="small muted">${t('到点会送出全部没批的数学题，不看勾选。', 'At that time all maths not marked yet is handed over, ticked or not.')}</p>` : ''}
    ${bad ? h(Note, { kind: 'bad' }, t('没有保存，请重试。', 'Not saved. Try again.')) : ''}</div>`;
}

/* ---------- one suggestion ---------- */
const SURE = () => ({ high: t('高', 'high'), medium: t('中', 'medium'), low: t('低', 'low') });
/** What the parent decided about the cause. @typedef {{type?:string, point?:string}} CauseDraft */
/** @param {Sug} s @param {CauseDraft} d */
export const causeOf = (s, d) => ({ type: d.type || s.type || '', point: d.point || s.point || '' });

/** Text of the AI with formulas, in the languages that are switched on. @param {{text:Tri, tongue:import('./comment.js').Tongue[]}} p */
const Said = ({ text, tongue }) => { const have = tongue.filter(l => text[l]); return (have.length ? have : /** @type {import('./comment.js').Tongue[]} */ (['zh', 'en', 'fr']).filter(l => text[l]).slice(0, 1)).map(l => html`<div key=${l} lang=${l}>${h(MathLine, { text: text[l] || '' })}</div>`) };

/** @param {{sug:Sug, mark:?string, value:CauseDraft, onCause:(d:CauseDraft)=>void}} p mark: what is chosen now; a right answer has no cause */
export function Suggestion({ sug: s, mark, value, onCause }) {
  const [tongue, bar] = useTongue(), lost = s.verdict === 'unclear' || (!s.verdict && s.type === 'unclear'), low = !lost && s.conf === 'low', c = causeOf(s, value), names = s.names, cause = !!s.type && s.type !== 'unclear' && mark !== 'c';
  const points = [...new Set([s.point, ...s.of].filter(p => p && names[p]))];
  return html`<div class="part ai-part"><div class="row between"><h3 class="ai-text">${t('AI 建议', 'Suggestion of the AI')}${s.verdict && s.verdict !== 'unclear' ? one('：', ': ') + result(s.verdict) : ''}</h3>${s.error.en || s.error.fr ? bar : ''}</div>
    <p class="small muted">${[AI[s.src] || t('手动导入', 'Imported'), t('把握', 'sure') + one('：', ': ') + SURE()[s.conf]].join(comma())}</p>
    ${lost ? h(Note, { kind: 'wait' }, s.verdict ? t('AI 看不清，请你判。', 'The AI cannot read it. Please mark it yourself.') : t('AI 没有找到错在哪一步。', 'The AI did not find the wrong step.')) : low ? h(Note, { kind: 'wait' }, t('AI 把握不大，请你自己看过再判。', 'The AI is not sure. Please look for yourself.')) : ''}
    ${cause ? html`<div class="gap-small"><div class="row"><span class="label">${t('第一处错', 'First mistake')}</span><b class="strong">${t(`第 ${s.step} 步`, `step ${s.step}`)}</b></div>${h(Said, { text: s.error, tongue })}
      ${s.should.zh || s.should.en || s.should.fr ? html`<h4 class="label">${t('应该这样', 'It should be')}</h4>${h(Said, { text: s.should, tongue })}` : ''}
      <div class="row gap-small">${h(Choice, { label: t('错因', 'Cause'), value: c.type, onPick: v => onCause({ ...value, type: v }), list: [['knowledge', causeName('knowledge')], ['slip', causeName('slip')], ['misread', causeName('misread')]] })}</div>
      ${points.length ? html`<label class="field gap-small">${t('知识点', 'Point')}<select class="input" value=${c.point} onChange=${(/** @type {any} */ e) => onCause({ ...value, point: e.target.value })}>${c.point ? '' : html`<option value="">${t('没选', 'none')}</option>`}${points.map(p => html`<option key=${p} value=${p}>${t(names[p].zh || names[p].en || p, names[p].en || names[p].zh || p)}</option>`)}</select></label>` : ''}</div>` : ''}
    ${s.note ? html`<div class="gap-small"><h4 class="label">${t('AI 写给你的话', 'A note for you')}</h4>${h(MathLine, { text: s.note })}</div>` : ''}
    ${s.reading.length ? html`<details open=${lost || low}><summary>${t(`AI 读到的步骤，${s.reading.length} 行`, `What the AI read, ${s.reading.length} lines`)}</summary><ol class="needs">${s.reading.map((x, i) => html`<li key=${i} class=${cause && i + 1 === s.step ? 'wrong-text' : ''}>${h(MathLine, { text: x })}</li>`)}</ol></details>` : ''}</div>`;
}
