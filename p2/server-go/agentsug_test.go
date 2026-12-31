// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Phase 3, step 4: what the marking page needs of the suggestions of an AI.

// asSite: the three questions of arSite were handed over and the AI answered: q1 (to mark) partly right, q2 and q5 (to analyse) with a cause.
func asSite(t *testing.T, ai string) string {
	t.Helper()
	asBook(t)
	pass := arPass(t)
	arRun(t, M{})
	asResult(t, pass, ai, asSug("q1", "verdict", "partial"), asSug("q2"), asSug("q5"))
	return pass
}

func same(t *testing.T, what string, got, exp any) {
	t.Helper()
	if g, e := fmt.Sprint(got), fmt.Sprint(exp); g != e {
		t.Errorf("%s: %s, want %s", what, g, e)
	}
}

// asBook: the site of arSite, with answers and points, so that its questions are in the statistics.
func asBook(t *testing.T) {
	t.Helper()
	arSite(t, "ok")
	keys, tags := M{}, M{}
	for _, q := range []string{"q1", "q2", "q3", "q4", "q5", "q6", "q7"} {
		keys[q], tags[q] = M{"parts": A{M{"mode": "write"}}}, M{"ch": "m.mb-1", "sec": "m.mb-1-1"}
	}
	setKeys(t, "mb", keys)
	if err := os.WriteFile(filepath.Join(PRIV, "math", "mb", "tags.json"), toJSON(tags), 0o644); err != nil {
		t.Fatal(err)
	}
}

func asSug(q string, more ...string) M {
	r := M{"id": "mb:a1:" + q, "type": "slip", "step": 2, "confidence": "high", "point": "m.mb-1-1", "error": M{"zh": "错", "en": "wrong"}, "should": M{"en": "so"}, "comment": M{"zh": "评", "en": "note"}, "reading": A{"x = 1"}}
	for i := 0; i < len(more); i += 2 {
		r[more[i]] = more[i+1]
	}
	return r
}

func asResult(t *testing.T, pass, ai string, l ...any) M {
	t.Helper()
	c, o := arProgram(t, pass, "POST", "/api/agent/result", M{"kid": "k1", "book": "mb", "format": "math-results/2", "ai": ai, "results": A(l)})
	if c != 200 || len(asA(o["bad"])) != 0 {
		t.Fatalf("results: %d %v", c, o)
	}
	return o
}

func asPost(t *testing.T, path string, b M) (int, M) {
	t.Helper()
	return apiCall(t, func(c *Ctx) { markingAPI(c, "k1", "mb") }, "POST", "/api/math/ai/"+path, b, true)
}

func asGet(t *testing.T) M {
	t.Helper()
	_, o := apiCall(t, func(c *Ctx) { markingAPI(c, "k1", "mb") }, "GET", "/api/math/ai", nil, true)
	return o
}

func asList(t *testing.T) string {
	t.Helper()
	var o struct {
		Items []struct {
			S, Ex, State string
			AI           *struct{ St, Src, Mark, Conf, Why, At string }
		}
	}
	if c := statsGet(t, "/api/stats/marking?kid=k1", true, &o); c != 200 {
		t.Fatalf("list %d", c)
	}
	l := []string{}
	for _, x := range o.Items {
		s := x.Ex + " " + x.State
		if x.AI != nil {
			s = strings.Join(strings.Fields(s+" "+x.AI.St+" "+x.AI.Src+" "+x.AI.Mark+" "+x.AI.Conf+" "+x.AI.Why), " ")
		}
		l = append(l, s)
	}
	return strings.Join(l, ", ")
}

func TestAgentList(t *testing.T) {
	asBook(t)
	pass := arPass(t)
	want(t, "before", asList(t), "q1 mark, q2 ask, q5 ask, q6 done")
	arRun(t, M{})
	want(t, "queued", asList(t), "q1 mark queued, q2 ask queued, q5 ask queued, q6 done")
	asResult(t, pass, "gemini", asSug("q1", "verdict", "partial"), asSug("q2"))
	want(t, "suggested", asList(t), "q1 mark sug gemini p high, q2 cause sug gemini high, q5 ask queued, q6 done")
	for i := 0; i < 3; i++ {
		arProgram(t, pass, "POST", "/api/agent/result", M{"kid": "k1", "book": "mb", "format": "math-results/2", "results": A{M{"id": "mb:a1:q5", "fail": "no picture"}}})
	}
	want(t, "given up: it can be ticked again", asList(t), "q1 mark sug gemini p high, q2 cause sug gemini high, q5 ask fail no picture, q6 done")
	var o struct{ Wait int }
	statsGet(t, "/api/stats/overview?kid=k1", true, &o)
	want(t, "a suggestion changes no number of the home page", o.Wait, 1)
	if c, b := statsBody("/api/stats/marking?kid=k1", false); c != 403 || strings.Contains(b, "sug") {
		t.Errorf("a child: %d %s", c, b)
	}
	// marked by the parent on another page: the cause is not offered any more when the answer counts as right
	st := load("k1", "mb")
	asM(asM(asA(st["attempts"])[0])["marks"])["q2|0"] = "c"
	save("k1", "mb", st)
	want(t, "an old suggestion is not shown", asList(t), "q1 mark sug gemini p high, q5 ask fail no picture, q2 done, q6 done")
}

func TestAgentListGivenUp(t *testing.T) {
	asBook(t)
	pass := arPass(t)
	arRun(t, M{})
	for i := 0; i < 3; i++ {
		arProgram(t, pass, "POST", "/api/agent/result", M{"kid": "k1", "book": "mb", "format": "math-results/2", "results": A{M{"id": "mb:a1:q1", "fail": "no picture"}}})
	}
	want(t, "given up", asList(t), "q1 mark fail no picture, q2 ask queued, q5 ask queued, q6 done")
}

// Two devices: what is confirmed is what was on the screen.
func TestAgentConfirmSame(t *testing.T) {
	pass := asSite(t, "claude")
	at := asM(asM(asM(asGet(t)["q"])["q1"])["sug"])["at"]
	arRun(t, M{"ids": A{"mb:a1:q1"}})
	time.Sleep(5 * time.Millisecond)
	asResult(t, pass, "claude", asSug("q1", "verdict", "wrong"))
	if c, _ := asPost(t, "confirm", M{"items": A{M{"q": "q1", "at": at, "verdict": "p"}}}); c != 409 {
		t.Errorf("another suggestion came in between: %d", c)
	}
	want(t, "nothing is marked", asList(t), "q1 mark sug claude w high, q2 cause sug claude high, q5 cause sug claude high, q6 done")
	at = asM(asM(asM(asGet(t)["q"])["q1"])["sug"])["at"]
	if c, o := asPost(t, "confirm", M{"items": A{M{"q": "q1", "at": at, "verdict": "p"}}}); c != 200 {
		t.Errorf("the one on the screen: %d %v", c, o)
	}
	want(t, "marked", asList(t), "q2 cause sug claude high, q5 cause sug claude high, q1 done, q6 done")
}

// A cause the parent does not want is not asked for again by itself, and the page does not get it any more.
func TestAgentDrop(t *testing.T) {
	pass := asSite(t, "claude")
	_, o := asPost(t, "drop", M{"items": A{M{"q": "q2"}}})
	if asM(o["q"])["q2"] != nil || asM(o["q"])["q5"] == nil {
		t.Errorf("dropped: %v", o)
	}
	same(t, "ready", arView(t)["ready"], M{"mark": 0, "analyse": 0})
	arRun(t, M{"ids": A{"mb:a1:q2"}})
	want(t, "asked for by hand", arQueued(), "q2:analyse:claude")
	for i := 0; i < 3; i++ {
		arProgram(t, pass, "POST", "/api/agent/result", M{"kid": "k1", "book": "mb", "format": "math-results/2", "results": A{M{"id": "mb:a1:q2", "fail": "no picture"}}})
	}
	want(t, "asked for again, and it failed: that can be seen", asM(asM(asGet(t)["q"])["q2"])["fail"], "no picture")
}

func TestAgentAgree(t *testing.T) {
	asSite(t, "gemini")
	agree := func() any {
		_, o := apiCall(t, agentAdmin, "GET", "/api/agent/status?agree=1", nil, true)
		return o["agree"]
	}
	same(t, "nothing yet", agree(), M{"claude": M{"n": 0, "same": 0}, "gemini": M{"n": 0, "same": 0}})
	asPost(t, "confirm", M{"items": A{M{"q": "q1"}}}) // a mark and its cause are one suggestion
	same(t, "agreed", agree(), M{"claude": M{"n": 0, "same": 0}, "gemini": M{"n": 1, "same": 1}})
	asPost(t, "confirm", M{"items": A{M{"q": "q2", "type": "misread"}}})
	same(t, "another cause", agree(), M{"claude": M{"n": 0, "same": 0}, "gemini": M{"n": 2, "same": 1}})
	asPost(t, "drop", M{"items": A{M{"q": "q5"}}})
	same(t, "dropped", agree(), M{"claude": M{"n": 0, "same": 0}, "gemini": M{"n": 3, "same": 1}})
	_, o := apiCall(t, agentAdmin, "GET", "/api/agent/status", nil, true)
	want(t, "only when asked for", o["agree"], nil)
}

func TestAgentAgreeChangedMark(t *testing.T) {
	asSite(t, "claude")
	asPost(t, "confirm", M{"items": A{M{"q": "q1", "verdict": "w"}}})
	_, o := apiCall(t, agentAdmin, "GET", "/api/agent/status?agree=1", nil, true)
	same(t, "another mark", asM(o["agree"])["claude"], M{"n": 1, "same": 0})
}

// The page shows the points by name, and can offer the points of the question.
func TestAgentPointNames(t *testing.T) {
	asSite(t, "claude")
	o := asGet(t)
	want(t, "the name", asM(asM(o["points"])["m.mb-1-1"])["zh"], "角")
}

func TestAgentPing(t *testing.T) {
	ping := func(said string) {
		t.Helper()
		if c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/ping", M{}, true); c != 200 {
			t.Fatalf("ping %d", c)
		}
		_, o := apiCall(t, agentAdmin, "GET", "/api/agent/status", nil, true)
		want(t, "the Mac says", asM(o["ping"])["said"], said)
	}
	for mac, said := range map[string]string{"ok": "ok", "busy": "busy", "pass": "pass", "": "none"} {
		arSite(t, mac)
		if c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/ping", M{}, true); c != 409 {
			t.Errorf("without a pass: %d", c)
		}
		if c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/ping", M{}, false); c != 403 {
			t.Errorf("a child: %d", c)
		}
		arPass(t)
		ping(said)
	}
	wakeGo = func(func()) {} // the server was started again before the answer came
	ping("calling")
	cfg := readM(agentFile())
	asM(cfg["ping"])["at"] = time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	writeJ(agentFile(), cfg)
	_, o := apiCall(t, agentAdmin, "GET", "/api/agent/status", nil, true)
	want(t, "no answer", asM(o["ping"])["said"], "none")
}

// What the AI could not tell is neither right nor wrong of it.
func TestAgentAgreeUnclear(t *testing.T) {
	asBook(t)
	pass := arPass(t)
	arRun(t, M{})
	asResult(t, pass, "claude", asSug("q1", "verdict", "unclear"), asSug("q2", "type", "unclear"), asSug("q5"))
	want(t, "the list", asList(t), "q1 mark sug claude high, q2 cause sug claude high, q5 cause sug claude high, q6 done")
	asPost(t, "confirm", M{"items": A{M{"q": "q1", "verdict": "p"}, M{"q": "q5"}}})
	asPost(t, "drop", M{"items": A{M{"q": "q2"}}})
	_, o := apiCall(t, agentAdmin, "GET", "/api/agent/status?agree=1", nil, true)
	same(t, "counted", asM(o["agree"])["claude"], M{"n": 1, "same": 1})
	same(t, "not asked for again", arView(t)["ready"], M{"mark": 0, "analyse": 0})
}

// "Try again" is for the whole run, also from the page of the other child; and so is "give it to Gemini". One question alone moves only itself.
func TestAgentRunAgainForAll(t *testing.T) {
	asBook(t)
	arPass(t)
	cfg := readM(agentFile())
	cfg["gemini"] = true
	writeJ(agentFile(), cfg)
	arRun(t, M{})
	n := 0
	wakeGo = func(func()) { n++ }
	if c, _ := arRun(t, M{"kid": "k2", "again": true}); c != 200 || n != 1 {
		t.Errorf("the Mac is called for what is left: %d, %d calls", c, n)
	}
	arRun(t, M{"ids": A{"mb:a1:q2"}, "ai": "gemini"})
	want(t, "one question", arQueued(), "q1:mark:claude q2:analyse:gemini q5:analyse:claude")
	arRun(t, M{"kid": "k2", "ai": "gemini", "again": true})
	want(t, "all that is left", arQueued(), "q1:mark:gemini q2:analyse:gemini q5:analyse:gemini")
}
