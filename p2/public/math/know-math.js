// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
'use strict';
/* Knowledge points of the maths book: what differs from the French pages in js/26-know.js. See P4-math-knowledge-design.md.
   Pages: #know (numbers, or the child's weak points), #know:m.mb-6 (one point), #know:<set> and #know:<set>.<n> (practice), #analysis (parent). */
EX.kf = { book: '', unit: '', kind: '', per: 'all', from: '', to: '' };
S.work = { photos: {}, ink: {} }; S.ana = { q: {}, tags: {}, practice: {} };
const kNum = x => Number.isInteger(x) ? x : +x.toFixed(2);
const tagIsSec = t => ((EX.pts || {})[t] || {}).n && EX.pts[t].n.includes('.');
const t1 = (en, zh) => zP(en, zh).replace('\n', ' ');       /* one line, for options and labels */

/* things beside the state of the book: points, photos, analysis */
EX.side = async () => {
  if (EX.ptsOf !== S.bookId) { EX.ptsOf = S.bookId; try { const r = await fetch(`mathbooks/${S.bookId}/points.json`, { cache: 'no-cache' }); EX.pts = r.ok ? (await r.json()).tags : null } catch (e) { EX.pts = null } }
  S.work = { photos: {}, ink: {} }; S.ana = { q: {}, tags: {}, practice: {} }; EX.weak = null; EX.weakAt = 0; EX.K = null;
  if (isP() && !S.kid) return;
  await EX.reSide();
};
EX.reSide = async () => {
  const who = EX.who(), get = async (k, p) => { try { const d = await api(p); if (who === EX.who()) S[k] = k === 'ana' ? Object.assign({ q: {}, tags: {}, practice: {} }, d) : d } catch (e) { } };
  await Promise.all([get('work', '/api/math/work?' + B()), EX.pts ? get('ana', '/api/math/analysis?' + B()) : 0]);
};

/* ---------- routes ---------- */
const kRoute = id => { if (!id) return { v: 'stats' }; if (id.startsWith('m.')) return { v: 'tag', tag: id }; const [rid, n] = id.split('.'); return n === undefined ? { v: 'set', rid } : { v: 'set', rid, n: +n } };
EX.kOpen = async (v, o) => { const id = v === 'tag' ? o.tag : v === 'set' ? o.rid : null; if (S.view.t === 'know' && (S.view.id || null) === id) { EX.K = null; render() } else go('know', id) };
EX.kPart = k => go('know', EX.K.rid + '.' + k);
EX.kNew = async (tag, all) => { const r = await EX.call('POST', '/api/retry' + EX.q(), { tag, all: !!all, book: '' }); EX.weakAt = 0; EX.weak = null; if (r.ok) { if (EX.K) EX.K.d = null; go('know', r.j.id) } else { S.msg = { set: 'know', t: r.j && r.j.error || 'error', err: true }; render(true) } };
const kQ0 = EX.kQ; EX.kQ = (f, o) => kQ0(f, o) + '&subject=math';
EX.page = id => {
  if (!EX.pts) return `<div class="desk"><p class="empty">${isP() ? zI('This book has no knowledge points yet.', '这本书还没有知识点数据。') : 'Nothing here yet.'}</p></div>`;
  if (isP() && !S.kid) return rProgress();
  const key = id || ''; let K = EX.K;
  if (!K || K.key !== key || K.who !== EX.who()) {
    const was = K && K.who === EX.who() ? K : null; K = EX.K = Object.assign({ key, who: EX.who(), d: was && was.d }, kRoute(id)); if (was && K.v === 'set' && was.rid === K.rid) K.s = was.s;
    EX.kLoad(); if (K.n !== undefined) EX.pLoad(K);
  }
  let h = '<div class="desk know">'; const load = '<p class="inst">Loading…</p>';
  h += `<div class="acts kbar">${K.v === 'stats' ? '' : `<button class="btn sm" data-x="know">← ${zI(isP() ? 'All points' : 'My points', '全部知识点')}</button>`}${K.n !== undefined ? `<button class="btn sm" data-x="kset" data-id="${esc(K.rid)}">${zI('Practice set', '重练组')}</button>` + (K.s ? K.s.parts.map((p, i) => `<button class="btn sm xn${p.state === 'closed' ? ' ok' : ''}" data-x="kpart" data-n="${i}" aria-pressed="${i === K.n}"${p.gone ? ' disabled' : ''}>${i + 1}${p.state === 'closed' ? ' ✓' : ''}</button>`).join('') : '') : ''}</div>`;
  if (K.err) h += `<div class="msg err">${esc(K.err)}</div>`;
  if (S.msg && S.msg.set === 'know') { h += `<div class="msg${S.msg.err ? ' err' : ''}">${esc(S.msg.t)}</div>`; S.msg = null }
  if (K.n !== undefined) h += K.p ? EX.pPage(K) : K.err ? '' : load;
  else if (K.v === 'set') h += K.s ? EX.kSet(K.s) : K.err ? '' : load;
  else if (K.v === 'tag') h += K.t ? EX.kTag(K.t) : K.err ? '' : load;
  else h += isP() ? EX.kStats(K.d) : EX.kMine(K.d);
  return h + '</div>';
};

/* ---------- the child's own list on the first page of the book ---------- */
EX.weakLoad = async () => { if (isP() || !EX.pts || EX.weakBusy || Date.now() - EX.weakAt < 60000) return; EX.weakBusy = true; const w = EX.who(); try { const r = await EX.call('GET', EX.kQ({ per: 'all' }, '/api/know')); if (r.ok && w === EX.who()) { const ch = JSON.stringify(r.j) !== JSON.stringify(EX.weak); EX.weak = r.j; EX.weakAt = Date.now(); if (ch && S.view.t === 'home') render(true) } } catch (e) { } EX.weakBusy = false; EX.weakAt = Date.now() };
EX.kLearn = L => L && L.length ? `<div class="klearn"><small>${zI('Learn first', '先学一下')}</small><div class="acts">${L.map(l => `<button class="btn sm" data-go="sec" data-id="${esc(l.m)}">📖 ${esc(l.title)}</button>`).join('')}</div></div>` : '';

/* ---------- numbers (parent) ---------- */
EX.kR = k => k.w || k;
EX.kFilters = () => {
  const f = EX.kf, sel = (k, L) => `<select class="sel" data-kf="${k}" aria-label="${k}">${L.map(([v, t]) => `<option value="${esc(v)}"${f[k] === v ? ' selected' : ''}>${esc(t)}</option>`).join('')}</select>`;
  return `<div class="kfil"><select class="sel" data-kf="subj" aria-label="${t1('Subject', '科目')}"><option value="fr">${t1('French', '法语')}</option><option value="math" selected>${t1('Math', '数学')}</option></select>${sel('unit', [['', t1('All chapters', '全部章节')]].concat(chapterList().map(c => [String(c.n), c.n + '. ' + c.title])))}${sel('per', [['all', t1('All time', '全部时间')], ['7', t1('Last 7 days', '近 7 天')], ['30', t1('Last 30 days', '近 30 天')], ['90', t1('Last 90 days', '近 90 天')], ['own', t1('Choose dates', '自选日期')]])}${f.per === 'own' ? `<input type="date" data-kf="from" value="${f.from}" aria-label="From"> – <input type="date" data-kf="to" value="${f.to}" aria-label="To">` : ''}</div>`;
};
EX.subj = v => { if (v === 'fr') location.href = './#know=' + encodeURIComponent(S.kid || '') };
/* the chapter filter needs the book's name in the question to the server */
const kQ1 = EX.kQ; EX.kQ = (f, o) => kQ1(f.unit ? Object.assign({}, f, { book: EX.xb() }) : Object.assign({}, f, { book: '' }), o);
const wrongOf = x => `${x.wrong} / ${x.done}`;
EX.kTable = (d, ids, sort) => {
  const s = EX.kSort || ['rate', -1], R = t => EX.kR(d.tags[t]), V = { n: t => EX.tag(t).fr, done: t => R(t).done, wrong: t => R(t).wrong, rate: t => R(t).wrong / (R(t).done || 1), last: t => d.tags[t].last }, f = V[s[0]];
  if (sort && !(s[0] === 'rate' && s[1] < 0)) ids = [...ids].sort((a, b) => { const x = f(a), y = f(b); return (x < y ? -1 : x > y ? 1 : 0) * s[1] });
  const th = (k, e, c) => `<th${sort && s[0] === k ? ` aria-sort="${s[1] < 0 ? 'descending' : 'ascending'}"` : ''}>${sort ? `<button data-x="ksort" data-v="${k}">${zI(e, c)}${s[0] === k ? (s[1] < 0 ? ' ↓' : ' ↑') : ''}</button>` : zI(e, c)}</th>`;
  return `<div class="tw"><table class="t ktab"><thead><tr>${th('n', 'Point', '知识点')}${th('rate', 'Wrong %', '错误率')}${th('done', 'Weighted done', '折合题数')}<th>${zI('As main point: wrong / done', '作为主知识点：错 / 做')}</th><th>${zI('As secondary point: wrong / done', '作为次要知识点：错 / 做')}</th><th>${zI('Confirmed by step analysis', '经步骤分析确认')}</th>${th('last', 'Last time', '最近一次')}<th>${zI('Practised again', '重练')}</th></tr></thead><tbody>${ids.map(t => { const k = d.tags[t], r = R(t); return `<tr><td><button class="klink" data-x="ktag" data-t="${t}">${EX.kName(t)}</button>${k.ai ? `<small class="kall">${zI(`section chosen by AI for ${k.ai} of them`, `其中 ${k.ai} 题的小节为 AI 补充`)}</small>` : ''}</td><td>${kPct(r.wrong, r.done)}%</td><td>${kNum(r.done)}</td><td>${wrongOf(k.main)}</td><td>${wrongOf(k.more)}</td><td>${k.conf || '–'}</td><td>${k.last ? shortDate(k.last) : ''}</td><td>${!k.wrong ? '–' : !k.tried ? zI('not yet', '未重练') : `${zI(`${k.right} of ${k.tried} right`, `答对 ${k.right} / ${k.tried}`)}${k.left ? '' : ' ✓ ' + zI('mastered', '已掌握')}`}</td></tr>` }).join('')}</tbody></table></div>`;
};
EX.kStats = d => {
  let h = `<h2>${zI('Knowledge points', '知识点分析')}</h2>${EX.kFilters()}`; if (!d) return h + (EX.K.err ? '' : '<p class="inst">Loading…</p>');
  const T = d.total, rank = d.rank, few = Object.keys(d.tags).filter(t => !tagIsSec(t) && d.tags[t].done && !rank.includes(t)).sort((a, b) => EX.kR(d.tags[b]).done - EX.kR(d.tags[a]).done);
  h += `<div class="ktil">${[[T.done, zI('questions done', '已做题数')], [T.wrong, zI('wrong', '错题数')], [T.done ? kPct(T.wrong, T.done) + '%' : '–', zI('share wrong', '错误率')], [rank.length, zI('points ranked', '参与排名的知识点')]].map(([a, b]) => `<div><b>${a}</b><span>${b}</span></div>`).join('')}</div><p class="inst">${zB('Only the first marking counts, and only answers the site marks by itself. Practice does not change these numbers.', '只算第一次批改、自动判分的题；重练不会改变这里的数字。')}</p>`;
  if (d.again && d.again.length) h += `<div class="panel kagain"><b>${zI('Still wrong after practice: a step analysis is worth it', '重练仍错，建议分析')}</b>${d.again.map(x => `<div class="krow"><span><button class="lnk" data-act="jump" data-q="${esc(x.q)}" data-k="ex">${esc(x.q)}</button><small>${shortDate(x.at)}</small></span>${anaBtn(x.q)}</div>`).join('')}</div>`;
  h += `<div class="kfil"><span>${zI('Weight of a secondary point', '次要知识点的权重')}</span><div class="seg">${[0, .25, .5, .75, 1].map(w => `<button data-act="kweight" data-v="${w}" aria-pressed="${d.weight === w}">${w}</button>`).join('')}</div><span class="inst">${zI('The main point counts 1. One setting for all children.', '主知识点权重为 1。所有孩子共用这个设置。')}</span></div>`;
  h += `<h3 class="chd">${zI('Where the mistakes are', '错误分布')} <small>${zI(`weighted count of at least ${d.min}, top 10; open a chapter to see its sections`, `折合题数至少 ${d.min}，前 10 个；点开章可看各小节`)}</small></h3>${EX.kBars(d, rank)}`;
  h += `<h3 class="chd">${zI('Not a knowledge problem', '计算与审题')} <small>${zI('from the step analysis; not counted for any point', '来自步骤分析，不计入任何知识点')}</small></h3><div class="ktil kslip"><div><b>${d.calc.slip}</b><span>${zI('calculation slips', '计算失误')}</span></div><div><b>${d.calc.misread}</b><span>${zI('question misread', '看错题')}</span></div></div>`;
  h += `<h3 class="chd">${zI('Change over time', '变化趋势')} <small>${zI('share wrong per week, all points', '每周错误率，全部知识点')}</small></h3>${EX.kTrend(d.weeks, d.min)}`;
  if (d.sets.length) h += `<h3 class="chd">${zI('Practice sets', '重练组')}</h3>${EX.kSets(d.sets.slice(0, 5))}${d.sets.length > 5 ? `<details><summary>${zI('Earlier sets', '更早的重练组')} · ${d.sets.length - 5}</summary>${EX.kSets(d.sets.slice(5))}</details>` : ''}`;
  if (rank.length) h += `<h3 class="chd">${zI('All ranked points', '全部排名')}</h3>${EX.kTable(d, rank, true)}`;
  if (few.length) h += `<details><summary>${zI(`Too few questions (weighted count under ${d.min})`, `题数不够（折合不足 ${d.min} 题）`)} · ${few.length}</summary><div class="acts">${few.map(t => `<button class="btn sm" data-x="ktag" data-t="${t}">${EX.kName(t)} · ${kNum(EX.kR(d.tags[t]).done)}</button>`).join('')}</div></details>`;
  if (d.self.n || d.self.wait) h += `<h3 class="chd">${zI('Marked by you (not in the numbers above)', '家长批改的手写题（不计入上面的数字）')}</h3><p class="inst">${zI(`${d.self.n} marked${d.self.n ? `, average ${Math.round(100 * d.self.avg)}%` : ''}; ${d.self.wait} waiting`, `已批 ${d.self.n} 题${d.self.n ? `，平均得分 ${Math.round(100 * d.self.avg)}%` : ''}；待批 ${d.self.wait} 题`)}</p>`;
  return h;
};

/* ---------- one point ---------- */
const qText = q => { const f = exBlock(q); return f ? `<div class="stmt">${blocks(f.b.b, {})}</div>` : '' };
const qFields = q => { const f = exBlock(q); return f ? f.b.parts.filter(p => p.mode === 'auto').flatMap(p => p.fields.map(x => Object.assign({ part: p.part }, x))) : [] };
/* answers by slot; res: slot -> right */
const slotAns = (q, a, res, key) => qFields(q).map((f, i) => { const n = String(i + 1), v = a && a[n], ok = typeof res === 'object' && res ? res[n] : res; return `${f.part ? `(${esc(f.part)}) ` : ''}${f.label ? md(f.label) + (f.label.endsWith('?') ? ' ' : ' = ') : ''}<span class="${ok ? 'kok' : 'kbad2'}">${esc(v || '—')}${v && f.unit === '°' ? '°' : ''}</span>${key && key[n] ? ` <span class="k">${esc(key[n][0])}${f.unit === '°' ? '°' : ''}</span>` : ''}` }).join(' &nbsp; ');
EX.kTag = d => {
  const L = d.items, left = L.filter(i => i.left), can = left.filter(i => i.closed).length, k = d.stat, w = k ? EX.kR(k) : null; let h = `<h2>${EX.kName(d.tag)}</h2>${EX.kLearn(d.learn)}`;
  if (k) h += `<p class="inst">${isP() ? zI(`Main point: ${k.main.wrong} of ${k.main.done} wrong. Secondary point: ${k.more.wrong} of ${k.more.done} wrong. Weighted: ${kPct(w.wrong, w.done)}% wrong. Confirmed by step analysis: ${k.conf}.`, `作为主知识点：做 ${k.main.done} 题，错 ${k.main.wrong} 题。作为次要知识点：做 ${k.more.done} 题，错 ${k.more.wrong} 题。加权错误率 ${kPct(w.wrong, w.done)}%。经步骤分析确认 ${k.conf} 题。`) : `${k.wrong} of ${k.done} questions wrong at the first marking.`} ${L.length && !left.length ? '✓ ' + zI('All of them practised and right.', '错题重练已全部答对。') : ''}</p>`;
  h += `<div class="acts">${can ? `<button class="btn pri" data-x="knew" data-t="${d.tag}">${zI(`Practise these ${Math.min(can, 15)}`, `生成重练组（${Math.min(can, 15)} 题）`)}</button>` : ''}${L.some(i => !i.left && i.closed) ? `<button class="btn" data-x="knew" data-t="${d.tag}" data-all="1">${zI('Practise all of them again', '全部错题再练')}</button>` : ''}</div>`;
  if (left.some(i => !i.closed)) h += `<p class="inst">${zI('Questions of unfinished sets can be practised after the second marking.', '没做完的练习，第二次批改后才能重练其中的错题。')}</p>`;
  if (isP()) {
    const S2 = Object.keys(d.subs || {}).filter(t => d.subs[t].done).sort((a, b) => { const x = EX.kR(d.subs[a]), y = EX.kR(d.subs[b]); return y.wrong / y.done - x.wrong / x.done || y.wrong - x.wrong });
    if (S2.length) h += `<h3 class="chd">${zI('Sections of this chapter', '本章各小节')} <small>${zI('fewer questions each, so read them as a hint', '每节题数较少，仅供参考')}</small></h3>${EX.kTable({ tags: d.subs }, S2, false)}`;
    h += `<h3 class="chd">${zI('Change over time', '变化趋势')}</h3>${EX.kTrend(d.weeks, 5)}`;
  }
  if (L.length) h += `<h3 class="chd">${zI('Wrong questions', '错题清单')} <small>${L.length}</small></h3>`;
  for (const i of L.slice(0, 60)) h += `<div class="kit"><div class="kih"><button class="lnk" data-act="jump" data-q="${esc(i.ex)}" data-k="ex">${esc(i.ex)} →</button> <small>${shortDate(i.at)}${isP() ? ' · ' + (i.more ? zI('secondary point', '次要知识点') : zI('main point', '主知识点')) + (i.conf ? ' · ' + zI('confirmed by step analysis', '经步骤分析确认') : '') : ''}</small></div>${qText(i.ex)}<div class="kans">${slotAns(i.ex, i.mine, i.res, i.key)}</div><small class="kst">${i.left ? i.tried ? zI('practised, still wrong', '重练过，仍未答对') : '' : '✓ ' + zI('practised: right', '重练已答对')}</small>${isP() ? anaBtn(i.ex) : ''}${anaBox(i.ex)}</div>`;
  return h;
};

/* ---------- practice ---------- */
EX.kSet = s => {
  const P = s.parts, nx = P.findIndex(p => !p.gone && p.state !== 'closed'), beg = P.some(p => p.rounds || p.filled); let h = `<h2>${s.due ? '' : zI('Practise again', '重练') + ' · '}${EX.kSName(s)}</h2>${EX.kLearn(s.learn)}`;
  h += s.closed ? `<div class="panel"><b>${EX.kScore(s)}</b></div>` : `<p class="inst">${zI(`${s.n} question${s.n === 1 ? '' : 's'}. The first result is kept; this practice is counted separately.`, `共 ${s.n} 题。原来的成绩不变，重练成绩单独记录。`)}</p>`;
  if (!isP()) h += `<div class="acts">${nx >= 0 ? `<button class="btn pri" data-x="kpart" data-n="${nx}">${beg ? 'Continue' : 'Start'}</button>` : (s.due ? '<a class="btn pri" href="home.html">Back to Home</a>' : '') + `<button class="btn${s.due ? '' : ' pri'}" data-x="know">Back to my points</button>`}</div>`;
  P.forEach((p, i) => {
    if (p.gone) { h += `<p class="inst">${i + 1}. ${zI('This question is no longer in the book.', '这道题已不在书里，已跳过。')}</p>`; return }
    const x = p.items[0] || {}, last = x.right || x.right2; h += `<div class="krow"><span><button class="klink" data-x="kpart" data-n="${i}">${i + 1}. ${esc(p.ex)} →</button><small>${p.state === 'closed' ? (x.right ? '✓ ' + zI('right', '答对') : x.right2 ? '✓ ' + zI('right after correction', '改正后答对') : '✗ ' + zI('still wrong', '仍未答对')) : p.rounds ? zI('to correct', '待改正') : zI('not done yet', '还没做')}</small></span>${isP() && p.state === 'closed' && !last ? `<span class="kadv">${zI('Still wrong after practice: a step analysis is worth it', '重练仍错，建议分析')}</span>${anaBtn(p.ex)}` : ''}</div>`;
  });
  return h;
};
EX.pUrl = (K, act) => `/api/retry/${K.rid}/${K.n}${act ? '/' + act : ''}${EX.q()}`;
/* two devices on the same practice question (as js/20-ex-core.js does it for French): the later save is refused, what was written here is kept and the
   child chooses. {d: answers by slot, at, picked}; the copy that was not chosen stays until the question is finished. */
const pTx = v => String(v == null ? '' : v).trim(), pSame = (a, b) => { const f = o => JSON.stringify(Object.entries(o || {}).map(([k, v]) => [k, pTx(v)]).filter(x => x[1]).sort()); return f(a) === f(b) };
const pKept = {
  m: {}, k: K => `ex-keep|${K.who}|math|${S.bookId}|${K.rid}.${K.n}`,
  get(K) { const k = this.k(K); if (!(k in this.m)) { let v = null; try { v = JSON.parse(localStorage.getItem(k) || 'null') } catch (e) { } this.m[k] = v } return this.m[k] },
  set(K, v) { const k = this.k(K); this.m[k] = v; try { v ? localStorage.setItem(k, JSON.stringify(v)) : localStorage.removeItem(k) } catch (e) { } }
};
EX.pNow = K => { const R = K.p.rounds || []; return K.p.state === 'closed' && R.length ? R[R.length - 1].answers : K.dr };
EX.pDiffer = K => { const k = pKept.get(K), b = EX.pNow(K); return k ? K.p.content.fids.map((f, i) => i + 1).filter(n => pTx(k.d[n]) !== pTx(b[n])) : [] };
EX.pTidy = K => { const k = pKept.get(K); if (k && (k.picked ? K.p.state === 'closed' : !EX.pDiffer(K).some(n => pTx(k.d[n])))) pKept.set(K, null) };
EX.pPend = K => { if (isP() || !K.p || K.p.state === 'closed') return false; const k = pKept.get(K); return !!k && !k.picked };
EX.pChoice = K => {
  const k = !isP() && pKept.get(K), L = k ? EX.pDiffer(K) : [], closed = K.p.state === 'closed'; if (!L.length || (k.picked && closed)) return '';
  if (k.picked) return `<p class="inst">${zI('There is another version of your answers from another device.', '另一台设备上还有一份答案。')} <button class="btn" data-act="kswap">${zI('Use the other version', '换成另一份')}</button></p>`;
  const F = qFields(K.p.id), now = EX.pNow(K), cell = v => `<td>${pTx(v) ? esc(v) : '—'}</td>`, name = n => { const f = F[n - 1] || {}; return (f.part ? `(${esc(f.part)}) ` : '') + (f.label ? md(f.label) : f.part ? '' : zI('Answer', '答案')) };
  return `<div class="panel xtwo" role="alert"><b>${closed ? zI('This question was finished on another device. This is what you wrote here. It is not marked.', '这道题已经在另一台设备上完成。下面是你在这台设备上写的，不计分。') : zI('This question was also changed on another device. Which answers do you want to use?', '这道题在另一台设备上也改过。要用哪一份答案？')}</b>
    <table><thead><tr><th></th><th>${zI('This device', '这台设备')}</th><th>${zI('The other device', '另一台设备')}</th></tr></thead><tbody>${L.map(n => `<tr><th>${name(n)}</th>${cell(k.d[n])}${cell(now[n])}</tr>`).join('')}</tbody></table>
    <div class="acts">${closed ? `<button class="btn" data-act="kseen">${zI('I have seen it', '看过了')}</button>` : `<button class="btn" data-act="kswap">${zI('Use the answers of this device', '用这台设备写的')}</button><button class="btn" data-act="kother">${zI('Use the answers of the other device', '用另一台设备写的')}</button>`}</div>${closed ? '' : `<p class="inst">${zI('The other answers are kept. You can change back until the question is finished.', '另一份会留着，做完之前都可以换回来。')}</p>`}</div>`;
};
EX.pSwap = K => { const k = pKept.get(K), was = Object.assign({}, K.dr); for (const n of EX.pDiffer(K)) K.dr[n] = k.d[n] || ''; pKept.set(K, { d: was, at: k.at, picked: true }); K.msg = ''; K.dirty = true; K.touched = true; EX.pSave(K) };
EX.pLoad = async K => { try { const r = await EX.call('GET', EX.pUrl(K)); if (!r.ok) throw new Error(r.j && r.j.error || 'error'); K.p = r.j; K.dr = Object.assign({}, r.j.draft); EX.pTidy(K) } catch (e) { K.err = e.message } if (EX.K === K) render() };
EX.setVal = (scope, fid, v) => { const K = EX.K; if (!K || !K.p || scope !== `r.${K.rid}.${K.n}` || EX.pPend(K)) return; const n = K.p.content.fids.indexOf(fid) + 1; if (!n) return; K.dr[n] = v; K.dirty = true; K.touched = true; clearTimeout(K.t); K.t = setTimeout(() => EX.pSave(K), 800) };
/* true: taken; 'again': the version the server has is the one this device sent itself (its answer got lost), send again; false: another device was faster */
EX.pTake = (K, r) => { if (r.status === 409 && r.j && r.j.cur) { const c = r.j.cur, mine = Object.assign({}, K.dr); c.content = c.content || K.p.content; if (K.sent && c.state !== 'closed' && (c.rounds || []).length === (K.p.rounds || []).length && pSame(c.draft, K.sent)) { K.p = c; K.sent = null; return 'again' }
  K.p = c; K.dr = Object.assign({}, c.draft); K.dirty = false; K.touched = false; clearTimeout(K.t); K.nConf = (K.nConf || 0) + 1; if (Object.values(mine).some(pTx)) { pKept.set(K, { d: mine, at: Date.now() }); EX.pTidy(K) } K.msg = pKept.get(K) ? '' : 'This question was changed on another device. This is the latest version.'; return false } if (!r.ok) throw new Error(r.j && r.j.error || 'error'); r.j.content = r.j.content || K.p.content; K.p = r.j; K.sent = null; EX.pTidy(K); return true };
EX.pSave = K => { clearTimeout(K.t); if (!K.dirty || isP()) return K.chain || Promise.resolve(); K.dirty = false; S.saving++; return K.chain = (K.chain || Promise.resolve()).then(async () => { const d = Object.assign({}, K.dr); try { const t = EX.pTake(K, await EX.call('PUT', EX.pUrl(K), { v: K.p.v || 0, draft: d })); if (t === 'again') { K.dirty = true; clearTimeout(K.t); K.t = setTimeout(() => EX.pSave(K), 0) } else if (!t && EX.K === K) render(true); else if (/^Not saved/.test(K.msg || '')) { K.msg = ''; const m = EX.K === K && $('#kmsg'); if (m) m.textContent = '' } } catch (e) { K.sent = d; K.dirty = true; K.msg = 'Not saved: ' + e.message; K.t = setTimeout(() => EX.pSave(K), 5000); if (EX.K === K) { const m = $('#kmsg'); if (m) m.textContent = K.msg } } finally { S.saving-- } }) };
EX.pTimeKey = K => `ma|r.${K.rid}.${K.n}`;
EX.pCheck = async () => {
  const K = EX.K; if (K.busy || EX.pPend(K)) return; K.busy = true; K.msg = ''; const c0 = K.nConf;
  try { const why = await inkReady(k => k === `r.${K.rid}.${K.n}`); if (why) throw new Error(why); await EX.pSave(K); K.dirty = false; clearTimeout(K.t); const tk = EX.pTimeKey(K), sec = window.itemTime ? itemTime.get(tk) : undefined, send = () => EX.call('POST', EX.pUrl(K, 'check'), { v: K.p.v || 0, draft: K.dr, sec }); let t = K.nConf === c0 && EX.pTake(K, await send());      /* refused on the way: never check what the other device wrote */
    if (t === 'again') t = EX.pTake(K, await send()); if (t === true) { if (sec) itemTime.took(tk, sec); K.touched = false; K.dr = Object.assign({}, K.p.draft); EX.weakAt = 0; EX.weak = null; const s = await EX.call('GET', '/api/retry/' + K.rid + EX.q()); if (s.ok) K.s = s.j; K.d = null } } catch (e) { K.msg = e.message } finally { K.busy = false }
  if (EX.K === K) render(true);
};
EX.pPage = K => {
  const p = K.p, q = p.id, f = exBlock(q), R = p.rounds || [], closed = p.state === 'closed', scope = `r.${K.rid}.${K.n}`, ed = !closed && !isP(), wr = ed && !EX.pPend(K); if (!f) return '<p class="empty">—</p>';
  const good = r => Object.values(r.res).every(x => x.m >= x.max), last = R[R.length - 1], by = {}; p.content.fids.forEach((id, i) => { by[id] = (closed || isP()) && last && !K.touched ? last.answers[i + 1] : K.dr[i + 1] });
  let h = `<div class="ex" id="q-${esc(q)}"><div class="en">${esc(q)}</div><div class="eb">${EX.pChoice(K)}${qText(q)}${partsHTML(f.b.parts, scope, q, by, null, !wr)}`;
  if (last && !K.touched) h += good(last) ? `<div class="res ok">✓ ${R.length > 1 ? zI('Correct after correction', '改正后答对') : zI('Correct', '答对')}</div>` : `<div class="res bad">✗ ${!closed && Object.values(last.res).every(x => x.m >= x.max || x.note === 'form') ? esc(FORM) : closed ? zI('Still not right. Read the lesson again, or ask a parent.', '仍未答对。') : zI('Not yet. Correct it and check again.', '未答对，待改正。')}</div>`;
  if (R.length > 1) h += `<div class="firstans">${zI('First answer in this practice', '重练第一次的答案')}: ${slotAns(q, R[0].answers, good(R[0]))}</div>`;
  if (p.ans) h += `<div class="keyline"><span class="kl">${zI('Answer', '答案')}</span><span>${isP() ? keyText(S.keys[q]) : qFields(q).map((x, i) => `${x.label ? md(x.label) + ' = ' : ''}${esc((p.ans.key[i] || [''])[0])}${x.unit === '°' ? '°' : ''}`).join('; ')}</span></div>`;
  h += workHTML(scope, ed);
  if (isP() && closed && !good(last)) h += `<p class="kadv">${zI('Still wrong after practice: a step analysis is worth it', '重练仍错，建议分析')}</p>${anaBtn(q)}${anaBox(q)}`;
  h += `<div class="msg" id="kmsg">${esc(K.msg || '')}</div>`;
  let nx = -1; if (K.s) for (let j = 1; j < K.s.parts.length && nx < 0; j++) { const i = (K.n + j) % K.s.parts.length, y = K.s.parts[i]; if (!y.gone && y.state !== 'closed') nx = i }
  h += `<div class="acts">${wr ? `<button class="btn pri" data-act="kcheck">${R.length ? 'Check the correction' : 'Check'}</button>` : ''}${nx >= 0 ? `<button class="btn${closed ? ' pri' : ''}" data-x="kpart" data-n="${nx}">${zI('Next question', '下一题')}</button>` : ''}<button class="btn${closed && nx < 0 ? ' pri' : ''}" data-x="kset" data-id="${esc(K.rid)}">${closed && nx < 0 ? zI('See the result', '看结果') : zI('Back to the set', '回到重练组')}</button></div>`;
  return h + '</div></div>';
};

/* ---------- working: handwriting on the screen and photos of paper ---------- */
const photoUrl = f => `/api/math/work?${B()}&file=${encodeURIComponent(f)}`;
/* key = "<attempt>-<question>" or "r.<set>.<n>"; opt.ink = the page shows the handwriting itself */
function workHTML(key, ed, opt) {
  opt = opt || {}; const L = (S.work.photos || {})[key] || [], ink = !!(S.work.ink || {})[key], first = !!(S.work.ink || {})[key + '.first'], some = ink || L.length; if (isP() && !some && !opt.add) return '';
  if (opt.bare) return `<div class="work bare"><div class="photos">${L.map(p => `<figure><img src="${photoUrl(p.f)}" alt="Photo of the working" loading="lazy" data-act="wzoom">${ed && p.by === 'k' ? `<button class="btn sm${S.confirmDel === p.f ? ' warn' : ''}" data-act="wdel" data-f="${esc(p.f)}">${S.confirmDel === p.f ? 'Tap again to delete' : 'Delete'}</button>` : ''}</figure>`).join('')}${ed && L.length < 4 ? `<label class="btn sm">📷 Add a photo<input type="file" accept="image/*" data-photo="${esc(key)}" hidden></label>` : ''}</div>${S.msg && S.msg.set === 'w' + key ? `<div class="msg err">${esc(S.msg.t)}</div>` : ''}</div>`;  /* the child's exercise page: photos only, the page has its own note and handwriting */
  const open = S.open['w' + key] !== undefined ? S.open['w' + key] : isP() && some; if (!isP() && !ed && !some) return '';
  let h = `<div class="work"><button class="lnk" data-act="wopen" data-k="${esc(key)}" data-v="${open ? 0 : 1}" aria-expanded="${open}">${open ? '▾' : '▸'} ✎ ${isP() ? zI('Working and photos', '过程与草稿照片') : 'Show your working (optional)'}${L.length ? ` · 📷 ${L.length}` : ''}</button>`; if (!open) return h + '</div>';
  if (ed || isP()) h += `<p class="wnote">${isP() ? zB('No names on the photos, please: they may be exported for analysis.', '照片上请不要有孩子的名字：导出分析时会一起带走。') : '<b>Do not write your name on the draft.</b> Write here, or take a photo of your paper.'}</p>`;
  if (!opt.ink && (ed || ink)) h += inkHTML(key, ed, isP() ? zI("Child's handwriting", '孩子的手写') : 'Working (optional)');
  if (isP() && first) h += inkHTML(key + '.first', false, zI('Handwriting at the first marking', '第一次批改时的手写'));
  h += `<div class="photos">${L.map(p => `<figure><img src="${photoUrl(p.f)}" alt="Photo of the working" loading="lazy" data-act="wzoom">${isP() || (ed && p.by === 'k') ? `<button class="btn sm${S.confirmDel === p.f ? ' warn' : ''}" data-act="wdel" data-f="${esc(p.f)}">${S.confirmDel === p.f ? zI('Tap again to delete', '再点一次删除') : zI('Delete', '删除')}</button>` : ''}</figure>`).join('')}${(ed || isP()) && L.length < 4 ? `<label class="btn sm">📷 ${zI('Add a photo', '加照片')}<input type="file" accept="image/*" data-photo="${esc(key)}" hidden></label>` : ''}</div>`;
  if (S.msg && S.msg.set === 'w' + key) h += `<div class="msg${S.msg.err ? ' err' : ''}">${esc(S.msg.t)}</div>`;
  return h + '</div>';
}
/* smaller, and without anything the camera wrote into the file (place, time, device) */
async function cleanPhoto(file) {
  const url = URL.createObjectURL(file), im = new Image(); try { im.src = url; await im.decode() } catch (e) { throw new Error(zP('This photo cannot be opened.', '无法打开这张照片。')) } finally { setTimeout(() => URL.revokeObjectURL(url), 5000) }
  const k = Math.min(1, 2000 / Math.max(im.naturalWidth, im.naturalHeight)), c = document.createElement('canvas'); c.width = Math.round(im.naturalWidth * k); c.height = Math.round(im.naturalHeight * k);
  const g = c.getContext('2d'); g.fillStyle = '#fff'; g.fillRect(0, 0, c.width, c.height); g.drawImage(im, 0, 0, c.width, c.height);
  const b = await new Promise(r => c.toBlob(r, 'image/jpeg', .82)); return stripMeta(new Uint8Array(await b.arrayBuffer()));
}
/* some browsers add an Exif block of their own to a new JPEG: take out every application block except the colour profile */
function stripMeta(a) {
  const out = [a.subarray(0, 2)]; let i = 2;
  while (i + 4 <= a.length && a[i] === 0xFF) { const m = a[i + 1]; if (m === 0xDA) break; const n = 2 + a[i + 2] * 256 + a[i + 3]; if (!((m >= 0xE1 && m <= 0xEF && m !== 0xE2) || m === 0xFE)) out.push(a.subarray(i, i + n)); i += n }
  out.push(a.subarray(i)); return new Blob(out, { type: 'image/jpeg' });
}
async function addPhoto(key, file) {
  const say = e => { S.msg = { set: 'w' + key, t: e, err: true }; render(true) };
  try {
    const b = await cleanPhoto(file);
    if (key.startsWith('new-')) { const q = key.slice(4), at = await api('/api/math/set?' + B(), { method: 'PUT', json: { set: currentSetId() || setOfQ(q).id } }); upsertAttempt(at, [q]); S.open['w' + at.id + '-' + q] = true; key = at.id + '-' + q }
    const r = await fetch(`/api/math/work?${B()}&key=${encodeURIComponent(key)}`, { method: 'POST', body: b, headers: { 'Content-Type': 'image/jpeg' } }), d = await r.json(); if (!r.ok) throw new Error(d.error || 'error'); S.work = d; S.msg = null; render(true);
  } catch (e) { say(e.message) }
}
document.addEventListener('change', e => { const k = e.target.dataset && e.target.dataset.photo; if (k && e.target.files[0]) addPhoto(k, e.target.files[0]) });

/* ---------- step analysis ---------- */
const ANT = { knowledge: ['knowledge point', '知识点错误'], slip: ['calculation slip', '计算失误'], misread: ['question misread', '看错题'], unclear: ['cannot be judged', '无法判断'] }, ANC = { high: ['sure', '把握高'], medium: ['fairly sure', '把握中等'], low: ['unsure', '把握低'] };
const anaLastOf = e => e && (e.last || (e.hist || [])[(e.hist || []).length - 1]);
const firstWrong = q => { const set = setOfQ(q), a = set && attemptsOf(set.id).filter(x => checksOf(x, q)).pop(); return a && (eff(a, q, 0) === 'w' || eff(a, q, 0) === 'p') && qFields(q).length ? a : null };
function anaBtn(q) {
  if (!isP() || !EX.pts) return ''; const e = S.ana.q[q];
  if (e && e.queued) return `<span class="chip fix">${zI('waiting for the export', '已加入分析队列')}</span> <button class="lnk" data-act="anaq" data-q="${esc(q)}" data-v="0">${zI('take out', '移出')}</button>`;
  return `<button class="btn sm" data-act="anaq" data-q="${esc(q)}" data-v="1">🔍 ${anaLastOf(e) ? zI('Analyse again', '重新分析') : zI('Analyse this mistake', '分析这道错题')}</button>${S.msg && S.msg.set === 'ana' + q ? `<div class="msg err">${esc(S.msg.t)}</div>` : ''}`;
}
/* for the child: the kind of mistake in one sentence, once a parent has confirmed it (server: analyse.go) */
const WHY = { slip: 'You know the idea. A calculation went wrong: check each step once more.', misread: 'The question was read too fast. Read it once more and mark what is asked.', knowledge: 'The idea is not clear yet. Learn it first, then try again.' };
function whyBox(l) { return WHY[l.type] ? `<p class="kwhy">${WHY[l.type]}</p>${l.type === 'knowledge' && l.point && EX.pts && EX.pts[l.point] ? `<button class="btn" data-x="ktag" data-t="${esc(l.point)}">Learn first: ${esc(EX.tag(l.point).fr)}</button>` : ''}` : '' }
function anaBox(q) {
  const e = S.ana.q[q], l = anaLastOf(e); if (!l) return ''; const used = !e.undone && l.conf !== 'low' && l.type !== 'unclear';
  let h = `<div class="anabox"><b>${isP() ? zI('Step analysis', '步骤分析') : 'What went wrong'}</b>${l.step ? ` · ${zI('step ' + l.step, '第 ' + l.step + ' 步')}` : ''}`;
  if (isP()) h += ` <span class="chip">${zI(...ANT[l.type])}</span> <span class="chip${l.conf === 'low' ? ' bad' : ''}">${l.src === 'parent' ? zI('set by parent', '家长改判') : zI(...ANC[l.conf])}</span>${l.point ? ` <span class="chip key">${EX.kName(l.point)}</span>` : ''}`;
  const tr = l.tr || {}; if (!isP()) h += whyBox(l); if (l.tr) h += expSeg(); if (l.error) h += `<p>✗ ${t3(l.error, tr.error)}</p>`; if (l.should) h += `<p>→ ${t3(l.should, tr.should)}</p>`;
  if (!isP()) return h + '</div>';
  if (l.note) h += `<p class="wnote">${md(l.note)}</p>`; if ((l.reading || []).length) h += `<details><summary>${zI('What was read in the working', '识别出的过程')}</summary>${l.reading.map(x => `<div>${md(x)}</div>`).join('')}</details>`;
  h += `<p class="wnote">${used ? (l.type === 'knowledge' ? zI('This mistake counts only for the point above.', '这道错题只记到上面的知识点。') : zI('This mistake counts for no point.', '这道错题不记到任何知识点，归入“计算与审题”。')) : zI('The numbers are not changed by this result.', '这个结果没有改变统计。')}</p>`;
  const opt = Object.entries(EX.pts).filter(([, t]) => t.parent).map(([k]) => `<option value="${k}"${k === l.point && l.type === 'knowledge' ? ' selected' : ''}>${esc(lang() === 'en' ? EX.tag(k).fr : EX.tag(k).zh)}</option>`).join('');
  h += `<div class="kfil"><select class="sel" data-anap="${esc(q)}" aria-label="${t1('Change the point', '改知识点')}"><option value="">${t1('Change to…', '改成……')}</option><option value="slip">${t1(...ANT.slip)}</option><option value="misread">${t1(...ANT.misread)}</option>${opt}</select><button class="btn sm" data-act="anau" data-q="${esc(q)}" data-v="${e.undone ? 0 : 1}">${e.undone ? zI('Use it again', '重新采用') : zI('Do not use it', '撤销，不采用')}</button><button class="btn sm" data-act="anas" data-q="${esc(q)}" data-v="${e.share ? 0 : 1}">${e.share ? zI('The child can see it · hide', '孩子可见 · 隐藏') : zI('Show it to the child', '给孩子看')}</button></div>`;
  return h + '</div>';
}
function rAnalysis() {
  if (!S.kid || !EX.pts) return rProgress();
  const E = Object.entries(S.ana.q), Q = E.filter(([, e]) => e.queued).map(([q]) => q), D = E.filter(([, e]) => anaLastOf(e)).sort((a, b) => String(anaLastOf(b[1]).at).localeCompare(anaLastOf(a[1]).at)), r = S.anaR;
  let h = `<div class="desk know"><h2>${zI('Step analysis', '步骤分析')}</h2><p class="inst">${zB('1. Put mistakes in the queue with “Analyse this mistake”. 2. Export the queue and give the zip file to an AI of your choice. 3. Import the result file here.', '1. 在错题旁点“分析这道错题”，加入队列。2. 导出队列，把 zip 交给你用的 AI。3. 把结果文件导入到这里。')}</p>`;
  h += `<div class="panel"><h3 class="chd">${zI('Queue', '队列')} · ${Q.length}</h3>${Q.map(q => `<div class="krow"><span><button class="lnk" data-act="jump" data-q="${esc(q)}" data-k="ex">${esc(q)} →</button></span>${anaBtn(q)}</div>`).join('') || `<p class="inst">${zI('Empty.', '队列是空的。')}</p>`}<div class="acts"><button class="btn pri" data-act="anax"${Q.length && !S.anaBusy ? '' : ' disabled'}>${zI('Export for analysis', '导出待分析')} (${Q.length})</button>${S.ana.online ? `<button class="btn" data-act="anao"${Q.length && !S.anaBusy ? '' : ' disabled'}>${zI('Analyse online (Gemini)', '在线分析（Gemini）')}</button>` : ''}</div><p class="wnote">${zB('The file holds the questions, the official solutions, the answers and the working. It has no name of the child.', '文件里有题目、官方解答、孩子的答案和过程，没有孩子的名字。交出去之前，请看一下草稿照片上有没有写名字。')}</p></div>`;
  h += `<div class="panel"><a href="parent-v2.html"><b>${zI('New page: mark handwritten work too, look at the results before they count', '新页面：手写题也能批改，结果先预览再确认')}</b></a></div><div class="panel"><h3 class="chd">${zI('Import a result', '导入结果')}</h3><div class="acts"><input type="file" id="anaf" accept=".json,.txt,application/json"><button class="btn pri" data-act="anai">${zI('Import', '导入')}</button></div><textarea id="anat" rows="3" placeholder="${t1('or paste the answer here', '也可以把回复直接粘贴到这里')}"></textarea>`;
  if (S.msg && S.msg.set === 'ana') h += `<div class="msg${S.msg.err ? ' err' : ''}">${esc(S.msg.t)}</div>`;
  if (r) h += `<div class="msg">${zP(`${r.done.length} imported, ${r.bad.length} not.`, `导入 ${r.done.length} 题，${r.bad.length} 题有问题。`)}</div>${r.bad.map(b => `<div class="msg err">${b.i}. ${esc(b.q || b.id)}: ${esc(b.why)}</div>`).join('')}`;
  h += `</div><h3 class="chd">${zI('Results', '分析结果')} · ${D.length}</h3>${D.map(([q]) => `<div class="kit"><div class="kih"><button class="lnk" data-act="jump" data-q="${esc(q)}" data-k="ex">${esc(q)} →</button></div>${anaBox(q)}</div>`).join('') || `<p class="inst">${zI('None yet.', '还没有。')}</p>`}`;
  return h + '</div>';
}
/* the answer of the project: a file, or text with a code block around it */
const anaParse = t => { const i = t.indexOf('{'), j = t.lastIndexOf('}'); try { return JSON.parse(t.slice(i, j + 1)) } catch (e) { throw new Error(zP('No readable JSON in it.', '里面没有可以读取的 JSON。')) } };
const anaCall = async (m, b, sub) => { const d = await api('/api/math/analysis' + (sub || '') + '?' + B(), { method: m, json: b }); S.ana.q = d.q; S.ana.online = d.online; if (EX.K) EX.K = null; return d };
document.addEventListener('change', async e => { const q = e.target.dataset && e.target.dataset.anap, v = e.target.value; if (!q || !v) return; try { await anaCall('PATCH', v === 'slip' || v === 'misread' ? { qid: q, type: v } : { qid: q, point: v }) } catch (x) { S.msg = { set: 'ana', t: x.message, err: true } } render(true) });
EX.acts = {
  kcheck: () => EX.pCheck(),
  kswap: () => { EX.pSwap(EX.K); render(true) }, kother: () => { pKept.set(EX.K, Object.assign({}, pKept.get(EX.K), { picked: true })); render(true) }, kseen: () => { pKept.set(EX.K, null); render(true) },
  kweight: async t => { await api('/api/math/weight?' + B(), { method: 'PATCH', json: { more: +t.dataset.v } }); render.keep = true; await EX.kLoad() },
  wopen: t => { S.open['w' + t.dataset.k] = t.dataset.v === '1'; render(true) },
  wzoom: t => zoomFig(t),
  wdel: async t => { if (S.confirmDel !== t.dataset.f) { S.confirmDel = t.dataset.f; render(true); return } S.confirmDel = null; S.work = await api(photoUrl(t.dataset.f), { method: 'DELETE' }); render(true) },
  anaq: async t => { const q = t.dataset.q; S.msg = null; try { await anaCall('POST', { qid: q, on: t.dataset.v === '1' }) } catch (e) { const a = firstWrong(q); if (a) S.open['w' + a.id + '-' + q] = true; S.msg = { set: 'ana' + q, t: e.message.startsWith('There is no working') ? zP(e.message, '这道题还没有过程。请先加一张草稿照片。') : e.message, err: true } } render(true) },
  anau: async t => { await anaCall('PATCH', { qid: t.dataset.q, undone: t.dataset.v === '1' }); render(true) },
  anas: async t => { await anaCall('PATCH', { qid: t.dataset.q, share: t.dataset.v === '1' }); render(true) },
  anai: async () => { const f = $('#anaf').files[0], t = f ? await f.text() : $('#anat').value; S.anaR = null; S.msg = null; try { if (!t.trim()) throw new Error(zP('Choose a file or paste the answer.', '请选择文件，或粘贴回复。')); S.anaR = await anaCall('POST', anaParse(t), '/import') } catch (e) { S.msg = { set: 'ana', t: e.message, err: true } } render(true) },
  anax: async () => { S.anaBusy = true; S.msg = { set: 'ana', t: zP('Preparing the file…', '正在生成文件……') }; render(true); try { await EX.reSide(); const r = await anaExport(); S.msg = { set: 'ana', t: zP(`Saved: ${r.name}`, `已生成：${r.name}`) + (r.pdf ? '' : '\n' + zP('The PDF could not be made in this browser; the JSON file and the pictures are complete. Try Chrome.', '这个浏览器无法生成 PDF；JSON 和图片是完整的。可以换 Chrome 再导出。')) } } catch (e) { S.msg = { set: 'ana', t: e.message, err: true } } S.anaBusy = false; render(true) },
  anao: async () => { S.anaBusy = true; S.anaR = { done: [], bad: [] }; S.msg = null; try { const x = await anaCollect(); for (const q of x.data.questions) { const d = await anaCall('POST', { id: q.id, question: q, images: await Promise.all(q.work.concat(...q.practice.map(p => p.work)).concat(q.figures.map(f => ({ file: f }))).filter(w => w.file).map(w => blobUrl(x.files.get(w.file)))) }, '/online'); S.anaR.done.push(...d.done); S.anaR.bad.push(...d.bad) } } catch (e) { S.msg = { set: 'ana', t: e.message, err: true } } S.anaBusy = false; render(true) }
};
