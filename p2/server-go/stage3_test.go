// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func gunzipAll(t *testing.T, b []byte) []byte {
	t.Helper()
	gr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer gr.Close()
	out, err := io.ReadAll(gr)
	if err != nil {
		t.Fatalf("gunzip read: %v", err)
	}
	return out
}

func TestStage3SecurityHeadersAndGzip(t *testing.T) {
	stSite(t)
	body := strings.Repeat("var x = 'hello world';\n", 60)
	jsFile := filepath.Join(PUB, "big.js")
	if err := os.WriteFile(jsFile, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Static JS without Accept-Encoding: uncompressed + security headers + Last-Modified
	req := httptest.NewRequest("GET", "/big.js", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)
	res := rec.Result()
	if res.StatusCode != 200 {
		t.Fatalf("static status=%d", res.StatusCode)
	}
	if res.Header.Get("X-Content-Type-Options") != "nosniff" ||
		res.Header.Get("X-Frame-Options") != "SAMEORIGIN" ||
		res.Header.Get("Referrer-Policy") != "same-origin" {
		t.Fatalf("missing security headers: %v", res.Header)
	}
	if res.Header.Get("Content-Encoding") != "" {
		t.Fatalf("unexpected gzip without Accept-Encoding: %q", res.Header.Get("Content-Encoding"))
	}
	if rec.Body.String() != body {
		t.Fatalf("static body mismatch")
	}
	lm := res.Header.Get("Last-Modified")
	if lm == "" {
		t.Fatalf("missing Last-Modified header")
	}

	// 2. If-Modified-Since returns 304 (plain and gzip)
	for _, ae := range []string{"", "gzip"} {
		r2 := httptest.NewRequest("GET", "/big.js", nil)
		r2.Header.Set("If-Modified-Since", lm)
		if ae != "" {
			r2.Header.Set("Accept-Encoding", ae)
		}
		w2 := httptest.NewRecorder()
		handler(w2, r2)
		if w2.Code != 304 {
			t.Fatalf("If-Modified-Since (ae=%q): want 304, got %d", ae, w2.Code)
		}
	}

	// 3. Static JS with Accept-Encoding: gzip
	r3 := httptest.NewRequest("GET", "/big.js", nil)
	r3.Header.Set("Accept-Encoding", "gzip, deflate")
	w3 := httptest.NewRecorder()
	handler(w3, r3)
	if w3.Code != 200 || w3.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("want gzip 200, got %d enc=%q", w3.Code, w3.Header().Get("Content-Encoding"))
	}
	if w3.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("want Vary: Accept-Encoding, got %q", w3.Header().Get("Vary"))
	}
	if got := string(gunzipAll(t, w3.Body.Bytes())); got != body {
		t.Fatalf("gunzipped body mismatch")
	}

	// 4. Range request returns 206 uncompressed even when Accept-Encoding: gzip is set
	r4 := httptest.NewRequest("GET", "/big.js", nil)
	r4.Header.Set("Accept-Encoding", "gzip")
	r4.Header.Set("Range", "bytes=0-9")
	w4 := httptest.NewRecorder()
	handler(w4, r4)
	if w4.Code != 206 || w4.Header().Get("Content-Encoding") != "" || w4.Body.String() != body[:10] {
		t.Fatalf("range 206 mismatch: code=%d enc=%q body=%q", w4.Code, w4.Header().Get("Content-Encoding"), w4.Body.String())
	}

	// 5. Invalid Range returns 416
	r5 := httptest.NewRequest("GET", "/big.js", nil)
	r5.Header.Set("Range", "bytes=999999-1000000")
	w5 := httptest.NewRecorder()
	handler(w5, r5)
	if w5.Code != 416 {
		t.Fatalf("invalid range: want 416, got %d", w5.Code)
	}

	// 6. HEAD returns 200 with empty body and Content-Length
	r6 := httptest.NewRequest("HEAD", "/big.js", nil)
	r6.Header.Set("Accept-Encoding", "gzip")
	w6 := httptest.NewRecorder()
	handler(w6, r6)
	if w6.Code != 200 || w6.Body.Len() != 0 || w6.Header().Get("Content-Encoding") != "" {
		t.Fatalf("HEAD mismatch: code=%d len=%d enc=%q", w6.Code, w6.Body.Len(), w6.Header().Get("Content-Encoding"))
	}

	// 7. API JSON gzip >=512B when requested, plain otherwise, plus security headers
	payload := M{"data": strings.Repeat("abcdefghij", 100)}
	apiReq := httptest.NewRequest("GET", "/api/me", nil)
	apiReq.Header.Set("Accept-Encoding", "gzip")
	apiRec := httptest.NewRecorder()
	send(&Ctx{w: &rw{ResponseWriter: apiRec}, r: apiReq}, 200, payload, nil)
	if apiRec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("API JSON >=512B should gzip")
	}
	if !bytes.Equal(gunzipAll(t, apiRec.Body.Bytes()), toJSON(payload)) {
		t.Fatalf("API gunzipped JSON mismatch")
	}
	apiPlain := httptest.NewRecorder()
	send(&Ctx{w: &rw{ResponseWriter: apiPlain}, r: httptest.NewRequest("GET", "/api/me", nil)}, 200, payload, nil)
	if apiPlain.Header().Get("Content-Encoding") != "" {
		t.Fatalf("API JSON without Accept-Encoding should not gzip")
	}

	// API handler security headers
	hReq := httptest.NewRequest("GET", "/api/me", nil)
	hRec := httptest.NewRecorder()
	handler(hRec, hReq)
	if hRec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("API route missing security headers")
	}
}

func TestStage3BooksCacheRefresh(t *testing.T) {
	stSite(t)
	dir := filepath.Join(PUB, "books", "cachebk")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	mf := filepath.Join(dir, "meta.json")
	if err := os.WriteFile(mf, []byte(`{"id":"cachebk","title":"Old Title","order":1,"tests":[1]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	find := func() string {
		for _, b := range books() {
			if b.ID == "cachebk" {
				return b.Title
			}
		}
		return ""
	}
	if got := find(); got != "Old Title" {
		t.Fatalf("want Old Title, got %q", got)
	}
	if err := os.WriteFile(mf, []byte(`{"id":"cachebk","title":"Updated Book Title","order":1,"tests":[1]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(mf, later, later)
	if got := find(); got != "Updated Book Title" {
		t.Fatalf("cache did not refresh: want Updated Book Title, got %q", got)
	}
}

func TestStage3CheckMediaLockFree(t *testing.T) {
	stSite(t)
	if err := os.MkdirAll(filepath.Join(PRIV, "media"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(PRIV, "media-files"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(PRIV, "media-files", "ok.vtt"), []byte("WEBVTT\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	list := `{"ok":{"local":"ok.vtt","size":7},"missing":{"local":"nope.vtt","size":5}}`
	if err := os.WriteFile(filepath.Join(PRIV, "media", "mtest.json"), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan []string, 1)
	go func() { done <- checkMedia() }()
	_ = mediaList("mtest")
	bad := <-done
	if len(bad) != 1 || bad[0] != "mtest/missing" {
		t.Fatalf("want [mtest/missing], got %v", bad)
	}
}

func TestStage3ExPresent(t *testing.T) {
	stSite(t)
	d := exDir("k1", "fb")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "e1.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "note.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	have := exPresent("k1", "fb")
	if !have["e1"] || have["e2"] || have["note"] || len(have) != 1 {
		t.Fatalf("unexpected exPresent map: %v", have)
	}
}
