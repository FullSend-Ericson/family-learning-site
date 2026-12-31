// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Settings, "answers to confirm": what the French books leave open (written by an AI) or print in a doubtful way. One question after the other: confirm, change, or go back to the book. */
import { h, html, useState } from './view.js';
import { t } from './text.js';
import { Button, Choice, Empty } from './ui.js';

/** @typedef {import('./api.js').OpenAnswer} OpenAnswer */
/** @typedef {{ok?:true, undo?:true, model?:string, models?:Record<string, string>, key?:Record<string, string[]>}} Decision */

/** The text of the question: gaps as dots, no signs of the source. @param {string} [s] */
const plain = s => (s || '').replace(/\{\{\d+\}\}/g, '……').replace(/\*\*/g, '');
/** @param {import('./api.js').OpenGap} g @param {string[]} l */
const words = (g, l) => l.map(k => (k === '' ? t('（空着）', '(empty)') : g.opts ? [...k].map(c => g.opts?.[c] || c).join(' + ') : k)).join(' / ');

/** The gaps of one sentence belong together. @param {import('./api.js').OpenGap[]} gaps */
const sentences = gaps => { const l = /** @type {import('./api.js').OpenGap[][]} */ ([]); for (const g of gaps) { const z = l[l.length - 1]; if (z && z[0].n === g.n && z[0].text === g.text) z.push(g); else l.push([g]) } return l };
/** The sentence with its answers in the gaps. @param {string} s @param {import('./api.js').OpenGap[]} l */
const filled = (s, l) => s.split(/\{\{(\d+)\}\}/).map((p, i) => { if (i % 2 === 0) return plain(p); const g = l.find(z => String(z.slot) === p); return g ? html`<b class="strong">${words(g, g.key)}</b>` : '……' });

/** @param {{x:OpenAnswer, busy:boolean, onSend:(b:Decision)=>void}} p */
function One({ x, busy, onSend }) {
  const [edit, setEdit] = useState(false), [mod, setMod] = useState(/** @type {Record<string, string>} */ ({})), [gap, setGap] = useState(/** @type {Record<string, string>} */ ({}));
  const no = x.id.split('-').pop();   // the number printed in the book
  const changed = x.models.some(m => m.book !== undefined) || x.gaps.some(g => g.book);
  const send = () => {
    /** @type {Decision} */
    const b = { ok: true }, models = Object.fromEntries(x.models.filter(m => m.n).map(m => [m.n, mod[m.n] ?? m.model]).filter(([n, v]) => v !== (x.models.find(m => m.n === n)?.book ?? x.models.find(m => m.n === n)?.model)));
    const whole = x.models.find(m => !m.n), key = Object.fromEntries(x.gaps.filter(g => !g.fixed && (gap[g.slot] !== undefined || g.book)).map(g => [String(g.slot), gap[g.slot] !== undefined ? gap[g.slot].split('/').map(s => s.trim()).filter(Boolean) : g.key]));
    if (whole && (mod[''] !== undefined || whole.book !== undefined)) b.model = mod[''] ?? whole.model;
    if (Object.keys(models).length) b.models = models;
    if (Object.keys(key).length) b.key = key;
    onSend(b);
  };
  return html`<div class="setting open-answer"><div class="row between"><h2>${t(`第 ${x.page} 页，第 ${no} 题`, `Page ${x.page}, exercise ${no}`)}</h2>
      <span class=${'tag ' + (x.checked ? 'need-yes' : 'need-partly')}>${x.checked ? (changed ? t('你已修改', 'Changed by you') : t('你已确认', 'Confirmed by you')) : x.again ? t('书改过，请再看一次', 'The book changed, look again') : x.check === 'ai' ? t('AI 写的答案', 'Written by an AI') : t('书上有疑问', 'Doubtful in the book')}</span></div>
    ${x.inst ? html`<p lang="fr">${plain(x.inst)}</p>` : ''}${(x.desk || []).map(s => html`<p class="muted" key=${s}>${s}</p>`)}
    <ul class="open-list">${x.models.map(m => html`<li key=${'m' + m.n}>${m.text ? html`<p lang="fr">${m.n ? m.n + '. ' : ''}${plain(m.text)}</p>` : ''}
        ${edit ? html`<textarea class="input" lang="fr" rows="3" aria-label=${t(`第 ${m.n} 小题的参考答案`, `Model answer ${m.n}`)} value=${mod[m.n] ?? m.model} onInput=${(/** @type {any} */ e) => setMod({ ...mod, [m.n]: e.target.value })}></textarea>` : html`<p lang="fr"><b class="strong">${plain(m.model)}</b></p>`}
        ${m.book !== undefined ? html`<p class="small muted">${t('原来：', 'Before: ')}<span lang="fr">${plain(m.book)}</span></p>` : ''}</li>`)}
      ${sentences(x.gaps).map(l => { const a = l[0], inside = l.every(g => a.text.includes(`{{${g.slot}}}`)), many = l.length > 1; return html`<li key=${'g' + a.slot}><p lang="fr">${a.n}. ${inside && !edit ? filled(a.text, l) : plain(a.text)}</p>
        ${l.map(g => html`<div key=${g.slot}>${edit && !g.fixed ? html`${many ? html`<p class="small muted">${t(`第 ${g.i} 个空`, `Gap ${g.i}`)}</p>` : ''}${g.opts ? h(Choice, { label: t(`第 ${g.n} 小题的答案`, `Answer ${g.n}`), value: gap[g.slot] ?? (g.key.length > 1 ? '' : g.key[0]), onPick: v => setGap({ ...gap, [g.slot]: v }), list: Object.entries(g.opts) })
            : html`<input class="input" lang="fr" aria-label=${t(`第 ${g.n} 小题第 ${g.i} 个空的答案，几种写法用 / 隔开`, `Answer ${g.n}, gap ${g.i}, several ways with / between them`)} value=${gap[g.slot] ?? g.key.join(' / ')} onInput=${(/** @type {any} */ e) => setGap({ ...gap, [g.slot]: e.target.value })} />`}`
          : inside && !edit ? '' : html`<p lang="fr"><b class="strong">${words(g, g.key)}</b></p>`}
          ${g.book ? html`<p class="small muted">${many ? t(`第 ${g.i} 个空原来：`, `Gap ${g.i} before: `) : t('原来：', 'Before: ')}<span lang="fr">${words(g, g.book)}</span></p>` : ''}</div>`)}</li>` })}</ul>
    ${edit && x.gaps.some(g => !g.fixed && !g.opts) ? html`<p class="small muted">${t('几种写法都算对时，用 / 隔开，第一种会显示给孩子。以前的成绩不会自己变，受影响的作答列在“答案改动”。', 'Several right ways: put / between them; the first one is shown. Earlier marks stay; what is affected is listed under “Changed answers”.')}</p>` : ''}
    <div class="row">${edit ? html`${h(Button, { kind: 'main', disabled: busy, onClick: send }, t('保存修改', 'Save the change'))}${h(Button, { kind: 'text', disabled: busy, onClick: () => { setEdit(false); setMod({}); setGap({}) } }, t('不改了', 'Cancel'))}`
      : html`${x.checked ? '' : h(Button, { kind: 'main', disabled: busy, onClick: () => onSend({ ok: true }) }, t('答案没问题', 'The answer is right'))}${h(Button, { disabled: busy, onClick: () => setEdit(true) }, t('修改答案', 'Change the answer'))}${x.checked ? h(Button, { kind: 'text', disabled: busy, onClick: () => onSend({ undo: true }) }, t('撤回，恢复书上的', 'Take back, as in the book')) : ''}`}</div></div>`;
}

/** @param {{list:OpenAnswer[], busy:boolean, onSend:(x:OpenAnswer, b:Decision)=>void}} p */
export function OpenAnswers({ list, busy, onSend }) {
  const left = list.filter(x => !x.checked), [all, setAll] = useState(!left.length && list.length > 0), show = all ? list.filter(x => x.checked) : left, books = [...new Set(show.map(x => x.title))];
  return html`<h1>${t('待确认的答案', 'Answers to confirm')}</h1><p class="muted">${t('书上没有答案、由 AI 写的，或答案册可能印错的题。你确认或修改以后，孩子看到的和判分用的就是你定的答案。', 'Questions without an answer in the book (written by an AI) or with a doubtful one. What you decide is what the children see and what is used for marking.')}</p>
    ${list.length ? h(Choice, { label: t('看哪些', 'Which'), value: all ? '1' : '', onPick: v => setAll(v === '1'), list: [['', t(`待确认 ${left.length}`, `Open ${left.length}`)], ['1', t(`已确认 ${list.length - left.length}`, `Confirmed ${list.length - left.length}`)]] }) : ''}
    ${show.length ? books.map(b => html`<section key=${b}><h2 class="gap-top" lang="fr">${b}</h2>${show.filter(x => x.title === b).map(x => h(One, { key: x.id + (x.checked || ''), x, busy, onSend: d => onSend(x, d) }))}</section>`) : h(Empty, { title: all ? t('还没有确认过的', 'None confirmed yet') : t('都确认过了', 'Nothing is open') }, '')}`;
}
