// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func againCall(method, path string, body M, parent bool) (int, M) {
	u, _ := url.Parse(path)
	raw, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, method: method, path: u.Path, q: u.Query(), raw: raw, parent: parent, me: &Sess{Role: "kid", ID: "k1"}}
	againRoutes(c)
	o := M{}
	json.Unmarshal(rec.Body.Bytes(), &o)
	return rec.Code, o
}

func TestDueDay(t *testing.T) {
	at := func(d string) string { return d + "T20:00:00.000Z" } // the evening, in the time zone of the tests
	for name, x := range map[string]struct {
		tries []dueTry
		day   string
		ok    bool
	}{
		"never practised: the next day":       {nil, "2026-03-02", true},
		"right on the day: three days on":     {[]dueTry{{at("2026-03-02"), true}}, "2026-03-05", true},
		"right late: counted from that day":   {[]dueTry{{at("2026-03-10"), true}}, "2026-03-13", true},
		"right too early: nothing changes":    {[]dueTry{{at("2026-03-01"), true}}, "2026-03-02", true},
		"twice on one day counts once":        {[]dueTry{{at("2026-03-02"), true}, {at("2026-03-02"), true}}, "2026-03-05", true},
		"wrong: from the start":               {[]dueTry{{at("2026-03-02"), true}, {at("2026-03-05"), false}}, "2026-03-06", true},
		"the last step":                       {[]dueTry{{at("2026-03-02"), true}, {at("2026-03-05"), true}, {at("2026-03-12"), true}}, "2026-03-26", true},
		"four times right: learnt":            {[]dueTry{{at("2026-03-02"), true}, {at("2026-03-05"), true}, {at("2026-03-12"), true}, {at("2026-03-26"), true}}, "", false},
		"a time that cannot be read: nothing": {[]dueTry{{"x", true}}, "", false},
	} {
		if d, ok := dueDay(at("2026-03-01"), x.tries); d != x.day || ok != x.ok {
			t.Errorf("%s: %q %v", name, d, ok)
		}
	}
	if d, ok := dueDay("", nil); ok {
		t.Errorf("no time: %q", d)
	}
}

func reviewCounts(t *testing.T) (ma, fr, done int) {
	t.Helper()
	var o struct {
		List []struct {
			S string
			N int
		}
		Done int
	}
	b, _ := json.Marshal(reviewHome("k1"))
	json.Unmarshal(b, &o)
	for _, x := range o.List {
		if x.S == "ma" {
			ma = x.N
		} else {
			fr = x.N
		}
	}
	return ma, fr, o.Done
}

func TestReview(t *testing.T) {
	fillKid(t)
	before, _ := readF(exFile("k1", "fb", "e1"))
	ma, fr, done := reviewCounts(t)
	if ma+fr == 0 || ma+fr > dueMax || done != 0 {
		t.Fatalf("due: maths %d, French %d, done %d", ma, fr, done)
	}
	if len(retrySets("k1")) != 0 {
		t.Fatal("looking makes nothing")
	}
	// only the child itself
	if c, _ := againCall("POST", "/api/review", M{"s": "fr"}, true); c != 403 {
		t.Errorf("a parent: %d", c)
	}
	if c, _ := againCall("GET", "/api/progress", nil, true); c != 403 {
		t.Errorf("a parent reads the child's page: %d", c)
	}
	for _, s := range []any{"en", "", nil} {
		if c, _ := againCall("POST", "/api/review", M{"s": s}, false); c != 400 {
			t.Errorf("subject %v: %d", s, c)
		}
	}
	c, o := againCall("POST", "/api/review", M{"s": "fr"}, false)
	sets := retrySets("k1")
	if c != 200 || len(sets) != 1 || sets[0].Due != dayOf(isoNow()) || sets[0].Tag != mixFr {
		t.Fatalf("made: %d %v %v", c, o, sets)
	}
	// opened again, not made again; the number stays
	if c, p := againCall("POST", "/api/review", M{"s": "fr"}, false); c != 200 || p["id"] != o["id"] || len(retrySets("k1")) != 1 {
		t.Errorf("a second one was made: %d %v", c, p)
	}
	if _, n, _ := reviewCounts(t); n != fr {
		t.Errorf("open: %d, before %d", n, fr)
	}
	// finished: gone for today, and the first results are as they were
	s := sets[0]
	for _, p := range s.Parts {
		res := map[string]ExRes{}
		for _, q := range p.Items {
			for _, z := range q.Slots {
				res[itoaT(z)] = ExRes{M: 1, Max: 1}
			}
		}
		p.Rec.State, p.Rec.Rounds = "closed", []ExRound{{At: isoNow(), Res: res}}
	}
	retrySave("k1", s)
	if _, n, d := reviewCounts(t); n != 0 || d != fr {
		t.Errorf("after it: %d left, %d done of %d", n, d, fr)
	}
	if c, _ := againCall("POST", "/api/review", M{"s": "fr"}, false); c != 400 {
		t.Errorf("nothing left: %d", c)
	}
	after, _ := readF(exFile("k1", "fb", "e1"))
	if string(before) != string(after) {
		t.Error("the record of the exercise was changed")
	}
	// the same questions again: not before their day, then again
	if l := dueRows("k1", dayPlus(dayOf(isoNow()), 2), retrySets("k1")); countSub(l, "fr") != 0 {
		t.Errorf("too early: %d", countSub(l, "fr"))
	}
	if l := dueRows("k1", dayPlus(dayOf(isoNow()), 3), retrySets("k1")); countSub(l, "fr") != fr {
		t.Errorf("after three days: %d of %d", countSub(l, "fr"), fr)
	}
}

func countSub(l []dueRow, s string) (n int) {
	for _, r := range l {
		if r.sub == s {
			n++
		}
	}
	return
}

func itoaT(n int) string { b, _ := json.Marshal(n); return string(b) }

// A long list of one subject does not keep the other one out; a grammar book without videos leads to its lesson.
func TestReviewInTurn(t *testing.T) {
	fillKid(t)
	d := dueNow("k1")
	n := map[string]int{}
	for _, r := range dueRows("k1", dayOf(isoNow()), nil) {
		n[r.sub]++
	}
	if len(d.rows["ma"])+len(d.rows["fr"]) != min(dueMax, n["ma"]+n["fr"]) || (n["fr"] > 0 && len(d.rows["fr"]) == 0) || (n["ma"] > 0 && len(d.rows["ma"]) == 0) {
		t.Errorf("due %v, chosen maths %d French %d", n, len(d.rows["ma"]), len(d.rows["fr"]))
	}
	rows, _, _ := knowRows("k1", kidBooks("k1", false), kFilter{})
	if l := learnPages("k1", "g.a", rows); len(l) == 0 || asM(l[0])["k"] != "les" || asM(l[0])["m"] != "l1" || asM(l[0])["book"] != "fb" {
		t.Errorf("lesson of the point: %v", l)
	}
	if l := learnPages("k1", "g.none", rows); len(l) != 0 {
		t.Errorf("no such point: %v", l)
	}
}

func TestNotDueYet(t *testing.T) {
	stSite(t)
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: now, Rounds: []ExRound{rnd(now, 0, "0")}})
	if _, fr, _ := reviewCounts(t); fr != 0 {
		t.Errorf("a mistake of today is asked again today: %d", fr)
	}
	if l := dueRows("k1", dayPlus(dayOf(now), 1), nil); len(l) != 1 {
		t.Errorf("tomorrow: %d", len(l))
	}
	putEx(&ExRec{ID: "e3", State: "open", UpdatedAt: now, Rounds: []ExRound{rnd(now, 0, "0")}})
	if l := dueRows("k1", dayPlus(dayOf(now), 9), nil); len(l) != 0 {
		t.Errorf("an exercise that is not finished: %d", len(l))
	}
}

func TestProgress(t *testing.T) {
	fillKid(t)
	c, o := againCall("GET", "/api/progress", nil, false)
	if c != 200 {
		t.Fatal(c, o)
	}
	st := asM(asM(o["stars"])["ma"])
	if m := asM(st["mb"]); m["1.2"] != float64(3) || m["1.1"] != nil { // 1.1 waits for a parent
		t.Errorf("maths stars %v", m)
	}
	if b := asM(asM(asM(o["books"])["ma"])["mb"]); b["done"] == nil || b["of"] != float64(2) || dayOf(jsStrOr(b["last"], "")) != dayOf(d3) {
		t.Errorf("book %v", b)
	}
	for _, v := range asA(o["points"]) { // words, no numbers for the child
		for _, k := range []string{"pct", "wrong", "zh"} {
			if _, ok := asM(v)[k]; ok {
				t.Errorf("the child gets %s: %v", k, v)
			}
		}
	}
	for pct, want := range map[int]int{100: 3, 95: 3, 94: 2, 90: 2, 89: 1, 80: 1, 79: 0, 0: 0} {
		if n := starsFor(pct); n != want {
			t.Errorf("%d %%: %d stars", pct, n)
		}
	}
	if b, _ := json.Marshal(o); strings.Contains(string(b), "answers") {
		t.Errorf("answers in %s", b)
	}
}

// What the child sees of an analysis: all of it when a parent shared it; only the kind of mistake when a parent confirmed it; else nothing.
func TestCauseForChild(t *testing.T) {
	fillKid(t)
	e := func(src string, sid any, share, undone bool) M {
		h := M{"at": d2, "src": src, "type": "slip", "conf": "high", "error": "SECRET", "should": "SECRET", "note": "SECRET", "step": 2}
		if sid != nil {
			h["sid"] = sid
		}
		return M{"a": "a1", "hist": A{h}, "share": share, "undone": undone}
	}
	anaSave("k1", "mb", M{"1.1.1": e("import", nil, false, false), "1.1.2": e("parent", nil, false, false), "1.1.3": e("ai", "s1", false, false), "1.2.1": e("import", nil, true, false), "1.2.2": e("parent", nil, false, true)})
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, method: "GET", path: "/api/math/analysis", q: url.Values{"book": {"mb"}}, me: &Sess{Role: "kid", ID: "k1"}}
	anaAPI(c, "k1", "mb")
	o := M{}
	json.Unmarshal(rec.Body.Bytes(), &o)
	q := asM(o["q"])
	if len(q) != 3 || q["1.1.1"] != nil || q["1.2.2"] != nil {
		t.Errorf("shown: %v", q)
	}
	for _, id := range []string{"1.1.2", "1.1.3"} {
		if l := asM(asM(q[id])["last"]); l["type"] != "slip" || l["error"] != nil || l["note"] != nil || l["step"] != nil {
			t.Errorf("%s: %v", id, l)
		}
	}
	if l := asM(asM(q["1.2.1"])["last"]); l["error"] != "SECRET" {
		t.Errorf("shared: %v", l)
	}
}
