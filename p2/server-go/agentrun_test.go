// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"bufio"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Phase 3, step 2: a parent hands the handwritten maths to an AI, the Mac is told once, the page sees how far it is and why it stopped.

const arAt = "2026-12-01T10:00:00.000Z"

// arSite: one book and one attempt of k1. q1 waits for a mark; q2 wrong with working; q3 wrong without; q4 right; q5 wrong with a photo;
// q6 wrong with working, marked by the parent; q7 wrong with working, analysed already. mac = what a stand-in for the Mac answers, "" = not there.
func arSite(t *testing.T, mac string) (called func() []string) {
	t.Helper()
	stSite(t)
	oAddr, oGo := macAddr, wakeGo
	t.Cleanup(func() { macAddr, wakeGo = oAddr, oGo })
	wakeGo = func(f func()) { f() }
	var lk sync.Mutex
	got := []string{}
	called = func() []string { lk.Lock(); defer lk.Unlock(); return append([]string{}, got...) }
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	macAddr = l.Addr().String()
	if mac == "" {
		l.Close()
	} else {
		t.Cleanup(func() { l.Close() })
		go func() {
			for {
				c, err := l.Accept()
				if err != nil {
					return
				}
				s, _ := bufio.NewReader(c).ReadString('\n')
				lk.Lock()
				got = append(got, strings.TrimSpace(s))
				lk.Unlock()
				c.Write([]byte(mac + "\n"))
				c.Close()
			}
		}()
	}
	ids := A{"q1", "q2", "q3", "q4", "q5", "q6", "q7"}
	if err := os.WriteFile(filepath.Join(PUB, "mathbooks", "mb", "book.json"), toJSON(M{"id": "mb", "title": "Maths", "chapters": A{M{"n": 1, "sets": A{M{"id": "1.1", "title": "S", "qids": ids}}}}}), 0o644); err != nil {
		t.Fatal(err)
	}
	a := mAtt("a1", "1.1", arAt, mRound(arAt, "q1", "pending", "q2", "w", "q3", "w", "q4", "c", "q5", "w", "q6", "w", "q7", "w"))
	a["marks"] = M{"q6|0": "w"}
	save("k1", "mb", M{"attempts": A{a}})
	for _, q := range []string{"q1", "q2", "q4", "q6", "q7"} {
		writeJ(filepath.Join(kidRoot("k1"), "ink", "mb~a1-"+q+".json"), M{"strokes": A{M{"p": A{1, 2, 3}}}, "text": ""})
	}
	writeJ(filepath.Join(workDir("k1"), "mb~a1-q5~1764583200000-p.jpg"), "x")
	writeJ(anaFile("k1", "mb"), M{"q7": M{"a": "a1", "hist": A{M{"type": "slip", "at": arAt}}}})
	return called
}

func arPass(t *testing.T) string {
	t.Helper()
	_, o := apiCall(t, agentAdmin, "POST", "/api/agent/pass", M{}, true)
	return jsStr(o["pass"])
}

func arRun(t *testing.T, b M) (int, M) {
	t.Helper()
	if b["kid"] == nil {
		b["kid"] = "k1"
	}
	if b["ids"] == nil && b["again"] == nil { // a parent who ticked everything an AI should look at
		l := A{}
		for _, q := range runPick(jsStr(b["kid"])) {
			l = append(l, q.book+":"+q.att+":"+q.qid)
		}
		b["ids"] = l
	}
	return apiCall(t, agentAdmin, "POST", "/api/agent/run", b, true)
}

func arView(t *testing.T) M {
	t.Helper()
	c, o := apiCall(t, agentAdmin, "GET", "/api/agent/run?kid=k1", nil, true)
	if c != 200 {
		t.Fatalf("view %d %v", c, o)
	}
	return o
}

func arQueued() string {
	l, s := []string{}, sugLoad("k1", "mb")
	for _, q := range []string{"q1", "q2", "q3", "q4", "q5", "q6", "q7"} {
		if e := asM(s[q]); truthy(e["auto"]) {
			l = append(l, q+":"+jsStr(e["task"])+":"+jsStrOr(e["ai"], "claude"))
		}
	}
	return strings.Join(l, " ")
}

func want(t *testing.T, what string, got, exp any) {
	t.Helper()
	if !jsEq(got, exp) {
		t.Errorf("%s: %v, want %v", what, got, exp)
	}
}

func TestAgentRunIsForParents(t *testing.T) {
	arSite(t, "ok")
	arPass(t)
	for _, x := range [][2]string{{"POST", "/api/agent/run"}, {"GET", "/api/agent/run?kid=k1"}, {"PUT", "/api/agent/schedule"}, {"GET", "/api/agent/status"}, {"POST", "/api/agent/pass"}, {"DELETE", "/api/agent/pass"}} {
		if c, o := apiCall(t, agentAdmin, x[0], x[1], M{"kid": "k1", "on": true, "at": "20:00"}, false); c != 403 || len(o) != 1 {
			t.Errorf("a child: %s %s %d %v", x[0], x[1], c, o)
		}
	}
	want(t, "queued by a child", arQueued(), "")
}

func TestAgentRunPicks(t *testing.T) {
	called := arSite(t, "ok")
	if c, _ := arRun(t, M{}); c != 409 || arQueued() != "" {
		t.Errorf("without a pass: %d %s", c, arQueued())
	}
	pass := arPass(t)
	v := arView(t)
	want(t, "state before", v["state"], "none")
	want(t, "to mark", asM(v["ready"])["mark"], 1.0)
	want(t, "to analyse", asM(v["ready"])["analyse"], 2.0)
	c, o := arRun(t, M{})
	if c != 200 || arQueued() != "q1:mark:claude q2:analyse:claude q5:analyse:claude" {
		t.Fatalf("queued: %d %v %s", c, o, arQueued())
	}
	if len(called()) != 1 || strings.Contains((called())[0], pass) || strings.Contains((called())[0], passHash(pass)) {
		t.Fatalf("the Mac is told once, without the pass: %v", called())
	}
	if !wakeOK((called())[0], passHash(pass), time.Now()) || wakeOK((called())[0], passHash("other"), time.Now()) || wakeOK((called())[0], passHash(pass), time.Now().Add(10*time.Minute)) {
		t.Errorf("the word of the call: %v", called())
	}
	v = arView(t)
	want(t, "state", v["state"], "running")
	want(t, "n", v["n"], 3.0)
	want(t, "done", v["done"], 0.0)
	at := jsStr(asM(sugLoad("k1", "mb")["q1"])["auto"])
	arRun(t, M{}) // the second click
	want(t, "n after two clicks", arView(t)["n"], 3.0)
	want(t, "the place in the queue", asM(sugLoad("k1", "mb")["q1"])["auto"], at)
	want(t, "another child", jsStr(func() any { _, o := arRun(t, M{"kid": "k9"}); return o["error"] }()), "no such child")
}

// Only what the parent ticked is handed over; "again" is the rest of that, and nothing else (the owner).
func TestAgentRunOnlyChosen(t *testing.T) {
	called := arSite(t, "ok")
	pass := arPass(t)
	raw := func(b M) (int, M) { return apiCall(t, agentAdmin, "POST", "/api/agent/run", b, true) }
	for _, b := range []M{{"kid": "k1"}, {"kid": "k1", "ids": A{}}, {"kid": "k1", "ids": "all"}, {"kid": "k1", "ids": A{"mb:a1:nope", "x"}}, {"kid": "k1", "again": true}} {
		if c, o := raw(b); c != 400 || arQueued() != "" || len(called()) != 0 {
			t.Errorf("nothing chosen %v: %d %v, queue %q, %d calls", b, c, o, arQueued(), len(called()))
		}
	}
	if c, o := raw(M{"kid": "k1", "ids": A{"mb:a1:q1", "mb:a1:q5"}}); c != 200 || !jsEq(o["n"], 2.0) || arQueued() != "q1:mark:claude q5:analyse:claude" {
		t.Errorf("two chosen: %d %v %q", c, o, arQueued())
	}
	arProgram(t, pass, "POST", "/api/agent/state", M{"stop": "limit"})
	if c, _ := raw(M{"kid": "k1", "again": true}); c != 200 || arQueued() != "q1:mark:claude q5:analyse:claude" || !jsEq(arView(t)["n"], 2.0) || len(called()) != 2 {
		t.Errorf("try again takes only what was chosen: %d %q, %d calls", c, arQueued(), len(called()))
	}
}

func TestAgentRunMacAway(t *testing.T) {
	for _, x := range []struct{ mac, state, why string }{{"", "offline", ""}, {"pass", "stopped", "pass"}, {"busy", "running", ""}, {"what?", "offline", ""}} {
		arSite(t, x.mac)
		arPass(t)
		arRun(t, M{})
		v := arView(t)
		if v["state"] != x.state || jsStrOr(v["why"], "") != x.why || arQueued() == "" {
			t.Errorf("the Mac says %q: %v %v, queue %q", x.mac, v["state"], v["why"], arQueued())
		}
	}
}

// arProgram: a call of the program on the Mac.
func arProgram(t *testing.T, pass, method, path string, b M) (int, M) {
	t.Helper()
	return apiCall(t, func(c *Ctx) {
		c.r = httptest.NewRequest(method, path, nil)
		c.r.Header.Set("Authorization", "Bearer "+pass)
		agentAPI(c)
	}, method, path, b, false)
}

func TestAgentRunProgress(t *testing.T) {
	arSite(t, "ok")
	pass := arPass(t)
	arRun(t, M{})
	_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	it := asA(asM(asA(o["jobs"])[0])["items"])
	want(t, "jobs", float64(len(it)), 3.0)
	want(t, "who marks", asM(it[0])["ai"], "claude")
	if c, _ := arProgram(t, "wrong", "POST", "/api/agent/state", M{"stop": "limit"}); c != 401 {
		t.Errorf("a wrong pass: %d", c)
	}
	arProgram(t, pass, "POST", "/api/agent/state", M{"now": A{"mb:a1:q1"}})
	want(t, "now", string(toJSON(arView(t)["now"])), `["mb:a1:q1"]`)
	res := M{"id": "mb:a1:q1", "q": "q1", "task": "mark", "verdict": "correct", "comment": M{"en": "Good"}, "confidence": "high", "reading": A{"1. x"}}
	arProgram(t, pass, "POST", "/api/agent/result", M{"kid": "k1", "book": "mb", "format": "math-results/2", "results": A{res}})
	v := arView(t)
	want(t, "done", v["done"], 1.0)
	want(t, "left", v["left"], 2.0)
	arRun(t, M{}) // clicked again in the middle: the same run, what is done stays in it
	v = arView(t)
	if !jsEq(v["n"], 3.0) || !jsEq(v["done"], 1.0) {
		t.Errorf("clicked again in the middle: %v", v)
	}
	// nothing counts before the parent confirms
	a := asM(asA(load("k1", "mb")["attempts"])[0])
	if jsStr(eff(a, "q1", 0)) != "pending" || strings.Contains(string(toJSON(kidAttempt(a))), "Good") {
		t.Errorf("a suggestion counts or reaches the child: %v", a)
	}
	for _, x := range []string{"login", "limit", "error"} {
		arProgram(t, pass, "POST", "/api/agent/state", M{"stop": x, "text": "because"})
		v = arView(t)
		if v["state"] != "stopped" || v["why"] != x || v["text"] != "because" || !jsEq(v["left"], 2.0) {
			t.Errorf("stopped by %s: %v", x, v)
		}
	}
	if c, _ := arProgram(t, pass, "POST", "/api/agent/state", M{"stop": "nonsense"}); c != 400 {
		t.Errorf("an unknown reason: %d", c)
	}
	arProgram(t, pass, "GET", "/api/agent/jobs", nil) // it goes on
	want(t, "goes on", arView(t)["state"], "running")
	for i := 0; i < 3; i++ { // answers that cannot be used
		arProgram(t, pass, "POST", "/api/agent/result", M{"kid": "k1", "book": "mb", "format": "math-results/2", "results": A{M{"id": "mb:a1:q2"}, M{"id": "mb:a1:q5"}}})
	}
	v = arView(t)
	want(t, "state at the end", v["state"], "done")
	want(t, "given up", float64(len(asA(v["failed"]))), 2.0)
	want(t, "not offered again by itself", asM(v["ready"])["analyse"], 0.0)
	arRun(t, M{"ids": A{"mb:a1:q2"}})
	want(t, "asked again by hand", arQueued(), "q2:analyse:claude")
}

// The parent was faster than the AI: the late suggestion does not touch the mark.
func TestAgentLateSuggestion(t *testing.T) {
	arSite(t, "ok")
	pass := arPass(t)
	arRun(t, M{})
	apiCall(t, mathAPI, "POST", "/api/math/mark?book=mb&kid=k1", M{"attempt": "a1", "qid": "q1", "v": "w", "note": "mine"}, true)
	_, o := arProgram(t, pass, "POST", "/api/agent/result", M{"kid": "k1", "book": "mb", "format": "math-results/2", "results": A{M{"id": "mb:a1:q1", "q": "q1", "task": "mark", "verdict": "correct", "confidence": "high"}}})
	a := asM(asA(load("k1", "mb")["attempts"])[0])
	if len(asA(o["done"])) != 0 || jsStr(eff(a, "q1", 0)) != "w" || asM(sugLoad("k1", "mb")["q1"])["sug"] != nil {
		t.Errorf("late suggestion: %v %v", o, a["marks"])
	}
}

func TestAgentGemini(t *testing.T) {
	arSite(t, "ok")
	pass := arPass(t)
	if c, _ := arRun(t, M{"ai": "gemini"}); c != 409 || arQueued() != "" {
		t.Errorf("gemini without a key on the Mac: %d %s", c, arQueued())
	}
	if c, _ := arRun(t, M{"ai": "other"}); c != 400 {
		t.Errorf("an unknown AI: %d", c)
	}
	arRun(t, M{})
	arProgram(t, pass, "POST", "/api/agent/state", M{"gemini": true, "stop": "limit"})
	if c, _ := arRun(t, M{"ai": "gemini", "again": true}); c != 200 || arQueued() != "q1:mark:gemini q2:analyse:gemini q5:analyse:gemini" {
		t.Errorf("the rest goes to gemini: %d %s", c, arQueued())
	}
	want(t, "still one run", arView(t)["n"], 3.0)
	arProgram(t, pass, "POST", "/api/agent/result", M{"ai": "gemini", "kid": "k1", "book": "mb", "format": "math-results/2", "results": A{M{"id": "mb:a1:q1", "q": "q1", "task": "mark", "verdict": "correct", "confidence": "high"}}})
	want(t, "marked by", asM(asM(sugLoad("k1", "mb")["q1"])["sug"])["src"], "gemini")
}

func TestAgentSchedule(t *testing.T) {
	called := arSite(t, "ok")
	arPass(t)
	at := func(s string) time.Time {
		x, err := time.ParseInLocation("2006-01-02 15:04", s, homeZone)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	set := func(b M) int { c, _ := apiCall(t, agentAdmin, "PUT", "/api/agent/schedule", b, true); return c }
	for _, b := range []M{{"on": true, "at": "25:00"}, {"on": true, "at": "7"}, {"on": true}, {"on": true, "at": "20:00", "ai": "x"}} {
		if c := set(b); c != 400 {
			t.Errorf("bad time %v: %d", b, c)
		}
	}
	day := time.Now().In(homeZone).AddDate(0, 0, 1).Format("2006-01-02 ")
	agentClock(at(day + "21:00"))
	want(t, "off by default", arQueued(), "")
	if c := set(M{"on": true, "at": "20:00"}); c != 200 {
		t.Fatalf("schedule %d", c)
	}
	agentClock(at(day + "19:59"))
	want(t, "too early", arQueued(), "")
	agentClock(at(day + "20:00"))
	agentClock(at(day + "20:01"))
	if arQueued() == "" || len(called()) != 1 || arView(t)["by"] != "clock" {
		t.Errorf("at the time, once: %q, %d calls", arQueued(), len(called()))
	}
	arPass(t) // a new pass keeps the time
	_, o := apiCall(t, agentAdmin, "GET", "/api/agent/status", nil, true)
	if s := asM(o["schedule"]); s["on"] != true || s["at"] != "20:00" {
		t.Errorf("the schedule after a new pass: %v", s)
	}
	apiCall(t, agentAdmin, "DELETE", "/api/agent/pass", nil, true) // "stop" stops the clock too, the queue stays
	agentClock(at(time.Now().In(homeZone).AddDate(0, 0, 3).Format("2006-01-02 ") + "20:00"))
	_, o = apiCall(t, agentAdmin, "GET", "/api/agent/status", nil, true)
	if len(called()) != 1 || asM(o["schedule"])["on"] != false || arQueued() == "" {
		t.Errorf("after stop: %d calls, %v, %q", len(called()), o["schedule"], arQueued())
	}
}

func TestAgentClockNothingToDo(t *testing.T) {
	called := arSite(t, "ok")
	arPass(t)
	save("k1", "mb", M{"attempts": A{}})
	apiCall(t, agentAdmin, "PUT", "/api/agent/schedule", M{"on": true, "at": "00:00"}, true)
	agentClock(time.Now().AddDate(0, 0, 1))
	if len(called()) != 0 || arView(t)["state"] != "none" {
		t.Errorf("nothing waits, the Mac is left alone: %v", called())
	}
}

// An answer the child took back is not waited for.
func TestAgentRunStale(t *testing.T) {
	arSite(t, "ok")
	pass := arPass(t)
	arRun(t, M{})
	st := load("k1", "mb")
	asM(asA(st["attempts"])[0])["deleted"] = true
	save("k1", "mb", st)
	_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	if len(asA(o["jobs"])) != 0 || arQueued() != "" || arView(t)["state"] != "done" {
		t.Errorf("deleted answers: %v %q %v", o["jobs"], arQueued(), arView(t))
	}
}

// Switched on later, the Mac asks by itself; questions queued by the old page count too.
func TestAgentRunByMac(t *testing.T) {
	arSite(t, "")
	pass := arPass(t)
	apiCall(t, mathAPI, "POST", "/api/math/ai/queue?book=mb&kid=k1", M{"ids": A{"mb:a1:q1"}}, true)
	arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	if v := arView(t); v["state"] != "running" || !jsEq(v["n"], 1.0) || v["by"] != "mac" {
		t.Errorf("the Mac started by itself: %v", v)
	}
}

func TestAgentRunSilent(t *testing.T) {
	arSite(t, "ok")
	arPass(t)
	arRun(t, M{})
	cfg := readM(agentFile())
	asM(cfg["run"])["sign"] = time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	writeJ(agentFile(), cfg)
	if v := arView(t); v["state"] != "stopped" || v["why"] != "silent" {
		t.Errorf("no sign for an hour: %v", v)
	}
}

// The program is told the version of the questions and answers, how often a question failed, and it can say why one failed.
func TestAgentJobsVersion(t *testing.T) {
	arSite(t, "ok")
	pass := arPass(t)
	arRun(t, M{})
	jobs := func() (M, string) {
		_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
		j := asM(asA(o["jobs"])[0])
		return asM(asA(j["items"])[0]), jsStr(j["ver"])
	}
	it, v1 := jobs()
	want(t, "tries", it["tries"], 0.0)
	if len(v1) != 16 {
		t.Fatalf("version %q", v1)
	}
	setKeys(t, "mb", M{"q1": M{"parts": A{}}, "new": M{}})
	if _, v2 := jobs(); v2 == v1 || v2 != bookVer("mb") {
		t.Errorf("other answers, the same version: %s %s", v1, v2)
	}
	arProgram(t, pass, "POST", "/api/agent/result", M{"kid": "k1", "book": "mb", "format": "math-results/2", "results": A{M{"id": "mb:a1:q1", "fail": "the picture cannot be read"}}})
	it, _ = jobs()
	want(t, "tries", it["tries"], 1.0)
	want(t, "why", asM(sugLoad("k1", "mb")["q1"])["fail"], "the picture cannot be read")
}

func TestAgentGeminiSettings(t *testing.T) {
	arSite(t, "ok")
	pass := arPass(t)
	get := func() M {
		_, o := apiCall(t, agentAdmin, "GET", "/api/agent/status", nil, true)
		return asM(o["geminiSet"])
	}
	put := func(b M) int { c, _ := apiCall(t, agentAdmin, "PUT", "/api/agent/gemini", b, true); return c }
	if g := get(); g["model"] != "gemini-4-carbon" || !jsEq(g["limit"], 5.0) || !jsEq(g["spent"], 0.0) {
		t.Errorf("the default: %v", g)
	}
	for _, b := range []M{{"model": "other", "limit": 5}, {"model": "gemini-3.8-flash", "limit": -1}, {"model": "gemini-3.8-flash", "limit": 1000}, {"model": "gemini-3.8-flash"}} {
		if c := put(b); c != 400 {
			t.Errorf("%v: %d", b, c)
		}
	}
	if c, _ := apiCall(t, agentAdmin, "PUT", "/api/agent/gemini", M{"model": "gemini-3.8-flash", "limit": 2}, false); c != 403 {
		t.Errorf("a child: %d", c)
	}
	put(M{"model": "gemini-3.8-flash", "limit": 2.5})
	month := time.Now().In(homeZone).Format("2006-01")
	arProgram(t, pass, "POST", "/api/agent/state", M{"spent": M{"month": month, "usd": 1.25}})
	_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	if g := asM(o["gemini"]); g["model"] != "gemini-3.8-flash" || !jsEq(g["limit"], 2.5) {
		t.Errorf("told to the program: %v", g)
	}
	want(t, "spent", get()["spent"], 1.25)
	arProgram(t, pass, "POST", "/api/agent/state", M{"spent": M{"month": "2020-01", "usd": 9}})
	want(t, "an old month", get()["spent"], 0.0)
	arPass(t)
	want(t, "a new pass keeps the limit", get()["limit"], 2.5)
}

// The same example is in p2/mark/main_test.go: the program on the Mac understands this call.
func TestAgentWakeExample(t *testing.T) {
	want(t, "the call", wakeWord(passHash("test pass"), time.Unix(1800000000, 0)), "cpe-mark 1 1800000000 cce6e3887a30008f710e4b8f3efcd49b01d709e8d405c4bb6ce093ea95377993")
}
