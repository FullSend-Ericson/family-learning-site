// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Phase 3, D-067: a wrong answer can be corrected as often as it takes. The first two checks stay in the rounds (score, statistics, older programs);
// what comes after them is kept in a["more"].

func coCheck(t *testing.T, qid string, ans M, seen int) (int, M) {
	t.Helper()
	return apiCall(t, mathAPI, "POST", "/api/math/check?book=mb", M{"set": "1.1", "qid": qid, "ans": ans, "seen": seen}, false)
}
func coAtt() M { return latestOf(load("k1", "mb"), "1.1") }
func coInk(t *testing.T, key string, x int) int {
	t.Helper()
	c, _ := apiCall(t, mathAPI, "PUT", "/api/math/ink?book=mb&key="+key, M{"strokes": A{M{"p": A{x, 1, 1}}}}, false)
	return c
}

var coBad, coGood = M{"x1": "7"}, M{"x1": "1"}

func TestCorrectAgain(t *testing.T) {
	stSite(t)
	rows := ""
	for i, want := range []string{"w", "w", "w", "c"} {
		ans := coBad
		if want == "c" {
			ans = coGood
		}
		c, x := coCheck(t, "1.1.1", ans, i)
		if c != 200 || !effIs(x, "1.1.1", i, want) || triesOf(x, "1.1.1") != i+1 {
			t.Fatalf("check %d: %d %v", i+1, c, x)
		}
		if i == 1 {
			rows = string(toJSON(statRows("k1").rows))
		}
	}
	if now := string(toJSON(statRows("k1").rows)); now != rows {
		t.Errorf("the statistics changed by a third check:\n%s\n%s", rows, now)
	}
	a := coAtt()
	if len(asA(a["rounds"])) != 2 || len(moreOf(a, "1.1.1")) != 2 || checksOf(a, "1.1.1") != 2 || !effIs(a, "1.1.1", 0, "w") {
		t.Errorf("record: %s", toJSON(a))
	}
	if e := asM(moreOf(a, "1.1.1")[0]); !jsEq(asM(e["ans"])["x1"], "7") || jsStrOr(e["kv"], "") == "" || jsStrOr(e["at"], "") == "" {
		t.Errorf("third check: %v", e)
	}
	if c, _ := coCheck(t, "1.1.1", coBad, 4); c != 409 {
		t.Errorf("right, so finished: %d", c)
	}
	if c, _ := coCheck(t, "1.1.2", coBad, 0); c != 200 {
		t.Error("another question")
	}
	if c, _ := coCheck(t, "1.1.2", coBad, 0); c != 409 {
		t.Error("a check another device made is not known to this page")
	}
}

func TestCorrectChildSees(t *testing.T) {
	stSite(t)
	for i := range 3 {
		coCheck(t, "1.1.1", coBad, i)
	}
	_, x := apiCall(t, mathAPI, "GET", "/api/math/state?book=mb", nil, false)
	e := asM(moreOf(asM(asA(x["attempts"])[0]), "1.1.1")[0])
	if e["st"] != "w" || e["kv"] != nil || e["sec"] != nil {
		t.Errorf("the child gets %v", e)
	}
	if e := asM(moreOf(coAtt(), "1.1.1")[0]); e["kv"] == nil {
		t.Error("the record lost the version")
	}
}

func TestCorrectOldRecord(t *testing.T) { // a whole set handed in twice on the old page, without "each" and "more"
	stSite(t)
	a := mAtt("a1", "1.1", d1, mRound(d1, "1.1.1", "w", "1.1.2", "c", "1.1.3", "w"), mRound(d2, "1.1.1", "w", "1.1.2", "c", "1.1.3", "c"))
	delete(a, "each")
	save("k1", "mb", M{"attempts": A{a}})
	if c, _ := coCheck(t, "1.1.2", coBad, 2); c != 409 {
		t.Errorf("right already: %d", c)
	}
	if c, x := coCheck(t, "1.1.1", coGood, 2); c != 200 || !effIs(x, "1.1.1", 2, "c") || len(asA(x["rounds"])) != 2 || x["each"] != nil {
		t.Errorf("an old record goes on: %d %v", c, x)
	}
}

func TestCorrectLimit(t *testing.T) {
	stSite(t)
	for i := range 2 + moreMax {
		if c, _ := coCheck(t, "1.1.1", coBad, i); c != 200 {
			t.Fatalf("check %d: %d", i+1, c)
		}
	}
	if c, _ := coCheck(t, "1.1.1", coBad, 2+moreMax); c != 409 {
		t.Errorf("no end: %d", c)
	}
}

// 1.1.3 is answered by hand: every try waits for the parent, is locked meanwhile, and keeps its own handwriting.
func TestCorrectByHand(t *testing.T) {
	stSite(t)
	c, x := apiCall(t, mathAPI, "PUT", "/api/math/set?book=mb", M{"set": "1.1", "draft": M{"1.1.3": M{}}}, false)
	if c != 200 {
		t.Fatal(c, x)
	}
	id := jsStr(x["id"])
	key, st := id+"-1.1.3", func(k string) string {
		o := readDoc(filepath.Join(kidRoot("k1"), "ink", "mb~"+k+".json"))
		if o == nil {
			return ""
		}
		return jsStr(asA(asM(asA(o["strokes"])[0])["p"])[0])
	}
	for i := range 4 {
		if c := coInk(t, key, 10+i); c != 200 {
			t.Fatalf("write %d: %d", i+1, c)
		}
		if c, x := coCheck(t, "1.1.3", M{}, i); c != 200 || !waitingQ(asM(x), "1.1.3") {
			t.Fatalf("hand in %d: %d %v", i+1, c, x)
		}
		if c := coInk(t, key, 99); c != 409 {
			t.Errorf("not locked while it waits: %d", c)
		}
		if c, _ := coCheck(t, "1.1.3", M{}, i+1); c != 409 {
			t.Errorf("handed in while it waits: %d", c)
		}
		if q := queue(t); q != "ma 1.1.3 mark" {
			t.Errorf("queue after try %d: %s", i+1, q)
		}
		v := "w"
		if i == 3 {
			v = "c"
		}
		if c, x := apiCall(t, mathAPI, "POST", "/api/math/mark?book=mb&kid=k1", M{"attempt": id, "qid": "1.1.3", "n": i, "v": v, "note": "try " + string(rune('1'+i)), "was": "pending"}, true); c != 200 {
			t.Fatalf("mark %d: %d %v", i+1, c, x)
		}
	}
	if got := strings.Join([]string{st(key + ".first"), st(key + ".n2"), st(key + ".n3"), st(key + ".n4")}, " "); got != "10 11 12 13" {
		t.Errorf("handwriting of each try: %s", got)
	}
	for _, k := range []string{key + ".first", key + ".n2"} {
		if c := coInk(t, k, 5); c != 409 {
			t.Errorf("%s written over: %d", k, c)
		}
	}
	a := coAtt()
	m, n := asM(a["marks"]), asM(a["notes"])
	if m["1.1.3|0"] != "w" || m["1.1.3|1"] != "w" || m["1.1.3|2"] != "w" || m["1.1.3|3"] != "c" {
		t.Errorf("marks %v", m)
	}
	if asM(n["1.1.3"])["t"] != "try 1" || asM(n["1.1.3|1"])["t"] != "try 2" || asM(n["1.1.3|3"])["t"] != "try 4" {
		t.Errorf("each try has its own comment: %v", n)
	}
	if c := coInk(t, key, 5); c != 409 {
		t.Errorf("right, so finished: %d", c)
	}
}
