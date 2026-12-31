// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Phase 3, French writing (docs/plan-3e.md): the program counts and caps, the AI only suggests, the child sees nothing before the parent has confirmed.

func esPts(a, b, c, d, e int) map[string]int {
	return map[string]int{"task": a, "coherence": b, "socio": c, "lexis": d, "grammar": e}
}

func TestEssayWords(t *testing.T) {
	for s, want := range map[string]int{
		"": 0, "  \n ": 0, "Bonjour": 1,
		"Un bon sujet":           3,
		"c'est-à-dire":           1, // official rule: a word stands between two spaces
		"Je n'ai pas vu l'école": 5,
		"Bonjour ! Ça va ? Oui : très « bien »": 6, // a sign alone is no word
		"Il a 12 ans.\nElle aussi…":             6,
	} {
		if n := essayWords(s); n != want {
			t.Errorf("%q: %d words, want %d", s, n, want)
		}
	}
}

func TestEssayNeed(t *testing.T) {
	for _, x := range []struct {
		inst string
		w    M
		want int
	}{
		{"Écrivez une lettre. (250 mots minimum)", M{"min": 250.0}, 250},
		{"Racontez un voyage. (environ 300 mots)", nil, 300},
		{"Réagissez. (70 mots environ)", nil, 70},
		{"Écris trois messages. (30 à 40 mots par message)", nil, 30},
		{"Racontez. (70 mots)", nil, 70},
		{"Rédigez au passé. (70 mots maximum)", M{"max": 70.0}, 0}, // a limit above asks for no length
		{"Raccourcis le texte : 250 mots maximum.", nil, 0},
		{"Emploie 10 mots ou expressions de la page.", nil, 0},
		{"Emploie 10 mots de ta liste", nil, 0},
		{"Raconte un souvenir.", nil, 0},
	} {
		if n := essayNeed(M{"inst": x.inst, "words": x.w}); n != x.want {
			t.Errorf("%q: %d, want %d", x.inst, n, x.want)
		}
	}
}

// The official table of the DELF B2 (grid of the written production, "Anomalies").
func TestEssayRules(t *testing.T) {
	top := esPts(5, 5, 5, 5, 5)
	for _, x := range []struct {
		name         string
		in           map[string]int
		words, need  int
		theme, genre bool
		want         map[string]int
		why          string
	}{
		{"nothing to say", top, 260, 250, false, false, top, ""},
		{"no words", top, 0, 0, false, false, esPts(0, 0, 0, 0, 0), "blank"},
		{"124 words of 250", top, 124, 250, false, false, esPts(0, 0, 0, 0, 0), "short"},
		{"125 words of 250", top, 125, 250, false, false, top, ""},
		{"34 words of 70", top, 34, 70, false, false, esPts(0, 0, 0, 0, 0), "short"},
		{"35 words of 70", top, 35, 70, false, false, top, ""},
		{"no length asked", top, 4, 0, false, false, top, ""},
		{"another theme", top, 260, 250, true, false, esPts(3, 5, 5, 3, 5), "theme"},
		{"another theme, low", esPts(1, 1, 1, 1, 1), 260, 250, true, false, esPts(1, 1, 1, 1, 1), "theme"},
		{"another genre", top, 260, 250, false, true, esPts(1, 1, 5, 5, 5), "genre"},
		{"nothing of the task", top, 260, 250, true, true, esPts(0, 0, 0, 1, 1), "off"},
		{"short comes first", top, 90, 250, true, true, esPts(0, 0, 0, 0, 0), "short"},
	} {
		got, why := essayRules(x.in, x.words, x.need, x.theme, x.genre)
		if why != x.why || jsStr(essaySum(got)) != jsStr(essaySum(x.want)) {
			t.Errorf("%s: %v %q, want %v %q", x.name, got, why, x.want, x.why)
		}
		for k, v := range x.want {
			if got[k] != v {
				t.Errorf("%s: %s is %d, want %d", x.name, k, got[k], v)
			}
		}
	}
	if top["task"] != 5 {
		t.Error("the marks that came in were changed")
	}
}

const esText = "Madame la Directrice,\nJe vous écris au sujet du banc de l’amitié. Je pense que c’est une bonne idée, car les élèves est parfois seuls."

func esTri(s string) M { return M{"zh": "中" + s, "en": "en " + s, "fr": "fr " + s} }

func esDoc() M {
	c := M{}
	for _, k := range essayCrit {
		c[k] = M{"score": 3.0, "quotes": A{"Je pense que c'est une bonne idée"}, "why": esTri(k)} // another apostrophe than in the text
	}
	return M{"offTheme": false, "offGenre": false, "noScore": false, "crit": c, "comment": esTri("comment"),
		"needs": A{M{"need": "écrire à la directrice", "st": "yes", "proof": "Madame la Directrice"}},
		"fixes": A{M{"from": "les élèves est", "to": "les élèves sont", "why": esTri("agreement")}}}
}

func TestEssayCheck(t *testing.T) {
	if bad := essayCheck(esDoc(), esText, true); len(bad) != 0 {
		t.Fatalf("a good one is refused: %v", bad)
	}
	crit := func(d M, k string) M { return asM(asM(d["crit"])[k]) }
	for name, x := range map[string]struct {
		f    func(M)
		says string
	}{
		"a score between":         {func(d M) { crit(d, "task")["score"] = 2.0 }, "task"},
		"a score too high":        {func(d M) { crit(d, "lexis")["score"] = 6.0 }, "lexis"},
		"a score as text":         {func(d M) { crit(d, "lexis")["score"] = "3" }, "lexis"},
		"no score":                {func(d M) { delete(asM(d["crit"]), "socio") }, "socio"},
		"no quotation":            {func(d M) { crit(d, "socio")["quotes"] = A{} }, "quot"},
		"an invented quotation":   {func(d M) { crit(d, "grammar")["quotes"] = A{"Je suis un élève"} }, "quot"},
		"no reason in French":     {func(d M) { delete(asM(crit(d, "grammar")["why"]), "fr") }, "fr"},
		"no comment in Chinese":   {func(d M) { asM(d["comment"])["zh"] = " " }, "zh"},
		"a correction of nothing": {func(d M) { asM(asA(d["fixes"])[0])["from"] = "les chats est" }, "correction"},
		"a correction to nothing": {func(d M) { asM(asA(d["fixes"])[0])["to"] = "les élèves est" }, "correction"},
		"theme not said":          {func(d M) { delete(d, "offTheme") }, "offTheme"},
		"DELF without a score":    {func(d M) { d["noScore"] = true }, "noScore"},
	} {
		d := esDoc()
		x.f(d)
		if bad := strings.Join(essayCheck(d, esText, true), "; "); !strings.Contains(bad, x.says) {
			t.Errorf("%s: %q does not say %q", name, bad, x.says)
		}
	}
	d := esDoc() // single sentences in class: no grid, only the comment and the corrections
	d["noScore"] = true
	delete(d, "crit")
	if bad := essayCheck(d, esText, false); len(bad) != 0 {
		t.Errorf("class work without a score: %v", bad)
	}
}

/* ---------- the whole way ---------- */

func esSite(t *testing.T) (pass string) {
	t.Helper()
	fillKid(t)
	old := wakeGo
	wakeGo = func(func()) {}
	t.Cleanup(func() { wakeGo = old })
	_, o := apiCall(t, agentAdmin, "POST", "/api/agent/pass", M{}, true)
	pass = jsStr(o["pass"])
	putEx(&ExRec{ID: "e5", State: "closed", V: 3, UpdatedAt: d3, Draft: map[string]string{"x": esText}})
	return
}
func esRun(t *testing.T, ids ...any) (int, M) {
	t.Helper()
	return apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": "essay", "ids": A(ids), "ai": "claude", "effort": "high"}, true)
}
func esJobs(t *testing.T, pass string) A {
	t.Helper()
	_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	return asA(o["essays"])
}
func esSend(t *testing.T, pass string, key any, d M, final bool) (int, M) {
	t.Helper()
	return arProgram(t, pass, "POST", "/api/agent/essay", M{"kid": "k1", "book": "fb", "id": "e5", "key": key, "essay": d, "final": final})
}
func esGet(t *testing.T, parent bool) M {
	t.Helper()
	_, o := exCall(t, "GET", "/api/ex/fb/e5?kid=k1", nil, parent)
	return asM(o["essay"])
}
func esGive(t *testing.T, key any, pts any, parent bool) int {
	t.Helper()
	c, _ := exCall(t, "POST", "/api/ex/essay?kid=k1", M{"book": "fb", "id": "e5", "key": key, "pts": pts, "comment": esTri("mine")}, parent)
	return c
}

func TestEssayWay(t *testing.T) {
	pass := esSite(t)
	file := exFile("k1", "fb", "e5")
	before, _ := os.ReadFile(file)
	if x := esGet(t, true); x["st"] != "none" || x["words"] != 25.0 {
		t.Fatalf("before: %v", x)
	}
	if c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": "essay", "ids": A{"fb|e5"}}, false); c != 403 {
		t.Errorf("a child starts the AI: %d", c)
	}
	if c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": "essay", "ids": A{"fb|e5"}, "ai": "gemini"}, true); c != 409 {
		t.Errorf("only Claude gets the official documents: %d", c)
	}
	for _, id := range []string{"fb|e2", "fb|nothing", "xx|e5", "e5", "../fb|e5"} { // no writing, not there
		if c, _ := esRun(t, id); c != 400 {
			t.Errorf("%s: %d", id, c)
		}
	}
	if c, o := esRun(t, "fb|e5"); c != 200 || o["n"] != 1.0 {
		t.Fatalf("order: %d %v", c, o)
	}
	j := esJobs(t, pass)
	if len(j) != 1 {
		t.Fatalf("jobs: %v", j)
	}
	x := asM(j[0])
	if x["text"] != esText || x["words"] != 25.0 || x["version"] != "junior" || x["effort"] != "high" || x["name"] != nil {
		t.Errorf("job: %v", x)
	}
	if x := esGet(t, true); x["st"] != "queued" {
		t.Errorf("queued: %v", x["st"])
	}
	d := esDoc()
	asM(asM(d["crit"])["task"])["score"] = 2.0
	if c, o := esSend(t, pass, x["key"], d, false); c != 200 || len(asA(o["bad"])) != 1 {
		t.Errorf("a bad one: %d %v", c, o)
	}
	if len(esJobs(t, pass)) != 1 {
		t.Error("it may be written again")
	}
	if c, _ := esSend(t, pass, "another", esDoc(), false); c != 409 {
		t.Errorf("for another text: %d", c)
	}
	if c, _ := esSend(t, "wrong", x["key"], esDoc(), false); c != 401 {
		t.Errorf("without the pass: %d", c)
	}
	if c, o := esSend(t, pass, x["key"], esDoc(), false); c != 200 || len(asA(o["bad"])) != 0 {
		t.Fatalf("a good one: %d %v", c, o)
	}
	if len(esJobs(t, pass)) != 0 {
		t.Error("done, still in the queue")
	}
	// the parent sees it, the child nothing of it
	p := esGet(t, true)
	if p["st"] != "sug" || asM(p["sug"])["total"] != 15.0 || p["delf"] != false {
		t.Errorf("suggestion: %v", p)
	}
	if k := esGet(t, false); k["st"] != "wait" || len(k) != 1 {
		t.Errorf("the child sees before the parent has confirmed: %v", k)
	}
	if q := queue(t); !strings.Contains(q, "fr e5 mark") {
		t.Errorf("it waits for the parent now: %s", q)
	}
	after, _ := os.ReadFile(file)
	if string(after) != string(before) {
		t.Error("the record of the child was changed by the AI")
	}
	// confirming
	if c := esGive(t, x["key"], esPts(3, 3, 5, 1, 1), false); c != 403 {
		t.Errorf("a child confirms: %d", c)
	}
	if c := esGive(t, "another", esPts(3, 3, 5, 1, 1), true); c != 409 {
		t.Errorf("another text on the screen: %d", c)
	}
	if c := esGive(t, x["key"], esPts(3, 3, 4, 1, 1), true); c != 400 {
		t.Errorf("4 is no mark of the grid: %d", c)
	}
	if c := esGive(t, x["key"], esPts(3, 3, 5, 1, 1), true); c != 200 {
		t.Fatalf("confirm: %d", c)
	}
	k := esGet(t, false)
	if k["st"] != "done" || k["total"] != 13.0 || asM(k["pts"])["socio"] != 5.0 || k["sug"] != nil || asM(asM(k["crit"])["task"])["quotes"] == nil {
		t.Errorf("the child after it: %v", k)
	}
	if r := exLoad("k1", "fb", "e5"); r.Comment == nil || r.Comment.Fr != "fr mine" || r.V != 3 || r.Draft["x"] != esText {
		t.Errorf("comment and record: %+v", r)
	}
	if q := queue(t); !strings.Contains(q, "fr e5 done") {
		t.Errorf("done: %s", q)
	}
	rec := readM(essayFile("k1", "fb", "e5"))
	if jsNumOr0(rec["schemaVersion"]) != recSchema || rec["subject"] != "french" {
		t.Errorf("record: %v", rec)
	}
	// written once more: the old mark does not count for the new text and stays the first
	if c, _ := exCall(t, "POST", "/api/ex/fb/e5/redo", M{"v": 3}, false); c != 200 {
		t.Fatalf("redo: %d", c)
	}
	if k := esGet(t, false); k["st"] != nil && k["total"] != nil {
		t.Errorf("a new text begins without a mark: %v", k)
	}
	r := exLoad("k1", "fb", "e5")
	r.Draft["x"], r.State = "Un autre texte.", "closed"
	putEx(r)
	if k := esGet(t, false); k["st"] != "wait" || k["first"] != 13.0 {
		t.Errorf("the second text waits, the first mark is still known: %v", k)
	}
	esRun(t, "fb|e5")
	x = asM(esJobs(t, pass)[0])
	d = esDoc()
	for _, c := range asM(d["crit"]) {
		asM(c)["quotes"], asM(c)["score"] = A{"autre texte"}, 5.0
	}
	d["needs"], d["fixes"] = A{}, A{}
	if _, o := esSend(t, pass, x["key"], d, false); len(asA(o["bad"])) != 0 {
		t.Fatal(o)
	}
	esGive(t, x["key"], esPts(5, 5, 5, 5, 5), true)
	if k := esGet(t, false); k["total"] != 25.0 || k["first"] != 13.0 {
		t.Errorf("the first mark is the score: %v", k)
	}
}

func TestEssayStale(t *testing.T) {
	pass := esSite(t)
	esRun(t, "fb|e5")
	key := asM(esJobs(t, pass)[0])["key"]
	putEx(&ExRec{ID: "e5", State: "closed", V: 5, UpdatedAt: d3, Draft: map[string]string{"x": "Un autre texte."}})
	if c, _ := esSend(t, pass, key, esDoc(), false); c != 409 {
		t.Errorf("the text was changed while the AI worked: %d", c)
	}
	if len(esJobs(t, pass)) != 0 {
		t.Error("the old order is still there")
	}
	if x := esGet(t, true); x["st"] != "none" {
		t.Errorf("state: %v", x)
	}
}

func TestEssayFails(t *testing.T) {
	pass := esSite(t)
	esRun(t, "fb|e5")
	key := asM(esJobs(t, pass)[0])["key"]
	d := esDoc()
	delete(d, "comment")
	if _, o := esSend(t, pass, key, d, true); len(asA(o["bad"])) == 0 || len(esJobs(t, pass)) != 0 {
		t.Error("the second version is the last one")
	}
	if x := esGet(t, true); x["st"] != "fail" || x["why"] == nil {
		t.Errorf("state: %v", x)
	}
	if c := esGive(t, key, esPts(1, 1, 1, 1, 1), true); c != 200 { // the parent can mark it alone
		t.Errorf("without a suggestion: %d", c)
	}
	esRun(t, "fb|e5") // asked again
	for i := 0; i < runTries; i++ {
		arProgram(t, pass, "POST", "/api/agent/essay", M{"kid": "k1", "book": "fb", "id": "e5", "key": key, "fail": "x"})
	}
	if len(esJobs(t, pass)) != 0 {
		t.Error("tried for ever")
	}
	_, o := apiCall(t, agentAdmin, "GET", "/api/agent/run?kid=k1", nil, true)
	if o["left"] != 0.0 {
		t.Errorf("run: %v", o)
	}
	if x := esGet(t, true); x["total"] != 5.0 {
		t.Errorf("the mark of the parent stays when the AI is asked again: %v", x)
	}
}

// 25 words of 250: the program gives 0, whatever the AI says.
func TestEssayTooShort(t *testing.T) {
	pass := esSite(t)
	f := filepath.Join(PUB, "books", "fb", "book.js")
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(b), `"type":"writing"`, `"type":"writing","section":"DELF B2 - Production écrite (25 points)","words":{"min":250},"docs":["pages/p1.jpg","../../../etc/passwd"]`, 1)
	if s == string(b) {
		t.Fatal("no writing in the book of the test")
	}
	os.WriteFile(f, []byte(s+"\n"), 0644)
	esRun(t, "fb|e5")
	x := asM(esJobs(t, pass)[0])
	if x["delf"] != true || x["need"] != 250.0 || len(asA(x["pages"])) != 1 {
		t.Fatalf("job: %v", x)
	}
	if c, o := esSend(t, pass, x["key"], esDoc(), false); c != 200 || len(asA(o["bad"])) != 0 {
		t.Fatalf("handing in: %d %v", c, o)
	}
	g := asM(esGet(t, true)["sug"])
	if g["total"] != 0.0 || g["rule"] != "short" || asM(g["raw"])["task"] != 3.0 {
		t.Errorf("suggestion: %v", g)
	}
	exCall(t, "PATCH", "/api/ex/settings?kid=k1", M{"delf": "adult"}, true)
	esRun(t, "fb|e5")
	if x := asM(esJobs(t, pass)[0]); x["version"] != "adult" {
		t.Errorf("version: %v", x["version"])
	}
	if c, _ := exCall(t, "PATCH", "/api/ex/settings?kid=k1", M{"delf": "prim"}, true); c != 400 {
		t.Errorf("another version: %d", c)
	}
}
