// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

/* Sets of French exercises (phase 2, step 11; D-041, D-052): all exercises of a set are checked together, and corrected together.
   A set = the exercises of one lesson (one homework PDF), or of one page of a textbook or workbook. An exercise that waits for another one of its
   page ("after") is a set of its own. Writing, speaking and tasks with nothing to compare are in no set: they are finished one by one.
   Model answers and videos wait for the whole set. What was finished one by one before (records without "set") stays as it was. */

type exSet struct {
	ID  string
	IDs []string // in the order of the course
}

type exSetCache struct {
	mod  time.Time
	size int64
	keys *exCache
	list []*exSet
	of   map[string]*exSet // exercise -> its set
}

var (
	exSetsOf  = map[string]*exSetCache{}
	reExSheet = regexp.MustCompile(`^(.+-(?:livre|cahier)-p\d+)-`)
	reExSet   = regexp.MustCompile(`^/api/ex/set/([A-Za-z0-9_-]{1,64})/([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*)$`)
)

// exSets: the sets of a book; empty when it is no course.
func exSets(book string) *exSetCache {
	tests := exTests(book)
	if tests == nil {
		return &exSetCache{}
	}
	f := filepath.Join(PUB, "books", book, "course.json")
	st, err := os.Stat(f)
	if err != nil {
		return &exSetCache{}
	}
	if c := exSetsOf[book]; c != nil && c.mod.Equal(st.ModTime()) && c.size == st.Size() && c.keys == exBooks[book] {
		return c
	}
	c := &exSetCache{st.ModTime(), st.Size(), exBooks[book], nil, map[string]*exSet{}}
	by := map[string]*exSet{}
	for _, s := range asA(asM(jsonCached(f))["sections"]) {
		for _, l := range asA(asM(s)["les"]) {
			les := jsStrOr(asM(l)["id"], "")
			sheet := func(id string) string {
				if m := reExSheet.FindStringSubmatch(id); m != nil {
					return m[1]
				}
				return les
			}
			for _, x := range asA(asM(l)["ex"]) {
				e := asA(x)
				if len(e) == 0 {
					continue
				}
				id := jsStrOr(e[0], "")
				t := exFind(tests, id)
				if t == nil || c.of[id] != nil || (!hasAuto(t.Key[id]) && len(t.Spec[id].selfMax()) == 0) {
					continue
				}
				g := sheet(id)
				if a := t.Spec[id].After; a != "" && sheet(a) == g {
					g = id
				}
				if by[g] == nil {
					by[g] = &exSet{ID: g}
					c.list = append(c.list, by[g])
				}
				by[g].IDs = append(by[g].IDs, id)
				c.of[id] = by[g]
			}
		}
	}
	exSetsOf[book] = c
	return c
}

// exSetsOn: whole sets (the default), or one by one as before when a parent chose so.
func exSetsOn(kid string) bool {
	return jsStrOr(asM(recAny(exSettingsFile(kid)))["sets"], "") != "off"
}

// exSetOf: the set of an exercise, nil when it has none or sets are switched off for this child.
func exSetOf(kid, book, id string) *exSet {
	if s := exSets(book).of[id]; s != nil && exSetsOn(kid) {
		return s
	}
	return nil
}

func (s *exSet) finished(kid, book string) bool {
	for _, id := range s.IDs {
		if !exLoad(kid, book, id).everClosed() {
			return false
		}
	}
	return true
}

// exSetsOpen: corrections and videos that belong to exercises of a set wait until the whole set is finished. What was open before, because an exercise was
// finished one by one, stays open.
func exSetsOpen(kid, book string, need []string) bool {
	open := true
	for _, e := range need {
		s := exSets(book).of[e]
		if s == nil {
			continue
		}
		if r := exLoad(kid, book, e); r.everClosed() && r.Set == "" {
			return true
		}
		open = open && s.finished(kid, book)
	}
	return open || !exSetsOn(kid)
}

// single: may the child check this exercise alone? Yes when it was finished once, when the set is finished, or when it is the whole set.
func (s *exSet) single(kid, book string, r *ExRec) bool {
	return len(s.IDs) == 1 || r.everClosed() || s.finished(kid, book)
}

// exMissing: how many answers are still missing before the set can be checked; when correcting: how many wrong answers are not changed yet.
func exMissing(r *ExRec, key [][]string, spec *ExSpec) int {
	draft := map[string]string{}
	if r != nil {
		if r.Dk {
			return 0
		}
		draft = r.Draft
	}
	n, some := 0, false
	need := func(k string) {
		if strings.TrimSpace(draft[k]) == "" {
			n++
		} else {
			some = true
		}
	}
	if r != nil && len(r.Rounds) > 0 {
		last := r.Rounds[len(r.Rounds)-1]
		for k, x := range last.Res {
			d, has := draft[k]
			if x.M < x.Max && (!has || (strings.TrimSpace(d) == "" && !spec.BlankOk) || exAns(d, spec.BlankOk) == exAns(last.Answers[k], spec.BlankOk)) {
				n++
			}
		}
		return n
	}
	for i, k := range key {
		if k != nil {
			need(strconv.Itoa(i + 1))
		}
	}
	if spec.BlankOk && some { // an empty box means "no ending"
		n = 0
	}
	for _, it := range spec.Items {
		if it.Mark == "self" {
			for _, j := range it.Slots {
				need(strconv.Itoa(j))
			}
		}
		if it.Justify {
			need("j" + it.N)
		}
	}
	switch spec.Whole {
	case "self":
		need("x")
	case "table":
		for i := 0; i < spec.Rows; i++ {
			row := false
			for k, v := range draft {
				row = row || (strings.HasPrefix(k, "t"+strconv.Itoa(i)+".") && strings.TrimSpace(v) != "")
			}
			if !row {
				n++
			}
		}
	}
	return n
}

/* ---------- the check ---------- */

// exSetRec: data/kids/<kid>/ex/_sets/<book>/<set>.json. Op is written before the first record and taken away after the last one,
// so a power cut in between is seen and the rest is done with the next tap.
type exSetRec struct {
	SchemaVersion int      `json:"schemaVersion"`
	Checks        []string `json:"checks"` // when it was checked or handed in
	Op            *exSetOp `json:"op,omitempty"`
}
type exSetOp struct {
	At     string         `json:"at"`
	IDs    []string       `json:"ids"`
	Rounds map[string]int `json:"rounds"` // checks before: an exercise with more is done already
	Sec    map[string]int `json:"sec,omitempty"`
	Wait   bool           `json:"wait,omitempty"` // handed in: a parent marks
}

func exSetDir(kid, book string) string { return filepath.Join(kidDir(kid), "ex", "_sets", book) }

func exSetLoad(kid, book, id string) *exSetRec {
	o := &exSetRec{Checks: []string{}}
	f := filepath.Join(exSetDir(kid, book), id+".json")
	b, err := readF(f)
	if os.IsNotExist(err) {
		return o
	}
	if err != nil {
		panic(damaged{f, err.Error()})
	}
	if err := json.Unmarshal(b, o); err != nil {
		panic(damaged{f, err.Error()})
	}
	return o
}
func exSetSave(kid, book, id string, s *exSetRec) {
	s.SchemaVersion = recSchema
	writeJ(filepath.Join(exSetDir(kid, book), id+".json"), s)
}

// exSetsHalf: sets whose check was cut off.
func exSetsHalf(kid, book string) []string {
	o := []string{}
	for _, n := range listF(exSetDir(kid, book)) {
		if id, ok := strings.CutSuffix(n, ".json"); ok && exSetLoad(kid, book, id).Op != nil {
			o = append(o, id)
		}
	}
	return o
}

// exSetAPI: POST /api/ex/set/<book>/<set> {v: {exercise: version}, sec: {exercise: seconds}}. It marks what the server has stored.
func exSetAPI(c *Ctx, kid, book, id string) {
	if c.parent {
		errMsg(c, 403, "only the child can write answers")
		return
	}
	if c.method != "POST" {
		errMsg(c, 405, "method not allowed")
		return
	}
	var s *exSet
	if kidHasBook(kid, book) && exSetsOn(kid) {
		for _, x := range exSets(book).list {
			if x.ID == id {
				s = x
			}
		}
	}
	if s == nil {
		errMsg(c, 404, "no such set")
		return
	}
	tests := exTests(book)
	views := func() M {
		o := M{}
		for _, e := range s.IDs {
			o[e] = exView(kid, tests, exFind(tests, e), e, book, exLoad(kid, book, e), false, false)
		}
		return o
	}
	st := exSetLoad(kid, book, id)
	if st.Op != nil {
		st.finish(kid, book, id)
		send(c, 200, M{"ex": views()}, nil)
		return
	}
	b := c.body()
	seen, sec := asM(b["v"]), asM(b["sec"])
	op, todo := &exSetOp{At: isoNow(), Rounds: map[string]int{}, Sec: map[string]int{}, Wait: exChecker(kid) == "parent"}, []string{}
	old := false
	for _, e := range s.IDs {
		r := exLoad(kid, book, e)
		if r.everClosed() {
			continue
		}
		v := 0
		if r != nil {
			v = r.V
		}
		if int(jsNumOr0(seen[e])) != v {
			old = true
		}
		if r != nil && r.Ready { // a parent has it
			continue
		}
		t := exFind(tests, e)
		if a := t.Spec[e].After; r == nil || exMissing(r, t.Key[e], t.Spec[e]) > 0 || (a != "" && !exLoad(kid, book, a).everClosed()) {
			todo = append(todo, e)
			continue
		}
		op.IDs, op.Rounds[e] = append(op.IDs, e), len(r.Rounds)
		if n := secOf(sec[e]); n > 0 {
			op.Sec[e] = n
		}
	}
	switch {
	case old:
		send(c, 409, M{"error": "changed on another device", "ex": views()}, nil)
	case len(todo) > 0:
		send(c, 400, M{"error": "Finish these exercises first.", "todo": todo}, nil)
	case len(op.IDs) == 0:
		send(c, 409, M{"error": "nothing to check", "ex": views()}, nil)
	default:
		st.Op = op
		exSetSave(kid, book, id, st)
		st.finish(kid, book, id)
		send(c, 200, M{"ex": views()}, nil)
	}
}

// finish does what Op says; an exercise that was done before a power cut is left alone.
func (st *exSetRec) finish(kid, book, id string) {
	tests := exTests(book)
	for _, e := range st.Op.IDs {
		r, t := exLoad(kid, book, e), exFind(tests, e)
		if r == nil || t == nil || r.State == "closed" || r.Ready || len(r.Rounds) != st.Op.Rounds[e] {
			continue
		}
		spec, key := t.Spec[e], t.Key[e]
		r.Sec, r.Set = min(secMax, r.Sec+st.Op.Sec[e]), id
		switch {
		case st.Op.Wait:
			r.Ready = true
		case hasAuto(key):
			ans, _ := r.nextAnswers(key, spec)
			r.check(ans, nil, key, spec, func() []string { return exTagsOf(book, e) })
		default:
			r.close()
		}
		exSave(kid, r)
	}
	st.Checks = append(st.Checks, st.Op.At)
	st.Op = nil
	exSetSave(kid, book, id, st)
}
