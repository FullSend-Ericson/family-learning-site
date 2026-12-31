// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* A3 (docs/design/A3-record-versions.md): version fields of the records, a parent's decision on one slot,
   and the list of records marked with answers that were changed since.
   GET  /api/keychanges[?kid=&book=]         parent: records whose answer version (kv) is not the current one
   POST /api/keychanges/remark {kid, book, id[, qid]}   parent: mark one record again with the current answers (never by itself)
   exam-server keychanges [book]              the same list on the command line, read only (make keychanges) */

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
)

// recSchema: 2 = A3 (kv, tags, decisions of a parent), 3 = 1b (sec), 4 = phase 2 (comment of a parent on a French exercise), 5 = sets (dk, set). Files with less are read with defaults: no sec = the time is not known.
const recSchema = 5

const secMax = 4 * 3600 // of one check

// secOf: the seconds a page sends with a check. A value that makes no sense counts as not known; it never stops the check.
func secOf(v any) int {
	f, ok := v.(float64)
	if n, is := v.(json.Number); is {
		x, err := n.Float64()
		f, ok = x, err == nil
	}
	if !ok || !(f >= 1) || math.IsInf(f, 0) {
		return 0
	}
	return int(min(f, secMax))
}

type ExOvLog struct {
	At    string `json:"at"`
	Slot  string `json:"slot"`
	Ans   string `json:"ans"`
	Right bool   `json:"right"`
}
type ExRemark struct {
	At        string  `json:"at"`
	From      string  `json:"from"` // kv of the first marking before, "" = not known
	To        string  `json:"to"`
	FirstFrom float64 `json:"firstFrom"`
	FirstTo   float64 `json:"firstTo"`
}

type RecMeta struct {
	Schema  int
	Subject string
	KV      []string // course: one per round; maths: one per question and check, in order; "" = not known
}

// recMeta reads the version fields of a record with the defaults of an old one (schemaVersion 1, kv unknown,
// subject from the book). rec: *ExRec (course exercise or a part of a practice set) or M (a maths attempt).
func recMeta(book string, rec any) RecMeta {
	o := RecMeta{Schema: 1, Subject: "fr", KV: []string{}}
	if _, ok := mathOf(book); ok {
		o.Subject = "math"
	}
	switch r := rec.(type) {
	case *ExRec:
		if r == nil {
			return o
		}
		if r.SchemaVersion > 0 {
			o.Schema = r.SchemaVersion
		}
		if r.Subject != "" {
			o.Subject = r.Subject
		}
		for _, rd := range r.Rounds {
			o.KV = append(o.KV, rd.KV)
		}
	case M:
		if r["rounds"] == nil {
			o.Subject = "en"
			return o
		}
		o.Subject = jsStrOr(r["subject"], "math")
		if v := int(jsNumOr0(r["schemaVersion"])); v > 0 {
			o.Schema = v
		}
		for _, rd := range asA(r["rounds"]) {
			q := asM(asM(rd)["q"])
			ids := make([]string, 0, len(q))
			for id := range q {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				if e := asM(q[id]); !truthy(e["keep"]) {
					o.KV = append(o.KV, jsStrOr(e["kv"], ""))
				}
			}
		}
	}
	return o
}

// kvOf: the answer version, the first 8 hex digits of SHA-256 of the answer as JSON (object keys sorted, so their order does not matter).
func kvOf(v any) string {
	h := sha256.Sum256(toJSON(v))
	return hex.EncodeToString(h[:4])
}

func (rd *ExRound) machSum() (float64, bool) {
	m, ov := 0.0, false
	for _, x := range rd.Res {
		if x.Mach != nil {
			m, ov = m+x.Mach.M, true
		} else {
			m += x.M
		}
	}
	return m, ov
}

// override: a parent says the child's last answer in one slot is right (or takes that back). Only this slot changes,
// in every round with the same answer; the machine's verdict is kept in Mach, the time in OvAt and OvLog.
func (r *ExRec) override(slot string, right bool, key [][]string, spec *ExSpec, at string) {
	last := r.Rounds[len(r.Rounds)-1].Answers[slot]
	k := slot + "|" + exAns(last, spec.BlankOk)
	j, _ := strconv.Atoi(slot)
	si := spec.slots()
	mach := make([]*ExMach, len(r.Rounds))
	for i := range r.Rounds { // the machine verdicts, before the decision changes
		x, ok := r.Rounds[i].Res[slot]
		if !ok {
			continue
		}
		switch ans := r.Rounds[i].Answers[slot]; {
		case x.Mach != nil:
			mach[i] = x.Mach
		case r.Ov[slot+"|"+exAns(ans, spec.BlankOk)] > 0 && x.M >= r.Ov[slot+"|"+exAns(ans, spec.BlankOk)]*x.Max:
			// an old file: the old program gave the parent's mark and did not keep the machine's, so this one slot is marked again
			m, note := machineSlot(j, r.keyOfRound(i, key, spec), spec, si, ans)
			mach[i] = &ExMach{m * x.Max, note}
		default:
			mach[i] = &ExMach{x.M, x.Note}
		}
	}
	if r.OvAt == nil {
		r.OvAt = map[string]string{}
	}
	if right {
		r.Ov[k], r.OvAt[k] = 1, at
	} else {
		delete(r.Ov, k)
		delete(r.OvAt, k)
	}
	r.OvLog = append(r.OvLog, ExOvLog{at, slot, last, right})
	for i := range r.Rounds {
		if mach[i] != nil {
			r.Rounds[i].Res[slot] = r.withOv(slot, r.Rounds[i].Answers[slot], *mach[i], r.Rounds[i].Res[slot].Max, spec.BlankOk)
		}
	}
}

// remark: every round marked again with the current answers (a parent asked for it); parents' decisions still count.
func (r *ExRec) remark(key [][]string, spec *ExSpec, at string) {
	if len(r.Rounds) == 0 {
		return
	}
	sum := func() float64 {
		m := 0.0
		for _, x := range r.Rounds[0].Res {
			m += x.M
		}
		return math.Round(m*100) / 100
	}
	e := ExRemark{At: at, From: r.Rounds[0].KV, To: kvOf(key), FirstFrom: sum()}
	for i := range r.Rounds {
		r.markRound(i, key, spec)
		r.Rounds[i].KV = e.To
	}
	e.FirstTo = sum()
	r.Remarked = append(r.Remarked, e)
}

// roundsFor: a child does not get the answer versions and the time.
func roundsFor(l []ExRound, parent bool) []ExRound {
	if parent {
		return l
	}
	o := make([]ExRound, len(l))
	for i, rd := range l {
		rd.KV, rd.Sec = "", 0
		o[i] = rd
	}
	return o
}

// exTagsOf: the points of a course exercise (public in its book), nil when it has none.
func exTagsOf(book, id string) []string {
	if b := knowBook(book); b != nil {
		if k := b.ex[id]; k != nil && len(k.tags) > 0 {
			return append([]string{}, k.tags...)
		}
	}
	return nil
}

// kidAttempt: a copy of a maths attempt without the answer versions and the time, for a child (the attempt itself is not changed).
func kidAttempt(a M) M {
	o := M{}
	for k, v := range a {
		if k != "parts" {
			o[k] = v
		}
	}
	if a["more"] != nil {
		o["more"] = kidMore(a)
	}
	l := A{}
	for i, rv := range asA(a["rounds"]) {
		rd, nr, nq := asM(rv), M{}, M{}
		for k, v := range rd {
			nr[k] = v
		}
		for qid, ev := range asM(rd["q"]) {
			e, ne := asM(ev), M{}
			for k, v := range e {
				if k != "kv" && k != "sec" {
					ne[k] = v
				}
			}
			if p := asM(asM(asM(a["parts"])[qid+"|"+strconv.Itoa(i)])["right"]); len(p) > 0 { // a parent put these right
				res := M{}
				for f, v := range asM(e["res"]) {
					if res[f] = truthy(v) || p[f] != nil; v == nil && p[f] == nil {
						res[f] = nil // still not decided
					}
				}
				ne["res"] = res
			}
			nq[qid] = ne
		}
		if rd["q"] != nil {
			nr["q"] = nq
		}
		l = append(l, nr)
	}
	if a["rounds"] != nil {
		o["rounds"] = l
	}
	return o
}

// stampMath: a maths attempt that is written anyway gets the new fields.
func stampMath(a M) { a["schemaVersion"], a["subject"] = recSchema, "math" }

// markStamp: when a parent set (or took away) a maths mark; the machine's result stays in the rounds.
func markStamp(a M, k string, set bool) {
	at := asM(a["marksAt"])
	if at == nil {
		at = M{}
		a["marksAt"] = at
	}
	if set {
		at[k] = isoNow()
	} else {
		delete(at, k)
	}
}

/* ---------- which records were marked with other answers ---------- */

func mathBookIDs() []string {
	o := []string{}
	for _, id := range mathBookNames() {
		if mOkID(id) && bookMeta(id) != nil {
			o = append(o, id)
		}
	}
	return o
}

// keyChanges: records marked with answers other than the current ones; unknown = records (or maths questions) without a version.
func keyChanges(kids []string, only string) ([]M, int) {
	rows, unknown := []M{}, 0
	for _, b := range books() {
		if b.Format != "ex1" || (only != "" && only != b.ID) {
			continue
		}
		tests := exTests(b.ID)
		ids := []string{}
		keyOf := map[string][][]string{}
		specOf := map[string]*ExSpec{}
		for _, t := range tests {
			for id := range t.Spec {
				if hasAuto(t.Key[id]) {
					ids, keyOf[id], specOf[id] = append(ids, id), t.Key[id], t.Spec[id]
				}
			}
		}
		sort.Strings(ids)
		for _, kid := range kids {
			for _, id := range ids {
				r := exLoad(kid, b.ID, id)
				if r == nil || len(r.Rounds) == 0 {
					continue
				}
				now, old, miss := kvOf(keyOf[id]), []int{}, false
				for i, rd := range r.Rounds {
					if rd.KV == "" {
						miss = true
					} else if rd.KV != now {
						old = append(old, i)
					}
				}
				if miss {
					unknown++
				}
				if len(old) > 0 {
					rows = append(rows, M{"kid": kid, "subject": "fr", "book": b.ID, "id": id, "rounds": old, "kv": r.Rounds[old[0]].KV, "now": now, "first": r.score(keyOf[id], specOf[id])["first"], "at": r.Rounds[old[0]].At})
				}
			}
		}
	}
	for _, b := range mathBookIDs() {
		if only != "" && only != b {
			continue
		}
		keys := keysOf(b)
		for _, kid := range kids {
			if !hasF(stFile(kid, b)) {
				continue
			}
			for _, av := range asA(load(kid, b)["attempts"]) {
				a := asM(av)
				if a == nil || truthy(a["deleted"]) {
					continue
				}
				miss, old := false, map[string][]int{}
				for i, rd := range asA(a["rounds"]) {
					for qid, ev := range asM(asM(rd)["q"]) {
						e := asM(ev)
						if truthy(e["keep"]) || keys[qid] == nil {
							continue
						}
						if kv := jsStrOr(e["kv"], ""); kv == "" {
							miss = true
						} else if kv != kvOf(keys[qid]) {
							old[qid] = append(old[qid], i)
						}
					}
				}
				if miss {
					unknown++
				}
				qs := make([]string, 0, len(old))
				for q := range old {
					qs = append(qs, q)
				}
				sort.Strings(qs)
				for _, q := range qs {
					rows = append(rows, M{"kid": kid, "subject": "math", "book": b, "id": a["id"], "qid": q, "rounds": old[q], "now": kvOf(keys[q]), "at": checkedAt(a, q)})
				}
			}
		}
	}
	return rows, unknown
}

// remarkMath: the checks of one question of an attempt marked again with the current answer.
func remarkMath(a M, qid string, key M, at string) bool {
	done := false
	now := kvOf(key)
	for _, rv := range asA(a["rounds"]) {
		rd := asM(rv)
		e := asM(asM(rd["q"])[qid])
		if e == nil || truthy(e["keep"]) {
			continue
		}
		res, st, _ := gradeQ(key, asM(asM(rd["ans"])[qid]))
		if e["st"] == "pending" || truthy(e["blank"]) { // waits for a parent, or nothing was written: as it was
			st = jsStr(e["st"])
		}
		l := asA(a["remarked"])
		a["remarked"] = append(l, M{"at": at, "qid": qid, "from": jsStrOr(e["kv"], ""), "to": now, "stFrom": e["st"], "stTo": st})
		e["res"], e["st"], e["kv"] = res, st, now
		done = true
	}
	return done
}

func kidIDs() []string {
	o := []string{}
	for _, k := range users.Kids {
		o = append(o, k.ID)
	}
	return o
}

func keychangesRoutes(c *Ctx) {
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	if c.path == "/api/keychanges" && c.method == "GET" {
		kids := kidIDs()
		if k := c.q.Get("kid"); k != "" {
			if findKid(k) == nil {
				errMsg(c, 404, "no such child")
				return
			}
			kids = []string{k}
			if c.q.Get("detail") == "1" {
				send(c, 200, M{"list": changedList(k)}, nil)
				return
			}
		}
		rows, unknown := keyChanges(kids, c.q.Get("book"))
		send(c, 200, M{"changed": rows, "unknown": unknown}, nil)
		return
	}
	if c.path == "/api/keychanges/keep" && c.method == "POST" {
		changedKeep(c)
		return
	}
	if c.path != "/api/keychanges/remark" || c.method != "POST" {
		errMsg(c, 404, "not found")
		return
	}
	b := c.body()
	kid, book, id, qid := jsStrOr(b["kid"], ""), jsStrOr(b["book"], ""), jsStrOr(b["id"], ""), jsStrOr(b["qid"], "")
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	if qid == "" { // a course exercise
		t := exFind(exTests(book), id)
		if t == nil || !hasAuto(t.Key[id]) {
			errMsg(c, 404, "no such exercise")
			return
		}
		r := exLoad(kid, book, id)
		if r == nil || len(r.Rounds) == 0 {
			errMsg(c, 404, "nothing to mark")
			return
		}
		r.remark(t.Key[id], t.Spec[id], isoNow())
		exSave(kid, r)
		send(c, 200, M{"ok": true, "remarked": r.Remarked[len(r.Remarked)-1], "score": r.score(t.Key[id], t.Spec[id])}, nil)
		return
	}
	if !mOkID(book) || bookMeta(book) == nil || keysOf(book)[qid] == nil {
		errMsg(c, 404, "no such question")
		return
	}
	st := load(kid, book)
	for _, av := range asA(st["attempts"]) {
		if a := asM(av); a != nil && jsEq(a["id"], id) {
			if !remarkMath(a, qid, asM(keysOf(book)[qid]), isoNow()) {
				errMsg(c, 404, "nothing to mark")
				return
			}
			stampMath(a)
			a["updatedAt"] = isoNow()
			save(kid, book, st)
			send(c, 200, M{"ok": true, "attempt": a}, nil)
			return
		}
	}
	errMsg(c, 404, "no such attempt")
}

// keychangesCLI: make keychanges. Read only; children are shown as Kid A, B... (their order in users.json).
func keychangesCLI(args []string) {
	only := ""
	if len(args) > 0 {
		only = args[0]
	}
	kids := kidIDs()
	label := map[string]string{}
	for i, k := range kids {
		label[k] = "Kid " + string(rune('A'+i))
	}
	rows, unknown := keyChanges(kids, only)
	fmt.Printf("answers changed since the marking: %d (site %s)\n", len(rows), ROOT)
	for _, r := range rows {
		q := ""
		if v, ok := r["qid"]; ok {
			q = " question " + jsStr(v)
		}
		fmt.Printf("  %s  %-5s %s %s%s  rounds %v  checked %s\n", label[jsStr(r["kid"])], jsStr(r["subject"]), jsStr(r["book"]), jsStr(r["id"]), q, r["rounds"], jsStrOr(r["at"], ""))
	}
	fmt.Printf("records without an answer version (made before A3, cannot be judged): %d\n", unknown)
}
