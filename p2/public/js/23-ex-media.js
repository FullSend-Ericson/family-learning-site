// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
/* Course exercises: audio bar, lesson video, jumps to a time, large pictures. */
EX.dock=(d,pl)=>{const x=EX.cur&&!(S.desk&&S.xtab==='children')&&EX.loaded&&EX.book===S.book?EX.ex(EX.cur):null;if(!x||!x.audio){d.hidden=true;if(!pl.paused)pl.pause();return}
  const src=EX.base()+x.audio;d.hidden=false;$('#docklabel').textContent=zP('Audio','音频','Audio').replace('\n',' ');if(pl.getAttribute('data-src')!==src){pl.setAttribute('data-src',src);pl.src=src}};
EX.seg=(t,end)=>{const pl=$('#player');EX.stopAt=end?end+1:0;const v=$('#exV video');if(v)v.pause();const go=()=>{pl.currentTime=Math.max(0,t-.3);pl.play().catch(()=>{})};if(pl.readyState>=1)go();else{pl.addEventListener('loadedmetadata',go,{once:true});pl.load()}};
$('#player').addEventListener('timeupdate',e=>{if(EX.stopAt&&e.target.currentTime>=EX.stopAt){EX.stopAt=0;e.target.pause()}});
$('#player').addEventListener('seeking',e=>{if(EX.stopAt&&e.target.currentTime>EX.stopAt)EX.stopAt=0});
$('#player').addEventListener('play',()=>{const v=$('#exV video');if(v)v.pause()});
EX.vbtn=(v,t,label)=>`<button class="xv" data-x="vid" data-v="${esc(v)}" data-t="${t}">▶ ${label?`<span lang="fr">${esc(label)}</span> `:''}<em>${fmt(Math.floor(t))}</em></button>`;
/* links of one item, only after the exercise is finished */
EX.refs=(A,I,it)=>{let h='';if(I.audio)h+=I.audio.map(a=>`<button class="xv" data-x="seg" data-t="${a.t}" data-e="${a.end}">🎧 <em>${fmt(Math.floor(a.t))}</em> <span lang="fr">« ${esc(a.quote)} »</span></button>`).join('');
  if(I.video)h+=[].concat(I.video.t).filter((t,i,a)=>!i||Math.abs(t-a[i-1])>=5).slice(0,3).map(t=>EX.vbtn(I.video.id,Math.max(0,t-1),zP('Correction','讲评','Correction').replace('\n',' '))).join('');return h?`<div class="xvids">${h}</div>`:''};
EX.play=(id,t)=>{$('#player').pause();EX.vid={id,t};EX.drawVid()};
EX.drawVid=()=>{const b=$('#exV');if(!b)return;if(!EX.vid){b.innerHTML='';b.hidden=true;b.dataset.v='';return}b.hidden=false;$('#exS').classList.remove('solo');const {id,t}=EX.vid,src=`media/${EX.xb()}/${id}`;
  if(b.dataset.v!==src){b.dataset.v=src;b.innerHTML=`<video controls playsinline preload="none" src="${src}"></video>${EX.vbar?EX.vbar():''}<button class="xclose" data-x="vidclose" aria-label="Close">✕</button>`;const v=b.querySelector('video');if(EX.applyRate)EX.applyRate(v);v.addEventListener('play',()=>{$('#player').pause();if(EX.applyRate)EX.applyRate(v)});v.addEventListener('error',()=>{b.innerHTML=`<div class="msg err">${zI('This video cannot be opened.','这个视频打不开。','Impossible d’ouvrir cette vidéo.')}</div><button class="xclose" data-x="vidclose" aria-label="Close">✕</button>`;b.dataset.v=''})}
  const v=b.querySelector('video');let sought=false;const go=()=>{if(sought)return;sought=true;try{v.currentTime=t}catch(e){}v.play().catch(()=>{})};if(v.readyState>=1)go();else{v.addEventListener('loadedmetadata',go,{once:true});v.addEventListener('canplay',go,{once:true});v.load()}$('#exLw').scrollTop=0};
EX.zoom=src=>{const z=document.createElement('div');z.id='exZ';z.innerHTML=`<img data-x="big" src="${esc(src)}" alt=""><button class="xclose" data-x="unzoom" aria-label="Close">✕</button>`;document.body.appendChild(z);z.addEventListener('click',e=>{if(e.target===z)z.remove()})};
