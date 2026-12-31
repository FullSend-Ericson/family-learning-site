// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Settings of the AI marking: the pass for the Mac, a test call, the clock, Gemini with its limit, and how often the parent agreed. */
import { h, html, useEffect, useRef, useState } from './view.js';
import { t } from './text.js';
import { dropPass, getAgent, getAgree, makePass, pingMac, saveGemini, saveSchedule } from './api.js';
import { Button, Choice, Failure, Loading, Note, useLoad } from './ui.js';
import { AI, Clock } from './ai.js';
import { link } from './nav.js';

/** @typedef {import('./api.js').Agent} Agent */
/** A command to copy: the site has no https, so the clipboard is only reached by a selection. @param {{text:string, label:string, secret?:boolean}} p */
function Copy({ text, label, secret }) {
  const box = useRef(/** @type {any} */ (null)), [done, setDone] = useState(/** @type {''|'ok'|'bad'} */ (''));
  useEffect(() => setDone(''), [text]);
  const copy = () => {      // a browser copies nothing out of a password field: for this moment it is a text field (nothing is drawn in between)
    const e = box.current; let ok = false; e.type = 'text'; e.focus(); e.select();
    try { ok = document.execCommand('copy') } catch (x) { }
    if (ok && secret) e.type = 'password';
    setDone(ok ? 'ok' : 'bad');
  };
  return html`<div class="stack"><div class="row"><input class="input grow code" readonly ref=${box} aria-label=${label} value=${text} type=${secret && done !== 'bad' ? 'password' : 'text'} onFocus=${() => box.current.select()} />${h(Button, { onClick: copy }, done === 'ok' ? t('已复制', 'Copied') : t('复制', 'Copy'))}</div>
    ${done === 'bad' ? h(Note, { kind: 'bad' }, t('没有复制成功。点一下格子，再按 ⌘C。', 'Not copied. Click the box, then press ⌘C.')) : ''}</div>`;
}
/** Asks for the secret, so that it is not in the history of the Terminal, and stores only what can be one: a wrong paste is said, not saved. @param {string} f @param {string} form */
const put = (f, form) => `(umask 077; mkdir -p ~/.family-learning-site; read -rs "x?Paste, then Enter: "; if [[ $x =~ '^${form}$' ]]; then echo "$x" > ~/.family-learning-site/${f}; echo; echo Saved.; else echo; echo "Not saved: this is something else. Copy again."; fi)`;

/** @param {{a:Agent, again:()=>any}} p */
function Pass({ a, again }) {
  const [pass, setPass] = useState(''), [bad, setBad] = useState(false), [ask, setAsk] = useState(''), [busy, setBusy] = useState(false), said = a.ping?.said || '', calling = said === 'calling';
  useEffect(() => { if (!calling) return; const x = setTimeout(again, 1000); return () => clearTimeout(x) }, [a]);
  const run = async (/** @type {() => Promise<any>} */ f) => { if (busy) return; setBusy(true); setBad(false); setAsk(''); try { await f() } catch (e) { setBad(true) } await again().catch(() => { }); setBusy(false) };
  const fresh = () => run(async () => { setPass((await makePass()).pass) });
  /** @type {Record<string, ['ok'|'bad'|'wait', string]>} */
  const words = { calling: ['wait', t('正在叫 Mac…', 'Calling the Mac…')], ok: ['ok', t('连上了：Mac 收到通知，批改程序能启动。', 'It works: the Mac heard the call and started the program.')], busy: ['ok', t('连上了：Mac 正在批改。', 'It works: the Mac is marking.')],
    pass: ['bad', t('Mac 有回应，但它的通行证不是这个网站现在的。请生成一个新的，再放到 Mac 上。', 'The Mac answers, but with another pass. Make a new one and put it on the Mac.')], none: ['bad', t('Mac 没有回应。它要开着，你已经登录，批改程序也装好了。', 'No answer. The Mac must be on, with you signed in and the program installed.')] };
  return html`<div class="setting"><h2>${t('连接 Mac', 'The Mac')}</h2><p class="muted">${a.on ? t('通行证已经生成。Mac 上的批改程序只能取排队的题、交回建议，别的都不能做。', 'There is a pass. With it the program on the Mac can only fetch queued questions and hand in suggestions.') : t('还没有开启。先生成一个通行证，放到 Mac 上。', 'Off. Make a pass first and put it on the Mac.')}</p><p class="small muted">${t('公开版不含 Mac 上的批改程序，要自己准备。它从 ~/.family-learning-site 读通行证。', 'The marking program for the Mac is not part of this public version; you need your own. It reads the pass from ~/.family-learning-site.')}</p>
    ${pass && a.on ? html`<div class="stack gap-small">${h(Note, { kind: 'wait' }, t('通行证只显示这一次。离开这一页就看不到了。', 'The pass is shown only now. It is gone when you leave this page.'))}
      <p class="small">${t('1. 在 Mac 的终端里运行这一行，它会等你粘贴：', '1. Run this line in the Terminal of the Mac; it waits for you to paste:')}</p>${h(Copy, { text: put('pass', '[0-9a-f]{64}'), label: t('命令', 'Command') })}<p class="small">${t('2. 复制通行证，粘贴到终端，按回车。粘贴的内容不会显示出来。', '2. Copy the pass, paste it into the Terminal and press Enter. It is not shown there.')}</p>${h(Copy, { text: pass, label: t('通行证', 'Pass'), secret: true })}</div>` : ''}
    ${words[said] && a.on ? html`<div class="gap-small">${h(Note, { kind: words[said][0] }, words[said][1])}</div>` : ''}${bad ? html`<div class="gap-small">${h(Note, { kind: 'bad' }, t('没有成功，请重试。', 'That did not work. Try again.'))}</div>` : ''}
    <div class="row">${a.on ? h(Button, { kind: 'main', disabled: busy || calling, onClick: () => run(pingMac) }, t('测试连接', 'Test the connection')) : ''}
      ${h(Button, { kind: a.on ? 'edge' : 'main', disabled: busy, onClick: () => { if (a.on) setAsk('new'); else fresh() } }, a.on ? t('换一个通行证', 'New pass') : t('生成通行证', 'Make a pass'))}${a.on ? h(Button, { disabled: busy, onClick: () => setAsk('stop') }, t('停止自动批改', 'Stop')) : ''}</div>
    ${ask ? html`<div class="danger-box stack" role="alert"><p class="strong">${ask === 'new' ? t('换了以后，旧的马上失效，要把新的放到 Mac 上才能再批。', 'The old pass ends at once; marking goes on after the new one is on the Mac.') : t('停止以后，AI 不再取题，定时也关掉。排队的题和还没确认的建议都留着。再开要重新生成通行证。', 'No more questions are fetched and the clock is off. The queue and the suggestions stay. To start again you need a new pass.')}</p>
      <div class="row">${h(Button, { kind: 'main', onClick: () => { if (ask === 'new') fresh(); else run(async () => { setPass(''); await dropPass() }) } }, ask === 'new' ? t('换', 'New pass') : t('停止', 'Stop'))}${h(Button, { onClick: () => setAsk('') }, t('不换了', 'Cancel'))}</div></div>` : ''}</div>`;
}

/** @param {{a:Agent, again:()=>any}} p */
function Gemini({ a, again }) {
  const g = a.geminiSet, [limit, setLimit] = useState(String(g.limit)), [said, setSaid] = useState(/** @type {''|'ok'|'bad'|'refresh'} */ (''));
  const save = async (/** @type {{model?:string, limit?:number}} */ x) => {
    setSaid('');
    try { await saveGemini({ model: g.model, limit: g.limit, ...x }) } catch (e) { setSaid('bad'); return }
    try { await again(); setSaid('ok') } catch (e) { setSaid('refresh') }
  };
  const n = Number(limit), good = limit.trim() !== '' && n >= 0 && n <= 100;
  return html`<div class="setting"><h2>Gemini</h2><p class="muted">${t('在批改页可以直接选用你的 Gemini 订阅里的模型（不需要 key）。下方仅用于另外按量付费的 Google API key。', 'The models of your Gemini subscription can be chosen directly on the marking page (no key needed). Below is only for a separate paid Google API key.')}</p><p class="muted">${a.gemini ? t('Mac 上有 key，可以选它批。用它要另外付钱给 Google。', 'There is a key on the Mac, so it can be chosen. Google charges for it.') : t('Mac 上还没有 key，所以现在只能用 Claude 或 Gemini 订阅。要用付费的 key：免费的，Google 会拿内容去改进产品。在 Mac 的终端里运行下面这一行，粘贴 key，按回车，再点“测试连接”。', 'No key on the Mac, so only a Claude or Gemini subscription can be used. Take a paid key: with a free one Google uses the content for its products. Run this line in the Terminal of the Mac, paste the key, press Enter, then test the connection.')}</p>
    ${a.gemini ? '' : html`<div class="gap-small">${h(Copy, { text: put('gemini.key', '[A-Za-z0-9._-]{20,200}'), label: t('命令', 'Command') })}</div>`}
    <div class="stack gap-small">${h(Choice, { label: t('Gemini 的模型', 'Gemini model'), value: g.model, onPick: v => save({ model: v }), list: [['gemini-4-carbon', 'Gemini 4 Carbon'], ['gemini-3.8-flash', 'Gemini 3.8 Flash']] })}
      <p class="small muted">${t('Carbon 一题约 0.10 美元；Flash 约 0.04 美元，看图和推理弱一些。是估算。', 'Carbon costs about 0.10 US dollars a question; Flash about 0.04 and is weaker. An estimate.')}</p>
      <label class="field">${t('每月最多花多少美元，到了就停', 'US dollars a month at most, then it stops')}<span class="row"><input class="input short" type="number" min="0" max="100" step="1" value=${limit} onInput=${(/** @type {any} */ e) => { setLimit(e.target.value); setSaid('') }} />${h(Button, { disabled: !good || n === g.limit, onClick: () => save({ limit: n }) }, t('保存', 'Save'))}</span></label>
      <p class="small muted">${t(`这个月用了约 ${g.spent.toFixed(2)} 美元。`, `About ${g.spent.toFixed(2)} US dollars this month.`)}</p>
      ${said ? h(Note, { kind: said === 'ok' ? 'ok' : 'bad' }, said === 'ok' ? t('已保存。', 'Saved.') : said === 'refresh' ? t('已保存，但刷新显示失败，请刷新页面。', 'Saved, but could not refresh; reload the page.') : t('没有保存，请重试。', 'Not saved. Try again.')) : ''}</div></div>`;
}

const Agree = () => {
  const { o } = useLoad(getAgree, []), l = o ? /** @type {const} */ (['claude', 'gemini']).filter(k => o[k].n) : [];
  return html`<div class="setting"><h2>${t('你同意了几份', 'How often you agreed')}</h2>${!o ? '' : l.length ? l.map(k => html`<p key=${k}>${t(`${AI[k]}：最近 ${o[k].n} 份，照样同意 ${o[k].same} 份，改了或没要 ${o[k].n - o[k].same} 份。`, `${AI[k]}: of the last ${o[k].n}, ${o[k].same} taken as they were, ${o[k].n - o[k].same} changed or dropped.`)}</p>`) : html`<p class="muted">${t('还没有确认过的建议。', 'No suggestion confirmed yet.')}</p>`}
    <p class="small muted">${t('最多算最近 60 份，AI 说看不清的不算。先逐份看满 20 份，再决定信它多少。', 'The last 60 at most, without those the AI could not read. Look at 20 one by one before you rely on it.')}</p></div>`;
};

/** @param {{kid:string}} p */
export function AiBlock({ kid }) {
  const { o: a, error, reload } = useLoad(getAgent, []), again = () => reload(true);
  if (!a) return error ? h(Failure, { error, onRetry: reload }) : h(Loading, {});
  return html`<h1>${t('AI 批改', 'AI marking')}</h1><p class="lead">${t('AI 只给建议，你确认以后才计入成绩。题目和手写会发给它，不带孩子的名字。', 'The AI only suggests; nothing counts before you confirm it. It gets the question and the handwriting, without names.')}</p>
    ${h(Pass, { a, again })}
    <div class="setting"><h2>${t('定时批改', 'Marking by the clock')}</h2><p class="muted">${t('到点有题才批，没有就什么也不做。Mac 要开着。', 'Only when there is something to mark. The Mac must be on.')}</p>${h(Clock, { value: a.schedule, off: !a.on, onSaved: again })}
      ${a.gemini && a.schedule.on ? html`<div class="gap-small">${h(Choice, { label: t('定时批改交给谁', 'Which AI by the clock'), value: a.schedule.ai, onPick: async v => { await saveSchedule({ ...a.schedule, ai: v }).catch(() => { }); again() }, list: [['claude', AI.claude], ['gemini', AI.gemini]] })}</div>` : ''}</div>
    ${h(Gemini, { key: String(a.geminiSet.limit), a, again })}${h(Agree, {})}
    <div class="setting"><h2>${t('手动导出和导入', 'Export and import by hand')}</h2><p class="muted">${t('在“批改”的数学清单里勾选题目，清单下面可以存成 PDF、导出给 Claude 项目、导入结果。导出的内容不含孩子名字。', 'Tick questions in the maths list of the marking; below it you can save them as a PDF, export them for a Claude project and import the result. The export has no names.')}</p><div class="row"><a class="btn btn-edge" href=${link('grade', kid, { s: 'ma' })}>${t('去批改', 'Go to the marking')}</a></div></div>`;
}
