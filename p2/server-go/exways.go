// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Phase 2 of the French grammar books (docs/french-grammar-needs.md):
   near: gaps with several whole answer sets (never mixed). tapMark: words marked in a text.
   exAnswers: a parent confirms or changes an answer the book does not give (written by AI) or that is doubtful (one file per book, answersFile).
   The files of the book stay as they are; the decision is laid over them when they are read (exTests). Marks given before never change by it (kv). */

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

/* ---------- whole answer sets ---------- */

// near: the answers to mark with: of each set the way that fits best. What was right in the check before (was) is locked for the child, so it weighs most;
// equal: the first way of the book. The gaps of a practice set that are not asked (key nil) do not count.
func (s *ExSpec) near(key [][]string, ans map[string]string, was map[string]ExRes) [][]string {
	if len(s.Sets) == 0 {
		return key
	}
	o := append([][]string{}, key...)
	for _, g := range s.Sets {
		best, top := -1, -1
		for w, way := range g.Ways {
			n := 0
			for i, j := range g.Slots {
				if j < 1 || j > len(key) || key[j-1] == nil || i >= len(way) {
					continue
				}
				id := strconv.Itoa(j)
				if m, _ := markSlot(way[i], ans[id], 1, s.BlankOk); m == 1 {
					n++
					if x := was[id]; x.Max > 0 && x.M >= x.Max {
						n += 1000
					}
				}
			}
			if n > top {
				best, top = w, n
			}
		}
		if best < 0 {
			continue
		}
		for i, j := range g.Slots {
			if j >= 1 && j <= len(key) && key[j-1] != nil && i < len(g.Ways[best]) {
				o[j-1] = g.Ways[best][i]
			}
		}
	}
	return o
}

// keyOfRound: the answers check i is marked with.
func (r *ExRec) keyOfRound(i int, key [][]string, spec *ExSpec) [][]string {
	if len(spec.Sets) == 0 || i < 0 {
		return key
	}
	var was map[string]ExRes
	if i > 0 {
		was = r.Rounds[i-1].Res
	}
	return spec.near(key, r.Rounds[i].Answers, was)
}

/* ---------- words marked in a text ---------- */

// tapOf: the question that owns this slot, when its words are marked in the text.
func (s *ExSpec) tapOf(slot int) *ExItem {
	for i := range s.Items {
		if it := &s.Items[i]; len(it.Tap) > 0 && len(it.Slots) == 1 && it.Slots[0] == slot {
			return it
		}
	}
	return nil
}

// reTap: "#3 du #9 la" = words 3 and 9 of the text; the word stands there for the people who read the record.
var reTap = regexp.MustCompile(`^#(\d{1,4})$`)

// tapMark: share of the mark = max(0, places found - other words) / places. One word of a place is enough.
func tapMark(it *ExItem, raw string) float64 {
	on, extra, found := map[int]bool{}, 0, 0
	for _, f := range strings.Fields(raw) {
		if m := reTap.FindStringSubmatch(f); m != nil {
			n, _ := strconv.Atoi(m[1])
			on[n] = true
		}
	}
	ok := map[int]bool{}
	for _, n := range it.Opt {
		ok[n] = true
	}
	for _, g := range it.Tap {
		hit := false
		for _, n := range g {
			ok[n], hit = true, hit || on[n]
		}
		if hit {
			found++
		}
	}
	for n := range on {
		if !ok[n] {
			extra++
		}
	}
	return float64(max(0, found-extra)) / float64(len(it.Tap))
}

/* ---------- answers confirmed or changed by a parent ---------- */

func answersFile(book string) string { return filepath.Join(DATA, "ex-answers", book+".json") }

// answersOf: the decisions for a book; a file that cannot be read stops the request (it is never overwritten).
func answersOf(book string) M { return readStrict(answersFile(book)) }

func infoOf(raw json.RawMessage) M {
	m := M{}
	json.Unmarshal(raw, &m)
	return m
}

// answersBase: which answers of the book a decision was made for. Another version of the book with other answers here: the parent is asked again.
func answersBase(key [][]string, in M) string {
	mod := M{}
	for n, v := range asM(in["items"]) {
		if m := asM(v)["model"]; m != nil {
			mod[n] = m
		}
	}
	return kvOf(M{"key": key, "models": mod, "model": in["model"]})
}

// answersLay puts the decisions of the parents over the answers of the book.
func answersLay(book string, tests map[string]*ExTest) {
	for id, v := range asM(answersOf(book)["ex"]) {
		t, d := exFind(tests, id), asM(v)
		if t == nil || d == nil {
			continue
		}
		in := infoOf(t.Info[id])
		if in["check"] == nil {
			continue
		}
		if d["base"] != answersBase(t.Key[id], in) {
			in["again"] = true
		} else {
			in["checked"] = d["at"]
			if s, ok := d["model"].(string); ok {
				in["model"] = s
			}
			for n, m := range asM(d["models"]) {
				if x := asM(asM(in["items"])[n]); x != nil {
					x["model"] = m
				}
			}
			if k := asM(d["key"]); len(k) > 0 {
				key := append([][]string{}, t.Key[id]...)
				for n, l := range k {
					if j, err := strconv.Atoi(n); err == nil && j >= 1 && j <= len(key) && key[j-1] != nil {
						a := []string{}
						for _, s := range asA(l) {
							a = append(a, jsStr(s))
						}
						key[j-1] = a
					}
				}
				t.Key[id] = key
			}
		}
		t.Info[id] = toJSON(in)
	}
}

// answersFixed: answers that belong together, or words marked in a text: they cannot be changed one by one.
func answersFixed(spec *ExSpec, slot int) bool {
	for _, g := range spec.Sets {
		for _, x := range g.Slots {
			if x == slot {
				return true
			}
		}
	}
	return spec.tapOf(slot) != nil
}

// answersRead checks what the parent sent; why != "": refused.
func answersRead(b M, key [][]string, spec *ExSpec, in M) (d M, why string) {
	d = M{}
	if v := b["model"]; v != nil {
		s := strings.TrimSpace(short(v, 5000))
		if s == "" || in["model"] == nil {
			return nil, "the model answer is empty, or there is none here"
		}
		d["model"] = s
	}
	mod := M{}
	for n, v := range asM(b["models"]) {
		s := strings.TrimSpace(short(v, 5000))
		if x := asM(asM(in["items"])[n]); s == "" || x == nil || x["model"] == nil {
			return nil, "question " + n + ": the model answer is empty, or there is none here"
		}
		mod[n] = s
	}
	if len(mod) > 0 {
		d["models"] = mod
	}
	k := M{}
	for n, v := range asM(b["key"]) {
		j, err := strconv.Atoi(n)
		if err != nil || j < 1 || j > len(key) || key[j-1] == nil || answersFixed(spec, j) {
			return nil, "there is no such answer, or it cannot be changed alone"
		}
		opts := ""
		for _, it := range spec.Items {
			for _, x := range it.Slots {
				if x == j {
					opts = it.Opts
				}
			}
		}
		l := A{}
		for _, a := range asA(v) {
			s := strings.TrimSpace(short(a, 300))
			if (s == "" && !spec.BlankOk) || (opts != "" && (s == "" || strings.Trim(s, opts) != "")) {
				return nil, "an answer is empty or is no choice of this question"
			}
			l = append(l, s)
		}
		if len(l) == 0 || len(l) > 24 {
			return nil, "write 1 to 24 answers"
		}
		k[n] = l
	}
	if len(k) > 0 {
		d["key"] = k
	}
	return d, ""
}

// answersOne: one exercise with an open answer, as the page of the parent shows it. book = what stands in the book, when the parent changed it.
func answersOne(book, title, id string, t, own *ExTest) M {
	in, was := infoOf(t.Info[id]), infoOf(own.Info[id])
	o := M{"book": book, "title": title, "id": id, "page": exPage(id), "check": in["check"], "desk": in["desk"], "checked": in["checked"], "again": in["again"] == true, "models": A{}, "gaps": A{}}
	text, opts := map[string]string{}, map[int]M{}
	if kb := knowBook(book); kb != nil && kb.ex[id] != nil {
		x := kb.ex[id].x
		o["inst"], o["passage"], o["no"] = x["inst"], x["passage"], jsStrOr(x["n"], "")
		for _, v := range asA(x["items"]) {
			it := asM(v)
			text[jsStr(it["n"])] = jsStrOr(it["text"], "")
			for _, s := range asA(it["slots"]) {
				j := int(jsNumOr0(s))
				if opts[j] = asM(it["opts"]); opts[j] == nil {
					opts[j] = asM(asM(it["gapOpts"])[strconv.Itoa(j)])
				}
			}
		}
	}
	model := func(n string, now, old any) {
		m := M{"n": n, "text": text[n], "model": now}
		if now != old {
			m["book"] = old
		}
		o["models"] = append(asA(o["models"]), m)
	}
	if in["model"] != nil {
		model("", in["model"], was["model"])
	}
	spec, key := t.Spec[id], t.Key[id]
	for _, it := range spec.Items {
		if m := asM(asM(in["items"])[it.N])["model"]; m != nil && it.Mark != "example" {
			model(it.N, m, asM(asM(was["items"])[it.N])["model"])
		}
		for i, j := range it.Slots {
			if j < 1 || j > len(key) || key[j-1] == nil {
				continue
			}
			g := M{"slot": j, "n": it.N, "i": i + 1, "of": len(it.Slots), "text": text[it.N], "key": strA(key[j-1]), "fixed": answersFixed(spec, j)}
			if len(opts[j]) > 0 {
				g["opts"] = opts[j]
			}
			if kvOf(key[j-1]) != kvOf(own.Key[id][j-1]) {
				g["book"] = strA(own.Key[id][j-1])
			}
			o["gaps"] = append(asA(o["gaps"]), g)
		}
	}
	return o
}

func strA(l []string) A {
	o := A{}
	for _, s := range l {
		o = append(o, s)
	}
	return o
}

// answersList: every exercise with an open answer, in the order of the books and their pages.
func answersList() A {
	o := A{}
	for _, b := range books() {
		if b.Format != "ex1" {
			continue
		}
		own, now, ids := exRead(b.ID), exTests(b.ID), []string{}
		for _, t := range own {
			for id := range t.Spec {
				if infoOf(t.Info[id])["check"] != nil {
					ids = append(ids, id)
				}
			}
		}
		sort.Slice(ids, func(i, j int) bool {
			p, _ := strconv.Atoi(exPage(ids[i]))
			q, _ := strconv.Atoi(exPage(ids[j]))
			return p < q || (p == q && ids[i] < ids[j])
		})
		for _, id := range ids {
			o = append(o, answersOne(b.ID, b.Title, id, exFind(now, id), exFind(own, id)))
		}
	}
	return o
}

// exAnswers: GET /api/ex/answers = the list; POST {book, id, ok: true, key?, models?, model?} or {book, id, undo: true}. Parent only; only where the book marks the answer as open (info.check).
func exAnswers(c *Ctx) {
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	if c.method == "GET" {
		send(c, 200, M{"list": answersList()}, nil)
		return
	}
	if c.method != "POST" {
		errMsg(c, 405, "method not allowed")
		return
	}
	b := c.body()
	book, id := jsStrOr(b["book"], ""), jsStrOr(b["id"], "")
	var t *ExTest
	if exTests(book) != nil { // checks the name of the book too
		t = exFind(exRead(book), id) // the answers of the book itself
	}
	if t == nil {
		errMsg(c, 404, "no such exercise")
		return
	}
	in := infoOf(t.Info[id])
	if in["check"] == nil || (b["ok"] == true) == (b["undo"] == true) {
		errMsg(c, 400, "nothing to confirm here")
		return
	}
	f := answersOf(book)
	ex := asM(f["ex"])
	if ex == nil {
		ex = M{}
	}
	e := M{"at": isoNow(), "ex": id}
	if b["undo"] == true {
		delete(ex, id)
		e["undo"] = true
	} else {
		d, why := answersRead(b, t.Key[id], t.Spec[id], in)
		if why != "" {
			errMsg(c, 400, why)
			return
		}
		d["at"], d["base"] = e["at"], answersBase(t.Key[id], in)
		ex[id], e["d"] = d, d
	}
	f["ex"], f["log"] = ex, append(asA(f["log"]), e)
	f["schemaVersion"], f["subject"], f["book"] = 1, "french", book
	writeJ(answersFile(book), f)
	send(c, 200, answersOne(book, book, id, exFind(exTests(book), id), t), nil)
}

// stampOf changes when the file changes; "" = there is none.
func stampOf(f string) string {
	st, err := statF(f)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		return err.Error()
	}
	return st.ModTime().String() + " " + strconv.FormatInt(st.Size(), 10)
}

/* ---------- the level of a book ---------- */

// essayLevel: "A2-B1" when the writings of a book are marked for its own level (meta.json "level"), "" = B2 as before.
func essayLevel(book string) string {
	if !validID(book) {
		return ""
	}
	return jsStrOr(asM(jsonCached(filepath.Join(PUB, "books", book, "meta.json")))["level"], "")
}
