// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The invisible timer of the child's study time (README 7). Loaded on every child page but home.html.
   A second counts only for a child, while the page is visible and the child did something in the last 2 minutes (touch, key, scroll)
   or audio or video plays. One tab counts at a time: a heartbeat in localStorage. The seconds wait in localStorage by child, subject and
   local day (so midnight splits them) until POST /api/time {s, d, sec} takes them: every 60 seconds and when the page is left.
   The same seconds are also kept for the open exercise (French) or question (maths): window.timerItem() names it, '' when nothing is being worked on.
   They wait in localStorage by child and item until a check takes them: itemTime.get(item) goes with the check, itemTime.took(item, n) when the
   server has it. Nothing of this is shown to the child. */
const Q = 'timer.q', IT = 'timer.item', OWN = 'timer.own', ME = Math.random().toString(36).slice(2), IDLE = 120000;
let last = Date.now(), kid = '', busy = false;
/** @returns {string} fr, ma, en or '' (not counting) */
const subject = () => { const w = /** @type {any} */ (window); if (typeof w.timerSubject === 'function') return w.timerSubject() || ''; return /math\.html$/.test(location.pathname) ? 'ma' : '' };
const day = () => { const d = new Date(), p = (/** @type {number} */ n) => String(n).padStart(2, '0'); return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}` };
/** @returns {Record<string, number>} */
const read = () => { try { return JSON.parse(localStorage.getItem(Q) || '{}') || {} } catch (e) { return {} } };
/** @param {Record<string, number>} q */
const write = q => { try { localStorage.setItem(Q, JSON.stringify(q)) } catch (e) { } };
/** @returns {Record<string, number>} */
const items = () => { try { return JSON.parse(localStorage.getItem(IT) || '{}') || {} } catch (e) { return {} } };
/** seconds more (or less) for one item; the oldest of more than 300 is dropped @param {string} item @param {number} n */
const addItem = (item, n) => {
  const o = items(), k = kid + '|' + item, v = (o[k] || 0) + n; delete o[k]; if (v >= 1) o[k] = v;
  for (const x of Object.keys(o).slice(0, -300)) delete o[x];
  try { localStorage.setItem(IT, JSON.stringify(o)) } catch (e) { }
};
/** @type {any} */ (window).itemTime = {
  /** @param {string} item @returns {number | undefined} */
  get: item => (kid && items()[kid + '|' + item]) || undefined,
  /** @param {string} item @param {number | undefined} n */
  took: (item, n) => { if (kid && n) addItem(item, -n) },
};
const act = () => { last = Date.now() };
for (const ev of ['pointerdown', 'touchstart', 'keydown', 'input', 'wheel', 'scroll']) addEventListener(ev, act, { capture: true, passive: true });
const playing = () => Array.from(document.querySelectorAll('audio,video')).some(m => !(/** @type {HTMLMediaElement} */ (m)).paused && !(/** @type {HTMLMediaElement} */ (m)).ended);
/* this tab counts if it holds the heartbeat, or the heartbeat of another tab is older than 4 seconds */
function mine() {
  const now = Date.now(); let o = null; try { o = JSON.parse(localStorage.getItem(OWN) || 'null') } catch (e) { }
  if (o && o.id !== ME && now - o.t < 4000) return false;
  try { localStorage.setItem(OWN, JSON.stringify({ id: ME, t: now })) } catch (e) { }
  return true;
}
setInterval(() => {
  if (!kid || document.hidden) return;
  const s = subject(); if (!s || !(Date.now() - last < IDLE || playing()) || !mine()) return;
  const q = read(), k = kid + '|' + s + '|' + day(); q[k] = (q[k] || 0) + 1; write(q);
  const w = /** @type {any} */ (window), item = typeof w.timerItem === 'function' ? w.timerItem() : ''; if (item) addItem(item, 1);
}, 1000);
/** only what this child did: on a shared device the time of another child waits until that child is back @returns {[string, number][]} */
const own = () => Object.entries(read()).filter(([k]) => k.startsWith(kid + '|') && k.split('|').length === kid.split('|').length + 2);
/** @param {string} k @param {number} n */
const take = (k, n) => { const q = read(); q[k] = Math.max(0, (q[k] || 0) - n); if (q[k] < 1) delete q[k]; write(q) };
/** @param {string} k @param {number} n */
const post = (k, n) => { const [s, d] = k.slice(kid.length + 1).split('|'); return fetch('/api/time', { method: 'POST', credentials: 'same-origin', keepalive: true, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ s, d, sec: n }) }) };
/* while the page stays: a part leaves the queue only when the server took it; offline it waits for the next time */
async function send() {
  if (!kid || busy) return; busy = true;
  try {
    for (const [k, v] of own()) for (let left = Math.floor(v); left >= 1;) {
      const n = Math.min(120, left), r = await post(k, n);
      if (r.status === 400) { take(k, v); break }            // not a time the server takes: drop it, do not try for ever
      if (!r.ok) return;
      take(k, n); left -= n;
    }
  } catch (e) { } finally { busy = false }
}
/* when the page is left there is no time for an answer: the parts go out with keepalive and leave the queue at once (only when online) */
function leave() {
  if (!kid || !navigator.onLine) return;
  for (const [k, v] of own()) for (let left = Math.floor(v); left >= 1;) { const n = Math.min(120, left); take(k, n); post(k, n).catch(() => { }); left -= n }
}
setInterval(send, 60000);
addEventListener('pagehide', leave);
document.addEventListener('visibilitychange', () => { if (document.hidden) leave() });
fetch('/api/me', { credentials: 'same-origin' }).then(r => r.json()).then(d => { kid = d && d.user && d.user.role === 'kid' ? String(d.user.id) : ''; if (kid) send() }).catch(() => { });
