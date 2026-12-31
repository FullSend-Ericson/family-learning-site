// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Corrections after the second check (phase 3, D-067). The first two checks stay in rounds: score, statistics and older programs read only those.
   What comes after them: a["more"][question] = [{at, ans, st, res, kv, sec}], at most moreMax. Records from before have none.
   Checks are counted on: 0 and 1 are the rounds, 2, 3 ... are more[0], more[1] ... A parent's mark is marks["question|check"], the comment to a
   correction notes["question|check"]; notes["question"] is the comment to the first answer. The handwriting of each check is kept (keepInk). */

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const moreMax = 20

func moreOf(a M, qid string) A { return asA(asM(a["more"])[qid]) }

// triesOf: how often a question was handed in, all corrections counted.
func triesOf(a M, qid string) int { return checksOf(a, qid) + len(moreOf(a, qid)) }

// canCorrect: both checks are done, the last answer was not right and does not wait for a parent.
func canCorrect(a M, qid string) bool {
	if checksOf(a, qid) < 2 || len(moreOf(a, qid)) >= moreMax || effIs(a, qid, 0, "c") {
		return false
	}
	n := triesOf(a, qid) - 1
	return effIs(a, qid, n, "w") || effIs(a, qid, n, "p")
}

// tryOf: one check of a question and what was answered, nil when it has not happened.
func tryOf(a M, qid string, n int) (e, ans M) {
	if n < 0 || n >= triesOf(a, qid) {
		return nil, nil
	}
	if r := checksOf(a, qid); n >= r {
		e = asM(moreOf(a, qid)[n-r])
		return e, asM(e["ans"])
	}
	rd := asM(asA(a["rounds"])[n])
	return asM(asM(rd["q"])[qid]), asM(asM(rd["ans"])[qid])
}

func moreAdd(a M, qid string, e M) {
	all := asM(a["more"])
	if all == nil {
		all = M{}
		a["more"] = all
	}
	all[qid] = append(moreOf(a, qid), e)
}

// noteKey: where the comment to a check is.
func noteKey(qid string, n int) string {
	if n == 0 {
		return qid
	}
	return qid + "|" + strconv.Itoa(n)
}

var reKeptInk = regexp.MustCompile(`\.(first|n\d+)$`) // the handwriting of an earlier check: never written again

// inkOf: the name of the handwriting of a check; the last one is on the open board as long as nothing is corrected.
func inkOf(att, qid string, n int) string {
	if n == 0 {
		return att + "-" + qid + ".first"
	}
	return att + "-" + qid + ".n" + strconv.Itoa(n+1)
}

// keepInk copies the handwriting that belongs to check n: the next correction is written over it.
func keepInk(kid, id string, a M, qid string, n int) {
	dir := filepath.Join(kidRoot(kid), "ink")
	if b, err := readF(filepath.Join(dir, id+"~"+jsStr(a["id"])+"-"+qid+".json")); err == nil && len(b) > 0 {
		keep(filepath.Join(dir, id+"~"+inkOf(jsStr(a["id"]), qid, n)+".json"), b)
	}
}

// markOne sets or takes away the mark of one check, with its own comment. Nothing else is touched.
func markOne(a M, qid string, n int, v string, text any, src string) {
	marks, notes := asM(a["marks"]), asM(a["notes"])
	if marks == nil {
		marks = M{}
		a["marks"] = marks
	}
	if notes == nil {
		notes = M{}
		a["notes"] = notes
	}
	k := qid + "|" + strconv.Itoa(n)
	if v == "" {
		delete(marks, k)
	} else {
		marks[k] = v
	}
	markStamp(a, k, v != "")
	partsOwn(a, k)
	if text != nil {
		noteOne(a, notes, qid, n, text, src, v == "")
	}
	a["updatedAt"] = isoNow()
}

func noteOne(a, notes M, qid string, n int, text any, src string, clear bool) {
	note, tr := tri(text, 1000)
	k := noteKey(qid, n)
	if note == "" && clear {
		delete(notes, k)
		return
	}
	x := M{"t": note, "at": isoNow(), "src": src}
	if tr != nil {
		x["tr"] = tr
	}
	notes[k] = x
}

// kidMore: the corrections as the child gets them, without the version of the answer and the time worked.
func kidMore(a M) M {
	o := M{}
	for qid, v := range asM(a["more"]) {
		l := A{}
		for _, ev := range asA(v) {
			e := M{}
			for k, x := range asM(ev) {
				if k != "kv" && k != "sec" {
					e[k] = x
				}
			}
			l = append(l, e)
		}
		o[qid] = l
	}
	return o
}

func isKeptInk(key string) bool { return reKeptInk.MatchString(key) && !strings.HasPrefix(key, "r.") }
