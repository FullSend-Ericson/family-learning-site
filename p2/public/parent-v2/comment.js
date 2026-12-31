// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* A comment for the child in Chinese, English and French, with a switch for each (hard rule 6, D-061). One language is enough; the server keeps them all. */
import { h, html, useEffect, useState } from './view.js';
import { t } from './text.js';
import { Button } from './ui.js';
import { getPhrases } from './api.js';

/** @typedef {{zh?:string, en?:string, fr?:string}} Tri */
/** @typedef {'zh'|'en'|'fr'} Tongue */
const TONGUES = /** @type {Tongue[]} */ (['zh', 'en', 'fr']), NAMES = { zh: '中文', en: 'English', fr: 'Français' }, KEY = 'exp.parent';   // the same choice as on the old page
/** What was chosen: "zh", "en fr"...; "all" is from before the switches. */
const saved = () => { let v = ''; try { v = localStorage.getItem(KEY) || '' } catch (e) { } const l = v === 'all' ? TONGUES : TONGUES.filter(x => v.split(' ').includes(x)); return l.length ? l : [TONGUES[0]] };

/** Three switches, any of them together, one at least (D-061); the choice is kept. @returns {[Tongue[], any]} */
export function useTongue() {
  const [v, set] = useState(saved);
  const flip = (/** @type {Tongue} */ l) => { const n = TONGUES.filter(x => (x === l ? !v.includes(x) : v.includes(x))); if (!n.length) return; set(n); try { localStorage.setItem(KEY, n.join(' ')) } catch (e) { } };
  return [v, html`<div class="choice" role="group" aria-label=${t('评语的语言，可以多选', 'Languages of the comment, one or more')}>${TONGUES.map(l => html`<button type="button" key=${l} aria-pressed=${String(v.includes(l))} onClick=${() => flip(l)}>${NAMES[l]}</button>`)}</div>`];
}
/** A comment to read; when none of the chosen languages is there, one that is. @param {{text:Tri, tongue:Tongue[]}} p */
export const TriText = ({ text, tongue }) => {
  const l = tongue.filter(x => text[x]);
  return (l.length ? l : TONGUES.filter(x => text[x]).slice(0, 1)).map(x => html`<p key=${x} lang=${x}>${text[x]}</p>`);
};

/** The ones that come with the site have three languages: for maths, and for French. @type {Tri[]} */
const READY = [{ zh: '步骤完整，很好', en: 'Complete and clear', fr: 'Complet et clair' }, { zh: '结论正确，缺少理由', en: 'Right, but give the reasons', fr: 'Conclusion juste, mais il manque les justifications' },
  { zh: '没有写完', en: 'Not finished', fr: 'Inachevé' }, { zh: '图要标出条件', en: 'Mark the given facts in the figure', fr: 'Indiquer les données sur la figure' }];
/** @type {Tri[]} */
const FRENCH = [{ zh: '意思对，注意语法', en: 'The meaning is right; watch the grammar', fr: 'Le sens est juste ; attention à la grammaire' }, { zh: '没有答到问题', en: 'This does not answer the question', fr: 'Cela ne répond pas à la question' },
  { zh: '注意重音和拼写', en: 'Watch the accents and the spelling', fr: 'Attention aux accents et à l’orthographe' }, { zh: '请用完整句子回答', en: 'Answer in full sentences', fr: 'Répondre par des phrases complètes' }];
/** @type {?Promise<string[]>} */
let own = null;
/** After the list was changed in the settings. */
export const forgetPhrases = () => { own = null };
/** @param {string} s the subject @returns {Tri[]} the parent's list, else the ready ones; French: its own, and what the parent has added */
function usePhrases(s) {
  const [l, set] = useState(/** @type {string[]} */ ([]));
  useEffect(() => { let on = true; if (!own) { own = getPhrases().then(x => x.list); own.catch(() => { own = null }) } own.then(x => { if (on) set(x) }, () => { }); return () => { on = false } }, []);
  if (s === 'fr') return [...FRENCH, ...l.filter(z => ![...READY, ...FRENCH].some(r => r.zh === z)).map(z => ({ zh: z }))];
  return l.length ? l.map(z => READY.find(r => r.zh === z) || { zh: z }) : READY;
}

/** Write or change the comment. onChange: the page saves it together with the mark, there is no button here. onDirty: something is written and not saved. s: the subject @param {{s?:string, value:Tri, onSave?:(v:Tri)=>void, busy?:boolean, onDirty?:(d:boolean)=>void, onChange?:(v:Tri)=>void}} p */
export function CommentBox({ s = 'ma', value, onSave, busy, onDirty, onChange }) {
  const [now, set] = useState(/** @type {Tri} */ ({ ...value })), [tongue, bar] = useTongue(), changed = TONGUES.some(l => (now[l] || '') !== (value[l] || ''));
  useEffect(() => { if (onDirty) onDirty(changed) }, [changed]);
  const list = usePhrases(s), put = (/** @type {Tri} */ v) => { set(v); if (onChange) onChange(v) };
  /** Added after what is there, in every language it has; one of the parent's own goes to the first language that is switched on. @param {Tri} p */
  const add = p => { const x = p.en ? p : { [tongue[0]]: p.zh }, v = { ...now }; for (const l of TONGUES) if (x[l] && !(v[l] || '').includes(x[l])) v[l] = v[l] ? `${v[l]} ${x[l]}` : x[l]; put(v) };
  const missing = TONGUES.filter(l => !now[l]), some = missing.length < 3;
  return html`<div class="stack"><div class="row between"><h3>${t('给孩子的点评', 'Comment for the child')}</h3>${bar}</div>
    <div class="chips" role="group" aria-label=${t('常用评语', 'Common comments')}>${list.map(p => html`<button type="button" class="chip" key=${p.zh} onClick=${() => add(p)}>${t(p.zh || '', p.en || p.zh || '')}</button>`)}</div>
    ${tongue.map(l => html`<label class="field" key=${l}>${NAMES[l]}<textarea class="input low" lang=${l} rows="2" value=${now[l] || ''} onInput=${(/** @type {any} */ e) => put({ ...now, [l]: e.target.value })}></textarea></label>`)}
    ${some && missing.length ? html`<p class="small muted">${t(`还没写：${missing.map(l => NAMES[l]).join('、')}。只写一种也可以。`, `Not written: ${missing.map(l => NAMES[l]).join(', ')}. One language is enough.`)}</p>` : ''}
    ${onSave ? html`<div>${h(Button, { kind: 'main', disabled: !changed || busy, onClick: () => onSave(now) }, t('保存点评', 'Save the comment'))}</div>` : ''}</div>`;
}
