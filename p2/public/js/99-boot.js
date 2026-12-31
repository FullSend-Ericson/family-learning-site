// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
window.__exam={S,att,buildPdf,doMark,setAns,render,mark,T,allIds,keyOf,partOf,idsOf,stages,summary};
loadLocal();if(S.view==='X')S.view='R';
if(NAS)nasBoot();else{render();S.ready=initRuntime();if(location.hash==='#marking')openGate()}

/* Test picker for books whose tests carry labels (e.g. Predicted Mock). */
document.addEventListener('change',e=>{const s=e.target&&e.target.closest&&e.target.closest('select[data-tsel]');if(!s)return;S.test=+s.value;S.viewAtt=null;S.cmp={};S.showTr=false;S.active={};S.msg='';if(S.run)S.run=null;render();const o=$('.one');if(o)o.scrollTop=0});
