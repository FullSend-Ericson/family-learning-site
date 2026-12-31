// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* What the child's pages show besides the work itself (owner):
   - old mistakes come back 1, 3, 7 and 14 days after they were made or last practised, at most dueMax a day, maths and French together;
   - stars of a finished lesson, from the first check: 80 % one, 90 % two, 95 % three (the grades of the site, D-048);
   - how far every book is and when it was used last, to find a book again in a long shelf;
   - the grade of every knowledge point in words, never a percentage.
   GET /api/progress        stars, books and points, only the child itself
   POST /api/review {s}     the review of today for one subject (ma | fr): opened again, or made from the mistakes that are due
   Nothing here changes a first mark: a review is a practice set like the others (know.go), its results are counted apart. Which day a mistake comes back is
   worked out from the records each time; nothing else is stored but ReSet.Due, the day a review was made for. */

import (
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

const dueMax = 5 // questions a day

var dueAfter = []int{1, 3, 7, 14} // days; after the last one right the question is learnt

func againRoutes(c *Ctx) bool {
	if c.path != "/api/progress" && c.path != "/api/review" {
		return false
	}
	if c.parent || findKid(c.me.ID) == nil {
		errMsg(c, 403, "only the child")
		return true
	}
	switch c.method + " " + c.path {
	case "GET /api/progress":
		stars, bs := coursesOf(c.me.ID)
		send(c, 200, M{"stars": stars, "books": bs, "points": gradesOf(c.me.ID)}, nil)
	case "POST /api/review":
		reviewOpen(c)
	default:
		errMsg(c, 405, "method not allowed")
	}
	return true
}

/* ---------- old mistakes ---------- */

type dueTry struct {
	at    string
	right bool
}

// dueDay: when a mistake comes back. first = when it was made; tries = its practices, oldest first. A practice before the day changes nothing when it
// was right; a wrong one starts again from the first step. ok = false: learnt, or the time cannot be read.
func dueDay(first string, tries []dueTry) (day string, ok bool) {
	step, day := 0, dayPlus(dayOf(first), dueAfter[0])
	for _, t := range tries {
		d := dayOf(t.at)
		if d == "" || day == "" {
			return "", false
		}
		if !t.right {
			step, day = 0, dayPlus(d, dueAfter[0])
		} else if d >= day {
			if step++; step == len(dueAfter) {
				return "", false
			}
			day = dayPlus(d, dueAfter[step])
		}
	}
	return day, day != ""
}

func dayPlus(day string, n int) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, n).Format("2006-01-02")
}

type dueRow struct {
	kRow
	day string
	sub string
}

// dueRows: the mistakes that may come back today, the longest waiting first; without those of an exercise that is not finished, of a practice that is
// not finished, and those written by hand.
func dueRows(kid, today string, sets []*ReSet) []dueRow {
	tries, taken := map[string][]dueTry{}, map[string]bool{}
	for _, s := range sets { // oldest first
		for _, p := range s.Parts {
			if p.Rec == nil || len(p.Rec.Rounds) == 0 {
				continue
			}
			for _, q := range p.Items {
				ok := true
				for _, z := range q.Slots {
					x := p.Rec.Rounds[0].Res[strconv.Itoa(z)]
					ok = ok && x.Max > 0 && x.M >= x.Max
				}
				k := practiceItem(&kRow{book: p.Book, ex: p.Ex, n: q.N})
				tries[k] = append(tries[k], dueTry{p.Rec.Rounds[0].At, ok})
			}
		}
	}
	for _, x := range practiceTaken(kid) {
		taken[x] = true
	}
	o := []dueRow{}
	for _, sub := range []string{"ma", "fr"} {
		bs, mix := kidMathBooks(kid, false), mixMa
		if sub == "fr" {
			bs, mix = kidBooks(kid, false), mixFr
		}
		rows, _, _ := knowRows(kid, bs, kFilter{})
		for i := range rows {
			_, wrong, _, _, slots := rows[i].of(mix, nil)
			k := practiceItem(&rows[i])
			if !wrong || !rows[i].closed || (sub == "fr" && !keyOpen(kid, rows[i].book, rows[i].ex, rows[i].closed)) || len(slots) == 0 || taken[k] {
				continue
			}
			l := tries[k]
			sort.SliceStable(l, func(a, b int) bool { return l[a].at < l[b].at })
			if d, ok := dueDay(rows[i].at, l); ok && d <= today {
				o = append(o, dueRow{rows[i], d, sub})
			}
		}
	}
	sort.SliceStable(o, func(i, j int) bool { return o[i].day < o[j].day || (o[i].day == o[j].day && o[i].at < o[j].at) })
	return o
}

type dueState struct {
	open map[string]*ReSet // ma, fr: a review that is not finished
	left map[string]int    // questions of it that are still to do
	rows map[string][]kRow // what a new one would hold
	done int               // questions of the reviews of today that are finished
}

// dueNow: a review that was not finished comes first; its questions count for today, so there are never more than dueMax waiting.
func dueNow(kid string) dueState {
	today, sets, room, had := dayOf(isoNow()), retrySets(kid), dueMax, map[string]bool{}
	d := dueState{map[string]*ReSet{}, map[string]int{}, map[string][]kRow{}, 0}
	for _, s := range sets {
		if s.Due == "" || s.Off != "" {
			continue
		}
		sub, all, left := "fr", 0, 0
		if s.Tag == mixMa {
			sub = "ma"
		}
		for _, p := range s.Parts {
			w := p.work()
			if w == nil || !kHas(kid, p.Book) {
				continue // gone from the book, or closed for this child
			}
			all += len(p.Items)
			if p.Rec.State != "closed" {
				left += len(p.Items)
			}
		}
		if left > 0 {
			d.open[sub], d.left[sub] = s, left
			room -= left
		}
		if s.Due == today {
			had[sub] = true // one a day for each subject
			d.done += all - left
			room -= all - left
		}
	}
	wait := map[string][]kRow{}
	for _, r := range dueRows(kid, today, sets) {
		if d.open[r.sub] == nil && !had[r.sub] {
			wait[r.sub] = append(wait[r.sub], r.kRow)
		}
	}
	for ; room > 0 && len(wait["ma"])+len(wait["fr"]) > 0; room-- { // in turn, so a long list of one subject does not keep the other one out
		s := "ma"
		if len(wait[s]) == 0 || (len(wait["fr"]) > 0 && len(d.rows["fr"]) < len(d.rows["ma"])) {
			s = "fr"
		}
		d.rows[s], wait[s] = append(d.rows[s], wait[s][0]), wait[s][1:]
	}
	return d
}

// reviewHome: what the home page shows.
func reviewHome(kid string) M {
	d, l := dueNow(kid), A{}
	for _, sub := range []string{"ma", "fr"} {
		if s := d.open[sub]; s != nil {
			l = append(l, M{"s": sub, "n": d.left[sub], "set": s.ID})
		} else if n := len(d.rows[sub]); n > 0 {
			l = append(l, M{"s": sub, "n": n})
		}
	}
	return M{"list": l, "done": d.done}
}

func reviewOpen(c *Ctx) {
	sub := jsStrOr(c.body()["s"], "")
	mix := map[string]string{"ma": mixMa, "fr": mixFr}[sub]
	if mix == "" {
		errMsg(c, 400, "bad subject")
		return
	}
	d := dueNow(c.me.ID)
	if s := d.open[sub]; s != nil {
		send(c, 200, M{"id": s.ID, "old": true}, nil)
		return
	}
	if len(d.rows[sub]) == 0 {
		errMsg(c, 400, "Nothing to practise here.")
		return
	}
	s := retryMake(c.me.ID, mix, d.rows[sub], dayOf(isoNow()))
	send(c, 200, M{"id": s.ID}, nil)
}

/* ---------- stars and points ---------- */

func starsFor(pct int) int {
	switch gradeOf(pct) {
	case "fair":
		return 1
	case "good":
		return 2
	case "secure":
		return 3
	}
	return 0
}

// coursesOf: stars: subject -> book -> lesson (maths: the set) -> 1..3, only for lessons whose exercises are all finished and marked; without a star nothing
// is said. bs: subject -> book -> {done, of} lessons with exercises, and the last day it was used. Only the books this child may open.
func coursesOf(kid string) (stars, bs M) {
	rows := statRows(kid).rows
	haveByBook := map[string]map[string]bool{}
	stars, bs = M{"ma": M{}, "fr": M{}}, M{"ma": M{}, "fr": M{}}
	for _, cs := range statCourses(kid) {
		if (cs.S == "ma" && !mathMay(findKid(kid), cs.ID)) || (cs.S != "ma" && !kidHasBook(kid, cs.ID)) {
			continue
		}
		by, m, done, of, last := courseRows(rows, &cs), M{}, 0, 0, ""
		for _, u := range cs.Units {
			for _, l := range u.Lessons {
				if len(l.Ex) == 0 {
					continue
				}
				of++
				g := gather(rows, by, l.Ex)
				if len(g) > 0 {
					last = max(last, g[len(g)-1].At)
				}
				if !lessonFinished(kid, &cs, &l, haveByBook) {
					continue
				}
				done++
				if x := accOf(g); len(g) > 0 && x.Wait == 0 && x.N > 0 && starsFor(x.Pct) > 0 {
					m[l.ID] = starsFor(x.Pct)
				}
			}
		}
		asM(stars[cs.S])[cs.ID] = m
		x := M{"done": done, "of": of}
		if last != "" {
			x["last"] = last
		}
		asM(bs[cs.S])[cs.ID] = x
	}
	return stars, bs
}

func lessonFinished(kid string, cs *sCourse, l *sLesson, haveByBook map[string]map[string]bool) bool {
	if cs.S == "ma" {
		return l.Done // every question is handed in
	}
	have, ok := haveByBook[cs.Owner]
	if !ok {
		have = exPresent(kid, cs.Owner)
		haveByBook[cs.Owner] = have
	}
	for _, x := range l.Ex {
		if !have[x] || !knowLoad(filepath.Join(exDir(kid, cs.Owner), x+".json")).everClosed() {
			return false
		}
	}
	return true
}

// gradesOf: the points with enough questions, the weakest first; the numbers stay with the parent.
func gradesOf(kid string) A {
	rows, o := statRows(kid).rows, A{}
	for _, sub := range []string{"ma", "fr"} {
		for _, p := range pointsOut(pick(rows, func(r *sRow) bool { return r.S == sub }), sub) {
			if p["ranked"] == true {
				o = append(o, M{"s": sub, "tag": p["tag"], "n": p["no"], "en": p["en"], "fr": p["fr"], "grade": p["grade"]})
			}
		}
	}
	return o
}

// learnPages: a point without a video or a page of its own (the grammar books): the lessons in which its questions went wrong, at most three.
func learnPages(kid, tag string, rows []kRow) A {
	o, seen := A{}, map[string]bool{}
	for _, cs := range statCourses(kid) {
		if cs.S != "fr" || !kidHasBook(kid, cs.ID) {
			continue
		}
		at := map[string]*sLesson{}
		for u := range cs.Units {
			for l := range cs.Units[u].Lessons {
				x := &cs.Units[u].Lessons[l]
				for _, e := range x.Ex {
					if at[e] == nil {
						at[e] = x
					}
				}
			}
		}
		for i := range rows {
			has, wrong, _, _, _ := rows[i].of(tag, nil)
			if l := at[rows[i].ex]; has && wrong && rows[i].book == cs.Owner && l != nil && !seen[cs.ID+"|"+l.ID] && len(o) < 3 {
				seen[cs.ID+"|"+l.ID] = true
				o = append(o, M{"k": "les", "book": cs.ID, "m": l.ID, "t": 0, "title": l.T})
			}
		}
	}
	return o
}

// learnFor: the first lesson that teaches a point; nil when there is none.
func learnFor(kid, tag string, math bool, bs []string, rows []kRow, tags map[string]M) any {
	l := A{}
	if math {
		l = mathLearn(bs, tag, rows, tags)
	} else {
		l = learnOf(kid, tag, false, tags)
		if len(l) == 0 {
			l = learnPages(kid, tag, rows)
		}
	}
	if len(l) == 0 {
		return nil
	}
	return l[0]
}
