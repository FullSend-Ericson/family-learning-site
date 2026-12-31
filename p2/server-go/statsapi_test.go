// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// 1b step 6: the numbers as the new parent pages will get them. Every total can be added up again from the rows.

func statsGet(t *testing.T, path string, parent bool, out any) int {
	t.Helper()
	code, body := statsBody(path, parent)
	if out != nil && code == 200 {
		if err := json.Unmarshal([]byte(body), out); err != nil {
			t.Fatal(err, body)
		}
	}
	return code
}

func statsBody(path string, parent bool) (int, string) {
	u, _ := url.Parse(path)
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, method: "GET", path: u.Path, q: u.Query(), parent: parent, me: &Sess{Role: "kid", ID: "k1"}}
	statsAPI(c)
	return rec.Code, rec.Body.String()
}

func fillKid(t *testing.T) {
	t.Helper()
	stSite(t)
	putEx(&ExRec{ID: "e1", State: "closed", UpdatedAt: d2, Rounds: []ExRound{rnd(d1, 60, "101-"), rnd(d2, 30, "1110")}})
	putEx(&ExRec{ID: "e2", State: "closed", UpdatedAt: d2, Self: map[string]float64{"1": 1}})
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: d2, Rounds: []ExRound{rnd(d2, 0, "0")}})
	writeJ(lessonFile("k1", "fb"), M{"l1": d1})
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", d1, mRound(d1, "1.1.1", "c", "1.1.2", "w", "1.1.3", "pending")), mAtt("a2", "1.2", d3, mRound(d3, "1.2.1", "c", "1.2.2", "c"))}})
	writeJ(timeFile("k1"), M{dayOf(d1): M{"fr": 100, "ma": 50}, dayOf(d3): M{"ma": 70}})
}

func TestStatsOnlyForParents(t *testing.T) {
	fillKid(t)
	for _, p := range []string{"overview", "progress", "errors", "attempts.csv"} {
		if c, b := statsBody("/api/stats/"+p+"?kid=k1", false); c != 403 || strings.TrimSpace(b) != `{"error":"parent only"}` { // and nothing after it
			t.Errorf("%s: a child gets %d %.200s", p, c, b)
		}
		if c := statsGet(t, "/api/stats/"+p+"?kid=nobody", true, nil); c != 404 {
			t.Errorf("%s: no such child: %d", p, c)
		}
	}
	if c := statsGet(t, "/api/stats/other?kid=k1", true, nil); c != 404 {
		t.Errorf("unknown page %d", c)
	}
}

type tCell struct {
	ID, T, Grade   string
	N, Pct, Wait   int
	Self           int
	Done           bool
	DoneN, Of      int
	Score          float64
	Colour, Made   bool
	Units, Lessons []tCell
}

func TestStatsOverview(t *testing.T) {
	fillKid(t)
	var o struct {
		Subjects []struct {
			tCell
			S       string
			Courses []tCell
			Domains []struct {
				ID, Zh, En string
				N, Wrong   int
				Pct        int
			}
		}
		Wait, Damaged int
		Days          []struct {
			D string
			N int
		}
	}
	if c := statsGet(t, "/api/stats/overview?kid=k1", true, &o); c != 200 || len(o.Subjects) != 2 {
		t.Fatalf("%d %+v", c, o)
	}
	fr, ma := o.Subjects[0], o.Subjects[1]
	if fr.S != "fr" || fr.N != 4 || fr.Score != 1 || fr.Pct != 25 || fr.Grade != "weak" || fr.Self != 2 || len(fr.Courses) != 2 {
		t.Errorf("French %+v", fr)
	}
	if ma.S != "ma" || ma.N != 4 || ma.Score != 3 || ma.Pct != 75 || ma.Wait != 1 || o.Wait != 1 {
		t.Errorf("maths %+v, waiting %d", ma, o.Wait)
	}
	if len(fr.Domains) != 2 || fr.Domains[0].ID != "g." || fr.Domains[0].N != 4 || fr.Domains[0].Wrong != 3 || fr.Domains[0].Pct != 25 || fr.Domains[1].ID != "s." || fr.Domains[1].N != 3 {
		t.Errorf("French domains %+v", fr.Domains)
	}
	if len(ma.Domains) != 2 || ma.Domains[0].ID != "m.geo" || ma.Domains[0].N != 4 || ma.Domains[0].Wrong != 1 || ma.Domains[0].Pct != 75 || ma.Domains[1].ID != "m.alg-x" || ma.Domains[1].N != 1 || ma.Domains[1].Pct != 100 {
		t.Errorf("maths domains %+v", ma.Domains)
	}
	// two courses share e1: each shows it, the subject counts it once
	if a, b := fr.Courses[0], fr.Courses[1]; a.N != 4 || b.N != 3 || a.DoneN != 1 || a.Of != 3 || b.Of != 2 || b.Units[0].Lessons[1].N != 3 || b.Units[0].N != 3 {
		t.Errorf("shared exercises %+v %+v", a, b)
	}
	if l := ma.Courses[0].Units[0].Lessons; !l[1].Done || l[0].Done || l[1].Colour || l[1].Pct != 100 {
		t.Errorf("maths sections %+v", l)
	}
	n := 0
	for _, d := range o.Days {
		n += d.N
	}
	if n != fr.N+ma.N {
		t.Errorf("the days have %d questions, the subjects %d", n, fr.N+ma.N)
	}
}

type tRow struct {
	S, Book, Ex, N, Day, Res, By, Kind string
	Check, Sec                         int
	Fixed                              bool
}

func TestStatsProgress(t *testing.T) {
	fillKid(t)
	var l struct{ Rows []tRow }
	if c := statsGet(t, "/api/stats/progress?kid=k1&course=fb&lesson=l1", true, &l); c != 200 || len(l.Rows) != 6 { // e1: 3 + 2 corrections, e3: 1
		t.Fatalf("lesson %d %+v", c, l)
	}
	if c := statsGet(t, "/api/stats/progress?kid=k1&course=mb&lesson=1.1", true, &l); c != 200 || len(l.Rows) != 3 || l.Rows[1].Ex != "1.1.2" || l.Rows[1].Sec != 40 {
		t.Errorf("maths section %d %+v", c, l)
	}
	if c := statsGet(t, "/api/stats/progress?kid=k1&course=nope", true, nil); c != 404 {
		t.Errorf("unknown course %d", c)
	}
	var d struct {
		Days []struct {
			D      string
			N, Pct int
			Sec    map[string]int
			Rows   []tRow
		}
	}
	if c := statsGet(t, "/api/stats/progress?kid=k1&by=date", true, &d); c != 200 || len(d.Days) != 3 {
		t.Fatalf("days %d %+v", c, d)
	}
	if x := d.Days[0]; x.D != "2026-12-03" || x.N != 2 || x.Pct != 100 || x.Sec["ma"] != 70 { // the newest first
		t.Errorf("first day %+v", x)
	}
	if statsGet(t, "/api/stats/progress?kid=k1&by=date&from=2026-12-02&to=2026-12-02", true, &d); len(d.Days) != 1 || d.Days[0].N != 1 {
		t.Errorf("one day %+v", d.Days)
	}
}

func TestStatsErrors(t *testing.T) {
	stSite(t)
	at := []string{d1, d2, d3, d4, "2026-12-05T18:00:00.000Z", "2026-12-06T18:00:00.000Z"}
	r := []ExRound{rnd(at[0], 0, "0000")}
	putEx(&ExRec{ID: "e1", State: "open", UpdatedAt: at[0], Rounds: r})
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", d1, mRound(d1, "1.1.1", "w", "1.1.2", "w")), mAtt("a2", "1.2", d2, mRound(d2, "1.2.1", "w", "1.2.2", "c"))}})
	save("k1", "mc", M{"attempts": A{mAtt("a1", "1.1", d3, mRound(d3, "1.1.1", "w"))}})
	anaSave("k1", "mb", M{"1.1.2": M{"a": "a1", "hist": A{M{"type": "slip", "conf": "high"}}}})
	var o struct {
		Points []struct {
			Tag, Grade         string
			N, Pct, AgainN     int
			Wrong, AgainWrong  float64
			Ranked, Colour, Of bool
		}
		Causes map[string]int
		Books  []string
	}
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=ma", true, &o); c != 200 || o.Causes["slip"] != 1 {
		t.Fatalf("%d %+v", c, o)
	}
	by := map[string]int{}
	for _, p := range o.Points {
		by[p.Tag] = p.N
	}
	if by["m.mb-1"] != 3 || by["m.mc-1"] != 1 || by["m.mb-1-2"] != 2 || by["m.alg-x"] != 2 {
		t.Errorf("points of two books: %v", by)
	}
	var one struct {
		Tag  string
		Rows []tRow
	}
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=ma&tag=m.mb-1-2", true, &one); c != 200 || len(one.Rows) != 2 || one.Rows[0].Res != "w" || one.Rows[1].Res != "c" {
		t.Errorf("one point %d %+v", c, one)
	}
	// a whole field: the questions of the points below it, of both books; the slip belongs to no point
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=ma&tag=m.geo", true, &one); c != 200 || len(one.Rows) != 4 {
		t.Errorf("a field %d %+v", c, one)
	}
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=en", true, nil); c != 400 {
		t.Errorf("English is not in the statistics: %d", c)
	}
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=fr&tag=g.zz", true, nil); c != 404 {
		t.Errorf("unknown point %d", c)
	}
}

// The points on the list: a section when it has enough questions, else its chapter; never a whole field ("Geometry").
func TestShownPoints(t *testing.T) {
	tags := map[string]M{"m.geo": {}, "m.b-1": {"parent": "m.geo", "n": "1"}, "m.b-1-1": {"parent": "m.b-1", "n": "1.1"}, "m.b-1-2": {"parent": "m.b-1", "n": "1.2"}, "m.b-2": {"parent": "m.geo", "n": "2"}, "m.b-2-1": {"parent": "m.b-2", "n": "2.1"}, "m.x": {}, "s.co": {}}
	p := map[string]*pStat{}
	for k, n := range map[string]int{"m.geo": 20, "m.b-1": 9, "m.b-1-1": 6, "m.b-1-2": 3, "m.b-2": 5, "m.b-2-1": 4, "m.x": 5, "s.co": 9} {
		p[k] = &pStat{N: n, Ranked: n >= 5}
	}
	got := shownPoints(p, tags)
	want := map[string]bool{"m.b-1-1": true, "m.b-2": true, "m.x": true}
	if len(got) != len(want) {
		t.Errorf("%v", got)
	}
	for _, g := range got {
		if !want[g] {
			t.Errorf("%s must not be on the list", g)
		}
	}
}

// Phase 2, home page: where the child is in each course.
func TestStatsNow(t *testing.T) {
	type now struct{ Unit, Lesson, Day string }
	get := func() map[string]*now {
		var o struct {
			Subjects []struct {
				Courses []struct {
					ID  string
					Now *now
				}
			}
		}
		if c := statsGet(t, "/api/stats/overview?kid=k1", true, &o); c != 200 {
			t.Fatal(c)
		}
		m := map[string]*now{}
		for _, s := range o.Subjects {
			for _, c := range s.Courses {
				m[c.ID] = c.Now
			}
		}
		return m
	}
	stSite(t)
	if m := get(); len(m) != 4 || m["fb"] != nil || m["mb"] != nil {
		t.Errorf("a child who has not begun is nowhere: %+v", m)
	}
	fillKid(t)
	m := get()
	for id, want := range map[string]now{"fb": {"0", "l1", dayOf(d2)}, "fc": {"0", "c2", dayOf(d2)}, "mb": {"1", "1.2", dayOf(d3)}} {
		if m[id] == nil || *m[id] != want {
			t.Errorf("%s: %+v, want %+v", id, m[id], want)
		}
	}
	if m["mc"] != nil {
		t.Errorf("a book without answers: %+v", m["mc"])
	}
	// practice and corrections of an old lesson do not move the child back
	rows := []sRow{{S: "ma", Book: "mb", Set: "1.2", At: d2, Kind: "first"}, {S: "ma", Book: "mb", Set: "1.1", At: d3, Kind: "retry"}, {S: "ma", Book: "mb", Set: "1.1", At: d4, Kind: "fix"}}
	for _, c := range statCourses("k1") {
		if c.ID == "mb" {
			if n := courseNode(rows, &c); n.Now == nil || n.Now.Lesson != "1.2" {
				t.Errorf("after practice: %+v", n.Now)
			}
		}
	}
}

// "Wrong again and again" shows points one can practise, the same as on the page of mistakes: no whole field ("Geometry"), no chapter beside its own section.
func TestStatsAgainOnlyPoints(t *testing.T) {
	stSite(t)
	rows := []sRow{}
	for i := range 8 {
		rows = append(rows, sRow{S: "ma", Book: "mb", Set: "1.1", Ex: fmt.Sprint("q", i), At: strings.Replace(d1, "-01T", fmt.Sprintf("-%02dT", i+1), 1), Kind: "first", Res: "w", Tags: []string{"m.mb-1-1"}, bad: []string{"m.mb-1-1"}})
	}
	l := []string{}
	for _, p := range againOf(rows) {
		l = append(l, fmt.Sprint(p["s"], " ", p["tag"], " ", p["againN"], " ", p["againWrong"]))
	}
	if strings.Join(l, "; ") != "ma m.mb-1-1 7 7" {
		t.Errorf("%q", l)
	}
	if l := againOf(nil); len(l) != 0 {
		t.Errorf("nothing done: %+v", l)
	}
}

// Phase 2, progress page: which units a day was about, and the number of a French exercise as it is printed.
func TestStatsDayUnits(t *testing.T) {
	fillKid(t)
	var o struct {
		Days []struct {
			D    string
			What []struct {
				S, Course, Unit, T string
				N                  int
			}
		}
	}
	statsGet(t, "/api/stats/overview?kid=k1", true, &o)
	got := []string{}
	for _, d := range o.Days {
		for _, w := range d.What {
			got = append(got, fmt.Sprintf("%s %s %s/%s %s %d", d.D[8:], w.S, w.Course, w.Unit, w.T, w.N))
		}
	}
	// every answer of the day, corrections too; a shared exercise belongs to the book's own course
	want := "03 ma mb/1 Chapter one 2; 02 fr fb/0 Part 1 5; 01 fr fb/0 Part 1 3; 01 ma mb/1 Chapter one 3"
	if strings.Join(got, "; ") != want {
		t.Errorf("%s\nwant %s", strings.Join(got, "; "), want)
	}
}

func TestRowNumber(t *testing.T) {
	for id, want := range map[string]string{"fr-bk1-livre-p12-3b": "12", "fr1-ho-p7-2": "7", "fr4-u1-c1-e2": "", "e1": ""} {
		if g := exPage(id); g != want {
			t.Errorf("%s: page %q, want %q", id, g, want)
		}
	}
	fillKid(t)
	knowBook("fb").ex["e1"].x["n"] = "3b"
	for _, r := range rowsOut(statRows("k1").rows) {
		if r.Ex == "e1" && r.No != "3b" || r.S == "ma" && r.No != "" {
			t.Errorf("%s %s: number %q", r.S, r.Ex, r.No)
		}
	}
}

// Phase 2, detail of a question: all its answers in the order of time, and where it is.
func TestStatsQuestion(t *testing.T) {
	fillKid(t)
	var o struct {
		Rows                 []tRow
		Course, Unit, Lesson string
		CourseT, UnitT       string
		LessonT, No          string
	}
	if c := statsGet(t, "/api/stats/question?kid=k1&s=fr&book=fb&ex=e1", true, &o); c != 200 || len(o.Rows) != 5 || o.Rows[0].Kind != "first" || o.Rows[4].Kind != "fix" {
		t.Fatalf("%d %+v", c, o)
	}
	if o.Course != "fb" || o.Unit != "0" || o.Lesson != "l1" || o.CourseT != "French Book" || o.UnitT != "Part 1" || o.LessonT != "Lesson l1" {
		t.Errorf("place %+v", o)
	}
	if c := statsGet(t, "/api/stats/question?kid=k1&s=ma&book=mb&ex=1.1.2", true, &o); c != 200 || len(o.Rows) != 1 || o.Rows[0].Res != "w" || o.Course != "mb" || o.Unit != "1" || o.Lesson != "1.1" {
		t.Errorf("maths %d %+v", c, o)
	}
	for _, q := range []string{"s=fr&book=fb&ex=nope", "s=ma&book=mb&ex=9.9", "s=ma&book=fb&ex=e1", "s=fr&book=nope&ex=e1", ""} {
		if c := statsGet(t, "/api/stats/question?kid=k1&"+q, true, nil); c != 404 {
			t.Errorf("%q: %d", q, c)
		}
	}
	if c, _ := statsBody("/api/stats/question?kid=k1&s=fr&book=fb&ex=e1", false); c != 403 {
		t.Errorf("a child gets %d", c)
	}
}
