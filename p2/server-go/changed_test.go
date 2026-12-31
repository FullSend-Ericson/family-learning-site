// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import "testing"

// Phase 2, step 7: answers changed after they were used. The parent sees what would become different and decides each one; nothing changes by itself.

func TestChangedAnswers(t *testing.T) {
	stSite(t)
	r := &ExRec{ID: "e1", State: "closed", UpdatedAt: d1, Rounds: []ExRound{{At: d1, KV: "old", Answers: map[string]string{"1": "a", "2": "zz", "3": "c", "4": "d"}, Res: map[string]ExRes{"1": {M: 1, Max: 1}, "2": {M: 0, Max: 1}, "3": {M: 0, Max: 1}, "4": {M: 1, Max: 1}}}}}
	putEx(r)
	putEx(&ExRec{ID: "e3", State: "closed", UpdatedAt: d1, Rounds: []ExRound{{At: d1, KV: "old", Answers: map[string]string{"1": "x"}, Res: map[string]ExRes{"1": {M: 1, Max: 1}}}}}) // another version, the same mark
	rd := mRound(d1, "1.1.1", "c", "1.1.2", "w")
	asM(asM(rd["q"])["1.1.1"])["kv"], asM(asM(rd["q"])["1.1.2"])["kv"] = "old", "old"
	rd["ans"] = M{"1.1.1": M{"x1": "1"}, "1.1.2": M{"x1": "2"}} // 1.1.2 is right with the answers of today
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", d1, rd)}})
	get := func() []M {
		_, o := apiCall(t, keychangesRoutes, "GET", "/api/keychanges?kid=k1&detail=1", nil, true)
		l := []M{}
		for _, v := range asA(o["list"]) {
			l = append(l, asM(v))
		}
		return l
	}
	l := get()
	if len(l) != 2 || l[0]["ex"] != "e1" || l[1]["ex"] != "1.1.2" {
		t.Fatalf("only what would change: %v", l)
	}
	if p := asA(l[0]["places"]); len(p) != 1 || !jsEq(asM(p[0])["n"], "2 (2)") || asM(p[0])["his"] != "c" || asM(p[0])["old"] != "w" || asM(p[0])["res"] != "c" || asM(p[0])["key"] != "c" {
		t.Errorf("places %v", l[0]["places"])
	}
	if p := asM(asA(l[1]["places"])[0]); p["his"] != "2" || p["old"] != "w" || p["res"] != "c" {
		t.Errorf("maths %v", p)
	}
	if exLoad("k1", "fb", "e1").Rounds[0].Res["3"].M != 0 {
		t.Error("looking changed a mark")
	}
	if c, _ := apiCall(t, keychangesRoutes, "GET", "/api/keychanges?kid=k1&detail=1", nil, false); c != 403 {
		t.Errorf("a child: %d", c)
	}
	if c, _ := apiCall(t, keychangesRoutes, "POST", "/api/keychanges/keep", M{"kid": "k1", "key": l[0]["key"]}, false); c != 403 {
		t.Errorf("a child keeps: %d", c)
	}
	if c, _ := apiCall(t, keychangesRoutes, "POST", "/api/keychanges/keep", M{"kid": "k1", "key": "nonsense"}, true); c != 404 {
		t.Errorf("keep what is not there: %d", c)
	}
	if c, _ := apiCall(t, keychangesRoutes, "POST", "/api/keychanges/keep", M{"kid": "k1", "key": l[0]["key"]}, true); c != 200 {
		t.Errorf("keep: %d", c)
	}
	if n := get(); len(n) != 1 || n[0]["ex"] != "1.1.2" || exLoad("k1", "fb", "e1").Rounds[0].Res["3"].M != 0 {
		t.Errorf("kept: %v", n)
	}
	if c, _ := apiCall(t, keychangesRoutes, "POST", "/api/keychanges/remark", M{"kid": "k1", "book": "mb", "id": "a1", "qid": "1.1.2"}, true); c != 200 || len(get()) != 0 {
		t.Errorf("marked again: %d %v", c, get())
	}
	// an answer that changes again is asked again
	setKeys(t, "mb", M{"1.1.2": M{"parts": A{M{"mode": "auto", "fields": A{M{"fid": "x1", "kind": "num", "v": "9"}}}}}})
	if n := get(); len(n) != 1 || asM(asA(n[0]["places"])[0])["res"] != "w" {
		t.Errorf("changed again: %v", n)
	}
}

// Every week of one point: Monday to Sunday at home, counted like the percentage of the point itself.
func TestPointWeeks(t *testing.T) {
	row := func(at, res string, more bool) sRow {
		r := sRow{Kind: "first", Res: res, At: at}
		if r.bad = []string{"x"}; res == "c" {
			r.bad = nil
		}
		if r.Tags = []string{"x"}; more {
			r.Tags, r.More = nil, []string{"x"}
		}
		return r
	}
	fix := row("2026-12-15T18:00:00.000Z", "c", false)
	fix.Kind = "fix"
	rows := []sRow{
		row("2026-12-13T23:59:00.000Z", "c", false), // Sunday evening: the week before
		row("2026-12-14T18:00:00.000Z", "w", false),
		row("2026-12-20T18:00:00.000Z", "p", true), // a secondary point, half the weight
		row("2026-12-16T18:00:00.000Z", "wait", false),
		fix,
	}
	w := pointWeeks(rows, "x", map[string]bool{"x": true}, .5)
	if len(w) != 2 || w[0] != (pWeek{"2026-12-07", 1, 100}) || w[1] != (pWeek{"2026-12-14", 2, 17}) { // (0*1 + .5*.5) / 1.5
		t.Errorf("weeks %+v", w)
	}
	if w := pointWeeks(rows, "g", map[string]bool{"g": true, "x": true}, .5); len(w) != 2 || w[1] != (pWeek{"2026-12-14", 2, 25}) { // a group: full weight
		t.Errorf("weeks of a group %+v", w)
	}
	if len(pointWeeks(nil, "x", map[string]bool{"x": true}, .5)) != 0 {
		t.Error("no questions, no weeks")
	}
}
