// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* ---------- NAS mode: accounts and attempts live on the server ---------- */
async function api(p,o){const r=await fetch(p,Object.assign({credentials:'same-origin',headers:{'Content-Type':'application/json'}},o||{}));let j=null;try{j=await r.json()}catch(e){}if(!r.ok){const e=new Error(j&&j.error||('HTTP '+r.status));e.status=r.status;throw e}return j}
const send=(p,m,b)=>api(p,{method:m,body:JSON.stringify(b||{})});
let inflight=new Set();
async function nasFlush(){const ids=[...dirty];dirty.clear();for(const id of ids){const a=S.attempts[id];if(!a||isBlank(a))continue;if(S.desk&&!S.kid)continue;inflight.add(id);try{const q=S.desk?'?kid='+encodeURIComponent(S.kid):'';const r=await send('/api/attempts/'+id+q,'PUT',a);if(dirty.has(id))a.v=r.v;else{const before=sig(att());S.attempts[id]=r;if(sig(att())!==before){render.keep=true;render()}}S.syncErr=''}catch(e){if(e.status===409&&!S.desk){delete S.attempts[id];S.syncErr='';await nasLoad();render()}else{dirty.add(id);S.syncErr=e.message||'error'}}finally{inflight.delete(id)}}if(S.me)renderBar(att())}
async function nasLoad(){if(isEx())await EX.poll();if(S.desk&&!S.kid){S.attempts={};return}const list=await api('/api/attempts'+(S.desk?'?kid='+encodeURIComponent(S.kid):''));const before=sig(att()),seen=new Set();for(const v of list){seen.add(v.id);const l=S.attempts[v.id];if(dirty.has(v.id)||inflight.has(v.id))continue;if(!l||(v.v||0)>(l.v||0))S.attempts[v.id]=v}
  for(const [id,l] of Object.entries(S.attempts))if(!seen.has(id)&&l.v&&!dirty.has(id)&&!inflight.has(id))delete S.attempts[id];const rc=await syncReview();return rc||sig(att())!==before}
const keyed=new Set();
function clampTest(){const n=bookMeta().tests;if(!n.includes(S.test))S.test=n[0];clampView()}
/* A book is its own folder. The questions load for everyone; the key loads only for a signed-in parent. */
async function ensureBook(id){if(id==='review'){await syncReview();return}const cm=CATALOG.find(b=>b.id===id);if(cm&&cm.course)await ensureCourse(id);if(cm&&cm.uses){await ensureBook(cm.uses);BOOKS[id]=BOOKS[cm.uses];return}if(!BOOKS[id])await loadBookJs(id);if(S.desk&&!keyed.has(id)){const k=await api('/api/key?book='+encodeURIComponent(id));BOOKS[id].forEach(b=>Object.assign(b,k[b.id]));keyed.add(id)}}
/* Book loading (C1, a book that did not load: "Loading" for ever, and it came back after a reload):
   - one book.js at a time (every book.js assigns the same window.BOOK), with a time limit: an error and Try again instead of waiting for ever;
   - only the latest requested book becomes S.book: an older load that ends later is kept in BOOKS and changes nothing else;
   - the last opened book is saved (saveLocal) only once its content is there;
   - leaving a book stops and unloads its audio and video, so their range requests do not keep the browser's connections to this server. */
const BOOK_WAIT=20000;let bookQ=Promise.resolve(),bookReq=0;
function loadBookJs(id){const run=()=>new Promise((ok,no)=>{const s=document.createElement('script');let done=false;
  const fin=e=>{if(done)return;done=true;clearTimeout(t);if(e){no(e)}else ok()};
  const t=setTimeout(()=>{s.onload=()=>{if(window.BOOK&&!BOOKS[id])BOOKS[id]=window.BOOK;window.BOOK=undefined};s.onerror=null;fin(new Error(zP('The book did not load in time.','这本书没有在规定时间内载入。')))},BOOK_WAIT);
  window.BOOK=undefined;s.onload=()=>{if(window.BOOK){BOOKS[id]=window.BOOK;window.BOOK=undefined;fin()}else fin(new Error('Could not load '+id))};s.onerror=()=>fin(new Error('Could not load '+id));s.src=`books/${id}/book.js`;document.head.appendChild(s)});
  const p=bookQ.then(run,run);bookQ=p.catch(()=>{});return p}
function stopMedia(){for(const m of document.querySelectorAll('audio,video')){try{m.pause();m.removeAttribute('src');m.removeAttribute('data-src');m.load()}catch(e){}}}
/* true when the book is open now; false when it failed (S.bookLoad.err) or another book was asked for meanwhile */
async function switchBook(id){const my=++bookReq;if(id===S.book){S.bookLoad=null;return true}
  S.bookLoad={id,err:''};stopMedia();if(S.lib)render();
  try{await ensureBook(id)}catch(e){if(my!==bookReq)return false;S.bookLoad={id,err:e.message||String(e)};S.msg=S.bookLoad.err;S.msgErr=true;render();return false}
  if(my!==bookReq)return false;S.bookLoad=null;S.book=id;clampTest();S.viewAtt=null;S.cmp={};S.showTr=false;S.active={};S.msg='';S.run=null;saveLocal();render();const o=$('.one');if(o)o.scrollTop=0;return true}
/* the books this person may see; only somebody who is signed in gets the list */
async function loadCatalog(){CATALOG=await api('/api/books');if(CATALOG.length&&!CATALOG.some(b=>b.id===S.book))S.book=CATALOG[0].id;clampTest()}
async function nasBoot(){try{const r=await fetch('catalog.json',{cache:'no-cache'});if(r.ok)CAT=await r.json()}catch(e){}S.gate='wait';render();let me;try{me=await api('/api/me');if(!me)throw new Error('no answer')}catch(e){S.gate='down';render();return}S.people=me.people||[];if(me.banner){$('#tbanner').textContent=me.banner;$('#tbanner').hidden=false;document.body.classList.add('hasban')}if(!me.user){S.gate=me.setup?'setup':'login';render();const i=$('#gate-pin');if(i)i.focus();return}try{await loadCatalog()}catch(e){S.gate='down';render();return}await afterLogin(me.user)}
async function afterLogin(u){S.me=u;S.attempts={};if(u.role==='parent'){S.desk=true;try{const m=await api('/api/me');S.lang=(m.user&&m.user.lang)||'both'}catch(e){S.lang='both'}S.xtab='now';if(!CATALOG.length)await loadCatalog();if(!CATALOG.length){location.replace('parent-v2.html');return}await ensureBook(S.book);S.kids=await api('/api/kids');S.kid=S.kids[0]?S.kids[0].id:null;if(!S.kid)S.xtab='children'}else{S.desk=false;try{await loadCatalog();await ensureBook(S.book)}catch(e){}}await nasLoad();await loadRevs();await loadMathLib();S.gate=null;if(location.hash==='#library'&&NAS&&CATALOG.length>1){S.lib=true;try{history.replaceState(null,'',location.pathname+location.search)}catch(e){}}render();if(location.hash.startsWith('#know'))EX.kFromHash();setInterval(async()=>{if(document.hidden||S.gate)return;try{const c1=await nasLoad(),c2=await loadRevs();if(c1||c2){render.keep=true;render()}else if(S.desk&&S.xtab==='history'&&false)render()}catch(e){if(e.status===401)location.reload()}},8000)}
async function nasGateOk(){const p=($('#gate-pin')||{}).value||'';S.gateErr='';try{if(S.gate==='setup'){if(p.length<4)throw new Error('Use at least 4 characters.');if(p!==(($('#gate-pin2')||{}).value||''))throw new Error('The two PINs do not match.');await send('/api/setup','POST',{pin:p})}else{if(!S.loginWho)throw new Error('Choose who is signing in.');await send('/api/login','POST',{who:S.loginWho,pin:p})}const me=await api('/api/me');S.gate='wait';render();await afterLogin(me.user)}catch(e){if(S.gate==='wait')S.gate='login';S.gateErr=e.message;render();const i=$('#gate-pin');if(i)i.focus()}}
async function nasSignOut(){try{await send('/api/logout','POST')}catch(e){}location.reload()}

