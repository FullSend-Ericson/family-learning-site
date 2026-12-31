// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* The only file that talks to the server. The fields of every answer are described here and nowhere else;
   tests/contract_test.py compares these descriptions with what the server really sends. */
import { plain } from './text.js';

/** @typedef {'c'|'p'|'w'} Mark */
/** @typedef {{id:string, name:string}} Person */
/** @typedef {{setup:boolean, user:?{role:string, id:string, name:string, lang?:import('./text.js').Lang}, people:Person[], banner?:string}} Me */
/** @typedef {{id:string, name:string, books:?string[], math:Record<string, boolean>}} Kid */
/** @typedef {{n:number, score:number, pct:number, wait:number, self:number}} Acc */
/** @typedef {''|'weak'|'fair'|'good'|'secure'} Grade */
/** @typedef {Acc & {grade:Grade, colour:boolean, made:boolean}} Cell */
/** @typedef {Cell & {s?:string, id:string, t:string, sub?:string, done:boolean, doneN:number, of:number, now?:{unit:string, lesson:string, day:string}, units?:Node[], lessons?:Node[]}} Node */
/** @typedef {{id:string, zh:string, en:string, n:number, wrong:number, pct:number}} Domain */
/** @typedef {Cell & {s:string, doneN:number, of:number, courses:Node[], domains:Domain[]}} Subject */
/** @typedef {{tag:string, no:?string, zh:?string, en:?string, fr:?string, parent:?string, n:number, wrong:number, pct:number, grade:Grade, ranked:boolean,
 *   colour:boolean, againN:number, againWrong:number, better:?boolean, last:string, group:string, seq:string[], s?:string}} Point */
/** @typedef {{s:string, book:string, ex:string, n?:string, set?:string, at:string, day:string, kind:string, check:number, res:string, by:string, sec?:number,
 *   no?:string, page?:string, cause?:string, fixed?:boolean, pt?:number, points:string[], more?:string[]}} Row */
/** @typedef {{s:string, course:string, unit:string, t:string, n:number}} DayUnit */
/** @typedef {Acc & {d:string, again:number, sec:Record<string, number>, what:DayUnit[], rows?:Row[]}} Day */
/** @typedef {{lesson:Node, rows:Row[]}} LessonRows */
/** @typedef {{days:Day[], damaged:number}} Days */
/** @typedef {{rows:Row[], course:string, courseT:string, unit:string, unitT:string, lesson:string, lessonT:string, damaged:number}} QuestionRows */
/** @typedef {{id:string, wrong:number, no:?string, zh:?string, en:?string, fr:?string}} ErrorGroup */
/** @typedef {{points:Point[], wrong:number, unknown:number, groups:ErrorGroup[], causes:Record<string, number>, min:number, damaged:number}} Errors */
/** wrong, can: "book|question|item", newest first; can = those that can be practised, open = how many are not finished yet, taken = in a practice that is not finished, busy = the task of a practice that is not finished
 * @typedef {{tag:string, point:?Point, weeks:{week:string, n:number, pct:number}[], wrong:string[], can:string[], open:number, taken:string[], busy:string, rows:Row[]}} PointRows */
/** doneN, of: exercises of a French lesson, else questions; n, pct: the first answers; before: the point before the practice
 * @typedef {{id:string, s:string, kind:'lesson'|'set'|'retry', b:string, ref:string, title:string, due:string, note:string, at:string, done:boolean, doneN:number, of:number, n?:number, pct?:number, before?:number,
 *   tag?:string, point?:{tag:string, no:?string, zh:?string, en:?string, fr:?string}}} TaskItem */
/** One line of the marking page. state: mark = waits for the parent, cause = the AI found where a wrong answer went wrong and the parent confirms it, ask = marked wrong by the machine, an AI could look for the cause, wait = writing that waits for the AI, look = marked by the child and not looked at, done. check: 1 the first marking, 2 the correction. left: not marked by the child. open: French, the open answers that can be handed to an AI
 * @typedef {{id:string, s:string, book:string, ex:string, set?:string, att?:string, state:'mark'|'cause'|'ask'|'wait'|'look'|'done', res:string, at:string, day:string, no?:string, page?:string, n:number, check:number, left:number, ai?:ItemAi, open?:string[], essay?:{st:string, delf:boolean, total:?number}}} QueueItem */
/** French writing. st: none, queued, sug, done, fail. pts: task, coherence, socio, lexis, grammar, each 0, 1, 3 or 5. rule: short, blank, theme, genre, off = the official rule that lowered the scores (raw: before it). first: the mark of an earlier text
 * @typedef {{score:number, quotes:string[], why:import('./comment.js').Tri}} Criterion */
/** kind: grammar, spelling, accent (open answers only) @typedef {{from:string, to:string, kind?:string, why:import('./comment.js').Tri}} Fix */
/** What an AI says about one open answer of French. verdict: c, p, w, unclear @typedef {{at:string, model?:string, verdict:string, conf:'high'|'medium'|'low', comment:import('./comment.js').Tri, fixes:Fix[], note:string}} OpenSug */
/** The open answers of a finished exercise. key: these answers of this time; can: those with something written. st: none, queued, sug, done, fail
 * @typedef {{key:string, can:string[], items:Record<string, {st:string, why?:string, sug?:OpenSug, mark?:any}>}} Opens */
/** @typedef {{at:string, noScore:boolean, crit?:Record<string, Criterion>, pts?:Record<string, number>, raw?:Record<string, number>, total?:number, rule?:string, needs:{need:string, st:'yes'|'partly'|'no', proof:string}[], fixes:Fix[], comment:import('./comment.js').Tri, note:string}} EssaySug */
/** @typedef {{st:string, key?:string, words:number, need:number, delf:boolean, level?:string, first?:number, sug?:EssaySug, why?:string, pts?:Record<string, number>, total?:number, rule?:string, at?:string, crit?:Record<string, Criterion>, fixes?:Fix[]}} Essay */
/** @typedef {'claude'|'gemini'} AiName */
/** st: queued, sug = a suggestion waits (mark: c, p, w, nothing = it could not tell), fail = three tries. at: of the suggestion
 * @typedef {{st:string, at?:string, src?:string, mark?:string, conf?:string, why?:string}} ItemAi */
/** One run of the AI marking, of all children. state: none, calling, running, offline, stopped, done. why: pass, silent, login, limit, spend, key, version, error. ready: what the clock would hand over for this child
 * @typedef {{state:string, why?:?string, text?:?string, n?:number, done?:number, left?:number, failed?:any[], now?:?string[], at?:string, by?:string, ai?:?AiName, model?:?string, effort?:?string, ready:{mark:number, analyse:number}}} Run */
/** @typedef {{on:boolean, at:string, ai:string, last?:?string}} Schedule */
/** mark: it has passed the self-check for marking; the others only write explanations @typedef {{id:string, name:string, mark:boolean, ai?:AiName}} AiModel */
/** ping: the last test call, said: calling, ok, busy, pass, none. gemini: there is a key on the Mac
 * @typedef {{on:boolean, made?:?string, seen?:?string, last?:?{at:string, n:number, bad:number}, gemini:boolean, geminiSet:{model:string, limit:number, month:string, spent:number}, schedule:Schedule, ping?:?{at:string, said:string}, agree?:Agree, models:AiModel[]}} Agent */
/** @typedef {Record<AiName, {n:number, same:number}>} Agree */
/** A suggestion for one maths answer. verdict: c, p, w, unclear; '' = only the cause was asked for. of: points of the question, names: of the points
 * @typedef {{at:string, src:string, verdict:string, conf:'high'|'medium'|'low', type:string, step:number, point:string, error:import('./comment.js').Tri, should:import('./comment.js').Tri, comment:import('./comment.js').Tri, reading:string[], note:string,
 *   of:string[], names:Record<string, {zh:?string, en:?string}>}} Sug */
/** @typedef {{subjects:Subject[], wait:number, again:Point[], days:Day[], today:string, damaged:number}} Overview */

export class ApiError extends Error {
  /** @param {number} status 0 = the server did not answer @param {string} message @param {any} [more] everything the server said about it */
  constructor(status, message, more) { super(message); this.status = status; this.more = more || {} }
}
/** @param {string} method @param {string} path @param {any} [body] @returns {Promise<any>} */
async function call(method, path, body) {
  let r;
  try {
    const payload = body === undefined ? undefined : JSON.stringify(body, (_, v) => (typeof v === 'string' ? plain(v) : v));
    r = await fetch(path, { method, headers: body === undefined ? {} : { 'Content-Type': 'application/json' }, body: payload });
  } catch (e) { throw new ApiError(0, 'no answer') }
  const j = await r.json().catch(() => null);
  if (!r.ok) {
    if (r.status === 401 && path !== '/api/login' && typeof dispatchEvent === 'function') dispatchEvent(new CustomEvent('parent:unauth'));
    throw new ApiError(r.status, (j && j.error) || 'HTTP ' + r.status, j);
  }
  return j;
}
const q = encodeURIComponent;

/** @returns {Promise<Me>} */
export const getMe = () => call('GET', '/api/me');
/** @param {string} pin */
export const signIn = pin => call('POST', '/api/login', { who: 'parent', pin });
export const signOut = () => call('POST', '/api/logout', {});
/** @returns {Promise<Kid[]>} */
export const getKids = () => call('GET', '/api/kids');
/** @param {string} kid @returns {Promise<Overview>} */
export const getOverview = kid => call('GET', `/api/stats/overview?kid=${q(kid)}`);
/** The answers of one lesson, by time. @param {string} kid @param {string} course @param {string} lesson @returns {Promise<LessonRows>} */
export const getLesson = (kid, course, lesson) => call('GET', `/api/stats/progress?kid=${q(kid)}&course=${q(course)}&lesson=${q(lesson)}`);
/** The answers of one day. @param {string} kid @param {string} d @returns {Promise<Days>} */
export const getDay = (kid, d) => call('GET', `/api/stats/progress?kid=${q(kid)}&by=date&from=${q(d)}&to=${q(d)}`);
/** Every row of these days. @param {string} kid @param {string} from @param {string} to @returns {Promise<Days>} */
export const getRange = (kid, from, to) => call('GET', `/api/stats/progress?kid=${q(kid)}&by=date&from=${q(from)}&to=${q(to)}`);
/** Every answer to one question. @param {string} kid @param {string} s @param {string} book @param {string} ex @returns {Promise<QuestionRows>} */
export const getQuestion = (kid, s, book, ex) => call('GET', `/api/stats/question?kid=${q(kid)}&s=${q(s)}&book=${q(book)}&ex=${q(ex)}`);
/** Every point of a subject, and where the mistakes are. @param {string} kid @param {string} s @returns {Promise<Errors>} */
export const getErrors = (kid, s) => call('GET', `/api/stats/errors?kid=${q(kid)}&s=${q(s)}`);
/** The answers of one point. @param {string} kid @param {string} s @param {string} tag @returns {Promise<PointRows>} */
export const getPoint = (kid, s, tag) => call('GET', `/api/stats/errors?kid=${q(kid)}&s=${q(s)}&tag=${q(tag)}`);
/** The mistakes with one confirmed reason. @param {string} kid @param {string} s @param {string} cause @returns {Promise<{rows:Row[]}>} */
export const getCause = (kid, s, cause) => call('GET', `/api/stats/errors?kid=${q(kid)}&s=${q(s)}&cause=${q(cause)}`);
/** tasks = set by a parent; own = practice without a task: begun by the child, or set on the old page. @param {string} kid @returns {Promise<{tasks:TaskItem[], own:TaskItem[]}>} */
export const getTasks = kid => call('GET', `/api/tasks?kid=${q(kid)}`);
/** Homework: a lesson of French or a set of maths. @param {string} kid @param {{kind:'lesson'|'set', b:string, ref:string, due:string, note:string}} x */
export const setTask = (kid, x) => call('POST', '/api/tasks', { kid, ...x });
/** In place of a point: questions of several points of a subject. @param {string} s */
export const mixed = s => (s === 'ma' ? 'm.mix' : 'mix');
/** Practice of these questions of a point, or of several with mixed(s). @param {string} kid @param {string} tag @param {string[]} items @param {string} due */
export const setPractice = (kid, tag, items, due) => call('POST', '/api/tasks', { kid, kind: 'retry', tag, items, due });
/** Take it back; what the child has done stays. @param {string} kid @param {string} id */
export const dropTask = (kid, id) => call('DELETE', '/api/tasks', { kid, id });
/** Undo that: the same task and practice again. @param {string} kid @param {string} id */
export const taskBack = (kid, id) => call('PATCH', '/api/tasks', { kid, id, back: true });
/** Another day, '' = none. @param {string} kid @param {string} id @param {string} due */
export const taskDue = (kid, id, due) => call('PATCH', '/api/tasks', { kid, id, due });
/* ---------- settings ---------- */
/** @typedef {{id:string, title:string, subject?:string}} BookInfo */
/** @typedef {{n:string, check:number, his:string, key:string, old:string, res:string}} ChangedPlace */
/** One answer that would be marked differently today. key names it together with the present version of the answer; qid: maths only
 * @typedef {{key:string, s:string, book:string, id:string, ex:string, qid?:string, no?:string, page?:string, at:string, day:string, places:ChangedPlace[]}} Changed */
/** @returns {Promise<any[]>} */
export const getBooks = () => call('GET', '/api/books');
/** @returns {Promise<{id:string, title:string}[]>} */
export const getMathBooks = () => call('GET', '/api/math/books');
/** @param {string} name @param {string} pin @returns {Promise<Person>} */
export const addKid = (name, pin) => call('POST', '/api/kids', { name, pin });
/** books null = all of them. @param {string} kid @param {{name?:string, pin?:string, books?:?string[], math?:Record<string, boolean>}} x @returns {Promise<Kid>} */
export const saveKid = (kid, x) => call('PATCH', `/api/kids/${q(kid)}`, x);
/** @param {string} kid */
export const deleteKid = kid => call('DELETE', `/api/kids/${q(kid)}`);
/** @param {string} pin */
export const saveOwnPin = pin => call('PATCH', '/api/parent', { pin });
/** @param {string} kid @returns {Promise<{goals:Record<string, number>}>} */
export const getGoals = kid => call('GET', `/api/goals?kid=${q(kid)}`);
/** @param {string} kid @param {Record<string, number>} goals 0 = none */
export const saveGoals = (kid, goals) => call('PATCH', '/api/goals', { kid, goals });
/** Who checks the French exercises, and whole sets ("on") or one by one. @param {string} kid @returns {Promise<{check:string, sets:string, delf:string}>} */
export const getCheck = kid => call('GET', `/api/ex/settings?kid=${q(kid)}`);
/** @param {string} kid @param {{check?:string, sets?:string}} o */
export const saveCheck = (kid, o) => call('PATCH', `/api/ex/settings?kid=${q(kid)}`, o);
/** Do the solutions of finished questions open by themselves? @param {string} kid @param {string} book @returns {Promise<boolean>} */
export const getAuto = async (kid, book) => !!(await call('GET', `/api/math/state?${at(kid, book)}`)).autoRel;
/** @param {string} kid @param {string} book @param {boolean} autoRel */
export const saveAuto = (kid, book, autoRel) => call('PATCH', `/api/math/settings?${at(kid, book)}`, { autoRel });
/** The weight of the secondary points, for all children. @param {string} book @returns {Promise<{more:number}>} */
export const getWeight = book => call('GET', `/api/math/weight?book=${q(book)}`);
/** @param {string} book @param {number} more */
export const saveWeight = (book, more) => call('PATCH', `/api/math/weight?book=${q(book)}`, { more });
/** @param {string[]} list */
export const savePhrases = list => call('PATCH', '/api/phrases', { list });
/* ---------- marking by an AI ---------- */
/** @returns {Promise<Agent>} */
export const getAgent = () => call('GET', '/api/agent/status');
/** Of the newest 60 suggestions of each AI: how many were taken as they were. @returns {Promise<Agree>} */
export const getAgree = async () => (await call('GET', '/api/agent/status?agree=1')).agree;
/** @returns {Promise<{pass:string}>} shown once */
export const makePass = () => call('POST', '/api/agent/pass', {});
export const dropPass = () => call('DELETE', '/api/agent/pass');
/** Does the Mac answer? The answer comes with getAgent. */
export const pingMac = () => call('POST', '/api/agent/ping', {});
/** @param {Schedule} s */
export const saveSchedule = s => call('PUT', '/api/agent/schedule', { on: s.on, at: s.at, ai: s.ai });
/** @param {{model:string, limit:number}} g limit: US dollars a month */
export const saveGemini = g => call('PUT', '/api/agent/gemini', g);
/** @param {string} kid @returns {Promise<Run>} */
export const getRun = kid => call('GET', `/api/agent/run?kid=${q(kid)}`);
/** A question that was not handed over. why: gone, right, other, empty, damaged (agentrun.go, runIDs) @typedef {{id:string, why:string}} LeftOut */
/** Hand over the answers that are ticked, and call the Mac; without ids: once more what is left of the last time. @param {string} kid @param {AiName} ai @param {string[]} [ids] "book:attempt:question" @param {{model:string, effort:string, kind?:'lesson'|'essay'|'open'}} [how] kind lesson: write the full explanations; open: answers of French exercises, "book|exercise|answer" */
export const startRun = (kid, ai, ids, how) => call('POST', '/api/agent/run', { kid, ai, ...(ids ? { ids, ...how } : { again: true }) });
/** @param {any} r the answer of the server @param {string} qid @param {any} s @returns {Sug} */
function sugOf(r, qid, s) {
  // the main text is Chinese; when there was none the server put the first other language there
  const tri = (/** @type {string} */ k) => { const tr = (s.tr || {})[k] || {}, z = s[k] || ''; return { zh: z === tr.en || z === tr.fr ? '' : z, en: tr.en || '', fr: tr.fr || '' } };
  return { at: s.at, src: s.src === 'claude-code' ? 'claude' : s.src, verdict: s.verdict || '', conf: s.conf || 'low', type: s.type || '', step: s.step || 0, point: s.point || '', error: tri('error'), should: tri('should'), comment: tri('comment'), reading: s.reading || [], note: s.note || '', of: r.of[qid] || [], names: r.points };
}
/** @param {string} kid @param {string} book @param {string} qid */
export const dropSug = (kid, book, qid) => call('POST', `/api/math/ai/drop?${at(kid, book)}`, { items: [{ q: qid }] });
/** An answer of a French book that waits for the parent. check: ai = written by an AI, ask = doubtful in the book. book (in models and gaps) = what stands in the book, when the parent changed it. fixed: belongs to a whole set, cannot be changed alone
 * @typedef {{n:string, text:string, model:string, book?:string}} OpenModel */
/** @typedef {{slot:number, n:string, i:number, of:number, text:string, key:string[], fixed:boolean, opts?:Record<string, string>, book?:string[]}} OpenGap */
/** @typedef {{book:string, title:string, id:string, page:string, no?:string, check:string, inst?:string, passage?:?string, desk?:?string[], checked?:?string, again:boolean, models:OpenModel[], gaps:OpenGap[]}} OpenAnswer */
/** Something is wrong with a question: said by a child or the parent. state: open, fixed, fine = the site is right @typedef {{id:string, at:string, who:string, role:string, book:string, q:string, text:string, state:string, stateAt?:string}} Wrong */
/** @returns {Promise<{items:Wrong[]}>} */
export const getWrong = () => call('GET', '/api/orig/reports');
/** @param {string} id @param {string} state */
export const setWrong = (id, state) => call('PATCH', '/api/orig/reports', { id, state });
/** @returns {Promise<{list:OpenAnswer[]}>} */
export const getOpenAnswers = () => call('GET', '/api/ex/answers');
/** @param {OpenAnswer} x @param {{ok?:true, undo?:true, model?:string, models?:Record<string, string>, key?:Record<string, string[]>}} b */
export const giveAnswer = (x, b) => call('POST', '/api/ex/answers', { ...b, book: x.book, id: x.id });
/** @param {string} kid @returns {Promise<{list:Changed[]}>} */
export const getChanged = kid => call('GET', `/api/keychanges?kid=${q(kid)}&detail=1`);
/** Mark it again with the present answer. @param {string} kid @param {Changed} x */
export const markAgain = (kid, x) => call('POST', '/api/keychanges/remark', { kid, book: x.book, id: x.id, qid: x.qid || '' });
/** @param {string} kid @param {Changed} x */
export const keepOld = (kid, x) => call('POST', '/api/keychanges/keep', { kid, key: x.key });
/** The language of the parent pages. @param {import('./text.js').Lang} lang */
export const saveLang = lang => call('PATCH', '/api/prefs', { lang });

/* ---------- one question ---------- */
/** @param {string} path a file of the site */
async function file(path) {
  let r;
  try { r = await fetch(path, { cache: 'no-cache' }) } catch (e) { throw new ApiError(0, 'no answer') }
  if (!r.ok) throw new ApiError(r.status, 'HTTP ' + r.status);
  return r;
}
/** @param {string} path @returns {Promise<any>} */
export const getJSON = async path => (await file(path)).json();
/** @param {string} path */
export const getText = async path => (await file(path)).text();
/** @param {string} kid @param {string} book */
const at = (kid, book) => `book=${q(book)}&kid=${q(kid)}`;
/** The keys never change while a page is open for a few minutes; the rest is read each time. @param {string} kid @param {string} book @param {string} qid */
export async function getMaths(kid, book, qid) {
  const none = (/** @type {ApiError} */ e) => { if (e.status === 404) return null; throw e };   // no solution, or no points for this book
  const [state, keys, work, solution, analysis] = await Promise.all([call('GET', `/api/math/state?${at(kid, book)}`), call('GET', `/api/math/keys?book=${q(book)}`), call('GET', `/api/math/work?${at(kid, book)}`),
    call('GET', `/api/math/esol?${at(kid, book)}&qid=${q(qid)}`).catch(none), call('GET', `/api/math/analysis?${at(kid, book)}`).catch(none)]);
  return { state, keys, work, solution, analysis: analysis || {} };
}
/** The first marking, with the comment. m null = the mark of the machine again. @param {string} kid @param {string} book @param {string} attempt @param {string} qid @param {?Mark} m @param {import('./comment.js').Tri} note @param {string} was the mark on the screen */
export const markMaths = (kid, book, attempt, qid, m, note, was) => call('POST', `/api/math/mark?${at(kid, book)}`, { attempt, qid, v: m || '', note, both: false, was });
/** The marking of the correction. @param {string} kid @param {string} book @param {string} attempt @param {string} qid @param {?Mark} m @param {string} was */
export const markMathsLater = (kid, book, attempt, qid, m, was) => call('PATCH', `/api/math/attempt?${at(kid, book)}`, { attempt, mark: { qid, round: 1, v: m, was } });
/** One time a set was done: out of the marks, the record stays and can be brought back. @param {string} kid @param {string} book @param {string} attempt */
export const deleteAttempt = (kid, book, attempt) => call('PATCH', `/api/math/attempt?${at(kid, book)}`, { attempt, del: true });
/** @param {string} kid @param {string} book @param {string} attempt */
export const attemptBack = (kid, book, attempt) => call('PATCH', `/api/math/attempt?${at(kid, book)}`, { attempt, undel: true });
/** What the AI says about one answer of the page. a: the attempt, n: which check. st: queued, sug, fail @typedef {{a:string, n:number, st:string, why:string, sug:?Sug}} SheetAi */
/** Everything for the pages of exercises of one book: the records, the handwriting that is there, what the AI says. @param {string} kid @param {string} book @returns {Promise<{state:any, work:any, ai:Record<string, SheetAi>}>} */
export async function getSheet(kid, book) {
  const [state, work, r] = await Promise.all([call('GET', `/api/math/state?${at(kid, book)}`), call('GET', `/api/math/work?${at(kid, book)}`), call('GET', `/api/math/ai?${at(kid, book)}`)]);
  return { state, work, ai: Object.fromEntries(Object.entries(r.q).map(([qid, e]) => [qid, { a: e.a, n: e.n || 0, st: e.auto ? 'queued' : e.sug ? 'sug' : e.fail ? 'fail' : '', why: String(e.fail || ''), sug: e.sug ? sugOf(r, qid, e.sug) : null }])) };
}
/** One decision of the parent. n: which check, was: the mark on the screen, at: of the suggestion that is confirmed with it
 * @typedef {{q:string, n:number, was:string, v:string, note?:import('./comment.js').Tri, at?:string, type?:string, point?:string}} PageItem */
/** The whole page at once: the marks count and the child sees them, with the explanations that are ready. @param {string} kid @param {string} book @param {{attempt:string, items:PageItem[], lessons:Record<string, string>}} x */
export const givePage = (kid, book, x) => call('POST', `/api/math/page?${at(kid, book)}`, x);
/** A PDF that the parent gives the child @typedef {{id:string, title:string, name:string, at:string, hidden:boolean, book:string, href:string}} Report */
/** All maths books, newest first. @param {string} kid @returns {Promise<Report[]>} */
export async function getReports(kid) {
  const l = await Promise.all((await getMathBooks()).map(async (/** @type {any} */ b) => ((await call('GET', `/api/math/state?${at(kid, b.id)}`)).reports || []).map((/** @type {any} */ r) => ({ id: r.id, title: r.title || '', name: r.name, at: r.at, hidden: !!r.hidden, book: b.id, href: `/api/math/report?${at(kid, b.id)}&id=${q(r.id)}` }))));
  return l.flat().sort((a, b) => String(b.at).localeCompare(String(a.at)));
}
/** @param {string} kid @param {string} book @param {File} f @param {string} title */
export async function addReport(kid, book, f, title) {
  let r;
  try { r = await fetch(`/api/math/report?${at(kid, book)}`, { method: 'PUT', body: f, headers: { 'X-Name': q(f.name), 'X-Title': q(title) } }) } catch (e) { throw new ApiError(0, 'no answer') }
  if (!r.ok) throw new ApiError(r.status, 'HTTP ' + r.status);
}
/** @param {string} kid @param {string} book @param {string} id @param {boolean} on */
export const showReport = (kid, book, id, on) => call('PATCH', `/api/math/report?${at(kid, book)}&id=${q(id)}`, { hidden: !on });
/** @param {string} kid @param {string} book @param {string} id */
export const deleteReport = (kid, book, id) => call('DELETE', `/api/math/report?${at(kid, book)}&id=${q(id)}`);
/** The figures of the questions of a book: the original of the book and what the page shows. fit: the overlay of a redrawn one, in percent
 * @param {string} book @returns {Promise<{chapters:{n:number, title:string}[], figs:{id:string, ch:number, redrawn:boolean, fit:number, orig:string, shown:string}[]}>} */
export async function getFigures(book) {
  const [meta, d] = await Promise.all([getJSON(`mathbooks/${book}/book.json`), call('GET', `/api/math/figcheck?book=${q(book)}`)]);
  return { chapters: meta.chapters.map((/** @type {any} */ c) => ({ n: c.n, title: c.title })), figs: meta.chapters.flatMap((/** @type {any} */ c) => Object.entries(c.figs || {}).filter(([id]) => d[id] && !id.startsWith('S')).map(([id, kind]) => ({
    id, ch: c.n, redrawn: d[id].use === 'svg', fit: Math.round(100 * (d[id].f1 || 0)), orig: `/api/math/orig?book=${q(book)}&fid=${q(id)}`, shown: `mathbooks/${book}/fig/${id}.${kind}` }))) };
}
/** The official solutions of the whole set. @param {string} kid @param {string} book @param {string} attempt @param {boolean} open */
export const openSolution = (kid, book, attempt, open) => call('PATCH', `/api/math/attempt?${at(kid, book)}`, { attempt, rel: open });
/** @param {string} kid @param {string} book @param {string} qid @param {boolean} share */
export const openExplain = (kid, book, qid, share) => call('POST', `/api/math/explain?${at(kid, book)}`, { qid, share });
/** The exercise as it is now, and the run that counts when it was done more than once. @param {string} kid @param {string} book @param {string} id */
export async function getFrench(kid, book, id) {
  const [now, first] = await Promise.all([call('GET', `/api/ex/${q(book)}/${q(id)}?kid=${q(kid)}`), call('GET', `/api/report/first?kid=${q(kid)}&book=${q(book)}&id=${q(id)}`)]);
  return { now, first };
}
/** v: the version that is on the screen; the server refuses when another device changed it since. @param {string} kid @param {string} book @param {string} id @param {string} slot @param {boolean} right @param {number} v */
export const rightFrench = (kid, book, id, slot, right, v) => call('PATCH', `/api/ex/${q(book)}/${q(id)}?kid=${q(kid)}`, { slot, right, v });
/** What waits for the parent, what the child marked itself, and what is done. @param {string} kid @returns {Promise<{items:QueueItem[], today:string}>} */
export const getMarking = kid => call('GET', `/api/stats/marking?kid=${q(kid)}`);
/** One part of the first answer to a maths question is right too, or not. @param {string} kid @param {string} book @param {string} attempt @param {string} qid @param {string} fid @param {boolean} right */
export const partMaths = (kid, book, attempt, qid, fid, right) => call('PATCH', `/api/math/attempt?${at(kid, book)}`, { attempt, field: { qid, round: 0, fid, right } });
/** Mark a French exercise that was handed in. right: gaps that are right although the key does not have them. @param {string} kid @param {string} book @param {string} id @param {number} v @param {string[]} right */
export const checkFrench = (kid, book, id, v, right) => call('POST', `/api/ex/${q(book)}/${q(id)}/check?kid=${q(kid)}`, { v, right });
/** The same for open answers: the marks by item, 0, 0.5 or 1. @param {string} kid @param {string} book @param {string} id @param {number} v @param {Record<string, number>} self */
export const markOpen = (kid, book, id, v, self) => call('POST', `/api/ex/${q(book)}/${q(id)}/reveal?kid=${q(kid)}`, { v, self });
/** Change one mark the child gave itself. @param {string} kid @param {string} book @param {string} id @param {string} k @param {number} m @param {number} v @returns {Promise<{v:number}>} */
export const markSelf = (kid, book, id, k, m, v) => call('POST', `/api/ex/${q(book)}/${q(id)}/self?kid=${q(kid)}`, { k, m, v });
/** The parent has looked at a self-marked exercise. @param {string} kid @param {string} book @param {string} id */
export const lookedAt = (kid, book, id) => call('PATCH', '/api/goals', { kid, seen: `${book}|${id}` });
/** The parent's own comments. @returns {Promise<{list:string[]}>} */
export const getPhrases = () => call('GET', '/api/phrases');
/** @param {string} kid @param {string} book @param {string} id @param {import('./comment.js').Tri} note */
export const noteFrench = (kid, book, id, note) => call('POST', `/api/ex/${q(book)}/${q(id)}/comment?kid=${q(kid)}`, note);
/** @param {string} kid @param {string} book @param {string} id */
export const redoFrench = (kid, book, id) => call('POST', `/api/ex/${q(book)}/${q(id)}/redo?kid=${q(kid)}`, {});
/** @param {string} kid @param {string} book @param {any} file the result file, read @returns {Promise<{done:any[], bad:{i:number, id:string, q:string, why:string}[]}>} */
export const importResult = (kid, book, file) => call('POST', `/api/math/ai/import?${at(kid, book)}`, file);
/** The server remembers what was exported; only that can be imported. @param {string} kid @param {string} book @param {string[]} ids "book:attempt:question" */
export const wasExported = (kid, book, ids) => call('POST', `/api/math/ai/export?${at(kid, book)}`, { ids });
/** What the export needs besides the pages. @param {string} kid @param {string} book */
export async function getHandOut(kid, book) {
  const [keys, analysis] = await Promise.all([call('GET', `/api/math/keys?book=${q(book)}`), call('GET', `/api/math/analysis?${at(kid, book)}&tags=all`)]);
  return { keys, analysis };
}
/** The parent's marks for a piece of writing, and the comment; the child sees them then. key: the text that is on the screen. pts null: no score (class work only). @param {string} kid @param {string} book @param {string} id @param {string} key @param {?Record<string, number>} pts @param {import('./comment.js').Tri} comment */
export const giveEssay = (kid, book, id, key, pts, comment) => call('POST', `/api/ex/essay?kid=${q(kid)}`, { book, id, key, pts, comment });
/** All marks of an exercise with open answers at once; the child sees them then. v, key: what is on the screen. sugs: the time of each suggestion that is confirmed with its mark; notes: the sentences the parent changed
 * @param {string} kid @param {{book:string, id:string, v:number, key:string, marks:Record<string, number>, sugs:Record<string, string>, notes:Record<string, import('./comment.js').Tri>, comment?:import('./comment.js').Tri}} x */
export const giveOpen = (kid, x) => call('POST', `/api/ex/open?kid=${q(kid)}`, x);
