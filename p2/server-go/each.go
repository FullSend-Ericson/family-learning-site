// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Checking one exercise at a time (the child's new pages) and the child's home page.
   POST /api/math/check {set, attempt, qid, ans, seen, sec}  the first check counts, the second is the correction of the statistics; more: correct.go.
   GET  /api/home                                 what the home page shows: work of the last days, goals, homework, where to go on.
   An attempt keeps its shape: rounds[0] holds the first checks, rounds[1] the second ones, each with the time in q[qid].at.
   each:true marks an attempt whose questions are handed in one by one; without it a round always holds the whole set. */

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
)

// checksOf: how often a question of an attempt was handed in.
func checksOf(a M, qid string) int {
	l := asA(a["rounds"])
	if !truthy(a["each"]) {
		return len(l)
	}
	n := 0
	for _, r := range l {
		if asM(asM(asM(r)["q"])[qid]) == nil {
			break
		}
		n++
	}
	return n
}

// closedQ: nothing is left to do for the child.
func closedQ(a M, qid string) bool {
	n := checksOf(a, qid)
	return n >= 2 || (n == 1 && truthy(a["each"]) && effIs(a, qid, 0, "c"))
}

// handedIn: closed, or waiting for a parent.
func handedIn(a M, qid string) bool {
	return closedQ(a, qid) || (truthy(a["each"]) && waitingQ(a, qid))
}

func setHandedIn(a M, qids []string) bool {
	for _, q := range qids {
		if !handedIn(a, q) {
			return false
		}
	}
	return len(qids) > 0
}

// checkedAt: when a question was handed in for the first time.
func checkedAt(a M, qid string) string {
	l := asA(a["rounds"])
	if len(l) == 0 {
		return ""
	}
	r := asM(l[0])
	return jsStrOr(asM(asM(r["q"])[qid])["at"], jsStrOr(r["at"], ""))
}

func checkAPI(c *Ctx, book string, meta M) {
	if c.parent {
		errMsg(c, 403, "children only")
		return
	}
	b, kid := c.body(), c.me.ID
	st, qid := load(kid, book), jsStrOr(b["qid"], "")
	var set M
	for _, s := range allSets(meta, st) {
		if jsEq(s["id"], b["set"]) && contains(strList(s["qids"]), qid) {
			set = s
		}
	}
	key := asM(keysOf(book)[qid])
	if set == nil || key == nil {
		errMsg(c, 404, "no such question")
		return
	}
	a := latestOf(st, set["id"])
	if a == nil {
		a = newMathAttempt(set["id"])
		st["attempts"] = append(asA(st["attempts"]), a)
	} else if truthy(b["attempt"]) && !jsEq(b["attempt"], a["id"]) {
		errMsg(c, 409, "This is not the current attempt. Reload the page.")
		return
	}
	if !editableQ(a, qid) {
		errMsg(c, 409, "This question is finished.")
		return
	}
	r := triesOf(a, qid)
	if v, ok := b["seen"]; ok && !jsEq(v, float64(r)) { // two devices: this page does not know the last check; nothing is marked, no chance is used
		errMsg(c, 409, "This question was already checked, maybe on another device.")
		return
	}
	ans, wkey := cleanAns(b["ans"]), jsStr(a["id"])+"-"+qid
	res, stt, write := gradeQ(key, ans)
	filled := false
	for _, v := range ans {
		filled = filled || jsTrim(jsStrOr(v, "")) != ""
	}
	if len(res) > 0 && !filled {
		errMsg(c, 400, "Write an answer first.")
		return
	}
	if waits(key) && inkEmpty(kid, book, wkey) && len(workList(kid, book)[wkey]) == 0 {
		errMsg(c, 400, "Write your explanation too, or add a photo of it.")
		return
	}
	if write && len(res) == 0 && inkEmpty(kid, book, wkey) && len(workList(kid, book)[wkey]) == 0 {
		errMsg(c, 400, "Write your answer or add a photo first.")
		return
	}
	draft := asM(a["draft"])
	if draft == nil {
		draft = M{}
		a["draft"] = draft
	}
	draft[qid] = ans
	e := M{"st": stt, "res": res, "at": isoNow(), "kv": kvOf(key)} // A3: version of the answer
	if h := hintsOf(key, ans); len(h) > 0 {
		e["hint"] = h // why a field has no ✓: right value in another form, or the parent looks at it
	}
	if n := secOf(b["sec"]); n > 0 {
		e["sec"] = n // 1b: seconds the child worked for this check
	}
	if checksOf(a, qid) >= 2 {
		e["ans"] = ans
		moreAdd(a, qid, e)
	} else {
		a["each"] = true
		l := asA(a["rounds"])
		if r == len(l) {
			l = append(l, M{"at": isoNow(), "q": M{}, "ans": M{}})
			a["rounds"] = l
		}
		rd := asM(l[r])
		if asM(rd["ans"]) == nil {
			rd["ans"] = M{}
		}
		asM(rd["q"])[qid] = e
		asM(rd["ans"])[qid] = ans
	}
	stampMath(a)
	keepInk(kid, book, a, qid, r)
	a["updatedAt"] = isoNow()
	save(kid, book, st)
	send(c, 200, kidAttempt(a), nil)
}

/* ---------- home page ---------- */

func attemptHasWork(a M, qids []string) bool {
	if a == nil {
		return false
	}
	if len(asA(a["rounds"])) > 0 {
		return true
	}
	dr, ink := asM(a["draft"]), asM(a["inked"])
	for _, q := range qids {
		if truthy(ink[q]) {
			return true
		}
		for _, v := range asM(dr[q]) {
			if strings.TrimSpace(jsStr(v)) != "" {
				return true
			}
		}
	}
	return false
}

// nextMath: the set to go on with: the one worked on last, or the next one of the book that is not finished.
func nextMath(kid, id string) M {
	meta, st := bookMeta(id), load(kid, id)
	var sets []M
	for _, cv := range asA(meta["chapters"]) {
		for _, sv := range asA(asM(cv)["sets"]) {
			if !extraSet(asM(sv)) {
				sets = append(sets, asM(sv))
			}
		}
	}
	row := func(s M) M {
		a, q := latestOf(st, s["id"]), strList(s["qids"])
		n := 0
		for _, x := range q {
			if a != nil && handedIn(a, x) {
				n++
			}
		}
		at := ""
		if attemptHasWork(a, q) {
			at = jsStrOr(a["updatedAt"], "")
		}
		return M{"b": id, "set": s["id"], "kind": s["kind"], "title": s["title"], "done": n, "of": len(q), "at": at}
	}
	best, last := -1, ""
	for i, s := range sets {
		if x := row(s); x["at"].(string) > last {
			best, last = i, x["at"].(string)
		}
	}
	if best < 0 {
		best = 0
	}
	for k := 0; k < len(sets); k++ {
		if x := row(sets[(best+k)%len(sets)]); x["done"].(int) < x["of"].(int) {
			x["at"] = last
			return x
		}
	}
	return nil
}

// weakFor: what to practise in one subject: begun practice sets first, then the weakest points. At most two.
func weakFor(kid string, math bool) A {
	bs, sub, w2 := kidBooks(kid, false), "fr", 1.0
	if math {
		bs, sub, w2 = kidMathBooks(kid, false), "ma", moreWeight()
	}
	tags, book := map[string]M{}, map[string]string{}
	for _, b := range bs {
		if k := knowBook(b); k != nil {
			for t, v := range k.tags {
				tags[t], book[t] = v, b
			}
		}
	}
	o, seen, sets := A{}, map[string]bool{}, []*ReSet{}
	rows, selfs, _ := knowRows(kid, bs, kFilter{})
	if math {
		rows = dropMore(rows, w2)
	}
	add := func(t string, x M) {
		if v := tags[t]; v != nil && !seen[t] && len(o) < 2 {
			seen[t] = true
			x["s"], x["tag"], x["b"], x["n"], x["fr"], x["en"] = sub, t, book[t], v["n"], v["fr"], v["en"]
			x["learn"] = learnFor(kid, t, math, bs, rows, tags) // where the point is taught: "Learn first"
			o = append(o, x)
		}
	}
	for _, s := range retrySets(kid) {
		if strings.HasPrefix(s.Tag, "m.") == math {
			sets = append(sets, s)
		}
	}
	for i := len(sets) - 1; i >= 0; i-- {
		if v := sets[i].view(kid, false); v["closed"] != true {
			add(sets[i].Tag, M{"set": sets[i].ID})
		}
	}
	st := knowStats(rows, selfs, tags, mastered(sets), w2)
	var l struct {
		Weak []string
		Tags map[string]struct{ Left, Can float64 }
	}
	b, _ := json.Marshal(st)
	json.Unmarshal(b, &l)
	for _, t := range l.Weak {
		if k := l.Tags[t]; k.Can > 0 {
			add(t, M{"left": k.Left})
		}
	}
	return o
}

func homeAPI(c *Ctx) {
	kid := c.me.ID
	if c.parent {
		kid = c.q.Get("kid")
	}
	if findKid(kid) == nil || c.method != "GET" {
		errMsg(c, 404, "not found")
		return
	}
	from, acts := time.Now().UTC().AddDate(0, 0, -8).Format("2006-01-02"), A{}
	ma, _ := maReport(kid)
	fr := frReport(kid)
	last := M{}
	for _, v := range append(append(append(A{}, fr...), ma...), enReport(kid)...) {
		x := asM(v)
		at, s := jsStrOr(x["at"], ""), jsStr(x["s"])
		if s == "ma" && !mathMay(findKid(kid), jsStrOr(x["b"], "")) { // a closed book is not the last one worked on
		} else if at > jsStrOr(asM(last[s])["at"], "") {
			last[s] = M{"at": at, "b": x["b"], "id": x["id"]}
		}
		n := jsNumOr0(x["n"])
		if s == "ma" && !jsEq(x["r1"], "open") {
			n = 1
		}
		if at >= from && n > 0 {
			acts = append(acts, A{s, at, n})
		}
	}
	for _, v := range reReport(kid) {
		x := asM(v)
		for at, n := range asM(x["marks"]) {
			if at >= from {
				acts = append(acts, A{x["s"], at, n})
			}
		}
	}
	math := A{}
	for _, bk := range kidMathBooks(kid, false) {
		if x := nextMath(kid, strings.TrimPrefix(bk, mathPre)); x != nil {
			math = append(math, x)
		}
	}
	o := readM(planFile(kid))
	tasks := A{}
	for _, v := range asA(o["tasks"]) {
		t := M{}
		for k, y := range asM(v) {
			t[k] = y
		}
		if jsEq(t["kind"], "set") && !mathMay(findKid(kid), jsStrOr(t["b"], "")) {
			continue // the book was closed again
		}
		t["done"] = taskDone(kid, t)
		if t["done"] != true || jsStrOr(t["at"], "") >= from {
			tasks = append(tasks, t)
		}
	}
	weak := append(weakFor(kid, true), weakFor(kid, false)...)
	goals := asM(o["goals"])
	if goals == nil {
		goals = M{}
	}
	sort.SliceStable(acts, func(i, j int) bool { return jsStr(asA(acts[i])[1]) < jsStr(asA(acts[j])[1]) })
	send(c, 200, M{"acts": acts, "goals": goals, "tasks": tasks, "math": math, "last": last, "weak": weak, "review": reviewHome(kid)}, nil)
}
