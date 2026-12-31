// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// auditRig sets up a clean isolated APP_ROOT + DATA_DIR for server unit tests.
func auditRig(t *testing.T) (dir string, parCookie string, kidID string, kidCookie string) {
	t.Helper()
	oldRoot, oldPub, oldPriv, oldData, oldUsers, oldSess := ROOT, PUB, PRIV, DATA, USERS, SESS
	oldU, oldS, oldF, oldStep := users, sessions, fails, storeStep
	dir = t.TempDir()
	ROOT = dir
	PUB = filepath.Join(dir, "public")
	PRIV = filepath.Join(dir, "private")
	DATA = filepath.Join(dir, "data")
	USERS = filepath.Join(DATA, "users.json")
	SESS = filepath.Join(DATA, "sessions.json")
	os.MkdirAll(filepath.Join(DATA, "kids"), 0755)
	os.MkdirAll(filepath.Join(PUB, "books"), 0755)
	os.MkdirAll(filepath.Join(PUB, "mathbooks"), 0755)
	os.MkdirAll(filepath.Join(PRIV, "keys"), 0755)
	os.MkdirAll(filepath.Join(PRIV, "math"), 0755)
	ps, ph := mkPin("1234")
	ks, kh := mkPin("5678")
	kidID = "ktest1"
	users = &Users{
		Parent: &Pin{Salt: ps, Hash: ph},
		Kids:   []*Kid{{ID: kidID, Name: "KidA", Salt: ks, Hash: kh}},
	}
	sessions = map[string]*Sess{}
	fails = map[string]*failRec{}
	saveUsers()
	parTok := randHex(32)
	kidTok := randHex(32)
	sessions[parTok] = &Sess{Role: "parent", ID: "parent", Exp: nowMs() + DAY}
	sessions[kidTok] = &Sess{Role: "kid", ID: kidID, Exp: nowMs() + DAY}
	saveSess()
	parCookie = COOKIE + "=" + parTok
	kidCookie = COOKIE + "=" + kidTok

	t.Cleanup(func() {
		ROOT, PUB, PRIV, DATA, USERS, SESS = oldRoot, oldPub, oldPriv, oldData, oldUsers, oldSess
		users, sessions, fails, storeStep = oldU, oldS, oldF, oldStep
		clear(jcache)
		clear(kBooks)
		clear(exSetsOf)
	})
	return dir, parCookie, kidID, kidCookie
}

func doReq(method, path, cookie string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if s, ok := body.(string); ok {
		buf.WriteString(s)
	} else if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	w := httptest.NewRecorder()
	handler(w, req)
	return w
}

func TestStaticMathUnauthBlocksExtraAndClosedBook(t *testing.T) {
	dir, _, kidID, _ := auditRig(t)
	m := filepath.Join(dir, "public", "mathbooks", "openbook")
	os.MkdirAll(m, 0755)
	meta := `{"id":"openbook","title":"Open","chapters":[{"n":1,"file":"ch01.json","xfile":"ch01x.json","sets":[{"id":"1.1","qids":["1.1.1"]},{"id":"1X","extra":true,"qids":["X1"]}]}]}`
	os.WriteFile(filepath.Join(m, "book.json"), []byte(meta), 0644)
	os.WriteFile(filepath.Join(m, "ch01.json"), []byte(`{}`), 0644)
	os.WriteFile(filepath.Join(m, "ch01x.json"), []byte(`{}`), 0644)
	os.WriteFile(filepath.Join(m, "points.json"), []byte(`{"tags":{}}`), 0644)

	// Unauthenticated must NEVER access xfile even on an open (!assign) book
	req := httptest.NewRequest("GET", "/mathbooks/openbook/ch01x.json", nil)
	if staticMath(req, "mathbooks/openbook/ch01x.json") {
		t.Errorf("unauthenticated request allowed to read xfile on open book")
	}
	// points.json stays accessible for release.py verify
	reqPts := httptest.NewRequest("GET", "/mathbooks/openbook/points.json", nil)
	if !staticMath(reqPts, "mathbooks/openbook/points.json") {
		t.Errorf("unauthenticated points.json should remain accessible for verify")
	}
	// When parent explicitly closes an open book for a kid, unauthenticated cannot bypass it to fetch chapters
	findKid(kidID).Math = map[string]bool{"openbook": false}
	reqCh := httptest.NewRequest("GET", "/mathbooks/openbook/ch01.json", nil)
	if staticMath(reqCh, "mathbooks/openbook/ch01.json") {
		t.Errorf("unauthenticated request bypassed parent-closed math book")
	}
}

func TestKeyOpenBlocksUnfinishedFrenchSet(t *testing.T) {
	dir, _, kidID, _ := auditRig(t)
	bk := "frtest"
	os.MkdirAll(filepath.Join(dir, "public", "books", bk), 0755)
	os.WriteFile(filepath.Join(dir, "public", "books", bk, "meta.json"), []byte(`{"id":"frtest","format":"ex1","course":true,"tests":[1]}`), 0644)
	os.WriteFile(filepath.Join(dir, "public", "books", bk, "course.json"), []byte(`{"sections":[{"t":"S1","les":[{"id":"l1","t":"L1","ex":[["e1","1"],["e2","2"]]}]}]}`), 0644)
	keyJSON := `{"1":{"key":{"e1":[["oui"]],"e2":[["non"]]},"spec":{"e1":{"items":[{"n":"1","slots":[1],"mark":"auto"}]},"e2":{"items":[{"n":"1","slots":[1],"mark":"auto"}]}},"info":{}}}`
	os.WriteFile(filepath.Join(dir, "private", "keys", bk+".json"), []byte(keyJSON), 0644)

	// Save e1 as closed inside set l1, while e2 is still open
	r1 := &ExRec{ID: "e1", Book: bk, State: "closed", Set: "l1", V: 1}
	exSave(kidID, r1)
	if keyOpen(kidID, bk, "e1", true) {
		t.Errorf("keyOpen leaked answer for e1 before sibling e2 in set l1 was finished")
	}
	// Once e2 is also closed, keyOpen should allow seeing the answer
	r2 := &ExRec{ID: "e2", Book: bk, State: "closed", Set: "l1", V: 1}
	exSave(kidID, r2)
	if !keyOpen(kidID, bk, "e1", true) {
		t.Errorf("keyOpen should open once whole set l1 is finished")
	}
}

func TestSafeWriteSensitivePerm0600(t *testing.T) {
	storeRig(t)
	for _, name := range []string{"users.json", "sessions.json", "agent.json"} {
		if err := store.Write(name, []byte(`{"a":1}`)); err != nil {
			t.Fatal(err)
		}
		st, err := os.Stat(filepath.Join(DATA, name))
		if err != nil {
			t.Fatal(err)
		}
		if got := st.Mode().Perm(); got != 0600 {
			t.Errorf("%s mode = %04o, want 0600", name, got)
		}
	}
	if err := store.Write("normal.json", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(filepath.Join(DATA, "normal.json"))
	if got := st.Mode().Perm(); got != 0644 {
		t.Errorf("normal.json mode = %04o, want 0644", got)
	}
}

func TestApiEntryStoragePanicReturns500(t *testing.T) {
	_, parCookie, _, _ := auditRig(t)
	// Invalid JSON must still return 400
	wBad := doReq("POST", "/api/kids", parCookie, "{bad json")
	if wBad.Code != 400 {
		t.Errorf("bad JSON status = %d, want 400", wBad.Code)
	}
	// Storage write error must return 500, NOT 400
	storeStep = func(step, f string) error {
		if step == "write" {
			return errors.New("disk full ENOSPC")
		}
		return nil
	}
	wErr := doReq("POST", "/api/kids", parCookie, M{"name": "NewKid", "pin": "9999"})
	if wErr.Code != 500 {
		t.Errorf("storage write error status = %d, want 500 (body: %s)", wErr.Code, wErr.Body.String())
	}
}

func TestPinChangeRevokesSessions(t *testing.T) {
	_, parCookie, kidID, kidCookie := auditRig(t)
	// Create a second parent session
	otherParTok := randHex(32)
	sessions[otherParTok] = &Sess{Role: "parent", ID: "parent", Exp: nowMs() + DAY}
	saveSess()
	otherParCookie := COOKIE + "=" + otherParTok

	// Parent changes PIN: current session stays valid, other parent session revoked
	w := doReq("PATCH", "/api/parent", parCookie, M{"pin": "4321"})
	if w.Code != 200 {
		t.Fatalf("PATCH /api/parent = %d %s", w.Code, w.Body.String())
	}
	if w2 := doReq("GET", "/api/kids", otherParCookie, nil); w2.Code != 401 {
		t.Errorf("old parent session still valid after PIN change: %d", w2.Code)
	}
	if w3 := doReq("GET", "/api/kids", parCookie, nil); w3.Code != 200 {
		t.Errorf("current parent session should stay valid: %d", w3.Code)
	}

	// Parent changes kid PIN: kid's existing session must be revoked
	w4 := doReq("PATCH", "/api/kids/"+kidID, parCookie, M{"pin": "9876"})
	if w4.Code != 200 {
		t.Fatalf("PATCH /api/kids = %d %s", w4.Code, w4.Body.String())
	}
	if w5 := doReq("GET", "/api/attempts", kidCookie, nil); w5.Code != 401 {
		t.Errorf("old kid session still valid after PIN change: %d", w5.Code)
	}
}

func TestRedoPreservesFirstMarkedRun(t *testing.T) {
	runs := []ExRun{
		{At: "t0", Closed: false, Rounds: nil}, // empty draft redo
		{At: "t1", Closed: true, Rounds: []ExRound{{At: "t1", Answers: map[string]string{"1": "wrong"}}}},
	}
	for i := 2; i < 12; i++ {
		runs = append(runs, ExRun{At: "tX", Closed: true, Rounds: []ExRound{{At: "tX"}}})
	}
	got := trimExRuns(runs)
	if len(got) != 10 {
		t.Fatalf("len(trimExRuns) = %d, want 10", len(got))
	}
	if got[0].At != "t1" {
		t.Errorf("preserved first run = %q, want t1 (first marked run)", got[0].At)
	}
}

func TestInkRejectsExtraSuffixKey(t *testing.T) {
	dir, _, kidID, kidCookie := auditRig(t)
	bk := "geom"
	os.MkdirAll(filepath.Join(dir, "public", "mathbooks", bk), 0755)
	os.MkdirAll(filepath.Join(dir, "private", "math", bk), 0755)
	os.WriteFile(filepath.Join(dir, "public", "mathbooks", bk, "book.json"), []byte(`{"id":"geom","title":"G","chapters":[{"n":1,"file":"ch01.json","sets":[{"id":"1.1","qids":["1.1.1"]}]}]}`), 0644)
	os.WriteFile(filepath.Join(dir, "private", "math", bk, "keys.json"), []byte(`{"1.1.1":{"type":"exercise","parts":[{"mode":"manual"}]}}`), 0644)
	// Create an open attempt
	st := M{"attempts": A{M{"id": "att1", "set": "1.1", "rounds": A{}}}}
	save(kidID, bk, st)

	// Extra suffix must be rejected
	wBad := doReq("PUT", "/api/math/ink?book=geom&key=att1-1.1.1-extra", kidCookie, M{"strokes": A{}, "h": 200})
	if wBad.Code != 409 {
		t.Errorf("extra suffix ink key returned %d, want 409", wBad.Code)
	}
	// Exact aid-qid succeeds
	wOk := doReq("PUT", "/api/math/ink?book=geom&key=att1-1.1.1", kidCookie, M{"strokes": A{}, "h": 200})
	if wOk.Code != 200 {
		t.Errorf("valid ink key returned %d (%s), want 200", wOk.Code, wOk.Body.String())
	}
}

func TestAttemptPutChecksKidHasBook(t *testing.T) {
	dir, _, kidID, kidCookie := auditRig(t)
	for _, b := range []string{"p1", "p2"} {
		os.MkdirAll(filepath.Join(dir, "public", "books", b), 0755)
		os.WriteFile(filepath.Join(dir, "public", "books", b, "meta.json"), []byte(`{"id":"`+b+`","title":"`+b+`","tests":[1]}`), 0644)
	}
	allowed := []string{"p1"}
	findKid(kidID).Books = &allowed
	saveUsers()

	w := doReq("PUT", "/api/attempts/p2-abc123", kidCookie, M{"book": "p2", "test": 1, "draft": M{}})
	if w.Code != 403 {
		t.Errorf("PUT /api/attempts for disallowed book returned %d, want 403", w.Code)
	}
}

func TestResetParentCLI(t *testing.T) {
	_, _, kidID, _ := auditRig(t)
	if err := resetParentPIN("654321"); err != nil {
		t.Fatalf("resetParentPIN: %v", err)
	}
	u, err := openUsers()
	if err != nil {
		t.Fatalf("openUsers after reset: %v", err)
	}
	if !okPin(u.Parent.Salt, u.Parent.Hash, "654321") {
		t.Errorf("new parent PIN did not verify")
	}
	if len(u.Kids) != 1 || u.Kids[0].ID != kidID {
		t.Errorf("kids were altered during reset: %+v", u.Kids)
	}
}

func TestAgentJobsSurvivesDamagedFiles(t *testing.T) {
	dir, _, kidID, _ := auditRig(t)
	// Corrupt essay, open, and lesson files for kidID
	for _, rel := range []string{
		filepath.Join("kids", kidID, "essay", "fr-bk1~e1.json"),
		filepath.Join("kids", kidID, "open", "fr-bk1~e2.json"),
	} {
		p := filepath.Join(dir, "data", rel)
		os.MkdirAll(filepath.Dir(p), 0755)
		os.WriteFile(p, []byte("{corrupt json"), 0644)
	}
	// None of these should panic even with corrupt files
	if got := essayJobs(); got == nil {
		t.Errorf("essayJobs returned nil")
	}
	if got := openJobs(); got == nil {
		t.Errorf("openJobs returned nil")
	}
	if got := lessonJobs(); got == nil {
		t.Errorf("lessonJobs returned nil")
	}
}
