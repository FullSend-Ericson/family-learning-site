// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"errors"
	"regexp"
	"testing"
)

// Phase 3, D-067: a correction that waits can go to an AI too, and the parent gives the child a whole page with one click.

// pmSite: q1 was wrong (parent), its correction waits; q2 wrong by the machine; q4 right; q3 wrong, corrected twice, the last one waits. The board of q1 is new.
func pmSite(t *testing.T) string {
	t.Helper()
	asBook(t)
	st := load("k1", "mb")
	a := asM(asA(st["attempts"])[0])
	a["marks"], a["notes"] = M{"q1|0": "w"}, M{"q1": M{"t": "first", "src": "parent"}}
	a["rounds"] = append(asA(a["rounds"]), mRound(arAt, "q1", "pending", "q3", "w"))
	a["more"] = M{"q3": A{M{"at": arAt, "st": "pending", "ans": M{"x1": "7"}, "res": M{}}}}
	save("k1", "mb", st)
	writeJ(kidRoot("k1")+"/ink/mb~a1-q1.first.json", M{"strokes": A{M{"p": A{7, 7, 7}}}, "text": ""})
	return arPass(t)
}
func pmAtt() M { return asM(asA(load("k1", "mb")["attempts"])[0]) }
func pmPage(t *testing.T, items A, more ...any) (int, M) {
	t.Helper()
	b := M{"attempt": "a1", "items": items}
	for i := 0; i+1 < len(more); i += 2 {
		b[more[i].(string)] = more[i+1]
	}
	return apiCall(t, mathAPI, "POST", "/api/math/page?book=mb&kid=k1", b, true)
}
func pmSug(q string) M { return asM(asM(sugLoad("k1", "mb")[q])["sug"]) }

func TestCorrectionToAI(t *testing.T) {
	pass := pmSite(t)
	if c, o := arRun(t, M{"ids": A{"mb:a1:q1", "mb:a1:q3", "mb:a1:q4"}}); c != 200 || o["n"] != 2.0 {
		t.Fatalf("handed over: %d %v", c, o)
	}
	_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	it := asA(asM(asA(o["jobs"])[0])["items"])
	if len(it) != 2 {
		t.Fatalf("jobs %v", it)
	}
	for _, v := range it {
		x := asM(v)
		if x["task"] != "mark" || len(asA(x["answers"])) != 1 {
			t.Errorf("%v: %v %v", x["q"], x["task"], x["answers"])
		}
		if x["q"] == "q1" && (len(asA(x["work"])) != 1 || jsNum(asA(asM(asA(asM(asA(x["work"])[0])["strokes"])[0])["p"])[0]) != 1) {
			t.Errorf("only what was handed in now goes to the AI: %v", x["work"])
		}
	}
	asResult(t, pass, "claude", asSug("q1", "verdict", "wrong"), asSug("q3", "verdict", "correct"))
	c, x := pmPage(t, A{M{"q": "q1", "n": 1, "v": "w", "was": "pending", "at": pmSug("q1")["at"]}, M{"q": "q3", "n": 2, "v": "c", "was": "pending", "at": pmSug("q3")["at"]}})
	if c != 200 {
		t.Fatal(c, x)
	}
	a := pmAtt()
	m, n := asM(a["marks"]), asM(a["notes"])
	if m["q1|0"] != "w" || m["q1|1"] != "w" || m["q3|0"] != nil || m["q3|2"] != "c" || asM(n["q1"])["t"] != "first" || asM(n["q1|1"])["t"] != "评" {
		t.Errorf("marks %v notes %v", m, n)
	}
	if h := anaLoad("k1", "mb"); h["q1"] != nil || h["q3"] != nil {
		t.Errorf("the cause of the first mistake is not taken from a correction: %v", h)
	}
	if s := sugLoad("k1", "mb"); s["q1"] != nil || s["q3"] != nil {
		t.Errorf("still waiting: %v", s)
	}
}

func TestOldSuggestionIsNotForTheNextTry(t *testing.T) { // the suggestion was for the correction; the parent marked it himself and the child handed in again
	pass := pmSite(t)
	arRun(t, M{"ids": A{"mb:a1:q1"}})
	asResult(t, pass, "claude", asSug("q1", "verdict", "correct"))
	at := pmSug("q1")["at"]
	st := load("k1", "mb")
	a := asM(asA(st["attempts"])[0])
	asM(a["marks"])["q1|1"] = "w"
	a["more"] = M{"q1": A{M{"at": arAt, "st": "pending", "ans": M{}, "res": M{}}}}
	save("k1", "mb", st)
	if x := sugState("k1")["ma|mb|q1|a1"]; x != nil {
		t.Errorf("shown for another answer: %+v", x)
	}
	if c, _ := pmPage(t, A{M{"q": "q1", "n": 2, "v": "c", "was": "pending", "at": at}}); c != 409 {
		t.Errorf("taken for another answer: %d", c)
	}
}

func TestPageForChild(t *testing.T) {
	pass := pmSite(t)
	arRun(t, M{"ids": A{"mb:a1:q2", "mb:a1:q5"}})
	asResult(t, pass, "claude", asSug("q2"), asSug("q5"))
	items := A{M{"q": "q2", "n": 0, "v": "w", "was": "w", "at": pmSug("q2")["at"], "note": M{"zh": "我的话", "en": "mine"}}, // the cause, with the parent's own words
		M{"q": "q5", "n": 0, "v": "c", "was": "w", "at": pmSug("q5")["at"]}, // the parent says it is right
		M{"q": "q6", "n": 0, "v": "w", "was": "w", "note": M{"zh": "看图"}},   // no AI
		M{"q": "q1", "n": 1, "v": "c", "was": "pending"}}
	if c, _ := apiCall(t, mathAPI, "POST", "/api/math/page?book=mb&kid=k1", M{"attempt": "a1", "items": items}, false); c != 403 {
		t.Errorf("a child gave itself marks: %d", c)
	}
	before := string(toJSON(pmAtt()))
	if c, _ := pmPage(t, append(append(A{}, items...), M{"q": "q3", "n": 2, "was": "pending"})); c != 400 || string(toJSON(pmAtt())) != before {
		t.Errorf("a question without a decision, all or nothing: %d", c)
	}
	if c, _ := pmPage(t, A{M{"q": "q4", "n": 0, "v": "w", "was": "w"}}); c != 409 {
		t.Errorf("marked otherwise on another device: %d", c)
	}
	for i := range 2 { // twice: the second click changes nothing
		c, x := pmPage(t, items)
		if (i == 0 && c != 200) || (i == 1 && c != 200 && c != 409) {
			t.Fatal(i, c, x)
		}
		a := pmAtt()
		m, n := asM(a["marks"]), asM(a["notes"])
		if m["q2|0"] != nil || m["q5|0"] != "c" || m["q1|1"] != "c" || asM(n["q2"])["t"] != "我的话" || asM(asM(n["q2"])["tr"])["en"] != "mine" || asM(n["q6"])["t"] != "看图" {
			t.Errorf("marks %v notes %v", m, n)
		}
		h := anaLoad("k1", "mb")
		if len(asA(asM(h["q2"])["hist"])) != 1 || h["q5"] != nil {
			t.Errorf("causes %v", h)
		}
		if len(sugLoad("k1", "mb")) != 0 {
			t.Errorf("left %v", sugLoad("k1", "mb"))
		}
	}
}

var pmSid = regexp.MustCompile(`"sid":"[0-9a-f]+"`)

func TestPageBrokenOff(t *testing.T) { // whichever file could not be written: clicked again, the result is the same as without the break
	run := func(file func() string) string {
		pass := pmSite(t)
		arRun(t, M{"ids": A{"mb:a1:q1", "mb:a1:q2"}})
		asResult(t, pass, "claude", asSug("q1", "verdict", "partial"), asSug("q2"))
		items := A{M{"q": "q1", "n": 1, "v": "p", "was": "pending", "at": pmSug("q1")["at"]}, M{"q": "q2", "n": 0, "v": "w", "was": "w", "at": pmSug("q2")["at"]}}
		if file != nil {
			old, f, off := storeStep, file(), false
			storeStep = func(step, x string) error {
				if step == "write" && x == f {
					off = true
					return errors.New("no power")
				}
				return nil
			}
			func() {
				defer func() { recover(); storeStep = old }()
				pmPage(t, items)
			}()
			if !off || len(sugLoad("k1", "mb")) != 2 {
				t.Errorf("not broken off, or the suggestions are gone too early: %v", sugLoad("k1", "mb"))
			}
		}
		if c, x := pmPage(t, items); c != 200 {
			t.Errorf("again: %d %v", c, x)
		}
		return pmSid.ReplaceAllString(reTimes.ReplaceAllString(string(toJSON(A{pmAtt(), anaLoad("k1", "mb"), sugLoad("k1", "mb")})), `"T"`), "S")
	}
	good := run(nil)
	for name, f := range map[string]func() string{"analysis": func() string { return anaFile("k1", "mb") }, "marks": func() string { return stFile("k1", "mb") }, "suggestions": func() string { return sugFile("k1", "mb") }} {
		if got := run(f); got != good {
			t.Errorf("%s:\n got %s\nwant %s", name, got, good)
		}
	}
}
