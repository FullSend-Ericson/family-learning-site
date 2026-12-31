// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* The list of answers and all numbers made from it (docs/product-design.md 9, docs/plan-1b.md). One row = one question at one check: French counts
   by item (one wrong gap makes the item wrong), maths by question. The list is made from the records, kept in memory and made again when a record
   changes. Nothing here writes a file, and nothing changes a mark.
   Accuracy counts the first check only; what waits for a parent and what the child marked itself is counted apart. English is not in it (D-057). */

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the container has no time zones of its own
)

type sRow struct {
	S      string // fr | ma
	Book   string // the book that owns the question (maths without "math:")
	Ex     string // French: the exercise; maths: the question
	N      string // French: the item in it
	Set    string // maths: the set
	At     string
	Tags   []string // points; a confirmed analysis of the steps moves a mistake to its own point
	More   []string // maths: secondary points
	bad    []string // the points the mistake counts for
	Kind   string   // first | fix (correction) | retry (practice set, or the whole exercise or set done again)
	Check  int      // 1, 2: which check of this kind of work
	Res    string   // c right | p partly | w wrong | n not answered | wait (a parent marks) | self
	Pt     float64  // self: the child's own mark, 0..1, when Marked
	Marked bool
	By     string // auto | parent | ai (a suggestion a parent confirmed) | self
	Sec    int    // seconds: French of the whole exercise, maths of the question; 0 = not known
	Cause  string // maths, from the analysis: knowledge | slip | misread
	Fixed  bool   // first check: the mistake was made good since
	att    string // maths: the attempt
}

type statSet struct {
	sig     string
	rows    []sRow // by time
	damaged int    // records that could not be read
}

var (
	statCache = map[string]*statSet{}
	homeZone  = func() *time.Location {
		z, err := time.LoadLocation(env("HOME_TZ", "Local"))
		if err != nil {
			panic(err)
		}
		return z
	}()
)

// dayOf: the date on the family's clock.
func dayOf(at string) string {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return ""
	}
	return t.In(homeZone).Format("2006-01-02")
}

// counts: does the row belong to the accuracy?
func (r *sRow) counts() bool {
	return r.Kind == "first" && (r.Res == "c" || r.Res == "p" || r.Res == "w" || r.Res == "n")
}

// miss: how much of a mistake the first check says about one point; ok = the question counts for this point.
func (r *sRow) miss(tag string) (m float64, ok bool) {
	if !r.counts() || !(contains(r.Tags, tag) || contains(r.More, tag)) {
		return 0, false
	}
	if !contains(r.bad, tag) {
		return 0, true
	}
	return 1 - r.pts(), true
}

func (r *sRow) pts() float64 { return map[string]float64{"c": 1, "p": .5}[r.Res] }

type acc struct {
	N     int     `json:"n"`     // questions with a first check
	Score float64 `json:"score"` // right 1, partly right 0.5
	Pct   int     `json:"pct"`   // -1 without a question
	Wait  int     `json:"wait"`
	Self  int     `json:"self"`
}

func accOf(rows []sRow) acc {
	a := acc{Pct: -1}
	for i := range rows {
		r := &rows[i]
		switch {
		case r.counts():
			a.N++
			a.Score += r.pts()
		case r.Res == "wait":
			a.Wait++
		case r.Res == "self" && r.Kind == "first":
			a.Self++
		}
	}
	if a.N > 0 {
		a.Pct = pctOf(a.Score, float64(a.N))
	}
	return a
}

// pctOf: the whole number that is shown; the grade is made from it, so 80% is never called "below 80".
func pctOf(score, n float64) int { return int(math.Round(100 * score / n)) }

/* ---------- from the records to the rows ---------- */

// statRows: the rows of one child, from memory while no record and no book has changed.
func statRows(kid string) *statSet {
	b := &statBuild{kid: kid}
	sig := b.signature()
	if s := statCache[kid]; s != nil && s.sig == sig {
		return s
	}
	b.done = map[string]bool{}
	sets := []*ReSet{}
	for _, n := range listF(retryDir(kid)) { // one damaged set does not hide the others
		if id, ok := strings.CutSuffix(n, ".json"); ok {
			b.try(func() {
				if s := retryLoad(kid, id); s != nil {
					sets = append(sets, s)
				}
			})
		}
	}
	b.done = mastered(sets)
	for _, book := range kidBooks(kid, true) {
		b.french(book)
	}
	for _, book := range mathKnowBooks() {
		b.try(func() { b.maths(strings.TrimPrefix(book, mathPre)) })
	}
	for _, s := range sets {
		b.practice(s)
	}
	sort.SliceStable(b.rows, func(i, j int) bool { return b.rows[i].At < b.rows[j].At })
	s := &statSet{sig, b.rows, b.damaged}
	statCache[kid] = s
	return s
}

type statBuild struct {
	kid     string
	rows    []sRow
	damaged int
	done    map[string]bool // mastered
}

func (b *statBuild) try(f func()) {
	defer func() {
		if e := recover(); e != nil {
			if _, ok := e.(damaged); !ok {
				panic(e)
			}
			b.damaged++
		}
	}()
	f()
}

// signature: name, time and size of every record the rows come from, and the books in memory.
func (b *statBuild) signature() string {
	var o strings.Builder
	add := func(f string) {
		if st, err := statF(f); err == nil {
			fmt.Fprint(&o, f, " ", st.ModTime().UnixNano(), " ", st.Size(), "\n")
		}
	}
	dirs := []string{retryDir(b.kid)}
	for _, book := range kidBooks(b.kid, true) {
		fmt.Fprintf(&o, "%s %p\n", book, knowBook(book))
		dirs = append(dirs, exDir(b.kid, book))
	}
	for _, d := range dirs {
		for _, n := range listF(d) {
			add(filepath.Join(d, n))
		}
	}
	for _, book := range mathKnowBooks() {
		id := strings.TrimPrefix(book, mathPre)
		fmt.Fprintf(&o, "%s %p\n", book, knowBook(book))
		add(stFile(b.kid, id))
		add(anaFile(b.kid, id))
	}
	return o.String()
}

// slotState: the gaps of one item at one check.
func (rd *ExRound) slotState(slots []int, ov map[string]float64, blankOk bool) (has, right bool, wrong []int, blank, parent bool) {
	blank = true
	for _, z := range slots {
		k := strconv.Itoa(z)
		x, ok := rd.Res[k]
		if !ok {
			continue
		}
		has = true
		if x.M < x.Max {
			wrong = append(wrong, z)
		}
		blank = blank && strings.TrimSpace(rd.Answers[k]) == ""
		parent = parent || x.Mach != nil || ov[k+"|"+exAns(rd.Answers[k], blankOk)] > 0
	}
	return has, has && len(wrong) == 0, wrong, blank, parent
}

func resOf(right, blank, parent bool) (res, by string) {
	res, by = "w", "auto"
	if right {
		res = "c"
	} else if blank {
		res = "n"
	}
	if parent {
		by = "parent"
	}
	return
}

func (b *statBuild) french(book string) {
	names, kb := listF(exDir(b.kid, book)), knowBook(book)
	if len(names) == 0 || kb == nil {
		return
	}
	ids := []string{}
	for _, n := range names {
		if id, ok := strings.CutSuffix(n, ".json"); ok && kb.ex[id] != nil {
			ids = append(ids, id)
		}
	}
	sort.SliceStable(ids, func(i, j int) bool { return kb.ex[ids[i]].order < kb.ex[ids[j]].order })
	tests := exTests(book)
	for _, id := range ids {
		r := knowLoad(exFile(b.kid, book, id))
		if r == nil {
			b.damaged++
			continue
		}
		if t := exFind(tests, id); t != nil { // nil: the exercise is not in the book any more
			b.exercise(book, id, kb.ex[id], t.Spec[id], r)
		}
	}
}

func (b *statBuild) exercise(book, id string, k *kEx, spec *ExSpec, r *ExRec) {
	add := func(n string, x sRow, slot func(i, z int) bool, slots []int) {
		x.S, x.Book, x.Ex, x.N = "fr", book, id, n
		for i, z := range slots {
			for _, t := range k.slotTags(n, i) {
				if !contains(x.Tags, t) {
					x.Tags = append(x.Tags, t)
				}
				if slot(i, z) && !contains(x.bad, t) {
					x.bad = append(x.bad, t)
				}
			}
		}
		if len(slots) == 0 {
			x.Tags = k.slotTags(strings.TrimPrefix(n, "j"), -1)
			if k.items[n] != nil {
				x.Tags = k.slotTags(n, -1)
			}
		}
		b.rows = append(b.rows, x)
	}
	selfs := []string{}
	for n := range spec.selfMax() {
		selfs = append(selfs, n)
	}
	sort.Strings(selfs)
	marked, selfDone := false, false
	runs := append(append([]ExRun{}, r.Runs...), ExRun{At: r.UpdatedAt, Closed: r.State == "closed", Rounds: r.Rounds, Self: r.Self, Ov: r.Ov, Sec: r.Sec})
	for ri, run := range runs {
		kind := func(j int) string {
			if marked {
				return "retry"
			} else if j > 0 {
				return "fix"
			}
			return "first"
		}
		last := ri == len(runs)-1
		for j := range run.Rounds {
			rd := &run.Rounds[j]
			for _, it := range spec.Items {
				has, right, wrong, blank, parent := rd.slotState(it.Slots, run.Ov, spec.BlankOk)
				if !has {
					continue
				}
				if j > 0 {
					if _, was, _, _, _ := run.Rounds[j-1].slotState(it.Slots, run.Ov, spec.BlankOk); was {
						continue // right before: nothing was corrected
					}
				}
				x := sRow{At: rd.At, Kind: kind(j), Check: j + 1, Sec: rd.Sec}
				x.Res, x.By = resOf(right, blank && !spec.BlankOk, parent)
				if x.Kind == "first" && !right {
					x.Fixed = b.madeGood(book, id, wrong)
				}
				add(it.N, x, func(_, z int) bool { return contains2(wrong, z) }, it.Slots)
			}
		}
		if last && r.Ready { // handed in, a parent marks: the whole exercise, or the correction
			n := len(run.Rounds)
			w := sRow{At: run.At, Kind: kind(n), Check: n + 1, Res: "wait", Sec: run.Sec}
			any := false
			for _, it := range spec.Items {
				if it.Mark == "self" || len(it.Slots) == 0 {
					continue
				}
				if n > 0 {
					if has, was, _, _, _ := run.Rounds[n-1].slotState(it.Slots, run.Ov, spec.BlankOk); was || !has {
						continue
					}
				}
				any = true
				add(it.N, w, func(int, int) bool { return false }, it.Slots)
			}
			for i := 0; !any && n == 0 && i < len(selfs); i++ {
				add(selfs[i], w, nil, nil)
			}
		}
		if run.Closed && len(selfs) > 0 {
			for _, n := range selfs {
				x := sRow{At: run.At, Kind: "first", Check: 1, Res: "self", By: "self", Sec: run.Sec}
				if selfDone {
					x.Kind = "retry"
				}
				x.Pt, x.Marked = run.Self[n], false
				_, x.Marked = run.Self[n]
				add(n, x, nil, nil)
			}
			selfDone = true
		}
		marked = marked || len(run.Rounds) > 0
	}
}

// madeGood: every wrong gap was right at the first check of the newest practice that has it.
func (b *statBuild) madeGood(book, ex string, wrong []int) bool {
	for _, z := range wrong {
		if !b.done[book+"|"+ex+"|"+strconv.Itoa(z)] {
			return false
		}
	}
	return len(wrong) > 0
}

func (b *statBuild) maths(id string) {
	kb := knowBook(mathPre + id)
	if kb == nil || !hasF(stFile(b.kid, id)) {
		return
	}
	st, an := load(b.kid, id), anaLoad(b.kid, id)
	for _, set := range allSets(bookMeta(id), st) {
		first, _ := mathFirst(st, set["id"])
		if set["ch"] == nil { // a set the parent put together from questions of the book: practice
			first = nil
		}
		l := []M{}
		for _, av := range asA(st["attempts"]) {
			if a := asM(av); a != nil && jsEq(a["set"], set["id"]) && !truthy(a["deleted"]) {
				l = append(l, a)
			}
		}
		sort.SliceStable(l, func(i, j int) bool { return jsStr(l[i]["createdAt"]) < jsStr(l[j]["createdAt"]) })
		for _, a := range l {
			for j, rv := range asA(a["rounds"]) {
				for _, qid := range strList(set["qids"]) {
					if e := asM(asM(asM(rv)["q"])[qid]); e != nil && !truthy(e["keep"]) && kb.ex[qid] != nil {
						x := mathRow(kb, a, an[qid], qid, j, sameAttempt(first, a))
						x.Book, x.Set, x.att = id, jsStr(set["id"]), jsStr(a["id"])
						if x.Kind == "first" && x.Res != "c" && x.counts() {
							if typed := x.Fixed; typed { // see mathRow
								x.Fixed = b.madeGood(mathPre+id, qid, slotsTo(len(kb.ex[qid].fids)))
							} else {
								for n := 1; n < triesOf(a, qid) && !x.Fixed; n++ { // any correction, also the third and later ones
									x.Fixed = effIs(a, qid, n, "c")
								}
							}
						}
						b.rows = append(b.rows, x)
					}
				}
			}
		}
	}
}

func slotsTo(n int) []int {
	o := make([]int, n)
	for i := range o {
		o[i] = i + 1
	}
	return o
}

// mathRow: question qid at check j. Fixed is set here when the mistake is in what was typed (a practice set can make it good), and decided in maths().
func mathRow(kb *kBook, a M, ana any, qid string, j int, first bool) sRow {
	rd := asM(asA(a["rounds"])[j])
	e, k, mark := asM(asM(rd["q"])[qid]), kb.ex[qid], jsStrOr(asM(a["marks"])[qid+"|"+strconv.Itoa(j)], "")
	x := sRow{S: "ma", Ex: qid, At: jsStrOr(e["at"], jsStrOr(rd["at"], "")), Kind: "retry", Check: j + 1, By: "auto", Sec: secOf(jsNumOr0(e["sec"]))}
	if first {
		x.Kind = [...]string{"first", "fix"}[min(j, 1)]
	}
	x.Res = jsStrOr(eff(a, qid, j), "")
	if mark != "" {
		x.By = "parent"
		if jsEq(asM(asM(a["notes"])[qid])["src"], "ai") {
			x.By = "ai"
		}
	} else if x.Res == "pending" {
		x.Res, x.By = "wait", ""
	} else if x.Res == "w" {
		blank := len(k.fids) > 0
		for _, f := range k.fids {
			blank = blank && jsTrim(jsStrOr(asM(asM(rd["ans"])[qid])[f], "")) == ""
		}
		if blank || truthy(e["blank"]) {
			x.Res = "n"
		}
	}
	fieldsRight := true
	for _, f := range k.fids {
		fieldsRight = fieldsRight && truthy(asM(e["res"])[f])
	}
	x.Fixed = len(k.fids) > 0 && !(k.write && fieldsRight)
	r, tags := kRow{k: k, att: jsStr(a["id"]), more: k.more}, k.tags
	wrong := x.Res != "c" && x.Res != "wait"
	if x.Kind == "first" {
		if tags = blame(kb, &r, ana, wrong); wrong {
			x.Cause = r.slip
			if r.conf {
				x.Cause = "knowledge"
			}
		}
	}
	for _, t := range tags {
		if r.more[t] {
			x.More = append(x.More, t)
		} else {
			x.Tags = append(x.Tags, t)
		}
	}
	if wrong {
		x.bad = tags
	} else {
		x.Fixed = false
	}
	return x
}

func (b *statBuild) practice(s *ReSet) {
	for _, p := range s.Parts {
		kb := knowBook(p.Book)
		if kb == nil || kb.ex[p.Ex] == nil || p.Rec == nil {
			continue
		}
		id, math := mathOf(p.Book)
		k, spec := kb.ex[p.Ex], ExSpec{}
		if t := exFind(kTests(p.Book), p.Ex); t != nil {
			spec = *t.Spec[p.Ex]
		}
		for j := range p.Rec.Rounds {
			rd := &p.Rec.Rounds[j]
			for _, q := range p.Items {
				has, right, _, blank, parent := rd.slotState(q.Slots, p.Rec.Ov, spec.BlankOk)
				if !has {
					continue
				}
				if j > 0 {
					if _, was, _, _, _ := p.Rec.Rounds[j-1].slotState(q.Slots, p.Rec.Ov, spec.BlankOk); was {
						continue
					}
				}
				x := sRow{S: "fr", Book: p.Book, Ex: p.Ex, N: q.N, At: rd.At, Kind: "retry", Check: j + 1, Sec: rd.Sec}
				x.Res, x.By = resOf(right, blank && !spec.BlankOk, parent)
				if math {
					x.S, x.Book, x.N = "ma", id, ""
					for _, t := range k.tags {
						if k.more[t] {
							x.More = append(x.More, t)
						} else {
							x.Tags = append(x.Tags, t)
						}
					}
				} else {
					x.Tags = k.slotTags(q.N, -1)
				}
				b.rows = append(b.rows, x)
			}
		}
	}
}

/* ---------- the rules (D-036 to D-040) ---------- */

const (
	colourMin = 3 // questions before a place on the map gets its colour
	rankMin   = knowMin
	weakUnder = 80 // percent: below it a lesson or point needs work
)

// gradeOf: the only grades of the site; pct is the number that is shown, -1 = no question yet.
func gradeOf(pct int) string {
	switch {
	case pct < 0:
		return ""
	case pct < weakUnder:
		return "weak"
	case pct < 90:
		return "fair"
	case pct < 95:
		return "good"
	}
	return "secure"
}

// isWeak: a point the child should practise again: below 80%, from the whole number that is shown (D-048).
func isWeak(wrong, n float64) bool { return n > 0 && pctOf(n-wrong, n) < weakUnder }

// pStat: one point, or a group of points (then a question counts once, however many of its points are in the group).
type pStat struct {
	N          int     `json:"n"`
	Wrong      float64 `json:"wrong"`
	Pct        int     `json:"pct"` // maths: with the weight of secondary points
	Grade      string  `json:"grade"`
	Ranked     bool    `json:"ranked"`     // enough questions for the ranking and for againWrong / againN as a percentage
	Colour     bool    `json:"colour"`     // enough for a colour
	AgainN     int     `json:"againN"`     // other questions first checked after the first mistake...
	AgainWrong float64 `json:"againWrong"` // ...and wrong again
	Better     *bool   `json:"better"`     // at least 3 of the last 4 right; null with fewer than 4
	Last       string  `json:"last"`
	wn, wwrong float64
	since      string
	tail       []bool
	seq        []string // right, partly or wrong, by time
}

func (p *pStat) add(at string, miss, w float64) {
	p.N++
	p.Wrong += miss
	p.wn += w
	p.wwrong += w * miss
	p.Last = max(p.Last, at)
	if p.since != "" && at > p.since { // questions of the same check are not "later"
		p.AgainN++
		p.AgainWrong += miss
	}
	if miss > 0 && p.since == "" {
		p.since = at
	}
	p.tail = append(p.tail, miss == 0)
	p.seq = append(p.seq, map[bool]string{true: "c", false: map[bool]string{true: "w", false: "p"}[miss == 1]}[miss == 0])
}

func (p *pStat) finish() {
	p.Pct = pctOf(p.wn-p.wwrong, p.wn)
	p.Grade, p.Ranked, p.Colour = gradeOf(p.Pct), p.wn >= rankMin, p.N >= colourMin
	if n := len(p.tail); n >= 4 {
		ok := 0
		for _, x := range p.tail[n-4:] {
			if x {
				ok++
			}
		}
		b := ok >= 3
		p.Better = &b
	}
}

// pointStats: every point with a first check. rows are in the order of time; w2 = weight of a secondary point (0: it does not count).
func pointStats(rows []sRow, tags map[string]M, w2 float64) map[string]*pStat {
	o := map[string]*pStat{}
	at := func(t string) *pStat {
		if o[t] == nil {
			o[t] = &pStat{}
		}
		return o[t]
	}
	for i := range rows {
		r := &rows[i]
		if !r.counts() {
			continue
		}
		up := map[string]float64{} // the groups above the points, with the biggest miss of one of them
		for j, t := range append(append([]string{}, r.Tags...), r.More...) {
			w := 1.0
			if j >= len(r.Tags) {
				w = w2
			}
			if w == 0 {
				continue
			}
			m, _ := r.miss(t)
			at(t).add(r.At, m, w)
			for a, n := jsStrOr(tags[t]["parent"], ""), 0; a != "" && n < 6; a, n = jsStrOr(tags[a]["parent"], ""), n+1 {
				up[a] = max(up[a], m)
			}
		}
		for a, m := range up {
			if !contains(r.Tags, a) && !contains(r.More, a) { // a chapter of maths is a point of the question already
				at(a).add(r.At, m, 1)
			}
		}
	}
	for _, p := range o {
		p.finish()
	}
	return o
}

// cell: a lesson, a section, a unit or a course.
type cell struct {
	acc
	Grade  string `json:"grade"`
	Colour bool   `json:"colour"`
	Made   bool   `json:"made"` // every mistake was made good; the accuracy stays as it is
}

func cellOf(rows []sRow) cell {
	c := cell{acc: accOf(rows)}
	c.Grade, c.Colour = gradeOf(c.Pct), c.N >= colourMin
	bad, made := 0, 0
	for i := range rows {
		if r := &rows[i]; r.counts() && r.Res != "c" {
			bad++
			if r.Fixed {
				made++
			}
		}
	}
	c.Made = bad > 0 && bad == made
	return c
}

/* ---------- courses, units, lessons (from the contents of the books) ---------- */

type sLesson struct {
	ID, T, Sub string
	Ex         []string // French: the exercises (one may be in several lessons); maths: the set itself
	Done       bool     // French: the child ticked the lesson; maths: every question of the set is handed in
}
type sUnit struct {
	ID, T   string
	Lessons []sLesson
}
type sCourse struct {
	S, ID, T string
	Owner    string // the book that owns the questions
	Units    []sUnit
}

func statCourses(kid string) []sCourse {
	o := []sCourse{}
	for _, b := range books() {
		if !b.Course || b.Format != "ex1" {
			continue
		}
		c := sCourse{S: "fr", ID: b.ID, T: b.Title, Owner: b.ID}
		if b.Uses != "" {
			c.Owner = b.Uses
		}
		done := M{}
		(&statBuild{}).try(func() { done = lessonsDone(kid, b.ID) })
		for i, sv := range asA(asM(jsonCached(filepath.Join(PUB, "books", b.ID, "course.json")))["sections"]) {
			s := asM(sv)
			u := sUnit{ID: strconv.Itoa(i), T: jsStrOr(s["t"], jsStrOr(s["g"], ""))}
			for _, lv := range asA(s["les"]) {
				l := asM(lv)
				x := sLesson{ID: jsStr(l["id"]), T: jsStrOr(l["t"], ""), Sub: jsStrOr(l["sub"], ""), Ex: []string{}}
				for _, e := range asA(l["ex"]) {
					x.Ex = append(x.Ex, jsStr(asA(e)[0]))
				}
				x.Done = truthy(done[x.ID])
				u.Lessons = append(u.Lessons, x)
			}
			c.Units = append(c.Units, u)
		}
		o = append(o, c)
	}
	for _, id := range mathBookIDs() {
		meta, st := bookMeta(id), M{}
		(&statBuild{}).try(func() { st = load(kid, id) })
		if k := findKid(kid); k != nil && !mathMay(k, id) && len(asA(st["attempts"])) == 0 && len(asM(st["problems"])) == 0 {
			continue // closed for this child and never used
		}
		c := sCourse{S: "ma", ID: id, T: jsStrOr(meta["title"], id), Owner: id}
		for _, cv := range asA(meta["chapters"]) {
			ch := asM(cv)
			u, name := sUnit{ID: jsStr(ch["n"]), T: jsStrOr(ch["title"], "")}, map[string]string{}
			for _, s := range asA(ch["sections"]) {
				name[jsStr(asM(s)["id"])] = jsStrOr(asM(s)["title"], "")
			}
			for _, sv := range asA(ch["sets"]) {
				s := asM(sv)
				if extraSet(s) {
					continue // not part of the chapter
				}
				x := sLesson{ID: jsStr(s["id"]), Ex: []string{jsStr(s["id"])}}
				if x.T = name[x.ID]; x.T == "" {
					x.T = jsStrOr(s["title"], "")
				}
				for _, av := range asA(st["attempts"]) {
					a := asM(av)
					x.Done = x.Done || (a != nil && jsEq(a["set"], s["id"]) && !truthy(a["deleted"]) && setHandedIn(a, strList(s["qids"])))
				}
				u.Lessons = append(u.Lessons, x)
			}
			c.Units = append(c.Units, u)
		}
		o = append(o, c)
	}
	return o
}
