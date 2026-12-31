// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// π in an inequality is a number: it never stops the marking, and the same answer always gets the same mark.
func TestInequalityPi(t *testing.T) {
	for _, x := range []struct {
		key, given string
		want       verdict
	}{
		{"x<2", "x-x+pi<2", vAsk}, {"x<2", "x-x+π<2", vAsk}, {"x<2", "x+π<2", vNo}, {"x<2", "2x+pi<4", vNo}, {"x<2", "x+pi<2+pi", vForm},
		{"x<2-π", "x+π<2", vForm}, {"x<2-π", "x<2-pi", vYes}, {"x>π", "-x<-π", vForm}, {"x>π", "2x-2π>0", vForm}, {"x>π", "x>3.14", vNo}, {"x<2", "x-2<0", vForm},
	} {
		for i := 0; i < 50; i++ { // the order of a map changes from run to run
			if got := judge(M{"fid": "a", "kind": "ineq", "v": x.key}, x.given); got != x.want {
				t.Errorf("%s for %s: %v, want %v", x.given, x.key, got, x.want)
				break
			}
		}
	}
}

func TestPhotoMeta(t *testing.T) {
	seg := func(m byte, s string) string {
		return "\xff" + string([]byte{m, byte((len(s) + 2) >> 8), byte(len(s) + 2)}) + s
	}
	start, end := "\xff\xd8", "\xff\xda\x00\x04abpicture\xff\xd9"
	big := seg(0xDB, strings.Repeat("t", 60000))
	for name, x := range map[string]struct {
		s    string
		want bool
	}{
		"clean":                   {start + seg(0xE0, "JFIF\x00") + seg(0xDB, "table") + end, false},
		"colour profile":          {start + seg(0xE2, "ICC_PROFILE\x00rest") + end, false},
		"exif":                    {start + seg(0xE1, "Exif\x00\x00place") + end, true},
		"exif behind 200 KB":      {start + big + big + big + big + seg(0xE1, "Exif\x00\x00place") + end, true},
		"xmp":                     {start + seg(0xE1, "http://ns.adobe.com/xap/1.0/\x00") + end, true},
		"iptc":                    {start + seg(0xED, "Photoshop 3.0\x00") + end, true},
		"comment":                 {start + seg(0xFE, "at home") + end, true},
		"something else, as E2":   {start + seg(0xE2, "MPF\x00") + end, true},
		"cut off":                 {start + "\xff\xe0", true},
		"no end, only a tail":     {start + "rubbish", true},
		"exif behind the picture": {start + end + seg(0xE1, "Exif\x00\x00place"), true},
	} {
		if got := photoMeta([]byte(x.s)); got != x.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestSmallGuards(t *testing.T) {
	for in, want := range map[string]string{"=1+1": "'=1+1", " =1+1": "' =1+1", "\n@x": "'\n@x", "\u00a0-2": "'\u00a0-2", "a=b": "a=b", "": "", " ok": " ok"} {
		if got := csvCell(in); got != want {
			t.Errorf("csvCell(%q) = %q", in, got)
		}
	}
	t.Setenv("GEMINI_URL", "http://bad host:x")
	if _, _, err := geminiCall("m", "k", nil); err == nil {
		t.Error("an address that is none must be said")
	}
}

// The files of a French or English book: signed in, and a child only when the parent has given the book; whatever the spelling of the address.
func TestStaticBook(t *testing.T) {
	dir, par, kidID, kid := auditRig(t)
	for _, b := range []string{"French1", "other"} {
		os.MkdirAll(filepath.Join(dir, "public", "books", b), 0755)
		os.WriteFile(filepath.Join(dir, "public", "books", b, "meta.json"), []byte(`{"id":"`+b+`"}`), 0644)
	}
	get := func(rel, role string) bool {
		r := httptest.NewRequest("GET", "/"+rel, nil)
		r.Header.Set("Cookie", map[string]string{"kid": kid, "parent": par}[role])
		return staticBook(r, rel)
	}
	findKid(kidID).Books = &[]string{"other"}
	for _, x := range []struct {
		rel, role string
		want      bool
	}{
		{"books/French1/book.js", "", false}, {"books/other/book.js", "", false}, {"books/other/book.js", "kid", true}, {"books/French1/book.js", "kid", false},
		{"books/french1/book.js", "kid", false}, {"Books/FRENCH1/book.js", "kid", false}, {"books/French1/book.js", "parent", true}, {"js/01-core.js", "", true},
	} {
		if got := get(x.rel, x.role); got != x.want {
			t.Errorf("%s as %q: %v", x.rel, x.role, got)
		}
	}
}

// A maths book with capitals in its name follows the same rules as every other one.
func TestStaticMathCapitals(t *testing.T) {
	dir, _, _, kid := auditRig(t)
	d := filepath.Join(dir, "public", "mathbooks", "MyBook")
	os.MkdirAll(d, 0755)
	os.WriteFile(filepath.Join(d, "book.json"), []byte(`{"id":"MyBook","assign":true,"chapters":[{"n":1,"file":"ch01.json"}]}`), 0644)
	for _, rel := range []string{"mathbooks/MyBook/ch01.json", "mathbooks/mybook/ch01.json"} {
		r := httptest.NewRequest("GET", "/"+rel, nil)
		r.Header.Set("Cookie", kid)
		if staticMath(r, rel) {
			t.Errorf("%s: not given to this child, but sent", rel)
		}
	}
}

func TestRetryNameOnly(t *testing.T) {
	_, _, kidID, _ := auditRig(t)
	os.MkdirAll(retryDir(kidID), 0755)
	os.WriteFile(filepath.Join(DATA, "x.json"), []byte(`{"id":"zz","tag":"FROM OUTSIDE"}`), 0644)
	rel, _ := filepath.Rel(retryDir(kidID), filepath.Join(DATA, "x"))
	for _, id := range []string{rel, "", "..", "a/b", `a\b`} {
		if s := retryLoad(kidID, id); s != nil {
			t.Errorf("%q was read: %v", id, s.Tag)
		}
	}
}

// An analysis that was given to the child and then taken back is gone for the child; put back, it is there again.
func TestUndoneIsNotShared(t *testing.T) {
	stSite(t)
	for _, undone := range []bool{false, true} {
		e := M{"a": "a1", "share": true, "hist": A{M{"at": d1, "src": "ai", "type": "slip", "conf": "high", "error": "SECRET"}}}
		if undone {
			e["undone"] = true
		}
		anaSave("k1", "mb", M{"1.1.1": e})
		_, o := apiCall(t, mathAPI, "GET", "/api/math/analysis?book=mb", nil, false)
		if got := asM(o["q"])["1.1.1"] != nil; got == undone {
			t.Errorf("undone %v: the child sees it: %v", undone, got)
		}
	}
}

// All books keep their reports in one folder: a report is deleted only through its own book.
func TestReportOfAnotherBook(t *testing.T) {
	stSite(t)
	save("k1", "mc", M{"reports": A{M{"id": "r1", "name": "x.pdf"}}})
	f := filepath.Join(kidRoot("k1"), "reports", "r1.pdf")
	keep(f, []byte("%PDF-1"))
	if c, _ := apiCall(t, mathAPI, "DELETE", "/api/math/report?book=mb&kid=k1&id=r1", nil, true); c != 404 || !hasF(f) {
		t.Errorf("through another book: %d, still there: %v", c, hasF(f))
	}
	if c, _ := apiCall(t, mathAPI, "DELETE", "/api/math/report?book=mc&kid=k1&id=r1", nil, true); c != 200 || hasF(f) {
		t.Errorf("through its own book: %d, still there: %v", c, hasF(f))
	}
}

// A written question that is right only at the third correction was made good too.
func TestFixedAtALaterCorrection(t *testing.T) {
	stSite(t)
	for _, x := range []struct {
		last string
		want bool
	}{{"c", true}, {"w", false}} {
		w := func(at string) M { return M{"at": at, "ans": M{}, "q": M{"1.1.3": M{"st": "w", "at": at}}} }
		save("k1", "mb", M{"attempts": A{M{"id": "a1", "set": "1.1", "createdAt": d1, "rounds": A{w(d1), w(d2)}, "more": M{"1.1.3": A{M{"at": d3, "st": "w"}, M{"at": d4, "st": x.last}}}}}})
		l := statRows("k1").rows
		if len(l) == 0 || l[0].Kind != "first" || l[0].Fixed != x.want {
			t.Errorf("last correction %s: %+v", x.last, l)
		}
	}
}

// A suggestion belongs to one attempt: the marking page of another attempt cannot use it.
func TestSuggestionOfAnotherAttempt(t *testing.T) {
	pmSite(t)
	sug := M{"at": arAt, "verdict": "w", "comment": "other", "src": "claude-code", "conf": "high"}
	st := load("k1", "mb")
	st["attempts"] = append(asA(st["attempts"]), M{"id": "a2", "set": asM(asA(st["attempts"])[0])["set"], "createdAt": d4, "rounds": A{mRound(arAt, "q1", "w"), mRound(arAt, "q1", "pending")}})
	save("k1", "mb", st)
	writeJ(sugFile("k1", "mb"), M{"q1": M{"a": "a2", "n": 1, "task": "mark", "sug": sug}})
	if c, o := pmPage(t, A{M{"q": "q1", "n": 1, "v": "w", "was": "pending", "at": arAt}}); c != 409 {
		t.Errorf("%d %v", c, o)
	}
	if two := asM(asA(load("k1", "mb")["attempts"])[1]); asM(pmAtt()["marks"])["q1|1"] != nil || asM(two["marks"])["q1|1"] != nil || pmSug("q1") == nil {
		t.Error("something was changed")
	}
	// a mark by hand for a1 takes away only what waits for a1
	mark := func(att string) {
		apiCall(t, mathAPI, "POST", "/api/math/mark?book=mb&kid=k1", M{"attempt": att, "qid": "q1", "n": 1, "v": "w"}, true)
	}
	if mark("a1"); pmSug("q1") == nil {
		t.Error("the suggestion for a2 is gone after a mark for a1")
	}
	if mark("a2"); pmSug("q1") != nil {
		t.Error("a2 is marked, its suggestion still waits")
	}
}

// What a child can reach by guessing: names of books, boards for questions that are none, extra questions that are closed.
func TestGuessing(t *testing.T) {
	dir, par, kidID, kid := auditRig(t)
	put := func(f, s string) {
		f = filepath.Join(dir, filepath.FromSlash(f))
		os.MkdirAll(filepath.Dir(f), 0755)
		os.WriteFile(f, []byte(s), 0644)
	}
	put("public/mathbooks/mm/book.json", `{"id":"mm","title":"M","chapters":[{"n":1,"file":"ch01.json","xfile":"ch01x.json","sets":[{"id":"1.1","qids":["1.1.1"]},{"id":"X1","extra":true,"qids":["x.1"]}]}]}`)
	put("private/math/mm/keys.json", `{"1.1.1":{"type":"exercise","parts":[{"mode":"manual"}]},"2.2.2":{"type":"exercise","parts":[{"mode":"manual"}]},"1.1":{"type":"problem","parts":[{"mode":"manual"}]},"x.1":{"type":"problem","parts":[{"mode":"manual"}]}}`)
	save(kidID, "mm", M{"attempts": A{M{"id": "att1", "set": "1.1", "rounds": A{}}, M{"id": "att2", "set": "X1", "rounds": A{}}, M{"id": "att3", "set": "gone", "rounds": A{}}}, "problems": M{"x.1": M{"tries": A{M{"at": d1}}, "shown": true}}})
	put("data/kids/"+kidID+"/ex/_retry/20261231-101010-abcdef.json", `{"id":"20261231-101010-abcdef","tag":"g.x","parts":[]}`)
	board := M{"strokes": A{}, "h": 200}
	for _, x := range []struct {
		m, path, cookie string
		body            M
		want            int
	}{
		{"GET", "/api/books", "", nil, 401}, {"GET", "/api/books", kid, nil, 200}, {"GET", "/api/books", par, nil, 200},
		{"PUT", "/api/math/ink?book=mm&key=p-1.1", kid, board, 200}, {"PUT", "/api/math/ink?book=mm&key=p-9.9", kid, board, 409}, {"PUT", "/api/math/ink?book=mm&key=p-1.1.1", kid, board, 409}, {"PUT", "/api/math/ink?book=mm&key=p-x.1", kid, board, 409},
		{"PUT", "/api/math/ink?book=mm&key=att2-1.1.1", kid, board, 409}, {"PUT", "/api/math/ink?book=mm&key=att2-x.1", kid, board, 409}, {"PUT", "/api/math/ink?book=mm&key=att3-1.1.1", kid, board, 409},
		{"PUT", "/api/math/ink?book=mm&key=att1-1.1.1", kid, board, 200}, {"PUT", "/api/math/ink?book=mm&key=att1-2.2.2", kid, board, 409}, {"PUT", "/api/math/ink?book=mm&key=att1-nothing", kid, board, 409},
		{"POST", "/api/math/problem?book=mm", kid, M{"qid": "1.1", "giveUp": true}, 200}, {"POST", "/api/math/problem?book=mm", kid, M{"qid": "x.1", "giveUp": true}, 404},
		{"GET", "/api/retry/20261231-101010-abcdef", kid, nil, 404},
	} {
		if w := doReq(x.m, x.path, x.cookie, x.body); w.Code != x.want {
			t.Errorf("%s %s: %d, want %d: %s", x.m, x.path, w.Code, x.want, w.Body.String())
		}
	}
	if w := doReq("GET", "/api/math/psol?book=mm&qid=x.1", kid, nil); w.Code != 404 || !strings.Contains(w.Body.String(), "no such problem") {
		t.Errorf("the solution of a closed extra question: %d %s", w.Code, w.Body.String())
	}
}
