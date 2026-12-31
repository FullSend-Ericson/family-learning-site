// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Marking of handwritten maths, results of an AI that wait for a parent, and homework.
   POST /api/math/mark        {attempt, qid, v: c|p|w|null, both, note}     one mark with a comment for the child; stored in the attempt (marks, notes)
   GET  /api/math/ai          the questions that were exported and the results that wait
   POST /api/math/ai/export   {ids:[...]}                                  remembers what was exported
   POST /api/math/ai/import   a result file, math-results/2 or math-analysis/1; nothing counts yet
   POST /api/math/ai/confirm  {items:[{q, at, verdict, comment, type, point}]}  now it counts. at: of the suggestion on the screen; 409 when another one came since
   POST /api/math/ai/drop     {items:[{q}]}                                  not wanted; it is remembered so that it is not asked for again by itself
   POST /api/math/ai/queue    {ids:[...], on}                              ticks questions for the program on the Mac (agent.go)
   data/math/<kid>/suggest/<book>.json: {question: {a, task, out, auto, tries, fail, sug, drop}}
   GET/POST/DELETE /api/tasks (data/plan/<kid>.json), GET/PATCH /api/phrases (data/math/_settings.json) */

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

func sugFile(kid, id string) string { return filepath.Join(kidRoot(kid), "suggest", id+".json") }

func sugLoad(kid, id string) M { return readStrict(sugFile(kid, id)) }

var verdicts = map[string]string{"correct": "c", "partial": "p", "wrong": "w", "unclear": "unclear"}

// markable finds the attempt that counts for a question. task: "mark" = waits for a parent, "analyse" = marked as not right.
func markable(kid, id, qid string, st M) (a M, task string) {
	for _, s := range allSets(bookMeta(id), st) {
		if contains(strList(s["qids"]), qid) {
			a, _ = mathFirst(st, s["id"])
			break
		}
	}
	return a, taskOf(&a, qid)
}

// markableAt: the same for one time the questions were handed in. A set that was done again has several; only the first one counts for the score,
// but a parent marks every one, so an AI may look at every one.
func markableAt(id, qid string, st M, att any) (a M, task string) {
	for _, v := range asA(st["attempts"]) {
		if x := asM(v); x != nil && att != nil && jsEq(x["id"], att) && !truthy(x["deleted"]) && len(asA(x["rounds"])) > 0 {
			a = x
			break
		}
	}
	return a, taskOf(&a, qid)
}

// taskOf: what is to do with a question of this attempt; the attempt becomes nil when the question was not handed in.
func taskOf(at *M, qid string) string {
	a := *at
	if a == nil || asM(asM(asM(asA(a["rounds"])[0])["q"])[qid]) == nil {
		*at = nil
		return ""
	}
	switch jsStrOr(eff(a, qid, 0), "") {
	case "pending":
		return "mark"
	case "p", "w":
		if waitingQ(a, qid) { // the correction, see markCheck
			return "mark"
		}
		return "analyse"
	}
	return ""
}

// otherTime: a suggestion about another time the same question was handed in waits for the parent, or an AI has it now. It is never replaced by asking for this one.
func otherTime(e M, att any) bool {
	return e != nil && !jsEq(e["a"], att) && (truthy(e["auto"]) || e["sug"] != nil)
}

// markCheck: which check of the question markable speaks of: the first one, or the correction that waits.
func markCheck(a M, qid string) int {
	if e := eff(a, qid, 0); (jsEq(e, "p") || jsEq(e, "w")) && waitingQ(a, qid) {
		return triesOf(a, qid) - 1
	}
	return 0
}

// sugFor: is this entry of the suggestions about the answer that markable speaks of now?
func sugFor(e, a M, qid string) bool {
	return e != nil && a != nil && jsEq(e["a"], a["id"]) && int(jsNumOr0(e["n"])) == markCheck(a, qid)
}

// sugNew: an empty entry for that answer.
func sugNew(a M, qid string) M {
	e := M{"a": a["id"]}
	if n := markCheck(a, qid); n > 0 {
		e["n"] = n
	}
	return e
}

// setMark writes a mark; both: also for the second marking. v "" takes the parent's mark away.
func setMark(a M, qid, v string, text any, src string, both bool) {
	note, tr := tri(text, 1000)
	marks, notes := asM(a["marks"]), asM(a["notes"])
	if marks == nil {
		marks = M{}
		a["marks"] = marks
	}
	if notes == nil {
		notes = M{}
		a["notes"] = notes
	}
	for r := 0; r < checksOf(a, qid); r++ {
		if r > 0 && !both {
			break
		}
		if v == "" {
			delete(marks, qid+"|"+strconv.Itoa(r))
		} else {
			marks[qid+"|"+strconv.Itoa(r)] = v
		}
		markStamp(a, qid+"|"+strconv.Itoa(r), v != "")
	}
	if v == "" && note == "" {
		delete(notes, qid)
	} else {
		n := M{"t": note, "at": isoNow(), "src": src}
		if tr != nil {
			n["tr"] = tr
		}
		notes[qid] = n
	}
	a["updatedAt"] = isoNow()
}

// setPending marks the checks of a question that wait for a parent. false = none does.
func setPending(a M, qid, v string, text any) bool {
	if n := triesOf(a, qid) - 1; n >= checksOf(a, qid) && waitingQ(a, qid) {
		markOne(a, qid, n, v, text, "parent")
		return true
	}
	l := []string{}
	for r := 0; r < checksOf(a, qid); r++ {
		if effIs(a, qid, r, "pending") {
			l = append(l, qid+"|"+strconv.Itoa(r))
		}
	}
	if len(l) == 0 {
		return false
	}
	old := asM(asM(a["notes"])[qid])
	first := asM(a["marks"])[qid+"|0"]
	setMark(a, qid, v, text, "parent", false) // the comment
	if note, _ := tri(text, 1000); note == "" && old != nil {
		asM(a["notes"])[qid] = old
	}
	if first != nil {
		asM(a["marks"])[qid+"|0"] = first
	}
	for _, k := range l {
		asM(a["marks"])[k] = v
		markStamp(a, k, true)
	}
	return true
}

/* ---------- a part of a maths question put right ---------- */

// a["parts"][qid|round] = {"right": {fid: time}, "set": true}: which parts a parent put right; set = the mark of the question comes from them.
// The machine's results stay in the rounds; the old program reads only the mark.

// partRight: a parent says one automatic answer is right too, or takes that back. When every part is right, the question is.
func partRight(a M, key M, x M) (status int, msg string) {
	qid, fid, round := jsStrOr(x["qid"], ""), jsStrOr(x["fid"], ""), int(jsNumOr0(x["round"]))
	fields, _ := mathFields(key)
	known := false
	for _, f := range fields {
		known = known || jsEq(f["fid"], fid)
	}
	if !known || round < 0 || round >= checksOf(a, qid) {
		return 400, "no such answer"
	}
	k := qid + "|" + strconv.Itoa(round)
	all := asM(a["parts"])
	if all == nil {
		all = M{}
		a["parts"] = all
	}
	p := asM(all[k])
	if p == nil {
		p = M{"right": M{}}
		all[k] = p
	}
	right := asM(p["right"])
	if x["right"] == true {
		right[fid] = isoNow()
	} else {
		delete(right, fid)
	}
	res := asM(asM(asM(asM(asA(a["rounds"])[round])["q"])[qid])["res"])
	every := true
	for _, f := range fields {
		every = every && (truthy(res[jsStr(f["fid"])]) || right[jsStr(f["fid"])] != nil)
	}
	marks := asM(a["marks"])
	if marks == nil {
		marks = M{}
		a["marks"] = marks
	}
	if every && len(right) > 0 && marks[k] == nil && !waits(key) {
		marks[k], p["set"] = "c", true
		markStamp(a, k, true)
	} else if !every && p["set"] == true {
		delete(marks, k)
		delete(p, "set")
		markStamp(a, k, false)
	}
	if len(right) == 0 && p["set"] == nil {
		delete(all, k)
	}
	return 0, ""
}

// partsOwn: the parent marked the whole question, so that mark no longer hangs on the parts.
func partsOwn(a M, k string) {
	if p := asM(asM(a["parts"])[k]); p != nil {
		delete(p, "set")
	}
}

func markingAPI(c *Ctx, kid, id string) {
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	b := knowBook(mathPre + id)
	if b == nil {
		errMsg(c, 404, "no knowledge points for this book")
		return
	}
	p, post := c.path, c.method == "POST"
	if p == "/api/math/explain" && post {
		explainAPI(c, kid, id)
		return
	}
	if p == "/api/math/page" && post {
		pageAPI(c, b, kid, id)
		return
	}
	if p == "/api/math/mark" && post {
		x, st := c.body(), load(kid, id)
		qid, v := jsStrOr(x["qid"], ""), jsStrOr(x["v"], "")
		for _, av := range asA(st["attempts"]) {
			a := asM(av)
			if a == nil || !jsEq(a["id"], x["attempt"]) || len(asA(a["rounds"])) == 0 || asM(asM(asM(asA(a["rounds"])[0])["q"])[qid]) == nil {
				continue
			}
			if v != "" && v != "c" && v != "p" && v != "w" {
				errMsg(c, 400, "bad mark")
				return
			}
			n, one := 0, x["n"] != nil // n: this check only, see correct.go
			if one {
				n = int(jsNumOr0(x["n"]))
			}
			if e, _ := tryOf(a, qid, n); e == nil {
				errMsg(c, 400, "that marking has not happened yet")
				return
			}
			if was, ok := x["was"].(string); ok && !effIs(a, qid, n, was) {
				errMsg(c, 409, "changed on another device")
				return
			}
			if x["pending"] == true { // only what waits; a mark that is there stays
				if v == "" || !setPending(a, qid, v, x["note"]) {
					errMsg(c, 409, "nothing waits here")
					return
				}
			} else if one {
				markOne(a, qid, n, v, x["note"], "parent")
			} else {
				setMark(a, qid, v, x["note"], "parent", x["both"] != false)
				partsOwn(a, qid+"|0")
			}
			save(kid, id, st)
			if s := sugLoad(kid, id); s[qid] != nil { // the parent has decided without the AI
				if e := asM(s[qid]); jsEq(e["a"], a["id"]) && (jsEq(e["task"], "mark") || v == "c") { // not what waits for another attempt
					delete(s, qid)
					writeJ(sugFile(kid, id), s)
				}
			}
			send(c, 200, M{"marks": a["marks"], "notes": a["notes"]}, nil)
			return
		}
		errMsg(c, 404, "no such answer")
		return
	}
	s := sugLoad(kid, id)
	reply := func(x M) {
		all := sugLoad(kid, id)
		for q, v := range all {
			if e := asM(v); e["drop"] != nil && e["sug"] == nil && e["auto"] == nil && e["out"] == nil && e["fail"] == nil {
				delete(all, q)
			}
		}
		x["q"], x["points"], x["of"] = all, M{}, M{}
		for q, v := range all { // the points by name: the one the AI chose, and those of the question
			g := asM(asM(v)["sug"])
			if g == nil {
				continue
			}
			l := []string{}
			if k := b.ex[q]; k != nil {
				l = append(l, k.tags...)
			}
			asM(x["of"])[q] = l
			for _, p := range append([]string{jsStrOr(g["point"], "")}, l...) {
				if t := b.tags[p]; t != nil {
					asM(x["points"])[p] = M{"zh": t["zh"], "en": t["en"]}
				}
			}
		}
		send(c, 200, x, nil)
	}
	switch {
	case p == "/api/math/ai" && c.method == "GET":
		reply(M{})
	case p == "/api/math/ai/export" && post:
		st, n := load(kid, id), 0
		for _, v := range asA(c.body()["ids"]) {
			att, qid, ok := anaID(id, jsStrOr(v, ""))
			a, task := markableAt(id, qid, st, att)
			e := asM(s[qid])
			if !ok || task == "" || otherTime(e, att) {
				continue
			}
			if !sugFor(e, a, qid) {
				e = sugNew(a, qid)
				s[qid] = e
			}
			e["task"], e["out"] = task, isoNow()
			n++
		}
		if n > 0 {
			writeJ(sugFile(kid, id), s)
		}
		reply(M{"n": n})
	case p == "/api/math/ai/queue" && post: // for the program on the Mac, see agent.go
		x, st, n := c.body(), load(kid, id), 0
		for _, v := range asA(x["ids"]) {
			att, qid, ok := anaID(id, jsStrOr(v, ""))
			a, task := markableAt(id, qid, st, att)
			e := asM(s[qid])
			if !ok || task == "" || otherTime(e, att) {
				continue
			}
			if x["on"] == false {
				delete(e, "auto")
				delete(e, "fail")
				if e != nil && e["sug"] == nil && e["out"] == nil {
					delete(s, qid)
				}
			} else {
				if !sugFor(e, a, qid) {
					e = sugNew(a, qid)
					s[qid] = e
				}
				e["task"], e["auto"] = task, isoNow()
				delete(e, "tries")
				delete(e, "fail")
			}
			n++
		}
		if n > 0 {
			writeJ(sugFile(kid, id), s)
		}
		reply(M{"n": n})
	case p == "/api/math/ai/import" && post:
		d := asM(c.body())
		if (!jsEq(d["format"], "math-results/2") && !jsEq(d["format"], "math-analysis/1")) || len(asA(d["results"])) == 0 {
			errMsg(c, 400, `This is not a result file: it needs "format":"math-results/2" and a list "results".`)
			return
		}
		done, bad := sugImport(b, kid, id, s, d, "import")
		if len(done) > 0 {
			writeJ(sugFile(kid, id), s)
		}
		reply(M{"done": done, "bad": bad})
	case p == "/api/math/ai/confirm" && post:
		sugConfirm(c, b, kid, id, s, reply)
	case p == "/api/math/ai/drop" && post:
		for _, v := range asA(c.body()["items"]) {
			q := jsStrOr(asM(v)["q"], "")
			e := asM(s[q])
			if g := asM(e["sug"]); g != nil {
				d := M{"at": isoNow(), "sid": sugID(q, e)}
				if g["type"] != "unclear" {
					d["ai"] = g["src"]
				}
				x := M{"a": e["a"], "task": e["task"], "drop": d}
				if e["n"] != nil {
					x["n"] = e["n"]
				}
				s[q] = x
			} else {
				delete(s, q)
			}
		}
		writeJ(sugFile(kid, id), s)
		reply(M{})
	default:
		errMsg(c, 404, "not found")
	}
}

// sugImport checks every result and keeps the good ones as suggestions.
func sugImport(b *kBook, kid, id string, s, d M, src string) (done, bad A) {
	done, bad = A{}, A{}
	st, seen := load(kid, id), map[string]bool{}
	for i, rv := range asA(d["results"]) {
		r := asM(rv)
		name := short(r["id"], 120)
		fail := func(why string) { bad = append(bad, M{"i": i + 1, "id": name, "q": short(r["q"], 20), "why": why}) }
		att, qid, ok := anaID(id, name)
		a, task := M(nil), ""
		if r != nil && ok {
			a, task = markableAt(id, qid, st, att)
		}
		switch {
		case r == nil:
			fail("not an object")
			continue
		case !ok || a == nil || !jsEq(a["id"], att):
			fail("this id is not a question of the export of this child")
			continue
		case otherTime(asM(s[qid]), att):
			fail("a suggestion for another time this question was handed in waits for the parent")
			continue
		case seen[qid]:
			fail("this question is in the file twice")
			continue
		case r["q"] != nil && strings.TrimSpace(jsStr(r["q"])) != qid:
			fail("q and id are different questions")
			continue
		case task == "":
			fail("this question is marked as right")
			continue
		}
		n := M{"at": isoNow(), "src": src, "note": short(r["note"], 2000)}
		triInto(n, "comment", r["comment"], 1000)
		v := verdicts[strings.ToLower(short(r["verdict"], 20))]
		if task == "mark" {
			if jsEq(r["task"], "analyse") || jsEq(d["format"], "math-analysis/1") {
				fail("this question is not marked yet: the result needs a verdict")
				continue
			}
			if v == "" {
				fail("verdict must be correct, partial, wrong or unclear")
				continue
			}
			n["verdict"] = v
			if cf := anaConf[strings.ToLower(short(r["confidence"], 40))]; cf == "" {
				fail("confidence must be high, medium or low")
				continue
			} else {
				n["conf"] = cf
			}
		}
		if task == "mark" && (v == "c" || v == "unclear") {
			rd := A{}
			for _, x := range asA(r["reading"]) {
				if len(rd) < 60 {
					rd = append(rd, short(x, 1000))
				}
			}
			n["reading"], n["type"] = rd, nil
		} else {
			e, why := anaEntry(b, r, src)
			if why != "" {
				fail(why)
				continue
			}
			if t, o := asM(e["tr"]), asM(n["tr"]); o != nil {
				if t == nil {
					t = M{}
					e["tr"] = t
				}
				t["comment"] = o["comment"]
			}
			for k, x := range e {
				n[k] = x
			}
		}
		seen[qid] = true
		e := asM(s[qid])
		if !sugFor(e, a, qid) {
			e = sugNew(a, qid)
			s[qid] = e
		}
		e["task"], e["sug"] = task, n
		delete(e, "drop")
		done = append(done, qid)
	}
	return
}

// sugConfirm: what the parent confirmed, with the parent's changes, becomes a mark and an analysis. All or nothing.
// Three files are written: the analyses, the marks, and last the suggestions without the confirmed ones. When it breaks off in between, the
// suggestion is still there and is confirmed again: its id (sid) in the note and the analysis shows what was already done, so nothing counts twice.
func sugConfirm(c *Ctx, b *kBook, kid, id string, s M, reply func(M)) {
	st, an, done := load(kid, id), anaLoad(kid, id), A{}
	for _, v := range asA(c.body()["items"]) {
		x := asM(v)
		if status, msg := sugTake(b, kid, id, st, an, s, x); status != 0 {
			errMsg(c, status, msg)
			return
		}
		done = append(done, jsStrOr(x["q"], ""))
	}
	if len(done) > 0 {
		anaSave(kid, id, an)
		save(kid, id, st)
		writeJ(sugFile(kid, id), s)
	}
	reply(M{"done": done})
}

// sugTake: one confirmed suggestion, in memory only: st the attempts, an the analyses, s the suggestions. status 0 = taken.
func sugTake(b *kBook, kid, id string, st, an, s, x M) (status int, msg string) {
	qid := jsStrOr(x["q"], "")
	e := asM(s[qid])
	g, n := asM(e["sug"]), int(jsNumOr0(e["n"])) // n: which check it is about
	a, task := markableAt(id, qid, st, e["a"])
	sid := sugID(qid, e)
	again := a != nil && jsEq(a["id"], e["a"]) && jsEq(e["task"], "mark") && jsEq(asM(asM(a["notes"])[noteKey(qid, n)])["sid"], sid)
	if again {
		task = "mark" // marked by this suggestion already, the rest was broken off
	}
	if g == nil || a == nil || !jsEq(a["id"], e["a"]) || task == "" || !jsEq(task, e["task"]) || (!again && !sugFor(e, a, qid)) {
		return 409, "Question " + short(qid, 20) + " has changed since the import. Load the page again."
	}
	if x["at"] != nil && !jsEq(x["at"], g["at"]) {
		return 409, "Question " + short(qid, 20) + " has another suggestion now. Load the page again."
	}
	wrong, src := true, "ai"
	if task == "mark" {
		vd := jsStrOr(x["verdict"], jsStrOr(g["verdict"], ""))
		if vd != "c" && vd != "p" && vd != "w" {
			return 400, "Choose right, partly or wrong for question " + qid + "."
		}
		note := any(jsStrOr(g["comment"], ""))
		if t := asM(asM(g["tr"])["comment"]); t != nil {
			note = M{"zh": g["comment"], "en": t["en"], "fr": t["fr"]}
		}
		if x["comment"] != nil {
			note = x["comment"]
		}
		if !jsEq(g["verdict"], vd) {
			src = "parent"
		}
		if n > 0 {
			markOne(a, qid, n, vd, note, src)
		} else {
			setMark(a, qid, vd, note, src, true)
		}
		nt := asM(asM(a["notes"])[noteKey(qid, n)])
		if nt["sid"] = sid; g["verdict"] != "unclear" {
			nt["ai"] = g["src"] // which AI: agentAgree
		}
		wrong = vd != "c" && n == 0 // the cause that counts is the one of the first answer
	}
	if f, _ := markable(kid, id, qid, st); f != nil && !jsEq(f["id"], a["id"]) {
		wrong = false // done again: the cause that counts is the one of the first time
	}
	sugUndone(an, qid, sid)
	typ, pt := jsStrOr(x["type"], jsStrOr(g["type"], "")), jsStrOr(x["point"], jsStrOr(g["point"], ""))
	if wrong && typ != "" && typ != "unclear" {
		if pt != "" {
			pt = pointOf(b, pt)
		}
		if anaTypes[typ] != typ || (typ == "knowledge" && pt == "") {
			return 400, "Choose the kind of mistake and the point for question " + qid + "."
		}
		n := M{}
		for k, y := range g {
			if k != "verdict" && k != "comment" && k != "point" && k != "tr" {
				n[k] = y
			}
		}
		tr := M{}
		for k, y := range asM(g["tr"]) {
			if k != "comment" {
				tr[k] = y
			}
		}
		if len(tr) > 0 {
			n["tr"] = tr
		}
		n["at"], n["type"], n["sid"], n["ai"] = isoNow(), typ, sid, g["src"]
		if pt != "" {
			n["point"] = pt
		}
		if x["type"] != nil || x["point"] != nil { // the parent chose it, so it is sure
			n["src"], n["conf"] = "parent", "high"
		}
		h := asM(an[qid])
		if h == nil || !jsEq(h["a"], a["id"]) {
			o := M{"a": a["id"], "hist": A{}}
			if l := asA(h["hist"]); len(l) > 0 {
				o["old"] = l
			}
			h = o
			an[qid] = h
		}
		h["hist"] = append(asA(h["hist"]), n)
		delete(h, "queued")
		delete(h, "undone")
	}
	delete(s, qid)
	return 0, ""
}

// sugID: the same suggestion for the same answer has the same id, also after a restart.
func sugID(qid string, e M) string {
	h := sha256.Sum256(append([]byte(qid+"|"+jsStr(e["a"])+"|"), toJSON(e["sug"])...))
	return hex.EncodeToString(h[:6])
}

// sugUndone takes away the analysis that a broken-off confirmation of this suggestion left.
func sugUndone(an M, qid, sid string) {
	h := asM(an[qid])
	l := A{}
	for _, v := range asA(h["hist"]) {
		if !jsEq(asM(v)["sid"], sid) {
			l = append(l, v)
		}
	}
	if len(l) == len(asA(h["hist"])) {
		return
	}
	if h["hist"] = l; len(l) == 0 && h["old"] == nil && h["queued"] == nil {
		delete(an, qid)
	}
}

/* ---------- homework ---------- */

// taskDone: judged from the child's records, nothing is ticked by hand.
func taskDone(kid string, t M) bool {
	ref, b := jsStrOr(t["ref"], ""), jsStrOr(t["b"], "")
	switch jsStrOr(t["kind"], "") {
	case "retry":
		s := retryLoad(kid, ref)
		return s == nil || s.view(kid, false)["closed"] == true
	case "set":
		for _, av := range asA(load(kid, b)["attempts"]) {
			if a := asM(av); a != nil && !truthy(a["deleted"]) && jsEq(a["set"], ref) {
				for _, s := range allSets(bookMeta(b), M{}) {
					if jsEq(s["id"], ref) && setHandedIn(a, strList(s["qids"])) {
						return true
					}
				}
			}
		}
	case "lesson":
		l, uses := courseLesson(b, ref)
		if l == nil {
			return false
		}
		ex := asA(l["ex"])
		for _, v := range ex {
			if r := exLoad(kid, uses, jsStr(asA(v)[0])); r == nil || !r.everClosed() {
				return false
			}
		}
		return len(ex) > 0 || truthy(asM(lessonsDone(kid, b))[ref])
	}
	return false
}

// taskProgress: how far a task is, and how the first answers went (for the parent). Homework: what is finished as taskDone counts it.
func taskProgress(kid string, t M, set *statSet) {
	ref, b, doneN, of := jsStrOr(t["ref"], ""), jsStrOr(t["b"], ""), 0, 0
	rows := []sRow{}
	switch jsStrOr(t["kind"], "") {
	case "retry":
		s := retryLoad(kid, ref)
		if s == nil {
			return
		}
		v := s.view(kid, true)
		for _, x := range asA(v["parts"]) {
			p := asM(x)
			n := len(asA(p["items"]))
			if of += n; p["state"] == "closed" {
				doneN += n
			}
		}
		if doneN > 0 {
			t["n"], t["pct"] = v["n"], pctOf(jsNumOr0(v["first"]), jsNumOr0(v["n"]))
		}
		before := accOf(pick(set.rows, func(r *sRow) bool { return r.At < s.CreatedAt && (contains(r.Tags, s.Tag) || contains(r.More, s.Tag)) }))
		t["doneN"], t["of"], t["before"], t["tag"] = doneN, of, before.Pct, s.Tag
		if isMix(s.Tag) { // no point, so no rate of the point before
			t["point"] = M{"tag": s.Tag, "no": nil, "zh": "混合练习", "en": "Mixed questions", "fr": "Questions mélangées"}
			return
		}
		sub := "fr"
		if strings.HasPrefix(s.Tag, "m.") {
			sub = "ma"
		}
		p := subTags(sub)[s.Tag]
		t["point"] = M{"tag": s.Tag, "no": p["n"], "zh": p["zh"], "en": p["en"], "fr": p["fr"]}
		return
	case "set":
		var qids []string
		for _, s := range allSets(bookMeta(b), M{}) {
			if jsEq(s["id"], ref) {
				qids = strList(s["qids"])
			}
		}
		of = len(qids)
		for _, av := range asA(load(kid, b)["attempts"]) {
			if a := asM(av); a != nil && !truthy(a["deleted"]) && jsEq(a["set"], ref) {
				n := 0
				for _, q := range qids {
					if handedIn(a, q) {
						n++
					}
				}
				doneN = max(doneN, n)
			}
		}
		rows = pick(set.rows, func(r *sRow) bool { return r.S == "ma" && r.Book == b && r.Set == ref })
	case "lesson":
		l, uses := courseLesson(b, ref)
		in := map[string]bool{}
		for _, v := range asA(l["ex"]) {
			id := jsStr(asA(v)[0])
			in[id] = true
			if r := exLoad(kid, uses, id); r != nil && r.everClosed() {
				doneN++
			}
		}
		if of = len(in); of == 0 { // a lesson without exercises: ticked off by the child
			of = 1
			if t["done"] == true {
				doneN = 1
			}
		}
		rows = pick(set.rows, func(r *sRow) bool { return r.S == "fr" && r.Book == uses && in[r.Ex] })
	}
	a := accOf(rows)
	t["doneN"], t["of"], t["n"], t["pct"] = doneN, of, a.N, a.Pct
}

// practiceItem: the name of a question in the list of a parent: "book|exercise or question|item"; maths questions have no item.
func practiceItem(r *kRow) string {
	if id, ok := mathOf(r.book); ok {
		return id + "|" + r.ex + "|"
	}
	return r.book + "|" + r.ex + "|" + r.n
}

// practiceBusy: a practice of this point that is not finished: the id of its task, "" = none.
func practiceBusy(kid, tag string) string {
	for _, s := range retrySets(kid) {
		if s.Tag == tag && s.view(kid, true)["closed"] == false {
			for _, v := range asA(readM(planFile(kid))["tasks"]) {
				if t := asM(v); jsEq(t["kind"], "retry") && jsEq(t["ref"], s.ID) {
					return jsStr(t["id"])
				}
			}
			return ownSet + s.ID
		}
	}
	return ""
}

const ownSet = "r:" // before the id of a practice without a task: begun by the child, or set on the old page

// ownSets: these practices as tasks, for the parent only; taken back ones are left out.
func ownSets(kid string, l A) A {
	has, o := map[string]bool{}, A{}
	for _, v := range l {
		if t := asM(v); jsEq(t["kind"], "retry") {
			has[jsStrOr(t["ref"], "")] = true
		}
	}
	for _, s := range retrySets(kid) {
		if has[s.ID] || s.Off != "" || len(s.Parts) == 0 {
			continue
		}
		sub := "fr"
		if strings.HasPrefix(s.Tag, "m.") {
			sub = "ma"
		}
		o = append(o, M{"id": ownSet + s.ID, "s": sub, "kind": "retry", "b": s.Parts[0].Book, "ref": s.ID, "title": s.Tag, "due": "", "note": "", "at": s.CreatedAt})
	}
	return o
}

// practiceBack undoes practiceOff, when nothing took its place meanwhile. status 0 = done.
func practiceBack(kid, id string) (status int, msg string) {
	if !reRetry.MatchString("/api/retry/"+id) || strings.Contains(id, "/") {
		return 404, "no such practice"
	}
	s := retryLoad(kid, id)
	if s == nil {
		return 404, "no such practice"
	}
	if s.Off == "" { // it was finished when the task was removed
		return 0, ""
	}
	busy := !isMix(s.Tag) && practiceBusy(kid, s.Tag) != ""
	if isMix(s.Tag) {
		taken := practiceTaken(kid)
		for _, p := range s.Parts {
			for _, q := range p.Items {
				busy = busy || contains(taken, practiceItem(&kRow{book: p.Book, ex: p.Ex, n: q.N}))
			}
		}
	}
	if busy {
		return 409, "This is on the list already."
	}
	s.Off = ""
	retrySave(kid, s)
	return 0, ""
}

// taskBack puts a removed task back where it was: the same id, day and practice.
func taskBack(kid string, o M, l A, id string) (A, int, string) {
	if ref, ok := strings.CutPrefix(id, ownSet); ok {
		status, msg := practiceBack(kid, ref)
		return l, status, msg
	}
	gone := asA(o["removed"])
	for i, v := range gone {
		t := asM(v)
		if !jsEq(t["id"], id) {
			continue
		}
		if jsEq(t["kind"], "retry") {
			if status, msg := practiceBack(kid, jsStrOr(t["ref"], "")); status != 0 {
				return l, status, msg
			}
		} else if !taskDone(kid, t) {
			for _, y := range l {
				if z := asM(y); jsEq(z["kind"], t["kind"]) && jsEq(z["b"], t["b"]) && jsEq(z["ref"], t["ref"]) && !taskDone(kid, z) {
					return l, 409, "This is on the list already."
				}
			}
		}
		o["removed"] = append(append(A{}, gone[:i]...), gone[i+1:]...)
		n := 0
		for n < len(l) && jsStrOr(asM(l[n])["at"], "") <= jsStrOr(t["at"], "") {
			n++
		}
		return append(append(append(A{}, l[:n]...), v), l[n:]...), 0, ""
	}
	return l, 404, "no such task"
}

func practiceOff(kid, id string) {
	if s := retryLoad(kid, id); s != nil && s.view(kid, true)["closed"] == false {
		s.Off = isoNow() // what the child has done of it stays
		retrySave(kid, s)
	}
}

// practiceTaken: the questions that are in a practice which is not finished.
func practiceTaken(kid string) []string {
	o := []string{}
	for _, s := range retrySets(kid) {
		if s.view(kid, true)["closed"] != false {
			continue
		}
		for _, p := range s.Parts {
			for _, q := range p.Items {
				o = append(o, practiceItem(&kRow{book: p.Book, ex: p.Ex, n: q.N}))
			}
		}
	}
	return o
}

// practiceNew: a parent has chosen questions of one point, or of several (isMix). All of them must be mistakes that can be practised, else nothing is made.
func practiceNew(kid, tag string, items []string) (s *ReSet, title string, status int, msg string) {
	want := map[string]bool{}
	for _, x := range items {
		want[x] = true
	}
	if len(want) == 0 || len(want) > retryMax {
		return nil, "", 400, "Choose 1 to 15 questions."
	}
	l, _ := retryRows(kid, tag, kFilter{}, true, true, mastered(retrySets(kid)))
	l = pick2(l, func(r *kRow) bool { return want[practiceItem(r)] })
	if len(l) != len(want) {
		return nil, "", 400, "One of these questions cannot be practised."
	}
	if !isMix(tag) && practiceBusy(kid, tag) != "" {
		return nil, "", 409, "This is on the list already."
	}
	if isMix(tag) {
		for _, x := range practiceTaken(kid) {
			if want[x] {
				return nil, "", 409, "This is on the list already."
			}
		}
		return retryMake(kid, tag, l, ""), "Practise again: mixed questions", 200, ""
	}
	sub, name := "fr", "fr"
	if strings.HasPrefix(tag, "m.") {
		sub, name = "ma", "en"
	}
	return retryMake(kid, tag, l, ""), "Practise again: " + jsStrOr(subTags(sub)[tag][name], tag), 200, ""
}
func pick2(l []kRow, f func(*kRow) bool) []kRow {
	o := []kRow{}
	for i := range l {
		if f(&l[i]) {
			o = append(o, l[i])
		}
	}
	return o
}

// courseLesson: a lesson of course.json and the book its exercises are in.
func courseLesson(book, id string) (M, string) {
	if !reBookRef.MatchString(book) {
		return nil, ""
	}
	co := asM(jsonCached(filepath.Join(PUB, "books", book, "course.json")))
	uses := jsStrOr(co["uses"], book)
	for _, s := range asA(co["sections"]) {
		for _, l := range asA(asM(s)["les"]) {
			if jsEq(asM(l)["id"], id) {
				return asM(l), uses
			}
		}
	}
	return nil, ""
}

func tasksAPI(c *Ctx, kid string) {
	x := M{}
	if c.method != "GET" {
		if !c.parent {
			errMsg(c, 403, "parent only")
			return
		}
		x = c.body()
		kid = jsStrOr(x["kid"], "")
	}
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	o := readM(planFile(kid))
	if c.method != "GET" {
		o = readStrict(planFile(kid))
	}
	l := asA(o["tasks"])
	switch c.method {
	case "GET":
	case "POST":
		kind, b, ref, title, sub := jsStrOr(x["kind"], ""), jsStrOr(x["b"], ""), jsStrOr(x["ref"], ""), "", "fr"
		switch kind {
		case "lesson":
			if v, _ := courseLesson(b, ref); v != nil && kidHasBook(kid, b) {
				title = jsStrOr(v["t"], ref)
			}
		case "set":
			if reBookRef.MatchString(b) {
				if meta := bookMeta(b); mathMay(findKid(kid), b) {
					for _, s := range allSets(kidMeta(findKid(kid), b, meta), M{}) {
						if jsEq(s["id"], ref) {
							title, sub = jsStrOr(s["title"], ref), "ma"
						}
					}
				}
			}
		case "retry":
			if s := retryLoad(kid, ref); s != nil {
				title = s.Tag
				if strings.HasPrefix(s.Tag, "m.") {
					sub = "ma"
				}
			}
		}
		due := jsStrOr(x["due"], "")
		if tag := jsStrOr(x["tag"], ""); kind == "retry" && tag != "" && (due == "" || reDay.MatchString(due)) { // the set and the task in one go
			s, name, status, msg := practiceNew(kid, tag, strList(x["items"]))
			if s == nil {
				errMsg(c, status, msg)
				return
			}
			ref, b, title, sub = s.ID, s.Parts[0].Book, name, "fr"
			if strings.HasPrefix(tag, "m.") {
				sub = "ma"
			}
		}
		if title == "" || (due != "" && !reDay.MatchString(due)) {
			errMsg(c, 400, "bad task")
			return
		}
		for _, v := range l {
			if t := asM(v); jsEq(t["kind"], kind) && jsEq(t["b"], b) && jsEq(t["ref"], ref) && !taskDone(kid, t) {
				errMsg(c, 409, "This is on the list already.")
				return
			}
		}
		if len(l) >= 300 {
			l = l[len(l)-299:]
		}
		l = append(l, M{"id": "t" + randHex(5), "s": sub, "kind": kind, "b": b, "ref": ref, "title": title, "due": due, "note": short(x["note"], 300), "at": isoNow()})
	case "DELETE":
		k := A{}
		for _, v := range l {
			t := asM(v)
			if !jsEq(t["id"], x["id"]) {
				k = append(k, v)
				continue
			}
			if jsEq(t["kind"], "retry") {
				practiceOff(kid, jsStrOr(t["ref"], ""))
			}
			gone := append(asA(o["removed"]), v) // for "undo"
			o["removed"] = gone[max(0, len(gone)-20):]
		}
		if id, ok := strings.CutPrefix(jsStrOr(x["id"], ""), ownSet); ok && reRetry.MatchString("/api/retry/"+id) && !strings.Contains(id, "/") {
			practiceOff(kid, id)
		}
		l = k
	case "PATCH":
		var status int
		var msg string
		if x["back"] == true {
			l, status, msg = taskBack(kid, o, l, jsStrOr(x["id"], ""))
		} else {
			status, msg = 404, "no such task"
			due, ok := x["due"].(string)
			for _, v := range l {
				if t := asM(v); jsEq(t["id"], x["id"]) {
					if status, msg = 400, "bad date"; ok && (due == "" || reDay.MatchString(due)) {
						t["due"], status = due, 0
					}
				}
			}
		}
		if status != 0 {
			errMsg(c, status, msg)
			return
		}
	default:
		errMsg(c, http.StatusMethodNotAllowed, "bad method")
		return
	}
	if c.method != "GET" {
		o["tasks"] = l
		writeJ(planFile(kid), o)
	}
	var set *statSet
	if c.parent {
		set = statRows(kid)
	}
	view := func(l A) A {
		r := A{}
		for _, v := range l {
			t := M{}
			for k, y := range asM(v) {
				t[k] = y
			}
			t["done"] = taskDone(kid, t)
			if set != nil {
				taskProgress(kid, t, set)
			}
			r = append(r, t)
		}
		return r
	}
	o = M{"tasks": view(l)}
	if c.parent {
		o["own"] = view(ownSets(kid, l))
	}
	send(c, 200, o, nil)
}

// phrasesAPI: the parent's own common comments, one list for all children.
func phrasesAPI(c *Ctx) {
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	s := readM(weightFile())
	if c.method == "PATCH" {
		s = readStrict(weightFile())
		l := A{}
		for _, v := range asA(c.body()["list"]) {
			if t := short(v, 200); t != "" && len(l) < 30 {
				l = append(l, t)
			}
		}
		s["phrases"] = l
		writeJ(weightFile(), s)
	}
	l := asA(s["phrases"])
	if l == nil {
		l = A{}
	}
	send(c, 200, M{"list": l}, nil)
}
