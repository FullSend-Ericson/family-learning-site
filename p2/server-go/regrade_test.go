// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// D-034: the new marking rules apply only to answers marked from now on. Old results are read as they were stored,
// and regrade only reports. Made-up children k1 and k2, no names.
// D-034 : les anciens résultats ne changent pas. D-034：旧结果不变，regrade 只报告。

func rgSite(t *testing.T) (snapshot func() string) {
	t.Helper()
	root := t.TempDir()
	oPUB, oPRIV, oDATA, oROOT, oUsers := PUB, PRIV, DATA, ROOT, users
	t.Cleanup(func() { PUB, PRIV, DATA, ROOT, users = oPUB, oPRIV, oDATA, oROOT, oUsers })
	ROOT, PUB, PRIV, DATA = root, filepath.Join(root, "public"), filepath.Join(root, "private"), filepath.Join(root, "data")
	users = &Users{Kids: []*Kid{{ID: "k1"}, {ID: "k2"}}}
	put := func(rel string, v any) {
		f := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(f), 0755)
		b, _ := json.Marshal(v)
		if err := os.WriteFile(f, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	// a maths book: 1.1 asks for cm, 1.2 is a set in degrees, 1.3 has no unit
	put("public/mathbooks/mb/book.json", M{"chapters": A{}})
	key := M{
		"1.1": M{"parts": A{M{"part": "", "mode": "auto", "fields": A{M{"fid": "x1", "kind": "num", "v": "12", "unit": "cm"}}}}},
		"1.2": M{"parts": A{M{"part": "", "mode": "auto", "fields": A{M{"fid": "x1", "kind": "set", "vs": A{"30", "60"}, "unit": "°"}}}}},
		"1.3": M{"parts": A{M{"part": "", "mode": "auto", "fields": A{M{"fid": "x1", "kind": "num", "v": "3.5", "unit": ""}}}}},
	}
	put("private/math/mb/keys.json", key)
	// old marking (rules before D-034): 12 s for cm was right, {30, 60} was wrong, 3,5 was wrong
	put("data/math/k1/mb.json", M{"attempts": A{M{"id": "a1", "set": "s1", "rounds": A{M{"at": "2026-12-01T10:00:00.000Z",
		"q":   M{"1.1": M{"st": "c", "res": M{"x1": true}, "kv": kvOf(key["1.1"])}, "1.2": M{"st": "w", "res": M{"x1": false}, "kv": kvOf(key["1.2"])}},
		"ans": M{"1.1": M{"x1": "12 s"}, "1.2": M{"x1": "{30, 60}"}}}}}},
		"problems": M{"1.3": M{"tries": A{M{"at": "2026-12-01T10:00:00.000Z", "ans": M{"x1": "3,5"}, "res": M{"x1": false}, "st": "w"}}}}})
	put("data/math/k2/mb.json", M{"attempts": A{M{"id": "a1", "set": "s1", "rounds": A{M{"at": "2026-12-02T10:00:00.000Z",
		"q":   M{"1.1": M{"st": "c", "res": M{"x1": true}, "kv": kvOf(key["1.1"])}},
		"ans": M{"1.1": M{"x1": "12cm"}}}}}}}) // the old rules refused 12cm (a unit stuck to the number); the stored result says right (a parent's mark)
	// a course book: exercise e1, item 1 is pick 2 with key BD
	put("public/books/fr1/meta.json", M{"id": "fr1", "format": "ex1"})
	put("private/keys/fr1.json", M{"t1": M{"key": M{"e1": [][]string{{"BD"}, {"est"}}},
		"spec": M{"e1": M{"items": A{M{"n": "1", "slots": A{1}, "pick": 2}, M{"n": "2", "slots": A{2}}}}}}})
	put("data/kids/k1/ex/fr1/e1.json", &ExRec{ID: "e1", Book: "fr1", State: "closed", UpdatedAt: "2026-12-01T10:00:00.000Z",
		Rounds: []ExRound{{At: "2026-12-01T10:00:00.000Z", Answers: map[string]string{"1": "bdc", "2": "est"},
			Res: map[string]ExRes{"1": {M: 2, Max: 2}, "2": {M: 1, Max: 1}}}}})
	return func() string { // every file of the run folder, to show that nothing is written
		var b strings.Builder
		filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
			if err == nil {
				c, _ := os.ReadFile(p)
				b.WriteString(p + " " + fi.ModTime().String() + " " + string(c) + "\n")
			}
			return nil
		})
		return b.String()
	}
}

func TestOldResultsStay(t *testing.T) {
	snap := rgSite(t)
	before := snap()
	// the new rules would judge these answers differently...
	key := asM(keysOf("mb")["1.1"])
	if _, st, _ := gradeQ(key, M{"x1": "12 s"}); st != "w" {
		t.Fatalf("12 s for a cm field must be wrong now, got %s", st)
	}
	if share, _ := markSlot([]string{"BD"}, "bdc", 2, false); share != .5 {
		t.Fatalf("bdc for BD must be 0.5 now, got %v", share)
	}
	// ...but the stored first results are read as they were: /api/math/state (load, kidAttempt), eff, the course report
	a := asM(asA(load("k1", "mb")["attempts"])[0])
	e := asM(asM(asA(a["rounds"])[0])["q"])["1.1"].(M)
	if jsStr(e["st"]) != "c" || asM(e["res"])["x1"] != true || !effIs(a, "1.1", 0, "c") {
		t.Errorf("maths: the stored first result changed: %v", e)
	}
	k := kidAttempt(a)
	if jsStr(asM(asM(asA(k["rounds"])[0])["q"])["1.1"].(M)["st"]) != "c" {
		t.Error("maths: /api/math/state shows another first result")
	}
	if p := asM(asA(asM(asM(load("k1", "mb")["problems"])["1.3"])["tries"])[0]); jsStr(p["st"]) != "w" {
		t.Errorf("maths problem: stored try changed: %v", p)
	}
	rows := frReport("k1")
	if len(rows) != 1 || asM(rows[0])["m"] != 3.0 || asM(rows[0])["ok"] != 2 {
		t.Errorf("course report: %v", rows)
	}
	r := knowLoad(exFile("k1", "fr1", "e1"))
	tt := exTests("fr1")["t1"]
	if s := r.score(tt.Key["e1"], tt.Spec["e1"]); s["first"] != 3.0 {
		t.Errorf("course score: first %v, want 3 (the stored 2 + 1)", s["first"])
	}
	// regrade reports and writes nothing
	var out bytes.Buffer
	regradeReport(&out, kidIDs(), "", true)
	t.Log("\n" + out.String())
	if snap() != before {
		t.Error("something was written while reading old results or running regrade")
	}
	got := map[string]string{} // "book|rule" -> "answers up down kids"
	book := ""
	for _, l := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(l, "book ") {
			book = strings.Fields(l)[1]
			book = strings.TrimSuffix(book, ":")
		}
		if f := strings.Fields(l); len(f) > 2 && f[0] == "rule" {
			i := strings.Index(l, "answers")
			got[book+"|"+f[1]] = strings.Join(strings.Fields(l[i-5:]), " ")
		}
	}
	for k, want := range map[string]string{
		"mb|1":  "1 answers up 1 down 0 Kid A 1",
		"mb|2":  "2 answers up 1 down 1 Kid A 1, Kid B 1",
		"mb|3":  "0 answers up 0 down 0",
		"mb|4":  "1 answers up 1 down 0 Kid A 1",
		"mb|5":  "0 answers up 0 down 0",
		"fr1|5": "1 answers up 0 down 1 Kid A 1",
		"fr1|1": "0 answers up 0 down 0",
	} {
		if got[k] != want {
			t.Errorf("regrade %s: %q, want %q", k, got[k], want)
		}
	}
	for _, want := range []string{"first result stays", "book mb: 4 answers looked at", "book fr1: 2 answers looked at",
		`Kid A  fr1 e1 round 1 slot 1  "bdc"  1 -> 0.5`, `Kid A  mb attempt a1 check 1 1.1 x1  "12 s"  1 -> 0`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("regrade output has no %q", want)
		}
	}
	var only bytes.Buffer
	regradeReport(&only, kidIDs(), "fr1", false)
	if strings.Contains(only.String(), "book mb") || strings.Contains(only.String(), `"bdc"`) {
		t.Errorf("regrade fr1 without -v: %s", only.String())
	}
}

// the rule given to a differing answer is the one that alone changes it
func TestRegradeRuleOf(t *testing.T) {
	cases := []struct {
		f     M
		given string
		rule  int
	}{
		{numU("3.5", ""), "3,5", 1},
		{numU("12", "cm"), "12 s", 2},
		{numU("5", ""), "5.", 3},
		{set("2", "3"), "{2, 3}", 4},
		{set("2", "3"), "{2, 3}.", 0}, // needs rules 3 and 4 together
		{numU("5", ""), "5", 0},       // no change
	}
	for _, c := range cases {
		if _, _, r := rgField(c.f, c.given); r != c.rule {
			t.Errorf("%q: rule %d, want %d", c.given, r, c.rule)
		}
	}
}
