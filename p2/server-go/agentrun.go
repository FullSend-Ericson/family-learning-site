// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* One run of the AI marking (phase 3, docs/plan-3.md 2 A). A parent clicks, or the clock does: the questions are queued, the Mac is told once, and the page
   can see how far it is and why it stopped. The program on the Mac fetches and hands in by agent.go. Nothing here marks anything.
   Parent: GET /api/agent/run?kid=   {state, why, text, n, done, left, failed, now, at, by, ai; ready: what the clock would hand over (with kid)}
           POST /api/agent/run {kid, ai, model, effort, ids, kind}   answers {n, before: still to do from the time before, skipped: [{id, why}]}, refused {error, code, skipped}, see runIDs   kind "lesson": explanations (lesson.go), "essay": French writing (essay.go), "open": open answers of French exercises (exopen.go), else marking; the questions a parent ticked, never others; {kid, ai, again: true}: what is left of the run, moved to the chosen AI. Clicked twice, nothing is added twice
           POST /api/agent/ping   does the Mac answer? See GET /api/agent/status: ping {at, said: calling|ok|busy|pass|none}
           PUT /api/agent/schedule {on, at: "20:00", ai}     PUT /api/agent/gemini {model, limit}   limit: US dollars a month
   Program: POST /api/agent/state {now: [ids]} | {stop: login|limit|spend|key|version|error, text, ai} | {gemini: true} | {spent: {month, usd}}
   state: none, calling, running, offline (no answer from the Mac), stopped (why: pass, silent, or what the program said), done
   data/agent.json: run {id, at, by, ai, refs: ["kid|book|question"], state, why, text, now, sign}, schedule {on, at, ai, last}. An older program ignores them.
   In the queue (suggest/<book>.json) a question has "ai": which AI it is for. */

import (
	"bufio"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	wakeWait   = 10 * time.Second // no answer after this: the page says the Mac cannot be reached
	runSilent  = 35 * time.Minute // longer than one batch may take on the Mac (25 min)
	runTries   = 3                // a question that failed so often is the parent's
	runFailMax = 50
)

var (
	macAddr  = env("MAC_WAKE", "")       // address:port of the computer that marks with AI; empty: none
	wakeGo   = func(f func()) { go f() } // tests run it at once
	reClock  = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	stopWhy  = map[string]bool{"login": true, "limit": true, "spend": true, "key": true, "version": true, "error": true}
	agentAIs = map[string]bool{"claude": true, "gemini": true}
)

// agentModels: the subscription models a parent can choose (Claude via claude -p, Gemini via agy -p). mark: passed mark_check.py (D-065).
// The first one is MODEL of pipeline/mark_sync.py; mark_program_test compares the Claude list.
var agentModels = A{M{"id": agentModel, "name": "Claude Opus 5.6", "mark": true}, M{"id": "claude-fable-5-2", "name": "Claude Fable 5.2", "mark": false},
	M{"id": "claude-sonnet-5-6", "name": "Claude Sonnet 5.6", "mark": false}, M{"id": "claude-haiku-5-5", "name": "Claude Haiku 5.5", "mark": false},
	M{"id": "gemini-4-neon", "name": "Gemini Neon", "ai": "gemini", "mark": true},
	M{"id": "gemini-4-carbon", "name": "Gemini Carbon", "ai": "gemini", "mark": false}}

const agentModel = "claude-opus-5-6"

var agentEfforts = map[string]bool{"medium": true, "high": true, "xhigh": true}

func isSubGemini(model string) bool {
	for _, v := range agentModels {
		if m := asM(v); m["id"] == model && m["ai"] == "gemini" {
			return true
		}
	}
	return false
}

// modelOf: what a parent chose; nothing chosen (an older page, the clock) = the tested Claude model at its usual level.
func modelOf(x M, lesson bool, wantAI string) (model, effort string, status int, msg string) {
	model, effort = jsStrOr(x["model"], agentModel), jsStrOr(x["effort"], "")
	if effort != "" && !agentEfforts[effort] {
		return "", "", 400, "no such level"
	}
	for _, v := range agentModels {
		if m := asM(v); m["id"] == model {
			mai := jsStrOr(m["ai"], "claude")
			if wantAI != "" && mai != wantAI {
				return "", "", 400, "model does not match AI"
			}
			if !lesson && m["mark"] != true {
				return "", "", 409, "this model has not passed the self-check for marking"
			}
			return model, effort, 0, ""
		}
	}
	return "", "", 400, "no such model"
}

/* ---------- telling the Mac ---------- */

// wakeWord is the line sent to the Mac: a time and a proof that the sender knows the hash of the pass. Neither the pass nor the hash is in it, and it is no command.
func wakeWord(hash string, at time.Time) string {
	t := strconv.FormatInt(at.Unix(), 10)
	h := hmac.New(sha256.New, []byte(hash))
	h.Write([]byte("cpe-mark 1 " + t))
	return "cpe-mark 1 " + t + " " + hex.EncodeToString(h.Sum(nil))
}

// wakeOK is what the program on the Mac checks: the proof is right and not older than five minutes.
func wakeOK(line, hash string, now time.Time) bool {
	f := strings.Fields(line)
	if len(f) != 4 {
		return false
	}
	t, err := strconv.ParseInt(f[2], 10, 64)
	if err != nil {
		return false
	}
	d := now.Sub(time.Unix(t, 0))
	return d < 5*time.Minute && d > -5*time.Minute && hmac.Equal([]byte(strings.Join(f, " ")), []byte(wakeWord(hash, time.Unix(t, 0))))
}

// callMac: ok = the program was started, busy = it is marking already, pass = it does not know this site's pass, "" = no answer.
func callMac(hash string) string {
	c, err := net.DialTimeout("tcp", macAddr, wakeWait)
	if err != nil {
		return ""
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(wakeWait))
	if _, err = c.Write([]byte(wakeWord(hash, time.Now()) + "\n")); err != nil {
		return ""
	}
	s, _ := bufio.NewReader(c).ReadString('\n')
	switch s = strings.TrimSpace(s); s {
	case "ok", "busy", "pass":
		return s
	}
	return ""
}

// wake calls the Mac without the global lock and then writes down what it answered.
func wake(id any, hash string) {
	said := callMac(hash)
	mu.Lock()
	defer mu.Unlock()
	defer func() {
		if e := recover(); e != nil {
			log.Println("marking run, the answer of the Mac is not stored:", e)
		}
	}()
	cfg := readM(agentFile())
	run := asM(cfg["run"])
	if run == nil || !jsEq(run["id"], id) || run["state"] != "calling" { // a newer run, or the program was faster
		return
	}
	switch said {
	case "ok", "busy":
		run["state"], run["sign"] = "running", isoNow()
	case "pass":
		run["state"], run["why"] = "stopped", "pass"
	default:
		run["state"] = "offline"
	}
	writeJ(agentFile(), cfg)
}

// pingRun calls the Mac without any work: is everything in place?
func pingRun(c *Ctx, cfg M) {
	hash, at := jsStrOr(cfg["hash"], ""), isoNow()
	if hash == "" {
		errMsg(c, 409, "no pass for the Mac")
		return
	}
	cfg["ping"] = M{"at": at, "said": "calling"}
	writeJ(agentFile(), cfg)
	wakeGo(func() {
		said := callMac(hash)
		mu.Lock()
		defer mu.Unlock()
		defer func() {
			if e := recover(); e != nil {
				log.Println("test call, the answer of the Mac is not stored:", e)
			}
		}()
		cfg := readM(agentFile())
		if p := asM(cfg["ping"]); p != nil && jsEq(p["at"], at) {
			if p["said"] = said; said == "" {
				p["said"] = "none"
			}
			writeJ(agentFile(), cfg)
		}
	})
	send(c, 200, M{"ok": true}, nil)
}

func pingView(cfg M) M {
	p := asM(cfg["ping"])
	if p != nil && p["said"] == "calling" && older(p["at"], 3*wakeWait) {
		p["said"] = "none"
	}
	return p
}

/* ---------- what is handed over ---------- */

type runQ struct {
	kid, book, qid, att, task string
	n                         int // the check: 0 = the first answer, else a correction (markCheck)
}

func (q runQ) ref() string { return q.kid + "|" + q.book + "|" + q.qid }

// runPick: what an AI should look at (docs/plan-3.md 2): everything that waits for a mark; what the machine marked wrong when there is working to look at.
// Not: marked or analysed already, a suggestion waits or was not wanted, given up after three tries. What is queued already always belongs to it.
func runPick(kid string) []runQ {
	l := []runQ{}
	for _, bk := range mathKnowBooks() {
		id := strings.TrimPrefix(bk, mathPre)
		st := load(kid, id)
		if len(asA(st["attempts"])) == 0 {
			continue
		}
		s, an, photos := sugLoad(kid, id), anaLoad(kid, id), workList(kid, id)
		for _, av := range asA(st["attempts"]) {
			a := asM(av)
			if a == nil || truthy(a["deleted"]) || len(asA(a["rounds"])) == 0 {
				continue
			}
			for qid := range asM(asM(asA(a["rounds"])[0])["q"]) {
				f, task := markable(kid, id, qid, st)
				if f == nil || task == "" || !jsEq(f["id"], a["id"]) {
					continue
				}
				q := runQ{kid, id, qid, jsStr(a["id"]), task, markCheck(a, qid)}
				if e := asM(s[qid]); otherTime(e, a["id"]) {
					continue
				} else if sugFor(e, a, qid) {
					if truthy(e["auto"]) {
						l = append(l, q)
						continue
					}
					if e["sug"] != nil || e["drop"] != nil || jsNumOr0(e["tries"]) >= runTries {
						continue
					}
				}
				if task == "analyse" {
					key, x := q.att+"-"+qid, asM(an[qid])
					work := !inkEmpty(kid, id, key) || !inkEmpty(kid, id, key+".first") || len(photos[key]) > 0
					if !work || asM(a["marks"])[qid+"|0"] != nil || (jsEq(x["a"], q.att) && len(asA(x["hist"])) > 0) {
						continue
					}
				}
				l = append(l, q)
			}
		}
	}
	sort.Slice(l, func(i, j int) bool { return l[i].ref() < l[j].ref() })
	return l
}

// runIDs: questions a parent ticked, "book:attempt:question"; asking again after three tries or for a new suggestion is allowed here.
// skipped: the others with the reason, the rest is handed over all the same. gone = not handed in or deleted, right = right already,
// other = another time of the same question is with an AI or its suggestion waits, empty = nothing written, no photo and no answer, damaged = the handwriting cannot be read.
func runIDs(kid string, ids A) (l []runQ, skipped A) {
	st, sug, now := map[string]M{}, map[string]M{}, map[string]string{}
	skipped = A{}
	for _, v := range ids {
		s := jsStrOr(v, "")
		skip := func(why string) { skipped = append(skipped, M{"id": short(s, 120), "why": why}) }
		id, _, _ := strings.Cut(s, ":")
		att, qid, ok := anaID(id, s)
		if !ok || !reBookRef.MatchString(id) || knowBook(mathPre+id) == nil {
			skip("gone")
			continue
		}
		if st[id] == nil {
			st[id], sug[id] = load(kid, id), sugLoad(kid, id)
		}
		a, task := markableAt(id, qid, st[id], att)
		k := id + ":" + qid
		if a == nil {
			skip("gone")
		} else if task == "" {
			skip("right")
		} else if otherTime(asM(sug[id][qid]), att) || (now[k] != "" && now[k] != att) {
			skip("other")
		} else if why := noWork(kid, id, a, qid, task); why != "" {
			skip(why)
		} else if now[k] == "" {
			now[k] = att
			l = append(l, runQ{kid, id, qid, att, task, markCheck(a, qid)})
		}
	}
	return
}

// noWork: is there anything an AI could look at? "" = yes. A board that cannot be read keeps only its own question back.
func noWork(kid, id string, a M, qid, task string) (why string) {
	defer func() {
		if e := recover(); e != nil {
			d, ok := e.(damaged)
			if !ok {
				panic(e)
			}
			log.Println("marking run, question left out:", d)
			why = "damaged"
		}
	}()
	work, ans := workOf(kid, id, a, qid, markCheck(a, qid), task)
	if len(work) > 0 {
		return ""
	}
	for _, v := range ans {
		for _, x := range asM(asM(v)["ans"]) {
			if s, text := x.(string); (text && strings.TrimSpace(s) != "") || (!text && truthy(x)) {
				return ""
			}
		}
	}
	return "empty"
}

// runQueue puts the questions into the queue. A question that is there keeps its place; its AI, model and effort change only when move is set.
func runQueue(l []runQ, ai, model, effort string, move bool) {
	files := map[[2]string]M{}
	for _, q := range l {
		k := [2]string{q.kid, q.book}
		if files[k] == nil {
			files[k] = sugLoad(q.kid, q.book)
		}
		s := files[k]
		e := asM(s[q.qid])
		if e == nil || !jsEq(e["a"], q.att) || int(jsNumOr0(e["n"])) != q.n {
			if e = (M{"a": q.att}); q.n > 0 {
				e["n"] = q.n
			}
			s[q.qid] = e
		}
		if truthy(e["auto"]) && !move {
			continue
		}
		e["ai"] = ai
		if model != "" {
			e["model"], e["effort"] = model, effort
		} else {
			delete(e, "model")
			delete(e, "effort")
		}
		if !truthy(e["auto"]) {
			e["task"], e["auto"] = q.task, isoNow()
			delete(e, "tries")
			delete(e, "fail")
		}
	}
	for k, s := range files {
		writeJ(sugFile(k[0], k[1]), s)
	}
}

// itemAIOf derives the AI assigned to a queued entry, falling back to its model when "ai" is absent (legacy open entries).
func itemAIOf(e M, fallback string) string {
	if ai := jsStrOr(e["ai"], ""); ai != "" {
		return ai
	}
	if model := jsStrOr(e["model"], ""); model != "" {
		if isSubGemini(model) {
			return "gemini"
		}
		return "claude"
	}
	return fallback
}

// safeCallM runs fn and catches damaged-file panics so one corrupt record never breaks the other child's run.
func safeCallM(what string, fn func() M) (o M) {
	defer func() {
		if e := recover(); e != nil {
			if _, ok := e.(damaged); !ok {
				panic(e)
			}
			log.Println(what, "left out (damaged):", e)
			o = M{}
		}
	}()
	return fn()
}

func safeSugLoad(kid, book string) M {
	return safeCallM("sugLoad "+kid+"/"+book, func() M { return sugLoad(kid, book) })
}
func safeLessonLoad(kid, book string) M {
	return safeCallM("lessonLoad "+kid+"/"+book, func() M { return lessonLoad(kid, book) })
}
func safeEssayLoad(kid, book, id string) M {
	return safeCallM("essayLoad "+kid+"/"+book+"/"+id, func() M { return essayLoad(kid, book, id) })
}
func safeOpenLoad(kid, book, ex string) M {
	return safeCallM("openLoad "+kid+"/"+book+"/"+ex, func() M { return openLoad(kid, book, ex) })
}

// runMove gives what is left of a run to another AI (and updates model/effort so the Mac really switches).
func runMove(run M, ai, model, effort string) {
	sugFiles := map[[2]string]M{}
	lesFiles := map[[2]string]M{}
	openFiles := map[[3]string]M{}
	for _, r := range strList(run["refs"]) {
		p := strings.SplitN(r, "|", 3)
		if len(p) != 3 || findKid(p[0]) == nil {
			continue
		}
		if strings.HasSuffix(r, essayRef) { // French writing: always Claude (D-062)
			continue
		}
		if q, ok := strings.CutSuffix(p[2], lessonRef); ok {
			k := [2]string{p[0], p[1]}
			if lesFiles[k] == nil {
				lesFiles[k] = safeLessonLoad(p[0], p[1])
			}
			if e := asM(lesFiles[k][q]); truthy(e["auto"]) && (ai == "claude" || isSubGemini(model)) {
				e["ai"] = ai
				if model != "" {
					e["model"], e["effort"] = model, effort
				} else {
					delete(e, "model")
					delete(e, "effort")
				}
			}
			continue
		}
		if ek, ok := strings.CutSuffix(p[2], openRef); ok {
			ex, n, _ := strings.Cut(ek, "~")
			k := [3]string{p[0], p[1], ex}
			if openFiles[k] == nil {
				openFiles[k] = safeOpenLoad(p[0], p[1], ex)
			}
			if e := asM(asM(openFiles[k]["items"])[n]); truthy(e["auto"]) && (ai == "claude" || isSubGemini(model)) {
				e["ai"] = ai
				if model != "" {
					e["model"], e["effort"] = model, effort
				} else {
					delete(e, "model")
					delete(e, "effort")
				}
			}
			continue
		}
		k := [2]string{p[0], p[1]}
		if sugFiles[k] == nil {
			sugFiles[k] = safeSugLoad(p[0], p[1])
		}
		if e := asM(sugFiles[k][p[2]]); truthy(e["auto"]) {
			e["ai"] = ai
			if model != "" {
				e["model"], e["effort"] = model, effort
			} else {
				delete(e, "model")
				delete(e, "effort")
			}
		}
	}
	for k, s := range sugFiles {
		if len(s) > 0 {
			writeJ(sugFile(k[0], k[1]), s)
		}
	}
	for k, s := range lesFiles {
		if len(s) > 0 {
			writeJ(lessonIndex(k[0], k[1]), s)
		}
	}
	for k, s := range openFiles {
		if len(s) > 0 {
			writeJ(openFile(k[0], k[1], k[2]), s)
		}
	}
}

// runAllLesson reports whether every still-queued ref in run is a lesson explanation.
func runAllLesson(run M) bool {
	refs := strList(run["refs"])
	if len(refs) == 0 {
		return false
	}
	lesFiles, sugFiles, openFiles := map[[2]string]M{}, map[[2]string]M{}, map[[3]string]M{}
	found := false
	for _, r := range refs {
		p := strings.SplitN(r, "|", 3)
		if len(p) != 3 || findKid(p[0]) == nil {
			continue
		}
		if id, ok := strings.CutSuffix(p[2], essayRef); ok {
			if truthy(safeEssayLoad(p[0], p[1], id)["auto"]) {
				return false
			}
			continue
		}
		if q, ok := strings.CutSuffix(p[2], lessonRef); ok {
			k := [2]string{p[0], p[1]}
			if lesFiles[k] == nil {
				lesFiles[k] = safeLessonLoad(p[0], p[1])
			}
			if e := asM(lesFiles[k][q]); truthy(e["auto"]) {
				found = true
			}
			continue
		}
		if ek, ok := strings.CutSuffix(p[2], openRef); ok {
			ex, n, _ := strings.Cut(ek, "~")
			k := [3]string{p[0], p[1], ex}
			if openFiles[k] == nil {
				openFiles[k] = safeOpenLoad(p[0], p[1], ex)
			}
			if e := asM(asM(openFiles[k]["items"])[n]); truthy(e["auto"]) {
				return false
			}
			continue
		}
		k := [2]string{p[0], p[1]}
		if sugFiles[k] == nil {
			sugFiles[k] = safeSugLoad(p[0], p[1])
		}
		if e := asM(sugFiles[k][p[2]]); truthy(e["auto"]) {
			return false
		}
	}
	return found
}

// runAllEssay reports whether every still-queued ref in run is a French writing essay.
func runAllEssay(run M) bool {
	found := false
	files := map[string]M{}
	for _, r := range strList(run["refs"]) {
		p := strings.SplitN(r, "|", 3)
		if len(p) != 3 || findKid(p[0]) == nil {
			continue
		}
		if id, ok := strings.CutSuffix(p[2], essayRef); ok {
			if truthy(safeEssayLoad(p[0], p[1], id)["auto"]) {
				found = true
			}
			continue
		}
		if q, ok := strings.CutSuffix(p[2], lessonRef); ok {
			k := p[0] + "|" + p[1] + lessonRef
			if files[k] == nil {
				files[k] = safeLessonLoad(p[0], p[1])
			}
			if truthy(asM(files[k][q])["auto"]) {
				return false
			}
			continue
		}
		if ek, ok := strings.CutSuffix(p[2], openRef); ok {
			ex, n, _ := strings.Cut(ek, "~")
			k := p[0] + "|" + p[1] + "|" + ex + openRef
			if files[k] == nil {
				files[k] = safeOpenLoad(p[0], p[1], ex)
			}
			if truthy(asM(asM(files[k]["items"])[n])["auto"]) {
				return false
			}
			continue
		}
		k := p[0] + "|" + p[1]
		if files[k] == nil {
			files[k] = safeSugLoad(p[0], p[1])
		}
		if truthy(asM(files[k][p[2]])["auto"]) {
			return false
		}
	}
	return found
}

// runHasSug reports whether run still contains at least one queued math marking/analyse item.
func runHasSug(run M) bool {
	files := map[string]M{}
	for _, r := range strList(run["refs"]) {
		p := strings.SplitN(r, "|", 3)
		if len(p) != 3 || findKid(p[0]) == nil {
			continue
		}
		if strings.HasSuffix(p[2], essayRef) || strings.HasSuffix(p[2], lessonRef) || strings.HasSuffix(p[2], openRef) {
			continue
		}
		k := p[0] + "|" + p[1]
		if files[k] == nil {
			files[k] = safeSugLoad(p[0], p[1])
		}
		if truthy(asM(files[k][p[2]])["auto"]) {
			return true
		}
	}
	return false
}

/* ---------- the run ---------- */

// clearAttemptQueue removes queued (auto) lesson and marking entries tied to a deleted attempt.
func clearAttemptQueue(kid, book string, attID any) {
	ls := lessonLoad(kid, book)
	lChanged := false
	for _, v := range ls {
		if e := asM(v); truthy(e["auto"]) && jsEq(e["a"], attID) {
			delete(e, "auto")
			lChanged = true
		}
	}
	if lChanged {
		writeJ(lessonIndex(kid, book), ls)
	}
	sg := sugLoad(kid, book)
	sChanged := false
	for _, v := range sg {
		if e := asM(v); truthy(e["auto"]) && jsEq(e["a"], attID) {
			delete(e, "auto")
			sChanged = true
		}
	}
	if sChanged {
		writeJ(sugFile(kid, book), sg)
	}
}

// clearExQueue removes queued (auto) flags on French essay/open records when an exercise is redone.
func clearExQueue(kid, book, ex string) {
	if es := safeEssayLoad(kid, book, ex); truthy(es["auto"]) {
		delete(es, "auto")
		writeJ(essayFile(kid, book, ex), es)
	}
	if op := safeOpenLoad(kid, book, ex); len(asM(op["items"])) > 0 {
		changed := false
		for _, v := range asM(op["items"]) {
			if e := asM(v); truthy(e["auto"]) {
				delete(e, "auto")
				changed = true
			}
		}
		if changed {
			writeJ(openFile(kid, book, ex), op)
		}
	}
}

// clearSugForMark removes a queued AI suggestion entry when a parent marks a math question manually.
func clearSugForMark(kid, book string, attID any, qid string, right bool) {
	s := safeSugLoad(kid, book)
	e := asM(s[qid])
	if e == nil || !jsEq(e["a"], attID) {
		return
	}
	if truthy(e["auto"]) && (jsEq(e["task"], "mark") || right) {
		delete(s, qid)
		writeJ(sugFile(kid, book), s)
	}
}

// safeLoadState loads a child's math state once into cache; returns nil when the file is damaged.
func safeLoadState(kid, book string, cache map[string]M) M {
	sk := kid + "|" + book
	if st, ok := cache[sk]; ok {
		return st
	}
	var st M
	func() {
		defer func() {
			if e := recover(); e != nil {
				if _, ok := e.(damaged); !ok {
					panic(e)
				}
				st = nil
			}
		}()
		st = load(kid, book)
	}()
	cache[sk] = st
	return st
}

// runAllOnAI reports whether every still-queued ref in run is already assigned to ai.
func runAllOnAI(run M, ai string) bool {
	files, states := map[string]M{}, map[string]M{}
	runAI := jsStrOr(run["ai"], "")
	found := false
	for _, r := range strList(run["refs"]) {
		p := strings.SplitN(r, "|", 3)
		if len(p) != 3 || findKid(p[0]) == nil {
			continue
		}
		if id, ok := strings.CutSuffix(p[2], essayRef); ok {
			if truthy(safeEssayLoad(p[0], p[1], id)["auto"]) {
				found = true
				if ai != "claude" {
					return false
				}
			}
			continue
		}
		k, read := p[0]+"|"+p[1], safeSugLoad
		q, lesson := strings.CutSuffix(p[2], lessonRef)
		if lesson {
			k, read = k+lessonRef, safeLessonLoad
		}
		ek, open := strings.CutSuffix(q, openRef)
		var e M
		if open {
			ex, n, _ := strings.Cut(ek, "~")
			of := k + "|" + ex + openRef
			if files[of] == nil {
				files[of] = safeOpenLoad(p[0], p[1], ex)
			}
			e = asM(asM(files[of]["items"])[n])
		} else {
			if files[k] == nil {
				files[k] = read(p[0], p[1])
			}
			e = asM(files[k][q])
			if truthy(e["auto"]) {
				if st := safeLoadState(p[0], p[1], states); st != nil && attemptOf(st, e["a"]) == nil {
					continue
				}
			}
		}
		if !truthy(e["auto"]) {
			continue
		}
		found = true
		if itemAIOf(e, runAI) != ai {
			return false
		}
	}
	return found
}

// runNeedsGeminiKey reports whether any still-queued ref in run needs the paid Gemini API key.
func runNeedsGeminiKey(run M) bool {
	files, states := map[string]M{}, map[string]M{}
	runAI := jsStrOr(run["ai"], "")
	for _, r := range strList(run["refs"]) {
		p := strings.SplitN(r, "|", 3)
		if len(p) != 3 || findKid(p[0]) == nil {
			continue
		}
		if strings.HasSuffix(p[2], essayRef) {
			continue
		}
		k, read := p[0]+"|"+p[1], safeSugLoad
		q, lesson := strings.CutSuffix(p[2], lessonRef)
		if lesson {
			k, read = k+lessonRef, safeLessonLoad
		}
		ek, open := strings.CutSuffix(q, openRef)
		var e M
		if open {
			ex, n, _ := strings.Cut(ek, "~")
			of := k + "|" + ex + openRef
			if files[of] == nil {
				files[of] = safeOpenLoad(p[0], p[1], ex)
			}
			e = asM(asM(files[of]["items"])[n])
		} else {
			if files[k] == nil {
				files[k] = read(p[0], p[1])
			}
			e = asM(files[k][q])
			if truthy(e["auto"]) {
				if st := safeLoadState(p[0], p[1], states); st != nil && attemptOf(st, e["a"]) == nil {
					continue
				}
			}
		}
		if !truthy(e["auto"]) {
			continue
		}
		itemAI := itemAIOf(e, runAI)
		if itemAI == "gemini" && !isSubGemini(jsStrOr(e["model"], "")) {
			return true
		}
	}
	return false
}

// runLeft counts what is still in the queue, and lists what was given up.
func runLeft(run M) (left int, failed A) {
	files, states := map[string]M{}, map[string]M{}
	failed = A{}
	for _, r := range strList(run["refs"]) {
		p := strings.SplitN(r, "|", 3)
		if len(p) != 3 || findKid(p[0]) == nil {
			continue
		}
		sk := p[0] + "|" + p[1]
		k, read := sk, safeSugLoad
		q, lesson := strings.CutSuffix(p[2], lessonRef)
		if lesson {
			k, read = k+lessonRef, safeLessonLoad
		}
		var e M
		id, essay := strings.CutSuffix(q, essayRef)
		ek, open := strings.CutSuffix(q, openRef)
		if essay {
			q, e = id, safeEssayLoad(p[0], p[1], id)
		} else if open {
			ex, n, _ := strings.Cut(ek, "~")
			of := k + "|" + ex + openRef
			if files[of] == nil {
				files[of] = safeOpenLoad(p[0], p[1], ex)
			}
			q, e = ek, asM(asM(files[of]["items"])[n])
		} else {
			if files[k] == nil {
				files[k] = read(p[0], p[1])
			}
			e = asM(files[k][q])
		}
		if truthy(e["auto"]) {
			if !essay && !open {
				if st := safeLoadState(p[0], p[1], states); st != nil {
					if attemptOf(st, e["a"]) == nil {
						continue
					}
					if !lesson {
						if a, task := markableAt(p[1], q, st, e["a"]); a == nil || task == "" || !sugFor(e, a, q) {
							continue
						}
					}
				}
			}
			left++
		} else if e != nil && e["sug"] == nil && jsNumOr0(e["tries"]) >= runTries && len(failed) < runFailMax {
			failed = append(failed, M{"kid": p[0], "book": p[1], "q": q, "why": e["fail"], "lesson": lesson, "essay": essay, "open": open})
		}
	}
	return
}

// runOf: the run whose work is not finished, or nil.
func runOf(cfg M) M {
	run := asM(cfg["run"])
	if run != nil {
		if left, _ := runLeft(run); left == 0 {
			return nil
		}
	}
	return run
}

func runAdd(run M, refs []string) A {
	o, have := A{}, map[string]bool{}
	for _, r := range append(strList(run["refs"]), refs...) {
		if !have[r] {
			o, have[r] = append(o, r), true
		}
	}
	return o
}

func older(at any, d time.Duration) bool {
	t, err := time.Parse(time.RFC3339, jsStrOr(at, ""))
	return err != nil || time.Since(t) > d
}

func runView(cfg M) M {
	run := asM(cfg["run"])
	if run == nil {
		return M{"state": "none"}
	}
	left, failed := runLeft(run)
	n := len(strList(run["refs"]))
	v := M{"state": run["state"], "why": run["why"], "text": run["text"], "n": n, "done": n - left, "left": left, "failed": failed, "now": run["now"], "at": run["at"], "by": run["by"], "ai": run["ai"]}
	if run["model"] != nil && run["model"] != "" {
		v["model"] = run["model"]
	}
	if run["effort"] != nil && run["effort"] != "" {
		v["effort"] = run["effort"]
	}
	switch {
	case left == 0:
		v["state"], v["why"], v["text"], v["now"] = "done", nil, nil, nil
	case run["state"] == "calling" && older(run["sign"], 3*wakeWait): // the server was started again in between
		v["state"] = "offline"
	case run["state"] == "running" && older(run["sign"], runSilent):
		v["state"], v["why"] = "stopped", "silent"
	}
	return v
}

// runStart remembers the questions as one run and calls the Mac. Clicked again before the work is done, it is still the same run.
func runStart(cfg M, l []runQ, ai, by, model, effort string) {
	run := runOf(cfg) // before the new ones are queued
	if len(l) > 0 && l[0].task == "lesson" {
		lessonQueue(l, ai, model, effort)
	} else if len(l) > 0 && l[0].task == "essay" {
		essayQueue(l, model, effort)
	} else if len(l) > 0 && l[0].task == "open" {
		openOrder(l, model, effort)
	} else {
		runQueue(l, ai, model, effort, by == "hand")
	}
	refs, at := []string{}, isoNow()
	for _, q := range l {
		refs = append(refs, q.ref())
	}
	if run != nil {
		at = jsStrOr(run["at"], at)
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	id, hash := hex.EncodeToString(b), jsStr(cfg["hash"])
	nr := M{"id": id, "at": at, "by": by, "ai": ai, "refs": runAdd(run, refs), "state": "calling", "sign": isoNow()}
	if model != "" {
		nr["model"] = model
	}
	if effort != "" {
		nr["effort"] = effort
	}
	cfg["run"] = nr
	writeJ(agentFile(), cfg)
	wakeGo(func() { wake(id, hash) })
}

// runSign: the program gave a sign of life.
func runSign(run M) {
	run["state"], run["sign"] = "running", isoNow()
	delete(run, "why")
	delete(run, "text")
	delete(run, "now")
}

// runSeen: the program fetched these jobs. It may have started by itself (when the Mac was switched on), and there may be questions no run knows of.
func runSeen(cfg M, jobs, lessons, essays, opens A) {
	refs := []string{}
	for _, j := range jobs {
		for _, v := range asA(asM(j)["items"]) {
			refs = append(refs, jsStr(asM(j)["kid"])+"|"+jsStr(asM(j)["book"])+"|"+jsStr(asM(v)["q"]))
		}
	}
	for _, v := range lessons {
		x := asM(v)
		refs = append(refs, jsStr(x["kid"])+"|"+jsStr(x["book"])+"|"+jsStr(x["q"])+lessonRef)
	}
	for _, v := range essays {
		x := asM(v)
		refs = append(refs, jsStr(x["kid"])+"|"+jsStr(x["book"])+"|"+jsStr(x["id"])+essayRef)
	}
	for _, v := range opens {
		x := asM(v)
		for _, i := range asA(x["items"]) {
			refs = append(refs, jsStr(x["kid"])+"|"+jsStr(x["book"])+"|"+jsStr(x["id"])+"~"+jsStr(asM(i)["k"])+openRef)
		}
	}
	if len(refs) == 0 {
		return
	}
	run := runOf(cfg)
	if run == nil {
		firstAI := "claude"
		if len(jobs) > 0 && len(asA(asM(jobs[0])["items"])) > 0 {
			firstAI = itemAIOf(asM(asA(asM(jobs[0])["items"])[0]), "claude")
		} else if len(lessons) > 0 {
			firstAI = itemAIOf(asM(lessons[0]), "claude")
		} else if len(opens) > 0 && len(asA(asM(opens[0])["items"])) > 0 {
			firstAI = itemAIOf(asM(asA(asM(opens[0])["items"])[0]), "claude")
		}
		run = M{"id": "mac", "at": isoNow(), "by": "mac", "ai": firstAI}
		cfg["run"] = run
	}
	run["refs"] = runAdd(run, refs)
	runSign(run)
}

// runState: what the program tells about itself.
func runState(c *Ctx, cfg M) {
	x := c.body()
	stop := jsStrOr(x["stop"], "")
	if stop != "" && !stopWhy[stop] {
		errMsg(c, 400, "bad reason")
		return
	}
	if g, ok := x["gemini"].(bool); ok {
		cfg["gemini"] = g
	}
	if p := asM(x["spent"]); p != nil {
		g := geminiSet(cfg)
		g["month"], g["spent"] = short(p["month"], 7), jsNumOr0(p["usd"])
		cfg["geminiSet"] = g
	}
	if run := asM(cfg["run"]); run != nil {
		if now := asA(x["now"]); now != nil {
			runSign(run)
			l := A{}
			for _, v := range now {
				if len(l) < 20 {
					l = append(l, short(v, 120))
				}
			}
			run["now"] = l
		}
		if stop != "" {
			runSign(run)
			run["state"], run["why"], run["text"] = "stopped", stop, short(x["text"], 300)
			if ai := jsStrOr(x["ai"], ""); agentAIs[ai] && ai != jsStrOr(run["ai"], "") {
				run["ai"] = ai
				delete(run, "model")
				delete(run, "effort")
			}
		}
	}
	writeJ(agentFile(), cfg)
	send(c, 200, M{"ok": true}, nil)
}

func aiOf(v any, model string, cfg M) (ai string, status int, msg string) {
	ai = jsStrOr(v, "claude")
	if !agentAIs[ai] {
		return "", 400, "no such AI"
	}
	if ai == "gemini" && cfg["gemini"] != true && !isSubGemini(model) {
		return "", 409, "no key for Gemini on the Mac"
	}
	return ai, 0, ""
}

func runAPI(c *Ctx, cfg M) {
	if c.method == "GET" {
		v := runView(cfg)
		if kid := c.q.Get("kid"); findKid(kid) != nil {
			n := map[string]int{}
			for _, q := range runPick(kid) {
				n[q.task]++
			}
			v["ready"] = M{"mark": n["mark"], "analyse": n["analyse"]}
		}
		send(c, 200, v, nil)
		return
	}
	if c.method != "POST" {
		errMsg(c, 405, "method not allowed")
		return
	}
	x := c.body()
	kid := jsStrOr(x["kid"], "")
	no := func(status int, code, msg string, skipped A) { // code: the page says it in the language of the parent
		log.Println("marking run not started:", code, msg, len(skipped), "left out")
		send(c, status, M{"error": msg, "code": code, "skipped": skipped}, nil)
	}
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	if jsStrOr(cfg["hash"], "") == "" {
		no(409, "pass", "no pass for the Mac", nil)
		return
	}
	reqModel := jsStrOr(x["model"], "")
	reqEffort := jsStrOr(x["effort"], "")
	var curRun M
	isLesson := x["kind"] == "lesson"
	if x["again"] == true {
		curRun = runOf(cfg)
		wantAI := jsStrOr(x["ai"], "claude")
		if curRun == nil {
			no(400, "none", "no questions chosen", nil)
			return
		}
		sameAI := wantAI == jsStrOr(curRun["ai"], "") && (reqModel == "" || reqModel == jsStrOr(curRun["model"], "")) && (reqEffort == "" || reqEffort == jsStrOr(curRun["effort"], "")) && runAllOnAI(curRun, wantAI)
		if sameAI {
			if !agentAIs[wantAI] {
				no(400, "model", "no such AI", nil)
				return
			}
			if wantAI == "gemini" && cfg["gemini"] != true && runNeedsGeminiKey(curRun) {
				no(409, "key", "no key for Gemini on the Mac", nil)
				return
			}
			runStart(cfg, nil, wantAI, "hand", jsStrOr(curRun["model"], ""), jsStrOr(curRun["effort"], ""))
			send(c, 200, M{"n": 0, "before": 0, "skipped": A{}}, nil)
			return
		}
		if wantAI == "gemini" && runAllEssay(curRun) {
			errMsg(c, 409, "French writing is marked by Claude only")
			return
		}
		if !isLesson && runAllLesson(curRun) {
			isLesson = true
		}
	}
	ai, status, msg := aiOf(x["ai"], reqModel, cfg)
	if status != 0 {
		no(status, "key", msg, nil)
		return
	}
	model, effort := "", ""
	subGem := ai == "gemini" && isSubGemini(reqModel)
	if x["again"] == true && ai == "gemini" && !subGem && !runHasSug(curRun) {
		errMsg(c, 409, "explanations and French exercises are handled by Claude or subscription Gemini only")
		return
	}
	if ai == "claude" || subGem {
		if x["kind"] == "essay" && subGem { // the official documents may only be sent to Claude (D-062)
			errMsg(c, 409, "French writing is marked by Claude only")
			return
		}
		if model, effort, status, msg = modelOf(x, isLesson, ai); status != 0 {
			no(status, "model", msg, nil)
			return
		}
	} else if x["kind"] == "lesson" {
		errMsg(c, 409, "explanations are written by Claude or subscription Gemini only")
		return
	} else if x["kind"] == "essay" { // the official documents may only be sent to Claude (D-062)
		errMsg(c, 409, "French writing is marked by Claude only")
		return
	} else if x["kind"] == "open" {
		errMsg(c, 409, "French exercises are marked by Claude or subscription Gemini only")
		return
	}
	l, run, skipped := []runQ{}, M(nil), A{}
	if x["again"] == true { // what is left of the run, also of the other child
		if run = curRun; run != nil {
			runMove(run, ai, model, effort)
		}
	} else if x["kind"] == "lesson" {
		l = lessonIDs(kid, asA(x["ids"]))
		skipped = idsGone(asA(x["ids"]), l, func(q runQ) string { return q.book + ":" + q.att + ":" + strings.TrimSuffix(q.qid, lessonRef) })
	} else if x["kind"] == "essay" {
		l = essayIDs(kid, asA(x["ids"]))
	} else if x["kind"] == "open" {
		l = openIDs(kid, asA(x["ids"]))
		skipped = idsGone(asA(x["ids"]), l, func(q runQ) string {
			return q.book + "|" + strings.Replace(strings.TrimSuffix(q.qid, openRef), "~", "|", 1)
		})
	} else {
		l, skipped = runIDs(kid, asA(x["ids"]))
	}
	if len(l) == 0 && run == nil { // never "everything": a question nobody ticked is not handed over
		if len(skipped) > 0 {
			no(400, "skipped", "none of the chosen questions can be handed over", skipped)
		} else {
			no(400, "none", "no questions chosen", nil)
		}
		return
	}
	before := 0 // what the AI has still to do from the time before: the new ones come after it
	if old := asM(cfg["run"]); old != nil && x["again"] != true {
		before, _ = runLeft(old)
	}
	runStart(cfg, l, ai, "hand", model, effort)
	send(c, 200, M{"n": len(l), "before": before, "skipped": skipped}, nil)
}

// idsGone: the ticked answers that cannot be handed over, because they were deleted or never handed in. name: how the page names one.
func idsGone(ids A, l []runQ, name func(runQ) string) A {
	o, have := A{}, map[string]bool{}
	for _, q := range l {
		have[name(q)] = true
	}
	for _, v := range ids {
		if s := jsStrOr(v, ""); !have[s] {
			o = append(o, M{"id": short(s, 120), "why": "gone"})
		}
	}
	return o
}

/* ---------- Gemini: the model and the limit (the key is only on the Mac) ---------- */

var geminiModels = map[string]bool{"gemini-4-carbon": true, "gemini-3.8-flash": true} // prices: pipeline/mark_agent.py

// geminiSet: what a parent chose and what the program says was spent this month.
func geminiSet(cfg M) M {
	g := asM(cfg["geminiSet"])
	month := time.Now().In(homeZone).Format("2006-01")
	o := M{"model": jsStrOr(g["model"], "gemini-4-carbon"), "limit": 5.0, "month": month, "spent": 0.0}
	if g["limit"] != nil {
		o["limit"] = jsNumOr0(g["limit"])
	}
	if jsEq(g["month"], month) {
		o["spent"] = jsNumOr0(g["spent"])
	}
	return o
}

func geminiPut(c *Ctx, cfg M) {
	x, g := c.body(), geminiSet(cfg)
	n := jsNumOr0(x["limit"])
	if !geminiModels[jsStrOr(x["model"], "")] || x["limit"] == nil || n < 0 || n > 100 {
		errMsg(c, 400, "bad model or limit")
		return
	}
	g["model"], g["limit"] = x["model"], n
	cfg["geminiSet"] = g
	writeJ(agentFile(), cfg)
	send(c, 200, M{"geminiSet": geminiSet(cfg)}, nil)
}

/* ---------- how often the parent agreed ---------- */

const agreeLast = 60

// agentAgree: of the newest suggestions a parent decided on, for each AI: how many were taken as they were. Changed or dropped = not the same.
// A mark together with its cause is one. Read from the records; a mark that was changed again later is no longer known to come from an AI.
func agentAgree() M {
	type one struct {
		at   string
		same bool
	}
	l := map[string][]one{"claude": nil, "gemini": nil}
	add := func(ai string, at any, same bool) {
		if ai != "" {
			l[ai] = append(l[ai], one{jsStrOr(at, ""), same})
		}
	}
	for _, k := range users.Kids {
		for _, bk := range mathKnowBooks() {
			id, seen := strings.TrimPrefix(bk, mathPre), map[string]bool{}
			for _, av := range asA(load(k.ID, id)["attempts"]) {
				for _, v := range asM(asM(av)["notes"]) {
					if n := asM(v); n["sid"] != nil {
						seen[jsStr(n["sid"])] = true
						add(aiName(n["ai"]), n["at"], n["src"] == "ai")
					}
				}
			}
			for _, v := range anaLoad(k.ID, id) {
				for _, hv := range asA(asM(v)["hist"]) {
					if h := asM(hv); h["sid"] != nil && !seen[jsStr(h["sid"])] {
						add(aiName(h["ai"]), h["at"], h["src"] != "parent")
					}
				}
			}
			for _, v := range sugLoad(k.ID, id) {
				if d := asM(asM(v)["drop"]); d != nil {
					add(aiName(d["ai"]), d["at"], false)
				}
			}
		}
	}
	o := M{}
	for ai, x := range l {
		sort.Slice(x, func(i, j int) bool { return x[i].at > x[j].at })
		x, same := x[:min(len(x), agreeLast)], 0
		for _, y := range x {
			if y.same {
				same++
			}
		}
		o[ai] = M{"n": len(x), "same": same}
	}
	return o
}

/* ---------- the version of a book ---------- */

type sumEnt struct {
	mt  time.Time
	sz  int64
	sum string
}

var sumCache = map[string]sumEnt{}

func bookFileSum(f string) string {
	st, err := os.Stat(f)
	if err != nil {
		return ""
	}
	if c, ok := sumCache[f]; ok && c.mt.Equal(st.ModTime()) && c.sz == st.Size() {
		return c.sum
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(b)
	s := hex.EncodeToString(h[:])
	sumCache[f] = sumEnt{st.ModTime(), st.Size(), s}
	return s
}

// bookFiles lists a folder of the books (listF is only for the records).
func bookFiles(d string) []string {
	l := []string{}
	e, _ := os.ReadDir(d)
	for _, x := range e {
		if !x.IsDir() && !strings.HasPrefix(x.Name(), ".") {
			l = append(l, x.Name())
		}
	}
	return l
}

// bookVer: everything an AI is shown of a book (questions, answers, solutions, rubrics). The Mac marks with a copy and computes the same (pipeline/mark_sync.py):
// when the two differ it does not mark. One line for each file by name, "pub|prv/name sha256"; pictures only with their size.
func bookVer(id string) string {
	l := []string{}
	for _, n := range bookFiles(bookDir(id)) {
		if strings.HasSuffix(n, ".json") {
			l = append(l, "pub/"+n+" "+bookFileSum(filepath.Join(bookDir(id), n)))
		}
	}
	for _, n := range bookFiles(filepath.Join(bookDir(id), "fig")) {
		if st, err := os.Stat(filepath.Join(bookDir(id), "fig", n)); err == nil {
			l = append(l, "fig/"+n+" "+strconv.FormatInt(st.Size(), 10))
		}
	}
	for _, n := range bookFiles(privDir(id)) {
		if n == "keys.json" || n == "tags.json" || n == "rubric.json" || (strings.HasPrefix(n, "sol") && strings.HasSuffix(n, ".json")) {
			l = append(l, "prv/"+n+" "+bookFileSum(filepath.Join(privDir(id), n)))
		}
	}
	sort.Strings(l)
	h := sha256.Sum256([]byte(strings.Join(l, "\n")))
	return hex.EncodeToString(h[:8])
}

/* ---------- the clock ---------- */

func agentSchedule(cfg M) M {
	s := asM(cfg["schedule"])
	return M{"on": s["on"] == true, "at": jsStrOr(s["at"], "20:00"), "ai": jsStrOr(s["ai"], "claude"), "last": s["last"]}
}

func schedulePut(c *Ctx, cfg M) {
	x := c.body()
	at := jsStrOr(x["at"], "")
	if !reClock.MatchString(at) {
		errMsg(c, 400, "bad time")
		return
	}
	ai, status, msg := aiOf(x["ai"], "", cfg)
	if status != 0 {
		errMsg(c, status, msg)
		return
	}
	s := M{"on": x["on"] == true, "at": at, "ai": ai}
	if now := time.Now().In(homeZone); now.Format("15:04") >= at { // today's time is over: from tomorrow on
		s["last"] = now.Format("2006-01-02")
	}
	cfg["schedule"] = s
	writeJ(agentFile(), cfg)
	send(c, 200, M{"schedule": agentSchedule(cfg)}, nil)
}

// agentClock looks once whether it is time; called under the global lock. After a restart in the evening it catches up on the same day.
func agentClock(now time.Time) {
	cfg := readM(agentFile())
	s := asM(cfg["schedule"])
	now = now.In(homeZone)
	day := now.Format("2006-01-02")
	if s["on"] != true || jsStrOr(cfg["hash"], "") == "" || jsEq(s["last"], day) || now.Format("15:04") < jsStr(s["at"]) {
		return
	}
	s["last"] = day
	writeJ(agentFile(), cfg) // first: whatever goes wrong below, it is tried once a day
	l := []runQ{}
	for _, k := range users.Kids {
		func() {
			defer func() { // a damaged record of one child does not stop the other
				if e := recover(); e != nil {
					log.Println("marking by the clock, child left out:", e)
				}
			}()
			l = append(l, runPick(k.ID)...)
		}()
	}
	if len(l) > 0 {
		runStart(cfg, l, jsStrOr(s["ai"], "claude"), "clock", "", "")
	}
}

func agentClockLoop() {
	for now := range time.Tick(30 * time.Second) {
		func() {
			mu.Lock()
			defer mu.Unlock()
			defer func() {
				if e := recover(); e != nil {
					log.Println("marking by the clock:", e)
				}
			}()
			agentClock(now)
		}()
	}
}
