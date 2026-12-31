// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
'use strict';
/* What js/26-know.js (the knowledge pages of the French courses) needs from its own page, given for the maths page.
   Order in math.html: math.js, this file, js/26-know.js, know-math.js, know-export.js. */
const $$ = s => [...document.querySelectorAll(s)];
const CATALOG = [], EX = { cur: null, d: {}, recs: {}, loaded: true };
Object.defineProperty(S, 'desk', { get: () => !!isP() });
const shortDate = x => new Date(x).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
EX.q = () => S.desk ? '?kid=' + encodeURIComponent(S.kid) : '';
EX.who = () => S.desk ? S.kid : (S.me || {}).id;
EX.call = async (m, path, b) => { const r = await fetch(path, { method: m, credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body: b ? JSON.stringify(b) : undefined }); let j = null; try { j = await r.json() } catch (e) { } if (r.status === 401) { location.href = '/'; throw new Error('sign in') } return { ok: r.ok, status: r.status, j } };
EX.tag = id => { if (id === 'm.mix') return { fr: 'Mixed questions', zh: '混合练习' }; const t = (EX.pts || {})[id]; return t ? { fr: (t.n ? t.n + ' ' : '') + t.en, zh: (t.n ? t.n + ' ' : '') + t.zh } : { fr: id, zh: id } };
EX.xb = () => 'math:' + S.bookId;
EX.flush = async () => { }; EX.chain = Promise.resolve();
EX.C = () => null;
