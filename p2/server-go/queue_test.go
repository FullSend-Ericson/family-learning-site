// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Phase 2, step 6: one list of what waits for the parent, marking in one go, a part of a maths question put right, two devices.

func apiCall(t *testing.T, f func(*Ctx), method, path string, body M, parent bool) (int, M) {
	t.Helper()
	u, _ := url.Parse(path)
	raw, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	f(&Ctx{w: &rw{ResponseWriter: rec}, method: method, path: u.Path, q: u.Query(), raw: raw, parent: parent, me: &Sess{Role: "kid", ID: "k1"}})
	o := M{}
	json.Unmarshal(rec.Body.Bytes(), &o)
	return rec.Code, o
}

func queue(t *testing.T) string {
	t.Helper()
	var o struct {
		Items []struct{ S, Ex, State, Res string }
	}
	if c := statsGet(t, "/api/stats/marking?kid=k1", true, &o); c != 200 {
		t.Fatalf("queue %d", c)
	}
	l := []string{}
	for _, x := range o.Items {
		l = append(l, strings.TrimSpace(x.S+" "+x.Ex+" "+x.State+" "+x.Res))
	}
	return strings.Join(l, ", ")
}

func TestMarkingQueue(t *testing.T) {
	fillKid(t)
	if c, b := statsBody("/api/stats/marking?kid=k1", false); c != 403 || strings.Contains(b, "items") {
		t.Errorf("a child reads the queue: %d %s", c, b)
	}
	// e2 is marked by the child: 1 right, 2 not marked yet
	if q := queue(t); q != "ma 1.1.3 mark, fr e2 look" {
		t.Errorf("queue: %s", q)
	}
	putEx(&ExRec{ID: "e3", State: "open", Ready: true, UpdatedAt: d4, Draft: map[string]string{"1": "x"}})
	putEx(&ExRec{ID: "e5", State: "closed", UpdatedAt: d3, Draft: map[string]string{"x": "Cher Paul"}})
	if q := queue(t); q != "fr e3 mark, ma 1.1.3 mark, fr e5 wait, fr e2 look" { // newest first in each part
		t.Errorf("queue: %s", q)
	}
	var o struct{ Wait int }
	statsGet(t, "/api/stats/overview?kid=k1", true, &o)
	if o.Wait != 2 {
		t.Errorf("waiting on the home page: %d, want 2 (writing waits for the AI, not for the parent)", o.Wait)
	}
	apiCall(t, reportAPI, "PATCH", "/api/goals", M{"kid": "k1", "seen": "fb|e2"}, true)
	apiCall(t, mathAPI, "POST", "/api/math/mark?book=mb&kid=k1", M{"attempt": "a1", "qid": "1.1.3", "v": "p", "pending": true}, true)
	if q := queue(t); q != "fr e3 mark, fr e5 wait, fr e2 done, ma 1.1.3 done p" {
		t.Errorf("queue: %s", q)
	}
	putEx(&ExRec{ID: "e5", State: "closed", UpdatedAt: d3, Draft: map[string]string{}})
	if q := queue(t); strings.Contains(q, "e5") {
		t.Errorf("nothing written, nothing to mark: %s", q)
	}
}

func TestMarkOnlyWhatWaits(t *testing.T) {
	stSite(t)
	at := func() M { return asM(asA(load("k1", "mb")["attempts"])[0]) }
	send := func(b M) int {
		b["attempt"], b["qid"] = "a1", "1.1.3"
		c, _ := apiCall(t, mathAPI, "POST", "/api/math/mark?book=mb&kid=k1", b, true)
		return c
	}
	a := mAtt("a1", "1.1", d1, mRound(d1, "1.1.3", "pending"), mRound(d2, "1.1.3", "pending"))
	a["marks"] = M{"1.1.3|0": "w"}
	save("k1", "mb", M{"attempts": A{a}})
	if c := send(M{"v": "c", "note": "good", "pending": true}); c != 200 || asM(at()["marks"])["1.1.3|0"] != "w" || asM(at()["marks"])["1.1.3|1"] != "c" {
		t.Errorf("the correction is right, the first mark stays: %d %v", c, at()["marks"])
	}
	if c := send(M{"v": "w", "pending": true}); c != 409 || asM(at()["marks"])["1.1.3|1"] != "c" {
		t.Errorf("marked on another device: %d %v", c, at()["marks"])
	}
	if c := send(M{"v": "p", "both": false, "was": "c"}); c != 409 || asM(at()["marks"])["1.1.3|0"] != "w" {
		t.Errorf("changed on another device: %d %v", c, at()["marks"])
	}
	if c := send(M{"v": "p", "both": false, "was": "w"}); c != 200 || asM(at()["marks"])["1.1.3|0"] != "p" {
		t.Errorf("changed: %d %v", c, at()["marks"])
	}
}

func setKeys(t *testing.T, book string, keys M) {
	t.Helper()
	b, _ := json.Marshal(keys)
	if err := os.WriteFile(filepath.Join(privDir(book), "keys.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMathPartRight(t *testing.T) {
	stSite(t)
	two := M{"parts": A{M{"part": "a", "mode": "auto", "fields": A{M{"fid": "x1", "kind": "num", "v": "2"}}}, M{"part": "b", "mode": "auto", "fields": A{M{"fid": "x2", "kind": "num", "v": "3"}}}}}
	setKeys(t, "mb", M{"1.1.2": two})
	rd := M{"at": d1, "q": M{"1.1.2": M{"st": "w", "at": d1, "res": M{"x1": false, "x2": false}}}, "ans": M{"1.1.2": M{"x1": "two", "x2": "7"}}}
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", d1, rd)}})
	at := func() M { return asM(asA(load("k1", "mb")["attempts"])[0]) }
	send := func(fid string, right, parent bool) int {
		c, _ := apiCall(t, mathAPI, "PATCH", "/api/math/attempt?book=mb&kid=k1", M{"attempt": "a1", "field": M{"qid": "1.1.2", "round": 0, "fid": fid, "right": right}}, parent)
		return c
	}
	res := func() string { return jsStr(eff(at(), "1.1.2", 0)) }
	if c := send("x1", true, false); c != 403 {
		t.Errorf("a child: %d", c)
	}
	if c := send("nope", true, true); c != 400 {
		t.Errorf("no such part: %d", c)
	}
	if c := send("x1", true, true); c != 200 || res() != "w" { // one part is still wrong
		t.Errorf("one part right: %d %s", c, res())
	}
	k := asM(asM(asM(asA(kidAttempt(at())["rounds"])[0])["q"])["1.1.2"])
	if asM(k["res"])["x1"] != true || asM(k["res"])["x2"] != false {
		t.Errorf("the child sees %v", k["res"])
	}
	if e := asM(asM(asM(asA(at()["rounds"])[0])["q"])["1.1.2"]); asM(e["res"])["x1"] != false || e["st"] != "w" {
		t.Errorf("the machine's result is kept: %v", e)
	}
	if send("x2", true, true); res() != "c" {
		t.Errorf("both parts right: %s", res())
	}
	if send("x2", false, true); res() != "w" || asM(at()["marks"])["1.1.2|0"] != nil {
		t.Errorf("taken back: %s %v", res(), at()["marks"])
	}
	// a mark the parent gave for the whole question is not taken away with a part
	apiCall(t, mathAPI, "POST", "/api/math/mark?book=mb&kid=k1", M{"attempt": "a1", "qid": "1.1.2", "v": "p", "both": false}, true)
	if send("x1", false, true); res() != "p" {
		t.Errorf("the parent's own mark is gone: %s", res())
	}
}

func TestParentMarksFrenchAtOnce(t *testing.T) {
	spec, key := exSpec3()
	hand := func() *exRig {
		g := newRig(spec, key, true)
		g.call(t, "POST", "check", draft("1", "est", "2", "x", "3", "y"), false)
		return g
	}
	g := hand()
	if n := nextRound(g.w.r, key, spec); n == nil || n.Answers["2"] != "x" || n.Res["1"].M != 1 || n.Res["2"].M != 0 || len(g.w.r.Rounds) != 0 {
		t.Fatalf("what the parent sees before: %+v", n)
	}
	if c := g.call(t, "POST", "check", M{"right": A{"2"}}, true); c != 200 {
		t.Fatalf("mark: %d", c)
	}
	r := g.w.r
	if x := r.Rounds[0].Res["2"]; x.M != 1 || x.Mach == nil || x.Mach.M != 0 || r.Rounds[0].Res["3"].M != 0 || r.State != "open" || r.Ready {
		t.Errorf("2 is put right with the marking, 3 is to correct: %+v %+v", x, r)
	}
	if g = hand(); g.call(t, "POST", "check", M{"right": A{"2", "3"}}, true) != 200 || g.w.r.State != "closed" {
		t.Errorf("all right: finished %+v", g.w.r)
	}
	if g = hand(); g.call(t, "POST", "check", M{"right": A{"9"}}, true) != 400 || len(g.w.r.Rounds) != 0 {
		t.Errorf("no such gap: nothing is marked")
	}
	// the child cannot use it
	free := newRig(spec, key, false)
	b := draft("1", "x")
	b["right"] = A{"1"}
	if free.call(t, "POST", "check", b, false); free.w.r.Rounds[0].Res["1"].M != 0 {
		t.Errorf("a child puts its own answer right")
	}
	// two devices
	g = hand()
	old := g.w.r.V
	g.call(t, "POST", "check", nil, true)
	raw, _ := json.Marshal(M{"v": old, "slot": "3", "right": true})
	rec := httptest.NewRecorder()
	g.w.do(&Ctx{w: &rw{ResponseWriter: rec}, method: "PATCH", raw: raw, parent: true}, "")
	if rec.Code != 409 || g.w.r.Rounds[0].Res["3"].M != 0 {
		t.Errorf("an old page changes a mark: %d", rec.Code)
	}
}

func TestParentMarksOpenAnswers(t *testing.T) {
	spec := &ExSpec{Items: []ExItem{{N: "1", Slots: []int{1}, Mark: "self"}, {N: "2", Slots: []int{2}, Mark: "self"}}}
	key := [][]string{nil, nil}
	g := newRig(spec, key, true)
	g.call(t, "POST", "reveal", draft("1", "a"), false)
	if !g.w.r.Ready || g.w.r.State != "open" {
		t.Fatalf("handed in: %+v", g.w.r)
	}
	if c := g.call(t, "POST", "reveal", M{"self": M{"1": 1, "7": 1}}, true); c != 400 || g.w.r.State != "open" {
		t.Errorf("no such item: %d", c)
	}
	if c := g.call(t, "POST", "reveal", M{"self": M{"1": 0.5, "2": 0}}, true); c != 200 || g.w.r.State != "closed" || g.w.r.Self["1"] != 0.5 || g.w.r.Self["2"] != 0 {
		t.Errorf("marked at once: %d %+v", c, g.w.r)
	}
	k := newRig(spec, key, false)
	b := draft("1", "a")
	b["self"] = M{"1": 1}
	if k.call(t, "POST", "reveal", b, false); len(k.w.r.Self) != 0 {
		t.Errorf("a child marks before it has seen the answer: %v", k.w.r.Self)
	}
}

// Marked by the parent: the exercise is not offered for a look again.
func TestMarkedIsSeen(t *testing.T) {
	stSite(t)
	writeJ(exSettingsFile("k1"), M{"check": "parent"})
	putEx(&ExRec{ID: "e2", V: 1, State: "open", Ready: true, UpdatedAt: d1, Draft: map[string]string{"1": "a", "2": "b"}})
	if c, _ := apiCall(t, exAPI, "POST", "/api/ex/fb/e2/reveal?kid=k1", M{"v": 1, "self": M{"1": 1, "2": 0}}, true); c != 200 {
		t.Fatalf("mark %d", c)
	}
	if q := queue(t); q != "fr e2 done p" {
		t.Errorf("queue: %s", q)
	}
}
