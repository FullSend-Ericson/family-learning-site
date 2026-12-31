// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* Course exercises: the nine widgets. An item picks its widget from its own fields, not from the exercise type. */
/* ---- state of one answer slot ---- */
EX.rounds=()=>EX.rec(EX.cur).rounds||[];
EX.slot=n=>{const R=EX.rounds(),k=String(n),a=R[0]&&R[0].res[k],b=R[1]&&R[1].res[k];return {a,b,last:b||a,ansA:R[0]?R[0].answers[k]||'':'',ansB:R[1]?R[1].answers[k]||'':''}};
EX.right=r=>!!r&&r.m>=r.max;
EX.fixed=n=>{const x=EX.isPart(EX.cur)&&EX.ex(EX.cur);return x&&x.fixed&&String(n) in x.fixed?x.fixed[n]:null};       /* practice set: not asked again, filled in */
EX.can=n=>{if(EX.fixed(n)!==null)return false;const r=EX.rec(EX.cur);if(S.desk||r.state==='closed'||r.ready||EX.pend(EX.cur))return false;const s=EX.slot(n);return !s.a||!EX.right(s.last)};
EX.canText=()=>!S.desk&&EX.rec(EX.cur).state!=='closed'&&!EX.rec(EX.cur).ready&&!EX.pend(EX.cur);
EX.val=n=>{const k=String(n),fx=EX.fixed(n);if(fx!==null)return fx;if(k in EX.d)return EX.d[k];const R=EX.rounds();return R.length?R[R.length-1].answers[k]||'':''};
EX.ans=()=>EX.rec(EX.cur).ans||null;
EX.closed=()=>EX.rec(EX.cur).state==='closed';
EX.cls=n=>{const s=EX.slot(n);if(!s.a)return '';return EX.right(s.a)?'ok':EX.right(s.b)?'fixed':EX.closed()?'no':'fixing'};
/* marks, hint, key, tense and the parent's button, after an answer */
EX.after=(n,show)=>{const s=EX.slot(n),A=EX.ans();let h='';show=show||(x=>esc(EX.tapTx(x)));
  if(s.a){h+=s.a.m>0&&!EX.right(s.a)?`<b class="m1">${s.a.m}/${s.a.max}</b>`:m1(EX.right(s.a));if(s.b&&!EX.right(s.a))h+=m2(EX.right(s.b));
    if(!EX.closed()&&!EX.right(s.last)&&s.last.note)h+=`<em class="xnote">${s.last.note==='accent'?zI('only the accents are wrong','只差重音符号','seuls les accents sont faux'):zI('very close: check the spelling','很接近，检查拼写','presque juste : vérifie l’orthographe')}</em>`;
    if(s.b&&!EX.right(s.a)&&s.ansA!==s.ansB)h+=`<s class="xold">${show(s.ansA)||'—'}</s>`}
  const key=A&&A.key[n-1];if(key&&(S.desk||EX.closed())&&!(s.a&&EX.right(s.last)))h+=`<span class="k">${key.map(k=>k===''?zI('no ending','不加词尾','pas de terminaison'):show(k)).join(' / ')}</span>`;
  if(A&&key&&(S.desk||EX.closed())){const t=EX.gapTag(n);if(t)h+=`<i class="xtense">${t}</i>`}
  if(S.desk&&s.a){const ov=EX.rec(EX.cur).ov||{},mine=Object.keys(ov).some(k=>k.split('|')[0]===String(n));if(!EX.right(s.last))h+=`<button class="xmini" data-x="accept" data-n="${n}">${zI('Accept','算对')}</button>`;else if(mine)h+=`<button class="xmini" data-x="unaccept" data-n="${n}">${zI('Undo accept','取消算对')}</button>`}
  return h?`<span class="xafter">${h}</span>`:''};
EX.gapTag=n=>{const x=EX.ex(EX.cur),A=EX.ans();for(const it of x.items){const i=it.slots?it.slots.indexOf(n):-1;if(i<0)continue;const g=((A.info.items||{})[String(it.n)]||{}).gapTags;return g&&g[i]&&g[i].length?g[i].map(t=>EX.tagName(t)).join(' / '):''}return ''};
EX.tagName=t=>{const x=EX.tag(t);return S.desk?EX.sameName(x)?esc(x.zh):`${esc(x.zh)} <span lang="fr">${esc(x.fr)}</span>`:esc(x.fr)};
/* ---- text ---- */
EX.fmt=(s,fn)=>esc(s).replace(/\*\*(.+?)\*\*/g,'<b>$1</b>').replace(/==(?=\S)([^=\n]*[^=\s])==/g,'<u>$1</u>').replace(/\^\^(\S+?)\^\^/g,'<sup>$1</sup>').replace(/%%(\S.*?)%%/g,'<s>$1</s>').replace(/\{\{(\d+)\}\}/g,(m,n)=>fn?fn(+n):'……').replace(/\n/g,'<br>');
/* 1 text gap. A gap that is a whole line is as wide as the page; the others grow with what is written (never with the answer) */
EX.grow=v=>v.length>14?`width:${Math.min(90,v.length+3)}ch`:'';
EX.wGap=(n,o)=>{o=o||{};const v=EX.val(n),size=o.tiny?'tiny':o.line?'line':o.wide?'wide':'';return `<span class="ingap xgap${o.line?' xline':''} ${EX.cls(n)}"><input data-xk="${n}" id="xs-${n}" class="${EX.cls(n)} ${size}"${size===''||size==='wide'?` style="${EX.grow(v)}"`:''} value="${esc(v)}"${EX.can(n)?'':' disabled'} autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" lang="fr" aria-label="Answer ${n}">${o.tiny&&EX.can(n)?`<button class="xmini" data-x="noend" data-n="${n}" aria-label="No ending">—</button>`:''}${EX.after(n)}</span>`};
/* 2 choice inside a text */
EX.wPick=(n,opts)=>{const L=Object.keys(opts),v=EX.val(n);return `<span class="xpick ${EX.cls(n)}">${L.map(k=>`<button data-x="pick" data-n="${n}" data-v="${k}" aria-pressed="${v===k}"${EX.can(n)?'':' disabled'}>${esc(opts[k])}</button>`).join('')}${EX.after(n,k=>esc(opts[k]||k))}</span>`};
/* 3 options, one or several */
EX.wOpts=(n,opts,pick,row)=>{const v=EX.val(n);return `<div class="xopts${row?' row':''} ${EX.cls(n)}">${pick>1?`<p class="inst">${zI(`Choose ${pick}.`,`选 ${pick} 个。`,`Choisis-en ${pick}.`)}</p>`:''}${Object.keys(opts).map(k=>`<button class="opt" data-x="pick" data-n="${n}" data-v="${k}" data-max="${pick||1}" aria-pressed="${v.includes(k)}"${EX.can(n)?'':' disabled'}><span class="loz">${k}</span><span>${EX.fmt(opts[k])}</span></button>`).join('')}${EX.after(n,k=>esc(k))}</div>`};
/* 4 letters or numbers */
EX.wLet=(n,keys,pick)=>{const v=EX.val(n);return `<div class="pickrow ${EX.cls(n)}">${keys.map(k=>`<button data-x="pick" data-n="${n}" data-v="${k}" data-max="${pick||1}" aria-pressed="${pick>1?v.includes(k):v===k}"${EX.can(n)?'':' disabled'} aria-label="${n} ${k}"><span class="loz">${k}</span></button>`).join('')}${EX.after(n)}</div>`};
/* 5 words marked in a text: "#3 du #9 la" = words 3 and 9; the server counts the places (exways.go) */
EX.tapTx=v=>/^#\d+ /.test(v)?v.split(/ ?#\d+ /).filter(Boolean).join(' · '):v;
EX.taps=v=>new Set([...String(v||'').matchAll(/(?:^| )#(\d+) /g)].map(m=>+m[1]));
EX.tapVal=(on,w)=>[...on].sort((a,b)=>a-b).map(i=>`#${i} ${w[i].trim().replace(/^[«"(]\s*|[.,;:!?»")…]+$/g,'').trim()||'·'}`).join(' ');
EX.wTap=(n,it)=>{const self=it.mark!=='auto',on=EX.taps(self?EX.d[n]:EX.val(n)),can=self?EX.canText():EX.can(n);return `<div class="xtap ${self?'':EX.cls(n)}"><p class="inst">${zI('Tap the words in the text. Tap again to take a mark away.','点课文里的词画线，再点一次取消。','Appuie sur les mots du texte pour les souligner. Appuie encore une fois pour effacer.')}</p><p class="xt" lang="fr">${it.tap.map((w,i)=>{const br=w.endsWith('\n');return `<button data-x="tap" data-n="${n}" data-i="${i}" aria-pressed="${on.has(i)}"${can?'':' disabled'}>${esc(w.trimEnd())}</button>${br?'<br>':/\s$/.test(w)?' ':''}`}).join('')}</p>${self?'':EX.after(n)}</div>`};
/* 6 put in order: the slot holds the place of the sentence */
EX.ranks=x=>{const n=x.items.length,used={},r={};x.items.forEach(it=>{const v=+EX.val(it.slots[0]);if(v>=1&&v<=n&&!used[v]){used[v]=1;r[it.slots[0]]=v}});let f=1;x.items.forEach(it=>{if(!r[it.slots[0]]){while(used[f])f++;used[f]=1;r[it.slots[0]]=f}});return r};
EX.wOrder=x=>{const r=EX.ranks(x),L=[...x.items].sort((a,b)=>r[a.slots[0]]-r[b.slots[0]]);return `<ol class="xorder">${L.map((it,i)=>{const n=it.slots[0],c=EX.can(n);return `<li class="${EX.cls(n)}" data-ord="${n}"><b class="num">${i+1}</b>${c?`<button class="xgrip" data-grip="${n}" aria-label="Drag">⠿</button>`:''}<span class="xt">${EX.fmt(it.text)}${EX.after(n)}</span>${c?`<span class="xud"><button data-x="up" data-n="${n}" aria-label="Up">↑</button><button data-x="down" data-n="${n}" aria-label="Down">↓</button></span>`:''}</li>`}).join('')}</ol>`};
EX.move=(n,to)=>{const x=EX.ex(EX.cur),r=EX.ranks(x),free=x.items.map(i=>i.slots[0]).filter(EX.can).sort((a,b)=>r[a]-r[b]),i=free.indexOf(n);if(i<0)return;const places=free.map(k=>r[k]);let j=typeof to==='string'?(to==='up'?i-1:i+1):free.indexOf(to);if(j<0||j>=free.length||j===i)return;free.splice(i,1);free.splice(j,0,n);free.forEach((k,q)=>{r[k]=places[q]});x.items.forEach(it=>{const k=it.slots[0];if(EX.can(k))EX.d[k]=String(r[k])});EX.touch();EX.body()};
/* 7 free text */
EX.wText=(k,o)=>{o=o||{};const v=EX.d[k]||'';return `<textarea class="xta${o.big?' big':''}" data-xk="${k}" lang="fr" spellcheck="false" autocorrect="off" autocapitalize="sentences" aria-label="${esc(o.label||'Answer')}" placeholder="${esc(o.ph||'')}"${EX.canText()?'':' disabled'}>${esc(v)}</textarea>`};
/* 8 table */
EX.wTable=x=>{const A=EX.ans(),show=A&&(EX.closed()||S.desk),T=A&&A.info.table,h=x.columns.map(c=>`<th>${esc(c)}</th>`).join('');let o=`<div class="tw"><table class="sheet xtable"><thead><tr><th></th>${h}${show?'<th></th>':''}</tr></thead><tbody>`;
  for(let i=0;i<x.rows;i++){o+=`<tr><td>${i+1}</td>${x.columns.map((c,j)=>`<td><input data-xk="t${i}.${j}" value="${esc(EX.d[`t${i}.${j}`]||'')}"${EX.canText()?'':' disabled'} autocomplete="off" autocapitalize="off" spellcheck="false" lang="fr" aria-label="${esc(c)} ${i+1}"></td>`).join('')}${show?'<td></td>':''}</tr>`;if(show&&T)o+=`<tr class="xkeyrow"><td></td>${T[i].map(v=>`<td><span class="k">${esc(v)}</span></td>`).join('')}<td>${EX.selfBtns('t'+i)}</td></tr>`}
  return o+'</tbody></table></div>'};
/* ---- comparing with a model ---- */
EX.selfBtns=k=>{if(!EX.closed())return '';const v=(EX.rec(EX.cur).self||{})[k],G=EX.judged(k);return `<span class="xself" role="group" aria-label="How did it go?">${[[1,'✓','ok'],[.5,'½','half'],[0,'✗','no']].map(([m,l,c])=>`<button class="${c}" data-x="self" data-k="${k}" data-m="${m}" aria-pressed="${v===m}"${G?' disabled':''}>${l}</button>`).join('')}</span>${G?EX.judge(v,G):''}`};
/* an answer the parent has confirmed (exopen.go): the child's own mark does not change it any more; the result in words, one sentence, the corrections */
EX.judged=k=>S.desk?null:((((EX.ans()||{}).opens||EX.rec(EX.cur).opens||{}).items)||{})[k]||null;
EX.judge=(v,g)=>`<div class="xjudge"><b class="${v===1?'ok':v===0?'no':'half'}">${v===1?zI('Right','对','Juste'):v===0?zI('Wrong','错','Faux'):zI('Partly right','部分对','En partie juste')}</b>${EX.sayIn(g.comment)}${EX.fixes(g.fixes)}</div>`;
EX.model=(m,k)=>{const i=(EX.ans()||{}).info||{};return `<div class="xmodel"><small>${i.check==='ai'&&!i.checked?zI('Model answer, written by an AI, not from the book','AI 参考答案，非官方','Réponse proposée par une IA, pas par le livre'):zI('Model answer','参考答案','Réponse modèle')}</small><div class="xt">${EX.fmt(m)}</div>${k?EX.selfBtns(k):''}</div>`};
/* ---- one item ---- */
EX.item=(x,it)=>{const talk=x.type==='speaking'||x.type==='conversation',A=EX.ans(),show=A&&(EX.closed()||S.desk),I=show?(A.info.items||{})[String(it.n)]||{}:{},S1=it.slots||[],txt=it.mark==='auto'?it.text:it.text.replace(/\s*\{\{\d+\}\}\s*$/,x.type==='complete-sentence'?' …':''),inl=/\{\{\d+\}\}/.test(txt),head=x.items.length>1||x.type==='match-image'?`<span class="num">${esc(it.n)}</span>`:'';
  if(it.given)return `<div class="xitem given">${head}<div><em class="tg st">${zI('Example','示例','Exemple')}</em> <span class="xt">${EX.fmt(it.text)}</span>${I.model?` <span class="g">${esc(I.model)}</span>`:''}</div></div>`;
  let t=EX.fmt(txt,n=>it.gapOpts&&it.gapOpts[n]?EX.wPick(n,it.gapOpts[n]):EX.wGap(n,{tiny:x.blankOk,wide:it.mark!=='auto'||x.type==='conjugate'})),w='';
  if(x.type==='rewrite-text')t='';
  if(!inl&&!talk)for(const n of S1){if(it.tap)w+=EX.wTap(n,it);else if(it.opts)w+=EX.wOpts(n,it.opts,it.pick,it.justify);else if(it.mark==='auto'&&it.img)w+=EX.wLet(n,Array.from({length:x.choices},(_,i)=>String(i+1)));else if(it.mark==='auto'&&x.bank)w+=EX.wLet(n,Object.keys(x.bank),it.pick);else if(it.mark==='auto')w+=EX.wGap(n,{line:true});else w+=(it.start?`<p class="xstart xt">${esc(it.start)}</p>`:'')+EX.wText(String(n),{big:x.type==='rewrite-text',label:'Answer '+it.n})}
  if(it.justify)w+=`<label class="xlab">${zI('Reason','理由','Justification')}${EX.wText('j'+it.n,{label:'Reason '+it.n})}</label>`;
  let k='';if(show){if(I.model)k+=EX.model(I.model,it.mark==='self'?String(it.n):it.justify?'j'+it.n:'');else if(it.mark==='self'||it.justify)k+=`<div class="xmodel">${EX.selfBtns(it.justify?'j'+it.n:String(it.n))}</div>`;
    if(I.explain)k+=`<p class="xexp">${EX.fmt(I.explain)}</p>`;if(I.notice)k+=`<p class="xexp">${EX.fmt(I.notice)}</p>`;k+=EX.refs(A,I,it)}
  return `<div class="xitem${it.img?' pic':''}" id="xi-${esc(it.n)}">${head}<div>${it.img?`<button class="ximg" data-x="zoom" data-src="${EX.base()+it.img}"><img src="${EX.base()+it.img}" alt="Picture ${esc(it.n)}" loading="lazy"></button>`:''}${t?`<div class="xt">${t}</div>`:''}${it.pts?`<small class="xpts">${it.pts} pt${it.pts>1?'s':''}</small>`:''}${w}${k}</div></div>`};
/* ---- accents ---- */
EX.keys='é è ê à â ç î ô ù û ë ï œ ’ « »'.split(' ');
EX.insert=c=>{const el=EX.focus;if(!el||!el.isConnected||el.disabled)return;const a=el.selectionStart,b=el.selectionEnd,up=EX.shift;el.setRangeText(up?c.toUpperCase():c,a,b,'end');el.dispatchEvent(new Event('input',{bubbles:true}));el.focus()};
