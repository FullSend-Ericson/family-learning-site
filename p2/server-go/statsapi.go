// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* The numbers for the new parent pages, all from the rows of stats.go (docs/plan-1b.md). Parents only, read only.
   GET /api/stats/overview?kid=                       subjects -> courses -> units -> lessons, questions a day, points that go wrong again
   GET /api/stats/progress?kid=&course=[&lesson=]     one course, or the rows of one lesson
   GET /api/stats/progress?kid=&by=date[&from=&to=]   the days with their rows, the newest first
   GET /api/stats/errors?kid=&s=fr|ma[&tag=|&cause=]  every point; or the rows of one point (tag=mix, m.mix: the mistakes of all points), or of one cause
   GET /api/stats/question?kid=&s=&book=&ex=         all answers of one question of maths or exercise of French, and its place in the book
   GET /api/stats/attempts.csv[?kid=]                 all rows (statscsv.go) */

import (
	"regexp"
	"sort"
	"strings"
)

// requireParent (D-055): the one check of the parent's role. false: the answer is sent, the handler returns.
func requireParent(c *Ctx) bool {
	if !c.parent {
		errMsg(c, 403, "parent only")
	}
	return c.parent
}

func statsRoutes(c *Ctx) bool {
	if !strings.HasPrefix(c.path, "/api/stats/") {
		return false
	}
	statsAPI(c)
	return true
}

func statsAPI(c *Ctx) {
	if !requireParent(c) {
		return
	}
	if c.method != "GET" {
		errMsg(c, 405, "method not allowed")
		return
	}
	kid := c.q.Get("kid")
	if c.path == "/api/stats/attempts.csv" {
		statsCSV(c, kid)
		return
	}
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	switch c.path {
	case "/api/stats/overview":
		statsOverview(c, kid)
	case "/api/stats/progress":
		statsProgress(c, kid)
	case "/api/stats/marking":
		send(c, 200, M{"items": markingQueue(kid, statRows(kid)), "today": dayOf(isoNow())}, nil)
	case "/api/stats/errors":
		statsErrors(c, kid)
	case "/api/stats/question":
		statsQuestion(c, kid)
	default:
		errMsg(c, 404, "not found")
	}
}

type rowOut struct {
	S      string   `json:"s"`
	Book   string   `json:"book"`
	Ex     string   `json:"ex"`
	N      string   `json:"n,omitempty"`
	No     string   `json:"no,omitempty"`   // French: the number of the exercise as printed...
	Page   string   `json:"page,omitempty"` // ...and its page
	Set    string   `json:"set,omitempty"`
	At     string   `json:"at"`
	Day    string   `json:"day"`
	Kind   string   `json:"kind"`
	Check  int      `json:"check"`
	Res    string   `json:"res"`
	By     string   `json:"by"`
	Sec    int      `json:"sec,omitempty"`
	Cause  string   `json:"cause,omitempty"`
	Fixed  bool     `json:"fixed,omitempty"`
	Pt     *float64 `json:"pt,omitempty"`
	Points []string `json:"points"`
	More   []string `json:"more,omitempty"`
}

var reExPage = regexp.MustCompile(`-p(\d+)-`)

// exPage: the page of the book, from the name of the exercise ("fr-bk1-livre-p12-3b"); "" when it has none.
func exPage(id string) string {
	if m := reExPage.FindStringSubmatch(id); m != nil {
		return m[1]
	}
	return ""
}

func rowsOut(rows []sRow) []rowOut {
	o := make([]rowOut, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		x := rowOut{r.S, r.Book, r.Ex, r.N, "", "", r.Set, r.At, dayOf(r.At), r.Kind, r.Check, r.Res, r.By, r.Sec, r.Cause, r.Fixed, nil, append([]string{}, r.Tags...), r.More}
		if kb := knowBook(r.Book); r.S == "fr" && kb != nil && kb.ex[r.Ex] != nil {
			x.No, x.Page = jsStrOr(kb.ex[r.Ex].x["n"], ""), exPage(r.Ex)
		}
		if r.Marked {
			x.Pt = &r.Pt
		}
		o = append(o, x)
	}
	return o
}

func pick(rows []sRow, f func(*sRow) bool) []sRow {
	o := []sRow{}
	for i := range rows {
		if f(&rows[i]) {
			o = append(o, rows[i])
		}
	}
	return o
}

type nowAt struct {
	Unit   string `json:"unit"`
	Lesson string `json:"lesson"`
	Day    string `json:"day"`
}

type node struct {
	S  string `json:"s,omitempty"`
	ID string `json:"id"`
	T  string `json:"t"`
	cell
	Sub     string `json:"sub,omitempty"`
	IsDone  bool   `json:"done"`   // a lesson
	DoneN   int    `json:"doneN" ` // a unit, course or subject: how many of its lessons are finished
	Of      int    `json:"of"`
	Now     *nowAt `json:"now,omitempty"` // a course: where the newest first answer is
	Units   []node `json:"units,omitempty"`
	Lessons []node `json:"lessons,omitempty"`
}

// courseRows: the places of the rows of a course, by exercise (maths: by set).
func courseRows(rows []sRow, c *sCourse) (by map[string][]int) {
	by = map[string][]int{}
	for i := range rows {
		if r := &rows[i]; r.S == c.S && r.Book == c.Owner {
			k := r.Ex
			if r.S == "ma" {
				k = r.Set
			}
			by[k] = append(by[k], i)
		}
	}
	return
}

func gather(rows []sRow, by map[string][]int, ex []string) []sRow {
	seen, l := map[int]bool{}, []int{}
	for _, e := range ex {
		for _, i := range by[e] {
			if !seen[i] {
				seen[i] = true
				l = append(l, i)
			}
		}
	}
	sort.Ints(l) // the order of time
	o := make([]sRow, len(l))
	for j, i := range l {
		o[j] = rows[i]
	}
	return o
}

func courseNode(rows []sRow, c *sCourse) node {
	by := courseRows(rows, c)
	o, all, at := node{S: c.S, ID: c.ID, T: c.T, Units: []node{}}, []string{}, ""
	for _, u := range c.Units {
		un, ex := node{ID: u.ID, T: u.T, Lessons: []node{}}, []string{}
		for _, l := range u.Lessons {
			ln := node{ID: l.ID, T: l.T, Sub: l.Sub, IsDone: l.Done, cell: cellOf(gather(rows, by, l.Ex))}
			un.Of++
			if l.Done {
				un.DoneN++
			}
			for _, e := range l.Ex {
				for _, i := range by[e] {
					if r := &rows[i]; r.Kind == "first" && r.At > at {
						at, o.Now = r.At, &nowAt{u.ID, l.ID, dayOf(r.At)}
					}
				}
			}
			ex = append(ex, l.Ex...)
			un.Lessons = append(un.Lessons, ln)
		}
		un.cell, all = cellOf(gather(rows, by, ex)), append(all, ex...)
		o.DoneN, o.Of = o.DoneN+un.DoneN, o.Of+un.Of
		o.Units = append(o.Units, un)
	}
	o.cell = cellOf(gather(rows, by, all))
	return o
}

type dayUnit struct {
	S      string `json:"s"`
	Course string `json:"course"`
	Unit   string `json:"unit"`
	T      string `json:"t"`
	N      int    `json:"n"` // answers, corrections and practice too
}

type dayOut struct {
	D string `json:"d"`
	acc
	Again int            `json:"again"` // answers of corrections and practice
	Sec   map[string]int `json:"sec"`
	What  []dayUnit      `json:"what"` // the units the answers belong to
	Rows  []rowOut       `json:"rows,omitempty"`
}

// unitAt: the unit of every exercise ("fr|book|exercise") and set ("ma|book|set"), in the book's own course.
func unitAt(courses []sCourse) map[string]dayUnit {
	o := map[string]dayUnit{}
	for _, c := range courses {
		for _, u := range c.Units {
			for _, l := range u.Lessons {
				for _, e := range l.Ex {
					if k := c.S + "|" + c.ID + "|" + e; c.ID == c.Owner && o[k].S == "" {
						o[k] = dayUnit{S: c.S, Course: c.ID, Unit: u.ID, T: u.T}
					}
				}
			}
		}
	}
	return o
}

// whatOf: the units of some answers, in the order of time. A set the parent made is in no unit.
func whatOf(rows []sRow, at map[string]dayUnit) []dayUnit {
	o, n := []dayUnit{}, map[dayUnit]int{}
	for i := range rows {
		r := &rows[i]
		k := r.Ex
		if r.S == "ma" {
			k = r.Set
		}
		u := at[r.S+"|"+r.Book+"|"+k]
		u.S = r.S
		if n[u] == 0 {
			o = append(o, u)
		}
		n[u]++
	}
	for i := range o {
		o[i].N = n[o[i]]
	}
	return o
}

// days: the newest first; a day with study time and no answer is there too.
func daysOf(kid string, rows []sRow, courses []sCourse, from, to string, full bool) []dayOut {
	at := unitAt(courses)
	by, sec := map[string][]sRow{}, map[string]map[string]int{}
	in := func(d string) bool { return d != "" && (from == "" || d >= from) && (to == "" || d <= to) }
	for i := range rows {
		if d := dayOf(rows[i].At); in(d) {
			by[d] = append(by[d], rows[i])
		}
	}
	for d, v := range readM(timeFile(kid)) {
		if in(d) {
			sec[d] = map[string]int{}
			for s, n := range asM(v) {
				sec[d][s] = int(jsNumOr0(n))
			}
			if _, ok := by[d]; !ok {
				by[d] = nil // a day without answers
			}
		}
	}
	l := []string{}
	for d := range by {
		l = append(l, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(l)))
	o := []dayOut{}
	for _, d := range l {
		x := dayOut{D: d, acc: accOf(by[d]), Sec: sec[d], What: whatOf(by[d], at)}
		if x.Sec == nil {
			x.Sec = map[string]int{}
		}
		for i := range by[d] {
			if by[d][i].Kind != "first" {
				x.Again++
			}
		}
		if full {
			x.Rows = rowsOut(by[d])
		}
		o = append(o, x)
	}
	return o
}

// againOf: the four points that go wrong again most often.
func againOf(rows []sRow) []M {
	o := []M{}
	for _, sub := range []string{"fr", "ma"} {
		for _, p := range pointsOut(pick(rows, func(r *sRow) bool { return r.S == sub }), sub) {
			if n, w := p["againN"].(int), p["againWrong"].(float64); p["ranked"] == true && n >= rankMin && w > 0 {
				p["s"] = sub
				o = append(o, p)
			}
		}
	}
	rate := func(p M) float64 { return p["againWrong"].(float64) / float64(p["againN"].(int)) }
	sort.SliceStable(o, func(i, j int) bool { return rate(o[i]) > rate(o[j]) })
	return o[:min(4, len(o))]
}

func statsOverview(c *Ctx, kid string) {
	s := statRows(kid)
	subjects, courses := []M{}, statCourses(kid)
	wait := map[string]int{} // what is to mark: a French exercise is one, a maths question is one
	for _, x := range markingQueue(kid, s) {
		if x.State == "mark" {
			wait[x.S]++
		}
	}
	for _, sub := range []string{"fr", "ma"} {
		rows := pick(s.rows, func(r *sRow) bool { return r.S == sub })
		cell, l, done, of := cellOf(rows), []node{}, 0, 0
		for i := range courses {
			if courses[i].S == sub {
				n := courseNode(s.rows, &courses[i])
				l, done, of = append(l, n), done+n.DoneN, of+n.Of
			}
		}
		subjects = append(subjects, M{"s": sub, "n": cell.N, "score": cell.Score, "pct": cell.Pct, "wait": wait[sub], "self": cell.Self, "grade": cell.Grade, "colour": cell.Colour, "made": cell.Made, "doneN": done, "of": of, "courses": l, "domains": domainsOf(rows, sub)})
	}
	send(c, 200, M{"subjects": subjects, "wait": wait["fr"] + wait["ma"], "again": againOf(s.rows), "days": daysOf(kid, s.rows, courses, "", "", false), "today": dayOf(isoNow()), "damaged": s.damaged}, nil)
}

// domainsOf aggregates first-attempt mastery by top-level subject domain for the parent Home cockpit.
func domainsOf(rows []sRow, sub string) []M {
	o := []M{}
	if sub == "fr" {
		defs := [3]struct{ id, zh, en string }{{"g.", "语法", "Grammar"}, {"v.", "词汇", "Vocabulary"}, {"s.", "听说读写", "Skills"}}
		for _, d := range defs {
			domRows := pick(rows, func(r *sRow) bool {
				if !r.counts() {
					return false
				}
				for _, t := range r.Tags {
					if strings.HasPrefix(t, d.id) {
						return true
					}
				}
				return false
			})
			if len(domRows) == 0 {
				continue
			}
			c, wrong := cellOf(domRows), 0
			for _, r := range domRows {
				if r.Res != "c" {
					wrong++
				}
			}
			o = append(o, M{"id": d.id, "zh": d.zh, "en": d.en, "n": c.N, "wrong": wrong, "pct": c.Pct})
		}
		return o
	}
	tags := subTags(sub)
	st := pointStats(rows, tags, subWeight(sub))
	roots := []string{}
	for t, v := range tags {
		if v != nil && jsStrOr(v["parent"], "") == "" && st[t] != nil && st[t].N > 0 {
			roots = append(roots, t)
		}
	}
	order := map[string]int{"m.geo": 0, "m.alg": 1, "m.num": 2, "m.cnt": 3}
	sort.Slice(roots, func(i, j int) bool {
		a, oka := order[roots[i]]
		b, okb := order[roots[j]]
		if oka && okb {
			return a < b
		}
		if oka != okb {
			return oka
		}
		return roots[i] < roots[j]
	})
	for _, t := range roots {
		v, x := tags[t], st[t]
		zh := jsStrOr(v["zh"], jsStrOr(v["en"], t))
		en := jsStrOr(v["en"], jsStrOr(v["zh"], t))
		o = append(o, M{"id": t, "zh": zh, "en": en, "n": x.N, "wrong": x.Wrong, "pct": x.Pct})
	}
	return o
}

func statsProgress(c *Ctx, kid string) {
	s := statRows(kid)
	if c.q.Get("by") == "date" {
		send(c, 200, M{"days": daysOf(kid, s.rows, statCourses(kid), c.q.Get("from"), c.q.Get("to"), true), "damaged": s.damaged}, nil)
		return
	}
	for _, x := range statCourses(kid) {
		if x.ID != c.q.Get("course") {
			continue
		}
		id := c.q.Get("lesson")
		if id == "" {
			send(c, 200, M{"course": courseNode(s.rows, &x), "damaged": s.damaged}, nil)
			return
		}
		for _, u := range x.Units {
			for _, l := range u.Lessons {
				if l.ID == id {
					rows := gather(s.rows, courseRows(s.rows, &x), l.Ex)
					send(c, 200, M{"lesson": node{ID: l.ID, T: l.T, Sub: l.Sub, IsDone: l.Done, cell: cellOf(rows)}, "rows": rowsOut(rows)}, nil)
					return
				}
			}
		}
	}
	errMsg(c, 404, "no such course or lesson")
}

func statsQuestion(c *Ctx, kid string) {
	s, book, ex := c.q.Get("s"), c.q.Get("book"), c.q.Get("ex")
	set := statRows(kid)
	rows := pick(set.rows, func(r *sRow) bool { return r.S == s && r.Book == book && r.Ex == ex })
	key := ex
	if len(rows) == 0 {
		errMsg(c, 404, "no answers to this question")
		return
	}
	if s == "ma" {
		key = rows[0].Set
	}
	o := M{"rows": rowsOut(rows), "course": "", "courseT": "", "unit": "", "unitT": "", "lesson": "", "lessonT": "", "damaged": set.damaged}
	for _, x := range statCourses(kid) {
		if x.S != s || x.ID != book {
			continue
		}
		o["course"], o["courseT"] = x.ID, x.T
		for _, u := range x.Units {
			for _, l := range u.Lessons {
				if o["lesson"] == "" && contains(l.Ex, key) {
					o["unit"], o["unitT"], o["lesson"], o["lessonT"] = u.ID, u.T, l.ID, l.T
				}
			}
		}
	}
	send(c, 200, o, nil)
}

// subTags: the points of all books of a subject. Points that are not of one book ("Equations") are the same in all of them.
func subTags(sub string) map[string]M {
	bs, o := kidBooks("", true), map[string]M{}
	if sub == "ma" {
		bs = mathKnowBooks()
	}
	for _, b := range bs {
		if k := knowBook(b); k != nil {
			for t, v := range k.tags {
				o[t] = v
			}
		}
	}
	return o
}

func subWeight(sub string) float64 {
	if sub == "ma" {
		return moreWeight()
	}
	return 1
}

// shownPoints: the points that can be ranked. A chapter (or wider point) stands in when none of its parts has enough questions; a whole field
// ("Geometry") and the skills (s.) are not on the list.
func shownPoints(p map[string]*pStat, tags map[string]M) []string {
	above, kids := map[string]bool{}, map[string]bool{}
	for t := range tags {
		if a := jsStrOr(tags[t]["parent"], ""); a != "" {
			kids[a] = true
		}
	}
	for t, x := range p {
		if x.Ranked {
			for a, n := jsStrOr(tags[t]["parent"], ""), 0; a != "" && n < 6; a, n = jsStrOr(tags[a]["parent"], ""), n+1 {
				above[a] = true
			}
		}
	}
	o := []string{}
	for t, x := range p {
		field := kids[t] && jsStrOr(tags[t]["parent"], "") == ""
		if x.Ranked && !above[t] && !field && !strings.HasPrefix(t, "s.") {
			o = append(o, t)
		}
	}
	sort.Strings(o)
	return o
}

// pointsOut: every point with numbers, those with most mistakes first; "ranked" only for the points of the list.
func pointsOut(rows []sRow, sub string) []M {
	tags := subTags(sub)
	st := pointStats(rows, tags, subWeight(sub))
	shown, l := map[string]bool{}, []string{}
	for _, t := range shownPoints(st, tags) {
		shown[t] = true
	}
	for t := range st {
		l = append(l, t)
	}
	sort.Slice(l, func(i, j int) bool {
		a, b := st[l[i]], st[l[j]]
		if x, y := a.wwrong*b.wn, b.wwrong*a.wn; x != y {
			return x > y
		}
		if a.Wrong != b.Wrong {
			return a.Wrong > b.Wrong
		}
		return l[i] < l[j]
	})
	o := []M{}
	for _, t := range l {
		x, v := st[t], tags[t]
		o = append(o, M{"tag": t, "no": v["n"], "zh": v["zh"], "en": v["en"], "fr": v["fr"], "parent": v["parent"], "n": x.N, "wrong": x.Wrong, "pct": x.Pct, "grade": x.Grade, "ranked": shown[t], "colour": x.Colour,
			"againN": x.AgainN, "againWrong": x.AgainWrong, "better": x.Better, "last": x.Last, "group": errGroup(&sRow{S: sub, Tags: []string{t}}, tags), "seq": x.seq[max(0, len(x.seq)-seqMax):]})
	}
	return o
}

const seqMax = 14 // answers shown one by one beside a point

// errGroup: under which heading a mistake is counted: French grammar "g.", words "v."...; maths: the chapter, or the field for the points without one.
func errGroup(r *sRow, tags map[string]M) string {
	l := r.bad
	if len(l) == 0 {
		l = r.Tags
	}
	if len(l) == 0 {
		return ""
	}
	t := l[0]
	for _, x := range l { // a skill (listening, reading...) only when there is nothing more exact
		if strings.HasPrefix(t, "s.") {
			t = x
		}
	}
	if r.S == "fr" {
		return (t + ".")[:strings.Index(t+".", ".")+1]
	}
	for n := 0; n < 6; n++ {
		up := jsStrOr(tags[t]["parent"], "")
		if up == "" || jsStrOr(tags[up]["parent"], "") == "" {
			break
		}
		t = up
	}
	return t
}

func statsErrors(c *Ctx, kid string) {
	sub, tag := c.q.Get("s"), c.q.Get("tag")
	if sub != "fr" && sub != "ma" {
		errMsg(c, 400, "bad subject")
		return
	}
	s := statRows(kid)
	rows := pick(s.rows, func(r *sRow) bool { return r.S == sub })
	if tag == "" {
		causes, by := map[string]int{"knowledge": 0, "slip": 0, "misread": 0}, c.q.Get("cause")
		if _, ok := causes[by]; by != "" && !ok {
			errMsg(c, 400, "bad cause")
			return
		}
		if by != "" {
			send(c, 200, M{"rows": rowsOut(pick(rows, func(r *sRow) bool { return r.Cause == by }))}, nil)
			return
		}
		tags, count, order, wrong, unknown := subTags(sub), map[string]int{}, []string{}, 0, 0
		for i := range rows {
			r := &rows[i]
			if r.Cause != "" {
				causes[r.Cause]++
			}
			if !r.counts() || r.Res == "c" {
				continue
			}
			wrong++
			if r.Cause == "" {
				unknown++
			}
			g := errGroup(r, tags)
			if count[g]++; count[g] == 1 {
				order = append(order, g)
			}
		}
		sort.SliceStable(order, func(i, j int) bool { return count[order[i]] > count[order[j]] })
		groups := []M{}
		for _, g := range order {
			v := tags[g]
			groups = append(groups, M{"id": g, "wrong": count[g], "no": v["n"], "zh": v["zh"], "en": v["en"], "fr": v["fr"]})
		}
		send(c, 200, M{"points": pointsOut(rows, sub), "wrong": wrong, "unknown": unknown, "groups": groups, "causes": causes, "min": rankMin, "damaged": s.damaged}, nil)
		return
	}
	tags := subTags(sub)
	mix := isMix(tag) && (tag == mixMa) == (sub == "ma") // every mistake of the subject, to choose from
	if tags[tag] == nil && !mix {
		errMsg(c, 404, "no such point")
		return
	}
	under := map[string]bool{tag: true}
	for t := range tags {
		for a, n := t, 0; a != "" && n < 6; a, n = jsStrOr(tags[a]["parent"], ""), n+1 {
			if a == tag {
				under[t] = true
			}
		}
	}
	has := func(l []string) bool {
		if mix {
			return true
		}
		for _, t := range l {
			if under[t] {
				return true
			}
		}
		return false
	}
	var point any
	for _, p := range pointsOut(rows, sub) {
		if p["tag"] == tag {
			point = p
		}
	}
	weeks := pointWeeks(rows, tag, under, subWeight(sub))
	rows = pick(rows, func(r *sRow) bool { return (has(r.Tags) || has(r.More)) && (!mix || r.counts() && r.Res != "c") })
	wrong := []string{} // the mistakes of the point, newest first, named like "can"
	for i := len(rows) - 1; i >= 0; i-- {
		if r := &rows[i]; r.counts() && r.Res != "c" && has(r.bad) {
			wrong = append(wrong, r.Book+"|"+r.Ex+"|"+r.N)
		}
	}
	can := []string{}
	l, open := retryRows(kid, tag, kFilter{}, true, true, mastered(retrySets(kid)))
	for i := range l {
		can = append(can, practiceItem(&l[i]))
	}
	send(c, 200, M{"tag": tag, "point": point, "weeks": weeks, "wrong": wrong, "can": can, "open": open, "taken": practiceTaken(kid), "busy": practiceBusy(kid, tag), "rows": rowsOut(rows)}, nil)
}
