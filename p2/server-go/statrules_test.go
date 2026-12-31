// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"fmt"
	"testing"
)

// 1b step 5: one set of rules for all numbers (docs/product-design.md 9, D-036 to D-040, D-057).

func TestGrade(t *testing.T) {
	for _, c := range []struct {
		score, n float64
		pct      int
		want     string
	}{{0, 5, 0, "weak"}, {79, 100, 79, "weak"}, {794, 1000, 79, "weak"}, {796, 1000, 80, "fair"}, {80, 100, 80, "fair"}, {89, 100, 89, "fair"}, {90, 100, 90, "good"}, {94, 100, 94, "good"}, {95, 100, 95, "secure"}, {5, 5, 100, "secure"}} {
		if p := pctOf(c.score, c.n); p != c.pct || gradeOf(p) != c.want {
			t.Errorf("%v of %v: %d %s, want %d %s", c.score, c.n, p, gradeOf(p), c.pct, c.want)
		}
	}
	if gradeOf(-1) != "" {
		t.Error("no question, no grade")
	}
}

// fr rows for one point: "c", "w", "p" or "n", one a day; "+" puts the next one into the same check.
func seq(tag, s string) []sRow {
	o, day, same := []sRow{}, 1, false
	for i, c := range s {
		if c == '+' {
			same = true
			continue
		}
		if !same && len(o) > 0 {
			day++
		}
		same = false
		r := sRow{S: "fr", Ex: fmt.Sprint("x", i), N: "1", At: fmt.Sprintf("2026-11-%02dT18:00:00.000Z", day), Kind: "first", Check: 1, Res: string(c), Tags: []string{tag}}
		if c != 'c' {
			r.bad = r.Tags
		}
		o = append(o, r)
	}
	return o
}

func TestPointRules(t *testing.T) {
	for _, c := range []struct {
		name, s        string
		n              int
		wrong          float64
		pct            int
		ranked, colour bool
		againN         int
		againWrong     float64
		better         string // "", yes, no
	}{
		{"nothing wrong", "ccc", 3, 0, 100, false, true, 0, 0, ""},
		{"two are too few for a colour", "wc", 2, 1, 50, false, false, 1, 0, ""},
		{"after the first mistake", "cwcwc", 5, 2, 60, true, true, 3, 1, "no"},
		{"the same check is not later", "w+w+wc", 4, 3, 25, false, true, 1, 0, "no"},
		{"getting better: 3 of the last 4", "wwwcccw", 7, 4, 43, true, true, 6, 3, "yes"},
		{"partly right is half", "pppp", 4, 2, 50, false, true, 3, 1.5, "no"},
		{"not answered is wrong", "ncccc", 5, 1, 80, true, true, 4, 0, "yes"},
	} {
		p := pointStats(seq("g.a", c.s), map[string]M{"g.a": {}}, 1)["g.a"]
		if p == nil {
			t.Errorf("%s: no numbers", c.name)
			continue
		}
		b := ""
		if p.Better != nil {
			b = map[bool]string{true: "yes", false: "no"}[*p.Better]
		}
		if p.N != c.n || p.Wrong != c.wrong || p.Pct != c.pct || p.Ranked != c.ranked || p.Colour != c.colour || p.AgainN != c.againN || p.AgainWrong != c.againWrong || b != c.better {
			t.Errorf("%s: %+v better %q", c.name, *p, b)
		}
	}
}

// Practice and corrections say nothing about "wrong again" or "getting better": the question is known by then.
func TestPointRulesFirstOnly(t *testing.T) {
	l := seq("g.a", "wcccc")
	for i := 1; i < 5; i++ {
		l[i].Kind = "retry"
	}
	if p := pointStats(l, map[string]M{"g.a": {}}, 1)["g.a"]; p.N != 1 || p.AgainN != 0 || p.Better != nil {
		t.Errorf("%+v", *p)
	}
}

// A secondary point of maths counts with its weight for the accuracy; with weight 0 it does not count at all. A group holds an item once.
func TestPointWeightAndGroup(t *testing.T) {
	l := seq("m.a", "wwwcc")
	for i := range l {
		l[i].More = []string{"m.b"}
		if l[i].Res != "c" {
			l[i].bad = []string{"m.a", "m.b"}
		}
	}
	tags := map[string]M{"m.a": {"parent": "m.g"}, "m.b": {"parent": "m.g"}, "m.g": {}}
	p := pointStats(l, tags, .5)
	if p["m.a"].Pct != 40 || !p["m.a"].Ranked || p["m.b"].Pct != 40 || p["m.b"].Ranked || p["m.b"].N != 5 {
		t.Errorf("weights: %+v %+v", *p["m.a"], *p["m.b"])
	}
	if p["m.g"] == nil || p["m.g"].N != 5 || p["m.g"].Wrong != 3 {
		t.Errorf("group: %+v", p["m.g"])
	}
	if pointStats(l, tags, 0)["m.b"] != nil {
		t.Error("weight 0")
	}
}

func TestLessonCell(t *testing.T) {
	c := cellOf(seq("g.a", "cw"))
	if c.Colour || c.N != 2 || c.Made {
		t.Errorf("two questions: %+v", c)
	}
	l := seq("g.a", "cwn")
	l[1].Fixed = true
	if c = cellOf(l); !c.Colour || c.Grade != "weak" || c.Made {
		t.Errorf("one of two made good: %+v", c)
	}
	l[2].Fixed = true
	if c = cellOf(l); !c.Made || c.Pct != 33 {
		t.Errorf("all made good, the accuracy stays: %+v", c)
	}
	if cellOf(seq("g.a", "ccc")).Made {
		t.Error("nothing was wrong: nothing to make good")
	}
}

// Finished: French when the child ticks the lesson, maths when every question of the set is handed in.
func TestCourses(t *testing.T) {
	stSite(t)
	writeJ(lessonFile("k1", "fb"), M{"l1": d1})
	writeJ(lessonFile("k1", "fc"), M{"c2": d1})
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.2", d1, mRound(d1, "1.2.1", "c", "1.2.2", "c")), mAtt("a2", "1.1", d1, mRound(d1, "1.1.1", "c"))}})
	l := statCourses("k1")
	got := ""
	for _, c := range l {
		done, of := 0, 0
		for _, u := range c.Units {
			for _, x := range u.Lessons {
				of++
				if x.Done {
					done++
				}
			}
		}
		got += fmt.Sprintf("%s %s %s %d/%d; ", c.S, c.ID, c.Owner, done, of)
	}
	if want := "fr fb fb 1/3; fr fc fb 1/2; ma mb mb 1/2; ma mc mc 0/2; "; got != want {
		t.Errorf("courses: %s\nwant:    %s", got, want)
	}
}

// The child's list of weak points (1b step 10, D-048): below 80%, from the whole number that is shown, the same line as everywhere.
func TestWeakListLine(t *testing.T) {
	for _, c := range []struct {
		right, n int
		want     bool
	}{{69, 100, true}, {70, 100, true}, {71, 100, true}, {79, 100, true}, {80, 100, false}, {4, 5, false}, {3, 5, true}, {0, 4, false}} { // 4 questions: too few
		rows := []kRow{}
		for i := 0; i < c.n; i++ {
			rows = append(rows, kRow{book: "fb", ex: fmt.Sprint("x", i), n: "1", at: d1, k: &kEx{}, closed: true, slots: []kSlot{{n: 1, wrong: i >= c.right, tags: []string{"g.a"}}}})
		}
		l := knowStats(rows, nil, map[string]M{"g.a": {}}, map[string]bool{}, 1)["weak"].([]string)
		if (len(l) == 1) != c.want {
			t.Errorf("%d of %d right: %v", c.right, c.n, l)
		}
	}
}
