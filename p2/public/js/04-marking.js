// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* ---------- marking ---------- */
function norm(s){return String(s||'').toLowerCase().replace(/[‘’ʼ]/g,"'").replace(/[–—]/g,'-').replace(/[.,;:!?"“”]/g,' ').replace(/\s+/g,' ').trim()}
function tv(tok){if(/^\(.*\)$/.test(tok)&&!/\)[^)]/.test(tok))return ['',...tok.slice(1,-1).split('/')];const o=[];for(const a of tok.split('/')){const m=a.match(/^(.*)\(([^)]*)\)(.*)$/);if(m)o.push(m[1]+m[3],m[1]+m[2]+m[3]);else o.push(a)}return o}
function expand(str){let acc=[''];for(const tok of str.trim().split(/\s+/)){const vs=tv(tok),nx=[];for(const a of acc)for(const v of vs)nx.push(v?(a?a+' '+v:v):a);acc=nx}return [...new Set(acc.map(norm))]}
function expandKey(k){const s=new Set();for(const a of String(k).split(' / '))for(const e of expand(a))s.add(e);return [...s]}
function lev(a,b){const m=a.length,n=b.length;if(Math.abs(m-n)>2)return 9;let p=Array.from({length:n+1},(_,i)=>i);for(let i=1;i<=m;i++){const c=[i];for(let j=1;j<=n;j++)c[j]=Math.min(p[j]+1,c[j-1]+1,p[j-1]+(a[i-1]===b[j-1]?0:1));p=c}return p[n]}
function wcount(s){let n=0;for(const w of norm(s).split(' ').filter(Boolean))n+=/n't$|'(d|ll|re|ve|m)$/.test(w)?2:1;return n}
const wd=n=>n+(n===1?' word':' words');
function words(s){return String(s||'').trim().split(/\s+/).filter(Boolean).length}
/* Part 4: the key divides each answer into two blocks worth one mark each. blocks.split tells the page where the candidate's answer divides, without using the key's wording on screen. */
function markTrans(key,ans){const S1=norm(ans),r={m:0,max:2,note:'',blocks:null};if(!S1)return r;const toks=S1.split(' '),wc=wcount(ans);
  if(wc<3||wc>8)r.note='Word count '+wc+': the answer must be 3–8 words, and contractions count as two.';
  const len=x=>x?x.split(' ').length:0;let best=null;
  for(const alt of key){const [a,b]=alt.split('|'),As=expand(a),Bs=expand(b);
    for(const x of As)for(const y of Bs)if(S1===x+' '+y){r.m=2;r.blocks={aok:true,bok:true,split:len(x),n:toks.length};return r}
    const ha=As.filter(x=>S1===x||S1.startsWith(x+' ')).sort((u,v)=>len(v)-len(u))[0]||'';
    let hb=Bs.filter(y=>S1===y||S1.endsWith(' '+y)).sort((u,v)=>len(v)-len(u))[0]||'';
    if(ha&&hb&&len(ha)+len(hb)>toks.length)hb='';
    const score=(ha?1:0)+(hb?1:0);if(!best||score>best.score)best={score,ha,hb}}
  const {ha,hb}=best;
  if(ha){r.m=1;r.blocks={aok:true,bok:false,split:len(ha),n:toks.length}}
  else if(hb){r.m=1;r.blocks={aok:false,bok:true,split:toks.length-len(hb),n:toks.length}}
  else r.blocks={aok:false,bok:false,split:null,n:toks.length};
  return r}
/* The candidate's own words, cut at the block boundary. */
function blockParts(res,ans){const b=res.blocks;if(!b||b.split==null)return null;const raw=String(ans||'').trim().split(/\s+/).filter(Boolean),t=raw.length===b.n?raw:norm(ans).split(' ');return {one:t.slice(0,b.split).join(' '),two:t.slice(b.split).join(' '),aok:b.aok,bok:b.bok}}
const partOf=id=>{const n=+id.slice(1);return (id[0]==='R'?RP:LP).find(p=>n>=PARTS[p].a&&n<=PARTS[p].b)};
const idsOf=p=>{const d=PARTS[p],o=[];for(let n=d.a;n<=d.b;n++)o.push(d.paper+n);return o};
const allIds=p=>(p==='R'?rparts():lparts()).flatMap(idsOf);
function keyOf(t,id){const k=T(t).key;if(!k)return '';const d=PARTS[partOf(id)];return k[d.kk][+id.slice(1)-d.a]}
/* The exam page has no key. It reads the marks the marking desk saved with each round. */
function resAt(a,id,ix){const R=a.rounds[id[0]],r=R[ix<0?R.length-1:ix];if(S.desk&&T(a.test).key)return mark(a,id,r.answers[id]||'');return (r.res&&r.res[id])||{m:0,max:PARTS[partOf(id)].max,note:''}}
function persistRes(a,p){for(const r of a.rounds[p]){r.res={};for(const id of allIds(p))r.res[id]=mark(a,id,r.answers[id]||'')}}
function mark(a,id,ans){const p=partOf(id),d=PARTS[p],key=keyOf(a.test,id),ov=a.overrides[id+'|'+norm(ans)];let r;
  if(d.type==='trans')r=markTrans(key,ans);
  else if(d.type==='word'){const n=norm(ans),L=expandKey(key);r={m:n&&L.includes(n)?1:0,max:1,note:''};if(n&&!r.m&&L.some(k=>lev(k,n)<=2))r.note='Close to the key, but exact spelling is required.'}
  else r={m:String(ans||'').trim().toUpperCase()===key?d.max:0,max:d.max,note:''};
  if(ov!=null){r=Object.assign({},r,{m:Math.max(ov,r.m),accepted:true})}
  return r}
function showKey(t,id){const k=keyOf(t,id),d=PARTS[partOf(id)];if(d.type==='trans')return k.join('  /  ');return String(k)}
function marked(a,p){return a.rounds[p].length>0}
function lastAns(a,id){const R=a.rounds[id[0]];return R.length?(R[R.length-1].answers[id]||''):''}
function curMark(a,id){return marked(a,id[0])?resAt(a,id,-1):null}
function editable(a,id){const p=id[0];if(a.revealed[p])return false;const R=a.rounds[p];if(!R.length)return true;if(R.length>=2)return false;const r=resAt(a,id,0);return r.m<r.max}
function valueOf(a,id){const p=id[0];if(id in a.draft[p])return a.draft[p][id];const R=a.rounds[p];if(!R.length)return '';if(editable(a,id))return partOf(id)==='R4'?(R[0].answers[id]||''):'';return lastAns(a,id)}
/* First marking and, when it has happened, second marking of a wrong item. */
function stages(a,id){const R=a.rounds[id[0]];if(!R.length)return null;const f=R[0].answers[id]||'',fr=resAt(a,id,0);let s=null;if(R.length>1&&fr.m<fr.max){const v=R[R.length-1].answers[id]||'';s={ans:v,res:resAt(a,id,-1),same:norm(v)===norm(f)}}return {f:{ans:f,res:fr},s}}
function historyOf(a,id){const st=stages(a,id);if(!st)return [];const o=[{round:1,ans:st.f.ans,res:st.f.res}];if(st.s&&!st.s.same)o.push({round:2,ans:st.s.ans,res:st.s.res});return o}
function firstScore(a,pids){let g=0,m=0;for(const p of pids)for(const id of idsOf(p)){const R=a.rounds[id[0]];const v=R.length?(R[0].answers[id]||''):(a.draft[id[0]][id]||'');const r=mark(a,id,v);g+=r.m;m+=r.max}return {g,m}}
function fixedScore(a,pids){let g=0;for(const p of pids)for(const id of idsOf(p)){const r=curMark(a,id);g+=r?r.m:0}return g}
const SCALE={R:[[44,230],[36,220],[28,200],[22,180],[14,162]],U:[[28,230],[22,220],[17,200],[13,180],[9,162]],W:[[40,230],[34,220],[24,200],[16,180],[10,162]],L:[[30,230],[24,220],[18,200],[14,180],[10,162]],S:[[75,230],[66,220],[45,200],[30,180],[17,162]]};
function scale(k,raw){if(raw==null||raw==='')return null;const A=SCALE[k];if(raw>=A[0][0])return 230;for(let i=0;i<A.length-1;i++){const [x1,y1]=A[i],[x0,y0]=A[i+1];if(raw<=x1&&raw>=x0)return Math.round(y0+(raw-x0)*(y1-y0)/(x1-x0))}return null}
function grade(s){return s>=220?'Grade A':s>=213?'Grade B':s>=200?'Grade C':s>=180?'Level C1':'below C1'}
function summary(a){if(S.book==='review')return rvSummary(a);const P=bookMeta().parts;if(P){const ok=marked(a,'R'),two2=a.rounds.R.length>=2,fs=firstScore(a,P),mx=P.reduce((s,p)=>s+(PARTS[p].b-PARTS[p].a+1)*PARTS[p].max,0);return {rows:[{k:bookMeta().rLabel==='Use of English'?'U':'R',label:paperName('R'),raw:ok?fs.g:null,max:mx,fix:two2?fixedScore(a,P):null,sc:null,noScale:true}],overall:null,partOnly:true}}
  const Z0={g:0},rd=has('R')?firstScore(a,['R1','R5','R6','R7']):Z0,ue=has('R')?firstScore(a,['R2','R3','R4']):Z0,li=has('L')?firstScore(a,lparts()):Z0,lpart=lparts().length<LP.length;
  const hasR=marked(a,'R'),hasL=marked(a,'L'),two=p=>a.rounds[p].length>=2;
  const rows=[{k:'R',label:'Reading',raw:hasR?rd.g:null,max:44,fix:two('R')?fixedScore(a,['R1','R5','R6','R7']):null},{k:'U',label:'Use of English',raw:hasR?ue.g:null,max:28,fix:two('R')?fixedScore(a,['R2','R3','R4']):null},{k:'L',label:'Listening',raw:hasL?li.g:null,max:lparts().reduce((s,p)=>s+(PARTS[p].b-PARTS[p].a+1)*PARTS[p].max,0),fix:two('L')?fixedScore(a,lparts()):null,noScale:lpart},{k:'W',label:'Writing',raw:a.marks.w,max:40},{k:'S',label:'Speaking',raw:a.marks.s,max:75}];
  rows.forEach(r=>r.sc=r.noScale?null:scale(r.k,r.raw));const all=rows.every(r=>r.sc!=null);return {rows,overall:all?Math.round(rows.reduce((s,r)=>s+r.sc,0)/5):null}}
