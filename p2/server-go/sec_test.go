// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"math"
	"testing"
)

// 1b step 2: the seconds a child spent on an exercise or question come with the check. They never change a mark.

func TestSecOf(t *testing.T) {
	for _, c := range []struct {
		v    any
		want int
	}{{nil, 0}, {float64(0), 0}, {float64(-5), 0}, {float64(1), 1}, {75.9, 75}, {float64(14400), 14400}, {float64(99999), 14400}, {"60", 0}, {math.NaN(), 0}, {math.Inf(1), 0}, {M{}, 0}, {true, 0}, {json.Number("75.9"), 75}, {json.Number("1e999"), 0}, {json.Number("-3"), 0}} {
		if got := secOf(c.v); got != c.want {
			t.Errorf("secOf(%v) = %d, want %d", c.v, got, c.want)
		}
	}
}

func with(b M, k string, v any) M { b[k] = v; return b }

func TestSecCourseEachCheck(t *testing.T) {
	spec, key := exSpec3()
	g := newRig(spec, key, false)
	if c := g.call(t, "POST", "check", with(draft("1", "est", "2", "x", "3", "y"), "sec", float64(90)), false); c != 200 {
		t.Fatal(c)
	}
	if c := g.call(t, "POST", "check", with(draft("2", "sont", "3", "z"), "sec", float64(30)), false); c != 200 {
		t.Fatal(c)
	}
	if r := g.w.r.Rounds; r[0].Sec != 90 || r[1].Sec != 30 {
		t.Errorf("seconds %d, %d", r[0].Sec, r[1].Sec)
	}
	if g.w.r.Sec != 0 {
		t.Errorf("left over: %d", g.w.r.Sec)
	}
}

func TestSecNeverStopsACheck(t *testing.T) {
	for _, v := range []any{nil, "x", float64(-1), M{}} {
		spec, key := exSpec3()
		g := newRig(spec, key, false)
		if c := g.call(t, "POST", "check", with(draft("1", "est"), "sec", v), false); c != 200 || len(g.w.r.Rounds) != 1 || g.w.r.Rounds[0].Sec != 0 {
			t.Errorf("sec %v: %d", v, c)
		}
	}
}

// A refused check stores nothing, its seconds neither.
func TestSecOfARefusedCheck(t *testing.T) {
	spec, key := exSpec3()
	g := newRig(spec, key, false)
	if c := g.call(t, "POST", "check", with(draft("1", " "), "sec", float64(50)), false); c != 400 || g.saved != 0 {
		t.Errorf("code %d, saved %d", c, g.saved)
	}
}

// When a parent marks, the child's seconds wait in the record until the marking; the parent's own time is no work of the child.
func TestSecWaitsForTheParent(t *testing.T) {
	spec, key := exSpec3()
	g := newRig(spec, key, true)
	g.call(t, "POST", "check", with(draft("1", "est"), "sec", float64(40)), false)
	g.call(t, "PUT", "", draft("1", "est", "2", "sont"), false)
	g.call(t, "POST", "check", with(draft("1", "est", "2", "sont"), "sec", float64(20)), false)
	if len(g.w.r.Rounds) != 0 || g.w.r.Sec != 60 {
		t.Fatalf("waiting: %d rounds, %d s", len(g.w.r.Rounds), g.w.r.Sec)
	}
	g.call(t, "POST", "check", M{"sec": float64(500)}, true)
	if len(g.w.r.Rounds) != 1 || g.w.r.Rounds[0].Sec != 60 || g.w.r.Sec != 0 {
		t.Errorf("after the marking: %+v, %d", g.w.r.Rounds, g.w.r.Sec)
	}
}

// Without automatic marking (writing, speaking) the seconds stay in the record, and go with the run when it is done again.
func TestSecWithoutMarking(t *testing.T) {
	spec := &ExSpec{Whole: "self"}
	g := newRig(spec, [][]string{}, false)
	if c := g.call(t, "POST", "reveal", with(draft("x", "Bonjour"), "sec", float64(600)), false); c != 200 || g.w.r.Sec != 600 {
		t.Fatalf("reveal %d, %d s", c, g.w.r.Sec)
	}
	g.call(t, "POST", "redo", nil, false)
	if g.w.r.Sec != 0 || g.w.r.Runs[0].Sec != 600 {
		t.Errorf("redo: %d, run %d", g.w.r.Sec, g.w.r.Runs[0].Sec)
	}
}

func TestSecIsNotShownToTheChild(t *testing.T) {
	l := []ExRound{{At: "x", Sec: 9}}
	if roundsFor(l, false)[0].Sec != 0 || roundsFor(l, true)[0].Sec != 9 || l[0].Sec != 9 {
		t.Error("course")
	}
	a := M{"rounds": A{M{"q": M{"1.1": M{"st": "c", "sec": 9.0}}}}}
	if asM(asM(asM(asA(kidAttempt(a)["rounds"])[0])["q"])["1.1"])["sec"] != nil || asM(asM(asM(asA(a["rounds"])[0])["q"])["1.1"])["sec"] == nil {
		t.Error("maths")
	}
}
