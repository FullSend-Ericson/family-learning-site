// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* ---- Library: subject → exam → kind → cover shelf ---- */
const coverUrl=b=>b.ext?b.coverUrl||'':b.cover?`books/${b.id}/${b.cover}`:'';
/* math textbooks live in the math module (math.html); the library only lists them and opens that page */
async function loadMathLib(){LIBX=[];try{const ms=await api('/api/math/books'),map=CAT.mathbooks||{};LIBX=ms.map(m=>{const c=map[m.id]||{};return {id:'math:'+m.id,mid:m.id,ext:'math',title:m.title,sub:m.sub,subject:'math',exam:c.exam||'',kind:c.kind||'textbook',tags:c.tags||[],coverUrl:`mathbooks/${m.id}/cover.jpg`}})}catch(e){}}
const catSub=id=>(CAT.subjects||[]).find(x=>x.id===id);
const catExam=id=>{for(const sb of CAT.subjects||[])for(const g of sb.groups||[])for(const e of g.exams||[])if(e.id===id)return {sub:sb,group:g,exam:e};return null};
const booksIn=(sub,exam)=>CATALOG.concat(LIBX).filter(b=>(b.subject||'en')===sub&&(!exam||(b.exam||'')===exam||(b.tags||[]).includes(exam)));
const startedTests=id=>new Set(Object.values(S.attempts).filter(a=>bookOf(a)===id&&!a.deleted).map(a=>a.test)).size;
/* a name whose Chinese is the same as its English shows once */
const nm=o=>o?(!o.zh||o.zh===o.en?o.en:zI(o.en,o.zh)):'';
const examName=e=>e?(e.short?(!e.zh||e.zh===e.en?`${e.en} (${e.short})`:zI(`${e.en} (${e.short})`,`${e.zh}（${e.short}）`)):nm(e)):'';
function libDefaults(){const b=bookMeta();if(!S.libSub)S.libSub=b.subject||'en';if(!S.desk)return;if(!S.libExam||!catExam(S.libExam)||catExam(S.libExam).sub.id!==S.libSub){const own=b.subject===S.libSub?b.exam:null;S.libExam=own||((booksIn(S.libSub)[0]||{}).exam)||null}}
function bookCard(b){if(b.ext)return `<button class="bcard" data-act="pickmath" data-id="${esc(b.mid)}"><img src="${esc(b.coverUrl)}" alt="" loading="lazy"><span class="bt">${esc(b.title)}</span><span class="bs">${S.desk?zI('Textbook · opens in Math','教材 · 在数学页面打开'):libN(b)}</span></button>`;const n=b.tests.length,st=startedTests(b.id),cur=b.id===S.book,c=coverUrl(b);
  return `<button class="bcard${cur?' cur':''}" data-act="pickbook" data-id="${esc(b.id)}" aria-pressed="${cur}">${c?`<img src="${esc(c)}" alt="" loading="lazy">`:`<span class="gcover"><b>${esc(b.title)}</b></span>`}<span class="bt">${esc(b.title)}</span><span class="bs">${b.format==='ex1'?EX.card(b):zI(`${n} tests · ${st} started`,`共 ${n} 套 · 已开始 ${st} 套`)}</span>${cur?`<span class="bnow">${zI('Open now','当前')}</span>`:''}</button>`}
/* the book being opened: "Opening …", or the error with Try again (switchBook in 02-account.js) */
function bookLoadBox(){const L=S.bookLoad;if(!L)return '';const b=CATALOG.find(x=>x.id===L.id)||{title:L.id};
  return L.err?`<div class="msg err" role="alert">${esc(b.title)}: ${esc(L.err)} <button class="btn" data-act="bookretry" style="min-height:44px">${zI('Try again','重试')}</button></div>`:`<p class="inst" role="status">${zI('Opening '+esc(b.title)+'…','正在打开 '+esc(b.title)+'……')}</p>`}
/* ---- the child's library: made for many books. Search over all subjects, the books used last, one filter (all, or one exam), papers in rows by exam instead of covers ---- */
const libPlain=s=>String(s||'').normalize('NFD').replace(/[\u0300-\u036f]/g,'').toLowerCase();
const libLast=b=>{const x=window.KP&&KP.book(b.ext?'ma':b.subject,b.ext?b.mid:b.id);return (x&&x.last)||(b.id===S.book?'1':'')};
const libPaper=b=>['past','practice','full'].includes(b.kind);
/* newest paper first: 2024 before 2023, then by name */
const libSort=l=>[...l].sort((a,b)=>{const y=s=>+((/(?:19|20)\d\d/.exec(s.title)||[0])[0]);return y(b)-y(a)||a.title.localeCompare(b.title,'en',{numeric:true})});
const libFar=b=>{const x=window.KP&&KP.book(b.ext?'ma':b.subject,b.ext?b.mid:b.id);return x&&x.of?`<span class="lbar" aria-hidden="true"><i style="width:${Math.round(100*x.done/x.of)}%"></i></span>`:''};
const libN=b=>{if(!b.ext)return b.format==='ex1'?EX.card(b):zI(`${b.tests.length} tests · ${startedTests(b.id)} started`,'',`${b.tests.length} tests · ${startedTests(b.id)} commencés`);const x=window.KP&&KP.book('ma',b.mid);return x&&x.of?zI(`${x.done} of ${x.of} done`,'',`${x.done} sur ${x.of}`):zI('Not started','','Pas commencé')};
function bookRow(b){const c=coverUrl(b),e=catExam(b.exam);return `<button class="brow" data-act="${b.ext?'pickmath':'pickbook'}" data-id="${esc(b.ext?b.mid:b.id)}"${!b.ext&&b.id===S.book?' aria-current="true"':''}>${c&&!libPaper(b)?`<img src="${esc(c)}" alt="" loading="lazy">`:''}<span class="brt"><b>${esc(b.title)}</b><small>${e?esc(e.exam.en)+' · ':''}${libN(b)}</small></span>${libFar(b)}</button>`}
const libRows=l=>`<div class="brows">${l.map(bookRow).join('')}</div>`;
function libFound(){const w=libPlain(S.libQ).split(/\s+/).filter(Boolean),L=CATALOG.concat(LIBX).filter(b=>{const e=[b.exam].concat(b.tags||[]).map(catExam).filter(Boolean).map(x=>x.exam.en+' '+(x.exam.short||'')+' '+x.group.en).join(' '),t=libPlain([b.title,b.sub,e,(catSub(b.subject||'en')||{}).en].join(' '));return w.every(x=>t.includes(x))});
  return L.length?libRows(L.slice(0,60)):`<p class="inst">${zI('Nothing found. Try a shorter word, or a year.','','Aucun résultat. Essaie un mot plus court, ou une année.')}</p>`}
function libBody(){if(libPlain(S.libQ).trim())return libFound();const subs=(CAT.subjects||[]).filter(x=>booksIn(x.id).length),sb=subs.find(x=>x.id===S.libSub)||subs[0];if(!sb)return `<div class="shelf">${CATALOG.map(bookCard).join('')}</div>`;
  let h=subs.length>1?`<div class="seg libsub" role="group" aria-label="Subject">${subs.map(x=>`<button data-act="libsub" data-v="${x.id}" aria-pressed="${x.id===sb.id}">${esc(x.en)}<em class="lcount">${booksIn(x.id).length}</em></button>`).join('')}</div>`:'';
  const all=booksIn(sb.id),G=(sb.groups||[]).map(g=>({g,ex:g.exams.map(e=>({e,n:booksIn(sb.id,e.id).length})).filter(x=>x.n)})).filter(x=>x.ex.length),n=G.reduce((a,x)=>a+x.ex.length,0),on=S.libExam&&G.some(x=>x.ex.some(y=>y.e.id===S.libExam))?S.libExam:'';
  if(all.length>4&&!on){const u=(window.KP?KP.recent(all.filter(libLast),libLast):[]).slice(0,3);if(u.length)h+=`<section class="lkind"><h3 class="lkh">${zI('Used last','','Ouverts récemment')}</h3>${libRows(u)}</section>`}
  if(n>1)h+=`<div class="lfilt" role="group" aria-label="${zP('Show','','Afficher').replace('\n',' · ')}"><button class="chip" data-act="libexam" data-v="" aria-pressed="${!on}">${zI('All','','Tous')}<em class="lcount">${all.length}</em></button>${G.map(({ex})=>ex.map(({e,n})=>`<button class="chip" data-act="libexam" data-v="${e.id}" aria-pressed="${on===e.id}">${esc(e.en)}<em class="lcount">${n}</em></button>`).join('')).join('')}</div>`;
  const list=booksIn(sb.id,on),K=sb.kinds||[],KF={textbook:'Manuels',past:'Annales',practice:'Tests d’entraînement',course:'Exercices du cours',full:'Tests complets'};
  const S1=K.concat([{id:'',en:'Other'}]).map(k=>({k,bs:list.filter(b=>k.id?b.kind===k.id:!K.some(y=>y.id===b.kind))})).filter(x=>x.bs.length);if(on)S1.sort((a,b)=>b.bs.some(x=>x.exam===on)-a.bs.some(x=>x.exam===on));   // the books made for this exam before those that only help with it
  for(const {k,bs} of S1){
    h+=`<section class="lkind"><h3 class="lkh">${zI(k.en,'',KF[k.id]||(k.id?k.en:'Autres'))}<span class="lkn">${bs.length}</span></h3>`;
    if(!libPaper(bs[0])||bs.length<5&&bs.every(coverUrl))h+=`<div class="shelf">${bs.map(bookCard).join('')}</div>`;
    else{const by={};bs.forEach(b=>(by[on||b.exam||'']=by[on||b.exam||'']||[]).push(b));const ids=Object.keys(by);
      h+=ids.map(id=>ids.length<2?libRows(libSort(by[id])):`<details class="lex" data-lex="${esc(id)}"${(S.libOpen||{})[id]?' open':''}><summary>${esc((catExam(id)||{exam:{en:'Other'}}).exam.en)}<span class="lkn">${by[id].length}</span></summary>${libRows(libSort(by[id]))}</details>`).join('')}
    h+='</section>'}
  return h}
function rShelf(){libDefaults();if(window.KP&&S.me)KP.load(S.me.id);
  return `<div class="one"><div class="col lib"><div class="lhead"><h2 class="h2">${zI('Books','','Livres')}</h2><input id="libQ" type="search" autocomplete="off" placeholder="${zP('Search all books','','Chercher un livre').replace('\n',' · ')}" aria-label="${zP('Search all books','','Chercher un livre').replace('\n',' · ')}" value="${esc(S.libQ||'')}"></div>${bookLoadBox()}<div id="libR">${libBody()}</div></div></div>`}
document.addEventListener('input',e=>{if(e.target.id==='libQ'){S.libQ=e.target.value;const r=$('#libR');if(r)r.innerHTML=libBody()}});
/* no picture of the cover: the title on a plain one */
document.addEventListener('error',e=>{const i=e.target;if(i.tagName!=='IMG'||S.desk||!i.closest||!i.closest('#libR'))return;if(i.closest('.brow')){i.remove();return}const g=document.createElement('span'),b=document.createElement('b'),t=i.closest('.bcard').querySelector('.bt');g.className='gcover';b.textContent=t?t.textContent:'';g.append(b);i.replaceWith(g)},true);
document.addEventListener('toggle',e=>{const d=e.target;if(d.dataset&&d.dataset.lex!==undefined)(S.libOpen=S.libOpen||{})[d.dataset.lex]=d.open},true);
document.addEventListener('kidprogress',()=>{if(S.lib&&!S.desk&&S.me&&!S.gate){const r=$('#libR');if(r)r.innerHTML=libBody()}});
function rLibrary(){if(!S.desk)return rShelf();libDefaults();const subs=(CAT.subjects||[]).filter(sb=>S.desk||booksIn(sb.id).length);
  const sb=catSub(S.libSub)||subs[0];if(!sb)return `<div class="one"><div class="col"><div class="shelf">${CATALOG.map(bookCard).join('')}</div></div></div>`;
  let h=`<div class="one"><div class="col lib"><h2 class="h2">${zI('Books','书库')}</h2>${bookLoadBox()}`;
  if(subs.length>1)h+=`<div class="seg libsub" role="group" aria-label="Subject">${subs.map(x=>`<button data-act="libsub" data-v="${x.id}" aria-pressed="${x.id===sb.id}">${nm(x)}</button>`).join('')}</div>`;
  h+=`<div class="libexams">${(sb.groups||[]).map(g=>{const ex=g.exams.map(e=>({e,n:booksIn(sb.id,e.id).length}));if(!S.desk&&!ex.some(x=>x.n))return '';
    return `<div class="lgroup"><span class="lgname">${nm(g)}</span><span class="lchips">${ex.filter(x=>x.n||S.desk).map(({e,n})=>`<button class="chip" data-act="libexam" data-v="${e.id}" aria-pressed="${S.libExam===e.id}"${n?'':' disabled'}>${examName(e)}<em class="lcount">${n}</em></button>`).join('')}</span></div>`}).join('')}</div>`;
  const list=booksIn(sb.id,S.libExam);
  if(!list.length)h+=`<p class="inst">${zI('No books here yet.','这里还没有书。')}</p>`;
  else{const kinds=(sb.kinds||[]).map(k=>({k,bs:list.filter(b=>(b.kind||'')===k.id)}));const other=list.filter(b=>!(sb.kinds||[]).some(k=>k.id===b.kind));if(other.length)kinds.push({k:{en:'Other',zh:'其他'},bs:other});
    h+=kinds.filter(x=>x.bs.length).map(({k,bs})=>`<section class="lkind"><h3 class="lkh">${nm(k)}<span class="lkn">${bs.length}</span></h3><div class="shelf">${bs.map(bookCard).join('')}</div></section>`).join('')}
  return h+'</div></div>'}
function kidBooksHTML(k){const sel=Array.isArray(k.books)?k.books:null;const groups={};CATALOG.forEach(b=>{const ce=catExam(b.exam);const key=ce?ce.exam.id:'other';(groups[key]=groups[key]||{name:ce?examName(ce.exam):zI('Other','其他'),bs:[]}).bs.push(b)});
  const n=sel?sel.length:CATALOG.length;
  return `<details class="kidbooks"><summary>${zI(`Books ${esc(k.name)} can see`,`${esc(k.name)} 能看到的书`)}<span class="lkn">${n}/${CATALOG.length}</span></summary><p class="inst">${zI('Untick a book to hide it from this child. Their saved work is kept.','取消勾选即对这个孩子隐藏这本书，已保存的作答不受影响。')}</p>${Object.values(groups).map(g=>`<div class="kbg"><div class="lgname">${g.name}</div>${g.bs.map(b=>`<label class="kb"><input type="checkbox" data-kb="${k.id}" value="${esc(b.id)}"${!sel||sel.includes(b.id)?' checked':''}>${esc(b.title)}</label>`).join('')}</div>`).join('')}</details>`}
function rChildren(){const rows=S.kids.map(k=>`<div class="panel"><div class="kidrow"><label class="glab">${zI('Name','名字')}<input id="kn-${k.id}" value="${esc(k.name)}" autocomplete="off"></label><label class="glab">${zI('New PIN','新 PIN')}<input id="kp-${k.id}" type="password" inputmode="numeric" autocomplete="new-password" placeholder="${(L=>L==='en'?'Leave blank to keep':L==='zh'?'留空则不变':'Leave blank to keep · 留空则不变')(lang())}"></label></div>${kidBooksHTML(k)}<div class="acts"><button class="btn" data-act="kidsave" data-id="${k.id}">${zI('Save','保存')}</button><button class="btn warn" data-act="kiddel" data-id="${k.id}">${zI('Remove account','删除账号')}</button></div></div>`).join('');
  return `<div class="one"><div class="col"><h2 class="h2">${zI('Children','孩子')}</h2><p class="inst">${zB("Each child signs in with their name and PIN and sees only their own paper. Removing an account keeps that child's files in the data folder, but they no longer appear here.",'每个孩子用自己的名字和 PIN 登录，只能看到自己的试卷。删除账号后，这个孩子的文件仍保留在 data 文件夹里，但不再显示在这里。')}</p>${S.msg?`<div class="msg${S.msgErr?' err':''}">${esc(S.msg)}</div>`:''}${rows}<div class="panel"><h3 class="stem-q" style="margin-top:0">${zI('Add a child','添加孩子')}</h3><div class="kidrow"><label class="glab">${zI('Name','名字')}<input id="kn-new" autocomplete="off"></label><label class="glab">${zI('PIN','PIN 码')}<input id="kp-new" type="password" inputmode="numeric" autocomplete="new-password"></label></div><div class="acts"><button class="btn pri" data-act="kidadd">${zI('Add child','添加')}</button></div></div><div class="panel"><h3 class="stem-q" style="margin-top:0">${zI('Parent PIN','家长 PIN')}</h3><label class="glab" style="max-width:280px">${zI('New parent PIN','新的家长 PIN')}<input id="pp-new" type="password" inputmode="numeric" autocomplete="new-password"></label><div class="acts"><button class="btn" data-act="ppsave">${zI('Change parent PIN','修改家长 PIN')}</button></div></div></div></div>`}
async function kidAct(act,b){S.msg='';S.msgErr=false;try{if(act==='kidadd'){const k=await send('/api/kids','POST',{name:$('#kn-new').value,pin:$('#kp-new').value});S.kids=await api('/api/kids');if(!S.kid){S.kid=k.id;await nasLoad()}S.msg=zP(k.name+' added.','已添加 '+k.name+'。')}
    else if(act==='kidsave'){const id=b.dataset.id,body={name:$('#kn-'+id).value};const pin=$('#kp-'+id).value;if(pin)body.pin=pin;const kb=$$(`[data-kb="${id}"]`);if(kb.length){const on=kb.filter(x=>x.checked).map(x=>x.value);if(!on.length)throw new Error(zP('Leave at least one book ticked.','至少要勾选一本书。'));body.books=on.length===kb.length?null:on}await send('/api/kids/'+id,'PATCH',body);S.kids=await api('/api/kids');S.msg=zP('Saved.','已保存。')}
    else if(act==='kiddel'){await send('/api/kids/'+b.dataset.id,'DELETE');S.kids=await api('/api/kids');if(S.kid===b.dataset.id){S.kid=S.kids[0]?S.kids[0].id:null;S.attempts={};await nasLoad()}S.msg=zP('Account removed.','账号已删除。')}
    else if(act==='ppsave'){await send('/api/parent','PATCH',{pin:$('#pp-new').value});S.msg=zP('Parent PIN changed.','家长 PIN 已修改。')}}catch(e){S.msg=e.message;S.msgErr=true}render.keep=true;render()}
async function initRuntime(){try{const lp=JSON.parse(localStorage.getItem(STORE+'-pin')||'null');if(lp)S.pinRec=lp}catch(e){}
  if(!window.claude||!window.claude.use)return;try{
  const [downloads,db,user]=await Promise.all([claude.use('downloads'),claude.use('db'),claude.use('user')]);S.downloads=downloads;
  if(db&&user){const uid=await user.id();if(uid){S.db=db;S.uid=uid;const col=db.collection('data/users/'+uid);const snap=await col.get();
    mergeDocs(snap.docs);
    for(const a of Object.values(S.attempts))if(!isBlank(a)&&!snap.docs.some(d=>d.id===a.id))dirty.add(a.id);
    if(dirty.size)flush();
    try{col.onSnapshot(sn=>mergeDocs(sn.docs),()=>{})}catch(e){}}}
  }catch(e){console.warn('runtime',e)}render.keep=true;if(!S.gate)render()}
