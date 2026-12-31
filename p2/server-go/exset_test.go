// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Phase 2, step 11: the exercises of a set are checked together (D-041, D-052).

// setSite: a French book sb. Lesson n1 (one homework): a1, a2 and a3 (own words) and the writing w1. Pages 12 and 13 of a textbook are two sets,
// p89-5 waits for p89-4. The lesson has a video, a transcript of a1 and a recording that goes with the writing.
func setSite(t *testing.T) {
	t.Helper()
	stSite(t)
	put := func(rel string, v any) {
		f := filepath.Join(ROOT, rel)
		os.MkdirAll(filepath.Dir(f), 0755)
		b, _ := json.Marshal(v)
		if err := os.WriteFile(f, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	auto := func(n ...int) M {
		l := A{}
		for _, i := range n {
			l = append(l, M{"n": fmt.Sprint(i), "slots": A{i}, "mark": "auto"})
		}
		return M{"items": l}
	}
	key := func(s string) (l [][]string) {
		for _, x := range s {
			l = append(l, []string{string(x)})
		}
		return
	}
	spec, keys, ids := M{}, M{}, A{}
	add := func(id string, s M, k [][]string) { spec[id], keys[id] = s, k; ids = append(ids, id) }
	add("a1", auto(1, 2), key("ab"))
	add("a2", auto(1), key("c"))
	add("a3", M{"items": A{M{"n": "1", "slots": A{1}, "mark": "self"}}}, [][]string{nil})
	add("w1", M{"whole": "done"}, nil)
	for _, p := range []string{"p12-1", "p12-2", "p13-3", "p89-4", "p89-5"} {
		add("sb-livre-"+p, auto(1), key("x"))
	}
	asM(spec["sb-livre-p89-5"])["after"] = "sb-livre-p89-4"
	les := func(id string, x ...string) M {
		l := A{}
		for _, i := range x {
			l = append(l, A{i, i})
		}
		return M{"id": id, "t": id, "ex": l}
	}
	put("public/books/sb/meta.json", M{"id": "sb", "title": "Set Book", "format": "ex1", "course": true, "subject": "fr"})
	put("public/books/sb/course.json", M{"sections": A{M{"t": "1", "les": A{les("n1", "a1", "a2", "w1", "a3"), les("p", "sb-livre-p12-1", "sb-livre-p12-2", "sb-livre-p13-3", "sb-livre-p89-4", "sb-livre-p89-5")}}}})
	info := M{}
	for _, i := range ids {
		info[i.(string)] = M{"note": "why"}
	}
	put("private/keys/sb.json", M{"t1": M{"spec": spec, "key": keys, "info": info, "locked": M{"sb-livre-p89-5": M{"id": "x"}}}})
	os.MkdirAll(filepath.Join(PRIV, "media-files"), 0755)
	os.WriteFile(filepath.Join(PRIV, "media-files", "f.bin"), []byte("x"), 0644)
	m := func(all bool, need ...string) M { return M{"local": "f.bin", "size": 1, "need": need, "all": all} }
	put("private/media/sb.json", M{"video": m(false, "a1", "a2", "w1", "a3"), "tr": m(false, "a1"), "rec": m(false, "w1"), "pdf": m(true, "a1", "w1")})
}

const sbU = "/api/ex/sb/"

// put1 saves what the child wrote and gives the new version.
func put1(t *testing.T, id string, draft M, more ...M) M {
	t.Helper()
	b := M{"v": 0, "draft": draft}
	if r := exLoad("k1", "sb", id); r != nil {
		b["v"] = r.V
	}
	for _, m := range more {
		for k, v := range m {
			b[k] = v
		}
	}
	c, o := exCall(t, "PUT", sbU+id, b, false)
	if c != 200 {
		t.Fatalf("save %s: %d %v", id, c, o)
	}
	return o
}
func versions(ids ...string) M {
	o := M{}
	for _, i := range ids {
		if r := exLoad("k1", "sb", i); r != nil {
			o[i] = r.V
		}
	}
	return o
}
func setCheck(t *testing.T, id string, v M, more ...M) (int, M) {
	t.Helper()
	b := M{"v": v}
	for _, m := range more {
		for k, x := range m {
			b[k] = x
		}
	}
	return exCall(t, "POST", "/api/ex/set/sb/"+id, b, false)
}
func rounds(id string) int {
	if r := exLoad("k1", "sb", id); r != nil {
		return len(r.Rounds)
	}
	return -1
}
func state(id string) string {
	if r := exLoad("k1", "sb", id); r != nil {
		return r.State
	}
	return ""
}

func TestSetGroups(t *testing.T) {
	setSite(t)
	_, o := exCall(t, "GET", "/api/ex?book=sb", nil, false)
	b, _ := json.Marshal(o["sets"])
	want := `{"n1":["a1","a2","a3"],"sb-livre-p12":["sb-livre-p12-1","sb-livre-p12-2"],"sb-livre-p13":["sb-livre-p13-3"],"sb-livre-p89":["sb-livre-p89-4"],"sb-livre-p89-5":["sb-livre-p89-5"]}`
	if string(b) != want {
		t.Errorf("sets\n%s\nwant\n%s", b, want)
	}
}

func TestSetCheckedTogether(t *testing.T) {
	setSite(t)
	put1(t, "a1", M{"1": "a", "2": "z"})
	// one alone is refused, whatever the page sends
	for _, act := range []string{"check", "reveal"} {
		if c, _ := exCall(t, "POST", sbU+"a1/"+act, M{"v": 1, "draft": M{"1": "a", "2": "z"}}, false); c != 403 || rounds("a1") != 0 {
			t.Fatalf("%s of one exercise: %d, rounds %d", act, c, rounds("a1"))
		}
	}
	// not everything is written: nothing is marked, and the answer says what is missing
	c, o := setCheck(t, "n1", versions("a1"))
	if b, _ := json.Marshal(o["todo"]); c != 400 || string(b) != `["a2","a3"]` || rounds("a1") != 0 {
		t.Fatalf("half written: %d %v", c, o)
	}
	put1(t, "a2", M{"1": "zz"})
	put1(t, "a3", M{"1": "mes mots"})
	c, o = setCheck(t, "n1", versions("a1", "a2", "a3"), M{"sec": M{"a1": 40, "a2": 20}})
	if c != 200 || rounds("a1") != 1 || rounds("a2") != 1 || state("a1") != "open" || state("a2") != "open" || state("a3") != "closed" {
		t.Fatalf("first check: %d %v", c, o)
	}
	if r := exLoad("k1", "sb", "a1"); r.Rounds[0].Sec != 40 || r.Rounds[0].Res["1"].M != 1 || r.Rounds[0].Res["2"].M != 0 || r.SchemaVersion != recSchema {
		t.Errorf("a1: %+v", r)
	}
	// the model answer of a3 waits for the whole set
	if _, v := exCall(t, "GET", sbU+"a3", nil, false); v["ans"] != nil {
		t.Error("the model answer is there before the set is finished")
	}
	if raw, _ := json.Marshal(o); strings.Contains(string(raw), `"ans"`) || strings.Contains(string(raw), `"b"`) {
		t.Errorf("an answer left the server: %s", raw)
	}
	// all mistakes have to be changed; the same answer again is no correction
	put1(t, "a1", M{"2": "Z "})
	put1(t, "a2", M{"1": "c"})
	if c, o = setCheck(t, "n1", versions("a1", "a2", "a3")); c != 400 || fmt.Sprint(o["todo"]) != "[a1]" || rounds("a2") != 1 {
		t.Fatalf("not corrected: %d %v", c, o)
	}
	put1(t, "a1", M{"2": "y"})
	if c, o = setCheck(t, "n1", versions("a1", "a2", "a3")); c != 200 || rounds("a1") != 2 || rounds("a2") != 2 || state("a1") != "closed" || state("a2") != "closed" {
		t.Fatalf("second check: %d %v", c, o)
	}
	if x := exLoad("k1", "sb", "a1").Rounds; x[0].Res["2"].M != 0 || x[1].Res["1"].M != 1 {
		t.Errorf("the first marking stays: %+v", x)
	}
	if _, v := exCall(t, "GET", sbU+"a3", nil, false); v["ans"] == nil {
		t.Error("finished: the model answer is missing")
	}
	// finished once: one exercise can be done again and checked alone
	if c, _ = exCall(t, "POST", sbU+"a2/redo", M{}, false); c != 200 {
		t.Fatalf("redo %d", c)
	}
	if c, v := exCall(t, "POST", sbU+"a2/check", M{"v": exLoad("k1", "sb", "a2").V, "draft": M{"1": "c"}}, false); c != 200 || v["state"] != "closed" {
		t.Errorf("done again: %d %v", c, v)
	}
}

func TestSetDontKnow(t *testing.T) {
	setSite(t)
	if v := put1(t, "a1", M{"1": "a"}); fmt.Sprint(v["miss"]) != "1" || v["dk"] == true {
		t.Errorf("one gap is empty: %v", v)
	}
	if v := put1(t, "a1", M{"1": "a"}, M{"dk": true}); fmt.Sprint(v["miss"]) != "0" || v["dk"] != true {
		t.Errorf("I don't know: %v", v)
	}
	put1(t, "a2", M{}, M{"dk": true}) // nothing written at all
	put1(t, "a3", M{}, M{"dk": true})
	if c, o := setCheck(t, "n1", versions("a1", "a2", "a3")); c != 200 {
		t.Fatalf("check: %d %v", c, o)
	}
	r := exLoad("k1", "sb", "a1")
	if r.Rounds[0].Res["1"].M != 1 || r.Rounds[0].Res["2"].M != 0 || r.Rounds[0].Res["2"].Max != 1 {
		t.Errorf("counts as wrong: %+v", r.Rounds[0].Res)
	}
	f := asM(recAny(exFile("k1", "sb", "a1")))
	if rd := asM(asA(f["rounds"])[0]); rd["dk"] != true || f["dk"] != nil {
		t.Errorf("kept with the check, not after it: %v", f)
	}
	if rounds("a2") != 1 || state("a2") != "open" {
		t.Error("a2: checked with nothing written")
	}
	// it also ends the correction
	put1(t, "a1", M{}, M{"dk": true})
	put1(t, "a2", M{}, M{"dk": true})
	if c, o := setCheck(t, "n1", versions("a1", "a2", "a3")); c != 200 || state("a1") != "closed" || state("a2") != "closed" {
		t.Errorf("no correction: %d %v", c, o)
	}
}

func writeAll(t *testing.T) {
	t.Helper()
	put1(t, "a1", M{"1": "a", "2": "z"})
	put1(t, "a2", M{"1": "z"})
	put1(t, "a3", M{"1": "mots"})
}

// a power cut after some of the files: the same tap again finishes it, nothing is marked twice.
func TestSetPowerCut(t *testing.T) {
	for n := 1; n <= 5; n++ { // the note of what will be done, three records, the note again
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			setSite(t)
			writeAll(t)
			v, k := versions("a1", "a2", "a3"), 0
			t.Cleanup(func() { storeStep = func(step, f string) error { return nil } })
			storeStep = func(step, f string) error {
				if step == "write" {
					k++
				}
				if k >= n {
					return errors.New("power cut")
				}
				return nil
			}
			func() {
				defer func() { recover() }()
				setCheck(t, "n1", v, M{"sec": M{"a1": 40, "a2": 30}})
			}()
			storeStep = func(step, f string) error { return nil }
			_, o := exCall(t, "GET", "/api/ex?book=sb", nil, false)
			if half := len(asA(o["half"])); (half == 1) != (n > 1) {
				t.Errorf("the page is told: %v", o["half"])
			}
			if c, o := setCheck(t, "n1", versions("a1", "a2", "a3"), M{"sec": M{"a1": 40, "a2": 30}}); c != 200 {
				t.Fatalf("again: %d %v", c, o)
			}
			for _, id := range []string{"a1", "a2"} {
				if r := exLoad("k1", "sb", id); len(r.Rounds) != 1 || r.State != "open" || r.Rounds[0].Sec != map[string]int{"a1": 40, "a2": 30}[id] {
					t.Errorf("%s: %+v", id, r)
				}
			}
			if state("a3") != "closed" {
				t.Error("a3 not finished")
			}
			if _, o = exCall(t, "GET", "/api/ex?book=sb", nil, false); len(asA(o["half"])) != 0 {
				t.Errorf("still half: %v", o["half"])
			}
		})
	}
}

func TestSetTwoDevices(t *testing.T) {
	setSite(t)
	writeAll(t)
	old := versions("a1", "a2", "a3")
	put1(t, "a2", M{"1": "c"}) // the other device
	if c, o := setCheck(t, "n1", old); c != 409 || o["ex"] == nil || rounds("a1") != 0 || rounds("a2") != 0 {
		t.Fatalf("an old page: %d %v", c, o)
	}
	now := versions("a1", "a2", "a3")
	if c, _ := setCheck(t, "n1", now); c != 200 {
		t.Fatal(c)
	}
	if c, _ := setCheck(t, "n1", now); c != 409 || rounds("a1") != 1 || rounds("a2") != 1 { // tapped on both at the same moment
		t.Errorf("twice: %d, rounds %d %d", c, rounds("a1"), rounds("a2"))
	}
}

// what was checked one by one before stays, and is not asked for again
func TestSetHalfDoneBefore(t *testing.T) {
	setSite(t)
	old := &ExRec{ID: "a1", Book: "sb", V: 3, State: "closed", UpdatedAt: d1, Rounds: []ExRound{rnd(d1, 0, "10"), rnd(d1, 0, "10")}, SchemaVersion: 4}
	writeJ(exFile("k1", "sb", "a1"), old)
	writeJ(exFile("k1", "sb", "a2"), &ExRec{ID: "a2", Book: "sb", V: 2, State: "open", UpdatedAt: d1, Rounds: []ExRound{rnd(d1, 0, "0")}, SchemaVersion: 4})
	if _, v := exCall(t, "GET", sbU+"a1", nil, false); v["ans"] == nil {
		t.Error("the answers of an exercise that was finished before are gone")
	}
	if _, code := mediaFile(&Sess{Role: "kid", ID: "k1"}, "/media/sb/tr"); code != 200 {
		t.Errorf("what was open stays open: %d", code)
	}
	put1(t, "a3", M{"1": "mots"})
	if c, o := setCheck(t, "n1", versions("a1", "a2", "a3")); c != 400 || fmt.Sprint(o["todo"]) != "[a2]" {
		t.Fatalf("a2 waits for its correction: %d %v", c, o)
	}
	put1(t, "a2", M{"1": "c"})
	if c, o := setCheck(t, "n1", versions("a1", "a2", "a3")); c != 200 || rounds("a1") != 2 || rounds("a2") != 2 || state("a2") != "closed" || state("a3") != "closed" {
		t.Fatalf("%d %v", c, o)
	}
	if exLoad("k1", "sb", "a1").V != 3 {
		t.Error("the finished one was written again")
	}
}

func TestSetVideosWait(t *testing.T) {
	setSite(t)
	get := func(id string) int { _, c := mediaFile(&Sess{Role: "kid", ID: "k1"}, "/media/sb/"+id); return c }
	if c, _ := exCall(t, "POST", sbU+"w1/done", M{"v": 0, "draft": M{"x": "texte"}}, false); c != 200 {
		t.Fatalf("writing is finished alone: %d", c)
	}
	if get("rec") != 200 || get("video") != 403 || get("pdf") != 403 {
		t.Errorf("only the writing is done: %d %d %d", get("rec"), get("video"), get("pdf"))
	}
	writeAll(t)
	setCheck(t, "n1", versions("a1", "a2", "a3")) // a3 is finished now, the set is not
	if get("video") != 403 || get("tr") != 403 {
		t.Errorf("while correcting: %d %d", get("video"), get("tr"))
	}
	put1(t, "a1", M{"2": "y"})
	put1(t, "a2", M{"1": "y"})
	setCheck(t, "n1", versions("a1", "a2", "a3"))
	if get("video") != 200 || get("tr") != 200 || get("pdf") != 200 {
		t.Errorf("finished: %d %d %d", get("video"), get("tr"), get("pdf"))
	}
}

func TestSetWaitsForOther(t *testing.T) { // D-052
	setSite(t)
	const x4, x5 = "sb-livre-p89-4", "sb-livre-p89-5"
	if c, o := setCheck(t, x5, M{}); c != 400 || rounds(x5) != -1 {
		t.Fatalf("locked: %d %v", c, o)
	}
	put1(t, x4, M{"1": "x"})
	if c, _ := setCheck(t, "sb-livre-p89", versions(x4)); c != 200 || state(x4) != "closed" {
		t.Fatalf("p89-4 alone: %d %s", c, state(x4))
	}
	put1(t, x5, M{"1": "x"})
	if c, _ := setCheck(t, x5, versions(x5)); c != 200 || state(x5) != "closed" {
		t.Errorf("then p89-5: %d", c)
	}
}

func TestSetParentMarks(t *testing.T) {
	setSite(t)
	if c, _ := exCall(t, "PATCH", "/api/ex/settings?kid=k1", M{"check": "parent"}, true); c != 200 {
		t.Fatal(c)
	}
	writeAll(t)
	if c, o := setCheck(t, "n1", versions("a1", "a2", "a3")); c != 200 || rounds("a1") != 0 || !exLoad("k1", "sb", "a1").Ready || !exLoad("k1", "sb", "a3").Ready {
		t.Fatalf("handed in, not marked: %d %v", c, o)
	}
	for _, id := range []string{"a1", "a2"} {
		if c, _ := exCall(t, "POST", sbU+id+"/check?kid=k1", M{}, true); c != 200 || rounds(id) != 1 {
			t.Fatalf("the parent marks one by one: %d", c)
		}
	}
	// a3 still waits for the parent: the corrections can be handed in without it
	put1(t, "a1", M{"2": "b"})
	put1(t, "a2", M{"1": "c"})
	if c, o := setCheck(t, "n1", versions("a1", "a2", "a3")); c != 200 || !exLoad("k1", "sb", "a2").Ready {
		t.Errorf("corrections: %d %v", c, o)
	}
}

func TestSetRoles(t *testing.T) {
	setSite(t)
	writeAll(t)
	if c, _ := exCall(t, "POST", "/api/ex/set/sb/n1?kid=k1", M{"v": versions("a1", "a2", "a3")}, true); c != 403 || rounds("a1") != 0 {
		t.Errorf("a parent cannot hand in for a child: %d", c)
	}
	if c, _ := setCheck(t, "nope", M{}); c != 404 {
		t.Errorf("no such set: %d", c)
	}
	if c, _ := exCall(t, "GET", "/api/ex/set/sb/n1", nil, false); c != 405 {
		t.Errorf("GET: %d", c)
	}
	if c, _ := exCall(t, "PATCH", "/api/ex/settings", M{"sets": "off"}, false); c != 403 {
		t.Errorf("a child cannot switch it off: %d", c)
	}
}

// a parent can go back to one by one (the way before); the other setting stays as it is
func TestSetSwitchedOff(t *testing.T) {
	setSite(t)
	const s = "/api/ex/settings?kid=k1"
	exCall(t, "PATCH", s, M{"check": "parent"}, true)
	if c, o := exCall(t, "PATCH", s, M{"sets": "off"}, true); c != 200 || o["check"] != "parent" || o["sets"] != "off" {
		t.Fatalf("%d %v", c, o)
	}
	if _, o := exCall(t, "PATCH", s, M{"check": "self"}, true); o["check"] != "self" || o["sets"] != "off" {
		t.Fatalf("%v", o)
	}
	if c, _ := exCall(t, "PATCH", s, M{"sets": "maybe"}, true); c != 400 {
		t.Errorf("bad value: %d", c)
	}
	if _, o := exCall(t, "GET", "/api/ex?book=sb", nil, false); o["sets"] != nil {
		t.Errorf("no sets: %v", o["sets"])
	}
	if c, v := exCall(t, "POST", sbU+"a2/check", M{"v": 0, "draft": M{"1": "c"}}, false); c != 200 || v["ans"] == nil {
		t.Errorf("one by one: %d %v", c, v)
	}
	if _, c := mediaFile(&Sess{Role: "kid", ID: "k1"}, "/media/sb/video"); c != 200 {
		t.Errorf("the video as before: %d", c)
	}
}
