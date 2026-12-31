// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* The list of the marking page: GET /api/stats/marking?kid= (parent only). One line for each French exercise and each maths question of an attempt.
   mark = waits for the parent; wait = French writing, waits for the AI (D-060), it is in no number, and with a suggestion it is mark; look = French the child marked itself, not looked at yet;
   done = marked or looked at by the parent; cause = an AI found where a wrong maths answer went wrong, the parent confirms it;
   ask = the machine marked it wrong and there is written work: a parent may have an AI look for the cause. cause and ask are in no number.
   ai: what an AI has to do with this answer (sugState; French: openQueue). Read from the records every time, nothing is stored. */

import (
	"log"
	"sort"
	"strings"
)

type qItem struct {
	ID    string   `json:"id"`
	S     string   `json:"s"`
	Book  string   `json:"book"`
	Ex    string   `json:"ex"`
	Set   string   `json:"set,omitempty"`
	Att   string   `json:"att,omitempty"`
	State string   `json:"state"`
	Res   string   `json:"res"`
	At    string   `json:"at"`
	Day   string   `json:"day"`
	No    string   `json:"no,omitempty"`
	Page  string   `json:"page,omitempty"`
	N     int      `json:"n"`     // answers in it
	Check int      `json:"check"` // mark: 1 = the first marking, 2 = the correction
	Left  int      `json:"left"`  // look: not marked by the child
	AI    *qAI     `json:"ai,omitempty"`
	Essay *qEssay  `json:"essay,omitempty"`
	Open  []string `json:"open,omitempty"` // French, mark and look: the open answers an AI can be asked about (exopen.go)
	pts   float64  // of the answers that have a mark
	of    int
}

// qEssay: French writing (essay.go). st: none, queued, sug, done, fail; total: of 25, of the mark or the suggestion; nil: no score.
type qEssay struct {
	St    string `json:"st"`
	Delf  bool   `json:"delf"`
	Total any    `json:"total"`
}

// qAI: queued = waits for the AI, sug = a suggestion waits for the parent, fail = given up after three tries.
type qAI struct {
	St   string `json:"st"`
	At   string `json:"at,omitempty"`   // of the suggestion
	Src  string `json:"src,omitempty"`  // claude, gemini, "" = imported by hand
	Mark string `json:"mark,omitempty"` // c, p, w; "" = it could not tell, or only the cause
	Conf string `json:"conf,omitempty"`
	Why  string `json:"why,omitempty"` // fail
	task string
}

// aiName: who made a suggestion, for the page.
func aiName(src any) string {
	switch src {
	case "claude-code":
		return "claude"
	case "gemini":
		return "gemini"
	}
	return ""
}

// sugState: what the page is told about the suggestions of a child, by the id of the line. One for an answer that was marked otherwise since is left out.
func sugState(kid string) map[string]*qAI {
	o := map[string]*qAI{}
	for _, bk := range mathKnowBooks() {
		id := strings.TrimPrefix(bk, mathPre)
		var s, st M
		ok := true
		func() {
			defer func() {
				if e := recover(); e != nil {
					if _, d := e.(damaged); !d {
						panic(e)
					}
					log.Println("sugState, book left out:", id, e)
					ok = false
				}
			}()
			s = sugLoad(kid, id)
			if len(s) > 0 {
				st = load(kid, id)
			}
		}()
		if !ok || len(s) == 0 {
			continue
		}
		for q, v := range s {
			e := asM(v)
			a, task := markableAt(id, q, st, e["a"])
			if a == nil || task == "" || !sugFor(e, a, q) || !jsEq(e["task"], task) {
				continue
			}
			x, g := &qAI{task: task}, asM(e["sug"])
			switch {
			case truthy(e["auto"]):
				x.St = "queued"
			case g != nil:
				x.St, x.At, x.Src, x.Conf = "sug", jsStrOr(g["at"], ""), aiName(g["src"]), jsStrOr(g["conf"], "")
				if m := jsStrOr(g["verdict"], ""); m != "unclear" {
					x.Mark = m
				}
			case jsNumOr0(e["tries"]) >= runTries:
				x.St, x.Why = "fail", jsStrOr(e["fail"], "")
			default:
				continue
			}
			o[strings.Join([]string{"ma", id, q, jsStr(e["a"])}, "|")] = x
		}
	}
	return o
}

const queueDone = 60 // the newest ones are enough

func markingQueue(kid string, set *statSet) []*qItem {
	by, seen := map[string]*qItem{}, map[string]bool{}
	for _, v := range strList(readM(planFile(kid))["seen"]) {
		seen[v] = true
	}
	rank, ais := map[string]int{"done": 1, "look": 2, "wait": 3, "ask": 4, "cause": 5, "mark": 6}, sugState(kid)
	asks := map[string]bool{}
	func() {
		defer func() {
			if e := recover(); e != nil {
				if _, d := e.(damaged); !d {
					panic(e)
				}
				log.Println("markingQueue runPick, child left out:", kid, e)
			}
		}()
		for _, q := range runPick(kid) {
			if q.task == "analyse" {
				asks[strings.Join([]string{"ma", q.book, q.qid, q.att}, "|")] = true
			}
		}
	}()
	add := func(s, book, ex, att string) *qItem {
		id := strings.Join([]string{s, book, ex, att}, "|")
		if by[id] == nil {
			by[id] = &qItem{ID: id, S: s, Book: book, Ex: ex, Att: att}
		}
		return by[id]
	}
	cause := func(book, ex, att string) bool {
		x := ais[strings.Join([]string{"ma", book, ex, att}, "|")]
		return x != nil && x.task == "analyse" && x.St == "sug"
	}
	ask := func(book, ex, att string) bool {
		id := strings.Join([]string{"ma", book, ex, att}, "|")
		x := ais[id]
		return asks[id] || (x != nil && x.task == "analyse" && x.St != "sug")
	}
	for i := range set.rows { // by time
		r := &set.rows[i]
		state, res := "", r.Res
		switch {
		case r.Res == "wait":
			state = "mark"
		case r.S == "ma" && r.Check == 1 && r.Kind != "retry" && cause(r.Book, r.Ex, r.att):
			state = "cause"
		case r.Res == "self":
			if state = "look"; seen[r.Book+"|"+r.Ex] {
				state = "done"
			}
		case r.By == "parent" || r.By == "ai" || (r.S == "fr" && seen[r.Book+"|"+r.Ex] && r.Kind != "retry"):
			state = "done"
		case r.S == "ma" && r.Check == 1 && r.Kind != "retry" && ask(r.Book, r.Ex, r.att):
			state = "ask"
		default:
			continue
		}
		x := add(r.S, r.Book, r.Ex, r.att)
		if rank[state] < rank[x.State] {
			continue
		}
		if state != x.State || r.S == "ma" || r.Check != x.Check { // the newest check counts
			x.State, x.N, x.Left, x.pts, x.of = state, 0, 0, 0, 0
		}
		x.Set, x.At, x.Check = r.Set, r.At, r.Check
		x.N++
		switch {
		case res == "wait":
		case res == "self" && !r.Marked:
			x.Left++
		case res == "self":
			x.pts, x.of = x.pts+r.Pt, x.of+1
		default:
			x.pts, x.of = x.pts+r.pts(), x.of+1
		}
	}
	for _, bk := range mathKnowBooks() { // corrections after the second check have no rows: they are not in the statistics
		id := strings.TrimPrefix(bk, mathPre)
		var atts A
		func() {
			defer func() {
				if e := recover(); e != nil {
					if _, d := e.(damaged); !d {
						panic(e)
					}
					log.Println("markingQueue attempts, book left out:", id, e)
				}
			}()
			atts = asA(load(kid, id)["attempts"])
		}()
		for _, av := range atts {
			a := asM(av)
			for qid := range asM(a["more"]) {
				if n := triesOf(a, qid); !truthy(a["deleted"]) && waitingQ(a, qid) {
					e, _ := tryOf(a, qid, n-1)
					x := add("ma", id, qid, jsStr(a["id"]))
					*x = qItem{ID: x.ID, S: "ma", Book: id, Ex: qid, Set: jsStr(a["set"]), Att: x.Att, State: "mark", At: jsStrOr(e["at"], ""), N: 1, Check: n}
				}
			}
		}
	}
	for _, book := range kidBooks(kid, true) { // writing has no answers to compare, so it has no rows
		kb := knowBook(book)
		if kb == nil {
			continue
		}
		for _, n := range listF(exDir(kid, book)) {
			id, ok := strings.CutSuffix(n, ".json")
			if !ok || kb.ex[id] == nil || !jsEq(kb.ex[id].x["type"], "writing") {
				continue
			}
			if r := knowLoad(exFile(kid, book, id)); r != nil && r.State == "closed" && strings.TrimSpace(r.Draft["x"]) != "" {
				var e M
				ok := true
				func() {
					defer func() {
						if err := recover(); err != nil {
							if _, d := err.(damaged); !d {
								panic(err)
							}
							log.Println("markingQueue essay, item left out:", book, id, err)
							ok = false
						}
					}()
					e = essayNow(kid, book, id, r.Draft["x"])
				}()
				if !ok {
					continue
				}
				x := add("fr", book, id, "")
				x.State, x.At, x.N, x.Check = "wait", r.UpdatedAt, 1, 1
				x.Essay = &qEssay{St: essayState(e), Delf: essayDelf(id, kb.ex[id].x)}
				if m := asM(e["mark"]); m != nil {
					x.State, x.Essay.Total = "done", m["total"]
				} else if e["sug"] != nil {
					x.State, x.Essay.Total = "mark", asM(e["sug"])["total"]
				}
			}
		}
	}
	l := make([]*qItem, 0, len(by))
	for _, x := range by {
		if x.of > 0 && x.Left == 0 {
			switch x.pts {
			case float64(x.of):
				x.Res = "c"
			case 0:
				x.Res = "w"
			default:
				x.Res = "p"
			}
		}
		x.Day = dayOf(x.At)
		if g := ais[x.ID]; g != nil && ((x.State == "mark" && g.task == "mark") || x.State == "cause" || x.State == "ask") {
			x.AI = g
		}
		if kb := knowBook(x.Book); x.S == "fr" && kb != nil && kb.ex[x.Ex] != nil {
			x.No, x.Page = jsStrOr(kb.ex[x.Ex].x["n"], ""), exPage(x.Ex)
			if x.Essay == nil && (x.State == "mark" || x.State == "look") {
				func() {
					defer func() {
						if err := recover(); err != nil {
							if _, d := err.(damaged); !d {
								panic(err)
							}
							log.Println("markingQueue openQueue, item left out:", x.Book, x.Ex, err)
						}
					}()
					x.Open, x.AI = openQueue(kid, x.Book, x.Ex)
				}()
			}
		}
		l = append(l, x)
	}
	sort.Slice(l, func(i, j int) bool {
		if a, b := rank[l[i].State], rank[l[j].State]; a != b {
			return a > b
		}
		if l[i].At != l[j].At {
			return l[i].At > l[j].At
		}
		return l[i].ID < l[j].ID
	})
	done := 0
	for i, x := range l {
		if x.State == "done" {
			if done++; done > queueDone {
				return l[:i]
			}
		}
	}
	return l
}
