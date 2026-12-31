// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* Computer-based exam, one or more books. Marking rules follow the book's key; the first marking is the score. */
const NAS=!!window.NAS_MODE;
const BOOKS={};let CATALOG=[],CAT={subjects:[]},LIBX=[];if(!NAS&&window.BOOK){BOOKS.p1=window.BOOK;CATALOG=[{id:'p1',title:'Proficiency 1',tests:[1,2,3,4]}]}
/* Attempts saved before there was more than one book have no book field. They belong to Proficiency 1. */
const bookOf=a=>a.book||'p1';
const T=t=>(BOOKS[S.book]||[]).find(b=>b.id===t);
const instOf=(t,k)=>(t&&t.inst&&t.inst[k])||INST[k];
/* A test may carry its own "meta" (papers, parts, lparts, rLabel, rMin), so one book can mix full tests and single-part sets. */
const bookMeta=()=>{if(S.book==='review')return rvMeta();const m=CATALOG.find(b=>b.id===S.book)||{id:S.book,title:S.book,tests:[1,2,3,4]};const x=T(S.test);return x&&x.meta?Object.assign({},m,x.meta):m};
const base=()=>NAS?`books/${S.book}/`:'';
const papers=()=>bookMeta().papers||['R','L','W','S'];
const has=p=>papers().includes(p);
const showRow=r=>has(r.k==='U'?'R':r.k);
/* Course exercises (format ex1) have their own pages: js/2x-ex-*.js. */
const isEx=()=>typeof EX!=='undefined'&&EX.on();
function clampView(){if(isEx())return;if(S.view!=='X'&&S.view!=='V'&&!has(S.view))S.view=papers()[0];if(!rparts().includes(S.part.R))S.part.R=rparts()[0];if(!lparts().includes(S.part.L))S.part.L=lparts()[0]}
const PARTS={R1:{paper:'R',a:1,b:8,type:'mcq',max:1,name:'Part 1',kind:'Multiple-choice cloze',kk:'r1'},R2:{paper:'R',a:9,b:16,type:'word',max:1,name:'Part 2',kind:'Open cloze',kk:'r2'},R3:{paper:'R',a:17,b:24,type:'word',max:1,name:'Part 3',kind:'Word formation',kk:'r3'},R4:{paper:'R',a:25,b:30,type:'trans',max:2,name:'Part 4',kind:'Key word transformation',kk:'r4'},R5:{paper:'R',a:31,b:36,type:'mcq',max:2,name:'Part 5',kind:'Multiple choice',kk:'r5'},R6:{paper:'R',a:37,b:43,type:'letter',max:2,name:'Part 6',kind:'Gapped text',kk:'r6'},R7:{paper:'R',a:44,b:53,type:'letter',max:1,name:'Part 7',kind:'Multiple matching',kk:'r7'},
 L1:{paper:'L',a:1,b:6,type:'mcq',max:1,name:'Part 1',kind:'Three extracts',kk:'l1'},L2:{paper:'L',a:7,b:15,type:'word',max:1,name:'Part 2',kind:'Sentence completion',kk:'l2'},L3:{paper:'L',a:16,b:20,type:'mcq',max:1,name:'Part 3',kind:'Multiple choice',kk:'l3'},L4:{paper:'L',a:21,b:30,type:'letter',max:1,name:'Part 4',kind:'Multiple matching',kk:'l4'}};
const RP=['R1','R2','R3','R4','R5','R6','R7'],LP=['L1','L2','L3','L4'];
/* A book may hold only some Reading parts: meta "parts" lists them, "rLabel" names the paper, "rMin" sets its timer. */
const rparts=()=>bookMeta().parts||RP;
const hasPart=p=>has('R')&&rparts().includes(p);
const lparts=()=>bookMeta().lparts||(BOOKS[S.book]&&BOOKS[S.book].lparts)||LP;
const hasL=n=>has('L')&&lparts().includes('L'+n);
const paperName=p=>p==='R'&&bookMeta().parts?(bookMeta().rLabel||'Reading'):PAPER[p];
const limitOf=v=>v==='R'&&bookMeta().rMin?bookMeta().rMin*60:LIMIT[v];
const PAPER={R:'Reading and Use of English',L:'Listening',W:'Writing',S:'Speaking'};
const LIMIT={R:90*60,W:90*60,L:40*60};
const STORE='cpe-p1-exam-v1';
/* Parent pages show English, Chinese, or both (the default). Children's exam pages and exported PDFs stay in English. */
const LANGS=[['both','中英'],['en','EN'],['zh','中文']];
const lang=()=>S.desk&&NAS?(S.lang||'both'):'en';
/* a child on the pages of a French course: French above, English small below, or only one of them (D-061); kept in this browser. fr = the French text, where there is one */
const TONGUES=[['both','FR + EN'],['fr','FR'],['en','EN']];
const tongue=()=>{let v='';try{v=localStorage.getItem('ex.lang')||''}catch(e){}return TONGUES.some(t=>t[0]===v)?v:'both'};
const inFr=fr=>fr!==undefined&&!S.desk&&NAS&&!S.lib&&typeof EX!=='undefined'&&EX.on();
const zF=(en,fr,cls)=>{const T=tongue();return T==='en'||(T==='both'&&en===fr)?en:T==='fr'?`<span lang="fr">${fr}</span>`:`<span class="${cls}"><span class="en" lang="fr">${fr}</span><span class="cn" lang="en">${en}</span></span>`};
const zI=(en,zh,fr)=>{if(inFr(fr))return zF(en,fr,'bi');const L=lang();return L==='en'?en:L==='zh'?zh:`<span class="bi"><span class="en">${en}</span><span class="cn">${zh}</span></span>`};
const zB=(en,zh,fr)=>{if(inFr(fr))return zF(en,fr,'bb');const L=lang();return L==='en'?en:L==='zh'?zh:`<span class="bb"><span class="en">${en}</span><span class="cn">${zh}</span></span>`};
/* plain text (messages, alerts): two lines; containers use white-space:pre-line */
const zP=(en,zh,fr)=>{if(inFr(fr)){const T=tongue();return T==='en'||en===fr?en:T==='fr'?fr:`${fr} / ${en}`}const L=lang();return L==='en'?en:L==='zh'?zh:`${en}\n${zh}`};
const ZW={'Reading and Use of English':'阅读与语用','Reading':'阅读','Use of English':'语用','Listening':'听力','Writing':'写作','Speaking':'口语','Multiple-choice cloze':'多项选择完形填空','Open cloze':'开放式完形填空','Word formation':'构词填空','Key word transformation':'关键词句型转换','Multiple choice':'多项选择','Gapped text':'段落填空','Multiple matching':'多项匹配','Three extracts':'三段短文','Sentence completion':'句子填空','Grade A':'A 级','Grade B':'B 级','Grade C':'C 级','Level C1':'C1 级别','below C1':'低于 C1 级别','Answer explanations':'答案解析','Official writing briefing':'官方写作说明'};
const zw=w=>ZW[w]?zI(w,ZW[w]):w,zwp=w=>ZW[w]?zP(w,ZW[w]):w;
const zPaper=p=>zw(paperName(p));
const zhPart=d=>'第 '+d.name.replace(/\D/g,'')+' 部分';
/* a part's heading: paper · part · task type, one line per language */
const zSum=(p,d)=>zI(`${paperName(p)} · ${d.name} · ${d.kind}`,`${ZW[paperName(p)]||paperName(p)} · ${zhPart(d)} · ${ZW[d.kind]||d.kind}`);
const zRow=d=>zI(`${d.name} · ${d.kind}`,`${zhPart(d)} · ${ZW[d.kind]||d.kind}`);
const S={me:null,people:[],kids:[],kid:null,loginWho:null,desk:false,gate:null,gateErr:'',pinRec:null,ready:null,book:'p1',test:1,view:'R',part:{R:'R1',L:'L1',W:'1',S:'0'},attempts:{},current:{},rd:20,active:{},msg:'',msgErr:false,showTr:false,db:null,uid:null,downloads:null,run:null,xtab:'now',viewAtt:null,cmp:{},lang:'both',revs:[],revUp:null,revMsg:null};
const dirty=new Set();let saveTimer=null;
const esc=s=>String(s==null?'':s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const $=q=>document.querySelector(q),$$=q=>[...document.querySelectorAll(q)];
const newId=()=>S.book+'-'+Date.now().toString(36)+Math.random().toString(36).slice(2,6);
function blank(t){return {id:newId(),book:S.book,test:t,createdAt:new Date().toISOString(),updatedAt:new Date().toISOString(),draft:{R:{},L:{}},rounds:{R:[],L:[]},revealed:{R:false,L:false},overrides:{},w:{p1:'',p2:'',q:'2'},marks:{w:null,s:null},timer:{R:0,L:0,W:0}}}
/* The working attempt is always the newest one. Older attempts are read only and live under Results > History. */
function isEmpty(a){return !a.rounds.R.length&&!a.rounds.L.length&&!Object.values(a.draft.R).some(norm)&&!Object.values(a.draft.L).some(norm)&&!a.w.p1&&!a.w.p2&&a.marks.w==null&&a.marks.s==null}
function isBlank(a){return !a.explicit&&!a.deleted&&isEmpty(a)}
const live=t=>Object.values(S.attempts).filter(a=>a.test===t&&bookOf(a)===S.book&&!a.deleted);
const history=t=>live(t).filter(a=>!isEmpty(a)).sort((x,y)=>String(x.createdAt).localeCompare(String(y.createdAt)));
function att(){const L=live(S.test),real=L.filter(a=>!isBlank(a)).sort((x,y)=>String(y.createdAt).localeCompare(String(x.createdAt)));if(real[0])return real[0];let b=L.find(isBlank);if(!b){b=blank(S.test);S.attempts[b.id]=b}return b}
function saveLocal(){if(NAS){try{localStorage.setItem(STORE+'-prefs',JSON.stringify({book:S.book,test:S.test,view:S.view,part:S.part,rd:S.rd}))}catch(e){}return}try{localStorage.setItem(STORE,JSON.stringify({attempts:Object.fromEntries(Object.entries(S.attempts).filter(([,a])=>!isBlank(a))),test:S.test,view:S.view,part:S.part,rd:S.rd}))}catch(e){}}
function loadLocal(){if(NAS){try{const j=JSON.parse(localStorage.getItem(STORE+'-prefs')||'null');if(j){if(j.book)S.book=j.book;if(j.test)S.test=j.test;if(j.view&&j.view!=='X')S.view=j.view;Object.assign(S.part,j.part||{});if(j.rd)S.rd=j.rd}}catch(e){}return}try{const j=JSON.parse(localStorage.getItem(STORE)||'null');if(j){Object.assign(S.attempts,j.attempts||{});if(j.test)S.test=j.test;if(j.view&&j.view!=='X')S.view=j.view;Object.assign(S.part,j.part||{});if(j.rd)S.rd=j.rd}}catch(e){}}
function touch(a){a=a||att();a.updatedAt=new Date().toISOString();dirty.add(a.id);clearTimeout(saveTimer);saveTimer=setTimeout(flush,900)}
async function flush(){saveLocal();if(NAS)return nasFlush();if(!S.db||!S.uid)return;const ids=[...dirty];dirty.clear();for(const id of ids){const a=S.attempts[id];if(!a||isBlank(a))continue;try{await S.db.collection('data/users/'+S.uid).doc(id).set(JSON.parse(JSON.stringify(a)));S.syncErr=''}catch(e){dirty.add(id);S.syncErr=(e&&(e.code||e.message))||'error'}}}
const sig=a=>[a.id,a.rounds.R.length,a.rounds.L.length,a.revealed.R,a.revealed.L,Object.keys(a.overrides||{}).length].join('|');
function mergeDocs(docs){const before=sig(att());docs.forEach(d=>{const v=d.data();if(!v)return;if(d.id==='desk-pin'){S.pinRec=v;return}if(v.id&&v.rounds&&(!S.attempts[v.id]||String(v.updatedAt)>String(S.attempts[v.id].updatedAt)))S.attempts[v.id]=v});if(sig(att())!==before&&!S.gate){render.keep=true;render()}}
