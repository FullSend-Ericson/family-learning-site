// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 1b step 4: the list of answers (one row per question and check), made from the records. Made-up children k1 and k2, no names.

// stSite: one French book fb (course) and fc, another way into it; two maths books mb and mc.
func stSite(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	oPUB, oPRIV, oDATA, oROOT, oUsers := PUB, PRIV, DATA, ROOT, users
	t.Cleanup(func() { PUB, PRIV, DATA, ROOT, users = oPUB, oPRIV, oDATA, oROOT, oUsers })
	ROOT, PUB, PRIV, DATA = root, filepath.Join(root, "public"), filepath.Join(root, "private"), filepath.Join(root, "rec")
	users = &Users{Kids: []*Kid{{ID: "k1"}, {ID: "k2"}}}
	raw := func(rel, s string) {
		f := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(f), 0755)
		if err := os.WriteFile(f, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	put := func(rel string, v any) { b, _ := json.Marshal(v); raw(rel, string(b)) }
	it := func(n, mark string, slots ...int) M {
		return M{"n": n, "slots": slots, "mark": mark, "pts": 1, "text": "q" + n}
	}
	ex := []M{
		{"id": "e1", "type": "gap", "tags": A{"g.a"}, "skills": A{"co"}, "items": A{it("1", "auto", 1), it("2", "auto", 2, 3), it("3", "auto", 4)}},
		{"id": "e2", "type": "open", "tags": A{"g.a"}, "items": A{it("1", "self"), it("2", "self")}},
		{"id": "e3", "type": "mcq", "tags": A{"g.b"}, "items": A{it("1", "auto", 1)}},
		{"id": "e4", "type": "read"},
		{"id": "e5", "type": "writing"},
	}
	eb, _ := json.Marshal(A{M{"id": "u1", "title": "Unit 1", "ex": ex}})
	raw("public/books/fb/book.js", "window.BOOK="+string(eb)+`;`+"\n"+`window.BOOK.tags={"g":{"n":"0","fr":"Tout","zh":"语法"},"g.a":{"n":"1","fr":"A","zh":"甲","parent":"g"},"g.b":{"n":"2","fr":"B","zh":"乙","parent":"g"},"s.co":{"n":"3","fr":"CO","zh":"听力"}};`)
	put("public/books/fb/meta.json", M{"id": "fb", "title": "French Book", "format": "ex1", "course": true, "subject": "fr"})
	put("public/books/fc/meta.json", M{"id": "fc", "title": "French Class", "format": "ex1", "course": true, "uses": "fb", "subject": "fr"})
	les := func(id string, ids ...string) M {
		l := A{}
		for i, x := range ids {
			l = append(l, A{x, fmt.Sprint(i + 1)})
		}
		return M{"id": id, "t": "Lesson " + id, "ex": l}
	}
	put("public/books/fb/course.json", M{"sections": A{M{"t": "Part 1", "les": A{les("l1", "e1", "e3"), les("l2", "e2"), les("l3")}}}})
	put("public/books/fc/course.json", M{"sections": A{M{"t": "Class 1", "les": A{les("c1", "e1"), les("c2", "e1", "e2")}}}})
	spec := M{}
	for _, x := range ex {
		s := M{}
		if x["items"] != nil {
			s["items"] = x["items"]
		}
		spec[x["id"].(string)] = s
	}
	put("private/keys/fb.json", M{"t1": M{"spec": spec, "info": M{"e1": M{"items": M{"3": M{"tags": A{"g.b"}}}}},
		"key": M{"e1": [][]string{{"a"}, {"b"}, {"c"}, {"d"}}, "e2": [][]string{}, "e3": [][]string{{"x"}}, "e4": [][]string{}, "e5": [][]string{}}}})
	put("private/keys/fc.json", M{})
	for _, b := range []string{"mb", "mc"} {
		set := func(id string, q ...string) M {
			return M{"id": id, "title": "Exercises " + id, "kind": "section", "qids": q}
		}
		put("public/mathbooks/"+b+"/book.json", M{"id": b, "title": "Maths " + b, "chapters": A{M{"n": 1, "title": "Chapter one", "sections": A{M{"id": "1.1", "title": "Angles"}, M{"id": "1.2", "title": "Lines"}},
			"sets": A{set("1.1", "1.1.1", "1.1.2", "1.1.3"), set("1.2", "1.2.1", "1.2.2")}}}})
		put("public/mathbooks/"+b+"/points.json", M{"tags": M{"m.geo": M{"zh": "几何", "en": "Geometry"}, "m." + b + "-1": M{"n": "1", "zh": "一", "en": "One", "parent": "m.geo"},
			"m." + b + "-1-1": M{"n": "1.1", "zh": "角", "en": "Angles", "parent": "m." + b + "-1"}, "m." + b + "-1-2": M{"n": "1.2", "zh": "线", "en": "Lines", "parent": "m." + b + "-1"}, "m.alg-x": M{"zh": "方程", "en": "Equations"}}})
		num := func(v string) M {
			return M{"parts": A{M{"mode": "auto", "fields": A{M{"fid": "x1", "kind": "num", "v": v}}}}}
		}
		hand := M{"parts": A{M{"mode": "write"}}}
		put("private/math/"+b+"/keys.json", M{"1.1.1": num("1"), "1.1.2": num("2"), "1.1.3": hand, "1.2.1": num("4"), "1.2.2": num("5")})
		tg := func(s string, more ...string) M {
			m := M{"ch": "m." + b + "-1", "sec": "m." + b + "-1-" + s}
			if len(more) > 0 {
				m["more"] = more
			}
			return m
		}
		put("private/math/"+b+"/tags.json", M{"1.1.1": tg("1", "m.alg-x"), "1.1.2": tg("1"), "1.1.3": tg("1"), "1.2.1": tg("2"), "1.2.2": tg("2")})
	}
}

func rowKey(r sRow) string {
	return fmt.Sprintf("%s %s %s %s/%d %s %s", r.S, r.Ex, r.N, r.Kind, r.Check, r.Res, r.By)
}

func wantRows(t *testing.T, got []sRow, want ...string) {
	t.Helper()
	l := []string{}
	for _, r := range got {
		l = append(l, rowKey(r))
	}
	if strings.Join(l, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows:\n%s\nwant:\n%s", strings.Join(l, "\n"), strings.Join(want, "\n"))
	}
}

// res: "1" a right slot, "0" a wrong one, "-" an empty one.
func rnd(at string, sec int, res string) ExRound {
	r := ExRound{At: at, Sec: sec, Answers: map[string]string{}, Res: map[string]ExRes{}}
	for i, c := range res {
		k := fmt.Sprint(i + 1)
		r.Answers[k] = map[rune]string{'1': "ok", '0': "bad", '-': ""}[c]
		r.Res[k] = ExRes{Max: 1, M: map[rune]float64{'1': 1}[c]}
	}
	return r
}

const d1, d2, d3, d4 = "2026-12-01T18:00:00.000Z", "2026-12-02T18:00:00.000Z", "2026-12-03T18:00:00.000Z", "2026-12-04T18:00:00.000Z"

func putEx(r *ExRec) { r.Book = "fb"; writeJ(exFile("k1", "fb", r.ID), r) }

func TestStatRowsFrench(t *testing.T) {
	stSite(t)
	putEx(&ExRec{ID: "e1", State: "closed", UpdatedAt: d2, Rounds: []ExRound{rnd(d1, 60, "101-"), rnd(d2, 30, "1110")}})
	s := statRows("k1")
	// one wrong gap makes the item wrong; nothing written at all is "not answered"; a correction has rows only for what was not right
	wantRows(t, s.rows, "fr e1 1 first/1 c auto", "fr e1 2 first/1 w auto", "fr e1 3 first/1 n auto", "fr e1 2 fix/2 c auto", "fr e1 3 fix/2 w auto")
	if len(s.rows) != 5 {
		return
	}
	if r := s.rows[0]; r.At != d1 || r.Sec != 60 || r.Book != "fb" || strings.Join(r.Tags, " ") != "g.a s.co" {
		t.Errorf("first row %+v", r)
	}
	if r := s.rows[2]; strings.Join(r.Tags, " ") != "g.b s.co" {
		t.Errorf("points of an item with its own: %v", r.Tags)
	}
	if s.rows[3].At != d2 || s.rows[3].Sec != 30 {
		t.Errorf("correction %+v", s.rows[3])
	}
	if s.damaged != 0 {
		t.Errorf("damaged %d", s.damaged)
	}
}

func TestStatRowsParentAndRedo(t *testing.T) {
	stSite(t)
	r1 := rnd(d1, 0, "1011")
	r1.Res["2"] = ExRes{M: 1, Max: 1, Mach: &ExMach{0, ""}, OvAt: d2} // a parent accepted the answer
	old := rnd(d1, 0, "1")
	putEx(&ExRec{ID: "e1", State: "open", UpdatedAt: d3, Runs: []ExRun{{At: d3, Closed: true, Rounds: []ExRound{r1}}}, Rounds: []ExRound{rnd(d3, 0, "0111")}})
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: d1, Rounds: []ExRound{old}, Ov: map[string]float64{"1|ok": 1}}) // the old program kept no machine verdict
	// the first run counts; doing the exercise again is practice
	wantRows(t, statRows("k1").rows, "fr e1 1 first/1 c auto", "fr e1 2 first/1 c parent", "fr e1 3 first/1 c auto", "fr e3 1 first/1 c parent",
		"fr e1 1 retry/1 w auto", "fr e1 2 retry/1 c auto", "fr e1 3 retry/1 c auto")
}

func TestStatRowsSelfAndWaiting(t *testing.T) {
	stSite(t)
	putEx(&ExRec{ID: "e2", State: "closed", UpdatedAt: d1, Self: map[string]float64{"1": .5}, Sec: 600})
	putEx(&ExRec{ID: "e3", State: "open", Ready: true, UpdatedAt: d2, Draft: map[string]string{"1": "x"}, Sec: 20})
	putEx(&ExRec{ID: "e4", State: "closed", UpdatedAt: d3})
	s := statRows("k1")
	wantRows(t, s.rows, "fr e2 1 first/1 self self", "fr e2 2 first/1 self self", "fr e3 1 first/1 wait ")
	if len(s.rows) == 3 && (s.rows[0].Pt != .5 || !s.rows[0].Marked || s.rows[1].Marked || s.rows[0].Sec != 600 || s.rows[2].Sec != 20) {
		t.Errorf("self marks %+v %+v %+v", s.rows[0], s.rows[1], s.rows[2])
	}
	acc := accOf(s.rows)
	if acc.N != 0 || acc.Wait != 1 || acc.Self != 2 {
		t.Errorf("waiting and self-marked are no part of the accuracy: %+v", acc)
	}
}

func mAtt(id, set, at string, rounds ...M) M {
	l := A{}
	for _, r := range rounds {
		l = append(l, r)
	}
	return M{"id": id, "set": set, "createdAt": at, "updatedAt": at, "each": true, "rounds": l, "marks": M{}, "draft": M{}}
}
func mRound(at string, kv ...string) M {
	q, ans := M{}, M{}
	for i := 0; i < len(kv); i += 2 {
		e := M{"st": kv[i+1], "at": at, "sec": 40}
		if kv[i] != "1.1.3" {
			e["res"] = M{"x1": kv[i+1] == "c"}
		}
		q[kv[i]], ans[kv[i]] = e, M{"x1": "7"}
	}
	return M{"at": at, "q": q, "ans": ans}
}

func TestStatRowsMaths(t *testing.T) {
	stSite(t)
	a := mAtt("a1", "1.1", d1, mRound(d1, "1.1.1", "c", "1.1.2", "w", "1.1.3", "pending"), mRound(d2, "1.1.2", "c"))
	b := mAtt("a2", "1.1", d3, mRound(d3, "1.1.1", "w"))
	x := mAtt("a0", "1.2", d1, mRound(d1, "1.2.1", "w"))
	x["deleted"] = true
	y := mAtt("a4", "1.2", d4, mRound(d4, "1.2.1", "c"))
	save("k1", "mb", M{"attempts": A{a, b, x, y}, "problems": M{"1.9": M{"tries": A{M{"st": "w"}}}}})
	s := statRows("k1")
	wantRows(t, s.rows, "ma 1.1.1  first/1 c auto", "ma 1.1.2  first/1 w auto", "ma 1.1.3  first/1 wait ", "ma 1.1.2  fix/2 c auto", "ma 1.1.1  retry/1 w auto", "ma 1.2.1  first/1 c auto")
	if len(s.rows) > 0 {
		if r := s.rows[0]; r.Sec != 40 || r.Set != "1.1" || r.Book != "mb" || strings.Join(r.Tags, " ") != "m.mb-1 m.mb-1-1" || strings.Join(r.More, " ") != "m.alg-x" {
			t.Errorf("maths row %+v", r)
		}
	}
	// a parent marks the proof: partly right; the second time right. The mark came from an AI suggestion the parent confirmed
	asM(a["marks"])["1.1.3|0"] = "p"
	a["notes"] = M{"1.1.3": M{"t": "x", "src": "ai"}}
	asM(asM(asA(a["rounds"])[1])["q"])["1.1.3"] = M{"st": "pending", "at": d2}
	asM(a["marks"])["1.1.3|1"] = "c"
	save("k1", "mb", M{"attempts": A{a}})
	l := statRows("k1").rows
	wantRows(t, l, "ma 1.1.1  first/1 c auto", "ma 1.1.2  first/1 w auto", "ma 1.1.3  first/1 p ai", "ma 1.1.2  fix/2 c auto", "ma 1.1.3  fix/2 c ai")
	if ac := accOf(l); ac.N != 3 || ac.Score != 1.5 || ac.Pct != 50 {
		t.Errorf("a partly right answer is half: %+v", ac)
	}
	if len(l) > 2 && (l[1].Fixed || !l[2].Fixed) { // typed questions are made good in a practice set, handwriting in the correction
		t.Errorf("made good: typed %v, by hand %v", l[1].Fixed, l[2].Fixed)
	}
}

// A blank question of a set that was handed in as a whole is "not answered"; the second round keeps what was right.
func TestStatRowsMathsWholeSet(t *testing.T) {
	stSite(t)
	r1, r2 := mRound(d1, "1.1.1", "c", "1.1.2", "w", "1.1.3", "w"), mRound(d2, "1.1.2", "w", "1.1.3", "w")
	asM(asM(r1["q"])["1.1.3"])["blank"] = true
	asM(asM(r1["ans"])["1.1.2"])["x1"] = " "
	asM(r2["q"])["1.1.1"] = M{"st": "c", "keep": true}
	a := mAtt("a1", "1.1", d1, r1, r2)
	delete(a, "each")
	save("k1", "mb", M{"attempts": A{a}})
	wantRows(t, statRows("k1").rows, "ma 1.1.1  first/1 c auto", "ma 1.1.2  first/1 n auto", "ma 1.1.3  first/1 n auto", "ma 1.1.2  fix/2 w auto", "ma 1.1.3  fix/2 w auto")
}

// A confirmed analysis moves the mistake to its own point; a slip belongs to no point.
func TestStatRowsAnalysis(t *testing.T) {
	stSite(t)
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", d1, mRound(d1, "1.1.1", "w", "1.1.2", "w"))}})
	anaSave("k1", "mb", M{"1.1.1": M{"a": "a1", "hist": A{M{"type": "knowledge", "point": "m.mb-1-2", "conf": "high"}}}, "1.1.2": M{"a": "a1", "hist": A{M{"type": "slip", "conf": "high"}}}})
	l := statRows("k1").rows
	if len(l) != 2 {
		t.Fatalf("%d rows", len(l))
	}
	if strings.Join(l[0].Tags, " ") != "m.mb-1-2 m.mb-1" || l[0].Cause != "knowledge" || len(l[1].Tags) != 0 || l[1].Cause != "slip" {
		t.Errorf("%+v\n%+v", l[0], l[1])
	}
}

func reSet(id, book, ex string, rounds []ExRound, slots ...int) *ReSet {
	return &ReSet{ID: id, Tag: "g.a", CreatedAt: d2, Parts: []*RePart{{Book: book, Ex: ex, Items: []RePick{{N: "2", Slots: slots}}, Rec: &ExRec{ID: ex, Book: book, State: "closed", Rounds: rounds}}}}
}

func TestStatRowsPractice(t *testing.T) {
	stSite(t)
	putEx(&ExRec{ID: "e1", State: "closed", UpdatedAt: d1, Rounds: []ExRound{rnd(d1, 0, "1011")}})
	retrySave("k1", reSet("20261202-180000-aaaaaa", "fb", "e1", []ExRound{rnd(d2, 25, "0000"), rnd(d3, 0, "0100")}, 2))
	l := statRows("k1").rows
	wantRows(t, l, "fr e1 1 first/1 c auto", "fr e1 2 first/1 w auto", "fr e1 3 first/1 c auto", "fr e1 2 retry/1 w auto", "fr e1 2 retry/2 c auto")
	if len(l) == 5 && (l[1].Fixed || l[3].Sec != 25) {
		t.Errorf("wrong at the first check of the practice is not made good; %+v", l[3])
	}
	retrySave("k1", reSet("20261204-180000-bbbbbb", "fb", "e1", []ExRound{rnd(d4, 0, "0100")}, 2)) // the newest set decides
	if l = statRows("k1").rows; !l[1].Fixed {
		t.Error("right in the newest practice: made good")
	}
}

// Exercises shared by two courses, and two maths books, are counted once each.
func TestStatRowsOnce(t *testing.T) {
	stSite(t)
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: d1, Rounds: []ExRound{rnd(d1, 0, "1")}})
	for _, b := range []string{"mb", "mc"} {
		save("k1", b, M{"attempts": A{mAtt("a1", "1.1", d2, mRound(d2, "1.1.1", "c"))}})
	}
	l := statRows("k1").rows
	wantRows(t, l, "fr e3 1 first/1 c auto", "ma 1.1.1  first/1 c auto", "ma 1.1.1  first/1 c auto")
	if len(l) == 3 && l[1].Book == l[2].Book {
		t.Error("two books, one name")
	}
	if len(statRows("k2").rows) != 0 {
		t.Error("the other child has rows")
	}
}

// A record that cannot be read is said, the others are counted, nothing is written.
func TestStatRowsDamaged(t *testing.T) {
	stSite(t)
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: d1, Rounds: []ExRound{rnd(d1, 0, "1")}})
	keep(exFile("k1", "fb", "e1"), []byte(`{"id":"e1","rou`))
	keep(stFile("k1", "mb"), []byte(``))
	keep(filepath.Join(retryDir("k1"), "20261202-180000-aaaaaa.json"), []byte(`{`))
	before := filesIn(t, DATA)
	s := statRows("k1")
	wantRows(t, s.rows, "fr e3 1 first/1 c auto")
	if s.damaged != 3 {
		t.Errorf("damaged: %d, want 3", s.damaged)
	}
	if fmt.Sprint(before) != fmt.Sprint(filesIn(t, DATA)) {
		t.Error("files changed")
	}
}

// The rows are kept until a record, an analysis or the content changes.
func TestStatRowsCache(t *testing.T) {
	stSite(t)
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: d1, Rounds: []ExRound{rnd(d1, 0, "1")}})
	a := statRows("k1")
	if statRows("k1") != a {
		t.Error("made again without a change")
	}
	putEx(&ExRec{ID: "e1", State: "closed", UpdatedAt: d2, Rounds: []ExRound{rnd(d2, 0, "1111")}})
	b := statRows("k1")
	if b == a || len(b.rows) != 4 {
		t.Errorf("a new record is not seen: %d rows", len(b.rows))
	}
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", d3, mRound(d3, "1.1.1", "w"))}})
	if len(statRows("k1").rows) != 5 {
		t.Error("a new maths answer is not seen")
	}
	anaSave("k1", "mb", M{"1.1.1": M{"a": "a1", "hist": A{M{"type": "slip", "conf": "high"}}}})
	if l := statRows("k1").rows; l[4].Cause != "slip" {
		t.Error("an analysis is not seen")
	}
}

// The rows say the same as the knowledge points of today: same number of questions and of mistakes for every point.
func TestStatRowsAgreeWithKnow(t *testing.T) {
	stSite(t)
	putEx(&ExRec{ID: "e1", State: "closed", UpdatedAt: d2, Rounds: []ExRound{rnd(d1, 0, "101-"), rnd(d2, 0, "1110")}})
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: d2, Rounds: []ExRound{rnd(d1, 0, "0")}})
	a := mAtt("a1", "1.1", d1, mRound(d1, "1.1.1", "w", "1.1.2", "w", "1.1.3", "pending"))
	asM(a["marks"])["1.1.3|0"] = "p"
	save("k1", "mb", M{"attempts": A{a, mAtt("a2", "1.2", d2, mRound(d2, "1.2.1", "c", "1.2.2", "w"))}})
	anaSave("k1", "mb", M{"1.1.2": M{"a": "a1", "hist": A{M{"type": "knowledge", "point": "m.mb-1-2", "conf": "high"}}}})
	for _, bs := range [][]string{{"fb"}, {mathPre + "mb"}} {
		b := knowBook(bs[0])
		if b == nil {
			t.Fatal("no points in " + bs[0])
		}
		rows, selfs, _ := knowRows("k1", bs, kFilter{})
		st := asM(knowStats(rows, selfs, b.tags, map[string]bool{}, 1)["tags"])
		if len(st) < 3 {
			t.Fatalf("few points: %v", st)
		}
		for tag, v := range st {
			n, wrong := 0, 0.0
			for _, r := range statRows("k1").rows {
				if m, ok := r.miss(tag); ok {
					n, wrong = n+1, wrong+m
				}
			}
			if n != asM(v)["done"].(int) || math.Abs(wrong-asM(v)["wrong"].(float64)) > 1e-9 {
				t.Errorf("%s: rows say %d questions, %v wrong; the points say %v, %v", tag, n, wrong, asM(v)["done"], asM(v)["wrong"])
			}
		}
	}
}

// The days are those of the family's clock (D-057), summer and winter.
func TestDayOf(t *testing.T) {
	for at, want := range map[string]string{"2026-12-22T23:59:00.000Z": "2026-12-22", "2026-12-23T00:01:00.000Z": "2026-12-23", "2026-06-30T23:59:59.000Z": "2026-06-30", "2026-07-01T00:00:00.000Z": "2026-07-01", "": "", "nonsense": ""} {
		if got := dayOf(at); got != want {
			t.Errorf("%s: %s, want %s", at, got, want)
		}
	}
}
