// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* ---------- shell ---------- */
function fmt(sec){const s=Math.abs(sec),mm=Math.floor(s/60),ss=s%60;return (sec<0?'-':'')+mm+':'+String(ss).padStart(2,'0')}
function timerHTML(a){const v=S.view;if(!limitOf(v))return '';const left=limitOf(v)-(a.timer[v]||0);const on=S.run===v;return `<button class="tool${on?' on':''}${left<0?' late':''}" data-act="timer" id="timer" aria-label="Start or pause the timer">${on?'Pause':'Timer'} ${fmt(left)}</button>`}
function renderBar(a){if(S.gate){$('#bar').innerHTML=`<span class="brand">${NAS?'Exam practice':'Marking desk'}</span><span class="grow"></span>`;return}
  const TLB=t=>{const x=(BOOKS[S.book]||[]).find(b=>b.id===t);return x&&x.label?x.label:''};
  const seg=isEx()?'':S.book!=='review'&&bookMeta().tests.some(TLB)?`<div class="seg" role="group" aria-label="Test"><select data-tsel aria-label="Test" style="min-height:40px;border:0;background:transparent;font:inherit;font-weight:700;color:var(--ink);padding:0 8px;max-width:340px">${bookMeta().tests.map(t=>`<option value="${t}"${S.test===t?' selected':''}>Test ${t} · ${esc(TLB(t))}</option>`).join('')}</select></div>`:`<div class="seg" role="group" aria-label="Test">${bookMeta().tests.map(t=>`<button data-act="test" data-v="${t}" aria-pressed="${S.test===t}">${S.book==='review'?rvTestLabel(t):'Test '+t}</button>`).join('')}</div>`;
  const bm=bookMeta(),bc=coverUrl(bm);const bookSel=NAS&&CATALOG.length>1?(S.lib?`<button class="bookbtn on" data-act="libclose">${zI('← Back to '+esc(bm.title),'← 返回 '+esc(bm.title))}</button>`:`<button class="bookbtn" data-act="library" aria-label="Change book">${bc?`<img src="${esc(bc)}" alt="">`:''}<span class="bbt">${esc(bm.title)}</span><span class="bbc">${zI('Books','书库','Livres')}</span></button>`):'';
  const kidSeg=NAS&&S.desk&&S.kids.length?`<div class="seg" role="group" aria-label="Child">${S.kids.map(k=>`<button data-act="kid" data-v="${k.id}" aria-pressed="${S.kid===k.id}">${esc(k.name)}</button>`).join('')}</div>`:'';
  if(S.desk){const langSel=NAS?`<select class="booksel" data-lang aria-label="Language">${LANGS.map(([k,l])=>`<option value="${k}"${lang()===k?' selected':''}>${l}</option>`).join('')}</select>`:'';$('#bar').innerHTML=`<span class="brand">${zI('Marking desk','批改台')}</span>${S.lib?'':kidSeg}${bookSel}${S.lib?'':seg}<span class="grow"></span>${NAS?`<a class="tool subj" href="math.html">${zI('Math','数学','Maths')} →</a>`:''}${langSel}<button class="tool" data-act="fs" data-v="-1" aria-label="Smaller text">A−</button><button class="tool" data-act="fs" data-v="1" aria-label="Larger text">A+</button><button class="tool on" data-act="lock">${NAS?zI('Sign out','退出','Se déconnecter'):'Lock'}</button>`;return}
  $('#bar').innerHTML=`${bookSel||`<span class="brand" data-act="brand">${esc(bookMeta().title)}</span>`}${S.lib?'':seg}${S.lib||isEx()||(S.book==='review'&&papers().length<2)?'':`<div class="seg" role="group" aria-label="Paper">${[['R',bookMeta().rLabel||'Reading'],['W','Writing'],['L','Listening'],['S','Speaking']].filter(([k])=>has(k)).map(([k,l])=>`<button data-act="view" data-v="${k}" aria-pressed="${S.view===k}">${l}</button>`).join('')}</div>`}<span class="grow"></span>${NAS&&isEx()&&!S.lib?`<select class="booksel xlang" data-exlang aria-label="Language">${TONGUES.map(([k,l])=>`<option value="${k}"${tongue()===k?' selected':''}>${l}</option>`).join('')}</select>`:''}${NAS?`<a class="tool subj" href="math.html">${zI('Math','数学','Maths')} →</a>`:''}${NAS&&S.revs.length?`<button class="tool${S.view==='V'?' on':''}" data-act="view" data-v="V">${zI('Reports','报告','Bilans')}${S.revs.some(r=>r.open)?` <em class="revdot">${S.revs.filter(r=>r.open).length}</em>`:''}</button>`:''}${NAS&&(S.syncErr||(isEx()&&EX.err))?`<span class="tool late">${zI('Not saved','没保存上','Non enregistré')}</span>`:''}${S.view==='V'||S.lib||isEx()?'':timerHTML(a)}<button class="tool" data-act="fs" data-v="-1" aria-label="Smaller text">A−</button><button class="tool" data-act="fs" data-v="1" aria-label="Larger text">A+</button>${NAS?`<button class="tool" data-act="lock">${esc(S.me?S.me.name:'')} · ${zI('Sign out','退出','Se déconnecter')}</button>`:''}`}
function chipCount(a,pid){const ids=idsOf(pid);if(marked(a,pid[0])){let g=0,g2=0,m=0;ids.forEach(id=>{const st=stages(a,id);g+=st.f.res.m;m+=st.f.res.max;g2+=st.s?st.s.res.m:st.f.res.m});return a.rounds[pid[0]].length>=2?`${g} → ${g2}/${m}`:`${g}/${m}`}return ids.filter(id=>norm(a.draft[pid[0]][id])).length+'/'+ids.length}
function renderParts(a){const el=$('#parts');if(!S.gate&&!S.lib&&isEx()&&S.view!=='V'){EX.parts(el);return}const v=S.gate||S.lib?'':(S.desk?'X':S.view);let h='';
  if(v==='R'||v==='L')h=(v==='R'?rparts():lparts()).map(p=>{const d=PARTS[p],c=chipCount(a,p);return `<button class="chip${!marked(a,v)&&c.split('/')[0]===c.split('/')[1]?' done':''}" data-act="part" data-v="${p}" aria-pressed="${S.part[v]===p}" title="${d.kind}">${d.name}<em data-chip="${p}">${c}</em></button>`}).join('');
  else if(v==='W')h=`<button class="chip" data-act="part" data-v="1" aria-pressed="${S.part.W==='1'}">Part 1 · Essay<em>${wd(words(a.w.p1))}</em></button><button class="chip" data-act="part" data-v="2" aria-pressed="${S.part.W==='2'}">Part 2 · Q${esc(a.w.q)}<em>${wd(words(a.w.p2))}</em></button>`;
  else if(v==='X')h=`<button class="chip" data-act="xtab" data-v="now" aria-pressed="${S.xtab!=='history'&&S.xtab!=='children'}">${zI('This attempt','本次作答')}</button><button class="chip" data-act="xtab" data-v="history" aria-pressed="${S.xtab==='history'}">${zI('History','历史记录')}<em>${history(S.test).length}</em></button>${NAS?`<button class="chip" data-act="xtab" data-v="children" aria-pressed="${S.xtab==='children'}">${zI('Children','孩子')}</button>`:''}`;
  el.innerHTML=h;el.hidden=!h}
function dock(a){const d=$('#dock'),pl=$('#player');if(!S.gate&&!S.lib&&isEx()&&S.view!=='V'){EX.dock(d,pl);return}if(S.view==='L'&&!S.desk&&!S.gate){const n=S.part.L[1],src=rvAudio(n)||base()+'audio/t'+S.test+'p'+n+'.mp3';d.hidden=false;$('#docklabel').textContent='Test '+S.test+' Part '+n;if(pl.getAttribute('data-src')!==src){pl.setAttribute('data-src',src);pl.src=src}}else{d.hidden=true;if(!pl.paused)pl.pause()}}
function rGate(){if(S.gate==='down')return '<div class="one"><div class="col gate"><h2 class="h2">Cannot reach the exam server</h2><p class="inst">Check that this device is on the home network, then reload the page.</p></div></div>';
  if(NAS&&S.gate==='login'){const ppl=[...S.people.map(p=>[p.id,p.name]),['parent','Parent']];return `<div class="one"><div class="col gate"><h2 class="h2">Who is signing in?</h2><div class="whos">${ppl.map(([id,n])=>`<button class="btn${S.loginWho===id?' pri':''}" data-act="who" data-v="${id}">${esc(n)}</button>`).join('')}</div>${S.gateErr?`<div class="msg err">${esc(S.gateErr)}</div>`:''}${S.loginWho?`<label class="glab">PIN<input id="gate-pin" type="password" inputmode="numeric" autocomplete="off"></label><div class="acts"><button class="btn pri" data-act="gate-ok">Sign in</button></div>`:''}</div></div>`}
  if(NAS&&S.gate==='setup')return `<div class="one"><div class="col gate"><h2 class="h2">Set up the exam server</h2><p class="inst">Choose the parent PIN, at least 4 characters. Only the parent can mark papers, see answers and add children.</p>${S.gateErr?`<div class="msg err">${esc(S.gateErr)}</div>`:''}<label class="glab">Parent PIN<input id="gate-pin" type="password" inputmode="numeric" autocomplete="off"></label><label class="glab">Parent PIN again<input id="gate-pin2" type="password" inputmode="numeric" autocomplete="off"></label><div class="acts"><button class="btn pri" data-act="gate-ok">Continue</button></div></div></div>`;
  if(S.gate==='wait')return '<div class="one"><div class="col"><p class="inst">Loading…</p></div></div>';const set=S.gate==='set';return `<div class="one"><div class="col gate"><h2 class="h2">Marking desk</h2><p class="inst">${set?'Choose a PIN of at least 4 digits. It protects marking, answers, history and PDF export from the person taking the test.':'Enter the PIN to open marking, answers, history and PDF export.'}</p>${S.gateErr?`<div class="msg err">${esc(S.gateErr)}</div>`:''}<label class="glab">PIN<input id="gate-pin" type="password" inputmode="numeric" autocomplete="off"></label>${set?'<label class="glab">PIN again<input id="gate-pin2" type="password" inputmode="numeric" autocomplete="off"></label>':''}<div class="acts"><button class="btn pri" data-act="gate-ok">${set?'Set PIN and open':'Open'}</button><button class="btn" data-act="gate-no">Cancel</button></div></div></div>`}
function pinHash(p,salt){let h1=0x811c9dc5,h2=0x1b873593;const s=salt+'|'+p;for(let r=0;r<2000;r++)for(let i=0;i<s.length;i++){const c=s.charCodeAt(i);h1=Math.imul(h1^c,16777619);h2=Math.imul(h2^(c+r),2654435761)}return (h1>>>0).toString(16)+(h2>>>0).toString(16)}
async function openGate(){if(S.desk||S.gate)return;S.gate='wait';S.gateErr='';render();await Promise.race([S.ready,new Promise(r=>setTimeout(r,6000))]);S.gate=S.pinRec&&S.pinRec.hash?'enter':'set';render();const i=$('#gate-pin');if(i)i.focus()}
function loadKeys(){return new Promise((res,rej)=>{if(window.KEYS){res();return}const s=document.createElement('script');s.src='key.js';s.onload=()=>res();s.onerror=()=>rej(new Error('key file'));document.head.appendChild(s)})}
async function gateOk(){const p=($('#gate-pin')||{}).value||'';if(S.gate==='set'){if(p.length<4){S.gateErr='Use at least 4 digits.';render();return}if(p!==(($('#gate-pin2')||{}).value||'')){S.gateErr='The two PINs do not match.';render();return}const salt=Math.random().toString(36).slice(2,10);S.pinRec={hash:pinHash(p,salt),salt};try{localStorage.setItem(STORE+'-pin',JSON.stringify(S.pinRec))}catch(e){}if(S.db&&S.uid){try{await S.db.collection('data/users/'+S.uid).doc('desk-pin').set(S.pinRec)}catch(e){}}}
  else if(pinHash(p,S.pinRec.salt)!==S.pinRec.hash){S.gateErr='That PIN is not right.';render();const i=$('#gate-pin');if(i)i.focus();return}
  try{await loadKeys();BOOKS.p1.forEach(b=>Object.assign(b,window.KEYS[b.id]))}catch(e){S.gateErr='Could not open the marking desk. Check the connection and try again.';render();return}
  S.desk=true;S.gate=null;S.gateErr='';S.xtab='now';S.viewAtt=null;S.run=null;for(const a of Object.values(S.attempts)){if(a.deleted)continue;let ch=false;for(const q of ['R','L'])if(a.rounds[q].length&&a.rounds[q].some(r=>!r.res)){persistRes(a,q);ch=true}if(ch)touch(a)}render()}
function lockDesk(){S.desk=false;S.gate=null;S.xtab='now';S.viewAtt=null;S.msg='';S.showTr=false;try{if(location.hash==='#marking')location.hash=''}catch(e){}render();const o=$('.one');if(o)o.scrollTop=0}
function removeAttempts(ids){const cur=att().id;for(const id of ids){const x=S.attempts[id];if(!x)continue;const now=new Date().toISOString();S.attempts[id]=Object.assign(blank(x.test),{id,book:bookOf(x),createdAt:x.createdAt,updatedAt:now,deleted:true});dirty.add(id)}if(ids.includes(cur)){const n=blank(S.test);n.explicit=true;S.attempts[n.id]=n;dirty.add(n.id)}S.viewAtt=null;S.cmp={};saveLocal();flush();render()}
let brandTaps=[];
function render(){if(!S.gate)clampView();const a=att(),t=T(S.test);document.documentElement.style.setProperty('--rd',S.rd+'px');
  const keep={};$$('[data-pane]').forEach(p=>keep[p.dataset.pane]=p.scrollTop);const one=$('.one');const oneTop=one?one.scrollTop:0;
  renderBar(a);renderParts(a);dock(a);let h='';
  if(!S.gate&&!S.lib&&isEx()&&S.view!=='V'){EX.body();render.keep=false;saveLocal();return}
  if(S.gate)h=rGate();else if(S.lib)h=rLibrary();else if(S.desk)h=S.book==='review'?rvDesk(a,t):rResults(a,t);else if(S.book==='review'&&!t&&S.view!=='V')h=rvEmpty();
  else if(S.view==='R'){const p=S.part.R;h=p==='R1'?rP1(a,t):p==='R2'?rCloze(a,t,'p2',instOf(t,'p2')):p==='R3'?rCloze(a,t,'p3',instOf(t,'p3')):p==='R4'?rP4(a,t):p==='R5'?rP5(a,t):p==='R6'?rP6(a,t):rP7(a,t)}
  else if(S.view==='L'){const p=S.part.L;h=p==='L1'?rL1(a,t):p==='L2'?rL2(a,t):p==='L3'?rL3(a,t):rL4(a,t)}
  else if(S.view==='V')h=rReviews();
  else if(S.view==='W')h=rWriting(a,t);else h=rSpeaking(a,t);
  $('#body').innerHTML=h;
  if(render.keep){$$('[data-pane]').forEach(p=>{if(keep[p.dataset.pane])p.scrollTop=keep[p.dataset.pane]});const o=$('.one');if(o)o.scrollTop=oneTop}
  render.keep=false;$$('[data-wc]').forEach(el=>updWc(el.dataset.wc));saveLocal()}
function updWc(id){const el=$(`[data-wc="${id}"]`);if(!el)return;const a=att(),v=valueOf(a,id)||(marked(a,'R')?lastAns(a,id):'');const n=wcount(v);el.textContent=n?wd(n):'';el.className='wc'+(n&&(n<3||n>8)?' bad':'')}
function setAns(id,v,from){const a=att(),p=id[0];a.draft[p][id]=v;touch(a);
  $$(`[data-pick="${id}"]`).forEach(b=>b.setAttribute('aria-pressed',String(b.dataset.v===v)));
  const chip=$(`[data-chip="${partOf(id)}"]`);if(chip&&!marked(a,p))chip.textContent=chipCount(a,partOf(id));updWc(id)}
function step(dir){const v=S.view,seq=v==='R'?rparts():v==='L'?lparts():['1','2'],i=seq.indexOf(S.part[v]),n=i+dir;if(n<0||n>=seq.length)return;S.part[v]=seq[n];S.showTr=false;render();const o=$('.one');if(o)o.scrollTop=0}
function go(v){S.view=v;S.msg='';render()}
function twoStep(b,label,fn){if(b.dataset.armed){fn();return}const old=b.innerHTML;b.dataset.armed='1';b.innerHTML=label;setTimeout(()=>{if(b.isConnected){delete b.dataset.armed;b.innerHTML=old}},4000)}
function doMark(p){const a=att(),ids=allIds(p),R=a.rounds[p];if(R.length>=2)return;const prev=R[R.length-1],answers={};for(const id of ids){if(!prev)answers[id]=String(a.draft[p][id]||'').trim();else{const d=a.draft[p][id];answers[id]=(editable(a,id)&&norm(d))?String(d).trim():(prev.answers[id]||'')}}R.push({at:new Date().toISOString(),answers});a.draft[p]={};persistRes(a,p);touch(a);if(NAS)flush();S.msg='';render.keep=true;render();if(NAS&&S.desk)syncReview().then(c=>{if(c){render.keep=true;render()}})}
setInterval(()=>{if(!S.run)return;const a=att();a.timer[S.run]=(a.timer[S.run]||0)+1;if(a.timer[S.run]%15===0)touch(a);const el=$('#timer');if(el&&S.view===S.run){const left=limitOf(S.run)-a.timer[S.run];el.textContent='Pause '+fmt(left);el.classList.toggle('late',left<0)}},1000);
document.addEventListener('input',e=>{const el=e.target;
  if(el.dataset.in){setAns(el.dataset.in,el.value,el);return}
  if(el.dataset.w){const a=att(),k=el.dataset.w;a.w[k]=el.value;touch(a);const c=$(`[data-wcount="${k}"]`);if(c){const n=words(el.value);c.textContent=wd(n);c.className='wcb '+(n>=+c.dataset.a&&n<=+c.dataset.b?'in':n?'out':'')}return}
  if(el.dataset.revmark&&S.revUp){S.revUp[el.dataset.revmark]=el.value;return}
  if(el.dataset.score){const a=att(),k=el.dataset.score==='W'?'w':'s',max=k==='w'?40:75;a.marks[k]=el.value===''?null:Math.max(0,Math.min(max,Math.round(+el.value*2)/2||0));touch(a);return}});
document.addEventListener('change',e=>{const el=e.target;
  if(el.dataset.revfile){const f=el.files&&el.files[0];const id=el.dataset.revfile;el.value='';if(f)revPick(id,f);return}
  if(el.dataset.cmp){S.cmp[el.dataset.cmp]=el.value;render.keep=true;render();return}
  if(el.dataset.score){render.keep=true;render()}});
document.addEventListener('change',e=>{const b=e.target.closest&&e.target.closest('[data-book]');if(b)switchBook(b.value)});
document.addEventListener('change',e=>{if(!e.target.matches||!e.target.matches('[data-exlang]'))return;try{localStorage.setItem('ex.lang',e.target.value)}catch(x){}EX.leftHTML=null;EX.lesK=null;EX.navH=null;const n=$('#cN');if(n)n.innerHTML='';render.keep=true;render()});
document.addEventListener('change',async e=>{const l=e.target.closest&&e.target.closest('[data-lang]');if(!l)return;S.lang=l.value;render.keep=true;render();try{await send('/api/prefs','PATCH',{lang:S.lang})}catch(err){}});
document.addEventListener('keydown',e=>{if(e.key==='Enter'&&S.gate&&e.target.tagName==='INPUT')NAS?nasGateOk():gateOk()});
window.addEventListener('hashchange',()=>{if(location.hash==='#marking')openGate()});
document.addEventListener('click',async e=>{const a=att();
  const pick=e.target.closest('[data-pick]');if(pick&&!pick.disabled){const id=pick.dataset.pick,cur=valueOf(a,id),v=cur===pick.dataset.v?'':pick.dataset.v;setAns(id,v);
    if(partOf(id)==='R1'){const fill=$(`[data-fill="${id}"]`);if(fill)fill.textContent=v?T(S.test).p1.opts[id.slice(1)][v]:'';if(v){const nx=firstOpen(a,'R1');activateR1(nx)}}return}
  const gap=e.target.closest('[data-gap]');if(gap){activateR1(gap.dataset.gap,true);return}
  const slot=e.target.closest('[data-slot]');if(slot){const id=slot.dataset.slot;if(!editable(a,id))return;const was=S.active.R6===id;S.active.R6=id;if(was&&valueOf(a,id)){setAns(id,'')}render.keep=true;render();return}
  const card=e.target.closest('[data-card]');if(card){const k=card.dataset.card;const act=S.active.R6||firstOpen(a,'R6');if(!editable(a,act))return;for(let n=37;n<=43;n++){const id='R'+n;if(id!==act&&valueOf(a,id)===k&&editable(a,id))setAns(id,'')}setAns(act,valueOf(a,act)===k?'':k);S.active.R6=firstOpen(a,'R6');render.keep=true;render();return}
  const wq=e.target.closest('[data-wq]');if(wq){a.w.q=wq.dataset.wq;touch(a);render.keep=true;render();return}
  const b=e.target.closest('[data-act]');if(!b)return;const act=b.dataset.act;
  if(act==='test'){S.test=+b.dataset.v;S.viewAtt=null;S.cmp={};S.showTr=false;S.active={};S.msg='';if(S.run){S.run=null}render();const o=$('.one');if(o)o.scrollTop=0}
  else if(act==='view'){S.showTr=false;go(b.dataset.v)}
  else if(act==='part'){S.part[S.view]=b.dataset.v;S.showTr=false;render();const o=$('.one');if(o)o.scrollTop=0}
  else if(act==='prev')step(-1);else if(act==='next')step(1);
  else if(act==='fs'){S.rd=Math.max(16,Math.min(28,S.rd+2*(+b.dataset.v)));render.keep=true;render()}
  else if(act==='timer'){S.run=S.run===S.view?null:S.view;render.keep=true;renderBar(a)}
  else if(act==='tr'){S.showTr=!S.showTr;render.keep=true;render()}
  else if(act==='mark'){if(NAS)try{await nasLoad()}catch(e){}const p=b.dataset.p,cur=att(),left=allIds(p).filter(id=>!norm(cur.draft[p][id])).length;if(left)twoStep(b,zI(`${left} unanswered. Tap again to mark`,`${left} 题未答，再点一次批改`),()=>doMark(p));else doMark(p)}
  else if(act==='remark'){if(NAS)try{await nasLoad()}catch(e){}const p=b.dataset.p,cur=att(),un=allIds(p).filter(id=>{if(!editable(cur,id))return false;const d=cur.draft[p][id];return !norm(d)||norm(d)===norm(cur.rounds[p][0].answers[id])}).length;if(un)twoStep(b,zI(`${un} not corrected. Tap again to mark`,`${un} 题未订正，再点一次批改`),()=>doMark(p));else doMark(p)}
  else if(act==='reveal')twoStep(b,zI('Tap again to show the key','再点一次显示答案'),()=>{const p=b.dataset.p;a.revealed[p]=true;a.draft[p]={};touch(a);render.keep=true;render()})
  else if(act==='accept'||act==='unaccept'){const id=b.dataset.id,k=id+'|'+norm(lastAns(a,id));if(act==='unaccept')delete a.overrides[k];else{const r=mark(a,id,lastAns(a,id));a.overrides[k]=r.max===2?Math.min(2,r.m+1):r.max}persistRes(a,id[0]);touch(a);render.keep=true;render()}
  else if(act==='newatt'&&S.book!=='review')twoStep(b,zI('Tap again to start a blank attempt','再点一次开始新的作答'),()=>{const n=blank(S.test);n.explicit=true;S.attempts[n.id]=n;S.run=null;S.active={};S.showTr=false;S.msg='';S.part.R=rparts()[0];S.part.L='L1';S.part.W='1';S.xtab='now';S.viewAtt=null;touch(n);saveLocal();flush();const pl=$('#player');if(pl&&!pl.paused)pl.pause();render();const o=$('.one');if(o)o.scrollTop=0})
  else if(act==='xtab'){S.xtab=b.dataset.v;S.viewAtt=null;S.msg='';render();const o=$('.one');if(o)o.scrollTop=0}
  else if(act==='viewatt'){S.viewAtt=b.dataset.id;render();const o=$('.one');if(o)o.scrollTop=0}
  else if(act==='closeatt'){S.viewAtt=null;render();const o=$('.one');if(o)o.scrollTop=0}
  else if(act==='delatt')twoStep(b,zI('Tap again','再点一次确认'),()=>removeAttempts([b.dataset.id]))
  else if(act==='delall')twoStep(b,zI('Tap again to delete everything','再点一次全部删除'),()=>removeAttempts(history(S.test).map(x=>x.id)))
  else if(act==='brand'){if(NAS)return;const now=Date.now();brandTaps=brandTaps.filter(x=>now-x<3000);brandTaps.push(now);if(brandTaps.length>=5){brandTaps=[];openGate()}}
  else if(act==='who'){S.loginWho=b.dataset.v;S.gateErr='';render();const i=$('#gate-pin');if(i)i.focus()}
  else if(act==='library'){S.lib=true;S.libSub=null;S.libExam=null;S.libQ='';render();const o=$('.one');if(o)o.scrollTop=0}
  else if(act==='pickmath'){try{localStorage.setItem('math.book',b.dataset.id)}catch(e){}location.href='math.html'}
  else if(act==='libclose'){S.lib=false;render()}
  else if(act==='libsub'){S.libSub=b.dataset.v;S.libExam=null;render()}
  else if(act==='libexam'){S.libExam=b.dataset.v;render()}
  else if(act==='pickbook'||act==='bookretry'){const id=act==='bookretry'?(S.bookLoad||{}).id:b.dataset.id;if(!id)return;if(!await switchBook(id))return;S.lib=false;render();const o=$('.one');if(o)o.scrollTop=0}
  else if(act==='markall')markAll()
  else if(act==='rvsave'){rvSaveFromForm();await syncReview();render.keep=true;render()}
  else if(act==='rvgen'){await syncReview();render.keep=true;render()}
  else if(act==='kid'){S.kid=b.dataset.v;S.attempts={};S.viewAtt=null;S.cmp={};S.xtab=S.xtab==='children'?'now':S.xtab;S.msg='';await nasLoad();render()}
  else if(['kidadd','kidsave','ppsave'].includes(act))kidAct(act,b)
  else if(act==='kiddel')twoStep(b,zI('Tap again to remove','再点一次删除'),()=>kidAct(act,b))
  else if(act==='gate-ok')NAS?nasGateOk():gateOk()
  else if(act==='gate-no'){S.gate=null;S.gateErr='';try{if(location.hash==='#marking')location.hash=''}catch(e){}render()}
  else if(act==='lock')NAS?nasSignOut():lockDesk()
  else if(act==='pdf')exportPdf(b,b.dataset.id&&S.attempts[b.dataset.id])
  else if(act==='revsave')revSave()
  else if(act==='revcancel'){S.revUp=null;render.keep=true;render()}
  else if(act==='revrel')revPatch(b.dataset.id,{rel:b.dataset.v==='1'})
  else if(act==='revgrant')revPatch(b.dataset.id,b.dataset.v==='1'?{rel:true,grant:true}:{grant:false})
  else if(act==='revdel')twoStep(b,zI('Tap again to remove','再点一次删除'),()=>revDelete(b.dataset.id))
  else if(act==='revask'){try{await send('/api/review/'+b.dataset.id,'PATCH',{req:true})}catch(e){}await loadRevs();render.keep=true;render()}});
function activateR1(id,scroll){S.active.R1=id;$$('.gap').forEach(g=>g.classList.toggle('on',g.dataset.gap===id));$$('.row1').forEach(r=>r.classList.toggle('on',r.id==='q-'+id));const row=$('#q-'+id);if(row&&row.scrollIntoView)row.scrollIntoView({block:'nearest'})}
