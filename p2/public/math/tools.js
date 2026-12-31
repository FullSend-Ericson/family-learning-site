// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Ruler and set squares over the board, and what makes them and the protractor hold on to the child's drawing (owner).
   - A tool floats above the page like the protractor (math.js, PROT); touches go through its body, only "move" and ⟳ take hold of it. One tool at a time.
   - Dragged near the end of a line the child drew, a crossing of two lines or the middle of a circle, its corner (or zero, or centre) goes exactly there;
     turned nearly along a line through that point, it lies exactly along it. The buttons of the bar never jump.
   - A pen stroke that begins at an edge of the ruler or the set square becomes a straight line along that edge.
   The figures of the book are pictures: where their points are is not known here, there the tool is placed by hand.
   - The protractor puts a point or a line at the angle its arm shows (angle); a point is held on to like the end of a line, so the ruler finds it.
   math.js asks through S.tools: pin, dirs, turn, dot, edge, angle, close. All places are pixels of the window, angles in degrees, clockwise as on the screen. */

/** @typedef {[number, number]} P */
/** @typedef {[P, P]} Seg */
const NEAR = 14, TURN = 3, EDGE = 14;
const deg = (/** @type {P} */ a, /** @type {P} */ b) => Math.atan2(b[1] - a[1], b[0] - a[0]) * 180 / Math.PI;
const far = (/** @type {P} */ a, /** @type {P} */ b) => Math.hypot(a[0] - b[0], a[1] - b[1]);
/** the difference of two angles, -180 to 180 @param {number} a @param {number} b */
const diff = (a, b) => ((a - b) % 360 + 540) % 360 - 180;

/** The two ends of a stroke that is a straight line (drawn with Line, along an edge, or by hand), else null. p: x, y, pressure, … @param {number[]} p @returns {?[number, number, number, number]} */
export function straight(p) {
  const n = Math.floor(p.length / 3), x0 = p[0], y0 = p[1], x1 = p[3 * n - 3], y1 = p[3 * n - 2], L = Math.hypot(x1 - x0, y1 - y0);
  if (n < 2 || L < (n === 2 ? 15 : 60)) return null;
  const most = Math.max(3, L * .02); let way = 0;
  for (let i = 1; i < n; i++) {
    way += Math.hypot(p[3 * i] - p[3 * i - 3], p[3 * i + 1] - p[3 * i - 2]);
    if (Math.abs((x1 - x0) * (p[3 * i + 1] - y0) - (y1 - y0) * (p[3 * i] - x0)) / L > most) return null;
  }
  return way > L * 1.1 ? null : [x0, y0, x1, y1];
}
/** The middle of a circle drawn with Circle, else null. @param {number[]} p @returns {?P} */
export function middle(p) {
  const n = Math.floor(p.length / 3); if (n < 25 || Math.hypot(p[0] - p[3 * n - 3], p[1] - p[3 * n - 2]) > .3) return null;
  let a = Infinity, b = -Infinity, c = Infinity, d = -Infinity;
  for (let i = 0; i < n; i++) { a = Math.min(a, p[3 * i]); b = Math.max(b, p[3 * i]); c = Math.min(c, p[3 * i + 1]); d = Math.max(d, p[3 * i + 1]) }
  const x = p[0] - (b - a) / 2, y = p[1], r = (b - a) / 2;      // circlePts begins at the right
  for (let i = 0; i < n; i++) if (Math.abs(Math.hypot(p[3 * i] - x, p[3 * i + 1] - y) - r) > Math.max(1, r * .02)) return null;
  return [x, y];
}
/** A point: the pen put down without going anywhere. @param {number[]} p @returns {?P} */
export function spot(p) {
  let a = Infinity, b = -Infinity, c = Infinity, d = -Infinity;
  for (let i = 0; i < p.length; i += 3) { a = Math.min(a, p[i]); b = Math.max(b, p[i]); c = Math.min(c, p[i + 1]); d = Math.max(d, p[i + 1]) }
  return b - a <= 4 && d - c <= 4 ? [(a + b) / 2, (c + d) / 2] : null;
}
/** Where two pieces of line cross, else null. @param {Seg} s @param {Seg} t @returns {?P} */
export function cross([a, b], [c, d]) {
  const ux = b[0] - a[0], uy = b[1] - a[1], vx = d[0] - c[0], vy = d[1] - c[1], k = ux * vy - uy * vx;
  if (Math.abs(k) < 1e-6 * far(a, b) * far(c, d)) return null;
  const s = ((c[0] - a[0]) * vy - (c[1] - a[1]) * vx) / k, t = ((c[0] - a[0]) * uy - (c[1] - a[1]) * ux) / k;
  return s < 0 || s > 1 || t < 0 || t > 1 ? null : [a[0] + s * ux, a[1] + s * uy];
}

/** Where 0,0 of a board is drawn: inside its border. @param {HTMLCanvasElement} cv @returns {P} */
const zero = cv => { const r = cv.getBoundingClientRect(); return [r.left + cv.clientLeft, r.top + cv.clientTop] };
/** What the boards on the page show now. Under an enlarged figure nothing counts. */
function drawn() {
  /** @type {Seg[]} */
  const segs = [];
  /** @type {P[]} */
  const pts = [];
  if (document.getElementById('zoom')) return { segs, pts };
  for (const ink of INKS.values()) {
    const cv = ink.el && ink.el.isConnected && ink.ed && ink.el.querySelector('canvas'); if (!cv || !cv.clientWidth || !ink.k) continue;
    const [l0, t0] = zero(cv), at = (/** @type {number} */ x, /** @type {number} */ y) => /** @type {P} */ ([l0 + x * ink.k, t0 + y * ink.k]);
    for (const s of ink.strokes) {
      if (s.k) continue;
      const e = straight(s.p), m = e ? null : spot(s.p) || middle(s.p);
      if (e) segs.push([at(e[0], e[1]), at(e[2], e[3])]); else if (m) pts.push(at(m[0], m[1]));
    }
  }
  const l = segs.slice(-80); for (const s of l) pts.push(s[0], s[1]);
  for (let i = 0; i < l.length; i++) for (let j = 0; j < i; j++) { const x = cross(l[i], l[j]); if (x) pts.push(x) }
  return { segs, pts };
}
/** The point of the drawing that is near enough, else null. @param {number} x @param {number} y @returns {?P} */
function pin(x, y) {
  /** @type {?P} */
  let best = null; let d = NEAR;
  for (const p of drawn().pts) { const e = far(p, [x, y]); if (e < d) { d = e; best = p } }
  dot(best); return best;
}
/** The directions in which lines leave this point. @param {number} x @param {number} y @returns {number[]} */
function dirs(x, y) {
  /** @type {number[]} */
  const o = [];
  /** @type {P} */
  const c = [x, y];
  for (const [a, b] of drawn().segs) {
    const L = far(a, b), t = ((x - a[0]) * (b[0] - a[0]) + (y - a[1]) * (b[1] - a[1])) / (L * L), u = Math.max(0, Math.min(1, t));
    if (far(c, [a[0] + u * (b[0] - a[0]), a[1] + u * (b[1] - a[1])]) > 3) continue;
    for (const e of [a, b]) if (far(c, e) > 10) o.push(deg(c, e));
  }
  return o;
}
/** How far to turn so that the direction d lies on one of l, 0 when none is near. @param {number} d @param {number[]} l @param {number} [most] */
function turn(d, l, most = TURN) {
  let best = 0, m = most;
  for (const x of l) { const e = diff(x, d); if (Math.abs(e) <= m) { m = Math.abs(e); best = e } }
  return best;
}
/** A small ring where the tool holds on. @param {?P} p */
function dot(p) {
  let e = document.getElementById('geodot'); if (!p) { if (e) e.remove(); return }
  if (!e) { e = document.createElement('i'); e.id = 'geodot'; e.setAttribute('aria-hidden', 'true'); document.body.appendChild(e) }
  e.style.left = p[0] + 'px'; e.style.top = p[1] + 'px';
}

/** A point (mark) at the edge of the protractor where its arm is, or where the blue line was touched; or the line from its centre along the arm, as far as the board goes.
 * It is written on the board that lies there; the bar says so when there is none. @param {'mark'|'line'} what @param {number} [tx] @param {number} [ty] */
function angle(what, tx, ty) {
  const a = (PROT.rot - PROT.arm) * Math.PI / 180, ux = Math.cos(a), uy = Math.sin(a), rim = PROT.R + 14;
  const on = (/** @type {number} */ r) => /** @type {P} */ ([PROT.x + r * ux, PROT.y + r * uy]), say = document.querySelector('#protbar .pm');
  const at = what === 'line' ? 0 : tx === undefined || ty === undefined ? rim : (tx - PROT.x) * ux + (ty - PROT.y) * uy, m = on(at);
  if (say) say.textContent = '';
  if (!document.getElementById('zoom')) for (const ink of INKS.values()) {
    const cv = ink.el && ink.el.isConnected && ink.ed && ink.el.querySelector('canvas'); if (!cv || !cv.clientWidth || !ink.k || !ink.save) continue;
    const [l0, t0] = zero(cv), inside = (/** @type {P} */ [x, y]) => x >= l0 && y >= t0 && x <= l0 + cv.clientWidth && y <= t0 + cv.clientHeight; if (!inside(m)) continue;
    let r = rim + 46; while (what === 'line' && r > 0 && !inside(on(r))) r--;
    if (what === 'line' && r < 20) continue;
    if (!inkRoom(ink)) { inkSt(ink, true); return }
    const u = (/** @type {P} */ [x, y]) => [Math.round((x - l0) / ink.k * 10) / 10, Math.round((y - t0) / ink.k * 10) / 10, 50];
    ink.undo.push(ink.strokes.slice()); if (ink.undo.length > 40) ink.undo.shift();
    ink.strokes.push({ w: what === 'mark' ? 9 : S.inkW, c: S.inkC, p: what === 'mark' ? u(m) : [...u(m), ...u(on(r))] }); ink.size(); ink.save(); return;
  }
  if (say) say.textContent = 'Put the protractor on your working space first.';
}

/* the ruler and the set squares. In the tool's own places the zero (or the right angle) is 0,0 and the first edge runs to the right; up: 1 = the body lies below that edge, -1 = above */
const G = { kind: '', x: 0, y: 0, rot: 0, up: 1, L: 320, half: true };
const H = 62;      // width of the ruler
/** @returns {P[]} the corners */
const corners = () => G.kind === 'ruler' ? [[0, 0], [G.L, 0], [G.L, H * G.up], [0, H * G.up]] : [[0, 0], [G.L, 0], [0, G.up * G.L * (G.half ? 1 : Math.tan(Math.PI / 6))]];
/** @param {P} p @returns {P} on the screen */
const out = ([x, y]) => { const a = G.rot * Math.PI / 180; return [G.x + x * Math.cos(a) - y * Math.sin(a), G.y + x * Math.sin(a) + y * Math.cos(a)] };

/** @param {number} x @param {number} y @param {string} t @param {string} [c] */
const word = (x, y, t, c = 'gt') => `<text class="${c}" x="${x}" y="${y}" text-anchor="middle" dominant-baseline="central">${t}</text>`;
function draw() {
  const u = G.up, L = G.L, c = corners(), o = [`<path class="gb" d="M${c.map(p => p.join(',')).join('L')}Z"/>`], cm = 96 / 2.54;
  for (let i = 0; i * cm / 10 <= L - 4; i++) {      // the marks of the first edge
    const x = i * cm / 10, h = i % 10 === 0 ? 14 : i % 5 === 0 ? 10 : 6;
    if (G.kind !== 'ruler' && L - x < (G.half ? 64 : 88)) break;      // room for the name of the angle
    o.push(`<line class="gm" x1="${x}" y1="0" x2="${x}" y2="${h * u}"/>`);
    if (i % 10 === 0 && i && (G.kind === 'ruler' || L - x > 95)) o.push(word(x, 22 * u, String(i / 10)));
  }
  const m = /** @type {P} */ (G.kind === 'ruler' ? [L / 2, 42 * u] : [c[2][1] * u * .30 + 24, c[2][1] * .30 + 6 * u]);
  if (G.kind !== 'ruler') o.push(`<path class="gm" d="M12,0V${12 * u}H0" fill="none"/>`, word(L - (G.half ? 44 : 62), (G.half ? 14 : 13) * u, G.half ? '45°' : '30°', 'ga'), word(G.half ? 18 : 20, c[2][1] - (G.half ? 40 : 36) * u, G.half ? '45°' : '60°', 'ga'));
  o.push(`<g class="grip" data-gg="move"><rect class="gh" x="${m[0] - 46}" y="${m[1] - 22}" width="92" height="44"/><rect class="gg" x="${m[0] - 34}" y="${m[1] - 15}" width="68" height="30" rx="10"/><text class="gw" x="${m[0]}" y="${m[1]}" text-anchor="middle" dominant-baseline="central">✥ move</text></g>`,
    `<g class="rot" data-gg="rot"><circle class="gh" cx="${L + 34}" cy="${16 * u}" r="26"/><circle class="gg" cx="${L + 34}" cy="${16 * u}" r="17"/><text class="gw big" x="${L + 34}" y="${16 * u}" text-anchor="middle" dominant-baseline="central">⟳</text></g>`);
  const e = document.getElementById('geo'); if (e) e.innerHTML = `<svg width="1" height="1">${o.join('')}</svg>`;
  place();
}
function place() { const e = document.getElementById('geo'); if (e) e.style.transform = `translate(${G.x}px,${G.y}px) rotate(${G.rot}deg)` }
const icon = (/** @type {boolean} */ half) => `<svg width="22" height="18" viewBox="0 0 22 18" aria-hidden="true"><path d="${half ? 'M3 2v13h13z' : 'M3 4v11h18z'}" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"/></svg>`;
function bar() {
  const b = document.getElementById('geobar'); if (!b) return;
  const k = (/** @type {string} */ v, /** @type {string} */ t, /** @type {string} */ name) => `<button type="button" data-gb="${v}" title="${name}" aria-label="${name}">${t}</button>`, sep = '<span class="sep"></span>';
  b.innerHTML = (G.kind === 'setsq' ? `<button type="button" data-gb="half" aria-pressed="${G.half}" aria-label="Set square 45°">${icon(true)} 45°</button><button type="button" data-gb="third" aria-pressed="${!G.half}" aria-label="Set square 30° and 60°">${icon(false)} 30°·60°</button>${sep}` : '')
    + k('l', '←', 'Nudge left') + k('u', '↑', 'Nudge up') + k('d', '↓', 'Nudge down') + k('r', '→', 'Nudge right') + sep + k('-0.5', '↺½°', 'Turn') + k('0.5', '↻½°', 'Turn') + k('-15', '↺15°', 'Turn') + k('15', '↻15°', 'Turn') + k('flip', 'Flip', 'Flip')
    + sep + k('small', '−', 'Smaller') + k('big', '+', 'Larger') + k('close', '✕', 'Close');
}
/** @param {string} v */
function press(v) {
  const n = /** @type {Record<string, P>} */ ({ l: [-.5, 0], r: [.5, 0], u: [0, -.5], d: [0, .5] })[v];
  if (v === 'close') return close();
  if (n) { G.x += n[0]; G.y += n[1] }
  else if (v === 'flip') G.up = -G.up;
  else if (v === 'small' || v === 'big') G.L = Math.max(160, Math.min(900, G.L + (v === 'big' ? 40 : -40)));
  else if (v === 'half' || v === 'third') { G.half = v === 'half'; bar() }
  else G.rot += +v;
  draw();
}
function close() { G.kind = ''; hold = null; dot(null); for (const i of ['geo', 'geobar']) { const e = document.getElementById(i); if (e) e.remove() } mark() }
/* the buttons of the boards and of the top bar say which tool is there */
function mark() { document.querySelectorAll('.ink [data-t=ruler],.ink [data-t=setsq]').forEach(b => b.setAttribute('aria-pressed', String(/** @type {HTMLElement} */ (b).dataset.t === G.kind)));
  document.querySelectorAll('.kx-top [data-act=prot]').forEach(b => b.setAttribute('aria-pressed', String(PROT.on))) }
/** @param {string} kind ruler | setsq */
function toggle(kind) {
  const same = G.kind === kind; close(); if (same) return;
  if (PROT.on) { protToggle(); renderBar() }
  const z = document.querySelector('#zoom .zimg') || [...document.querySelectorAll('.ink[data-ed="1"] .icv')].find(e => { const r = e.getBoundingClientRect(); return r.width && r.bottom > 80 && r.top < innerHeight - 160 }) || document.getElementById('main');
  const r = /** @type {Element} */ (z).getBoundingClientRect(), top = Math.max(r.top, 70), low = Math.min(r.bottom, innerHeight - 90);
  Object.assign(G, { kind, rot: 0, up: 1, L: Math.max(160, Math.min(320, innerWidth - 120)) });
  G.x = Math.max(16, Math.min(innerWidth - G.L - 66, r.left + 40)); G.y = Math.max(70, Math.min(innerHeight - 260, (top + low) / 2 - 60));
  const e = document.createElement('div'); e.id = 'geo'; document.body.appendChild(e);
  const b = document.createElement('div'); b.id = 'geobar'; b.setAttribute('role', 'group'); b.setAttribute('aria-label', kind === 'ruler' ? 'Ruler' : 'Set square'); document.body.appendChild(b);
  b.onclick = x => { const t = /** @type {Element} */ (x.target).closest('[data-gb]'); if (t) press(String(/** @type {HTMLElement} */ (t).dataset.gb)) };
  bar(); draw(); mark();
}

/* dragging, with the touch events and the mouse as the protractor does it */
/** @type {?{k:string, id:string, sx:number, sy:number, x:number, y:number}} */
let hold = null;
/** @param {number} cx @param {number} cy */
function drag(cx, cy) {
  if (!hold) return;
  if (hold.k === 'move') { const x = hold.x + cx - hold.sx, y = hold.y + cy - hold.sy, p = pin(x, y); G.x = p ? p[0] : x; G.y = p ? p[1] : y }
  else {
    const off = Math.atan2(16 * G.up, G.L + 34) * 180 / Math.PI, d = Math.round((deg([G.x, G.y], [cx, cy]) - off) * 2) / 2, l = dirs(G.x, G.y);
    let t = turn(d, l); if (!t && G.kind === 'setsq') t = turn(d + 90 * G.up, l);      // the second side of the right angle
    if (!t) t = turn(d, drawn().pts.filter(p => far(p, [G.x, G.y]) > 30).map(p => deg([G.x, G.y], p)), 1.5);      // the edge through another point
    G.rot = d + t;
  }
  place();
}
/** @param {EventTarget|null} t @param {string} id @param {number} x @param {number} y */
const take = (t, id, x, y) => { const g = t instanceof Element && t.closest('[data-gg]'); if (!g || hold) return false; hold = { k: String(/** @type {HTMLElement} */ (g).dataset.gg), id, sx: x, sy: y, x: G.x, y: G.y }; return true };
const drop = () => { hold = null; dot(null) };
document.addEventListener('touchstart', e => { const t = e.changedTouches[0]; if (take(e.target, 't' + t.identifier, t.clientX, t.clientY)) e.preventDefault() }, { passive: false });
addEventListener('touchmove', e => { if (hold) for (const t of e.changedTouches) if ('t' + t.identifier === hold.id) { e.preventDefault(); drag(t.clientX, t.clientY) } }, { passive: false });
for (const n of /** @type {('touchend'|'touchcancel')[]} */ (['touchend', 'touchcancel'])) addEventListener(n, e => { if (hold) for (const t of e.changedTouches) if (hold && 't' + t.identifier === hold.id) drop() });
document.addEventListener('mousedown', e => { if (!e.button && take(e.target, 'm', e.clientX, e.clientY)) e.preventDefault() });
addEventListener('mousemove', e => { if (hold && hold.id === 'm') { e.preventDefault(); drag(e.clientX, e.clientY) } });
addEventListener('mouseup', () => { if (hold && hold.id === 'm') drop() });

/** For a pen that begins at an edge: gives for every later place of the pen (board units) the place on the edge; null = not at an edge.
 * @param {HTMLCanvasElement} cv @param {number} k pixels of one unit @param {number[]} p @returns {?((p:number[]) => P)} */
function edge(cv, k, p) {
  if (!G.kind) return null;
  const [l0, t0] = zero(cv), at = (/** @type {number[]} */ q) => /** @type {P} */ ([l0 + q[0] * k, t0 + q[1] * k]), c = corners().map(out), m = at(p);
  const on = (/** @type {P} */ a, /** @type {P} */ b, /** @type {P} */ q) => { const L = far(a, b), t = Math.max(0, Math.min(1, ((q[0] - a[0]) * (b[0] - a[0]) + (q[1] - a[1]) * (b[1] - a[1])) / (L * L))); return /** @type {P} */ ([a[0] + t * (b[0] - a[0]), a[1] + t * (b[1] - a[1])]) };
  /** @type {?Seg} */
  let best = null; let d = EDGE;
  c.forEach((a, i) => { const b = c[(i + 1) % c.length]; if (G.kind === 'ruler' && i % 2) return; const e = far(on(a, b, m), m); if (e < d) { d = e; best = [a, b] } });      // the short ends of the ruler are no edges
  if (!best) return null;
  const [a, b] = /** @type {Seg} */ (best);
  return q => { const [x, y] = on(a, b, at(q)); return [Math.round((x - l0) / k * 10) / 10, Math.round((y - t0) / k * 10) / 10] };
}
S.tools = { pin, dirs, turn, dot, edge, angle, toggle, close, mark, get: () => ({ ...G }) };
