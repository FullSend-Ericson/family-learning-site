// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* Course exercises: state, server calls, saving. The server marks; this page never holds an answer before an exercise is finished.
   See P2-design.md. All page events use data-x="..." so they never meet the handlers of the exam pages. */
const EX={sum:null,sumAt:0,book:null,kid:null,loaded:false,check:'self',recs:{},full:{},cur:null,d:{},dirty:false,timer:null,chain:Promise.resolve(),err:'',msg:'',focus:null,vid:null};
EX.on=()=>{const b=CATALOG.find(x=>x.id===S.book);return !!(b&&b.format==='ex1')};
EX.q=()=>S.desk?'?kid='+encodeURIComponent(S.kid):'';
EX.who=()=>S.desk?S.kid:(S.me||{}).id;
EX.units=()=>BOOKS[S.book]||[];
EX.unit=()=>EX.units().find(u=>u.id===S.test)||EX.units()[0];
EX.find=id=>{for(const u of EX.units()){const x=u.ex.find(y=>y.id===id);if(x)return {u,x}}return null};
EX.tag=id=>{const t=((BOOKS[S.book]||{}).tags||{})[id];return t||{fr:id,zh:id}};
EX.rec=id=>EX.full[id]||EX.recs[id]||{state:'new'};
/* the exercise as shown: a locked one gets its text from the server */
EX.ex=id=>{const r=EX.full[id];if(r&&r.content)return r.content;const f=EX.find(id);return f?f.x:null};
EX.call=async(m,path,b)=>{const r=await fetch(path,{method:m,credentials:'same-origin',headers:{'Content-Type':'application/json'},body:b?JSON.stringify(b):undefined});let j=null;try{j=await r.json()}catch(e){}if(r.status===401){location.reload();throw new Error('sign in')}return {ok:r.ok,status:r.status,j}};
EX.isPart=id=>!!id&&id.startsWith('set:');                /* a part of a practice set (26-know.js): set:<set>:<number> */
EX.url=(id,act)=>EX.isPart(id)?`/api/retry/${id.split(':')[1]}/${id.split(':')[2]}${act?'/'+act:''}${EX.q()}`:`/api/ex/${EX.xb()}/${id}${act?'/'+act:''}${EX.q()}`;
const exLS={k:id=>`ex-draft|${EX.kid}|${EX.isPart(id)?'':EX.xb()}|${id}`,set(id,v){try{localStorage.setItem(this.k(id),JSON.stringify(v))}catch(e){}},get(id){try{return JSON.parse(localStorage.getItem(this.k(id))||'null')}catch(e){return null}},del(id){try{localStorage.removeItem(this.k(id))}catch(e){}}};

/* ---- two devices ---- the server refuses the later save (409). What was written on this device is kept here (exKeep: {d: answers, at, picked}) and
   the child chooses (EX.choice in 22-ex-view.js). Until then nothing can be written or checked. The copy that was not chosen stays until the exercise
   is finished, so the choice can be changed. When both are the same, or nothing was written here, nobody is asked. */
const exKeep={m:{},k:id=>'ex-keep'+exLS.k(id).slice(8),
  get(id){const k=this.k(id);if(!(k in this.m)){let v=null;try{v=JSON.parse(localStorage.getItem(k)||'null')}catch(e){}this.m[k]=v}return this.m[k]},
  set(id,v){const k=this.k(id);this.m[k]=v;try{localStorage.setItem(k,JSON.stringify(v))}catch(e){}},
  del(id){const k=this.k(id);this.m[k]=null;try{localStorage.removeItem(k)}catch(e){}}};
EX.pend=id=>{if(!id||S.desk)return false;const k=exKeep.get(id);return !!k&&!k.picked&&EX.rec(id).state!=='closed'};
const exTx=v=>String(v==null?'':v).trim(),exSame=(a,b)=>{const f=o=>JSON.stringify(Object.entries(o||{}).map(([k,v])=>[k,exTx(v)]).filter(x=>x[1]).sort());return f(a)===f(b)};
/* the answers of the open exercise as shown now: those of the last check, and what was written since */
EX.now=()=>{const R=EX.rounds();return Object.assign({},R.length?R[R.length-1].answers:{},EX.d)};
/* where the kept copy differs; an answer that is already right cannot be changed any more */
EX.differ=()=>{const k=exKeep.get(EX.cur);if(!k)return [];const b=EX.now();return [...new Set([...Object.keys(k.d),...Object.keys(EX.d)])].filter(s=>exTx(k.d[s])!==exTx(b[s])&&!(/^\d+$/.test(s)&&(EX.fixed(+s)!==null||EX.right(EX.slot(+s).last))))};
EX.keepMine=(id,d)=>{exKeep.set(id,{d:Object.assign({},d),at:Date.now()});EX.keepTidy(id)};
EX.keepTidy=id=>{const k=exKeep.get(id);if(!k||EX.cur!==id)return;if(k.picked?EX.closed():!EX.differ().some(s=>exTx(k.d[s])))exKeep.del(id)};
/* the kept copy takes the place of what is shown, and the other way round */
EX.keepSwap=()=>{const id=EX.cur,k=exKeep.get(id),was=EX.now();for(const s of EX.differ())EX.d[s]=k.d[s]||'';exKeep.set(id,{d:was,at:k.at,picked:true});EX.touch()};
/* the draft of this device from before (reload, iPad was asleep) meets the version of the server */
EX.restore=(id,j)=>{const b=exLS.get(id);if(S.desk)return;if(b){if(j.state!=='closed'&&(b.v||0)===(j.v||0)){EX.d=b.d;EX.dk=!!b.dk;EX.touch()}else{exLS.del(id);EX.keepMine(id,b.d)}}EX.keepTidy(id)};
/* the version the server has is the one this device sent itself (its answer got lost, or it was sent while leaving the page): go on from there */
EX.rebase=(id,j)=>{const c=j&&j.cur,s=EX.sent;if(!c||!s||s.id!==id||c.state==='closed'||(c.rounds||[]).length!==(EX.rec(id).rounds||[]).length||!exSame(c.draft,s.d))return false;EX.recs[id].v=c.v;if(EX.full[id])EX.full[id].v=c.v;return true};
/* leaving an exercise whose last save was refused: stay once, so the question is seen */
EX.asked=new Set();EX.stay=()=>{const id=EX.cur;if(!EX.pend(id)||EX.asked.has(id))return false;EX.asked.add(id);render();EX.top();return true};

EX.load=()=>{const k=S.book+'|'+EX.who();if(EX.loading!==k){EX.loading=k;EX.loadP=EX.load1().finally(()=>{if(EX.loading===k)EX.loading=null})}return EX.loadP};
EX.load1=async()=>{const book=S.book,kid=EX.who();
  try{const r=await EX.call('GET',`/api/ex?book=${encodeURIComponent(EX.xb())}${S.desk?'&kid='+encodeURIComponent(kid):''}`);
    if(book!==S.book||kid!==EX.who())return;if(!r.ok)throw new Error(r.j&&r.j.error||'error');
    EX.setsIn(r.j);Object.assign(EX,{book,kid,loaded:false,recs:r.j.ex,check:r.j.check,full:{},cur:null,d:{},dirty:false,err:'',msg:'',vid:null});await EX.startCourse();if(book!==S.book||kid!==EX.who())return;EX.loaded=true;      // only now: the page is drawn with the list of finished lessons (book_load_test 4)
    let last=null;try{last=JSON.parse(localStorage.getItem('ex-last|'+book)||'null')}catch(e){}
    if(last&&!S.desk&&!EX.K&&EX.find(last)&&(!EX.C()||EX.lesOf(last)===EX.les)){await EX.open(last);return}
  }catch(e){if(book===S.book)EX.fail=e.message}render()};

EX.open=async id=>{await EX.flush();if(id!==EX.cur&&EX.stay())return;EX.K=null;EX.setErr='';if(id&&EX.C()){const l=EX.lesOf(id);if(l&&l!==EX.les){EX.les=l;EX.secs.add(EX.C().by[l].s);EX.store('ex-les',l)}}EX.msg='';EX.vid=null;EX.focus=null;EX.cur=id;EX.d={};EX.dk=false;EX.dirty=false;const f=id&&EX.find(id);if(f)S.test=f.u.id;try{localStorage.setItem('ex-last|'+S.book,JSON.stringify(id))}catch(e){}
  if(!id){render();EX.top();return}
  const book=S.book,kid=EX.who();try{const r=await EX.call('GET',EX.url(id));if(EX.cur!==id||book!==S.book||kid!==EX.who())return;if(!r.ok)throw new Error(r.j&&r.j.error||'error');EX.take(id,r.j);EX.restore(id,r.j)
  }catch(e){if(EX.cur===id){EX.msg=e.message}}
  render();EX.top()};
EX.top=()=>['#exR','#exLw','#cP'].forEach(q=>{const e=$(q);if(e)e.scrollTop=0});
EX.take=(id,j)=>{EX.full[id]=j;EX.recs[id]=Object.assign({},j,{ans:undefined,content:undefined});if(EX.cur===id){EX.d=Object.assign({},j.draft||{});EX.dk=!!j.dk}};

EX.set=(k,v)=>{if(EX.pend(EX.cur))return;EX.d[k]=v;EX.touch()};
EX.touch=()=>{EX.dirty=true;exLS.set(EX.cur,{v:EX.rec(EX.cur).v||0,d:EX.d,dk:EX.dk});clearTimeout(EX.timer);EX.timer=setTimeout(()=>EX.flush(),1000)};
EX.flush=()=>{clearTimeout(EX.timer);if(!EX.dirty||!EX.cur||S.desk)return EX.chain;const id=EX.cur;EX.dirty=false;const d=Object.assign({},EX.d),url=EX.url(id),dk=EX.setOf(id)?EX.dk:undefined;
  return EX.chain=EX.chain.then(async()=>{try{const r=await EX.call('PUT',url,{v:EX.rec(id).v||0,draft:d,dk});
      if(r.status===409){const mine=EX.cur===id?Object.assign({},EX.d):d;if(EX.rebase(id,r.j)){if(EX.cur===id)EX.touch();return}EX.conflict(id,r.j,mine);return}EX.sent={id,d};if(!r.ok)throw new Error(r.j&&r.j.error||'error');
      const f=EX.full[id]||{};EX.full[id]=Object.assign({},r.j,{content:r.j.content||f.content});EX.recs[id]=Object.assign({},r.j,{ans:undefined,content:undefined});
      if(EX.dirty&&EX.cur===id)exLS.set(id,{v:r.j.v,d:EX.d,dk:EX.dk});else exLS.del(id);EX.setDraw();if(EX.err){EX.err='';renderBar(att())}
    }catch(e){EX.sent={id,d};EX.err=e.message||'error';renderBar(att());if(EX.cur===id){EX.dirty=true;clearTimeout(EX.timer);EX.timer=setTimeout(()=>EX.flush(),5000)}}})};
EX.conflict=(id,j,mine)=>{EX.nConf=(EX.nConf||0)+1;const had=mine&&Object.values(mine).some(exTx);if(had)exKeep.set(id,{d:Object.assign({},mine),at:Date.now()});exLS.del(id);EX.dirty=false;if(EX.err){EX.err='';renderBar(att())}if(j&&j.cur)EX.take(id,j.cur);EX.keepTidy(id);if(EX.pend(id)||exKeep.get(id)||(had&&EX.cur===id&&exSame(mine,EX.now()))){render();EX.top();return}EX.msg=zP('This exercise was changed on another device. This is the latest version.','这道练习在另一台设备上改过，现在显示的是最新版本。','Cet exercice a été modifié sur un autre appareil. Voici la dernière version.');render()};
/* what the timer counts now (js/timer.js): the open exercise until it is finished; its seconds go with the check */
EX.timeKey=id=>`fr|${EX.isPart(id)?id:EX.xb()+'|'+id}`;
window.timerItem=()=>!S.desk&&S.me&&!S.gate&&!S.lib&&EX.on()&&EX.cur&&EX.full[EX.cur]&&EX.rec(EX.cur).state!=='closed'?EX.timeKey(EX.cur):'';
/* check | reveal | self | done | redo, and the parent's PATCH */
EX.act=async(act,b)=>{const id=EX.cur;if(EX.busy||EX.pend(id))return;EX.busy=true;EX.msg='';try{clearTimeout(EX.timer);const own=!S.desk&&['check','reveal','done'].includes(act),c0=EX.nConf;await EX.chain;if(EX.cur!==id||EX.nConf!==c0||EX.pend(id))return;      /* refused on the way: never check what the other device wrote */
    const tk=EX.timeKey(id),sec=own&&window.itemTime?itemTime.get(tk):undefined,body=own?{v:EX.rec(id).v||0,draft:EX.d,sec}:b||{};let r=act==='patch'?await EX.call('PATCH',EX.url(id),body):await EX.call('POST',EX.url(id,act),body);
    if(r.status===409&&own&&EX.rebase(id,r.j)){body.v=EX.rec(id).v;r=await EX.call('POST',EX.url(id,act),body)}
    if(r.status===409){EX.conflict(id,r.j,own?body.draft:null);return}if(!r.ok)throw new Error(r.j&&r.j.error||'error');if(sec)itemTime.took(tk,sec);EX.dirty=false;exLS.del(id);EX.take(id,r.j);EX.keepTidy(id);EX.sumAt=0;EX.weakAt=0;
    if(['check','reveal','done','redo'].includes(act))for(const u of EX.units())for(const y of u.ex)if(y.after===id)delete EX.full[y.id];
    if(window.KP)KP.stale();render();if(act!=='self'&&act!=='patch'){EX.top();if(act==='check')EX.toBad()}
  }catch(e){EX.msg=e.message;render()}finally{EX.busy=false}};

/* ---- sets (D-041): the exercises of a homework, or of a page, are checked together. The server has the rules (exset.go); this shows how far the child is.
   EX.sets: set -> its exercises, EX.sof: exercise -> its set, EX.half: sets whose check was cut off. Nothing here when a parent chose "one by one". */
EX.sets={};EX.sof={};EX.half=[];
EX.setsIn=j=>{EX.sets=j.sets||{};EX.half=j.half||[];EX.sof={};for(const s in EX.sets)for(const id of EX.sets[s])EX.sof[id]=s};
EX.setFin=s=>EX.sets[s].every(EX.closedEx);
/* the set that has to be checked before this exercise is finished; null: it is checked alone, as before */
EX.setOf=id=>{const s=!S.desk&&!EX.isPart(id)&&EX.sof[id];return s&&!EX.setFin(s)?s:null};
/* ready: written (or "I don't know"), saved, and no question open about another device */
EX.setReady=id=>{const r=EX.recs[id]||{};if(EX.closedEx(id)||r.ready)return true;const f=EX.find(id);return !(f&&f.x.after&&!r.unlocked)&&r.miss===0&&!EX.pend(id)&&!(exLS.get(id)&&!(id===EX.cur&&EX.dirty))};
EX.setErr='';
EX.setCheck=async s=>{if(EX.busy||(EX.cur&&EX.pend(EX.cur)))return;EX.busy=true;EX.msg=EX.setErr='';const book=S.book,cur=EX.cur;let sent=false;
  try{const c0=EX.nConf;EX.flush();await EX.chain;if(EX.nConf!==c0)return;if(EX.dirty)throw new Error();
    const ids=EX.sets[s],v={},sec={},tk=[];for(const id of ids){v[id]=(EX.recs[id]||{}).v||0;const k=EX.timeKey(id),t=window.itemTime?itemTime.get(k):0;if(t){sec[id]=t;tk.push([k,t])}}
    sent=true;const r=await EX.call('POST',`/api/ex/set/${EX.xb()}/${s}`,{v,sec}),lost=EX.setLost===s;EX.setLost=null;if(book!==S.book)return;
    if(!r.j||!r.j.ex){if(r.j&&r.j.todo){EX.setErr=zP('Finish these exercises first: ','请先做完：','Termine d’abord ces exercices : ')+r.j.todo.map(EX.label).join(', ');return}throw new Error()}
    if(r.ok)tk.forEach(x=>itemTime.took(...x));else if(!lost)EX.setErr=zP('This exercise was changed on another device. This is the latest version.','这道练习在另一台设备上改过，现在显示的是最新版本。','Cet exercice a été modifié sur un autre appareil. Voici la dernière version.');
    EX.half=EX.half.filter(x=>x!==s);Object.assign(EX.recs,r.j.ex);for(const u of EX.units())for(const y of u.ex)if(ids.includes(y.id)||ids.includes(y.after))delete EX.full[y.id];EX.sumAt=0;EX.weakAt=0;
    if(cur&&EX.cur===cur){const f=await EX.call('GET',EX.url(cur));if(EX.cur===cur&&f.ok)EX.take(cur,f.j)}
  }catch(e){EX.setLost=sent?s:null;EX.setErr=zP('Could not check. Tap again.','没检查成，再点一次。','La vérification n’a pas marché. Appuie encore une fois.')}finally{EX.busy=false;EX.setNote=null;if(window.KP)KP.stale();render();if(!EX.setErr){EX.top();EX.toBad()}}};

/* called every 8 seconds: a parent sees new work, a child who waits for a parent sees the marks */
EX.poll=async()=>{if(!EX.loaded||EX.K||EX.book!==S.book||EX.kid!==EX.who()||EX.dirty||EX.busy||(!S.desk&&EX.check!=='parent'))return;const book=S.book,kid=EX.kid;
  let r;try{r=await EX.call('GET',`/api/ex?book=${encodeURIComponent(EX.xb())}${S.desk?'&kid='+encodeURIComponent(kid):''}`)}catch(e){return}if(!r.ok||book!==S.book||kid!==EX.who()||EX.dirty||EX.busy)return;
  const sg=o=>JSON.stringify(Object.entries(o).map(([k,v])=>[k,v.v||0,!!v.unlocked]).sort()),ch=sg(r.j.ex)!==sg(EX.recs)||r.j.check!==EX.check;if(!ch)return;const id=EX.cur,old=id&&(EX.recs[id]||{}).v;EX.recs=r.j.ex;EX.check=r.j.check;EX.setsIn(r.j);
  if(id&&((r.j.ex[id]||{}).v)!==old){const f=await EX.call('GET',EX.url(id));if(f.ok&&EX.cur===id&&!EX.dirty)EX.take(id,f.j)}if(!EX.dirty)render()};
/* library card */
EX.card=b=>{const now=Date.now();if(now-EX.sumAt>15000&&!EX.sumBusy&&S.me&&EX.who()){EX.sumBusy=true;EX.call('GET','/api/ex/summary'+EX.q()).then(r=>{EX.sumBusy=false;EX.sumAt=Date.now();if(r.ok){const ch=JSON.stringify(r.j)!==JSON.stringify(EX.sum);EX.sum=r.j;if(ch&&S.lib){render.keep=true;render()}}}).catch(()=>{EX.sumBusy=false;EX.sumAt=Date.now()})}
  const s=EX.sum&&EX.sum[b.uses||b.id],l=EX.sum&&EX.sum[b.id];return (l&&l.lessons?zI(`${l.lessonsDone} of ${l.lessons} lessons done`,`已完成 ${l.lessonsDone} / ${l.lessons} 课`)+'<br>':'')+(s?zI(`${s.done} of ${s.total} exercises done`,`已完成 ${s.done} / ${s.total} 道练习`):zI('Exercises','练习','Exercices'))};
window.addEventListener('pagehide',()=>{if(EX.dirty&&EX.cur&&!S.desk)try{EX.sent={id:EX.cur,d:Object.assign({},EX.d)};fetch(EX.url(EX.cur),{method:'PUT',keepalive:true,credentials:'same-origin',headers:{'Content-Type':'application/json'},body:JSON.stringify({v:EX.rec(EX.cur).v||0,draft:EX.d,dk:EX.setOf(EX.cur)?EX.dk:undefined})})}catch(e){}});
document.addEventListener('visibilitychange',()=>{if(document.hidden)EX.flush()});
