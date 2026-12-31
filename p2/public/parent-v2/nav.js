// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The address holds the page, the child and the filters: #/errors?kid=k1&s=ma . Reload and Back return to the same place. */
import { useState, useEffect } from './view.js';

export const PAGES = ['home', 'progress', 'records', 'points', 'grade', 'errors', 'practice', 'reports', 'settings'];
/** @typedef {{page:string, kid:string, q:Record<string, string>}} Place */

/** @param {string} hash @returns {Place} */
export function parse(hash) {
  const [p, s] = hash.replace(/^#\/?/, '').split('?'), q = Object.fromEntries(new URLSearchParams(s || '')), kid = q.kid || '';
  delete q.kid;
  if (p === 'progress' && q.tab === 'tasks') { delete q.tab; return { page: 'practice', kid, q } }      // where it was before
  return { page: PAGES.includes(p) ? p : 'home', kid, q };
}
/** @param {string} page @param {string} kid @param {Record<string, string>} [q] */
export function link(page, kid, q) {
  const s = new URLSearchParams({ kid, ...q });
  for (const [k, v] of [...s]) if (!v) s.delete(k);
  return `#/${page}${s.size ? '?' + s : ''}`;
}
/** @returns {Place} */
export function usePlace() {
  const [p, set] = useState(() => parse(location.hash));
  useEffect(() => {
    const f = () => set(parse(location.hash));
    addEventListener('hashchange', f);
    f();   // the address may have changed before this began to listen
    return () => removeEventListener('hashchange', f);
  }, []);
  return p;
}
