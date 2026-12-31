// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// F2.3: the first-check rule (CLAUDE.md rule 1: first marking is the score, corrections and second checks never change it).
// Course: exWork.do called directly (no HTTP server); maths: checksOf, closedQ, handedIn, effIs, setMark.
// F2.3 : la première correction compte. F2.3：第一次批改为准。

type exRig struct {
	w     exWork
	saved int
}

func newRig(spec *ExSpec, key [][]string, wait bool) *exRig {
	g := &exRig{}
	g.w = exWork{spec: spec, key: key, wait: wait,
		new:  func() *ExRec { return exNew("bk", "e1") },
		save: func(r *ExRec) { r.V++; g.w.r = r; g.saved++ },
		view: func(r *ExRec) M { return M{} },
	}
	return g
}

// call runs one change as the child (or the parent) and returns the status code.
func (g *exRig) call(t *testing.T, method, act string, body M, parent bool) int {
	t.Helper()
	if body == nil {
		body = M{}
	}
	if g.w.r != nil {
		body["v"] = g.w.r.V
	}
	raw, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, method: method, raw: raw, parent: parent}
	g.w.do(c, act)
	return rec.Code
}

func draft(kv ...string) M {
	d := M{}
	for i := 0; i+1 < len(kv); i += 2 {
		d[kv[i]] = kv[i+1]
	}
	return M{"draft": d}
}

func exSpec3() (*ExSpec, [][]string) {
	return &ExSpec{Items: []ExItem{{N: "1", Slots: []int{1}}, {N: "2", Slots: []int{2}}, {N: "3", Slots: []int{3}}}}, [][]string{{"est"}, {"sont"}, {"a"}}
}

func TestFirstCheckCourse(t *testing.T) {
	spec, key := exSpec3()
	g := newRig(spec, key, false)
	if c := g.call(t, "PUT", "", draft("1", "est", "2", "x", "3", "y"), false); c != 200 {
		t.Fatalf("draft %d", c)
	}
	if c := g.call(t, "POST", "check", draft("1", "est", "2", "x", "3", "y"), false); c != 200 {
		t.Fatalf("check 1: %d", c)
	}
	r := g.w.r
	if len(r.Rounds) != 1 || r.State != "open" || r.Rounds[0].Res["1"].M != 1 || r.Rounds[0].Res["2"].M != 0 {
		t.Fatalf("round 1: %+v state %s", r.Rounds, r.State)
	}
	// a slot right in round 1 cannot change: the new draft for it is dropped (PUT and the check's own draft)
	g.call(t, "PUT", "", draft("1", "WRONG", "2", "sont", "3", "y"), false)
	if _, has := g.w.r.Draft["1"]; has || g.w.r.Draft["2"] != "sont" {
		t.Errorf("draft after PUT: %v", g.w.r.Draft)
	}
	if c := g.call(t, "POST", "check", draft("1", "WRONG", "2", "sont", "3", "y"), false); c != 200 {
		t.Fatalf("check 2: %d", c)
	}
	r = g.w.r
	r2 := r.Rounds[1]
	if r2.Answers["1"] != "est" || r2.Res["1"].M != 1 || r2.Res["2"].M != 1 || r2.Res["3"].M != 0 {
		t.Errorf("round 2 %+v", r2)
	}
	// closed after 2 rounds, even with a slot still wrong; round 1 is kept as it was
	if r.State != "closed" || r.Rounds[0].Answers["2"] != "x" || r.Rounds[0].Res["2"].M != 0 {
		t.Errorf("after round 2: state %s round 1 %+v", r.State, r.Rounds[0])
	}
	s := r.score(key, spec)
	if s["first"] != 1.0 || s["fixed"] != 2.0 || s["max"] != 3.0 {
		t.Errorf("score.first must come from round 1: %v", s)
	}
	for _, act := range []string{"check", "reveal", "done"} {
		if c := g.call(t, "POST", act, draft("3", "a"), false); c != 409 {
			t.Errorf("%s after the end: %d", act, c)
		}
	}
	if c := g.call(t, "PUT", "", draft("3", "a"), false); c != 409 || len(g.w.r.Rounds) != 2 {
		t.Errorf("writing after the end: %d", c)
	}
}

func TestFirstCheckCloses(t *testing.T) {
	cases := []struct {
		name   string
		rounds [][]string // answers of slots 1..3, one check each
		state  string
		first  float64
		fixed  any
	}{
		{"all right in round 1: closed at once", [][]string{{"est", "sont", "a"}}, "closed", 3, nil},
		{"one wrong in round 1: still open", [][]string{{"est", "sont", "x"}}, "open", 2, nil},
		{"wrong twice: closed after round 2", [][]string{{"x", "x", "x"}, {"y", "y", "y"}}, "closed", 0, 0.0},
		{"right in round 2 only: first stays 0", [][]string{{"x", "x", "x"}, {"est", "sont", "a"}}, "closed", 0, 3.0},
	}
	for _, c := range cases {
		spec, key := exSpec3()
		g := newRig(spec, key, false)
		for _, a := range c.rounds {
			if code := g.call(t, "POST", "check", draft("1", a[0], "2", a[1], "3", a[2]), false); code != 200 {
				t.Fatalf("%s: check %d", c.name, code)
			}
		}
		s := g.w.r.score(key, spec)
		if g.w.r.State != c.state || s["first"] != c.first || s["fixed"] != c.fixed {
			t.Errorf("%s: state %s score %v", c.name, g.w.r.State, s)
		}
		if c.state == "closed" {
			if code := g.call(t, "POST", "check", draft("1", "est"), false); code != 409 {
				t.Errorf("%s: a third check %d", c.name, code)
			}
		}
	}
}

func TestFirstCheckWaitsForParent(t *testing.T) {
	spec, key := exSpec3()
	g := newRig(spec, key, true) // only a parent may mark
	g.call(t, "POST", "check", draft("1", "est", "2", "x", "3", "a"), false)
	if r := g.w.r; len(r.Rounds) != 0 || !r.Ready {
		t.Fatalf("child check while a parent marks: %+v", r)
	}
	if c := g.call(t, "POST", "check", nil, true); c != 200 || len(g.w.r.Rounds) != 1 || g.w.r.Rounds[0].Res["2"].M != 0 || g.w.r.Ready {
		t.Errorf("parent marks: %d %+v", c, g.w.r)
	}
	if c := g.call(t, "PUT", "", draft("1", "x"), true); c != 403 {
		t.Errorf("a parent writing the child's answers: %d", c)
	}
	if c := g.call(t, "PATCH", "", M{"slot": "2", "right": true}, false); c != 403 {
		t.Errorf("a child changing a mark: %d", c)
	}
}

func TestRedoKeepsFirstRun(t *testing.T) {
	spec, key := exSpec3()
	g := newRig(spec, key, false)
	if c := g.call(t, "POST", "redo", nil, false); c != 400 {
		t.Errorf("redo before any work: %d", c)
	}
	g.call(t, "POST", "check", draft("1", "est", "2", "x", "3", "x"), false)
	if c := g.call(t, "POST", "redo", nil, false); c != 400 {
		t.Errorf("redo of an open exercise: %d", c)
	}
	g.call(t, "POST", "check", draft("2", "x", "3", "x"), false) // closed after 2 rounds, first = 1
	first := g.w.r.Rounds[0]
	for i := 0; i < 14; i++ {
		if c := g.call(t, "POST", "redo", nil, false); c != 200 {
			t.Fatalf("redo %d: %d", i, c)
		}
		g.call(t, "POST", "check", draft("1", "est", "2", "sont", "3", "a"), false) // every later run is all right
	}
	r := g.w.r
	if len(r.Runs) != 10 {
		t.Errorf("runs kept: %d", len(r.Runs))
	}
	r0 := r.Runs[0]
	if r0.Score["first"] != 1.0 || len(r0.Rounds) != 2 || r0.Rounds[0].Answers["2"] != first.Answers["2"] || !r0.Closed {
		t.Errorf("runs[0] is not the first run: %+v", r0)
	}
	if !r.Runs[1].Closed || r.Runs[9].Score["first"] != 3.0 {
		t.Errorf("later runs %+v / %+v", r.Runs[1], r.Runs[9])
	}
	if len(r.Rounds) != 1 || r.State != "closed" || r.score(key, spec)["first"] != 3.0 {
		t.Errorf("current run %+v", r)
	}
}

// maths: an attempt holds rounds[0] (first checks) and rounds[1]; marks["qid|r"] is a parent's mark.
func mAttempt(each bool, rounds ...M) M {
	a := M{"id": "a1", "rounds": A{}}
	if each {
		a["each"] = true
	}
	for _, q := range rounds {
		a["rounds"] = append(asA(a["rounds"]), M{"q": q})
	}
	return a
}
func st(v string) M { return M{"st": v} }

func TestFirstCheckMath(t *testing.T) {
	cases := []struct {
		name     string
		a        M
		qid      string
		checks   int
		closed   bool
		handedIn bool
		eff0     any
	}{
		{"set: no checks", mAttempt(false), "1.1", 0, false, false, nil},
		{"set: one round, right", mAttempt(false, M{"1.1": st("c")}), "1.1", 1, false, false, "c"},
		{"set: two rounds", mAttempt(false, M{"1.1": st("w")}, M{"1.1": st("c")}), "1.1", 2, true, true, "w"},
		{"set: a round counts for every question", mAttempt(false, M{"1.1": st("w")}, M{}), "1.2", 2, true, true, nil},
		{"each: not handed in", mAttempt(true, M{"1.1": st("c")}), "1.2", 0, false, false, nil},
		{"each: right the first time is closed", mAttempt(true, M{"1.1": st("c")}), "1.1", 1, true, true, "c"},
		{"each: wrong the first time is open", mAttempt(true, M{"1.1": st("w")}), "1.1", 1, false, false, "w"},
		{"each: waiting for a parent is handed in, not closed", mAttempt(true, M{"1.1": st("pending")}), "1.1", 1, false, true, "pending"},
		{"each: two checks", mAttempt(true, M{"1.1": st("w")}, M{"1.1": st("w")}), "1.1", 2, true, true, "w"},
		{"each: a second round without the first does not count", mAttempt(true, M{"1.2": st("w")}, M{"1.1": st("c")}), "1.1", 0, false, false, nil},
		{"each: parent's right wins over round 1", func() M { a := mAttempt(true, M{"1.1": st("w")}); a["marks"] = M{"1.1|0": "c"}; return a }(), "1.1", 1, true, true, "c"},
		{"each: parent's wrong ends the wait", func() M { a := mAttempt(true, M{"1.1": st("pending")}); a["marks"] = M{"1.1|0": "w"}; return a }(), "1.1", 1, false, false, "w"},
		{"each: an empty parent mark is no mark", func() M { a := mAttempt(true, M{"1.1": st("c")}); a["marks"] = M{"1.1|0": ""}; return a }(), "1.1", 1, true, true, "c"},
	}
	for _, c := range cases {
		if n := checksOf(c.a, c.qid); n != c.checks {
			t.Errorf("%s: checksOf %d", c.name, n)
		}
		if closedQ(c.a, c.qid) != c.closed || handedIn(c.a, c.qid) != c.handedIn {
			t.Errorf("%s: closed %v handedIn %v", c.name, closedQ(c.a, c.qid), handedIn(c.a, c.qid))
		}
		if e := eff(c.a, c.qid, 0); e != c.eff0 {
			t.Errorf("%s: eff round 1 = %v, want %v", c.name, e, c.eff0)
		}
		if c.eff0 != nil && !effIs(c.a, c.qid, 0, c.eff0.(string)) {
			t.Errorf("%s: effIs", c.name)
		}
	}
	// a parent's mark of the first check only (both=false) leaves round 2 to the machine; eff beyond the rounds is nil
	a := mAttempt(true, M{"1.1": st("w")}, M{"1.1": st("w")})
	setMark(a, "1.1", "c", "", "parent", false)
	if !effIs(a, "1.1", 0, "c") || !effIs(a, "1.1", 1, "w") || eff(a, "1.1", 2) != nil || asM(a["marks"])["1.1|1"] != nil {
		t.Errorf("mark of round 1 only: %v", a["marks"])
	}
	setMark(a, "1.1", "", "", "parent", true)
	if !effIs(a, "1.1", 0, "w") || len(asM(a["marks"])) != 0 {
		t.Errorf("mark taken away: %v", a["marks"])
	}
}
