// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
'use strict';
/* Links between the French/English pages and the child's home page (README 6). The look and the functions of these pages stay as they are.
   - after signing in: a child goes to home.html, a parent to parent-v2.html; a child already signed in who opens / goes to home.html, a parent to
     parent-v2.html; the old marking desk of the parent opens at ./#desk;
   - a child's top bar starts with a "Home" link;
   - ./#open=<book>, ./#open=<book>&les=<lesson>, ./#open=<book>&set=<practice set>, ./#open=<book>&point=<point> open that book, lesson, practice or point; the hash is cleared then;
   - ./#lib, ./#lib=<subject> opens the library (the Books button of the maths pages: one way to change books in every subject); the hash is cleared then;
   - js/timer.js learns the subject of the open book here. Loaded after js/99-boot.js. */
(() => {
  const kid = () => !!(S.me && S.me.role === 'kid' && !S.desk);
  let fresh = false; const top = import('./kid-top.js'), menu = import('./kid-menu.js');
  const ok0 = nasGateOk; nasGateOk = async function () { fresh = true; try { return await ok0.apply(this, arguments) } finally { fresh = false } };
  const al0 = afterLogin;
  afterLogin = async function (u) {
    try { const T = await top; T.keep(u) } catch (e) { }
    if (fresh && u) { location.replace(u.role === 'kid' ? 'home.html' : 'parent-v2.html'); return }
    const m = /^#open=([^&]+)(?:&(les|set|point)=(.+))?$/.exec(location.hash || '');
    const lib = isLib();
    const nav = (performance.getEntriesByType && performance.getEntriesByType('navigation')[0] || {}).type;   // a reload or Back keeps the child on the open book and lesson
    if (u && u.role === 'kid' && !m && !lib && (!location.hash || location.hash === '#') && nav !== 'reload' && nav !== 'back_forward') { location.replace('home.html'); return }
    if (m && u && u.role === 'kid') { const b = decodeURIComponent(m[1]); if (CATALOG.some(x => x.id === b)) { S.book = b; clampTest() } }   // the book loads first, not the last one used
    if (u && u.role === 'parent') { let was = ''; const at = /^#(desk|know=|library|open=)/.test(location.hash || ''); try { was = sessionStorage.getItem('desk') || ''; if (at) sessionStorage.setItem('desk', '1') } catch (e) { }
      if (at || (was && nav === 'reload')) { await al0.apply(this, arguments); return }
      location.replace('parent-v2.html'); return }   // the old marking desk only by its own address (./#desk), from the settings; reloaded it stays
    await al0.apply(this, arguments);
    if (m && u && u.role === 'kid') await openFrom(m);
    if (lib && u && u.role === 'kid') openLib();
  };
  function isLib() { return /^#lib(=[a-z]+)?$/.test(location.hash) }
  function openLib() { const s = location.hash.split('=')[1]; try { window.history.replaceState(null, '', location.pathname + location.search) } catch (e) { } S.lib = true; S.libSub = s && catSub(s) ? s : null; S.libExam = null; S.libQ = ''; render() }
  async function openFrom(m) {
    const b = decodeURIComponent(m[1]), k = m[2], id = m[3] ? decodeURIComponent(m[3]) : '';
    try { window.history.replaceState(null, '', location.pathname + location.search) } catch (e) { }   // window.: the French pages have a variable called history
    if (!CATALOG.some(x => x.id === b)) { location.replace('home.html'); return }
    if (!await switchBook(b)) { if (S.bookLoad && S.bookLoad.err) { S.lib = true; render() } return }   // the library shows the error with Try again
    S.lib = false; S.xtab = 'now'; render();
    if (!EX.on()) return;
    await EX.load();
    if (k === 'les') await EX.goLes(id); else if (k === 'set') await EX.kOpen('set', { rid: id }); else if (k === 'point') await EX.kOpen('tag', { tag: id });
  }
  /* a link that arrives while the page is open (the home page in the same tab, the back button) */
  addEventListener('hashchange', () => { const m = /^#open=([^&]+)(?:&(les|set|point)=(.+))?$/.exec(location.hash || ''); if (m && kid() && !S.gate) openFrom(m); else if (isLib() && kid() && !S.gate) openLib() });
  /* the language of the French course: kept with the account of the child; the way out waits for what was written */
  document.addEventListener('change', async e => { if (!kid() || !e.target.matches || !e.target.matches('[data-exlang]')) return; const v = e.target.value; try { await (await top).saveLang(v) } catch (x) { const s = document.querySelector('[data-exlang]'), T = await top; if (s) T.tell(s, zP('The language is not saved. Try again.', '', "La langue n'est pas enregistrée. Réessaie.")) } });
  const so0 = nasSignOut;
  nasSignOut = async function () {
    if (!kid()) return so0.apply(this, arguments);
    const T = await top, NOT = zP('Not signed out: your last work is not saved yet. Check the connection, then try again.', '', "Pas déconnecté : ton dernier travail n'est pas encore enregistré. Vérifie la connexion, puis réessaie.");
    const why = await T.leave(async () => {
      if (typeof EX !== 'undefined' && EX.loaded) { for (let i = 0; i < 2 && EX.dirty; i++) { EX.flush(); await EX.chain } await EX.chain; if (EX.dirty) return NOT }
      clearTimeout(saveTimer); await flush(); for (let i = 0; inflight.size && i < 100; i++) await new Promise(r => setTimeout(r, 100)); return dirty.size || inflight.size ? NOT : '';
    });
    if (why) { const b = document.querySelector('#bar [data-act=lock]'); if (b) T.tell(b, why) }
  };
  const rb0 = renderBar;
  renderBar = function () {
    const r = rb0.apply(this, arguments), bar = document.getElementById('bar');
    if (bar && kid() && !S.gate && !bar.querySelector('.homelink')) bar.insertAdjacentHTML('afterbegin', '<a class="homelink" href="home.html" style="display:inline-flex;align-items:center;min-height:44px;padding:0 12px;font-weight:700;text-decoration:none;color:inherit;white-space:nowrap"><span aria-hidden="true">⌂</span>&nbsp;'+zI('Home','','Accueil')+'</a>');
    document.documentElement.classList.toggle('kfr', kid()); if (bar && kid() && !S.gate) menu.then(M => M.fold(bar, S.me && S.me.name)).catch(() => { });
    return r;
  };
  window.timerSubject = () => { if (!kid() || S.gate) return ''; const b = CATALOG.find(x => x.id === S.book); return b && b.subject === 'fr' ? 'fr' : b ? 'en' : '' };
})();
