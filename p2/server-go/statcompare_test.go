// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"fmt"
	"strings"
	"testing"
)

// 1b step 9: old and new numbers side by side. A difference without a known reason is marked, never explained away.

func cmpFind(t *testing.T, l []cmpLine, what, name string) cmpLine {
	t.Helper()
	for _, x := range l {
		if x.what == what && strings.Contains(x.name, name) {
			return x
		}
	}
	t.Fatalf("no line %s %s", what, name)
	return cmpLine{}
}

func unexplained(l []cmpLine) (o []string) {
	for _, x := range l {
		if x.check {
			o = append(o, x.what+" "+x.name+": "+strings.Join(x.why, "; "))
		}
	}
	return
}

func TestCompare(t *testing.T) {
	stSite(t)
	r := rnd(d1, 0, "1010")
	r.Res["3"] = ExRes{M: 1, Max: 1}
	r.Res["2"] = ExRes{M: 1, Max: 1}
	r.Res["3"] = ExRes{M: 0, Max: 1} // item 2: gap 2 right, gap 3 wrong
	r.Res["4"] = ExRes{M: .5, Max: 1}
	putEx(&ExRec{ID: "e1", State: "closed", UpdatedAt: d1, Rounds: []ExRound{r}})
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: d1, Rounds: []ExRound{rnd(d1, 0, "1")}})
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", d1, mRound(d1, "1.1.1", "c", "1.1.2", "w", "1.1.3", "pending")), mAtt("a2", "1.2", d2, mRound(d2, "1.2.1", "c", "1.2.2", "c"))}})
	l := compareKid("k1", statRows("k1"))
	if u := unexplained(l); len(u) > 0 {
		t.Errorf("not explained: %v", u)
	}
	// by hand: old 1+1+0+0.5 and 1 of 5 gaps = 70%; new: items 1 right, 2 wrong, 3 half = wrong, e3 right: 2 of 4
	x := cmpFind(t, l, "科目", "法语")
	if x.oldN != 5 || x.oldPct != 70 || x.newN != 4 || x.newPct != 50 || x.oldGrade != "黄" || x.newGrade != "要补" || len(x.why) != 3 {
		t.Errorf("French %+v", x)
	}
	if x = cmpFind(t, l, "科目", "数学"); x.oldN != 4 || x.newN != 4 || x.oldPct != 75 || x.newPct != 75 || x.oldGrade != "黄" || x.newGrade != "要补" {
		t.Errorf("maths %+v", x)
	}
	if x = cmpFind(t, l, "课", "Lesson l1"); x.oldDone != "完成" || x.newDone != "未完成" { // every exercise done, not ticked by the child
		t.Errorf("lesson %+v", x)
	}
	if x = cmpFind(t, l, "课", "Lesson c1"); x.oldN != -1 || x.newN != 3 { // the old page does not show the course that uses the exercises of another one
		t.Errorf("second course %+v", x)
	}
	if x = cmpFind(t, l, "知识点", "1.1 角"); x.oldN != 2 || x.newN != 2 || x.oldPct != 50 || x.newPct != 50 || x.oldGrade != "不足 5 题" {
		t.Errorf("point %+v", x)
	}
}

func TestCompareFindsTheUnexplained(t *testing.T) {
	for _, name := range []string{"a row is lost", "a wrong result", "a gap of no item"} {
		fillKid(t)
		s := *statRows("k1")
		s.rows = append([]sRow{}, s.rows...)
		switch name {
		case "a row is lost":
			s.rows = s.rows[1:]
		case "a wrong result":
			for i := range s.rows {
				if s.rows[i].S == "ma" && s.rows[i].Res == "w" {
					s.rows[i].Res = "c"
				}
			}
		case "a gap of no item":
			r := rnd(d1, 0, "10101")
			putEx(&ExRec{ID: "e1", State: "closed", UpdatedAt: d1, Rounds: []ExRound{r}})
			s = *statRows("k1")
		}
		if len(unexplained(compareKid("k1", &s))) == 0 {
			t.Errorf("%s: not noticed", name)
		}
	}
}

func TestWeakBorder(t *testing.T) {
	for _, c := range []struct {
		right, n float64
		want     bool
	}{{69, 100, true}, {70, 100, true}, {79, 100, true}, {79.4, 100, true}, {80, 100, false}, {4, 5, false}, {3.5, 5, true}} {
		if got := isWeak(c.n-c.right, c.n); got != c.want {
			t.Errorf("%v of %v right: %v", c.right, c.n, got)
		}
	}
}

func TestCompareReport(t *testing.T) {
	fillKid(t)
	users.Kids[0].Name = "Zebulon"
	before := fmt.Sprint(filesIn(t, DATA))
	var b strings.Builder
	statCompareReport(&b)
	if o := b.String(); strings.Contains(o, "Zebulon") || strings.Contains(o, "k1") || !strings.Contains(o, "孩子 A") || !strings.Contains(o, "孩子 B") || !strings.Contains(o, "要查的：0") {
		t.Errorf("report:\n%s", o)
	}
	if fmt.Sprint(filesIn(t, DATA)) != before {
		t.Error("the report wrote something")
	}
}
