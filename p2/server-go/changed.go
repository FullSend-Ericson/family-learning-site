// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Settings, "changed answers": GET /api/keychanges?kid=&detail=1 = the marks that would be different with the answers of today, place by place;
   POST /api/keychanges/keep {kid, key} = leave this one as it is (kept in the plan file, asked again when the answer changes again).
   Marking again is /api/keychanges/remark (record.go). Reading changes nothing. */

import (
	"sort"
	"strconv"
	"strings"
)

func markWord(m, max float64) string {
	switch {
	case m >= max:
		return "c"
	case m > 0:
		return "p"
	}
	return "w"
}

// changedList: only what would really become different and was not kept. key names the answer and its present version.
func changedList(kid string) []M {
	out, kept := []M{}, strList(readM(planFile(kid))["kept"])
	rows, _ := keyChanges([]string{kid}, "")
	for _, r := range rows {
		book, id, now := jsStr(r["book"]), jsStr(r["id"]), jsStr(r["now"])
		x := M{"book": book, "id": id, "at": r["at"], "day": dayOf(jsStrOr(r["at"], ""))}
		var places []M
		if r["subject"] == "fr" {
			x["s"], x["ex"], x["page"] = "fr", id, exPage(id)
			if kb := knowBook(book); kb != nil && kb.ex[id] != nil {
				x["no"] = jsStrOr(kb.ex[id].x["n"], "")
			}
			places = changedFrench(kid, book, id)
		} else {
			qid := jsStr(r["qid"])
			x["s"], x["ex"], x["qid"] = "ma", qid, qid
			places = changedMaths(kid, book, id, qid)
		}
		x["key"], x["places"] = strings.Join([]string{jsStr(x["s"]), book, id, jsStrOr(r["qid"], ""), now}, "|"), places
		if len(places) > 0 && !contains(kept, jsStr(x["key"])) {
			out = append(out, x)
		}
	}
	return out
}

// place names a slot as the exercise does: "2", or "2 (1)" when the item has several.
func changedFrench(kid, book, id string) []M {
	t, r := exFind(exTests(book), id), exLoad(kid, book, id)
	if t == nil || r == nil {
		return nil
	}
	spec, key, name := t.Spec[id], t.Key[id], map[string]string{}
	for _, it := range spec.Items {
		for i, z := range it.Slots {
			n := it.N
			if len(it.Slots) > 1 {
				n += " (" + strconv.Itoa(i+1) + ")"
			}
			name[strconv.Itoa(z)] = n
		}
	}
	c, o := *r, []M{}
	c.Rounds = append([]ExRound{}, r.Rounds...)
	for i := range c.Rounds {
		c.markRound(i, key, spec) // gives the copy a new list of results
		slots := []int{}
		for s := range c.Rounds[i].Res {
			n, _ := strconv.Atoi(s)
			slots = append(slots, n)
		}
		sort.Ints(slots)
		for _, n := range slots {
			s := strconv.Itoa(n)
			old, ok := r.Rounds[i].Res[s]
			if is := c.Rounds[i].Res[s]; !ok || old.M != is.M {
				n := name[s]
				if n == "" {
					n = s
				}
				o = append(o, M{"n": n, "check": i + 1, "his": c.Rounds[i].Answers[s], "key": strings.Join(key[mustInt(s)-1], " / "), "old": markWord(old.M, old.Max), "res": markWord(is.M, is.Max)})
			}
		}
	}
	return o
}

func mustInt(s string) int { n, _ := strconv.Atoi(s); return n }

func changedMaths(kid, book, id, qid string) []M {
	key, o := asM(keysOf(book)[qid]), []M{}
	fields, _ := mathFields(key)
	for _, av := range asA(load(kid, book)["attempts"]) {
		a := asM(av)
		if a == nil || !jsEq(a["id"], id) {
			continue
		}
		for i, rv := range asA(a["rounds"]) {
			rd := asM(rv)
			e := asM(asM(rd["q"])[qid])
			if e == nil || truthy(e["keep"]) || truthy(e["blank"]) || jsEq(e["st"], "pending") {
				continue
			}
			ans := asM(asM(rd["ans"])[qid])
			res, _, _ := gradeQ(key, ans)
			for _, f := range fields {
				fid := jsStr(f["fid"])
				if was, is := truthy(asM(e["res"])[fid]), truthy(res[fid]); was != is {
					o = append(o, M{"n": jsStrOr(f["label"], ""), "check": i + 1, "his": jsStrOr(ans[fid], ""), "key": keyText(f), "old": markWord(b01(was), 1), "res": markWord(b01(is), 1)})
				}
			}
		}
	}
	return o
}

func changedKeep(c *Ctx) {
	b := c.body()
	kid, key := jsStrOr(b["kid"], ""), jsStrOr(b["key"], "")
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	for _, x := range changedList(kid) {
		if x["key"] == key {
			o := readStrict(planFile(kid))
			o["kept"] = append(strList(o["kept"]), key)
			writeJ(planFile(kid), o)
			send(c, 200, M{"ok": true}, nil)
			return
		}
	}
	errMsg(c, 404, "nothing to keep")
}
