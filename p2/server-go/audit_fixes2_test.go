// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAuditFixes2GeminiRetryAndSwitch(t *testing.T) {
	stSite(t)
	oldWake := wakeGo
	wakeGo = func(f func()) {}
	defer func() { wakeGo = oldWake }()

	if err := os.MkdirAll(filepath.Join(PUB, "mathbooks", "mb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(PRIV, "math", "mb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(PUB, "mathbooks", "mb", "book.json"), toJSON(M{
		"id": "mb", "title": "Math",
		"chapters": A{M{"n": 1, "sets": A{M{"id": "1.1", "title": "S", "qids": A{"1.1.1"}}}}},
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(PRIV, "math", "mb", "keys.json"), toJSON(M{
		"1.1.1": M{"type": "exercise", "parts": A{M{"mode": "self"}}},
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", "2026-12-20T00:00:00Z", mRound("2026-12-20T00:00:00Z", "1.1.1", "w"))}})
	writeJ(agentFile(), M{"hash": "deadbeef", "gemini": false})

	decodeMust := func(b []byte) any {
		var v any
		_ = json.Unmarshal(b, &v)
		return v
	}
	par := func(method, path string, body M) (int, M) {
		b := []byte{}
		if body != nil {
			b = toJSON(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		rec := httptest.NewRecorder()
		c := &Ctx{w: &rw{ResponseWriter: rec}, r: req, path: path, method: method, raw: b, me: &Sess{Role: "parent", ID: "parent"}, parent: true}
		agentAdmin(c)
		return rec.Code, asM(decodeMust(rec.Body.Bytes()))
	}

	// 1. Start a subscription Gemini marking run (gemini-4-neon, no paid key)
	code, resp := par("POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-neon", "effort": "medium", "ids": A{"mb:a1:1.1.1"},
	})
	if code != 200 {
		t.Fatalf("start gemini-4-neon run: code=%d resp=%v", code, resp)
	}
	// Simulate stopped run
	cfg := readM(agentFile())
	asM(cfg["run"])["state"], asM(cfg["run"])["why"] = "stopped", "limit"
	writeJ(agentFile(), cfg)

	// GET /api/agent/run exposes model & effort
	code, view := par("GET", "/api/agent/run", nil)
	if code != 200 || view["model"] != "gemini-4-neon" || view["effort"] != "medium" {
		t.Fatalf("runView missing model/effort: code=%d view=%v", code, view)
	}

	// 2. Retry WITHOUT model field inherits gemini-4-neon (must NOT return 409 no key)
	code, resp = par("POST", "/api/agent/run", M{"kid": "k1", "ai": "gemini", "again": true})
	if code != 200 {
		t.Fatalf("retry gemini-4-neon without model failed: code=%d resp=%v", code, resp)
	}
	e := asM(sugLoad("k1", "mb")["1.1.1"])
	if e["ai"] != "gemini" || e["model"] != "gemini-4-neon" {
		t.Fatalf("retry changed queued suggestion unexpectedly: %v", e)
	}

	// 3. Switch unfinished run to Claude Opus 5.6: updates BOTH ai and model/effort
	code, resp = par("POST", "/api/agent/run", M{"kid": "k1", "ai": "claude", "model": "claude-opus-5-6", "effort": "high", "again": true})
	if code != 200 {
		t.Fatalf("switch to claude failed: code=%d resp=%v", code, resp)
	}
	e = asM(sugLoad("k1", "mb")["1.1.1"])
	if e["ai"] != "claude" || e["model"] != "claude-opus-5-6" || e["effort"] != "high" {
		t.Fatalf("switch did not update queued suggestion model/effort: %v", e)
	}

	// 4. Retry a stopped gemini-4-carbon lesson run WITHOUT model or kind
	writeJ(agentFile(), M{"hash": "deadbeef", "gemini": false})
	code, resp = par("POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-carbon", "effort": "medium", "kind": "lesson", "ids": A{"mb:a1:1.1.1"},
	})
	if code != 200 {
		t.Fatalf("start gemini-4-carbon lesson run: code=%d resp=%v", code, resp)
	}
	code, resp = par("POST", "/api/agent/run", M{"kid": "k1", "ai": "gemini", "again": true})
	if code != 200 {
		t.Fatalf("retry gemini-4-carbon lesson without model/kind failed: code=%d resp=%v", code, resp)
	}
	// Switch lesson run to Claude
	code, resp = par("POST", "/api/agent/run", M{"kid": "k1", "ai": "claude", "model": "claude-opus-5-6", "effort": "medium", "again": true})
	if code != 200 {
		t.Fatalf("switch lesson run to claude failed: code=%d resp=%v", code, resp)
	}
	le := asM(lessonLoad("k1", "mb")["1.1.1"])
	if le["ai"] != "claude" || le["model"] != "claude-opus-5-6" {
		t.Fatalf("lesson switch did not update queued lesson model: %v", le)
	}
}

func TestAuditFixes2ConcurrentLoginLockout(t *testing.T) {
	stSite(t)
	USERS, SESS = filepath.Join(DATA, "users.json"), filepath.Join(DATA, "sessions.json")
	sessions = map[string]*Sess{}
	s, h := mkPin("1234")
	users = &Users{Parent: &Pin{Salt: s, Hash: h}, Kids: []*Kid{}}
	saveUsers()
	fails = map[string]*failRec{}

	var n401, n429 atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			body := []byte(`{"who":"parent","pin":"0000"}`)
			req := httptest.NewRequest("POST", "/api/login", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			handler(rec, req)
			switch rec.Code {
			case 401:
				n401.Add(1)
			case 429:
				n429.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if n401.Load() > 5 || n401.Load() == 0 {
		t.Fatalf("expected 1..5 401 responses under concurrent attack, got 401=%d 429=%d", n401.Load(), n429.Load())
	}
	if n401.Load()+n429.Load() != 20 {
		t.Fatalf("expected all 20 to be 401 or 429, got 401=%d 429=%d", n401.Load(), n429.Load())
	}
	// Correct PIN must now be blocked with 429 while locked
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest("POST", "/api/login", bytes.NewReader([]byte(`{"who":"parent","pin":"1234"}`))))
	if rec.Code != 429 {
		t.Fatalf("correct PIN should be blocked during lockout, got %d", rec.Code)
	}
}

type blockingRW struct {
	hdr     http.Header
	code    int
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *blockingRW) Header() http.Header { return b.hdr }
func (b *blockingRW) WriteHeader(c int)   { b.code = c }
func (b *blockingRW) Write(p []byte) (int, error) {
	b.once.Do(func() { close(b.entered) })
	<-b.release
	return len(p), nil
}

func TestAuditFixes2SlowClientDoesNotBlockLock(t *testing.T) {
	stSite(t)
	bw := &blockingRW{hdr: make(http.Header), entered: make(chan struct{}), release: make(chan struct{})}
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler(bw, httptest.NewRequest("GET", "/api/me", nil))
	}()
	select {
	case <-bw.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("slow writer was never entered")
	}

	fastDone := make(chan int, 1)
	go func() {
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest("GET", "/api/me", nil))
		fastDone <- rec.Code
	}()
	select {
	case code := <-fastDone:
		if code != 200 {
			t.Fatalf("fast /api/me returned %d", code)
		}
	case <-time.After(500 * time.Millisecond):
		close(bw.release)
		t.Fatal("slow client blocked global lock for another /api/me request")
	}
	close(bw.release)
	<-done
}

func TestAuditFixes2MixedRunRetryPreservesModels(t *testing.T) {
	stSite(t)
	oldWake := wakeGo
	wakeGo = func(f func()) {}
	defer func() { wakeGo = oldWake }()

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

	decodeMust := func(b []byte) any {
		var v any
		_ = json.Unmarshal(b, &v)
		return v
	}
	par := func(method, path string, body M) (int, M) {
		b := []byte{}
		if body != nil {
			b = toJSON(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		rec := httptest.NewRecorder()
		c := &Ctx{w: &rw{ResponseWriter: rec}, r: req, path: path, method: method, raw: b, me: &Sess{Role: "parent", ID: "parent"}, parent: true}
		agentAdmin(c)
		return rec.Code, asM(decodeMust(rec.Body.Bytes()))
	}

	// Order 1: marking (gemini-4-neon) then lesson (gemini-4-carbon)
	if code, resp := par("POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-neon", "effort": "high", "ids": A{"mb:a1:1.1.1"},
	}); code != 200 {
		t.Fatalf("queue marking: %d %v", code, resp)
	}
	if code, resp := par("POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-carbon", "effort": "medium", "kind": "lesson", "ids": A{"mb:a1:1.1.2"},
	}); code != 200 {
		t.Fatalf("queue lesson: %d %v", code, resp)
	}
	cfg := readM(agentFile())
	asM(cfg["run"])["state"], asM(cfg["run"])["why"] = "stopped", "limit"
	writeJ(agentFile(), cfg)

	// Retry with run.model (gemini-4-carbon) must succeed and preserve BOTH models
	if code, resp := par("POST", "/api/agent/run", M{"kid": "k1", "ai": "gemini", "model": "gemini-4-carbon", "effort": "medium", "again": true}); code != 200 {
		t.Fatalf("retry mixed run with carbon model failed: %d %v", code, resp)
	}
	if m := asM(sugLoad("k1", "mb")["1.1.1"]); m["model"] != "gemini-4-neon" || m["effort"] != "high" {
		t.Fatalf("marking model overwritten on retry: %v", m)
	}
	if l := asM(lessonLoad("k1", "mb")["1.1.2"]); l["model"] != "gemini-4-carbon" || l["effort"] != "medium" {
		t.Fatalf("lesson model overwritten on retry: %v", l)
	}

	// Retry without model must also succeed and preserve BOTH models
	if code, resp := par("POST", "/api/agent/run", M{"kid": "k1", "ai": "gemini", "again": true}); code != 200 {
		t.Fatalf("retry mixed run without model failed: %d %v", code, resp)
	}
	if m := asM(sugLoad("k1", "mb")["1.1.1"]); m["model"] != "gemini-4-neon" {
		t.Fatalf("marking model overwritten on empty-model retry: %v", m)
	}
	if l := asM(lessonLoad("k1", "mb")["1.1.2"]); l["model"] != "gemini-4-carbon" {
		t.Fatalf("lesson model overwritten on empty-model retry: %v", l)
	}

	// Order 2: switch mixed run to Claude, then retry with Claude -> still ok; trying to switch mixed run to carbon -> 409
	if code, resp := par("POST", "/api/agent/run", M{"kid": "k1", "ai": "claude", "model": "claude-opus-5-6", "effort": "medium", "again": true}); code != 200 {
		t.Fatalf("switch mixed run to claude failed: %d %v", code, resp)
	}
	if code, _ := par("POST", "/api/agent/run", M{"kid": "k1", "ai": "gemini", "model": "gemini-4-carbon", "effort": "medium", "again": true}); code != 409 {
		t.Fatalf("switching mixed run to lesson-only carbon should return 409, got %d", code)
	}
	if code, resp := par("POST", "/api/agent/run", M{"kid": "k1", "ai": "gemini", "model": "gemini-4-neon", "effort": "medium", "again": true}); code != 200 {
		t.Fatalf("switching mixed run to neon failed: %d %v", code, resp)
	}
	if m := asM(sugLoad("k1", "mb")["1.1.1"]); m["ai"] != "gemini" || m["model"] != "gemini-4-neon" {
		t.Fatalf("marking not switched to neon: %v", m)
	}
	if l := asM(lessonLoad("k1", "mb")["1.1.2"]); l["ai"] != "gemini" || l["model"] != "gemini-4-neon" {
		t.Fatalf("lesson not switched to neon: %v", l)
	}
}

func TestAuditFixes2DeleteAttemptClearsQueuedLesson(t *testing.T) {
	stSite(t)
	oldWake := wakeGo
	wakeGo = func(f func()) {}
	defer func() { wakeGo = oldWake }()

	if err := os.MkdirAll(filepath.Join(PUB, "mathbooks", "mb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(PRIV, "math", "mb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(PUB, "mathbooks", "mb", "book.json"), toJSON(M{
		"id": "mb", "title": "Math",
		"chapters": A{M{"n": 1, "sets": A{M{"id": "1.1", "title": "S", "qids": A{"1.1.1"}}}}},
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(PRIV, "math", "mb", "keys.json"), toJSON(M{
		"1.1.1": M{"type": "exercise", "parts": A{M{"mode": "self"}}},
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", "2026-12-20T00:00:00Z", mRound("2026-12-20T00:00:00Z", "1.1.1", "w"))}})
	writeJ(agentFile(), M{"hash": "deadbeef", "gemini": false})

	decodeMust := func(b []byte) any {
		var v any
		_ = json.Unmarshal(b, &v)
		return v
	}
	par := func(method, path string, body M) (int, M) {
		b := []byte{}
		if body != nil {
			b = toJSON(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		rec := httptest.NewRecorder()
		c := &Ctx{w: &rw{ResponseWriter: rec}, r: req, path: path, method: method, raw: b, me: &Sess{Role: "parent", ID: "parent"}, parent: true}
		agentAdmin(c)
		return rec.Code, asM(decodeMust(rec.Body.Bytes()))
	}

	if code, resp := par("POST", "/api/agent/run", M{
		"kid": "k1", "ai": "gemini", "model": "gemini-4-carbon", "effort": "medium", "kind": "lesson", "ids": A{"mb:a1:1.1.1"},
	}); code != 200 {
		t.Fatalf("queue lesson: %d %v", code, resp)
	}
	if _, view := par("GET", "/api/agent/run", nil); jsNumOr0(view["left"]) != 1 {
		t.Fatalf("expected left=1 before delete, got %v", view)
	}

	// Simulate deleting attempt via PATCH /api/math/attempt?book=mb&kid=k1
	rawDel := toJSON(M{"attempt": "a1", "del": true})
	req := httptest.NewRequest("PATCH", "/api/math/attempt?book=mb&kid=k1", bytes.NewReader(rawDel))
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, r: req, path: "/api/math/attempt", method: "PATCH", q: req.URL.Query(), raw: rawDel, me: &Sess{Role: "parent", ID: "parent"}, parent: true}
	mathAPI(c)
	if rec.Code != 200 {
		t.Fatalf("delete attempt failed: %d %s", rec.Code, rec.Body.String())
	}

	if _, view := par("GET", "/api/agent/run", nil); jsNumOr0(view["left"]) != 0 || view["state"] != "done" {
		t.Fatalf("expected left=0 state=done after deleting attempt, got %v", view)
	}
	if truthy(asM(lessonLoad("k1", "mb")["1.1.1"])["auto"]) {
		t.Fatalf("expected lesson auto flag cleared after delete")
	}
}
