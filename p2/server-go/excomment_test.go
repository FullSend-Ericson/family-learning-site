// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"
)

// Phase 2: the comment of a parent on a French exercise, in Chinese, English and French.
func exCall(t *testing.T, method, path string, body M, parent bool) (int, M) {
	t.Helper()
	u, _ := url.Parse(path)
	raw, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	me := &Sess{Role: "kid", ID: "k1"}
	if parent {
		me = &Sess{Role: "parent"}
	}
	exAPI(&Ctx{w: &rw{ResponseWriter: rec}, method: method, path: u.Path, q: u.Query(), raw: raw, parent: parent, me: me})
	o := M{}
	json.Unmarshal(rec.Body.Bytes(), &o)
	return rec.Code, o
}

func TestExComment(t *testing.T) {
	fillKid(t)
	const e1, e2 = "/api/ex/fb/e1", "/api/ex/fb/e2"
	before := exLoad("k1", "fb", "e2")
	c, o := exCall(t, "POST", e2+"/comment?kid=k1", M{"zh": " 很好 ", "en": "", "fr": "Très bien"}, true)
	if x := asM(o["comment"]); c != 200 || x["zh"] != "很好" || x["fr"] != "Très bien" || x["en"] != nil {
		t.Fatalf("saved: %d %v", c, o)
	}
	after := exLoad("k1", "fb", "e2")
	if after.V != before.V || after.UpdatedAt != before.UpdatedAt || after.SchemaVersion != recSchema {
		t.Errorf("a comment changes neither version nor day: %d %s, then %d %s (schema %d)", before.V, before.UpdatedAt, after.V, after.UpdatedAt, after.SchemaVersion)
	}
	if _, o = exCall(t, "GET", e2, nil, false); asM(o["comment"])["zh"] != "很好" {
		t.Errorf("finished: the child sees it: %v", o["comment"])
	}
	if c, o = exCall(t, "POST", e2+"/comment?kid=k1", M{"zh": " "}, true); c != 200 || o["comment"] != nil || exLoad("k1", "fb", "e2").Comment != nil {
		t.Errorf("empty takes it away: %d %v", c, o["comment"])
	}
	if c, _ = exCall(t, "POST", e2+"/comment", M{"zh": "x"}, false); c != 403 || exLoad("k1", "fb", "e2").Comment != nil {
		t.Errorf("a child gets %d", c)
	}

	// still correcting: the comment may hold the answer, the child does not get it
	putEx(&ExRec{ID: "e1", V: 7, State: "open", UpdatedAt: d1, Rounds: []ExRound{rnd(d1, 60, "101-")}})
	if c, o = exCall(t, "POST", e1+"/comment?kid=k1", M{"en": "the answer is est"}, true); c != 200 || o["comment"] == nil {
		t.Errorf("open, parent: %d %v", c, o["comment"])
	}
	if _, o = exCall(t, "GET", e1, nil, false); o["comment"] != nil {
		t.Errorf("not finished, the child got %v", o["comment"])
	}

	// from blank again: the comment stays with the old answers; the child does not get it while working
	if c, o = exCall(t, "POST", e1+"/redo?kid=k1", M{}, true); c != 200 || o["comment"] != nil {
		t.Errorf("redo: %d %v", c, o["comment"])
	}
	r := exLoad("k1", "fb", "e1")
	if len(r.Runs) != 1 || r.Runs[0].Comment == nil || r.Runs[0].Comment.En != "the answer is est" {
		t.Errorf("runs %+v", r.Runs)
	}
	runs := func(parent bool) any {
		_, o := exCall(t, "GET", e1+"?kid=k1", nil, parent)
		return asM(asA(o["runs"])[0])["comment"]
	}
	if runs(true) == nil || runs(false) != nil {
		t.Errorf("earlier run: parent %v, child %v", runs(true), runs(false))
	}

	// nothing handed in: nothing to comment on
	if c, _ = exCall(t, "POST", e1+"/comment?kid=k1", M{"zh": "x"}, true); c != 400 {
		t.Errorf("blank again: %d", c)
	}
	if c, _ = exCall(t, "POST", "/api/ex/fb/e4/comment?kid=k1", M{"zh": "x"}, true); c != 400 && c != 404 {
		t.Errorf("not started: %d", c)
	}
	if c, _ = exCall(t, "GET", e2+"/comment?kid=k1", nil, true); c != 405 {
		t.Errorf("GET: %d", c)
	}
}
