// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Phase 2 of the French grammar books (docs/french-grammar-needs.md): whole answer sets, words marked in a text, answers a parent confirms, the level of a book.

// a made-up sentence: "Hier nous avons … joué … joué" or "Demain nous allons … jouer … jouer", never mixed
func waysSample() (*ExSpec, [][]string) {
	spec := &ExSpec{Items: []ExItem{{N: "19", Slots: []int{1, 2, 3, 4}}, {N: "20", Slots: []int{5}}},
		Sets: []ExWays{{Slots: []int{1, 2, 3, 4}, Ways: [][][]string{{{"Hier"}, {"avons"}, {"joué", "couru"}, {"joué"}}, {{"Demain"}, {"allons"}, {"jouer"}, {"jouer"}}}}}}
	return spec, [][]string{{"Hier", "Demain"}, {"avons", "allons"}, {"joué", "couru", "jouer"}, {"joué", "jouer"}, {"aux"}}
}

func ans(l ...string) map[string]string {
	o := map[string]string{}
	for i, s := range l {
		if s != "" {
			o[string(rune('1'+i))] = s
		}
	}
	return o
}

func marks(rd ExRound) string {
	s := ""
	for _, k := range []string{"1", "2", "3", "4", "5"} {
		if x := rd.Res[k]; x.Max > 0 && x.M >= x.Max {
			s += "+"
		} else {
			s += "-"
		}
	}
	return s
}

func TestWholeAnswerSets(t *testing.T) {
	for _, c := range []struct {
		name string
		in   map[string]string
		want string
	}{
		{"the first set", ans("Hier", "avons", "joué", "joué", "aux"), "+++++"},
		{"the second set", ans("demain", "allons", "jouer", "jouer", "aux"), "+++++"},
		{"another way inside a set", ans("Hier", "avons", "couru", "joué", "x"), "++++-"},
		{"mixed: the nearer set counts", ans("Hier", "allons", "jouer", "jouer", "aux"), "-++++"},
		{"half and half: the first set of the book", ans("Hier", "avons", "jouer", "jouer", ""), "++---"},
		{"nothing written", ans(), "-----"},
		{"only one gap", ans("", "allons"), "-+---"},
	} {
		spec, key := waysSample()
		r := exNew("bk", "e1")
		r.Rounds = []ExRound{{Answers: c.in}}
		r.markRound(0, key, spec)
		if got := marks(r.Rounds[0]); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// What was right in the first check is locked for the child: the second check must not turn it into a mistake.
func TestWholeAnswerSetStays(t *testing.T) {
	spec, key := waysSample()
	r := exNew("bk", "e1")
	r.Rounds = []ExRound{{Answers: ans("Hier", "", "", "", "aux")}, {Answers: ans("Hier", "allons", "jouer", "jouer", "aux")}}
	r.markRound(0, key, spec)
	r.markRound(1, key, spec)
	if a, b := marks(r.Rounds[0]), marks(r.Rounds[1]); a != "+---+" || b != "+---+" {
		t.Errorf("first %s, second %s", a, b)
	}
	if got := spec.near(key, r.Rounds[1].Answers, r.Rounds[0].Res); !reflect.DeepEqual(got[:2], [][]string{{"Hier"}, {"avons"}}) || got[4][0] != "aux" {
		t.Errorf("the answers shown must be those of one set: %v", got)
	}
	if key[0][1] != "Demain" {
		t.Error("the answers of the book were changed")
	}
}

// A long text: what the child marked is not cut off at the length of a normal answer.
func TestMarkedWordsAreKept(t *testing.T) {
	setSite(t)
	f := filepath.Join(PRIV, "keys", "sb.json")
	b, _ := os.ReadFile(f)
	m := M{}
	json.Unmarshal(b, &m)
	asM(asA(asM(asM(asM(m["t1"])["spec"])["a2"])["items"])[0])["tap"] = A{A{1}, A{90}}
	b, _ = json.Marshal(m)
	os.WriteFile(f, b, 0644)
	exBooks = map[string]*exCache{}
	in := "#1 mot " + strings.Repeat("mot ", 200) + "#90 mot"
	put1(t, "a2", M{"1": in})
	if got := exLoad("k1", "sb", "a2").Draft["1"]; got != in {
		t.Errorf("%d signs kept of %d", len(got), len(in))
	}
}

// Words marked in a text: share = max(0, places found - other words) / places; a word of "opt" counts neither way.
func TestMarkedWords(t *testing.T) {
	spec := &ExSpec{Items: []ExItem{{N: "1", Slots: []int{1}, Pts: 3, Tap: [][]int{{2, 3}, {7}, {9, 10, 11}}, Opt: []int{5}}}}
	key := [][]string{{"de la · du · ne plus"}}
	for _, c := range []struct {
		in   string
		m    float64
		name string
	}{
		{"#2 mot #3 mot #7 mot #9 mot #10 mot #11 mot", 3, "all"}, {"#3 mot #7 mot #10 mot", 3, "one word of each place is enough"}, {"#2 mot #3 mot", 1, "one place"}, {"#2 mot #3 mot #7 mot #9 mot #5 mot", 3, "the word that is left open"},
		{"#2 mot #3 mot #7 mot #9 mot #1 mot", 2, "one word too many"}, {"#0 mot #1 mot #4 mot #6 mot", 0, "never below 0"}, {"", 0, "nothing"}, {"#2 mot #2 mot #2 mot #7 mot", 2, "twice the same"}, {"a #7 mot -3", 1, "nonsense is ignored"}, {"#7 1930 12", 1, "a number in the text is no place"},
	} {
		r := exNew("bk", "e1")
		r.Rounds = []ExRound{{Answers: map[string]string{"1": c.in}}}
		r.markRound(0, key, spec)
		if x := r.Rounds[0].Res["1"]; x.M != c.m || x.Max != 3 || x.Note != "" {
			t.Errorf("%s: %+v, want %v", c.name, x, c.m)
		}
	}
}

/* ---------- answers a parent confirms or changes ---------- */

const ansU = "/api/ex/answers"

func ansSite(t *testing.T) {
	t.Helper()
	setSite(t)
	f := filepath.Join(PRIV, "keys", "sb.json")
	b, _ := os.ReadFile(f)
	m := M{}
	json.Unmarshal(b, &m)
	x := asM(m["t1"])
	asM(x["info"])["a1"] = M{"check": "ai", "items": M{"1": M{"mark": "auto"}, "2": M{"mark": "auto"}}}
	asM(x["info"])["a3"] = M{"check": "ai", "items": M{"1": M{"mark": "self", "model": "Respire !"}}}
	asM(asA(asM(asM(x["spec"])["a2"])["items"])[0])["opts"] = "AB"
	asM(x["info"])["a2"] = M{"check": "ask"}
	b, _ = json.Marshal(m)
	os.WriteFile(f, b, 0644)
	exBooks = map[string]*exCache{}
}
func giveAns(t *testing.T, id string, b M) (int, M) {
	t.Helper()
	b["book"], b["id"] = "sb", id
	return exCall(t, "POST", ansU, b, true)
}
func keyNow(id string) [][]string { return exFind(exTests("sb"), id).Key[id] }

func TestAnswersByParent(t *testing.T) {
	ansSite(t)
	if c, _ := exCall(t, "POST", ansU, M{"book": "sb", "id": "a1", "ok": true}, false); c != 403 {
		t.Errorf("a child: %d", c)
	}
	if c, _ := exCall(t, "GET", ansU, nil, false); c != 403 {
		t.Errorf("a child sees the list: %d", c)
	}
	if c, _ := exCall(t, "PUT", ansU, M{}, true); c != 405 {
		t.Errorf("PUT: %d", c)
	}
	for _, x := range [][2]string{{"sb", "nope"}, {"../x", "a1"}, {"nope", "a1"}, {"", ""}} {
		if c, _ := exCall(t, "POST", ansU, M{"book": x[0], "id": x[1], "ok": true}, true); c != 404 {
			t.Errorf("%v: %d", x, c)
		}
	}
	open := func() (l string) {
		_, o := exCall(t, "GET", ansU, nil, true)
		for _, v := range asA(o["list"]) {
			x := asM(v)
			if x["checked"] == nil {
				l += jsStr(x["id"]) + " "
			}
		}
		return
	}
	if l := open(); l != "a1 a2 a3 " {
		t.Errorf("waiting: %q", l)
	}
	for name, x := range map[string]struct {
		id string
		b  M
	}{
		"an answer of the book, nothing to confirm": {"p12-1", M{"ok": true}},
		"empty answer":               {"a1", M{"ok": true, "key": M{"1": A{" "}}}},
		"no such gap":                {"a1", M{"ok": true, "key": M{"9": A{"x"}}}},
		"a model for a gap":          {"a1", M{"ok": true, "models": M{"1": "x"}}},
		"a letter that is no choice": {"a2", M{"ok": true, "key": M{"1": A{"C"}}}},
		"a gap for a model":          {"a3", M{"ok": true, "key": M{"1": A{"x"}}}},
		"neither yes nor back":       {"a1", M{"key": M{"1": A{"x"}}}},
	} {
		id := x.id
		if id == "p12-1" {
			id = "sb-livre-p12-1"
		}
		if c, o := giveAns(t, id, x.b); c != 400 {
			t.Errorf("%s: %d %v", name, c, o)
		}
	}
	if len(readM(answersFile("sb"))) != 0 {
		t.Fatal("a refused change was written")
	}
	// changed: the marking uses it at once, an attempt made before keeps its mark
	put1(t, "a1", M{"1": "a", "2": "z"})
	r := exLoad("k1", "sb", "a1")
	r.check(ans("a", "z"), nil, keyNow("a1"), exFind(exTests("sb"), "a1").Spec["a1"], nil)
	exSave("k1", r)
	kv := r.Rounds[0].KV
	c, o := giveAns(t, "a1", M{"ok": true, "key": M{"2": A{"z", " b "}}})
	if c != 200 || !reflect.DeepEqual(keyNow("a1"), [][]string{{"a"}, {"z", "b"}}) {
		t.Fatalf("%d %v key %v", c, o, keyNow("a1"))
	}
	if g := asM(asA(o["gaps"])[1]); o["checked"] == nil || !reflect.DeepEqual(g["key"], A{"z", "b"}) || !reflect.DeepEqual(g["book"], A{"b"}) || asM(asA(o["gaps"])[0])["book"] != nil {
		t.Errorf("the page does not see it: %v", o)
	}
	if l := open(); l != "a2 a3 " {
		t.Errorf("waiting after one is confirmed: %q", l)
	}
	r = exLoad("k1", "sb", "a1")
	if x := r.Rounds[0]; x.Res["2"].M != 0 || x.KV != kv || kvOf(keyNow("a1")) == kv {
		t.Errorf("an old mark changed: %+v", x)
	}
	f := readM(answersFile("sb"))
	if f["schemaVersion"] == nil || f["subject"] != "french" || asM(asM(f["ex"])["a1"])["at"] == nil {
		t.Errorf("record %v", f)
	}
	// confirmed without a change, and a changed model
	if c, _ := giveAns(t, "a2", M{"ok": true}); c != 200 || keyNow("a2")[0][0] != "c" {
		t.Errorf("confirm: %d %v", c, keyNow("a2"))
	}
	if c, o := giveAns(t, "a3", M{"ok": true, "models": M{"1": "Respire bien !"}}); c != 200 || asM(asA(o["models"])[0])["model"] != "Respire bien !" || asM(asA(o["models"])[0])["book"] != "Respire !" {
		t.Errorf("model: %d %v", c, o)
	}
	// back to the book
	if c, _ := giveAns(t, "a1", M{"undo": true}); c != 200 || !reflect.DeepEqual(keyNow("a1"), [][]string{{"a"}, {"b"}}) {
		t.Errorf("undo: %d %v", c, keyNow("a1"))
	}
	if n := len(asA(readM(answersFile("sb"))["log"])); n != 4 {
		t.Errorf("%d entries in the list of decisions, want 4", n)
	}
}

// A new version of the book with another answer in this place: the decision of the parent does not cover it, the parent is asked again.
func TestAnswersOfAnotherVersion(t *testing.T) {
	ansSite(t)
	giveAns(t, "a1", M{"ok": true, "key": M{"2": A{"z"}}})
	f := filepath.Join(PRIV, "keys", "sb.json")
	b, _ := os.ReadFile(f)
	m := M{}
	json.Unmarshal(b, &m)
	asM(asM(m["t1"])["key"])["a1"] = A{A{"a"}, A{"new"}}
	b, _ = json.Marshal(m)
	os.WriteFile(f, b, 0644)
	if k := keyNow("a1"); k[1][0] != "new" {
		t.Errorf("key %v", k)
	}
	put1(t, "a1", M{"1": "a"})
	_, o := exCall(t, "GET", sbU+"a1?kid=k1", nil, true)
	if in := asM(asM(o["ans"])["info"]); in["checked"] != nil || in["again"] != true {
		t.Errorf("info %v", in)
	}
	// the file cannot be read: nothing is guessed and nothing overwritten
	os.WriteFile(answersFile("sb"), []byte("{"), 0644)
	func() {
		defer func() {
			if _, ok := recover().(damaged); !ok { // the server answers 500 (main.go)
				t.Error("a damaged file did not stop the request")
			}
		}()
		giveAns(t, "a1", M{"ok": true})
	}()
	if b, _ := os.ReadFile(answersFile("sb")); string(b) != "{" {
		t.Error("a damaged file was overwritten")
	}
}

func TestEssayLevel(t *testing.T) {
	setSite(t)
	f := filepath.Join(PUB, "books", "sb", "meta.json")
	for want, m := range map[string]M{"A2-B1": {"level": "A2-B1"}, "": {}} {
		m["id"], m["title"], m["format"], m["course"], m["subject"] = "sb", "Set Book "+want, "ex1", true, "fr"
		b, _ := json.Marshal(m)
		os.WriteFile(f, b, 0644)
		if got := essayLevel("sb"); got != want {
			t.Errorf("level %q, want %q", got, want)
		}
	}
}
