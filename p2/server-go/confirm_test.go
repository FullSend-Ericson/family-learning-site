// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"errors"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"testing"
)

// Step 1a, point 3: a confirmation writes three files. Broken off after any of them and done again, the result is the same as without the break.

var cfBook = &kBook{tags: map[string]M{"m.1": {"parent": "m.c", "n": "1"}, "m.2": {"parent": "m.c", "n": "2"}}}

// cfSite: 1.1 waits for a mark, 1.2 is wrong and has its answer analysed, 1.3 waits too and gets "right".
func cfSite(t *testing.T) (failAt func(string)) {
	t.Helper()
	oPUB := PUB
	t.Cleanup(func() { PUB = oPUB })
	storeRig(t)
	PUB = filepath.Join(DATA, "pub")
	writeJ(filepath.Join(PUB, "mathbooks", "cb", "book.json"), M{"chapters": A{M{"n": 1, "sets": A{M{"id": "s1", "qids": A{"1.1", "1.2", "1.3"}}}}}})
	q := func(st string) M { return M{"st": st, "res": M{}, "at": "2026-12-01T10:00:00.000Z", "kv": "00ff00ff"} }
	save("k1", "cb", M{"attempts": A{M{"id": "a1", "set": "s1", "createdAt": "2026-12-01T09:00:00.000Z", "marks": M{},
		"rounds": A{M{"at": "2026-12-01T10:00:00.000Z", "q": M{"1.1": q("pending"), "1.2": q("w"), "1.3": q("pending")}, "ans": M{"1.2": M{"x": "7"}}}}}}})
	sug := func(vd, typ, pt string) M {
		return M{"verdict": vd, "type": typ, "point": pt, "comment": "看步骤", "conf": "high", "src": "import", "tr": M{"comment": M{"en": "look", "fr": "voir"}}}
	}
	writeJ(sugFile("k1", "cb"), M{"1.1": M{"a": "a1", "task": "mark", "sug": sug("w", "knowledge", "m.1")},
		"1.2": M{"a": "a1", "task": "analyse", "sug": sug("", "knowledge", "m.2")}, "1.3": M{"a": "a1", "task": "mark", "sug": sug("c", "", "")}})
	writeJ(anaFile("k1", "cb"), M{"1.2": M{"a": "a1", "queued": true, "hist": A{M{"type": "slip", "at": "2026-12-01T11:00:00.000Z"}}}})
	return func(file string) {
		storeStep = func(step, f string) error {
			if step == "write" && file != "" && f == file {
				return errors.New("no power")
			}
			return nil
		}
	}
}

// cfConfirm: the parent's click; 0 when the program broke off.
func cfConfirm(t *testing.T, body string) (code int) {
	t.Helper()
	defer func() {
		if e := recover(); e != nil {
			code = 0
		}
	}()
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, method: "POST", raw: []byte(body), parent: true}
	sugConfirm(c, cfBook, "k1", "cb", sugLoad("k1", "cb"), func(x M) { send(c, 200, x, nil) })
	return rec.Code
}

var reTimes = regexp.MustCompile(`"20\d\d-\d\d-\d\dT[0-9:.]+Z"`)

func cfState() string { // the three files, times left out
	return reTimes.ReplaceAllString(string(toJSON(A{load("k1", "cb"), anaLoad("k1", "cb"), sugLoad("k1", "cb")})), `"T"`)
}

func cfAttempt() M { return asM(asA(load("k1", "cb")["attempts"])[0]) }

const cfAll = `{"items":[{"q":"1.1"},{"q":"1.2"},{"q":"1.3"}]}`

func TestConfirmBrokenOff(t *testing.T) {
	cfSite(t)
	first := string(toJSON(cfAttempt()["rounds"]))
	if code := cfConfirm(t, cfAll); code != 200 {
		t.Fatalf("confirm: %d", code)
	}
	want := cfState()
	if m := asM(cfAttempt()["marks"]); m["1.1|0"] != "w" || m["1.3|0"] != "c" || m["1.2|0"] != nil || len(sugLoad("k1", "cb")) != 0 {
		t.Fatalf("marks %v", m)
	}
	if n := len(asA(asM(anaLoad("k1", "cb")["1.2"])["hist"])); n != 2 {
		t.Fatalf("the older analysis stays, the new one comes after it: %d", n)
	}
	for _, name := range []string{"analysis", "marks", "suggestions"} {
		failAt := cfSite(t)
		f := map[string]string{"analysis": anaFile("k1", "cb"), "marks": stFile("k1", "cb"), "suggestions": sugFile("k1", "cb")}[name]
		failAt(f)
		if code := cfConfirm(t, cfAll); code != 0 {
			t.Errorf("%s: not broken off (%d)", name, code)
		}
		failAt("")
		if len(sugLoad("k1", "cb")) != 3 {
			t.Errorf("%s: the suggestions are gone before the work was complete", name)
		}
		if code := cfConfirm(t, cfAll); code != 200 {
			t.Errorf("%s: again: %d", name, code)
		}
		if got := cfState(); got != want {
			t.Errorf("%s: after doing it again\n got %s\nwant %s", name, got, want)
		}
		if r := string(toJSON(cfAttempt()["rounds"])); r != first {
			t.Errorf("the first marking changed: %s", r)
		}
	}
}

// Broken off before the suggestions were cleared, and the parent then decides differently: the second decision counts, once.
func TestConfirmAgainOtherwise(t *testing.T) {
	failAt := cfSite(t)
	failAt(sugFile("k1", "cb"))
	cfConfirm(t, cfAll)
	failAt("")
	if code := cfConfirm(t, `{"items":[{"q":"1.1","verdict":"c"}]}`); code != 200 {
		t.Fatalf("again: %d", code)
	}
	if v := asM(cfAttempt()["marks"])["1.1|0"]; v != "c" || anaLoad("k1", "cb")["1.1"] != nil {
		t.Errorf("mark %v, analysis %v", v, anaLoad("k1", "cb")["1.1"])
	}
}

func TestConfirmTwice(t *testing.T) {
	cfSite(t)
	cfConfirm(t, cfAll)
	want := string(toJSON(A{load("k1", "cb"), anaLoad("k1", "cb")}))
	if code := cfConfirm(t, cfAll); code != 409 {
		t.Errorf("second click: %d", code)
	}
	if got := string(toJSON(A{load("k1", "cb"), anaLoad("k1", "cb")})); got != want {
		t.Errorf("the second click changed the records:\n%s\n%s", got, want)
	}
}
