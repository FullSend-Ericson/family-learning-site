// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* Course exercises: unit list, exercise page, results, events. */
const EXT={'gap':['Fill the gaps','填空','Texte à trous'],'gap-bank':['Word bank','选词填空','Mots à placer'],'conjugate':['Verb forms','动词变位','Conjugaison'],'agreement':['Agreement','性数配合','Accords'],'choice':['Choose in the text','文中选择','Choix dans le texte'],'plus-minus':['Plus or minus','褒贬判断','Sens positif ou négatif'],'mcq':['Multiple choice','选择','Choix multiple'],'true-false':['True or false','判断','Vrai ou faux'],'match':['Matching','配对','Associations'],'match-image':['Match the pictures','看图配对','Associations avec images'],'order':['Put in order','排序','Remise en ordre'],'comprehension':['Comprehension','理解','Compréhension'],'short-answer':['Short answers','简答','Réponses courtes'],'definition':['Definitions','释义','Définitions'],'complete-sentence':['Complete the sentences','补全句子','Phrases à compléter'],'rewrite':['Rewrite','改写句子','Reformulation'],'rewrite-text':['Rewrite the text','改写短文','Réécriture du texte'],'table':['Table','填表','Tableau'],'writing':['Writing','写作','Production écrite'],'speaking':['Speaking','口语','Production orale'],'conversation':['Conversation','对话','Conversation'],'activity':['Activity','活动','Activité']};
const EXS={co:['Listening','听','Écouter'],ce:['Reading','读','Lire'],pe:['Writing','写','Écrire'],po:['Speaking','说','Parler']};
EX.type=x=>zI(...(EXT[x.type]||[x.type,x.type]));
EX.num=f=>Math.round(f*100)/100;
EX.status=id=>{const r=EX.recs[id]||{},s=r.score||{},f=EX.find(id);if(f&&f.x.after&&!r.unlocked)return ['lock','🔒'];if(r.ready)return ['ready',zI('Handed in','已提交','Rendu')];
  const sc=s.max?`${EX.num(s.first)}${s.fixed!=null&&s.fixed!==s.first?' → '+EX.num(s.fixed):''}/${EX.num(s.max)}`:s.selfMax&&s.selfLeft<1?`${EX.num(s.self)}/${EX.num(s.selfMax)}`:'✓';
  if(r.state==='closed')return ['done',sc];if((r.rounds||[]).length)return ['fix',zI('Correct: ','待改正：','À corriger : ')+sc];if(EX.setOf(id)&&(r.filled||r.dk)&&r.miss===0)return ['open',zI('Ready','写好了','Prêt')];if(r.filled)return ['open',zI('Started','进行中','Commencé')];if((r.runs||[]).length)return ['open',zI('Again','重做中','Nouvel essai')];return ['','']};

EX.parts=el=>{document.body.classList.toggle('cex',!!EX.cur);let h='';if(EX.K&&EX.loaded&&EX.book===S.book&&!(S.desk&&(S.xtab==='children'||!S.kid))){el.innerHTML=EX.kParts();el.hidden=false;return}if(EX.C()&&EX.loaded&&EX.book===S.book&&!(S.desk&&(S.xtab==='children'||!S.kid))){el.innerHTML=EX.cparts(el);el.hidden=false;const on=el.querySelector('[aria-pressed=true]');if(on)on.scrollIntoView({block:'nearest',inline:'nearest'});return}const kids=S.desk?`<button class="chip" data-act="xtab" data-v="${S.xtab==='children'?'now':'children'}" aria-pressed="${S.xtab==='children'}">${zI('Children','孩子')}</button>`:'';
  if(EX.cur&&S.xtab!=='children'){const u=EX.unit();h=`<button class="chip" data-x="list">← ${esc(u.id+'. '+u.title)}</button>`+u.ex.map(x=>{const [c,l]=EX.status(x.id);return `<button class="chip xn ${c}" data-x="open" data-id="${x.id}" aria-pressed="${x.id===EX.cur}" title="${esc(x.inst.slice(0,90))}">${x.n}${c==='done'?'<em>✓</em>':c==='lock'?'<em>🔒</em>':c?'<em>•</em>':''}</button>`}).join('')}
  else h=EX.kChip()+EX.units().map(u=>{const d=u.ex.filter(x=>(EX.recs[x.id]||{}).state==='closed').length;return `<button class="chip${d===u.ex.length?' done':''}" data-x="unit" data-v="${u.id}" aria-pressed="${S.xtab!=='children'&&u.id===S.test}">${u.id}. ${esc(u.title)}<em>${d}/${u.ex.length}</em></button>`}).join('')+kids;
  el.innerHTML=h;el.hidden=!h;const on=el.querySelector('[aria-pressed=true]');if(on)on.scrollIntoView({block:'nearest',inline:'nearest'})};

EX.body=()=>{const B=$('#body');if(S.desk&&(S.xtab==='children'||!S.kid)){B.innerHTML=rChildren();return}
  if(!EX.loaded||EX.book!==S.book||EX.kid!==EX.who()){B.innerHTML=`<div class="one"><div class="col"><p class="inst">${EX.fail?esc(EX.fail):zI('Loading…','正在载入…','Chargement…')}</p></div></div>`;if(!EX.fail||EX.failAt!==S.book+EX.who()){EX.fail='';EX.failAt=S.book+EX.who();EX.load()}return}
  if(EX.K&&!EX.cur){EX.kBody();return}
  if(!EX.cur&&EX.C()){EX.lesson();return}
  if(!EX.cur){const o=$('.one'),top=render.keep&&o?o.scrollTop:0;B.innerHTML=EX.list();if(top)$('.one').scrollTop=top;return}
  if(!$('#exR')||EX.shell!==EX.cur){B.innerHTML=''+(EX.C()?'<nav id="cN" class="dr"></nav>':'')+'<div class="exw split" id="exS"><div class="pane" id="exLw"><div id="exV" hidden></div><div id="exL"></div></div><div class="pane" id="exR"></div></div>';EX.shell=EX.cur;EX.leftHTML=null}if(EX.C())EX.nav();
  const x=EX.ex(EX.cur),L=EX.left(x);if(L!==EX.leftHTML){$('#exL').innerHTML=L;EX.leftHTML=L}$('#exS').classList.toggle('solo',!L&&!EX.vid);
  const f=document.activeElement,fk=f&&f.dataset&&f.dataset.xk,ss=fk?[f.selectionStart,f.selectionEnd]:null,R=$('#exR'),top=R.scrollTop;R.innerHTML=EX.right_(x);R.scrollTop=top;
  if(fk){const n=R.querySelector(`[data-xk="${fk}"]`);if(n&&!n.disabled){n.focus({preventScroll:true});try{n.setSelectionRange(ss[0],ss[1])}catch(e){}}}
  EX.used();EX.count()};

EX.list=()=>{const u=EX.unit();let sec=u.title,h=`<div class="one exw"><div class="col"><h2 class="h2"><span lang="fr">${esc(u.title)}</span>${S.desk?` <small class="xzh">${esc(u.titleZh)}</small>`:''}</h2>${S.desk?EX.deskTop(u):''}<div class="xlist">`;
  for(const x of u.ex){if(x.section&&x.section!==sec){sec=x.section;h+=`<h3 class="xsec" lang="fr">${esc(sec)}</h3>`}const [c,l]=EX.status(x.id);
    h+=`<button class="xrow ${c}" data-x="open" data-id="${x.id}"><span class="num">${x.n}</span><span class="xri"><span lang="fr">${esc(x.inst.length>170?x.inst.slice(0,168)+'…':x.inst)}</span><small>${EX.type(x)} · ${x.skills.map(s=>zI(...EXS[s])).join(', ')}${x.audio?' · 🎧':''}${S.desk?' · '+x.tags.map(EX.tagName).join(', '):''}</small></span><b class="xst">${l}</b></button>`}
  return h+'</div></div></div>'};

/* left side: everything to read or look at */
EX.left=x=>{let h='';const u=EX.unit();if(x.after&&!x.items.length)return '';
  if(x.textObj||(x.text&&u.texts&&u.texts[x.text])){const t=x.textObj||u.texts[x.text];h+=`<article class="rd" lang="fr"><h3 class="ttl">${esc(t.title)}</h3>${t.paras.map(p=>p.img?`<button class="ximg" data-x="zoom" data-src="${EX.base()+p.img}"><img src="${EX.base()+p.img}" alt="Dessin"></button>`:`<p>${esc(p.t)}</p>`).join('')}<p class="sub">${esc(t.credit)}</p></article>`}
  if(x.passage)h+=`<article class="rd" lang="fr">${String(x.passage).split(/\n+/).map(p=>`<p>${EX.fmt(p)}</p>`).join('')}</article>`;
  if(x.type==='rewrite-text')h+=`<article class="rd" lang="fr">${x.items.map(i=>`<p>${EX.fmt(i.text.replace(/\s*\{\{\d+\}\}\s*$/,''))}</p>`).join('')}</article>`;
  for(const d of x.docs||[])h+=`<button class="xdoc" data-x="zoom" data-src="${EX.base()+d}"><img src="${EX.base()+d}" alt="Page"></button>`;
  return h};

/* short answers of the server, in the language of the page */
const EXM={'Write at least one answer first.':['先至少写一个答案。','Écris d’abord au moins une réponse.'],'Check your answers first.':['先检查答案。','Vérifie d’abord tes réponses.'],'Finish these exercises first, then practise them again.':['先做完这些练习，再重练。','Termine d’abord ces exercices, puis entraîne-toi à nouveau.'],
  'Nothing to practise here.':['这里没有要重练的。','Rien à retravailler ici.'],'This exercise is no longer there.':['这道练习已经没有了。','Cet exercice n’existe plus.']};
EX.tell=m=>EXM[m]?zP(m,...EXM[m]):m;
/* "Original page" and "Report" (js/orig.js); a practice set shows those of the exercise the part comes from */
EX.orig=()=>{const p=EX.isPart(EX.cur)&&EX.K?EX.K.s.parts[EX.K.n]:null,q=p?p.ex:EX.cur;if(S.desk)document.documentElement.dataset.orig=lang()==='en'?'en':'zh';return q&&!EX.isPart(q)?`<q-orig book="${esc(EX.xb())}" q="${esc(q)}"></q-orig>`:''};
EX.right_=x=>{const id=EX.cur,r=EX.rec(id),A=EX.ans(),show=A&&(EX.closed()||S.desk),u=EX.unit();
  let h=`<div class="xhead"><span class="num">${esc(EX.isPart(id)?EX.kLabel():EX.label(id))}</span>${EX.C()&&EX.page(id)?`<span class="tg st">${EX.page(id)}</span>`:''}<span class="tg st">${EX.type(x)}</span>${x.skills.map(s=>`<span class="tg st">${zI(...EXS[s])}</span>`).join('')}${x.tags.map(t=>`<span class="tg xtag">${EX.tagName(t)}</span>`).join('')}${S.desk?'</div>'+EX.orig():EX.orig()+'</div>'}`;
  h+=`<h2 class="xinst" lang="fr">${EX.fmt(x.inst.replace(/\s*:?\s*https?:\/\/\S+/g,''))}</h2>`;
  if(EX.msg)h+=`<div class="msg err">${esc(EX.tell(EX.msg))}</div>`;
  h+=EX.choice(x);
  if(x.after&&!x.items.length){return h+`<div class="panel"><p>${zB(`This exercise shows the answers of exercise ${EX.label(x.after)}. Finish exercise ${EX.label(x.after)} first.`,`这道练习的题面就是练习 ${EX.label(x.after)} 的答案，请先完成练习 ${EX.label(x.after)}。`,`Cet exercice montre les réponses de l’exercice ${EX.label(x.after)}. Termine d’abord l’exercice ${EX.label(x.after)}.`)}</p><div class="acts"><button class="btn pri" data-x="open" data-id="${x.after}">${zI('Go to exercise '+EX.label(x.after),'去做练习 '+EX.label(x.after),'Aller à l’exercice '+EX.label(x.after))}</button></div></div>`}
  if(S.desk&&A&&A.info.desk)h+=`<div class="box xdesk"><small>${zI('Note for the parent','家长备注','Note pour le parent')}</small>${A.info.desk.map(t=>`<p style="margin:0">${esc(t)}</p>`).join('')}</div>`;
  h+=EX.result(x,r)+EX.essay(r)+EX.said(r)+EX.learnBox(x,r);
  const V=(x.watch||[]).concat(x.lessons||[]);if(V.length)h+=`<details class="xles"${V.length<4?' open':''}><summary>${zI('Lesson video','课程讲解视频','Vidéo de la leçon')} (${V.length})</summary><div class="xvids">${V.map(s=>EX.vbtn(s.video,s.t,s.title)).join('')}</div></details>`;
  if(x.links)h+=`<div class="acts xlinks">${x.links.filter(l=>/^https?:\/\//i.test(l)).map(l=>`<a class="btn" href="${esc(l)}" target="_blank" rel="noopener">${zI('Open','打开','Ouvrir')} ${esc(l.replace(/^https?:\/\/(www\.)?/,'').split('/')[0])} ↗</a>`).join('')}</div>`;
  if(x.goto){h+=`<div class="acts"><button class="btn" data-x="open" data-id="${x.goto}">${zI('Questions on this text: exercise '+EX.label(x.goto),'关于课文的问题：练习 '+EX.label(x.goto),'Questions sur ce texte : exercice '+EX.label(x.goto))}</button></div>`}
  if(x.example)h+=`<div class="box xex"><small>${zI('Example','示例','Exemple')}</small><div class="xt" lang="fr">${EX.fmt(x.example)}</div></div>`;
  if(x.bank){const letters=!x.items.some(i=>/\{\{\d+\}\}/.test(i.text));h+=letters?`<div class="box xbank" lang="fr">${Object.entries(x.bank).map(([k,v])=>`<div><span class="loz">${k}</span> ${esc(v)}</div>`).join('')}</div>`:`<div class="xbank words" lang="fr">${Object.values(x.bank).map(v=>`<button data-x="word" data-v="${esc(v)}"${EX.canText()?'':' disabled'}>${esc(v)}</button>`).join('')}</div>`}
  if(x.blankOk&&EX.canText())h+=`<p class="inst">${zI('Leave a box empty, or tap —, when no ending is needed.','不需要加词尾时，留空或点 —。','Laisse la case vide, ou appuie sur —, s’il ne faut pas de terminaison.')}</p>`;
  h+=`<div class="xitems t-${x.type}" lang="fr">${!EXT[x.type]?`<p class="inst">${zI('This exercise cannot be shown yet.','这道题暂不支持。','Cet exercice ne peut pas encore être affiché.')}</p>`:x.type==='order'?EX.wOrder(x):x.items.map(i=>EX.item(x,i)).join('')}</div>`;
  const talk=x.type==='speaking'||x.type==='conversation';
  if(x.whole==='table')h+=EX.wTable(x);else if(x.whole==='self'||(x.whole==='done'&&x.type==='writing'))h+=(x.type==='writing'?`<div class="wcbar"><span class="inst" style="margin:0">${x.words?(x.words.min?zI(`At least ${x.words.min} words`,`至少 ${x.words.min} 词`,`Au moins ${x.words.min} mots`):zI(`At most ${x.words.max} words`,`最多 ${x.words.max} 词`,`${x.words.max} mots au maximum`)):''}</span><span class="wcb" id="xwc"></span></div>`:'')+EX.wText('x',{big:true});
  if(talk)h+=`<label class="xlab">${zI('Notes (optional)','笔记（可不写）','Notes (facultatif)')}${EX.wText('note',{label:'Notes'})}</label>`;
  if(show){if(A.info.model)h+=EX.model(A.info.model,x.whole==='self'?'x':'');if(A.info.note)h+=`<p class="xexp">${EX.fmt(A.info.note)}</p>`;
    if(A.info.lessons)h+=`<h3 class="stem-q">${zI('Explained in the lesson','课上的讲解','Expliqué dans la leçon')}</h3><div class="xvids">${A.info.lessons.map(s=>EX.vbtn(s.video,s.t,s.title+' ('+s.items.join(', ')+')')).join('')}</div>`;
    if(A.tr&&A.tr.length)h+=`<details class="part"><summary>${zI('Audioscript','听力原文','Transcription')}</summary><div class="tr" lang="fr">${A.tr.map(g=>g.paras.map((p,i)=>`<p><button class="xmini" data-x="seek" data-t="${g.t[i]}">▶ ${fmt(Math.floor(g.t[i]))}</button> ${esc(p)}</p>`).join('')).join('')}</div></details>`}
  if(EX.isPart(id))return h+(S.desk?EX.kActs(x,r):'<div class="xdock">'+EX.kActs(x,r)+'</div>');
  const sb=EX.sibs(),i=sb.indexOf(id),pv=sb[i-1],nx=sb[i+1];
  return h+(S.desk?EX.deskActs(x,r):'<div class="xdock">'+EX.acts(x,r))+`<div class="foot"><button class="btn" data-x="open" data-id="${pv||''}"${pv?'':' disabled'}>${zI('Previous','上一题','Précédent')}</button>${!nx&&EX.C()?`<button class="btn pri" data-x="list">${zI('Back to the lesson','回到本课','Retour à la leçon')}</button>`:`<button class="btn" data-x="open" data-id="${nx||''}"${nx?'':' disabled'}>${zI('Next exercise','下一题','Exercice suivant')}</button>`}</div>`+(S.desk?'':'</div>')};

/* two devices changed the same exercise (20-ex-core.js): the differences side by side, and the choice */
EX.choiceName=(x,s)=>{if(s==='x')return zI('Text','正文','Texte');if(s==='note')return zI('Notes','笔记','Notes');if(s[0]==='j')return zI(`Reason ${esc(s.slice(1))}`,`理由 ${esc(s.slice(1))}`,`Justification ${esc(s.slice(1))}`);if(s[0]==='t'){const [i,j]=s.slice(1).split('.');return esc((x.columns||[])[+j]||'')+' '+(+i+1)}
  const it=x.items.find(i=>i.slots&&i.slots.includes(+s));return it?esc(String(it.n))+(it.slots.length>1?` (${it.slots.indexOf(+s)+1})`:''):esc(s)};
EX.choice=x=>{const id=EX.cur,k=!S.desk&&exKeep.get(id);if(!k)return '';const L=EX.differ();if(!L.length)return '';const now=EX.now(),closed=EX.closed();
  if(k.picked)return closed?'':`<p class="inst xtwo-b">${zI('There is another version of your answers from another device.','另一台设备上还有一份答案。','Il y a une autre version de tes réponses sur un autre appareil.')} <button class="btn" data-x="keepswap">${zI('Use the other version','换成另一份','Utiliser l’autre version')}</button></p>`;
  const cell=v=>`<td lang="fr">${exTx(v)?esc(EX.tapTx(v)):'—'}</td>`,mine=zI('This device','这台设备','Cet appareil'),other=zI('The other device','另一台设备','L’autre appareil');
  return `<div class="panel xtwo" role="alert"><b>${closed?zI('This exercise was finished on another device. This is what you wrote here. It is not marked, but you can still copy it.','这道练习已经在另一台设备上完成。下面是你在这台设备上写的，不计分，但还可以复制。','Cet exercice a été terminé sur un autre appareil. Voici ce que tu as écrit ici. Ce n’est pas noté, mais tu peux encore le copier.'):zI('This exercise was also changed on another device. Which answers do you want to use?','这道练习在另一台设备上也改过。要用哪一份答案？','Cet exercice a aussi été modifié sur un autre appareil. Quelles réponses veux-tu garder ?')}</b>
    <table><thead><tr><th></th><th>${mine}</th><th>${other}</th></tr></thead><tbody>${L.map(s=>`<tr><th>${EX.choiceName(x,s)}</th>${cell(k.d[s])}${cell(now[s])}</tr>`).join('')}</tbody></table>
    <div class="acts">${closed?`<button class="btn" data-x="keepseen">${zI('I have seen it','看过了','C’est vu')}</button>`:`<button class="btn" data-x="keepswap">${zI('Use the answers of this device','用这台设备写的','Garder les réponses de cet appareil')}</button><button class="btn" data-x="keepother">${zI('Use the answers of the other device','用另一台设备写的','Garder les réponses de l’autre appareil')}</button>`}</div>${closed?'':`<p class="inst">${zI('The other answers are kept. You can change back until the exercise is finished.','另一份会留着，做完之前都可以换回来。','Les autres réponses sont conservées. Tu peux encore changer jusqu’à la fin de l’exercice.')}</p>`}</div>`};

/* what a parent wrote about this exercise: French first, the child can switch (the server sends it when the exercise is finished) */
EX.said=r=>{const c=r.comment,L=['fr','en','zh'].filter(l=>c&&c[l]);if(!L.length)return '';const on=EX.saidIn(),v=L.filter(l=>on.includes(l)),show=v.length?v:L.slice(0,1);
  return `<section class="xsaid" aria-label="From your parent"><div class="xsaid-h"><b>${zI('From your parent','家长的点评','Commentaire d’un parent')}</b>${L.length>1?`<span role="group" aria-label="Languages">${L.map(l=>`<button class="btn" data-x="said" data-v="${l}" aria-pressed="${show.includes(l)}">${{fr:'Français',en:'English',zh:'中文'}[l]}</button>`).join('')}</span>`:''}</div>${show.map(l=>`<p lang="${l}">${esc(c[l])}</p>`).join('')}</section>`};
/* French writing: five scores of the grid of the DELF B2, why, and the corrections. The server sends them only when a parent has confirmed them (essay.go) */
EX.essay=r=>{const e=r.essay;if(!e)return '';const first=e.first!=null&&e.first!==e.total?`<span>${zI('First text','第一次写的','Premier texte')} <b>${e.first}</b><span class="of"> / 25</span></span>`:'';
  if(e.st!=='done')return `<div class="markbar"><span class="p">${zI('Handed in. You will see the marks when a parent has confirmed them.','已提交。家长确认以后，这里会显示分数。','Texte rendu. Tu verras les notes quand un parent les aura confirmées.')}</span>${first}</div>`;
  const say=EX.sayIn;
  const N={task:zI('Doing the task','完成任务','Réalisation de la tâche'),coherence:zI('Order and links','连贯和衔接','Cohérence et cohésion'),socio:zI('Tone for the reader','社会语言得体','Adéquation sociolinguistique'),lexis:zI('Vocabulary','词汇','Lexique'),grammar:zI('Grammar','语法和句法','Morphosyntaxe')},C=e.crit||{};
  let h=e.pts?`<div class="markbar"><span>${e.delf?'DELF B2':zI('Indicative mark','参考分','Note indicative')+(e.level?` (${esc(e.level)})`:'')} <b class="m1">${e.total}</b><span class="of"> / 25</span></span>${first}</div>`:'';
  if(e.rule==='short')h+=`<p class="inst">${zI(`${e.words} words. The task asks for ${e.need}; with less than half of them the official rule gives 0.`,`${e.words} 词。题目要求 ${e.need} 词，不到一半按官方规则是 0 分。`,`${e.words} mots. La consigne en demande ${e.need} ; avec moins de la moitié, la règle officielle donne 0.`)}</p>`;
  if(e.pts)h+=`<div class="xess">${Object.keys(N).map(k=>`<div><div class="xess-h"><b>${N[k]}</b><span><b>${e.pts[k]}</b><span class="of"> / 5</span></span></div>${C[k]?say(C[k].why):''}</div>`).join('')}</div>`;
  h+=EX.fixes(e.fixes);
  return h};
/* a text in the languages that are switched on */
EX.sayIn=w=>{const on=EX.saidIn(),L=['fr','en','zh'].filter(l=>w&&w[l]),v=L.filter(l=>on.includes(l));return(v.length?v:L.slice(0,1)).map(l=>`<p lang="${l}">${esc(w[l])}</p>`).join('')};
/* the mistakes of language, each with its correction and the reason */
EX.fixes=l=>(l||[]).length?`<details class="part"><summary>${zI('Corrections','改错','Corrections')} (${l.length})</summary><ol class="xess-f">${l.map(f=>`<li><p lang="fr"><span class="xess-w">${esc(f.from)}</span> <span aria-hidden="true">→</span> <b>${esc(f.to)}</b></p>${EX.sayIn(f.why)}</li>`).join('')}</ol></details>`:'';
/* the languages of the comments that are switched on (D-061): French and English at first, one at least; kept in this browser */
EX.saidIn=()=>{let v='';try{v=localStorage.getItem('exp.fr')||''}catch(e){}const l=['fr','en','zh'].filter(x=>v.split(' ').includes(x));return l.length?l:['fr','en']};
EX.result=(x,r)=>{const s=r.score||{};let h='';if(r.ready)h+=`<div class="markbar">${zI('Handed in. Waiting for a parent to mark it.','已提交，等家长批改。','Exercice rendu. Un parent va le corriger.')}</div>`;
  if((r.rounds||[]).length||r.state==='closed'){const b=[];if(s.max!=null)b.push(`<span>${zI('First marking','第一次批改','Première correction')} <b class="m1">${EX.num(s.first)}</b><span class="of"> / ${EX.num(s.max)}</span></span>`);if(s.fixed!=null)b.push(`<span>${zI('After correction','改正后','Après correction')} <b class="m2">${EX.num(s.fixed)}</b><span class="of"> / ${EX.num(s.max)}</span></span>`);
    if(s.selfMax!=null)b.push(`<span>${zI('Marked by yourself','自评','Auto-évaluation')} <b>${EX.num(s.self)}</b><span class="of"> / ${EX.num(s.selfMax)}</span>${s.selfLeft&&EX.ans()?` <em class="xnote">${zI(`${s.selfLeft} to compare`,`还有 ${s.selfLeft} 个待自评`,`${s.selfLeft} à comparer`)}</em>`:''}</span>`);
    if(r.state!=='closed')b.push(`<span class="p">${zI('Correct the wrong answers once, then check again.','改正错的答案，再检查一次。','Corrige les erreurs une fois, puis vérifie à nouveau.')}</span>`);else if(!b.length)b.push(`<span class="g">${zI('Done','已完成','Terminé')} ✓</span>`);h+=`<div class="markbar">${b.join('')}</div>`}
  if((r.runs||[]).length)h+=`<p class="inst">${zI('Earlier: ','以前：','Avant : ')}${r.runs.map(q=>`${shortDate(q.at)}${q.score&&q.score.max?` ${EX.num(q.score.first)}/${EX.num(q.score.max)}`:''}`).join(' · ')}</p>`;return h};

EX.left0=x=>{const s=x.items.filter(i=>!i.given&&i.slots).flatMap(i=>i.slots.filter(n=>i.mark==='auto'?EX.can(n):true).map(n=>[i,n]));if(x.type==='order')return 0;return s.filter(([i,n])=>i.mark==='auto'&&EX.rounds().length?!(String(n) in EX.d)||EX.d[n]===EX.slot(n).ansA:!String(i.mark==='auto'?EX.val(n):EX.d[n]||'').trim()).length+x.items.filter(i=>i.justify&&!EX.rounds().length&&!(EX.d['j'+i.n]||'').trim()).length};
/* the state of a set and its button: below the open exercise, and in the list of the lesson */
EX.setBox=(s,cur)=>{const ids=EX.sets[s],n=ids.length,todo=ids.filter(i=>!EX.setReady(i)),half=EX.half.includes(s),fix=ids.some(i=>!EX.closedEx(i)&&((EX.recs[i]||{}).rounds||[]).length),hand=EX.check==='parent',sent=!half&&ids.every(i=>EX.closedEx(i)||(EX.recs[i]||{}).ready);
  if(sent)return `<p class="inst">${zI('Handed in. Waiting for a parent to mark it.','已提交，等家长批改。','Exercice rendu. Un parent va le corriger.')}</p>`;
  const label=n===1?hand?zI('Hand in','提交','Rendre'):fix?zI('Check the corrections','检查改正','Vérifier les corrections'):zI('Check','检查','Vérifier'):hand?zI('Hand in the whole set','整套提交','Rendre toute la série'):fix?zI('Check all the corrections','整套检查改正','Vérifier toutes les corrections'):zI('Check the whole set','整套一起检查','Vérifier toute la série');
  const list=todo.filter(i=>i!==cur);
  return (n>1?`<p class="xset-h"><b>${zI(`Set: ${n-todo.length} of ${n} exercises ready`,`这一套：${n} 道里写好 ${n-todo.length} 道`,`Série : ${n-todo.length} sur ${n} prêts`)}</b></p>`:'')+
    (half?`<p class="msg err">${zI('Not everything was saved. Tap again to finish.','没全存上，再点一次补齐。','Tout n’a pas été enregistré. Appuie encore une fois pour terminer.')}</p>`:
     fix&&todo.length?`<p class="inst">${n>1?zI('Correct all the mistakes of the set, then check again.','把整套的错都改完，再检查一次。','Corrige toutes les erreurs de la série, puis vérifie à nouveau.'):zI('Correct the wrong answers once, then check again.','改正错的答案，再检查一次。','Corrige les erreurs une fois, puis vérifie à nouveau.')}</p>`:'')+
    (list.length&&!half?`<p class="xset-l"><span>${fix?zI('Still to correct:','还没改好：','Encore à corriger :'):zI('Still to do:','还没做好：','Encore à faire :')}</span> ${list.map(i=>`<button class="btn" data-x="open" data-id="${i}">${esc(EX.label(i))}</button>`).join('')}</p>`:'')+
    (EX.setNote&&EX.setNote.id===cur&&todo.includes(cur)?`<p class="msg xset-n" role="status">${esc(EX.setNote.t)}</p>`:'')+
    (EX.setErr?`<p class="msg err" role="alert">${esc(EX.setErr)}</p>`:'')+
    `<div class="acts"><button class="btn pri" data-x="setcheck" data-s="${s}"${todo.length&&!half?' aria-disabled="true"':''}>${label}</button></div>`};
/* the button of the set while something is missing: it says what, and goes there */
EX.setMiss=async s=>{const todo=EX.sets[s].filter(i=>!EX.setReady(i)),here=todo.includes(EX.cur),id=here?EX.cur:todo[0];if(!id)return;if(!here)await EX.open(id);if(EX.cur!==id)return;
  const fix=EX.rounds().length>0,box=()=>$$('#exR input[data-xk],#exR textarea[data-xk]').find(i=>!i.disabled&&(fix?i.value===EX.slot(+i.dataset.xk).ansA||!i.value.trim():!i.value.trim()));
  EX.setNote={id,t:fix?zP('Correct this exercise first. Then check the whole set.','','Corrige d’abord cet exercice. Ensuite, vérifie toute la série.'):zP('Finish this exercise first. Then check the whole set.','','Termine d’abord cet exercice. Ensuite, vérifie toute la série.')};EX.setDraw();
  const e=box()||$('#exR .xitem [data-x]:not(:disabled)');if(e)EX.show1(e)};
/* one place of the exercise: in sight, and the cursor in it (a touch screen would push the page away with its keyboard) */
EX.show1=e=>{const m=e.closest('.xitem')||e;$$('.xhere').forEach(x=>x.classList.remove('xhere'));m.classList.add('xhere');e.scrollIntoView({block:'center',behavior:matchMedia('(prefers-reduced-motion:reduce)').matches?'auto':'smooth'});if(e.matches('input,textarea')&&matchMedia('(hover:hover)').matches)e.focus({preventScroll:true})};
/* after a check: the first answer that is not right */
EX.toBad=()=>{if(S.desk||!EX.cur||EX.closed()||!EX.rounds().length)return;const e=$('#exR input[data-xk]:not(:disabled),#exR textarea[data-xk]:not(:disabled),#exR .xitem [data-x=pick]:not(:disabled),#exR .xitem [data-x=tap]:not(:disabled)');if(e)EX.show1(e)};
/* the exercise went wrong in places: the lesson of its points, before correcting */
EX.learnBox=(x,r)=>{if(S.desk||!(r.rounds||[]).length||!r.score||r.score.max==null||r.score.first>=r.score.max)return '';const T=(x.tags||[]).filter(t=>/^[gv]\./.test(t)).slice(0,2);return T.length?`<div class="acts xlearn"><span class="inst">${zI('Learn first:','先学一下：','Revoir d’abord :')}</span>${T.map(t=>`<button class="btn" data-x="ktag" data-t="${esc(t)}">${EX.kName(t)}</button>`).join('')}</div>`:''};
/* only this part is drawn again after a save, so the box the child writes in stays as it is */
EX.setDraw=()=>{const e=$('#xset');if(e&&EX.cur&&EX.setOf(EX.cur)){const h=EX.setIn(EX.cur);if(e.dataset.h!==h){e.innerHTML=h;e.dataset.h=h}}if(EX.cur&&EX.loaded&&!S.desk){const p=$('#parts');if(p&&EX.book===S.book)EX.chips()}};
EX.chips=()=>{for(const b of $$('#parts .xn')){const [c]=EX.status(b.dataset.id);if(c&&!/ (open|done|fix|ready|lock)\b/.test(' '+b.className)){b.classList.add(c);b.insertAdjacentHTML('beforeend','<em>•</em>')}}};
EX.setIn=id=>{const s=EX.setOf(id),r=EX.rec(id),x=EX.ex(id);let h='';
  if(!EX.closedEx(id)&&!r.ready&&!EX.pend(id)){const b=[];
    if(x&&x.type==='order'&&!(r.rounds||[]).length&&!EX.dk&&!x.items.some(i=>EX.d[i.slots[0]]))b.push(`<button class="btn" data-x="orderok">${zI('This order is right','就是这个顺序','C’est le bon ordre')}</button>`);
    if(EX.dk||r.miss!==0)b.push(`<button class="btn" data-x="dk" aria-pressed="${EX.dk}">${EX.dk?zI('Take back “I don’t know”','取消“不会”','Annuler « Je ne sais pas »'):zI('I don’t know','不会','Je ne sais pas')}</button><span class="inst">${zI('“I don’t know” counts as wrong.','“不会”按错算。','« Je ne sais pas » compte comme une erreur.')}</span>`);
    if(b.length)h+=`<div class="acts xdk">${b.join('')}</div>`}
  else if(r.ready)h+=`<div class="acts"><button class="btn" data-x="unready">${zI('Take back and change','收回修改','Reprendre et modifier')}</button></div>`;
  else if(EX.closedEx(id)&&r.set)h+=`<p class="inst">${zI('The answers open when the whole set is finished.','整套做完后才显示答案。','Les réponses s’affichent quand toute la série est terminée.')}</p>`;
  return h+`<div class="panel xset">${EX.setBox(s,id)}</div>`};
EX.acts=(x,r)=>{if(EX.setOf(EX.cur)&&(!EX.closedEx(EX.cur)||r.state==='closed')){const h=EX.setIn(EX.cur),old=r.state==='closed'&&!r.set;return `<div id="xset">${h}</div>`+(old?`<div class="acts xacts"><button class="btn" data-x="redo">${zI('Do it again','重做','Refaire')}</button></div>`:'')}
  if(EX.pend(EX.cur))return '';const b=[],P=EX.check==='parent';if(r.ready)b.push(`<button class="btn" data-x="unready">${zI('Take back and change','收回修改','Reprendre et modifier')}</button>`);else if(r.state==='closed')b.push(`<button class="btn" data-x="redo">${zI('Do it again','重做','Refaire')}</button>`);
  else if(x.mode==='auto'){b.push(`<button class="btn pri" data-x="check">${P?zI('Hand in','提交','Rendre'):(r.rounds||[]).length?zI('Check the corrections','检查改正','Vérifier les corrections'):zI('Check','检查','Vérifier')}</button>`);if((r.rounds||[]).length&&!P)b.push(`<button class="btn" data-x="reveal">${zI('Show the answers','看答案','Voir les réponses')}</button>`)}
  else if(x.mode==='self')b.push(`<button class="btn pri" data-x="reveal">${P?zI('Hand in','提交','Rendre'):zI('Show the model answers','看参考答案','Voir les réponses modèles')}</button>`);
  else b.push(`<button class="btn pri" data-x="done">${x.type==='speaking'||x.type==='conversation'?zI('I have said it','我说完了','Je l’ai dit'):zI('Done','做完了','Terminé')}</button>`);return `<div class="acts xacts">${b.join('')}</div>`};

EX.count=()=>{const e=$('#xwc');if(!e)return;const n=words(String(EX.d.x||'').split(/\s+/).filter(w=>/[\p{L}\p{N}]/u.test(w)).join(' ')),w=(EX.ex(EX.cur)||{}).words||{};e.textContent=n+(n===1?' mot':' mots');e.className='wcb '+(!n||(!w.min&&!w.max)?'':(w.min&&n<w.min)||(w.max&&n>w.max)?'out':'in')};
EX.used=()=>{const B=$$('.xbank.words button');if(!B.length)return;const x=EX.ex(EX.cur),v=x.items.flatMap(i=>i.slots||[]).map(n=>norm(EX.val(n)));B.forEach(b=>b.classList.toggle('used',v.includes(norm(b.dataset.v))))};

/* ---- events ---- */
document.addEventListener('input',e=>{const k=e.target.dataset&&e.target.dataset.xk;if(!k)return;EX.set(k,e.target.value);if(e.target.matches('.xgap input:not(.tiny):not(.line)'))e.target.style.cssText=EX.grow(e.target.value);EX.used();EX.count()});
document.addEventListener('click',e=>{const b=e.target.closest&&e.target.closest('[data-x]');if(!b||b.disabled)return;const a=b.dataset.x,n=+b.dataset.n;
  if(a==='keepswap'){EX.keepSwap();render()}else if(a==='keepother'){const k=exKeep.get(EX.cur);exKeep.set(EX.cur,Object.assign({},k,{picked:true}));render()}else if(a==='keepseen'){exKeep.del(EX.cur);render()}
  else if(a==='open')EX.open(b.dataset.id);else if(a==='list')EX.open(null);else if(a==='unit'){S.xtab='now';S.test=+b.dataset.v;EX.open(null)}
  else if(a==='pick'){const v=b.dataset.v,m=+b.dataset.max||1,c=EX.val(n);let o;if(m>1){o=c.includes(v)?c.replace(v,''):c.length<m?c+v:c;o=[...o].sort().join('')}else o=c===v?'':v;EX.set(n,o);EX.body()}
  else if(a==='tap'){const it=EX.ex(EX.cur).items.find(y=>(y.slots||[]).includes(n)),on=EX.taps(it.mark==='auto'?EX.val(n):EX.d[n]),i=+b.dataset.i;if(on.has(i))on.delete(i);else on.add(i);EX.set(n,EX.tapVal(on,it.tap));b.setAttribute('aria-pressed',on.has(i));EX.setDraw()}
  else if(a==='noend'){EX.set(n,'—');EX.body()}
  else if(a==='word'){let t=EX.focus;if(!t||!t.isConnected||t.disabled||t.tagName!=='INPUT')t=$$('#exR input[data-xk]').find(i=>!i.disabled&&!i.value);if(!t)return;t.value=b.dataset.v;t.dispatchEvent(new Event('input',{bubbles:true}));const L=$$('#exR input[data-xk]').filter(i=>!i.disabled),nx=L.slice(L.indexOf(t)+1).find(i=>!i.value);EX.focus=nx||t;$$('.xnext').forEach(i=>i.classList.remove('xnext'));if(nx)nx.classList.add('xnext')}
  else if(a==='up'||a==='down')EX.move(n,a)
  else if(a==='setcheck'){if(b.getAttribute('aria-disabled')==='true')EX.setMiss(b.dataset.s);else EX.setCheck(b.dataset.s)}else if(a==='dk'){EX.dk=!EX.dk;EX.touch();EX.flush();EX.body()}
  else if(a==='orderok'){const x=EX.ex(EX.cur),r=EX.ranks(x);x.items.forEach(i=>{EX.d[i.slots[0]]=String(r[i.slots[0]])});EX.touch();EX.flush();EX.body()}
  else if(a==='check'){const x=EX.ex(EX.cur);if(x.type==='order'&&!S.desk){const r=EX.ranks(x);x.items.forEach(i=>{const k=i.slots[0];if(EX.can(k))EX.d[k]=String(r[k])})}const L=S.desk?0:EX.left0(x),again=EX.rounds().length;
    if(L)twoStep(b,x.blankOk&&!again?zI(`${L} empty = no ending. Tap again`,`还有 ${L} 格是空的，按“不加词尾”批改，再点一次`,`Cases vides : ${L} (pas de terminaison). Appuie encore une fois`):again?zI(`${L} not changed. Tap again`,`${L} 处还没改，再点一次`,`Réponses non modifiées : ${L}. Appuie encore une fois`):zI(`${L} empty. Tap again to check`,`还有 ${L} 处是空的，再点一次检查`,`Réponses vides : ${L}. Appuie encore une fois pour vérifier`),()=>EX.act('check'));else EX.act('check')}
  else if(a==='reveal')twoStep(b,zI('Tap again to finish and show','再点一次，结束并显示','Appuie encore une fois pour terminer et voir les réponses'),()=>EX.act('reveal'))
  else if(a==='done')EX.act('done');else if(a==='redo')twoStep(b,zI('Tap again to start from blank','再点一次，从空白开始','Appuie encore une fois pour repartir de zéro'),()=>EX.act('redo'))
  else if(a==='unready'){EX.recs[EX.cur].ready=EX.full[EX.cur].ready=false;EX.touch();render()}
  else if(a==='self'){const m=+b.dataset.m,cur=(EX.rec(EX.cur).self||{})[b.dataset.k];EX.act('self',{k:b.dataset.k,m:cur===m?null:m})}
  else if(a==='accept'||a==='unaccept')EX.act('patch',{slot:String(n),right:a==='accept'})
  else if(a==='vid')EX.play(b.dataset.v,+b.dataset.t);else if(a==='vidclose'){EX.vid=null;EX.drawVid();EX.body()}
  else if(a==='seg')EX.seg(+b.dataset.t,+b.dataset.e);else if(a==='seek')EX.seg(+b.dataset.t,0)
  else if(a==='said'){const on=[...b.parentNode.children].filter(y=>(y===b)!==(y.getAttribute('aria-pressed')==='true')).map(y=>y.dataset.v);if(on.length){try{localStorage.setItem('exp.fr',on.join(' '))}catch(e){}render()}}
  else if(a==='zoom')EX.zoom(b.dataset.src);else if(a==='unzoom')$('#exZ').remove();else if(a==='big')$('#exZ').classList.toggle('big')});
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&$('#exZ')){$('#exZ').remove()}if(e.key==='Enter'&&e.target.tagName==='INPUT'&&e.target.dataset.xk){const L=$$('#exR input[data-xk]').filter(i=>!i.disabled),n=L[L.indexOf(e.target)+1];if(n){e.preventDefault();n.focus()}}});
/* accent keys under the page while a box has the focus */
document.addEventListener('focusin',e=>{const on=e.target.dataset&&e.target.dataset.xk;if(on){EX.focus=e.target;$$('.xnext').forEach(i=>i.classList.remove('xnext'));let k=$('#exK');if(!k){k=document.createElement('div');k.id='exK';k.innerHTML=EX.keys.map(c=>`<button tabindex="-1" data-key="${c}">${c}</button>`).join('')+'<button tabindex="-1" data-key="shift" aria-label="Capitals">⇧</button>';document.body.appendChild(k)}k.hidden=false;EX.kpos()}else if($('#exK')){$('#exK').hidden=true;EX.kpos()}});
document.addEventListener('focusout',()=>setTimeout(()=>{const a=document.activeElement;if($('#exK')&&!(a&&a.dataset&&a.dataset.xk)){$('#exK').hidden=true;EX.kpos()}},120));
document.addEventListener('pointerdown',e=>{const k=e.target.closest&&e.target.closest('[data-key]');if(!k)return;e.preventDefault();if(k.dataset.key==='shift'){EX.shift=!EX.shift;k.classList.toggle('on',EX.shift);return}EX.insert(k.dataset.key)});
EX.kpos=()=>{const k=$('#exK'),v=window.visualViewport,up=v?Math.max(0,window.innerHeight-v.height-v.offsetTop):0;if(k)k.style.bottom=up+'px';
  /* the bar with Check stands above the keys with accents; with a keyboard on the screen it goes back into the page, there is no room for both */
  const on=!!k&&!k.hidden;const put=()=>{if(!on&&EX.down){setTimeout(put,60);return}if(on===!!($('#exK')&&!$('#exK').hidden)){document.body.style.setProperty('--exk',(on?k.offsetHeight:0)+'px');document.body.classList.toggle('exk-kb',on&&up>100)}};put()};
  /* the bar never moves away under a finger: it waits until the button is let go */
for(const [n,v] of [['pointerdown',true],['pointerup',false],['pointercancel',false]])document.addEventListener(n,()=>{EX.down=v},true);
if(window.visualViewport){visualViewport.addEventListener('resize',EX.kpos);visualViewport.addEventListener('scroll',EX.kpos)}
/* drag in "put in order" */
document.addEventListener('pointerdown',e=>{const g=e.target.closest&&e.target.closest('[data-grip]');if(!g)return;e.preventDefault();const n=+g.dataset.grip,li=g.closest('li');li.classList.add('drag');let over=null;
  const mv=ev=>{const t=document.elementFromPoint(ev.clientX,ev.clientY),l=t&&t.closest&&t.closest('[data-ord]');$$('.xorder .over').forEach(q=>q.classList.remove('over'));over=l&&l!==li&&EX.can(+l.dataset.ord)?l:null;if(over)over.classList.add('over')};
  const up=()=>{document.removeEventListener('pointermove',mv);document.removeEventListener('pointerup',up);document.removeEventListener('pointercancel',up);li.classList.remove('drag');if(over)EX.move(n,+over.dataset.ord)};
  document.addEventListener('pointermove',mv);document.addEventListener('pointerup',up);document.addEventListener('pointercancel',up)});
