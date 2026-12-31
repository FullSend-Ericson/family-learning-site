// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* Courses in the structure of the original: contents on the left, one lesson on the right, the exercises of that lesson below.
   Data: books/<id>/course.json (contents) and books/<id>/lessons/<lesson>.json (one page). A course with "uses" has no exercises of its own: it opens those of the other book, records are shared. */
const COURSES={};
EX.C=()=>COURSES[S.book]||null;
EX.xb=()=>EX.isPart(EX.cur)&&EX.K?EX.K.pb:(EX.C()||{}).uses||S.book;                 /* the book that owns the exercises */
EX.base=()=>NAS?`books/${EX.xb()}/`:'';
async function ensureCourse(id){if(COURSES[id])return;const r=await fetch(`books/${id}/course.json`,{cache:'no-cache',signal:AbortSignal.timeout?AbortSignal.timeout(20000):undefined});if(!r.ok)throw new Error('Could not load '+id);const c=await r.json();c.les=c.sections.flatMap((s,i)=>s.les.map(l=>Object.assign(l,{s:i})));c.by=Object.fromEntries(c.les.map(l=>[l.id,l]));c.pages={};COURSES[id]=c}
EX.L=()=>{const c=EX.C();return c?c.by[EX.les]||c.les[0]:null};
EX.label=id=>{const l=EX.L(),c=EX.C(),e=l&&(l.ex||[]).find(x=>x[0]===id);if(e)return e[1];if(c)for(const y of c.les)for(const x of y.ex||[])if(x[0]===id)return x[1];const f=EX.find(id);return f?String(f.x.n):''};
EX.sibs=()=>{const l=EX.L();return l?(l.ex||[]).map(x=>x[0]):EX.unit().ex.map(x=>x.id)};
EX.page=id=>{const m=/-(livre|cahier)-p(\d+)-/.exec(id);return m?(m[1]==='livre'?'Livre':'Cahier')+' p. '+m[2]:''};
EX.closedEx=id=>{const r=EX.recs[id]||{};return r.state==='closed'||(r.runs||[]).some(x=>x.closed)};
/* a correction or transcript: open when one (all) of its exercises are finished; the server applies the same rule */
EX.setLocked=need=>{let open=true;for(const e of need){const s=EX.sof[e];if(!s)continue;if(EX.closedEx(e)&&!(EX.recs[e]||{}).set)return false;open=open&&EX.setFin(s)}return !open};
EX.locked=(need,all)=>!S.desk&&!!need&&need.length>0&&(EX.setLocked(need)||!(all?need.every(EX.closedEx):need.some(EX.closedEx)));
EX.store=(k,v)=>{try{localStorage.setItem(k+'|'+S.book,JSON.stringify(v))}catch(e){}};
EX.stored=k=>{try{return JSON.parse(localStorage.getItem(k+'|'+S.book)||'null')}catch(e){return null}};

/* which lesson is shown: the stored one, or the first */
EX.startCourse=async()=>{const c=EX.C();if(!c)return;const r=await EX.call('GET',`/api/ex/lessons?book=${encodeURIComponent(S.book)}${S.desk?'&kid='+encodeURIComponent(S.kid):''}`);EX.ld=r.ok?r.j.done:{};const l=EX.stored('ex-les');EX.les=c.by[l]?l:c.les[0].id;EX.secs=new Set([c.by[EX.les].s]);EX.find_=''};
/* the lesson that shows exercise id: the current one if it has it */
EX.lesOf=id=>{const c=EX.C(),l=EX.L();if(!c)return null;if(l&&(l.ex||[]).some(x=>x[0]===id))return l.id;const f=c.les.find(y=>(y.ex||[]).some(x=>x[0]===id));return f?f.id:null};
EX.goLes=async id=>{const c=EX.C();if(!c||!c.by[id])return;EX.les=id;EX.secs.add(c.by[id].s);EX.store('ex-les',id);EX.drawer(false);await EX.open(null)};
EX.doneLes=async()=>{const id=EX.les,on=!EX.ld[id],book=S.book;const r=await EX.call('PUT','/api/ex/lessons',{book,id,done:on});if(book!==S.book)return;if(r.ok){EX.ld=r.j.done;EX.sumAt=0;EX.lesMsg=''}else EX.lesMsg=r.j&&r.j.error||'error';EX.lesson()};

/* ---- contents ---- */
const plain=s=>s.normalize('NFD').replace(/[̀-ͯ]/g,'').toLowerCase();
EX.navList=()=>{const c=EX.C(),q=plain(EX.find_||'').trim();let h='';
  c.sections.forEach((s,i)=>{const hit=q?s.les.filter(l=>plain(l.t+' '+(l.sub||'')).includes(q)):s.les;if(q&&!hit.length)return;if(s.g&&!q)h+=`<div class="cng" lang="fr">${esc(s.g)}</div>`;
    const open=!s.t||q||EX.secs.has(i),d=s.les.filter(l=>EX.ld[l.id]).length,cur=c.by[EX.les].s===i;
    if(s.t)h+=`<button class="cns${cur?' cur':''}" data-x="sec" data-v="${i}" aria-expanded="${!!open}"><i>${open?'▾':'▸'}</i><span lang="fr">${esc(s.t)}</span><em>${d}/${s.les.length}</em></button>`;
    if(open)h+=`<div class="cnl">${hit.map(l=>{const e=l.ex||[],k=e.filter(x=>(EX.recs[x[0]]||{}).state==='closed').length;return `<button data-x="les" data-id="${l.id}"${l.id===EX.les?' aria-current="true"':''} class="${EX.ld[l.id]?'done':''}"><i>${EX.ld[l.id]?'✓':l.v?'▸':'·'}</i><span lang="fr">${esc(l.t)}${l.sub?`<small>${esc(l.sub)}</small>`:''}${EX.stars(l.id)}</span>${e.length?`<em title="${zP('exercises','练习','exercices').replace('\n',' ')}">✎ ${k}/${e.length}</em>`:''}</button>`}).join('')}</div>`});
  return h||`<p class="inst">${zI('Nothing found.','没有找到。','Aucun résultat.')}</p>`};
/* stars of a finished lesson (js/kid-progress.js); only for the child */
EX.say1=(en,fr)=>zP(en,'',fr).replace('\n',' · ');
EX.stars=id=>!S.desk&&window.KP?KP.starsAt('fr',S.book,id,EX.say1):'';
document.addEventListener('kidprogress',()=>{if(S.desk||!S.me||S.gate||S.lib||!EX.on()||!EX.loaded)return;if(EX.C()&&!EX.cur&&!EX.K&&$('#cP'))EX.lesson();else if(EX.K&&EX.K.v==='stats'&&!EX.cur){render.keep=true;render()}});
EX.nav=()=>{const n=$('#cN');if(!n)return;if(!S.desk&&window.KP&&S.me)KP.load(S.me.id);if(!n.firstChild){n.innerHTML=`<div class="cnh"><input id="cQ" type="search" placeholder="${zP('Search lessons','搜索课名','Chercher une leçon').replace('\n',' ')}" aria-label="Search" value="${esc(EX.find_||'')}"><button class="cnx" data-x="nav" aria-label="Close">✕</button></div><div id="cNl"></div>`;EX.navH=null}
  const h=EX.navList();if(h!==EX.navH){const l=$('#cNl'),t=n.scrollTop;l.innerHTML=h;n.scrollTop=t;EX.navH=h}
  if(EX.navAt!==EX.les+'|'+!!EX.cur){EX.navAt=EX.les+'|'+!!EX.cur;EX.navSee()}};
EX.navSee=()=>{const n=$('#cN'),c=n&&n.querySelector('[aria-current]');if(c&&n.clientHeight){const a=c.offsetTop,b=n.scrollTop;if(a<b+110||a>b+n.clientHeight-60)n.scrollTop=Math.max(0,a-n.clientHeight/3)}};
EX.drawer=on=>{document.body.classList.toggle('cnav',on);let v=$('#cNb');if(on&&!v){v=document.createElement('div');v.id='cNb';v.dataset.x='nav';document.body.appendChild(v)}if(v)v.hidden=!on;if(on)EX.navSee()};
EX.cparts=el=>{const l=EX.L(),c=EX.C(),s=c.sections[l.s];let h=`<button class="chip cham" data-x="nav">☰ ${zI('Contents','目录','Sommaire')}</button>`+(EX.cur?'':EX.kChip());
  if(EX.cur){let p='';h+=`<button class="chip" data-x="list">← <span class="cut" lang="fr">${esc(l.t)}</span></button>`+(l.ex||[]).map(([id,n])=>{const [k]=EX.status(id),g=EX.page(id),f=EX.find(id);const sp=g&&g!==p?`<span class="cpg">${g}</span>`:'';p=g;return sp+`<button class="chip xn ${k}" data-x="open" data-id="${id}" aria-pressed="${id===EX.cur}" title="${f?esc(f.x.inst.slice(0,90)):''}">${esc(n)}${k==='done'?'<em>✓</em>':k==='lock'?'<em>🔒</em>':k?'<em>•</em>':''}</button>`}).join('')}
  else h+=`<span class="cwh" lang="fr">${esc([s.g,s.t].filter(Boolean).join(' · ')||bookMeta().title)}</span>`;
  if(S.desk&&!EX.cur)h+=`<button class="chip" data-act="xtab" data-v="children" aria-pressed="false">${zI('Children','孩子')}</button>`;return h};

/* ---- one lesson ---- */
EX.murl=m=>`media/${S.book}/${m}`;
EX.getPage=id=>{const c=EX.C();if(!c.pages[id]){const u=`books/${S.book}/lessons/${id}.json`;c.pages[id]=fetch(u,{cache:'no-cache'}).then(r=>{if(!r.ok)throw new Error('Could not load the lesson ('+r.status+')');return r.json()});c.pages[id].catch(()=>{delete c.pages[id]})}return c.pages[id]};
EX.img=(w,p)=>{const g=EX.C().pg[w],n=p+g.add;return g.src.replace(/%(\d)/,(m,d)=>String(n).padStart(+d,'0'))};
EX.lockNote=(need,all)=>{const n=need.map(EX.label);return `🔒 ${EX.setLocked(need)&&need.some(e=>EX.sof[e]&&EX.sets[EX.sof[e]].length>1)?zI('Opens when the whole set is checked','整套检查完后开放','S’ouvre quand toute la série est vérifiée'):all&&need.length>1?zI('Opens when all exercises of this lesson are finished','做完本课全部练习后开放','S’ouvre quand tous les exercices de cette leçon sont terminés'):need.length>1?zI('Opens after the first finished exercise of this lesson','做完本课任意一道练习后开放','S’ouvre après le premier exercice terminé de cette leçon'):zI('Opens when exercise '+n[0]+' is finished','做完练习 '+n[0]+' 后开放','S’ouvre quand l’exercice '+n[0]+' est terminé')}`};
EX.lesKey=o=>[EX.les,S.book,S.desk,S.lang,EX.locked(o.vneed),(o.tr||[]).map(t=>EX.locked(t.need,t.all)),(o.att||[]).map(t=>EX.locked(t.need,t.all))].join('|');
EX.lesStatic=o=>{const c=EX.C();let h='';
  if(o.video)h+=EX.locked(o.vneed)?`<div class="panel clock"><p>${zI('Video of the correction','讲评视频','Vidéo de la correction')} · ${EX.lockNote(o.vneed)}</p></div>`:`<div class="cvid"><video id="cVid" controls playsinline preload="metadata" src="${EX.murl(o.video)}">${o.vtt?`<track kind="subtitles" srclang="${esc(o.vlang||'fr')}" label="${zP('Subtitles','字幕','Sous-titres').replace('\n',' ')}" src="${EX.murl(o.vtt)}">`:''}</video>${EX.vbar()}</div>${EX.chaps(o.chapters)}`;
  for(const m of o.imgs||[])h+=`<button class="xdoc" data-x="zoom" data-src="${EX.murl(m)}"><img src="${EX.murl(m)}" alt=""></button>`;
  if(o.html)h+=`<div class="chtml" lang="fr">${o.html}</div>`;
  for(const t of o.tr||[])h+=EX.locked(t.need,t.all)?`<div class="panel clock"><p><b lang="fr">${esc(t.t)}</b> · ${EX.lockNote(t.need,t.all)}</p></div>`:`<details class="part" data-tr="${t.m}"><summary lang="fr">${esc(t.t)}</summary><div class="tr chtml" lang="fr"></div></details>`;
  const A=o.att||[],au=A.filter(a=>a.ext==='mp3'),fl=A.filter(a=>a.ext!=='mp3'),lk=a=>EX.locked(a.need,a.all);
  if(au.length)h+=`<h3 class="chd">${zI('Audio','音频','Audio')}</h3>${au.map(a=>lk(a)?`<div class="caud"><b lang="fr">${esc(a.t)}</b><p class="inst">${EX.lockNote(a.need,a.all)}</p></div>`:`<div class="caud"><b lang="fr">${esc(a.t)}</b><audio controls preload="none" src="${EX.murl(a.m)}"></audio>${a.img?`<button class="xv" data-x="zoom" data-src="${EX.murl(a.img)}">${zI('Word list','词汇表','Liste de mots')}</button>`:''}</div>`).join('')}`;
  if(fl.length)h+=`<h3 class="chd">${zI('Files','附件','Fichiers')}</h3><div class="cfil">${fl.map(a=>lk(a)?`<span class="xv off"><span lang="fr">${esc(a.t)}</span> <small>${EX.lockNote(a.need,a.all)}</small></span>`:`<a class="xv" href="${EX.murl(a.m)}" target="_blank" rel="noopener"><span lang="fr">${esc(a.t)}</span> <em>${esc(a.ext.toUpperCase())}</em></a>`).join('')}</div>`;
  const by={};(o.pages||[]).forEach(([w,p])=>(by[w]=by[w]||[]).push(p));const HT={livre:['Textbook pages','教材页','Pages du livre'],cahier:['Workbook pages','练习册页','Pages du cahier'],ho:['Handout pages','讲义页','Pages du polycopié']};
  for(const w in by){const g=c.pg[w];h+=`<h3 class="chd">${zI(...HT[w])} <small>${esc(g.t)}${by[w][0]}${by[w].length>1?'–'+by[w][by[w].length-1]:''}</small></h3><div class="cpgs">${by[w].map(p=>`<button data-x="page" data-w="${w}" data-p="${p}"><img loading="lazy" src="${EX.img(w,p)}" alt=""><small>${esc(g.t)}${p}</small></button>`).join('')}</div>`}
  return h};
EX.lesEx=l=>{const e=l.ex||[];if(!e.length)return '';let ls='';const box=s=>s&&EX.setOf(EX.sets[s][0])&&EX.sets[s].some(i=>(EX.recs[i]||{}).v)?`<div class="panel xset">${EX.setBox(s)}</div>`:'';let h=`<h3 class="chd">${zI('Exercises','练习','Exercices')} <small>${e.filter(x=>(EX.recs[x[0]]||{}).state==='closed').length}/${e.length}</small></h3>`,p='';
  for(const [id,n] of e){const f=EX.find(id);if(!f)continue;const x=f.x,[c,t]=EX.status(id),g=EX.page(id);const st=EX.sof[id];if(st&&ls&&st!==ls){h+=box(ls);ls=''}if(st)ls=st;if(g&&g!==p){p=g;h+=`<h4 class="xsec">${g}</h4>`}
    h+=`<button class="xrow ${c}" data-x="open" data-id="${id}"><span class="num">${esc(n)}</span><span class="xri"><span lang="fr">${esc(x.inst.length>170?x.inst.slice(0,168)+'…':x.inst)}</span><small>${EX.type(x)} · ${x.skills.map(s=>zI(...EXS[s])).join(', ')}${x.audio?' · 🎧':''}${S.desk?' · '+x.tags.map(EX.tagName).join(', '):''}</small></span><b class="xst">${t}</b></button>`}
  return h+box(ls)};
EX.lesFoot=()=>{const c=EX.C(),i=c.les.indexOf(EX.L()),a=c.les[i-1],b=c.les[i+1],d=EX.ld[EX.les];
  const mid=S.desk?`<span class="inst" style="margin:0">${d?'✓ '+zI('Done','已完成')+' '+shortDate(d):zI('Not marked as done','孩子还没标记完成')}</span>`:`<button class="btn${d?' cdone':' pri'}" data-x="lesdone" aria-pressed="${!!d}">${d?'✓ '+zI('Done','已完成','Terminée'):zI('Mark as done','标记为已完成','Marquer comme terminée')}</button>`;
  return (EX.lesMsg?`<div class="msg err">${esc(EX.lesMsg)}</div>`:'')+`<div class="foot cfoot"><button class="btn" data-x="les" data-id="${a?a.id:''}"${a?'':' disabled'}>← ${zI('Previous lesson','上一课','Leçon précédente')}</button>${mid}<button class="btn" data-x="les" data-id="${b?b.id:''}"${b?'':' disabled'}>${zI('Next lesson','下一课','Leçon suivante')} →</button></div>`};
/* the page in parts: the part with the players is only drawn again when the lesson or a lock changes */
EX.lesson=()=>{const B=$('#body'),l=EX.L(),c=EX.C();if(!$('#cP')){B.innerHTML='<div class="cw"><nav id="cN"></nav><div id="cP"><div class="col"><div id="cH"></div><div id="cJ"></div><div id="cS"></div><div id="cE"></div><div id="cF"></div></div></div></div>';EX.shell=null;EX.lesK=null;EX.navAt=''}
  EX.nav();const s=c.sections[l.s];{const hh=`<h2 class="h2" lang="fr">${esc(l.t)}${l.sub?` <small>${esc(l.sub)}</small>`:''}</h2>${EX.stars(l.id)}`;if($('#cH').dataset.h!==hh){$('#cH').innerHTML=hh;$('#cH').dataset.h=hh}}
  const E=(S.desk?EX.deskTop({}):EX.weakBox())+EX.lesEx(l);if($('#cE').dataset.h!==E){$('#cE').innerHTML=E;$('#cE').dataset.h=E}$('#cF').innerHTML=EX.lesFoot();EX.jump();
  const id=l.id,book=S.book;if(EX.lesK&&!EX.lesK.startsWith(id+'|'+book+'|')){$('#cS').innerHTML='';EX.lesK=null;$('#cP').scrollTop=0}
  EX.getPage(id).then(o=>{if(EX.cur||book!==S.book||EX.les!==id||!$('#cS'))return;const k=EX.lesKey(o);if(k===EX.lesK)return;EX.lesK=k;
    $('#cS').innerHTML=EX.lesStatic(o)+(o.goto&&c.by[o.goto]?`<div class="acts"><button class="btn pri" data-x="les" data-id="${o.goto}">${zI('Do the homework on this page','在线做这份作业','Faire les devoirs en ligne')} → <span lang="fr">${esc(c.by[o.goto].t)}</span></button></div>`:'');EX.links($('#cS'));EX.jump();
    if(!S.desk&&window.KP)KP.resume($('#cVid'),t=>zI(`Goes on at ${t}, where you stopped.`,'',`Reprend à ${t}, là où tu t’es arrêté.`),zI('From the beginning','','Depuis le début'));
    EX.applyRate($('#cVid'));
  }).catch(e=>{if(EX.les===id&&$('#cS')&&!EX.lesK)$('#cS').innerHTML=`<div class="msg err">${esc(e.message)}</div>`})};

EX.vrate=()=>{try{const r=+localStorage.getItem('ex.vrate');return [0.75,1,1.25,1.5].includes(r)?r:1}catch(e){return 1}};
EX.applyRate=v=>{if(v)try{v.playbackRate=EX.vrate()}catch(e){}};
EX.vbar=()=>{const r=EX.vrate();return `<div class="cvbar" role="group" aria-label="${zP('Video controls','视频控制','Contrôles vidéo').replace('\n',' ')}"><button type="button" data-x="vback" aria-label="${zP('Back 5 seconds','后退 5 秒','Reculer de 5 secondes').replace('\n',' ')}">↺ −5s</button><span class="cvsp">${[0.75,1,1.25,1.5].map(x=>`<button type="button" data-x="vrate" data-r="${x}" aria-pressed="${r===x}">${x}×</button>`).join('')}</span></div>`};
EX.chaps=L=>L&&L.length?`<details class="part cchaps"><summary>${zI('Chapters','本课时间轴','Chapitres')} <span>${L.length}</span></summary><div class="cchapl">${L.map(c=>`<button type="button" class="xv" data-x="vseek" data-t="${c.t}">▶ <em>${fmt(Math.floor(c.t))}</em> <span>${esc(c.title)}</span></button>`).join('')}</div></details>`:'';

/* the parts of a long lesson, always in reach: Video, Lesson, Audio, Files, Pages, Exercises (only the parts this lesson has; none for a short one) */
EX.jump=()=>{const j=$('#cJ');if(!j)return;if(S.desk){j.innerHTML='';return}const P=[],l=EX.L(),e=l.ex||[];
  if($('#cS #cVid'))P.push(['#cVid',zI('Video','视频','Vidéo')]);if($('#cS .chtml'))P.push(['#cS .chtml',zI('Lesson','讲解','Leçon')]);
  $$('#cS h3.chd').forEach((h,i)=>{h.id='cjs'+i;const w=h.firstElementChild&&h.firstElementChild.matches('.bi,[lang]')?h.firstElementChild.outerHTML:esc(h.firstChild.textContent);P.push(['#cjs'+i,w])});
  if(e.length)P.push(['#cE',zI('Exercises','练习','Exercices')+` <em>${e.filter(x=>(EX.recs[x[0]]||{}).state==='closed').length}/${e.length}</em>`]);
  const h=P.length>1?P.map(p=>`<button data-x="jump" data-to="${p[0]}">${p[1]}</button>`).join(''):'';if(j.dataset.h!==h){j.innerHTML=h;j.dataset.h=h}};
/* a bare web address in the text of a lesson: the name of the site is enough to read, the link itself stays the same */
EX.links=el=>{if(el)el.querySelectorAll('.chtml a').forEach(a=>{const m=/^https?:\/\/(?:www\.)?([^/]+)\/\S+$/.exec(a.textContent.trim());if(m){a.title=a.textContent.trim();a.textContent=m[1]+' ↗'}})};

/* ---- events ---- */
EX.vseek=(v,t)=>{let done=false;const go=()=>{if(done)return;done=true;try{v.currentTime=t}catch(e){}v.play().catch(()=>{})};if(v.readyState>=1)go();else{v.addEventListener('loadedmetadata',go,{once:true});v.addEventListener('canplay',go,{once:true});v.load()}v.scrollIntoView({block:'nearest'})};
document.addEventListener('click',e=>{const b=e.target.closest&&e.target.closest('[data-x]');if(!b||b.disabled)return;const a=b.dataset.x;
  if(a==='les')EX.goLes(b.dataset.id);else if(a==='nav')EX.drawer(!document.body.classList.contains('cnav'));
  else if(a==='sec'){const i=+b.dataset.v;EX.secs.has(i)?EX.secs.delete(i):EX.secs.add(i);EX.nav()}
  else if(a==='lesdone')EX.doneLes();
  else if(a==='jump'){const t=document.querySelector(b.dataset.to);if(t)t.scrollIntoView({block:'start',behavior:matchMedia('(prefers-reduced-motion:reduce)').matches?'auto':'smooth'})}
  else if(a==='vseek'){const v=$('#cVid');if(v)EX.vseek(v,+b.dataset.t)}
  else if(a==='vback'){const w=b.closest('.cvid,#exV'),v=w&&w.querySelector('video');if(v){v.currentTime=Math.max(0,(v.currentTime||0)-5)}}
  else if(a==='vrate'){const r=+b.dataset.r||1;try{localStorage.setItem('ex.vrate',String(r))}catch(x){}document.querySelectorAll('video').forEach(v=>{try{v.playbackRate=r}catch(x){}});document.querySelectorAll('[data-x=vrate]').forEach(x=>x.setAttribute('aria-pressed',String(+x.dataset.r===r)))}
  else if(a==='yt'){const at=b.closest('p,li,h4,div'),n=at.querySelector(':scope>.cyt');if(n&&n.dataset.m===b.dataset.m+b.dataset.t){n.remove();return}if(n)n.remove();const d=document.createElement('div');d.className='cyt cvid';d.dataset.m=b.dataset.m+b.dataset.t;d.innerHTML=`<video controls playsinline preload="metadata" src="${EX.murl(b.dataset.m)}"></video>`;at.appendChild(d);EX.vseek(d.firstChild,+b.dataset.t)}
  else if(a==='page'){const w=b.dataset.w,g=EX.C().pg[w];EX.zoomPages(w,+b.dataset.p,g)}});
document.addEventListener('toggle',async e=>{const d=e.target;if(!d.matches||!d.matches('details[data-tr]')||!d.open||d.dataset.ok)return;d.dataset.ok=1;const r=await fetch(EX.murl(d.dataset.tr),{credentials:'same-origin'});d.lastElementChild.innerHTML=r.ok?await r.text():`<p class="inst">${zI('This text cannot be opened.','打不开这段原文。','Impossible d’ouvrir ce texte.')}</p>`;if(!r.ok)delete d.dataset.ok},true);
document.addEventListener('input',e=>{if(e.target.id==='cQ'){EX.find_=e.target.value;EX.nav()}});
/* only one thing plays at a time on a lesson page */
document.addEventListener('play',e=>{if(e.target.closest&&e.target.closest('#cP'))$$('#cP video,#cP audio').forEach(v=>{if(v!==e.target)v.pause()})},true);
EX.zoomPages=(w,p,g)=>{const z=document.createElement('div');z.id='exZ';document.body.appendChild(z);const go=n=>{if(n<g.min||n>g.max)return;p=n;z.innerHTML=`<img data-x="big" src="${EX.img(w,p)}" alt=""><div class="znav"><button data-z="-1"${p<=g.min?' disabled':''} aria-label="Previous page">‹</button><b>${esc(g.t)}${p}</b><button data-z="1"${p>=g.max?' disabled':''} aria-label="Next page">›</button></div><button class="xclose" data-x="unzoom" aria-label="Close">✕</button>`;z.scrollTop=0};go(p);
  z.addEventListener('click',e=>{const b=e.target.closest('[data-z]');if(b)go(p+ +b.dataset.z);else if(e.target===z)z.remove()});EX.zkey=k=>go(p+k)};
document.addEventListener('keydown',e=>{if($('#exZ .znav [data-z]')&&(e.key==='ArrowLeft'||e.key==='ArrowRight'))EX.zkey(e.key==='ArrowLeft'?-1:1);if(e.key==='Escape'&&document.body.classList.contains('cnav'))EX.drawer(false)});
