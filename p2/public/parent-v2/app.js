// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The frame of the parent pages: sign-in, menu, children, which page is shown. */
import { h, html, render, useState, useEffect, useRef } from './view.js';
import { getMe, getKids, getOverview, signIn, signOut, addKid, ApiError } from './api.js';
import { t, setLang, getLang } from './text.js';
/** The language of the page, for the fonts and for a screen reader. */
const mark = () => { document.documentElement.lang = getLang() === 'en' ? 'en' : 'zh-Hans'; document.documentElement.dataset.orig = getLang() === 'en' ? 'en' : 'zh' };
import { usePlace, link } from './nav.js';
import { Button, Failure, Loading } from './ui.js';
import { HomePage } from './home.js';
import { ProgressPage } from './progress.js';
import { GradePage } from './grade.js';
import { ErrorsPage } from './errors.js';
import { PointsPage } from './points.js';
import { PracticePage } from './practice.js';
import { RecordsPage } from './records.js';
import { SettingsPage } from './settings.js';
import { ReportsPage } from './reports.js';
import { Detail, canOpen } from './detail.js';

/** @typedef {{o?:import('./api.js').Overview, error?:ApiError}} Loaded the newest numbers; with an error the ones from before */
/** @typedef {{kid:import('./api.js').Kid, q:Record<string, string>, overview:Loaded, reload:()=>void, ver:number, onLang:(l:import('./text.js').Lang)=>void, kids:import('./api.js').Kid[], onKids:()=>Promise<void>}} PageProps */
/** @type {Record<string, (p:PageProps)=>any>} */
const PAGE = { home: HomePage, progress: ProgressPage, records: RecordsPage, points: PointsPage, grade: GradePage, errors: ErrorsPage, practice: PracticePage, reports: ReportsPage, settings: SettingsPage };
const ICON = { home: 'M3 9l7-6 7 6v8h-5v-5H8v5H3z', progress: 'M4 17v-5M10 17V7M16 17V3', records: 'M7 5h10M7 10h10M7 15h10M3 5h.1M3 10h.1M3 15h.1', points: 'M3 3h6v6H3zM11 3h6v6h-6zM3 11h6v6H3zM11 11h6v6h-6z', practice: 'M16 8a6.5 6.5 0 1 0 .4 4M16.500 3.500V8H12', grade: 'M3 11l4 4L17 5', errors: 'M10 3a7 7 0 1 0 0 14a7 7 0 1 0 0-14M10 6v5M10 13.8v.1',
  reports: 'M5 17V3M5 4h10l-2.500 3.500L15 11H5',
  settings: 'M3 6h7.6M15.4 6H17M3 14h1.6M9.4 14H17M13 3.6a2.4 2.4 0 1 0 0 4.8a2.4 2.4 0 1 0 0-4.8M7 11.6a2.4 2.4 0 1 0 0 4.8a2.4 2.4 0 1 0 0-4.8' };
const names = () => ({ home: t('首页', 'Home'), progress: t('学习进度', 'Progress'), records: t('做题记录', 'Records'), points: t('知识点分析', 'Points'), grade: t('批改', 'Marking'), errors: t('错题', 'Mistakes'), practice: t('重练与作业', 'Practice'), reports: t('报错', 'Reports'), settings: t('设置', 'Settings') });

/** The menu on the left. waiting: how many answers wait for the parent, for each child. @param {{page:string, kid:string, kids:import('./api.js').Kid[], waiting:Record<string, number>, q:Record<string, string>}} p */
export function Menu({ page, kid, kids, waiting, q }) {
  const N = names();
  const item = (/** @type {keyof typeof ICON} */ k) => html`<a key=${k} class=${k === 'settings' ? 'last' : ''} href=${link(k, kid)} aria-current=${k === page ? 'page' : undefined}>
    <svg aria-hidden="true" width="20" height="20" viewBox="0 0 20 20" class="stroke"><path d=${ICON[k]}></path></svg><span data-two>${N[k]}</span>
    ${k === 'grade' && waiting[kid] ? html`<b aria-label=${t(`${waiting[kid]} 份待批`, `${waiting[kid]} to mark`)}>${waiting[kid]}</b>` : ''}</a>`;
  useEffect(() => { const a = innerWidth <= 700 && document.querySelector('.menu nav a[aria-current]'), n = a && a.parentElement; if (n) n.scrollLeft = /** @type {HTMLElement} */ (a).offsetLeft - n.clientWidth / 3 }, [page]);      // a phone: the menu is one line, the open page is in sight
  return html`<aside class="menu"><div class="kids ${kids.length > 2 ? 'many' : ''}" role="group" aria-label=${t('孩子', 'Child')}>${kids.map(k =>
    html`<a key=${k.id} href=${link(page, k.id, page === 'settings' ? q : {})} aria-current=${k.id === kid ? 'true' : undefined}><span>${k.name}</span>${waiting[k.id] && k.id !== kid ? html`<b>${waiting[k.id]}</b>` : ''}</a>`)}</div>
    <nav aria-label=${t('主导航', 'Main')}>${item('home')}${item('progress')}${item('records')}${item('points')}${item('grade')}${item('errors')}${item('practice')}${item('reports')}${item('settings')}</nav></aside>`;
}

/** At the top right of every page: who is signed in, and the way out. What is not given yet on the marking page stays in this browser (page.js). @param {{banner?:string}} [p] */
export function TopBar(p) {
  const banner = p && p.banner;
  const [busy, setBusy] = useState(false), [bad, setBad] = useState(false);
  const out = async () => {
    setBusy(true); setBad(false);
    try { await signOut(); location.replace('./') } catch (e) { if (/** @type {ApiError} */ (e).status === 401) location.replace('./'); else { setBad(true); setBusy(false) } }
  };
  return html`<header class="topbar">${banner ? html`<span class="test-banner" role="status">${banner}</span>` : ''}${bad ? html`<span class="wrong-text" role="alert">${t('没有退出：连不上网站，请再试。', 'Not signed out: the site does not answer. Try again.')}</span>` : ''}
    <span class="who"><svg aria-hidden="true" width="20" height="20" viewBox="0 0 20 20" class="stroke"><path d="M10 3a3.500 3.500 0 1 0 0 7a3.500 3.500 0 1 0 0-7M3.500 17c.6-3.400 3.200-5 6.500-5s5.900 1.600 6.500 5"></path></svg><span>${t('家长', 'Parent')}</span></span>${h(Button, { onClick: out, disabled: busy }, t('退出登录', 'Sign out'))}</header>`;
}

/** Add the first child directly without leaving parent-v2. @param {{onDone:()=>void}} p */
function FirstKid({ onDone }) {
  const [name, setName] = useState(''), [pin, setPin] = useState(''), [err, setErr] = useState(''), [busy, setBusy] = useState(false);
  const go = async (/** @type {Event} */ e) => {
    e.preventDefault(); setBusy(true); setErr('');
    try { await addKid(name.trim(), pin); onDone() } catch (x) { setErr(/** @type {ApiError} */ (x).message || t('没有保存，请重试。', 'Not saved. Try again.')); setBusy(false) }
  };
  return html`<main class="signin"><form class="card" onSubmit=${go}><h1>${t('还没有孩子账户', 'No child yet')}</h1>
    <p class="muted">${t('先添加一个孩子账户，就可以开始使用。', 'Add a child account first to begin.')}</p>
    <label class="field">${t('名字', 'Name')}<input class="input" value=${name} onInput=${(/** @type {any} */ e) => setName(e.target.value)} /></label>
    <label class="field">${t('PIN，至少 4 位', 'PIN, at least 4 characters')}<input class="input" type="password" value=${pin} onInput=${(/** @type {any} */ e) => setPin(e.target.value)} /></label>
    ${err ? html`<p class="wrong-text" role="alert">${err}</p>` : ''}<button class="btn btn-main wide" disabled=${busy || !name.trim() || pin.length < 4}>${t('添加孩子', 'Add child')}</button></form></main>`;
}

/** @param {{onDone:()=>void}} p */
export function SignIn({ onDone }) {
  const [pin, setPin] = useState(''), [err, setErr] = useState(''), [busy, setBusy] = useState(false);
  const go = async (/** @type {Event} */ e) => {
    e.preventDefault(); setBusy(true); setErr('');
    try { await signIn(pin); onDone() } catch (x) {
      const s = /** @type {ApiError} */ (x).status;
      setErr(s === 429 ? t('错得太多，请等一分钟再试。', 'Too many wrong PINs. Wait a minute.') : s === 401 ? t('PIN 不对。', 'That PIN is not right.') : t('连不上网站，请重试。', 'The site does not answer. Try again.')); setBusy(false);
    }
  };
  return html`<main class="signin"><form class="card" onSubmit=${go}><h1>${t('家长登录', 'Parent')}</h1>
    <label class="field">PIN<input class="input" type="password" autocomplete="current-password" autofocus value=${pin} onInput=${(/** @type {any} */ e) => setPin(e.target.value)} /></label>
    ${err ? html`<p class="wrong-text" role="alert">${err}</p>` : ''}<button class="btn btn-main wide" disabled=${busy || !pin}>${t('登录', 'Sign in')}</button></form></main>`;
}

function App() {
  const place = usePlace(), [me, setMe] = useState(/** @type {?import('./api.js').Me} */ (null)), [kids, setKids] = useState(/** @type {import('./api.js').Kid[]} */ ([]));
  const [all, setAll] = useState(/** @type {Record<string, Loaded>} */ ({})), busy = useRef(/** @type {Record<string, boolean>} */ ({})), [error, setError] = useState(/** @type {?ApiError} */ (null)), [ver, setVer] = useState(0);
  const load = async (/** @type {string} */ id) => {
    if (busy.current[id]) return;
    busy.current[id] = true;
    try { const o = await getOverview(id); setAll(a => ({ ...a, [id]: { o } })) } catch (e) { setAll(a => ({ ...a, [id]: { ...a[id], error: /** @type {ApiError} */ (e) } })) }
    busy.current[id] = false;
  };
  const boot = async () => {
    setError(null);
    try {
      const m = await getMe(); setLang((m.user && m.user.lang) || 'zh'); mark();
      const l = m.user && m.user.role === 'parent' ? await getKids() : [];
      setKids(l); setMe(m);
      for (const k of l) load(k.id);   // also for the numbers beside the names
    } catch (e) { setError(/** @type {ApiError} */ (e)) }
  };
  useEffect(() => {
    boot();
    const onUnauth = () => setMe(m => (m ? { ...m, user: null } : null));
    addEventListener('parent:unauth', onUnauth);
    return () => removeEventListener('parent:unauth', onUnauth);
  }, []);
  const kid = kids.find(k => k.id === place.kid) || kids[0], id = kid ? kid.id : '', home = place.page === 'home';
  useEffect(() => {   // on the home page, and back in this window: new numbers; on another page only what could not be loaded before
    if (!id || (!home && all[id]?.o)) return;
    const f = () => { if (!document.hidden) load(id) };
    f(); document.addEventListener('visibilitychange', f);
    return () => document.removeEventListener('visibilitychange', f);
  }, [id, home]);
  if (error) return html`<main class="signin"><div class="card">${h(Failure, { error, onRetry: boot })}</div></main>`;
  if (!me) return html`<main class="signin">${h(Loading, {})}</main>`;
  if (!me.user || me.user.role !== 'parent') return h(SignIn, { onDone: boot });
  if (!kids.length) return html`${h(TopBar, { banner: me.banner })}${h(FirstKid, { onDone: boot })}`;
  const waiting = Object.fromEntries(Object.entries(all).map(([k, x]) => [k, x.o ? x.o.wait : 0]));
  return html`<div class="app">${h(Menu, { page: place.page, kid: kid.id, kids, waiting, q: place.q })}
    <div class="body">${h(TopBar, { banner: me.banner })}<main class="main" key=${place.page + kid.id}>${h(PAGE[place.page], { kid, q: place.q, overview: all[id] || {}, reload: () => load(id), ver, kids, onKids: async () => { const l = await getKids(); setKids(l); for (const k of l) if (!all[k.id]) load(k.id) }, onLang: l => { setLang(l); mark(); setMe({ ...me }) } })}</main></div>
    ${canOpen(place.q.open) ? h(Detail, { key: kid.id + place.q.open, open: place.q.open, kid: kid.id, today: all[id]?.o?.today || '', onClose: () => { location.hash = link(place.page, kid.id, { ...place.q, open: '' }) }, onChanged: () => { setVer(v => v + 1); load(id) } }) : ''}</div>`;
}
/** @param {HTMLElement} el */
export const start = el => render(h(App, {}), el);
