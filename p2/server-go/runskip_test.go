// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import "testing"

// A set was handed in twice; the questions of the second time were refused with "no questions chosen",
// because only the first time counts for the score. An AI may look at every time; and what cannot be handed over is named with the reason.

const rsAt = "2026-12-01T12:00:00.000Z"

// rsSite: arSite, and the same set once more: q1 waits, q2 is right now, q3 waits with nothing written, q5 wrong with working. And a time that was deleted.
func rsSite(t *testing.T) {
	arSite(t, "ok")
	arPass(t)
	st := load("k1", "mb")
	again := mRound(rsAt, "q1", "pending", "q2", "c", "q3", "pending", "q5", "w")
	asM(again["ans"])["q3"] = M{"x1": " "}
	gone := mAtt("a3", "1.1", rsAt, mRound(rsAt, "q1", "pending"))
	gone["deleted"] = true
	st["attempts"] = append(asA(st["attempts"]), mAtt("a2", "1.1", rsAt, again), gone)
	save("k1", "mb", st)
	for _, q := range []string{"q1", "q5"} {
		writeJ(kidRoot("k1")+"/ink/mb~a2-"+q+".json", M{"strokes": A{M{"p": A{1, 2, 3}}}, "text": ""})
	}
}

func rsWhy(o M) M {
	m := M{}
	for _, v := range asA(o["skipped"]) {
		m[jsStr(asM(v)["id"])] = asM(v)["why"]
	}
	return m
}

func rsSame(t *testing.T, o, exp M) {
	t.Helper()
	if g, e := string(toJSON(rsWhy(o))), string(toJSON(exp)); g != e {
		t.Errorf("left out: %s, want %s", g, e)
	}
}

func rsJobs() (ids string) {
	for _, j := range agentJobs() {
		for _, v := range asA(asM(j)["items"]) {
			ids += jsStr(asM(v)["id"]) + " " + jsStr(asM(v)["task"]) + ";"
		}
	}
	return
}

func TestRunSecondTime(t *testing.T) {
	rsSite(t)
	c, o := arRun(t, M{"ids": A{"mb:a2:q1"}})
	if c != 200 || !jsEq(o["n"], 1.0) || len(asA(o["skipped"])) != 0 {
		t.Fatalf("second time: %d %v", c, o)
	}
	want(t, "jobs", rsJobs(), "mb:a2:q1 mark;")
	s := sugLoad("k1", "mb")
	done, bad := sugImport(knowBook(mathPre+"mb"), "k1", "mb", s, M{"format": "math-results/2", "results": A{M{"id": "mb:a2:q1", "verdict": "correct", "confidence": "high", "reading": A{"x"}, "comment": M{"zh": "好", "en": "good"}}}}, "claude-code")
	if len(done) != 1 || len(bad) != 0 {
		t.Fatalf("handed in: %v %v", done, bad)
	}
	delete(asM(s["q1"]), "auto")
	writeJ(sugFile("k1", "mb"), s)
	want(t, "the page is told", sugState("k1")["ma|mb|q1|a2"].St, "sug")
	st, an := load("k1", "mb"), anaLoad("k1", "mb")
	if status, msg := sugTake(knowBook(mathPre+"mb"), "k1", "mb", st, an, s, M{"q": "q1"}); status != 0 {
		t.Fatalf("confirm: %d %s", status, msg)
	}
	want(t, "second time marked", eff(asM(asA(st["attempts"])[1]), "q1", 0), "c")
	want(t, "first time untouched", eff(asM(asA(st["attempts"])[0]), "q1", 0), "pending")
}

func TestRunSkipped(t *testing.T) {
	rsSite(t)
	c, o := arRun(t, M{"ids": A{"mb:a1:q1", "mb:a2:q1", "mb:a2:q2", "mb:a2:q3", "mb:a3:q1", "mb:a2:q9", "mb:a2:q5"}})
	want(t, "status", c, 200)
	want(t, "handed over", o["n"], 2.0)
	want(t, "jobs", rsJobs(), "mb:a1:q1 mark;mb:a2:q5 analyse;")
	rsSame(t, o, M{"mb:a2:q1": "other", "mb:a2:q2": "right", "mb:a2:q3": "empty", "mb:a3:q1": "gone", "mb:a2:q9": "gone"})
	c, o = arRun(t, M{"ids": A{"mb:a2:q1", "mb:a2:q2"}})
	if c != 400 || o["code"] != "skipped" || len(asA(o["skipped"])) != 2 {
		t.Errorf("none can be handed over: %d %v", c, o)
	}
	c, o = arRun(t, M{"ids": A{}})
	if c != 400 || o["code"] != "none" {
		t.Errorf("nothing ticked: %d %v", c, o)
	}
}

// A suggestion about one time is never replaced by asking for another time, by a click or by the clock.
func TestRunKeepsSuggestion(t *testing.T) {
	rsSite(t)
	s := M{"q1": M{"a": "a2", "task": "mark", "sug": M{"at": rsAt, "verdict": "w", "conf": "high", "src": "claude-code"}}}
	writeJ(sugFile("k1", "mb"), s)
	_, o := arRun(t, M{"ids": A{"mb:a1:q1", "mb:a1:q2"}})
	rsSame(t, o, M{"mb:a1:q1": "other"})
	for _, q := range runPick("k1") {
		if q.qid == "q1" {
			t.Errorf("the clock would replace it: %v", q)
		}
	}
	want(t, "still there", asM(sugLoad("k1", "mb")["q1"])["a"], "a2")
}

// The cause of a mistake that counts is the one of the first time: a second time never replaces it.
func TestSecondTimeKeepsCause(t *testing.T) {
	rsSite(t)
	st, an := load("k1", "mb"), M{"q5": M{"a": "a1", "hist": A{M{"type": "slip", "at": arAt}}}}
	s := M{"q5": M{"a": "a2", "task": "analyse", "sug": M{"at": rsAt, "type": "misread", "conf": "high", "src": "claude-code", "step": 1}}}
	if status, msg := sugTake(knowBook(mathPre+"mb"), "k1", "mb", st, an, s, M{"q": "q5"}); status != 0 {
		t.Fatalf("confirm: %d %s", status, msg)
	}
	want(t, "cause of the first time", asM(an["q5"])["a"], "a1")
}

func TestRunRefusalsHaveCodes(t *testing.T) {
	arSite(t, "ok")
	if c, o := arRun(t, M{"ids": A{"mb:a1:q1"}}); c != 409 || o["code"] != "pass" {
		t.Errorf("no pass: %d %v", c, o)
	}
	arPass(t)
	if c, o := arRun(t, M{"ids": A{"mb:a1:q1"}, "ai": "gemini"}); c != 409 || o["code"] != "key" {
		t.Errorf("no key: %d %v", c, o)
	}
	if c, o := arRun(t, M{"ids": A{"mb:a1:q1"}, "model": "claude-haiku-5-5"}); c != 409 || o["code"] != "model" {
		t.Errorf("model: %d %v", c, o)
	}
	if c, o := arRun(t, M{"ids": A{"mb:a1:q1"}}); c != 200 || !jsEq(o["before"], 0.0) {
		t.Errorf("first: %d %v", c, o)
	}
	if c, o := arRun(t, M{"ids": A{"mb:a1:q2"}}); c != 200 || !jsEq(o["before"], 1.0) {
		t.Errorf("one is in the queue already: %d %v", c, o)
	}
}

func TestLessonSkipped(t *testing.T) {
	rsSite(t)
	c, o := arRun(t, M{"kind": "lesson", "ids": A{"mb:a2:q1", "mb:a3:q1"}})
	want(t, "status", c, 200)
	want(t, "ordered", o["n"], 1.0)
	rsSame(t, o, M{"mb:a3:q1": "gone"})
}
