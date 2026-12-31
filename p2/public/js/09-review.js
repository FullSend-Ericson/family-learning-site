// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* ---------- Wrong-answer review: the book "review" ----------
   A review set is an attempt of book "review". Its field `set` names, for each part, the source book and test.
   A set holds at most one of each part, so every question keeps its original number and its original key.
   The marking desk builds new sets on its own: after each marking, and whenever it loads a child's attempts. */
var RV={sig:'',pool:[]};
var RV_NAMES={p1:'Book 1',p2:'Book 2',trainer1:'Trainer','cpe-sample':'Sample'};
var RV_KIND={R:'Reading',U:'Use of English',L:'Listening'};
var RV_KINDZ={R:'阅读',U:'语用',L:'听力'};
var RV_MIN={R1:10,R2:8,R3:8,R4:12,R5:18,R6:18,R7:15};
function rvSkill(pid){return pid[0]==='L'?'L':['R2','R3','R4'].includes(pid)?'U':'R'}
function rvBookName(id){const b=CATALOG.find(x=>x.id===id);return RV_NAMES[id]||(b?b.title:id)}
function rvPartName(pid){return (pid[0]==='L'?'Listening':rvSkill(pid)==='U'?'Use of English':'Reading')+' '+PARTS[pid].name}
function rvSrc(pid,t){t=t||T(S.test);return t&&t.set&&t.set.parts?t.set.parts[pid]:null}
function rvLabel(pid,t){const s=rvSrc(pid,t);return s?`${rvBookName(s.book)} · Test ${s.test} · ${rvPartName(pid)}`:''}
function rvAudio(n){if(S.book!=='review')return '';const s=rvSrc('L'+n);return s?`books/${s.book}/audio/t${s.test}p${n}.mp3`:''}
function rvTestLabel(t){const x=(BOOKS.review||[]).find(b=>b.id===t);return x?(x.set.kind==='A'?`Review ${t}`:`Set ${t} · ${RV_KIND[x.set.kind]||''}`):'No review yet'}
function rvSetKey(){return 'cpe-review-settings-'+(S.kid||'')}
function rvSettings(){let o={};try{o=JSON.parse(localStorage.getItem(rvSetKey())||'{}')||{}}catch(e){}return Object.assign({on:true,books:['p1','p2','trainer1','cpe-sample'],incB:true,gap:3,pend:1},o)}
function rvSaveSettings(o){try{localStorage.setItem(rvSetKey(),JSON.stringify(o))}catch(e){}}
function rvSets(){return Object.values(S.attempts).filter(a=>bookOf(a)==='review'&&!a.deleted&&a.set&&a.set.parts)}
function rvPending(a){return Object.keys(a.set.parts).some(pid=>!(a.rounds[pid[0]]||[]).length)}
function rvMeta(){const tests=(BOOKS.review||[]).map(x=>x.id).sort((a,b)=>a-b),c=CATALOG.find(b=>b.id==='review')||{};
  const m={id:'review',title:c.title||'Review',tests:tests.length?tests:[0],subject:'en',exam:'cpe',kind:'review',cover:c.cover,order:c.order};
  const t=T(S.test);return Object.assign(m,t?t.meta:{papers:['R'],parts:['R5'],rLabel:'Reading'})}
function rvBuildTest(a){const set=a.set,t={id:a.test,set,inst:{},tr:[]},key={};let keyed=true;
  const pids=Object.keys(set.parts).filter(p=>PARTS[p]).sort((x,y)=>x[0]===y[0]?+x.slice(1)-+y.slice(1):x[0]==='R'?-1:1);
  for(const pid of pids){const s=set.parts[pid],B=BOOKS[s.book],src=B&&B.find(x=>x.id===s.test);if(!src)return null;
    const k=(pid[0]==='R'?'p':'l')+pid.slice(1);t[k]=src[k];if(src.inst&&src.inst[k])t.inst[k]=src.inst[k];if(src[k+'inst'])t[k+'inst']=src[k+'inst'];
    if(pid[0]==='L'&&src.tr){t.tr.push({k:'part',n:+pid.slice(1)});t.tr.push(...trSegs(src,+pid.slice(1)))}
    if(src.key&&src.key[PARTS[pid].kk])key[PARTS[pid].kk]=src.key[PARTS[pid].kk];else keyed=false}
  if(keyed&&pids.length)t.key=key;
  const R=pids.filter(p=>p[0]==='R'),L=pids.filter(p=>p[0]==='L');
  t.meta={papers:[...(R.length?['R']:[]),...(L.length?['L']:[])],parts:R.length?R:undefined,lparts:L.length?L:undefined,rLabel:R.some(p=>rvSkill(p)==='R')?(R.some(p=>rvSkill(p)==='U')?'Reading and Use of English':'Reading'):'Use of English',rMin:R.reduce((m,p)=>m+(RV_MIN[p]||10),0)||undefined};
  return t}
function rvSummary(a){const rows=[];for(const [k,ids,label] of [['R',['R1','R5','R6','R7'],'Reading'],['U',['R2','R3','R4'],'Use of English'],['L',null,'Listening']]){const p=k==='L'?'L':'R';if(!has(p))continue;
  const P=k==='L'?lparts():rparts().filter(x=>ids.includes(x));if(!P.length)continue;const ok=marked(a,p),fs=firstScore(a,P),mx=P.reduce((s,q)=>s+(PARTS[q].b-PARTS[q].a+1)*PARTS[q].max,0);
  rows.push({k,label,raw:ok?fs.g:null,max:mx,fix:a.rounds[p].length>=2?fixedScore(a,P):null,sc:null,noScale:true})}
  return {rows,overall:null,partOnly:true}}
/* every marked round of every attempt, per source part (book|test|part) */
function rvHistory(){const P={};
  for(const a of Object.values(S.attempts)){if(a.deleted)continue;const bk=bookOf(a),rv=bk==='review';if(rv&&!(a.set&&a.set.parts))continue;
    for(const p of ['R','L'])(a.rounds[p]||[]).forEach((r,i)=>{if(!r.res)return;const per={};
      for(const [id,v] of Object.entries(r.res)){const pid=partOf(id);if(!pid||!v)continue;const x=per[pid]||(per[pid]={m:0,max:0,wrong:[],ans:{}});x.m+=+v.m||0;x.max+=+v.max||0;if((+v.m||0)<(+v.max||0)){x.wrong.push(+id.slice(1));x.ans[id.slice(1)]=String((r.answers||{})[id]||'').slice(0,60)}}
      for(const [pid,x] of Object.entries(per)){const src=rv?a.set.parts[pid]:{book:bk,test:a.test};if(!src||!x.max)continue;const k=src.book+'|'+src.test+'|'+pid;const e=P[k]||(P[k]={k,normal:[],review:[]});e[rv?'review':'normal'].push(Object.assign({at:String(r.at||a.createdAt||''),i,set:rv?a.test:null},x))}})}
  return P}
/* Tier A: an item wrong twice or more and still wrong in the latest round.
   Tier B: first marking lost 40% or more, and the latest round is not full marks.
   A part graduates after two review sets in a row at full marks (first marking), both after its latest ordinary round. */
function rvClassify(st){const out=[],H=rvHistory(),byAt=(a,b)=>a.at.localeCompare(b.at);
  for(const x of Object.values(H)){const [book,test,pid]=x.k.split('|');if(!st.books.includes(book))continue;const N=x.normal.sort(byAt);if(!N.length)continue;
    const cnt={};N.forEach(e=>e.wrong.forEach(q=>cnt[q]=(cnt[q]||0)+1));
    const last=N[N.length-1],first=N.filter(e=>e.i===0),worst=first.length?Math.max(...first.map(e=>(e.max-e.m)/e.max)):0,unres=last.wrong.filter(q=>cnt[q]>=2);
    const tier=unres.length?'A':(worst>=0.4&&last.m<last.max?'B':null);if(!tier)continue;
    const Rv=x.review.filter(e=>e.i===0).sort(byAt),after=Rv.filter(e=>e.at>last.at),grad=after.length>=2&&after.slice(-2).every(e=>e.m===e.max),lr=Rv[Rv.length-1];
    const hist={};[...N,...x.review].sort(byAt).forEach(e=>Object.entries(e.ans).forEach(([q,v])=>(hist[q]=hist[q]||[]).push(v||'(blank)')));
    out.push({book,test:+test,pid,skill:rvSkill(pid),tier,grad,loss:(last.max-last.m)/last.max,unres,hist,rvCount:Rv.length,lastRvAt:lr?Date.parse(lr.at)||0:0,lastRv:lr?lr.m+'/'+lr.max:''})}
  return out.sort((a,b)=>(a.tier<b.tier?-1:a.tier>b.tier?1:0)||b.loss-a.loss)}
function rvGenerate(){const st=rvSettings(),C=rvClassify(st);RV.pool=C;if(!st.on)return false;
  const sets=rvSets(),pend=sets.filter(rvPending),busy=new Set();pend.forEach(a=>Object.entries(a.set.parts).forEach(([pid,s])=>busy.add(s.book+'|'+s.test+'|'+pid)));
  const now=Date.now(),elig=C.filter(c=>!c.grad&&(c.tier==='A'||st.incB)&&!busy.has(c.book+'|'+c.test+'|'+c.pid)&&now-c.lastRvAt>=st.gap*864e5);
  let next=Math.max(0,...sets.map(a=>+a.test||0))+1,have=pend.length,made=false;
  /* one review holds one part of each kind: Reading, Use of English and Listening together */
  while(have<st.pend&&next<=500){const parts={};for(const c of elig)if(!c.used&&!parts[c.pid])parts[c.pid]=c;const ks=Object.keys(parts);if(!ks.length)break;
    const a=blank(next),at=new Date().toISOString();a.id='review-'+Date.now().toString(36)+Math.random().toString(36).slice(2,6);a.book='review';a.explicit=true;
    a.set={kind:'A',at,parts:Object.fromEntries(ks.map(pid=>{const c=parts[pid];c.used=true;return [pid,{book:c.book,test:c.test,tier:c.tier,wrong:c.unres,hist:c.hist}]}))};
    S.attempts[a.id]=a;touch(a);next++;have++;made=true}
  return made}
/* keeps BOOKS.review in step with the review attempts in S.attempts */
async function syncReview(){let ch=false;if(NAS&&S.desk&&S.kid){try{ch=rvGenerate()}catch(e){console.error(e)}}
  const sets=rvSets(),sg=(S.desk?'d':'k')+'|'+(S.kid||'')+'|'+sets.map(a=>a.id+':'+a.test).sort().join(',')+'|'+[...keyed].join(',');
  if(sg===RV.sig&&BOOKS.review)return ch;
  const need=new Set();sets.forEach(a=>Object.values(a.set.parts).forEach(s=>need.add(s.book)));
  for(const id of need){try{await ensureBook(id)}catch(e){console.error(e)}}
  const by={};for(const a of sets)if(!by[a.test]||String(a.createdAt)>String(by[a.test].createdAt))by[a.test]=a;
  BOOKS.review=Object.values(by).map(rvBuildTest).filter(Boolean);RV.sig=(S.desk?'d':'k')+'|'+(S.kid||'')+'|'+sets.map(a=>a.id+':'+a.test).sort().join(',')+'|'+[...keyed].join(',');
  if(S.book==='review')clampTest();return true}
function rvPdfSrc(name,t,para){const mm=/^(Listening)?.*Part (\d)$/.exec(name);if(!mm)return;const pid=(mm[1]?'L':'R')+mm[2],s=rvSrc(pid,t);if(!s)return;
  para('Source: '+rvLabel(pid,t)+'  (original question numbers)',{b:true,size:10,after:2});
  const H=Object.entries(s.hist||{});para('Review tier '+(s.tier||'?')+(H.length?'. Earlier wrong answers: '+H.map(([q,v])=>q+' ('+v.join(', ')+')').join('; '):''),{size:9.5,c:[105,112,122],after:6})}
function rvSaveFromForm(){const st=rvSettings();st.books=$$('[data-rvb]').filter(x=>x.checked).map(x=>x.dataset.rvb);st.incB=!!($('#rv-b')||{}).checked;st.on=!!($('#rv-on')||{}).checked;
  st.gap=Math.max(0,Math.min(60,Math.round(+(($('#rv-gap')||{}).value)||0)));st.pend=Math.max(1,Math.min(5,Math.round(+(($('#rv-pend')||{}).value)||1)));rvSaveSettings(st)}
function rvPanel(t){const st=rvSettings(),C=RV.pool||[],now=Date.now(),sets=rvSets(),busy={};sets.filter(rvPending).forEach(a=>Object.entries(a.set.parts).forEach(([pid,s])=>busy[s.book+'|'+s.test+'|'+pid]=a.test));
  const status=c=>{const k=c.book+'|'+c.test+'|'+c.pid,until=c.lastRvAt+st.gap*864e5;return c.grad?zI('Graduated','已毕业'):busy[k]?zI('In review '+busy[k],'在第 '+busy[k]+' 次重练'):(c.tier==='B'&&!st.incB)?zI('Tier B off','B 级未启用'):now<until?zI('Resting until '+new Date(until).toLocaleDateString(),'间隔中，'+new Date(until).toLocaleDateString()+' 后可再出'):zI('Waiting','待出题')};
  const n=s=>C.filter(s).length,open=C.filter(c=>!c.grad);
  let h=`<div class="panel"><h3 class="stem-q" style="margin-top:0">${zI('Wrong-answer review','错题重练')}</h3>`;
  if(t&&t.set){h+=`<p><b>${zI('This set','本组来源')}</b></p>`+Object.keys(t.set.parts).map(pid=>{const s=t.set.parts[pid];return `<p style="margin:2px 0">${esc(rvPartName(pid))} ← ${esc(rvBookName(s.book))} · Test ${s.test} · ${zI('tier','级别')} ${esc(s.tier||'')}${s.wrong&&s.wrong.length?' · '+zI('still wrong','仍错')+' '+s.wrong.join(', '):''}</p>`}).join('')}
  h+=`<p>${zB(`Open parts: ${open.length} (tier A ${n(c=>!c.grad&&c.tier==='A')}, tier B ${n(c=>!c.grad&&c.tier==='B')}) · graduated ${n(c=>c.grad)} · reviews waiting to be done or marked ${sets.filter(rvPending).length}. A new review, with Reading, Use of English and Listening parts together, is made as soon as the previous one has been marked.`,`未完成 ${open.length} 个 Part（A 级 ${n(c=>!c.grad&&c.tier==='A')}，B 级 ${n(c=>!c.grad&&c.tier==='B')}）· 已毕业 ${n(c=>c.grad)} · 待做或待批改的重练 ${sets.filter(rvPending).length}。上一次重练批改完，系统自动出下一次（阅读、语用、听力一起）。`)}</p>`;
  const bks=CATALOG.filter(b=>b.id!=='review'&&(b.exam||'cpe')==='cpe'&&(b.subject||'en')==='en');
  h+=`<details class="part"><summary>${zI('Settings','设置')}</summary><div class="tr"><p><label><input type="checkbox" id="rv-on"${st.on?' checked':''}> ${zI('Make sets automatically','自动出题')}</label></p><p>${zI('Books','纳入的书')}: ${bks.map(b=>`<label style="margin-right:12px;white-space:nowrap"><input type="checkbox" data-rvb="${esc(b.id)}"${st.books.includes(b.id)?' checked':''}> ${esc(b.title)}</label>`).join('')}</p><p><label><input type="checkbox" id="rv-b"${st.incB?' checked':''}> ${zI('Include tier B','包含 B 级')}</label></p><p><label>${zI('Days before a part can come back','同一 Part 再次出现的间隔（天）')} <input id="rv-gap" inputmode="numeric" value="${st.gap}" style="width:4em"></label> &nbsp; <label>${zI('Reviews waiting','待做的重练次数')} <input id="rv-pend" inputmode="numeric" value="${st.pend}" style="width:4em"></label></p><div class="acts"><button class="btn pri" data-act="rvsave">${zI('Save and update','保存并更新')}</button><button class="btn" data-act="rvgen">${zI('Check for new sets now','立即检查出题')}</button></div><p class="inst">${zB('Settings are kept on this device, for this child.','设置保存在本设备上，按孩子分别保存。')}</p></div></details>`;
  h+=`<details class="part"><summary>${zI('All parts in the review pool','错题池全部 Part')}<span>${C.length}</span></summary><div class="tr" style="overflow-x:auto"><table class="cmpT" style="width:100%"><tr><th>${zI('Source','来源')}</th><th>${zI('Part','部分')}</th><th>${zI('Tier','级别')}</th><th>${zI('Lost','失分')}</th><th>${zI('Still wrong','仍错题号')}</th><th>${zI('Review','重做')}</th><th>${zI('Status','状态')}</th></tr>${C.map(c=>`<tr><td>${esc(rvBookName(c.book))} · Test ${c.test}</td><td>${esc(rvPartName(c.pid))}</td><td>${c.tier}</td><td>${Math.round(c.loss*100)}%</td><td>${c.unres.join(', ')}</td><td>${c.rvCount?c.rvCount+' · '+c.lastRv:''}</td><td>${status(c)}</td></tr>`).join('')}</table></div></details></div>`;
  return h}
function rvDesk(a,t){if(NAS&&(S.xtab==='children'||!S.kid))return rResults(a,t);if(!t)return `<div class="one"><div class="col">${S.msg?`<div class="msg">${esc(S.msg)}</div>`:''}${rvPanel(null)}<p class="inst">${zB('No review set yet. Sets appear here as soon as there are parts to redo.','还没有错题重练组。错题池里有可重做的 Part 时，这里会自动出现。')}</p></div></div>`;
  if(S.xtab==='history')return rResults(a,t);
  let h=rResults(a,t);const i=h.indexOf('data-act="newatt"');if(i>0){const s=h.lastIndexOf('<div class="panel">',i),e=h.indexOf('</div></div>',i);if(s>0&&e>0)h=h.slice(0,s)+h.slice(e+12)}
  h=h.split(`Test ${S.test} results`).join(`Review ${S.test} results`).split(`Test ${S.test} 成绩`).join(`错题重练 ${S.test} 成绩`);return h.replace('<div class="col">','<div class="col">'+rvPanel(t))}
function rvEmpty(){return `<div class="one"><div class="col"><div class="panel"><h3 class="stem-q" style="margin-top:0">Review</h3><p>No review set is waiting yet. New sets appear here after your tests are marked.</p></div></div></div>`}


/* One-tap marking: every paper that is ready. First marking when answers exist; second marking only when the student has made corrections. */
function readyStage(a,p){if(!has(p))return 0;const R=a.rounds[p]||[],ids=allIds(p);if(!R.length)return ids.some(id=>norm(a.draft[p][id]))?1:0;
  if(R.length===1&&!a.revealed[p])return ids.some(id=>editable(a,id)&&norm(a.draft[p][id])&&norm(a.draft[p][id])!==norm(R[0].answers[id]))?2:0;return 0}
function readyList(){const keep=S.test,tests=(S.book==='review'||(BOOKS[S.book]||[]).some(x=>x.meta))?bookMeta().tests.filter(n=>T(n)):[S.test],out=[];
  for(const n of tests){S.test=n;const a=att();for(const p of ['R','L'])if(readyStage(a,p))out.push([n,p,readyStage(a,p)])}S.test=keep;return out}
function markAll(){const keep=S.test,L=readyList();for(const [n,p] of L){S.test=n;doMark(p)}S.test=keep;S.msg=L.length?zP(`Marked ${L.length} paper${L.length===1?'':'s'}.`,`已批改 ${L.length} 份。`):zP('Nothing is ready to mark.','没有可批改的内容。');render.keep=true;render()}
function markAllPanel(){const L=readyList(),nm=([n,p,st])=>(S.book==='review'?'Review '+n:'Test '+n)+' '+(p==='L'?'Listening':paperName('R'))+(st===2?' (2nd)':'');
  return `<div class="panel"><h3 class="stem-q" style="margin-top:0">${zI('Mark everything that is ready','一键批改')}</h3><p>${L.length?esc(L.map(nm).join(' · ')):zB(S.book==='review'?'Nothing to mark yet. The button marks every review set that has answers (or corrections), all at once, from any set page.':'Nothing to mark yet. The button marks every paper of this test that has answers (or corrections).',S.book==='review'?'目前没有可批改的内容。只要有组已作答（或已订正），这个按钮会在任意一组页面上把所有组一次批完。':'目前没有可批改的内容。这套题有作答（或订正）的部分，这个按钮会一次批完。')}</p><div class="acts"><button class="btn pri" data-act="markall"${L.length?'':' disabled'}>${zI(`Mark all (${L.length})`,`全部批改（${L.length}）`)}</button></div></div>`}
