// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* One page of the child, marked and given back with one click (phase 3, D-067):
   POST /api/math/page {attempt, items: [{q, n, was, v, note, at, type, point}]}
   n: which check (correct.go). was: the mark on the parent's screen; 409 when it is another one now. v: c, p, w. note: the words for the child, {zh, en, fr}.
   lessons: {question: at} explanations on the screen that the child may read from now on (lesson.go).
   at: of the suggestion of an AI that is confirmed with it. All or nothing; broken off in between it can be sent again and nothing counts twice (sugConfirm). */

import "strings"

func pageAPI(c *Ctx, b *kBook, kid, id string) {
	x, st := c.body(), load(kid, id)
	an, s := anaLoad(kid, id), sugLoad(kid, id)
	var a M
	for _, v := range asA(st["attempts"]) {
		if y := asM(v); y != nil && jsEq(y["id"], x["attempt"]) && !truthy(y["deleted"]) {
			a = y
		}
	}
	if a == nil {
		errMsg(c, 404, "no such attempt")
		return
	}
	for _, v := range asA(x["items"]) {
		if status, msg := pageItem(b, kid, id, a, st, an, s, asM(v)); status != 0 {
			errMsg(c, status, msg)
			return
		}
	}
	give := asM(x["lessons"])
	ls := lessonLoad(kid, id)
	if status, msg := lessonGive(ls, a, give); status != 0 {
		errMsg(c, status, msg)
		return
	}
	anaSave(kid, id, an)
	save(kid, id, st)
	if len(give) > 0 {
		writeJ(lessonIndex(kid, id), ls)
	}
	writeJ(sugFile(kid, id), s)
	send(c, 200, M{"attempt": a}, nil)
}

// pageItem: the decision about one answer, in memory only. status 0 = done.
func pageItem(b *kBook, kid, id string, a, st, an, s, x M) (status int, msg string) {
	q, n, v := jsStrOr(x["q"], ""), int(jsNumOr0(x["n"])), jsStrOr(x["v"], "")
	name := "Question " + short(q, 20)
	if e, _ := tryOf(a, q, n); e == nil {
		return 400, name + " was not handed in."
	}
	if v != "c" && v != "p" && v != "w" {
		return 400, name + " has no mark yet."
	}
	now := jsStrOr(eff(a, q, n), "")
	if now != v && !jsEq(x["was"], now) {
		return 409, name + " was marked on another device. Load the page again."
	}
	e, words := asM(s[q]), x["note"]
	g := asM(e["sug"])
	if x["at"] != nil && g != nil && int(jsNumOr0(e["n"])) == n && jsEq(e["a"], a["id"]) && (jsEq(e["task"], "mark") || v != "c") {
		y := M{"q": q, "at": x["at"], "verdict": v, "type": x["type"], "point": x["point"]}
		if words != nil {
			y["comment"] = words
		} else if jsEq(e["task"], "analyse") { // the machine had marked it: the child still gets the words of the AI
			if words = triOf(g, "comment"); words == nil {
				words = triOf(g, "error")
			}
		}
		analyse := jsEq(e["task"], "analyse")
		if status, msg = sugTake(b, kid, id, st, an, s, y); status != 0 || !analyse {
			return
		}
	} else if x["at"] != nil && !(g == nil && now == v) { // nothing waits any more and the mark is there: sent a second time
		if g == nil || !jsEq(g["at"], x["at"]) || int(jsNumOr0(e["n"])) != n || !jsEq(e["a"], a["id"]) {
			return 409, name + " has another suggestion now. Load the page again."
		}
	}
	if now != v {
		markOne(a, q, n, v, words, "parent")
	} else if words != nil {
		notes := asM(a["notes"])
		if notes == nil {
			notes = M{}
			a["notes"] = notes
		}
		if t, _ := tri(words, 1000); strings.TrimSpace(t) != "" || notes[noteKey(q, n)] != nil {
			noteOne(a, notes, q, n, words, "parent", true)
		}
	}
	if int(jsNumOr0(e["n"])) == n && jsEq(e["a"], a["id"]) { // the parent has decided
		delete(s, q)
	}
	return 0, ""
}

// triOf: a text of a suggestion in its languages, nil = none. When the Chinese was missing the server had put the first other language there.
func triOf(g M, k string) any {
	t := asM(asM(g["tr"])[k])
	if jsStrOr(g[k], "") == "" {
		return nil
	}
	zh := g[k]
	if jsEq(zh, t["en"]) || jsEq(zh, t["fr"]) {
		zh = ""
	}
	return M{"zh": zh, "en": t["en"], "fr": t["fr"]}
}
