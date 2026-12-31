// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* French writing marked by an AI (phase 3, docs/plan-3e.md). The AI (Claude on the Mac) is the first marker, the parent the second; nothing counts and the child
   sees nothing before the parent has confirmed. The grid is the official one of the DELF B2: five criteria, each 0, 1, 3 or 5, 25 in all.
   The program and not the AI counts the words and applies the official rules about the length and about what is off the subject (essayRules).
   Parent:  POST /api/agent/run {kid, kind: "essay", ids: ["book|exercise"], effort} (agentrun.go)
            POST /api/ex/essay?kid= {book, id, key, pts: {task, coherence, socio, lexis, grammar} | null, comment: {zh, en, fr}}   pts null: class work without a score
   Both:    GET /api/ex/<book>/<id> has essay (essayView)
   Program: GET /api/agent/jobs has essays: [...]; GET /api/agent/page?kid=&book=&id=&n= a page of the book that belongs to the task;
            POST /api/agent/essay {kid, book, id, key, essay, final} answers {bad: [reasons]}: write it again; or {kid, book, id, key, fail}
   essay/<book>~<exercise>.json in the child's folder, apart from the text: {schemaVersion, subject, book, id, key, auto, model, effort, tries, fail, sug, mark, old: [{key, mark}]}
   key belongs to one text: when the child writes it once more, the suggestion is void and the mark goes to old. The comment is kept where every comment on French is (ex.go). */

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const essayRef = "|E" // the end of the name of a writing in a run

var essayCrit = []string{"task", "coherence", "socio", "lexis", "grammar"}

func essayFile(kid, book, id string) string {
	return filepath.Join(kidRoot(kid), "essay", book+"~"+id+".json")
}
func essayLoad(kid, book, id string) M { return readStrict(essayFile(kid, book, id)) }
func essaySave(kid string, r M) {
	r["schemaVersion"], r["subject"] = recSchema, "french"
	writeJ(essayFile(kid, jsStr(r["book"]), jsStr(r["id"])), r)
}

/* ---------- counting and rules ---------- */

// essayWords counts as the official rules do: a word is what stands between two spaces ("c'est-à-dire" is one). A sign alone is none.
func essayWords(s string) (n int) {
	for _, w := range strings.Fields(s) {
		if strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			n++
		}
	}
	return
}

var reEssayNeed = regexp.MustCompile(`(?i)(\d+)(?:\s*à\s*\d+)?\s+mots(\s+(?:ou|de|et)\s|\s+max)?`)

// essayNeed: how many words the task asks for; 0 = it names no length, or only one it must not go beyond.
func essayNeed(x M) int {
	if w := asM(x["words"]); w != nil {
		return int(jsNumOr0(w["min"]))
	}
	for _, m := range reEssayNeed.FindAllStringSubmatch(jsStrOr(x["inst"], ""), -1) {
		if m[2] == "" { // else "10 mots de la liste", "10 mots ou expressions", "250 mots maximum"
			n, _ := strconv.Atoi(m[1])
			return n
		}
	}
	return 0
}

// essayDelf: a task of the examination, not of the class.
func essayDelf(id string, x M) bool {
	return strings.HasSuffix(id, "-delf-pe") || strings.Contains(jsStrOr(x["section"], ""), "DELF B2 - Production écrite")
}

// essayRules: the official limits (grid of the DELF B2, "Anomalies"). why: blank, short, theme, genre, off or "".
func essayRules(in map[string]int, words, need int, theme, genre bool) (map[string]int, string) {
	o := map[string]int{}
	top := func(n int, keys ...string) {
		for _, k := range keys {
			o[k] = min(o[k], n)
		}
	}
	for _, k := range essayCrit {
		o[k] = in[k]
	}
	switch {
	case words == 0:
		top(0, essayCrit...)
		return o, "blank"
	case words*2 < need: // less than half: 124 of 250
		top(0, essayCrit...)
		return o, "short"
	case theme && genre:
		top(0, "task", "coherence", "socio")
		top(1, "lexis", "grammar")
		return o, "off"
	case theme:
		top(3, "task", "lexis")
		return o, "theme"
	case genre:
		top(1, "task", "coherence")
		return o, "genre"
	}
	return o, ""
}

func essaySum(p map[string]int) (n int) {
	for _, k := range essayCrit {
		n += p[k]
	}
	return
}

// essayScore reads one score; ok: it is a number and one of 0, 1, 3, 5.
func essayScore(v any) (n int, ok bool) {
	n, err := strconv.Atoi(jsStr(v))
	_, text := v.(string)
	return n, err == nil && !text && (n == 0 || n == 1 || n == 3 || n == 5)
}

// essayPts reads the five scores; nil: one is missing or wrong.
func essayPts(get func(string) any) map[string]int {
	o := map[string]int{}
	for _, k := range essayCrit {
		v, ok := essayScore(get(k))
		if !ok {
			return nil
		}
		o[k] = v
	}
	return o
}

/* ---------- the check of a suggestion ---------- */

var essaySame = strings.NewReplacer("’", "'", "‘", "'", "«", `"`, "»", `"`, "“", `"`, "”", `"`, "…", "...")

func essayPlain(s string) string {
	return strings.Join(strings.Fields(essaySame.Replace(exNFC.Replace(s))), " ")
}

// essayCheck: what is wrong with it; empty = the parent may see it.
func essayCheck(d M, text string, delf bool) (bad []string) {
	say := func(s string, a ...any) { bad = append(bad, fmt.Sprintf(s, a...)) }
	plain := essayPlain(text)
	in := func(v any) bool {
		s, _ := v.(string)
		s = essayPlain(s)
		return s != "" && strings.Contains(plain, s)
	}
	tri := func(at string, v any) {
		for _, g := range lessonLangs {
			if s, _ := asM(v)[g].(string); strings.TrimSpace(s) == "" {
				say("%s: %s is missing", at, g)
			}
		}
	}
	for _, k := range []string{"offTheme", "offGenre", "noScore"} {
		if _, ok := d[k].(bool); !ok {
			say("%s must be true or false", k)
		}
	}
	if d["noScore"] == true && delf {
		say("noScore: a task of the DELF always has a score")
	}
	if d["noScore"] != true {
		c := asM(d["crit"])
		for _, k := range essayCrit {
			x := asM(c[k])
			n, ok := essayScore(x["score"])
			if !ok {
				say("%s: the score must be 0, 1, 3 or 5", k)
			}
			q := asA(x["quotes"])
			if len(q) == 0 && n != 0 {
				say("%s: a quotation from the text is missing", k)
			}
			for _, v := range q {
				if !in(v) {
					say("%s: the quotation %q is not in the text", k, short(v, 80))
				}
			}
			tri(k+" why", x["why"])
		}
	}
	tri("comment", d["comment"])
	for i, v := range asA(d["needs"]) {
		if x := asM(v); short(x["need"], 9) == "" || !slices.Contains([]string{"yes", "partly", "no"}, jsStr(x["st"])) {
			say("needs %d: need and st (yes, partly, no) must be there", i+1)
		}
	}
	for i, v := range asA(d["fixes"]) {
		x := asM(v)
		if to, _ := x["to"].(string); !in(x["from"]) || strings.TrimSpace(to) == "" || essayPlain(to) == essayPlain(jsStr(x["from"])) {
			say("correction %d: %q must be in the text, and its correction must be different", i+1, short(x["from"], 80))
		}
		tri(fmt.Sprintf("correction %d why", i+1), x["why"])
	}
	return bad[:min(len(bad), lessonBads)]
}

// essayTidy keeps only the fields that are known, at sensible lengths.
func essayTidy(d M) M {
	tri := func(v any, n int) M {
		o := M{}
		for _, g := range lessonLangs {
			o[g] = short(asM(v)[g], n)
		}
		return o
	}
	o := M{"offTheme": d["offTheme"], "offGenre": d["offGenre"], "noScore": d["noScore"], "comment": tri(d["comment"], 1000), "note": short(d["note"], 1000)}
	if d["noScore"] != true {
		c := M{}
		for _, k := range essayCrit {
			x, q := asM(asM(d["crit"])[k]), A{}
			for _, v := range asA(x["quotes"])[:min(4, len(asA(x["quotes"])))] {
				q = append(q, short(v, 400))
			}
			c[k] = M{"score": x["score"], "quotes": q, "why": tri(x["why"], 1000)}
		}
		o["crit"] = c
	}
	needs, fixes := A{}, A{}
	for _, v := range asA(d["needs"])[:min(12, len(asA(d["needs"])))] {
		x := asM(v)
		needs = append(needs, M{"need": short(x["need"], 300), "st": x["st"], "proof": short(x["proof"], 400)})
	}
	for _, v := range asA(d["fixes"])[:min(40, len(asA(d["fixes"])))] {
		x := asM(v)
		fixes = append(fixes, M{"from": short(x["from"], 400), "to": short(x["to"], 400), "why": tri(x["why"], 500)})
	}
	o["needs"], o["fixes"] = needs, fixes
	return o
}

/* ---------- one writing ---------- */

// essayX: the task as it stands in the book; nil = no writing.
func essayX(book, id string) M {
	if _, maths := mathOf(book); maths || !reBookRef.MatchString(book) {
		return nil
	}
	if b := knowBook(book); b != nil && b.ex[id] != nil && jsEq(b.ex[id].x["type"], "writing") {
		return b.ex[id].x
	}
	return nil
}

func essayKey(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:8])
}

// essayText: what the child has handed in; "" = nothing, or it is still being written.
func essayText(r *ExRec) string {
	if r == nil || r.State != "closed" || strings.TrimSpace(r.Draft["x"]) == "" {
		return ""
	}
	return r.Draft["x"]
}

// essayNow: the record for this text. Another text before: its mark goes to old, everything else of it is void.
func essayNow(kid, book, id, text string) M {
	r := essayLoad(kid, book, id)
	key := essayKey(text)
	if jsEq(r["key"], key) {
		return r
	}
	n := M{"book": book, "id": id, "key": key}
	old := asA(r["old"])
	if r["mark"] != nil {
		old = append(old, M{"key": r["key"], "mark": r["mark"]})
	}
	if len(old) > 0 {
		n["old"] = old
	}
	return n
}

func essayState(r M) string {
	switch {
	case truthy(r["auto"]):
		return "queued"
	case r["mark"] != nil:
		return "done"
	case r["sug"] != nil:
		return "sug"
	case jsNumOr0(r["tries"]) >= runTries:
		return "fail"
	}
	return "none"
}

// essayView: for the parent everything, for the child only what the parent has confirmed.
func essayView(kid, book, id string, rec *ExRec, parent bool) M {
	x, text := essayX(book, id), essayText(rec)
	if x == nil || text == "" {
		return nil
	}
	r := essayNow(kid, book, id, text)
	st, mark, delf := essayState(r), asM(r["mark"]), essayDelf(id, x)
	o := M{"st": st}
	if l := essayLevel(book); l != "" { // only a book that says so
		o["level"] = l
	}
	if len(asA(r["old"])) > 0 { // the first mark is the score
		if m := asM(asM(asA(r["old"])[0])["mark"]); m["total"] != nil {
			o["first"] = m["total"]
		}
	}
	if mark != nil {
		for _, k := range []string{"pts", "total", "crit", "fixes", "at", "rule"} {
			if mark[k] != nil {
				o[k] = mark[k]
			}
		}
	}
	if !parent {
		if o["st"] = "done"; mark == nil {
			o["st"] = "wait"
			return o
		}
		o["delf"], o["words"], o["need"] = delf, essayWords(text), essayNeed(x)
		return o
	}
	o["key"], o["delf"], o["words"], o["need"] = r["key"], delf, essayWords(text), essayNeed(x)
	if r["sug"] != nil {
		o["sug"] = r["sug"]
	}
	if st == "fail" {
		o["why"] = r["fail"]
	}
	return o
}

/* ---------- the parent ---------- */

// essayGive: POST /api/ex/essay
func essayGive(c *Ctx, kid string) {
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	if c.method != "POST" {
		errMsg(c, 405, "method not allowed")
		return
	}
	b := c.body()
	book, id := jsStrOr(b["book"], ""), jsStrOr(b["id"], "")
	x := essayX(book, id)
	if x == nil {
		errMsg(c, 404, "no such writing")
		return
	}
	rec := exLoad(kid, book, id)
	text := essayText(rec)
	if text == "" || !jsEq(b["key"], essayKey(text)) {
		errMsg(c, 409, "The text has changed. Load the page again.")
		return
	}
	r := essayNow(kid, book, id, text)
	sug, words, need := asM(r["sug"]), essayWords(text), essayNeed(x)
	m := M{"at": isoNow(), "words": words, "need": need, "delf": essayDelf(id, x)}
	if l := essayLevel(book); l != "" {
		m["level"] = l
	}
	if b["pts"] != nil {
		pts := essayPts(func(k string) any { return asM(b["pts"])[k] })
		if pts == nil {
			errMsg(c, 400, "each score is 0, 1, 3 or 5")
			return
		}
		m["pts"], m["total"] = pts, essaySum(pts)
	} else if essayDelf(id, x) || sug["noScore"] != true {
		errMsg(c, 400, "the five scores are missing")
		return
	}
	for _, k := range []string{"crit", "fixes", "rule", "model"} {
		if sug[k] != nil {
			m[k] = sug[k]
		}
	}
	if was := asM(r["mark"]); was != nil { // the parent changed the own mark: what it was stays
		m["was"] = append(asA(was["was"]), M{"at": was["at"], "pts": was["pts"], "total": was["total"]})
	}
	r["mark"] = m
	for _, k := range []string{"auto", "tries", "fail"} {
		delete(r, k)
	}
	essaySave(kid, r)
	if b["comment"] != nil {
		w := asM(b["comment"])
		n := &ExComment{Zh: short(w["zh"], 1000), En: short(w["en"], 1000), Fr: short(w["fr"], 1000), At: isoNow()}
		if n.Zh+n.En+n.Fr == "" {
			n = nil
		}
		rec.Comment = n
		exWrite(kid, rec)
	}
	send(c, 200, M{"essay": essayView(kid, book, id, rec, true)}, nil)
}

// essayIDs: the writings a parent chose, "book|exercise"; marked ones too (asked again).
func essayIDs(kid string, ids A) []runQ {
	l := []runQ{}
	for _, v := range ids {
		book, id, _ := strings.Cut(jsStrOr(v, ""), "|")
		if essayX(book, id) != nil && essayText(exLoad(kid, book, id)) != "" {
			l = append(l, runQ{kid: kid, book: book, qid: id + essayRef, task: "essay"})
		}
	}
	return l
}

func essayQueue(l []runQ, model, effort string) {
	for _, q := range l {
		id := strings.TrimSuffix(q.qid, essayRef)
		r := essayNow(q.kid, q.book, id, essayText(exLoad(q.kid, q.book, id)))
		r["auto"], r["model"], r["effort"] = isoNow(), model, effort
		delete(r, "tries")
		delete(r, "fail")
		essaySave(q.kid, r)
	}
}

/* ---------- the program ---------- */

// essayPages: pages of the book that belong to the task, as files below the book.
func essayPages(book string, x M) (l []string) {
	for _, v := range strList(x["docs"]) {
		if f := filepath.Join("books", book, filepath.FromSlash(v)); strings.HasPrefix(f, filepath.Join("books", book)+string(filepath.Separator)) {
			l = append(l, f)
		}
	}
	return l[:min(len(l), 3)]
}

// essayJobs: the task and the text, no name of the child. An order for a text that was changed since is dropped.
func essayJobs() A {
	o := A{}
	for _, k := range users.Kids {
		o = append(o, kidEssayJobs(k)...)
	}
	return o
}

func kidEssayJobs(k *Kid) (o A) {
	defer func() {
		if e := recover(); e != nil {
			d, ok := e.(damaged)
			if !ok {
				panic(e)
			}
			log.Println("essay jobs, child left out:", d)
			o = nil
		}
	}()
	for _, n := range listF(filepath.Join(kidRoot(k.ID), "essay")) {
		name, ok := strings.CutSuffix(n, ".json")
		book, id, ok2 := strings.Cut(name, "~")
		if !ok || !ok2 {
			continue
		}
		r := essayLoad(k.ID, book, id)
		if !truthy(r["auto"]) {
			continue
		}
		x, text := essayX(book, id), essayText(exLoad(k.ID, book, id))
		if x == nil || !jsEq(r["key"], essayKey(text)) {
			delete(r, "auto")
			essaySave(k.ID, r)
			continue
		}
		pages := A{}
		for _, f := range essayPages(book, x) {
			pages = append(pages, filepath.Ext(f))
		}
		items := A{}
		for _, v := range asA(x["items"]) {
			items = append(items, asM(v)["text"])
		}
		o = append(o, M{"kid": k.ID, "book": book, "id": id, "key": r["key"], "model": r["model"], "effort": r["effort"], "version": exSettings(k.ID)["delf"], "level": essayLevel(book),
			"delf": essayDelf(id, x), "words": essayWords(text), "need": essayNeed(x), "section": x["section"], "inst": x["inst"], "passage": x["passage"], "items": items, "pages": pages, "text": text})
	}
	return o
}

// essayPage: one page of the book, only for a writing or an exercise that is queued.
func essayPage(c *Ctx) {
	kid, book, id := c.q.Get("kid"), c.q.Get("book"), c.q.Get("id")
	x := M(nil)
	n, err := strconv.Atoi(c.q.Get("n"))
	if findKid(kid) != nil && reBookRef.MatchString(book) && essayX(book, id) != nil && truthy(essayLoad(kid, book, id)["auto"]) {
		x = essayX(book, id)
	} else if findKid(kid) != nil && c.q.Get("open") != "" && openOf(book, id) != nil { // an exercise with open answers (exopen.go)
		x = openPaged(kid, book, id)
	}
	if x == nil || err != nil {
		errMsg(c, 404, "not found")
		return
	}
	l := essayPages(book, x)
	if n < 0 || n >= len(l) {
		errMsg(c, 404, "not found")
		return
	}
	c.stream(filepath.Join(PUB, l[n]), map[string]string{"Content-Type": "application/octet-stream", "Cache-Control": "no-store"}, false)
}

// essayResult: the program hands one in, or says why there is none.
func essayResult(c *Ctx, cfg M) {
	d := c.body()
	kid, book, id := jsStrOr(d["kid"], ""), jsStrOr(d["book"], ""), jsStrOr(d["id"], "")
	if findKid(kid) == nil || essayX(book, id) == nil {
		errMsg(c, 400, "bad writing")
		return
	}
	x, text := essayX(book, id), essayText(exLoad(kid, book, id))
	r := essayLoad(kid, book, id)
	if !truthy(r["auto"]) || !jsEq(d["key"], r["key"]) || !jsEq(r["key"], essayKey(text)) {
		errMsg(c, 409, "not queued")
		return
	}
	if run := asM(cfg["run"]); run != nil {
		runSign(run)
		writeJ(agentFile(), cfg)
	}
	if why := short(d["fail"], 300); why != "" {
		r["tries"], r["fail"] = jsNumOr0(r["tries"])+1, why
		if jsNumOr0(r["tries"]) >= runTries {
			delete(r, "auto")
		}
		essaySave(kid, r)
		send(c, 200, M{"bad": A{}}, nil)
		return
	}
	e, delf := asM(d["essay"]), essayDelf(id, x)
	if bad := essayCheck(e, text, delf); len(bad) > 0 {
		if d["final"] == true {
			r["tries"], r["fail"] = runTries, strings.Join(bad, "; ")
			delete(r, "auto")
			essaySave(kid, r)
		}
		send(c, 200, M{"bad": bad}, nil)
		return
	}
	s := essayTidy(e)
	s["at"], s["model"], s["effort"] = isoNow(), r["model"], r["effort"]
	if s["noScore"] != true {
		raw := essayPts(func(k string) any { return asM(asM(e["crit"])[k])["score"] })
		pts, rule := essayRules(raw, essayWords(text), essayNeed(x), e["offTheme"] == true, e["offGenre"] == true)
		s["raw"], s["pts"], s["total"], s["rule"] = raw, pts, essaySum(pts), rule
	}
	r["sug"] = s
	for _, k := range []string{"auto", "tries", "fail"} {
		delete(r, k)
	}
	essaySave(kid, r)
	send(c, 200, M{"bad": A{}}, nil)
}
