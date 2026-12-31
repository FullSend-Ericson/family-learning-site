// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The menu with the child's name at the end of the top bar, the same on every child page: text size, language, sign out. Nothing is made anew here: the controls that the pages
   draw (data-act, data-klang, data-exlang, data-h) are moved into the menu, so their functions stay where they are. The pages draw their bar again and again; an open menu stays open. */
const PICK = '[data-act=fs]', LANG = '[data-exlang],[data-klang]', OUT = '[data-act=lock],[data-act=out],[data-h=out]';
let open = false;
/** The French course says both languages itself; on the other pages kid-top.js gives the French. @param {string} en @param {string} fr */
const say = (en, fr) => { if (!document.documentElement.classList.contains('kfr')) return en; let l = 'both'; try { l = localStorage.getItem('ex.lang') || 'both' } catch (e) { } return l === 'en' ? en : l === 'fr' ? fr : `<span class="bi"><span class="en" lang="fr">${fr}</span><span class="cn" lang="en">${en}</span></span>` };
/** @param {boolean} on */
function set(on) { open = on; const m = document.querySelector('.kmenu'); if (!m) return; const b = m.querySelector('button'), p = /** @type {HTMLElement} */ (m.querySelector('.kmenu-p')); if (b) b.setAttribute('aria-expanded', String(on)); p.hidden = !on }
/** @param {HTMLElement|null} bar @param {string} name */
export function fold(bar, name) {
  if (!bar || bar.querySelector('.kmenu')) return; const out = bar.querySelector(OUT); if (!out) return;
  const f = document.activeElement, was = f instanceof HTMLElement && f.dataset.act === 'fs' ? f.dataset.v : open && last;   // A+ draws the bar again: the focus stays on it
  const m = document.createElement('div'); m.className = 'kmenu';
  m.innerHTML = `<button type="button" class="k-btn" aria-expanded="${open}" aria-controls="kmenu-p"><span translate="no" lang="und"></span><span aria-hidden="true">▾</span></button><div class="kmenu-p" id="kmenu-p"${open ? '' : ' hidden'}></div>`;
  /** @type {HTMLElement} */ (m.querySelector('[lang=und]')).textContent = name || '☰';
  const p = /** @type {HTMLElement} */ (m.querySelector('.kmenu-p')), size = bar.querySelectorAll(PICK), lang = bar.querySelector(LANG);
  if (size.length) { const r = document.createElement('div'); r.className = 'kmenu-r'; r.innerHTML = `<span>${say('Text size', 'Taille du texte')}</span>`; r.append(...size); p.append(r) }
  const l = document.createElement('span'); l.className = 'kmenu-l'; l.innerHTML = say('Language', 'Langue'); p.append(l); if (lang) p.append(lang); else if (!document.documentElement.classList.contains('kid')) l.remove();
  p.append(out); bar.append(m); out.innerHTML = say('Sign out', 'Se déconnecter');
  if (open && was) { const b = /** @type {HTMLElement|null} */ (p.querySelector(`${PICK}[data-v="${was}"]`)); if (b) b.focus({ preventScroll: true }) }
}
/** @type {string|undefined} */
let last;
document.addEventListener('click', e => {
  const t = /** @type {Element} */ (e.target), m = t.closest('.kmenu'); const s = /** @type {HTMLElement|null} */ (t.closest(PICK)); last = s ? s.dataset.v : undefined;
  if (m && t.closest('.kmenu>button')) set(!open); else if (open && !m) set(false);
}, true);
document.addEventListener('keydown', e => { if (e.key === 'Escape' && open) { set(false); const b = /** @type {HTMLElement|null} */ (document.querySelector('.kmenu>button')); if (b) b.focus() } });
