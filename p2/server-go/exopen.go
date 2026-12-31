// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Open answers of a French exercise (own words, reasons, table rows) marked by an AI (docs/plan-3g.md). The same way as in maths: a parent ticks answers, Claude on the
   Mac suggests, the parent decides; nothing counts and the child sees nothing before the parent has confirmed. What has a fixed answer is marked by the program and never sent.
   Parent:  POST /api/agent/run {kid, kind: "open", ids: ["book|exercise|k"], model, effort} (agentrun.go)
            POST /api/ex/open?kid= {book, id, v, key, marks: {k: 0|0.5|1}, notes: {k: {zh, en, fr}}, sugs: {k: at}, comment: {zh, en, fr}}   all marks of the exercise at once
   Both:    GET /api/ex/<book>/<id> has opens (openView)
   Program: GET /api/agent/jobs has opens: [...]; GET /api/agent/page?...&open=1 a page of the book that belongs to the exercise;
            POST /api/agent/open {kid, book, id, key, items: {k: {verdict, conf, comment, fixes, note} | {fail}}, final} answers {bad: {k: [reasons]}}
   k is the name of selfMax: "3" an item, "j3" the reason to item 3, "x" the whole exercise, "t0" a row of a table.
   open/<book>~<exercise>.json in the child's folder, apart from the answers: {schemaVersion, subject, book, id, key, items: {k: {auto, model, effort, tries, fail, sug, mark}}, old: [{key, marks}]}
   key belongs to these answers: when the child does the exercise once more, everything here is void and the marks go to old. The points stay where they always were (ExRec.Self). */

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const openRef = "|O" // the end of the name of an open answer in a run: "exercise~k|O"

var (
	reOpenTap = regexp.MustCompile(` ?#\d+ `)
	reOpenGap = regexp.MustCompile(`\s*\{\{\d+\}\}`)
	openPt    = map[string]float64{"c": 1, "p": 0.5, "w": 0}
	openKinds = []string{"grammar", "spelling", "accent"}
)

func openFile(kid, book, id string) string {
	return filepath.Join(kidRoot(kid), "open", book+"~"+id+".json")
}
func openLoad(kid, book, id string) M { return readStrict(openFile(kid, book, id)) }
func openSave(kid string, r M) {
	r["schemaVersion"], r["subject"] = recSchema, "french"
	writeJ(openFile(kid, jsStr(r["book"]), jsStr(r["id"])), r)
}

/* ---------- the exercise ---------- */

// openEx: an exercise with open answers; nil = none, or writing (essay.go), or maths.
type openEx struct {
	x    *kEx
	t    *ExTest
	spec *ExSpec
	key  [][]string
	info struct {
		Model   string     `json:"model"`
		Check   string     `json:"check"`
		Checked any        `json:"checked"`
		Table   [][]string `json:"table"`
		Items   map[string]struct {
			Model string `json:"model"`
		} `json:"items"`
	}
}

func openOf(book, id string) *openEx {
	if _, maths := mathOf(book); maths || !reBookRef.MatchString(book) {
		return nil
	}
	b := knowBook(book)
	if b == nil || b.ex[id] == nil || jsEq(b.ex[id].x["type"], "writing") {
		return nil
	}
	t := exFind(exTests(book), id)
	if t == nil || len(t.Spec[id].selfMax()) == 0 {
		return nil
	}
	o := &openEx{x: b.ex[id], t: t, spec: t.Spec[id], key: t.Key[id]}
	json.Unmarshal(t.Info[id], &o.info)
	return o
}

// keys: the names of the open answers in the order of the page.
func (o *openEx) keys() (l []string) {
	for _, it := range o.spec.Items {
		if it.Mark == "self" {
			l = append(l, it.N)
		}
		if it.Justify {
			l = append(l, "j"+it.N)
		}
	}
	switch o.spec.Whole {
	case "self":
		l = append(l, "x")
	case "table":
		for i := range o.spec.Rows {
			l = append(l, "t"+strconv.Itoa(i))
		}
	}
	return
}

// answer: what the child wrote there; "" = nothing.
func (o *openEx) answer(r *ExRec, k string) string {
	l := []string{}
	add := func(s string) {
		if s = strings.TrimSpace(s); strings.HasPrefix(s, "#") && reOpenTap.MatchString(s) { // words marked in a text: "#3 du #9 la"
			w := []string{}
			for _, p := range reOpenTap.Split(s, -1) {
				if p != "" {
					w = append(w, p)
				}
			}
			s = strings.Join(w, " · ")
		}
		if s != "" {
			l = append(l, s)
		}
	}
	if k == "x" || (len(k) > 1 && k[0] == 'j') {
		return strings.TrimSpace(r.Draft[k])
	}
	if o.spec.Whole == "table" && len(k) > 1 && k[0] == 't' {
		for j := range 10 {
			add(r.Draft[k+"."+strconv.Itoa(j)])
		}
		return strings.Join(l, " | ")
	}
	for _, it := range o.spec.Items {
		if it.N == k {
			for _, s := range it.Slots {
				add(r.Draft[strconv.Itoa(s)])
			}
			if len(it.Slots) == 0 {
				add(r.Draft[k])
			}
		}
	}
	return strings.Join(l, "\n")
}

// model: the answer of the book, or of the parent; "" = there is none.
func (o *openEx) model(k string) string {
	switch {
	case k == "x":
		return o.info.Model
	case o.spec.Whole == "table" && k[0] == 't':
		if i, err := strconv.Atoi(k[1:]); err == nil && i < len(o.info.Table) {
			return strings.Join(o.info.Table[i], " | ")
		}
		return ""
	}
	return o.info.Items[strings.TrimPrefix(k, "j")].Model
}

// openReady: the whole exercise is finished, or it is handed in and only waits for the parent's marks. Never half an exercise.
func openReady(o *openEx, r *ExRec) bool {
	return o != nil && r != nil && (r.State == "closed" || (r.Ready && !hasAuto(o.key)))
}

// openCan: the answers that can be sent: finished, and something is written.
func openCan(o *openEx, r *ExRec) []string {
	l := []string{}
	if openReady(o, r) {
		for _, k := range o.keys() {
			if o.answer(r, k) != "" {
				l = append(l, k)
			}
		}
	}
	return l
}

// openKey names these answers of this time.
func openKey(o *openEx, r *ExRec) string {
	h := sha256.New()
	fmt.Fprintf(h, "%q", r.CreatedAt)
	for _, k := range o.keys() {
		fmt.Fprintf(h, "%q%q", k, o.answer(r, k))
	}
	return hex.EncodeToString(h.Sum(nil)[:8])
}

/* ---------- the record beside the answers ---------- */

// openNow: the record for these answers. Of the answers before, only the marks are kept.
func openNow(kid, book, id string, o *openEx, rec *ExRec) M {
	r, key := openLoad(kid, book, id), openKey(o, rec)
	if jsEq(r["key"], key) {
		return r
	}
	n, old, marks := M{"book": book, "id": id, "key": key, "items": M{}}, asA(r["old"]), M{}
	for k, v := range asM(r["items"]) {
		if m := asM(v)["mark"]; m != nil {
			marks[k] = m
		}
	}
	if len(marks) > 0 {
		old = append(old, M{"key": r["key"], "marks": marks})
	}
	if len(old) > 0 {
		n["old"] = old
	}
	return n
}

func openState(e M) string {
	sug, mark := asM(e["sug"]), asM(e["mark"])
	switch {
	case truthy(e["auto"]):
		return "queued"
	case sug != nil && (mark == nil || jsStrOr(sug["at"], "") > jsStrOr(mark["at"], "")):
		return "sug"
	case mark != nil:
		return "done"
	case jsNumOr0(e["tries"]) >= runTries:
		return "fail"
	}
	return "none"
}

// openView: for the parent everything; for the child only what the parent has confirmed (the caller shows it only with the answers of the book).
func openView(kid, book, id string, rec *ExRec, parent bool) M {
	o := openOf(book, id)
	if !openReady(o, rec) {
		return nil
	}
	r, l := openNow(kid, book, id, o, rec), M{}
	for k, v := range asM(r["items"]) {
		e := asM(v)
		if !parent {
			if m := asM(e["mark"]); m != nil && (m["comment"] != nil || m["fixes"] != nil) {
				l[k] = M{"comment": m["comment"], "fixes": m["fixes"]}
			}
			continue
		}
		x := M{"st": openState(e)}
		for _, n := range []string{"sug", "mark"} {
			if e[n] != nil {
				x[n] = e[n]
			}
		}
		if x["st"] == "fail" {
			x["why"] = e["fail"]
		}
		l[k] = x
	}
	if !parent {
		if len(l) == 0 {
			return nil
		}
		return M{"items": l}
	}
	return M{"key": r["key"], "can": openCan(o, rec), "items": l}
}

// openLocked: the parent has confirmed this answer: the child's own mark does not change it any more.
func openLocked(kid, book, id, k string, rec *ExRec) bool {
	o := openOf(book, id)
	return openReady(o, rec) && asM(asM(openNow(kid, book, id, o, rec)["items"])[k])["mark"] != nil
}

// openQueue: what the marking page is told about one exercise: the answers that can be sent, and how far the AI is.
func openQueue(kid, book, id string) (can []string, ai *qAI) {
	o := openOf(book, id)
	if o == nil {
		return
	}
	rec := knowLoad(exFile(kid, book, id))
	if can = openCan(o, rec); len(can) == 0 {
		return
	}
	n := map[string]int{}
	for _, v := range asM(openNow(kid, book, id, o, rec)["items"]) {
		n[openState(asM(v))]++
	}
	for _, st := range []string{"queued", "sug", "fail"} {
		if n[st] > 0 {
			return can, &qAI{St: st}
		}
	}
	return
}

/* ---------- the parent ---------- */

// openGive: POST /api/ex/open. The marks go where they always were; beside them stays what the AI said and what the child sees with the mark.
func openGive(c *Ctx, kid string) {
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
	o := openOf(book, id)
	if o == nil {
		errMsg(c, 404, "no such exercise")
		return
	}
	rec := exLoad(kid, book, id)
	if !openReady(o, rec) || rec.V != int(jsNumOr0(b["v"])) || !jsEq(b["key"], openKey(o, rec)) {
		errMsg(c, 409, "changed on another device")
		return
	}
	r, marks, at := openNow(kid, book, id, o, rec), asM(b["marks"]), isoNow()
	items := asM(r["items"])
	for k, v := range asM(b["sugs"]) { // the suggestion on the screen is still the newest one
		if !jsEq(asM(asM(items[k])["sug"])["at"], v) {
			errMsg(c, 409, "the AI has handed in something new")
			return
		}
	}
	for _, k := range o.keys() {
		if m := jsNum(marks[k]); marks[k] == nil || (m != 0 && m != 0.5 && m != 1) {
			errMsg(c, 400, "a mark is missing")
			return
		}
	}
	for _, k := range o.keys() {
		e, note := asM(items[k]), openTri(asM(b["notes"])[k], 600)
		sug, seen := asM(e["sug"]), asM(b["sugs"])[k] != nil
		m := jsNum(marks[k])
		if e == nil {
			e = M{}
			items[k] = e
		}
		n, was := M{"at": at, "m": m, "comment": note}, asM(e["mark"])
		if seen && sug != nil {
			n["sug"], n["fixes"], n["model"] = sug["at"], sug["fixes"], sug["model"]
			if n["same"] = openPt[jsStrOr(sug["verdict"], "")] == m && sug["verdict"] != "unclear"; note == nil {
				n["comment"] = sug["comment"]
			}
		} else if was != nil {
			n["fixes"] = was["fixes"]
		}
		if was != nil {
			n["was"] = append(asA(was["was"]), M{"at": was["at"], "m": was["m"]})
		} else if v, ok := rec.Self[k]; ok {
			n["child"] = v // what the child thought itself
		}
		e["mark"] = n
		for _, d := range []string{"auto", "tries", "fail"} {
			delete(e, d)
		}
		rec.Self[k] = m
	}
	if w := openTri(b["comment"], 1000); w != nil {
		rec.Comment = &ExComment{Zh: jsStr(w["zh"]), En: jsStr(w["en"]), Fr: jsStr(w["fr"]), At: at}
	} else if b["comment"] != nil {
		rec.Comment = nil
	}
	if len(items) > 0 {
		openSave(kid, r)
	}
	if rec.State == "closed" { // done long ago: the day of the work stays (UpdatedAt)
		rec.V++
		exWrite(kid, rec)
	} else {
		if set := exSetOf(kid, book, id); set != nil && !rec.everClosed() {
			rec.Set = set.ID
		}
		rec.close()
		exSave(kid, rec)
	}
	seenAdd(kid, book+"|"+id)
	send(c, 200, M{"ok": true, "v": rec.V}, nil)
}

// openTri: a text in up to three languages; nil = nothing is written.
func openTri(v any, n int) M {
	o, some := M{}, false
	for _, g := range lessonLangs {
		s := short(asM(v)[g], n)
		o[g], some = s, some || s != ""
	}
	if !some {
		return nil
	}
	return o
}

// openIDs: the answers a parent ticked, "book|exercise|k"; asked again after a mark or three tries is allowed.
func openIDs(kid string, ids A) []runQ {
	l := []runQ{}
	for _, v := range ids {
		p := strings.Split(jsStrOr(v, ""), "|")
		if len(p) != 3 {
			continue
		}
		if o := openOf(p[0], p[1]); o != nil && slices.Contains(openCan(o, exLoad(kid, p[0], p[1])), p[2]) {
			l = append(l, runQ{kid: kid, book: p[0], qid: p[1] + "~" + p[2] + openRef, task: "open"})
		}
	}
	return l
}

// openMarkParent records parent marks made via /reveal so children cannot overwrite them via /self. self: the marks the child had given itself before.
func openMarkParent(kid string, rec *ExRec, marks M, self map[string]float64) {
	o := openOf(rec.Book, rec.ID)
	if o == nil || len(marks) == 0 {
		return
	}
	r, at := openNow(kid, rec.Book, rec.ID, o, rec), isoNow()
	items := asM(r["items"])
	for k, v := range marks {
		e := asM(items[k])
		if e == nil {
			e = M{}
			items[k] = e
		}
		m := jsNum(v)
		n, was := M{"at": at, "m": m}, asM(e["mark"])
		if was != nil {
			n["was"] = append(asA(was["was"]), M{"at": was["at"], "m": was["m"]})
		} else if old, ok := self[k]; ok {
			n["child"] = old
		}
		e["mark"] = n
		for _, d := range []string{"auto", "tries", "fail"} {
			delete(e, d)
		}
	}
	openSave(kid, r)
}

func openOrder(l []runQ, model, effort string) {
	ai := "claude"
	if isSubGemini(model) {
		ai = "gemini"
	}
	for _, q := range l {
		id, k, _ := strings.Cut(strings.TrimSuffix(q.qid, openRef), "~")
		r := openNow(q.kid, q.book, id, openOf(q.book, id), exLoad(q.kid, q.book, id))
		e := asM(asM(r["items"])[k])
		if e == nil {
			e = M{}
			asM(r["items"])[k] = e
		}
		e["auto"], e["ai"], e["model"], e["effort"] = isoNow(), ai, model, effort
		delete(e, "tries")
		delete(e, "fail")
		openSave(q.kid, r)
	}
}

/* ---------- the program ---------- */

// ask: one open answer as the AI is shown it.
func (o *openEx) ask(r *ExRec, k string) M {
	q := M{"k": k, "answer": o.answer(r, k), "model": o.model(k)}
	switch {
	case k == "x":
		return q
	case o.spec.Whole == "table" && k[0] == 't':
		q["columns"] = o.x.x["columns"]
		return q
	}
	n := strings.TrimPrefix(k, "j")
	it := o.x.items[n]
	q["question"] = strings.TrimSpace(reOpenGap.ReplaceAllString(jsStrOr(it["text"], ""), " …"))
	if it["opts"] != nil {
		q["options"] = it["opts"]
	}
	if it["start"] != nil {
		q["start"] = it["start"]
	}
	if n == k {
		return q
	}
	q["reason"] = true // the choice itself is marked by the program
	for _, x := range o.spec.Items {
		if x.N == n && len(x.Slots) > 0 && x.Slots[0] <= len(o.key) {
			q["rightChoice"] = strings.Join(o.key[x.Slots[0]-1], " / ")
			if len(r.Rounds) > 0 {
				q["choice"] = r.Rounds[0].Answers[strconv.Itoa(x.Slots[0])]
			}
		}
	}
	return q
}

// openText: the text the exercise belongs to, and what is said in the recording.
func (o *openEx) openText(id string) (text, heard string) {
	l := []string{}
	if s := jsStrOr(o.x.x["passage"], ""); s != "" {
		l = append(l, s)
	}
	t := asM(o.x.x["textObj"])
	if t == nil {
		t = asM(o.x.text)
	}
	for _, p := range asA(t["paras"]) {
		if s := jsStrOr(asM(p)["t"], ""); s != "" {
			l = append(l, s)
		}
	}
	h := []string{}
	for _, g := range exTranscript(o.t, id) {
		var s struct {
			Paras []string `json:"paras"`
		}
		json.Unmarshal(g, &s)
		h = append(h, s.Paras...)
	}
	return u16slice(strings.Join(l, "\n"), 20000), u16slice(strings.Join(h, "\n"), 20000)
}

// openJobs: one line for each exercise, model and level; no name of the child. An order for answers that were changed since is dropped.
func openJobs() A {
	out := A{}
	for _, kid := range users.Kids {
		out = append(out, kidOpenJobs(kid)...)
	}
	return out
}

func kidOpenJobs(kid *Kid) (out A) {
	defer func() {
		if e := recover(); e != nil {
			d, ok := e.(damaged)
			if !ok {
				panic(e)
			}
			log.Println("open jobs, child left out:", d)
			out = nil
		}
	}()
	for _, n := range listF(filepath.Join(kidRoot(kid.ID), "open")) {
		name, ok := strings.CutSuffix(n, ".json")
		book, id, ok2 := strings.Cut(name, "~")
		if !ok || !ok2 {
			continue
		}
		r := openLoad(kid.ID, book, id)
		items, by, order := asM(r["items"]), map[[2]string]A{}, [][2]string{}
		ks := []string{}
		for k, v := range items {
			if truthy(asM(v)["auto"]) {
				ks = append(ks, k)
			}
		}
		if len(ks) == 0 {
			continue
		}
		o, rec := openOf(book, id), exLoad(kid.ID, book, id)
		if !openReady(o, rec) || !jsEq(r["key"], openKey(o, rec)) {
			for _, k := range ks {
				delete(asM(items[k]), "auto")
			}
			openSave(kid.ID, r)
			continue
		}
		pos := o.keys()
		sort.Slice(ks, func(i, j int) bool { return slices.Index(pos, ks[i]) < slices.Index(pos, ks[j]) })
		for _, k := range ks {
			e := asM(items[k])
			q, how := o.ask(rec, k), [2]string{jsStrOr(e["model"], ""), jsStrOr(e["effort"], "")}
			q["tries"] = jsNumOr0(e["tries"])
			if by[how] == nil {
				order = append(order, how)
			}
			by[how] = append(by[how], q)
		}
		pages := A{}
		for _, f := range essayPages(book, o.x.x) {
			pages = append(pages, filepath.Ext(f))
		}
		text, heard := o.openText(id)
		for _, how := range order {
			out = append(out, M{"kid": kid.ID, "book": book, "id": id, "key": r["key"], "model": how[0], "effort": how[1], "inst": o.x.x["inst"], "example": o.x.x["example"],
				"text": text, "transcript": heard, "modelByAI": o.info.Check == "ai" && !truthy(o.info.Checked), "pages": pages, "items": by[how]})
		}
	}
	return out
}

// openPaged: may the program see the pages of this exercise? Only while an answer of it is queued.
func openPaged(kid, book, id string) M {
	for _, v := range asM(openLoad(kid, book, id)["items"]) {
		if truthy(asM(v)["auto"]) {
			if o := openOf(book, id); o != nil {
				return o.x.x
			}
		}
	}
	return nil
}

// openCheck: what is wrong with one suggestion; empty = the parent may see it.
func openCheck(d M, answer string) (bad []string) {
	say := func(s string, a ...any) { bad = append(bad, fmt.Sprintf(s, a...)) }
	if !slices.Contains([]string{"c", "p", "w", "unclear"}, jsStrOr(d["verdict"], "")) {
		say("verdict must be c, p, w or unclear")
	}
	if !slices.Contains([]string{"high", "medium", "low"}, jsStrOr(d["conf"], "")) {
		say("conf must be high, medium or low")
	}
	tri := func(at string, v any) {
		for _, g := range lessonLangs {
			if s, _ := asM(v)[g].(string); strings.TrimSpace(s) == "" {
				say("%s: %s is missing", at, g)
			}
		}
	}
	tri("comment", d["comment"])
	plain := essayPlain(answer)
	for i, v := range asA(d["fixes"]) {
		x := asM(v)
		from, to := essayPlain(jsStrOr(x["from"], "")), essayPlain(jsStrOr(x["to"], ""))
		if from == "" || to == "" || from == to || !strings.Contains(plain, from) {
			say("correction %d: %q must be in the answer, and its correction must be different", i+1, short(x["from"], 80))
		}
		if !slices.Contains(openKinds, jsStrOr(x["kind"], "")) {
			say("correction %d: kind must be grammar, spelling or accent", i+1)
		}
		tri(fmt.Sprintf("correction %d why", i+1), x["why"])
	}
	return bad[:min(len(bad), lessonBads)]
}

// openResult: the program hands in answers of one exercise. What is good is stored; the rest may be written again, and with final it is a try that failed.
func openResult(c *Ctx, cfg M) {
	d := c.body()
	kid, book, id := jsStrOr(d["kid"], ""), jsStrOr(d["book"], ""), jsStrOr(d["id"], "")
	o := openOf(book, id)
	if findKid(kid) == nil || o == nil {
		errMsg(c, 400, "bad exercise")
		return
	}
	r, rec := openLoad(kid, book, id), exLoad(kid, book, id)
	if !openReady(o, rec) || !jsEq(d["key"], r["key"]) || !jsEq(r["key"], openKey(o, rec)) {
		errMsg(c, 409, "not queued")
		return
	}
	items, bad := asM(r["items"]), M{}
	for k, v := range asM(d["items"]) {
		e, x := asM(items[k]), asM(v)
		if !truthy(e["auto"]) { // the parent was faster
			continue
		}
		why := short(x["fail"], 300)
		if why == "" {
			l := openCheck(x, o.answer(rec, k))
			if len(l) == 0 {
				fixes := A{}
				for _, f := range asA(x["fixes"])[:min(20, len(asA(x["fixes"])))] {
					y := asM(f)
					fixes = append(fixes, M{"from": short(y["from"], 300), "to": short(y["to"], 300), "kind": y["kind"], "why": openTri(y["why"], 400)})
				}
				e["sug"] = M{"at": isoNow(), "model": e["model"], "effort": e["effort"], "verdict": x["verdict"], "conf": x["conf"], "comment": openTri(x["comment"], 600), "fixes": fixes, "note": short(x["note"], 600)}
				for _, n := range []string{"auto", "tries", "fail"} {
					delete(e, n)
				}
				continue
			}
			bad[k] = l
			if d["final"] != true {
				continue
			}
			why = strings.Join(l, "; ")
		}
		e["tries"], e["fail"] = jsNumOr0(e["tries"])+1, short(why, 300)
		if jsNumOr0(e["tries"]) >= runTries { // no endless work
			delete(e, "auto")
		}
	}
	openSave(kid, r)
	if run := asM(cfg["run"]); run != nil {
		runSign(run)
		writeJ(agentFile(), cfg)
	}
	send(c, 200, M{"bad": bad}, nil)
}
