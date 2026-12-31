// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The original page of a question and the reports (docs/book-finish.md, steps 1 and 2).

func ogSite(t *testing.T) {
	t.Helper()
	storeRig(t)
	oPUB, oPRIV, oU, oS := PUB, PRIV, users, sessions
	t.Cleanup(func() { PUB, PRIV, users, sessions = oPUB, oPRIV, oU, oS })
	base := t.TempDir()
	PUB, PRIV = filepath.Join(base, "public"), filepath.Join(base, "private")
	put := func(f string, v any) {
		os.MkdirAll(filepath.Dir(f), 0o755)
		if err := os.WriteFile(f, toJSON(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	set := func(id string, extra bool, q ...any) M {
		return M{"id": id, "kind": "section", "qids": A(q), "extra": extra}
	}
	put(filepath.Join(PUB, "mathbooks/geo/book.json"), M{"id": "geo", "chapters": A{M{"n": 1, "sets": A{set("s1", false, "1.1", "1.2", "1.3"), set("x1", true, "1.X1")}}}})
	put(filepath.Join(PUB, "mathbooks/shut/book.json"), M{"id": "shut", "assign": true, "chapters": A{M{"n": 1, "sets": A{set("s1", false, "2.1")}}}})
	pic := func(kid bool) M { return M{"kid": kid, "w": 10, "h": 5, "p": A{A{"B", 7}}} }
	put(filepath.Join(PRIV, "orig/geo/index.json"), M{"v": 1, "items": M{"1.1": pic(true), "1.1+a": pic(true), "1.2": pic(false), "1.X1": pic(true), "1.3+a": M{"kid": false, "p": A{A{"S", 3}}, "f": A{"=S-003"}}}})
	put(filepath.Join(PRIV, "orig/shut/index.json"), M{"v": 1, "items": M{"2.1": pic(true)}})
	for _, f := range []string{"geo/1.1", "geo/1.1+a", "geo/1.2", "geo/1.X1", "geo/=S-003", "shut/2.1"} {
		if err := os.WriteFile(filepath.Join(PRIV, "orig", f+".jpg"), []byte("picture "+f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(PUB, "books/fr1/meta.json"), M{"id": "fr1", "format": "ex1", "tests": A{1}})
	put(filepath.Join(PRIV, "keys/fr1.json"), M{"1": M{"key": M{"a-1": A{A{"x"}}, "a-1b": A{A{"y"}}}, "info": M{}, "tr": A{}, "locked": M{}, "spec": M{
		"a-1": M{"items": A{M{"n": "1", "slots": A{1}, "mark": "auto"}}}, "a-1b": M{"after": "a-1", "items": A{M{"n": "1", "slots": A{1}, "mark": "auto"}}}}}})
	put(filepath.Join(PRIV, "orig/fr1/index.json"), M{"v": 1, "items": M{"a-1": pic(true), "a-1b": pic(true)}})
	os.WriteFile(filepath.Join(PRIV, "orig/fr1/a-1.jpg"), []byte("picture"), 0o644)
	os.WriteFile(filepath.Join(PRIV, "orig/fr1/a-1b.jpg"), []byte("picture"), 0o644)
	no := []string{}
	users = &Users{Kids: []*Kid{{ID: "k1", Name: "A"}, {ID: "k2", Name: "B", Books: &no}}}
	exp := nowMs() + 1e7
	sessions = map[string]*Sess{strings.Repeat("a", 64): {Role: "kid", ID: "k1", Exp: exp}, strings.Repeat("b", 64): {Role: "kid", ID: "k2", Exp: exp}, strings.Repeat("c", 64): {Role: "parent", ID: "parent", Exp: exp}}
}

// ogAsk: a request as a browser sends it; who: a = child 1, b = child 2, c = parent, "" = nobody.
func ogAsk(who, method, path string, q M, body string) (int, string) {
	u := url.Values{}
	for k, v := range q {
		u.Set(k, v.(string))
	}
	r := httptest.NewRequest(method, path+"?"+u.Encode(), strings.NewReader(body))
	if who != "" {
		r.Header.Set("Cookie", COOKIE+"="+strings.Repeat(who, 64))
	}
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, r: r, path: path, method: method, q: r.URL.Query(), raw: []byte(body)}
	api(c)
	if c.after != nil {
		c.after()
	}
	return rec.Code, rec.Body.String()
}

func TestOrigWhoSeesWhat(t *testing.T) {
	ogSite(t)
	for _, x := range []struct {
		who, book, q, a string
		code            int
		why             string
	}{
		{"a", "geo", "1.1", "", 200, "a child sees the question"},
		{"", "geo", "1.1", "", 401, "nobody is signed in"},
		{"a", "geo", "1.1", "1", 403, "never the answer, also when its entry says kid"},
		{"a", "geo", "1.1+a", "", 404, "the answer by another name"},
		{"a", "geo", "=S-003", "", 404, "a page of the answer book by its file"},
		{"a", "geo", "1.2", "", 404, "a picture that may show an answer"},
		{"a", "geo", "1.X1", "", 404, "an extra question that is not open"},
		{"a", "shut", "2.1", "", 404, "a book that is not open"},
		{"a", "geo", "../geo/1.1", "", 404, "a path"},
		{"a", "../orig/geo", "1.1", "", 404, "a path as a book"},
		{"a", "fr1", "a-1", "", 200, "French"},
		{"b", "fr1", "a-1", "", 404, "a French book this child does not have"},
		{"a", "fr1", "a-1b", "", 403, "its text shows the answers of an exercise that is not finished"},
		{"c", "geo", "1.1", "", 200, "the parent"},
		{"c", "geo", "1.1", "1", 200, "the parent, the answer"},
		{"c", "geo", "1.3", "1", 200, "the parent, a whole page of the answer book"},
		{"c", "geo", "1.2", "", 200, "the parent, a picture kept from the child"},
		{"c", "geo", "1.3", "", 404, "no picture"},
		{"c", "fr1", "a-1b", "", 200, "the parent, a locked exercise"},
	} {
		q := M{"book": x.book, "q": x.q}
		if x.a != "" {
			q["a"] = x.a
		}
		code, body := ogAsk(x.who, "GET", "/api/orig/img", q, "")
		if code != x.code {
			t.Errorf("%s: %d, not %d (%s)", x.why, code, x.code, body)
		}
		if code != 200 && strings.Contains(body, "picture "+x.book+"/") {
			t.Errorf("%s: the picture was sent all the same", x.why)
		}
	}
	code, body := ogAsk("a", "GET", "/api/orig", M{"book": "geo"}, "")
	if code != 200 || !strings.Contains(body, `"1.1"`) || strings.Contains(body, "1.2") || strings.Contains(body, "+a") || strings.Contains(body, "1.X1") || strings.Contains(body, "1.3") {
		t.Errorf("the list of a child: %d %s", code, body)
	}
	if code, body = ogAsk("c", "GET", "/api/orig", M{"book": "geo"}, ""); code != 200 || !strings.Contains(body, `"1.2"`) || !strings.Contains(body, `"1.3"`) {
		t.Errorf("the list of the parent: %d %s", code, body)
	}
	if code, _ = ogAsk("a", "GET", "/api/orig", M{"book": "shut"}, ""); code != 404 {
		t.Errorf("the list of a closed book: %d", code)
	}
	if code, body = ogAsk("a", "GET", "/api/orig", M{"book": "nothing"}, ""); code != 404 {
		t.Errorf("a book that is not there: %d %s", code, body)
	}
}

func TestOrigReports(t *testing.T) {
	ogSite(t)
	post := func(who, body string) (int, string) { return ogAsk(who, "POST", "/api/orig/report", M{}, body) }
	list := func() A {
		_, b := ogAsk("c", "GET", "/api/orig/reports", M{}, "")
		var v any
		json.Unmarshal([]byte(b), &v)
		return asA(asM(v)["items"])
	}
	for _, x := range []struct {
		who, body string
		code      int
	}{{"a", `{"book":"geo","q":"1.1"}`, 200}, {"", `{"book":"geo","q":"1.1"}`, 401}, {"a", `{"book":"shut","q":"2.1"}`, 404}, {"b", `{"book":"fr1","q":"a-1"}`, 404}, {"a", `{"book":"geo","q":"../x"}`, 400},
		{"a", `{"book":"geo","q":""}`, 400}, {"a", `{"book":"geo","q":"1.2","text":"` + strings.Repeat("x", 501) + `"}`, 400}, {"c", `{"book":"geo","q":"1.3","text":"看图"}`, 200}} {
		if code, b := post(x.who, x.body); code != x.code {
			t.Errorf("%s %s: %d, not %d (%s)", x.who, x.body, code, x.code, b)
		}
	}
	if l := list(); len(l) != 2 {
		t.Fatalf("two reports, not %d", len(l))
	}
	// the same child and question again: the sentence goes to the report that is there
	if code, _ := post("a", `{"book":"geo","q":"1.1","text":"The figure is missing"}`); code != 200 {
		t.Error("the sentence was refused")
	}
	post("a", `{"book":"geo","q":"1.1"}`)
	l, one := list(), M{}
	for _, v := range l {
		if asM(v)["q"] == "1.1" {
			one = asM(v)
		}
	}
	if len(l) != 2 || one["text"] != "The figure is missing" || one["who"] != "k1" || one["state"] != "open" || one["book"] != "geo" || one["at"] == "" || one["schemaVersion"] == nil {
		t.Fatalf("the report of the child: %d %v", len(l), one)
	}
	if _, b := ogAsk("a", "GET", "/api/orig", M{"book": "geo"}, ""); !strings.Contains(b, `"mine":["1.1"]`) {
		t.Errorf("the child sees that it has reported 1.1: %s", b)
	}
	id := one["id"].(string)
	set := func(who, id, st string) int {
		code, _ := ogAsk(who, "PATCH", "/api/orig/reports", M{}, `{"id":"`+id+`","state":"`+st+`"}`)
		return code
	}
	if a, b, c, d := set("a", id, "fixed"), set("c", id, "nonsense"), set("c", "../users", "fixed"), set("c", id, "fixed"); a != 403 || b != 400 || c != 404 || d != 200 {
		t.Errorf("changing the state: %d %d %d %d", a, b, c, d)
	}
	if code, _ := ogAsk("a", "GET", "/api/orig/reports", M{}, ""); code != 403 {
		t.Errorf("a child reads the list: %d", code)
	}
	if post("a", `{"book":"geo","q":"1.1"}`); len(list()) != 3 {
		t.Error("after it was settled a new report is a new one")
	}
	// kept apart from the answers
	for _, f := range filesIn(t, DATA) {
		if !strings.HasPrefix(f, "reports"+string(filepath.Separator)) {
			t.Errorf("written outside of the reports: %s", f)
		}
	}
}
