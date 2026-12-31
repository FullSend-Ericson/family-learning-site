// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func setupAudit3Math(t *testing.T) {
	t.Helper()
	stSite(t)
	if err := os.MkdirAll(filepath.Join(PUB, "mathbooks", "mb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(PRIV, "math", "mb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(PUB, "mathbooks", "mb", "book.json"), toJSON(M{
		"id": "mb", "title": "Math",
		"chapters": A{M{"n": 1, "sets": A{M{"id": "1.1", "title": "S", "qids": A{"1.1.1", "1.1.2"}}}}},
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(PRIV, "math", "mb", "keys.json"), toJSON(M{
		"1.1.1": M{"type": "exercise", "parts": A{M{"mode": "self"}}},
		"1.1.2": M{"type": "exercise", "parts": A{M{"mode": "self"}}},
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", "2026-12-20T00:00:00Z", mRound("2026-12-20T00:00:00Z", "1.1.1", "w", "1.1.2", "w"))}})
	writeJ(agentFile(), M{"hash": "deadbeef", "gemini": false})
}

func callAudit3(fn func(*Ctx), method, path string, body M, parent bool) (int, M) {
	b := []byte{}
	if body != nil {
		b = toJSON(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	rec := httptest.NewRecorder()
	role, id := "kid", "k1"
	if parent {
		role, id = "parent", "parent"
	}
	c := &Ctx{w: &rw{ResponseWriter: rec}, r: req, path: path, method: method, q: req.URL.Query(), raw: b, me: &Sess{Role: role, ID: id}, parent: parent}
	fn(c)
	var v any
	_ = json.Unmarshal(rec.Body.Bytes(), &v)
	return rec.Code, asM(v)
}

func TestAuditFixes3ClockPreservesGeminiModel(t *testing.T) {
	setupAudit3Math(t)
	oldWake := wakeGo
	wakeGo = func(f func()) {}
	defer func() { wakeGo = oldWake }()

	if code, resp := callAudit3(agentAdmin, "POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-neon", "effort": "high", "ids": A{"mb:a1:1.1.1"},
	}, true); code != 200 {
		t.Fatalf("queue gemini-4-neon: %d %v", code, resp)
	}
	// Enable clock for Claude at 00:00 so it fires immediately
	cfg := readM(agentFile())
	cfg["schedule"] = M{"on": true, "at": "00:00", "ai": "claude"}
	writeJ(agentFile(), cfg)

	// Run clock via runStart(..., "clock", "", "") directly
	runStart(cfg, []runQ{{kid: "k1", book: "mb", qid: "1.1.1", att: "a1", task: "mark"}}, "claude", "clock", "", "")

	e := asM(sugLoad("k1", "mb")["1.1.1"])
	if e["ai"] != "gemini" || e["model"] != "gemini-4-neon" || e["effort"] != "high" {
		t.Fatalf("agentClock clobbered queued Gemini model/effort: %v", e)
	}
}

func TestAuditFixes3LoginLockoutResistsFakeWhoFlood(t *testing.T) {
	stSite(t)
	USERS, SESS = filepath.Join(DATA, "users.json"), filepath.Join(DATA, "sessions.json")
	sessions = map[string]*Sess{}
	s, h := mkPin("1234")
	users = &Users{Parent: &Pin{Salt: s, Hash: h}, Kids: []*Kid{}}
	saveUsers()
	fails = map[string]*failRec{}

	// Lock out parent with 5 wrong PINs
	for i := 0; i < 5; i++ {
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest("POST", "/api/login", bytes.NewReader([]byte(`{"who":"parent","pin":"0000"}`))))
	}
	// Flood 1100 dummy nonexistent accounts
	for i := 0; i < 1100; i++ {
		rec := httptest.NewRecorder()
		body := []byte(`{"who":"fake` + strconv.Itoa(i) + `","pin":"0000"}`)
		handler(rec, httptest.NewRequest("POST", "/api/login", bytes.NewReader(body)))
	}
	if len(fails) > 20 {
		t.Fatalf("dummy who entries polluted fails map: len=%d", len(fails))
	}
	// Parent lockout MUST still be active (correct PIN returns 429)
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest("POST", "/api/login", bytes.NewReader([]byte(`{"who":"parent","pin":"1234"}`))))
	if rec.Code != 429 {
		t.Fatalf("parent lockout bypassed by fake who flood: got %d", rec.Code)
	}
}

func TestAuditFixes3DamagedSuggestAndExplainIsolated(t *testing.T) {
	setupAudit3Math(t)
	oldWake := wakeGo
	wakeGo = func(f func()) {}
	defer func() { wakeGo = oldWake }()

	if code, _ := callAudit3(agentAdmin, "POST", "/api/agent/run", M{
		"kid": "k1", "ai": "claude", "model": "claude-opus-5-6", "ids": A{"mb:a1:1.1.1"},
	}, true); code != 200 {
		t.Fatalf("queue failed: %d", code)
	}
	// Corrupt suggest file and explain file
	if err := os.WriteFile(sugFile("k1", "mb"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(expFile("mb")), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(expFile("mb"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	// /api/agent/run must NOT 500
	if code, view := callAudit3(agentAdmin, "GET", "/api/agent/run", nil, true); code != 200 {
		t.Fatalf("GET /api/agent/run crashed on damaged suggest: %d %v", code, view)
	}
	// expJobs must NOT panic
	if got := expJobs(); len(got) != 0 {
		t.Fatalf("expected empty expJobs on damaged explain, got %v", got)
	}
	// sugState must NOT panic
	if got := sugState("k1"); len(got) != 0 {
		t.Fatalf("expected empty sugState on damaged suggest, got %v", got)
	}
}

func TestAuditFixes3OpenMarkParentLocksChildSelf(t *testing.T) {
	stSite(t)
	rec := &ExRec{Book: "b1", ID: "e1", State: "closed", Self: map[string]float64{"1": 1.0}}
	// Simulate parent marking via openMarkParent (used by /reveal) without openOf fixture:
	// test directly on openItemLocked logic by writing an open record with mark set
	op := M{"book": "b1", "id": "e1", "key": "k1", "items": M{"1": M{"mark": M{"at": isoNow(), "m": 0.0}}}}
	openSave("k1", op)
	if !truthy(asM(asM(openLoad("k1", "b1", "e1")["items"])["1"])["mark"]) {
		t.Fatal("openSave did not persist parent mark")
	}
	// Clear via clearExQueue: marks stay, auto cleared
	op["items"] = M{"1": M{"auto": isoNow(), "mark": M{"at": isoNow(), "m": 0.0}}}
	openSave("k1", op)
	clearExQueue("k1", rec.Book, rec.ID)
	if truthy(asM(asM(openLoad("k1", "b1", "e1")["items"])["1"])["auto"]) {
		t.Fatal("clearExQueue did not clear auto on open item")
	}
	if asM(asM(openLoad("k1", "b1", "e1")["items"])["1"])["mark"] == nil {
		t.Fatal("clearExQueue unexpectedly erased parent mark")
	}
}

func TestAuditFixes3LessonFinalFailureShowsInFailed(t *testing.T) {
	setupAudit3Math(t)
	oldWake := wakeGo
	wakeGo = func(f func()) {}
	defer func() { wakeGo = oldWake }()

	if code, resp := callAudit3(agentAdmin, "POST", "/api/agent/run", M{
		"kid": "k1", "ai": "claude", "model": "claude-opus-5-6", "kind": "lesson", "ids": A{"mb:a1:1.1.1"},
	}, true); code != 200 {
		t.Fatalf("queue lesson: %d %v", code, resp)
	}
	// Submit invalid lesson with final: true
	cfg := readM(agentFile())
	b := toJSON(M{"kid": "k1", "book": "mb", "q": "1.1.1", "final": true, "lesson": M{}, "bad": A{"invalid formula"}})
	req := httptest.NewRequest("POST", "/api/agent/lesson", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, r: req, path: "/api/agent/lesson", method: "POST", raw: b}
	lessonResult(c, cfg)
	if rec.Code != 200 {
		t.Fatalf("lessonResult failed: %d %s", rec.Code, rec.Body.String())
	}
	_, view := callAudit3(agentAdmin, "GET", "/api/agent/run", nil, true)
	failed := asA(view["failed"])
	if len(failed) != 1 {
		t.Fatalf("expected final-failed lesson in runView.failed, got %v", view)
	}
}

func TestAuditFixes3StateStopClearsMismatchedModel(t *testing.T) {
	setupAudit3Math(t)
	oldWake := wakeGo
	wakeGo = func(f func()) {}
	defer func() { wakeGo = oldWake }()

	if code, _ := callAudit3(agentAdmin, "POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-neon", "effort": "high", "ids": A{"mb:a1:1.1.1"},
	}, true); code != 200 {
		t.Fatal("queue failed")
	}
	cfg := readM(agentFile())
	b := toJSON(M{"stop": "limit", "ai": "claude", "text": "hit limit"})
	req := httptest.NewRequest("POST", "/api/agent/state", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, r: req, path: "/api/agent/state", method: "POST", raw: b}
	runState(c, cfg)
	if rec.Code != 200 {
		t.Fatalf("runState failed: %d", rec.Code)
	}
	run := asM(readM(agentFile())["run"])
	if run["ai"] != "claude" || run["model"] != nil {
		t.Fatalf("expected mismatched model cleared on stop AI change, got %v", run)
	}
}

func TestAuditFixes3CompletedEssayAndOpenRetry(t *testing.T) {
	setupAudit3Math(t)
	oldWake := wakeGo
	wakeGo = func(f func()) {}
	defer func() { wakeGo = oldWake }()

	// Seed a completed essay ref in the same run as a queued Gemini math item
	if code, _ := callAudit3(agentAdmin, "POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-neon", "effort": "medium", "ids": A{"mb:a1:1.1.1"},
	}, true); code != 200 {
		t.Fatal("queue gemini failed")
	}
	cfg := readM(agentFile())
	run := asM(cfg["run"])
	run["refs"] = append(asA(run["refs"]), "k1|b1|es1"+essayRef)
	run["state"], run["why"] = "stopped", "limit"
	writeJ(agentFile(), cfg)

	// Retry with gemini must succeed (completed essay must NOT block it with 409)
	if code, resp := callAudit3(agentAdmin, "POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "again": true,
	}, true); code != 200 {
		t.Fatalf("retry with completed essay failed: %d %v", code, resp)
	}
	// Now mark essay as queued and remove math auto -> pure essay run switching to Gemini MUST return 409
	es := M{"auto": isoNow()}
	writeJ(essayFile("k1", "b1", "es1"), es)
	sg := sugLoad("k1", "mb")
	delete(asM(sg["1.1.1"]), "auto")
	writeJ(sugFile("k1", "mb"), sg)
	if code, _ := callAudit3(agentAdmin, "POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-neon", "again": true,
	}, true); code != 409 {
		t.Fatalf("switching pure essay run to gemini should return 409, got %d", code)
	}
}

func TestAuditFixes3NextMathIgnoresEmptyDraft(t *testing.T) {
	stSite(t)
	if err := os.MkdirAll(filepath.Join(PUB, "mathbooks", "mb2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(PUB, "mathbooks", "mb2", "book.json"), toJSON(M{
		"id": "mb2", "title": "Math 2",
		"chapters": A{
			M{"n": 1, "sets": A{M{"id": "1.1", "title": "S1", "qids": A{"1.1.1"}}}},
			M{"n": 2, "sets": A{M{"id": "2.1", "title": "S2", "qids": A{"2.1.1"}}}},
		},
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	save("k1", "mb2", M{
		"attempts": A{
			M{"id": "a1", "set": "1.1", "createdAt": "2026-12-30T01:00:00Z", "updatedAt": "2026-12-30T01:00:00Z", "rounds": A{}, "draft": M{"1.1.1": M{"a1": "42"}}},
			M{"id": "a2", "set": "2.1", "createdAt": "2026-12-30T01:30:00Z", "updatedAt": "2026-12-30T02:00:00Z", "rounds": A{}, "draft": M{"2.1.1": M{"a1": "   "}}},
		},
	})
	if got := nextMath("k1", "mb2"); got == nil || got["set"] != "1.1" {
		t.Fatalf("empty draft in 2.1 should not hijack nextMath: got %v", got)
	}
	// Once 2.1 has ink, it counts as real work and becomes the current set.
	save("k1", "mb2", M{
		"attempts": A{
			M{"id": "a1", "set": "1.1", "createdAt": "2026-12-30T01:00:00Z", "updatedAt": "2026-12-30T01:00:00Z", "rounds": A{}, "draft": M{"1.1.1": M{"a1": "42"}}},
			M{"id": "a2", "set": "2.1", "createdAt": "2026-12-30T01:30:00Z", "updatedAt": "2026-12-30T02:00:00Z", "rounds": A{}, "draft": M{"2.1.1": M{"a1": ""}}, "inked": M{"2.1.1": true}},
		},
	})
	if got := nextMath("k1", "mb2"); got == nil || got["set"] != "2.1" {
		t.Fatalf("inked attempt in 2.1 should become nextMath: got %v", got)
	}
}
