// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Knowledge points of the maths books, see P4-math-knowledge-design.md. The counting, ranking and practice sets are those of know.go;
   this file only says what a maths question is, what its points are and what the child answered at the first marking.
   A maths book is called "math:<id>" here, an exercise is one question with the single item "1"; its slots are the automatic answer fields in order. */

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const mathPre = "math:"

func mathOf(book string) (string, bool) { return strings.CutPrefix(book, mathPre) }

// mathTags: the points of every question (private: they would be a hint), nil when the book has none.
func mathTags(id string) M { return asM(jsonCached(filepath.Join(privDir(id), "tags.json"))) }
func mathPoints(id string) M {
	return asM(asM(jsonCached(filepath.Join(bookDir(id), "points.json")))["tags"])
}

func mathKnowBooks() []string {
	o := []string{}
	for _, id := range mathBookNames() {
		if mOkID(id) && mathTags(id) != nil && mathPoints(id) != nil {
			o = append(o, mathPre+id)
		}
	}
	return o
}

// the tests of a book, whatever its subject (exTests itself stays French only: /api/ex uses it)
func kTests(book string) map[string]*ExTest {
	if _, ok := mathOf(book); ok {
		if b := knowBook(book); b != nil {
			return b.tests
		}
		return nil
	}
	return exTests(book)
}

func kHas(kid, book string) bool {
	if _, ok := mathOf(book); ok {
		return mathMay(findKid(kid), strings.TrimPrefix(book, mathPre)) && knowBook(book) != nil
	}
	return kidHasBook(kid, book)
}

// mathFields: the fields the server marks, in the order of the question; write = a part is marked by a parent.
func mathFields(key M) (fields []M, write bool) {
	for _, pv := range asA(key["parts"]) {
		p := asM(pv)
		if !jsEq(p["mode"], "auto") {
			write = true
			continue
		}
		for _, f := range asA(p["fields"]) {
			fields = append(fields, asM(f))
		}
	}
	return
}

func keyText(f M) string {
	switch jsStrOr(f["kind"], "") {
	case "set", "exprset", "point":
		return strings.Join(strList(f["vs"]), ", ")
	case "none":
		return "no solution"
	case "undef":
		return "undefined"
	}
	return jsStrOr(f["v"], "")
}

func isSection(tags map[string]M, t string) bool {
	return strings.HasPrefix(t, "m.") && strings.Contains(jsStrOr(tags[t]["n"], ""), ".")
}

// withChapter: a section counts for its chapter too.
func withChapter(tags map[string]M, t string) []string {
	if isSection(tags, t) {
		return []string{t, jsStrOr(tags[t]["parent"], "")}
	}
	return []string{t}
}

func mathKnowBook(id string) *kBook {
	meta, pts, qt := bookMeta(id), mathPoints(id), mathTags(id)
	if meta == nil || pts == nil || qt == nil {
		return nil
	}
	sig := ""
	for _, f := range []string{filepath.Join(bookDir(id), "book.json"), filepath.Join(bookDir(id), "points.json"), filepath.Join(privDir(id), "tags.json"), filepath.Join(privDir(id), "keys.json")} {
		if st, err := os.Stat(f); err == nil {
			sig += fmt.Sprint(st.ModTime().UnixNano(), st.Size(), "|")
		}
	}
	if b := kBooks[mathPre+id]; b != nil && b.sig == sig {
		return b
	}
	T := &ExTest{Key: map[string][][]string{}, Spec: map[string]*ExSpec{}}
	b := &kBook{sig: sig, ex: map[string]*kEx{}, tags: map[string]M{}, list: []string{}, tests: map[string]*ExTest{"1": T}}
	for t, v := range pts {
		b.tags[t] = asM(v)
		b.list = append(b.list, t)
	}
	sort.Strings(b.list)
	keys, n := keysOf(id), 0
	for _, cv := range asA(meta["chapters"]) {
		ch := asM(cv)
		for _, sv := range asA(ch["sets"]) {
			s := asM(sv)
			for _, qid := range strList(s["qids"]) {
				key, tg := asM(keys[qid]), asM(qt[qid])
				if key == nil || tg == nil {
					continue
				}
				n++
				k := &kEx{unit: jsStr(ch["n"]), title: jsStrOr(s["title"], ""), order: n, more: map[string]bool{}, ai: truthy(tg["ai"]), items: map[string]M{}, itemTags: map[string][]string{}, gapTags: map[string][][]string{}, video: map[string]any{}}
				for _, t := range []string{jsStrOr(tg["ch"], ""), jsStrOr(tg["sec"], "")} {
					if b.tags[t] != nil && !contains(k.tags, t) {
						k.tags = append(k.tags, t)
					}
				}
				for _, m := range strList(tg["more"]) {
					for _, t := range withChapter(b.tags, m) {
						if b.tags[t] != nil && !contains(k.tags, t) {
							k.tags, k.more[t] = append(k.tags, t), true
						}
					}
				}
				fields, write := mathFields(key)
				k.write = write
				slots, sl, acc := []int{}, A{}, [][]string{}
				for i, f := range fields {
					k.fids = append(k.fids, jsStr(f["fid"]))
					slots, sl, acc = append(slots, i+1), append(sl, i+1), append(acc, []string{keyText(f)})
				}
				it := M{"n": "1", "text": "", "slots": sl, "mark": "auto"}
				k.x = M{"id": qid, "type": "math", "items": A{it}, "fids": k.fids}
				k.items["1"] = it
				if len(slots) > 0 {
					T.Key[qid] = acc
					T.Spec[qid] = &ExSpec{Items: []ExItem{{N: "1", Slots: slots, Mark: "auto"}}, mark: func(j int, raw string) bool { return checkField(fields[j-1], raw) }}
					if anyAlgebra(fields) {
						T.Spec[qid].say = func(j int, raw string) string {
							if f := fields[j-1]; isAlgebra(f) && jsTrim(raw) != "" {
								return map[verdict]string{vForm: "form", vAsk: "ask"}[judge(f, raw)]
							}
							return ""
						}
					}
				}
				b.ex[qid] = k
			}
		}
	}
	kBooks[mathPre+id] = b
	return b
}

// mathFirst: the first attempt of a set of the book that was marked, and whether the set was ever finished (both markings).
func mathFirst(st M, set any) (first M, closed bool) {
	for _, av := range asA(st["attempts"]) {
		a := asM(av)
		if a == nil || !jsEq(a["set"], set) || truthy(a["deleted"]) {
			continue
		}
		n := len(asA(a["rounds"]))
		closed = closed || (n >= 2 && !truthy(a["each"]))
		if n > 0 && (first == nil || jsStr(a["createdAt"]) < jsStr(first["createdAt"])) {
			first = a
		}
	}
	return
}

// mathRows: one row per marked question; a mark of a parent wins, partly right is half a mistake. Handwritten questions are rows too once a parent marked them
// (slot 0: nothing to practise on the page), and are also listed as kSelf for the average of the handwritten work. wait = not marked yet.
func mathRows(kid, id string, f kFilter) (rows []kRow, selfs []kSelf, wait int) {
	b, meta := knowBook(mathPre+id), bookMeta(id)
	if b == nil {
		return
	}
	st, an := load(kid, id), anaLoad(kid, id)
	for _, cv := range asA(meta["chapters"]) {
		ch := asM(cv)
		if f.unit != "" && f.unit != jsStr(ch["n"]) {
			continue
		}
		for _, sv := range asA(ch["sets"]) {
			a, whole := mathFirst(st, asM(sv)["id"])
			if a == nil {
				continue
			}
			rd := asM(asA(a["rounds"])[0])
			for _, qid := range strList(asM(sv)["qids"]) {
				k, q, at, closed := b.ex[qid], asM(asM(rd["q"])[qid]), checkedAt(a, qid), whole || closedQ(a, qid)
				if k == nil || q == nil || !f.in(at) {
					continue
				}
				if len(k.fids) == 0 { // proof or drawing: a parent marks it
					if m, ok := map[string]float64{"c": 1, "p": .5, "w": 0}[jsStrOr(eff(a, qid, 0), "")]; ok {
						selfs = append(selfs, kSelf{k.tags, m})
						r := kRow{book: mathPre + id, ex: qid, n: "1", k: k, at: at, closed: closed, more: k.more, att: jsStr(a["id"]), half: m == .5}
						tags := blame(b, &r, an[qid], m < 1)
						r.slots = []kSlot{{0, tags, m < 1, ""}}
						rows = append(rows, r)
					} else {
						wait++
					}
					continue
				}
				if effIs(a, qid, 0, "pending") { // typed, but a parent decides
					wait++
					continue
				}
				res, ans, wrong := asM(q["res"]), asM(asM(rd["ans"])[qid]), false
				half, only := false, false
				for _, fid := range k.fids {
					wrong = wrong || !truthy(res[fid])
				}
				if m := jsStrOr(asM(a["marks"])[qid+"|0"], ""); m != "" { // the parent's mark wins
					only = k.write && !wrong && m != "c" // the fields are right, the written part is not
					wrong, half = m != "c", m == "p"
				}
				r := kRow{book: mathPre + id, ex: qid, n: "1", k: k, at: at, closed: closed, more: k.more, att: jsStr(a["id"]), res: res, half: half}
				tags := blame(b, &r, an[qid], wrong)
				if only {
					r.slots, wrong = append(r.slots, kSlot{0, tags, true, ""}), false
				}
				for i, fid := range k.fids {
					r.slots = append(r.slots, kSlot{i + 1, tags, wrong, jsStrOr(ans[fid], "")})
				}
				rows = append(rows, r)
			}
		}
	}
	return
}

// blame: the points a question counts for; a confirmed analysis of the steps moves a mistake to its own point.
func blame(b *kBook, r *kRow, an any, wrong bool) []string {
	e := anaEff(asM(an), r.att)
	if !wrong || e == nil {
		return r.k.tags
	}
	if t := jsStrOr(e["type"], ""); t != "knowledge" {
		r.slip = t
		return []string{}
	}
	r.more, r.conf = nil, true
	return withChapter(b.tags, jsStr(e["point"]))
}

// keyOpen: may the child see the right answer? French: when the exercise is finished. Maths: when a parent has opened the solutions of the set.
func keyOpen(kid, book, ex string, closed bool) bool {
	id, ok := mathOf(book)
	if !ok {
		if !closed {
			return false
		}
		if s := exSets(book).of[ex]; s != nil && exSetsOn(kid) {
			if r := exLoad(kid, book, ex); r.Set != "" && !s.finished(kid, book) {
				return false
			}
		}
		return true
	}
	st := load(kid, id)
	for _, s := range allSets(bookMeta(id), M{}) {
		if contains(strList(s["qids"]), ex) {
			a := latestOf(st, s["id"])
			return closed && a != nil && released(a, st, ex) && !waitingQ(a, ex)
		}
	}
	return false
}

// mathLearn: the section itself; for a chapter its sections with the most mistakes, or its summary.
func mathLearn(bs []string, tag string, rows []kRow, tags map[string]M) A {
	want := []string{tag}
	if !isSection(tags, tag) {
		n := map[string]int{}
		for i := range rows {
			for t := range tagSet(&rows[i], true) {
				if isSection(tags, t) && jsStrOr(tags[t]["parent"], "") == tag {
					n[t]++
				}
			}
		}
		if len(n) > 0 {
			want = want[:0]
			for t := range n {
				want = append(want, t)
			}
			sort.Slice(want, func(i, j int) bool {
				return n[want[i]] > n[want[j]] || (n[want[i]] == n[want[j]] && want[i] < want[j])
			})
			want = want[:min(5, len(want))]
		}
	}
	o := A{}
	for _, t := range want {
		for _, b := range bs {
			id, _ := mathOf(b)
			for _, l := range asA(asM(jsonCached(filepath.Join(bookDir(id), "learn.json")))[t]) {
				c := M{"book": b}
				for k, v := range asM(l) {
					c[k] = v
				}
				o = append(o, c)
			}
		}
	}
	return o
}

func tagSet(r *kRow, wrongOnly bool) map[string]bool {
	o := map[string]bool{}
	for _, s := range r.slots {
		if s.wrong || !wrongOnly {
			for _, t := range s.tags {
				o[t] = true
			}
		}
	}
	return o
}

/* ---------- the weight of a secondary point: one setting for all children ---------- */

func weightFile() string { return filepath.Join(DATA, "math", "_settings.json") }
func moreWeight() float64 {
	if v, ok := asM(recAny(weightFile()))["more"]; ok {
		return max(0, min(1, jsNumOr0(v)))
	}
	return .5
}

func weightAPI(c *Ctx) {
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	if c.method == "PATCH" {
		v, ok := c.body()["more"]
		f := jsNum(v)
		if !ok || (f != 0 && f != .25 && f != .5 && f != .75 && f != 1) {
			errMsg(c, 400, "bad weight")
			return
		}
		s := readStrict(weightFile())
		s["more"] = f
		writeJ(weightFile(), s)
	} else if c.method != "GET" {
		errMsg(c, 405, "method not allowed")
		return
	}
	send(c, 200, M{"more": moreWeight()}, nil)
}

/* ---------- what the numbers of a maths book have in addition ---------- */

// mathExtra completes the answer of /api/know.
func mathExtra(o M, kid string, rows []kRow, sets []*ReSet, dn map[string]bool, wait int, parent bool) {
	slip := M{"slip": 0, "misread": 0}
	for i := range rows {
		if s := rows[i].slip; s != "" {
			slip[s] = slip[s].(int) + 1
		}
	}
	o["calc"], o["weight"] = slip, moreWeight()
	asM(o["self"])["wait"] = wait
	if parent {
		o["again"] = mathAgain(kid, rows, sets, dn)
	} else {
		delete(o, "calc") // what a parent was told by the analysis
	}
}

// mathAgain: practised to the end and still wrong, and not analysed since: worth a look at the child's steps.
func mathAgain(kid string, rows []kRow, sets []*ReSet, dn map[string]bool) A {
	still, last := map[string]M{}, map[string]string{}
	for _, s := range sets { // the practice finished last decides
		for i, p := range s.Parts {
			if _, ok := mathOf(p.Book); !ok || p.Rec.State != "closed" || len(p.Rec.Rounds) == 0 {
				continue
			}
			k := p.Book + "|" + p.Ex
			if p.Rec.UpdatedAt < last[k] {
				continue
			}
			last[k] = p.Rec.UpdatedAt
			if p.Rec.Rounds[len(p.Rec.Rounds)-1].allRight() {
				delete(still, k)
			} else {
				still[k] = M{"book": p.Book, "q": p.Ex, "rid": s.ID, "n": i, "at": p.Rec.UpdatedAt}
			}
		}
	}
	o, ans := A{}, map[string]M{}
	for i := range rows {
		r := &rows[i]
		v := still[r.book+"|"+r.ex]
		if v == nil {
			continue
		}
		id, _ := mathOf(r.book)
		if ans[id] == nil {
			ans[id] = anaLoad(kid, id)
		}
		e := asM(ans[id][r.ex])
		if h := asA(e["hist"]); truthy(e["queued"]) || (len(h) > 0 && jsStrOr(asM(h[len(h)-1])["at"], "") > jsStr(v["at"])) {
			continue
		}
		o = append(o, v)
	}
	return o
}

// subStats: the sections of a chapter for its page.
func subStats(stats M, tags map[string]M, tag string) M {
	o := M{}
	for t, v := range asM(stats["tags"]) {
		if isSection(tags, t) && jsStrOr(tags[t]["parent"], "") == tag {
			o[t] = v
		}
	}
	return o
}

// mathPractised: practice key "r.<set>.<number>" -> the part, when it belongs to this book.
func mathPart(kid, id, key string) *RePart {
	l := strings.Split(key, ".")
	if len(l) != 3 || l[0] != "r" || !reRetry.MatchString("/api/retry/"+l[1]+"/"+l[2]) {
		return nil
	}
	s := retryLoad(kid, l[1])
	n, err := strconv.Atoi(l[2])
	if s == nil || err != nil || n >= len(s.Parts) || s.Parts[n].Book != mathPre+id {
		return nil
	}
	return s.Parts[n]
}
