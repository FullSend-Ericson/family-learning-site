// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Phase 2, step 5: practice of chosen questions, homework with its progress, and the numbers of the page of mistakes.
func taskCall(t *testing.T, method, path string, body M, parent bool) (int, M) {
	t.Helper()
	u, _ := url.Parse(path)
	raw, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	c := &Ctx{w: &rw{ResponseWriter: rec}, method: method, path: u.Path, q: u.Query(), raw: raw, parent: parent, me: &Sess{Role: "kid", ID: "k1"}}
	if strings.HasPrefix(u.Path, "/api/retry") {
		retryAPI(c, "k1")
	} else {
		tasksAPI(c, "k1")
	}
	o := M{}
	json.Unmarshal(rec.Body.Bytes(), &o)
	return rec.Code, o
}

func TestPracticeChosen(t *testing.T) {
	fillKid(t)
	ask := func(tag string, items ...string) M {
		return M{"kid": "k1", "kind": "retry", "tag": tag, "items": items}
	}
	for name, b := range map[string]M{"nothing chosen": ask("g.a"), "a right answer": ask("g.a", "fb|e1|1"), "another point": ask("g.b", "fb|e1|2"), "no such point": ask("g.zzz", "fb|e1|2"),
		"one of two is wrong": ask("g.a", "fb|e1|2", "fb|nope|1"), "written by hand": ask("m.mb-1-1", "mb|1.1.3|"), "bad day": {"kid": "k1", "kind": "retry", "tag": "g.a", "items": A{"fb|e1|2"}, "due": "soon"}} {
		if c, _ := taskCall(t, "POST", "/api/tasks", b, true); c != 400 {
			t.Errorf("%s: %d", name, c)
		}
	}
	if n := len(retrySets("k1")); n != 0 {
		t.Fatalf("refused, but %d sets were made", n)
	}
	if c, _ := taskCall(t, "POST", "/api/tasks", ask("g.a", "fb|e1|2"), false); c != 403 {
		t.Errorf("a child: %d", c)
	}
	c, o := taskCall(t, "POST", "/api/tasks", ask("g.a", "fb|e1|2"), true)
	sets := retrySets("k1")
	if c != 200 || len(sets) != 1 || len(sets[0].Parts) != 1 || len(sets[0].Parts[0].Items) != 1 || sets[0].Parts[0].Items[0].N != "2" {
		t.Fatalf("chosen: %d %v", c, sets)
	}
	x := asM(asA(o["tasks"])[0])
	if x["kind"] != "retry" || x["ref"] != sets[0].ID || x["b"] != "fb" || x["title"] != "Practise again: A" || asM(x["point"])["fr"] != "A" || x["tag"] != "g.a" || x["done"] != false || !jsEq(x["doneN"], 0) || !jsEq(x["of"], 1) {
		t.Errorf("task %v", x)
	}
	if c, _ = taskCall(t, "POST", "/api/tasks", ask("g.a", "fb|e1|2"), true); c != 409 || len(retrySets("k1")) != 1 {
		t.Errorf("asked twice: %d, %d sets", c, len(retrySets("k1")))
	}
	// the child's own first answers are never touched
	if r := exLoad("k1", "fb", "e1"); len(r.Rounds) != 2 || len(r.Runs) != 0 {
		t.Errorf("first answers %+v", r)
	}
	// taken back: the set stays on file, is no longer waiting, and a new one can be set
	c, o = taskCall(t, "DELETE", "/api/tasks", M{"kid": "k1", "id": x["id"]}, true)
	if s := retrySets("k1"); c != 200 || len(asA(o["tasks"])) != 0 || len(s) != 1 || s[0].Off == "" || s[0].view("k1", false)["closed"] != true {
		t.Errorf("taken back: %d %v", c, o)
	}
	if c, _ = taskCall(t, "POST", "/api/tasks", ask("g.a", "fb|e1|2"), true); c != 200 || len(retrySets("k1")) != 2 {
		t.Errorf("set again: %d", c)
	}
	// maths: only when the question is finished, its answer is closed before; and the name for the child
	if c, _ = taskCall(t, "POST", "/api/tasks", ask("m.mb-1-1", "mb|1.1.2|"), true); c != 400 {
		t.Errorf("maths, not corrected yet: %d", c)
	}
	finishMaths()
	c, o = taskCall(t, "POST", "/api/tasks", ask("m.mb-1-1", "mb|1.1.2|"), true)
	if l := asA(o["tasks"]); c != 200 || len(l) != 2 || asM(l[1])["title"] != "Practise again: Angles" || asM(l[1])["s"] != "ma" || asM(l[1])["b"] != "math:mb" {
		t.Errorf("maths: %d %v", c, o)
	}
}

// finishMaths: the child has corrected 1.1.2.
func finishMaths() {
	save("k1", "mb", M{"attempts": A{mAtt("a1", "1.1", d1, mRound(d1, "1.1.1", "c", "1.1.2", "w", "1.1.3", "pending"), mRound(d2, "1.1.2", "c"))}})
}

// A set the child began by itself, or set on the old page, has no task: a parent still sees it and can take it back.
func TestPracticeOwnSetOpen(t *testing.T) {
	fillKid(t)
	if c, _ := taskCall(t, "POST", "/api/retry", M{"tag": "g.a"}, false); c != 200 {
		t.Fatalf("the child's own practice: %d", c)
	}
	if c, _ := taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "retry", "tag": "g.a", "items": A{"fb|e1|2"}}, true); c != 409 {
		t.Errorf("the child is practising this point: %d", c)
	}
	if _, o := taskCall(t, "GET", "/api/tasks", nil, false); len(asA(o["tasks"])) != 0 || o["own"] != nil {
		t.Errorf("the child's own practice is homework: %v", o)
	}
	_, o := taskCall(t, "GET", "/api/tasks", nil, true)
	l := asA(o["own"])
	if len(l) != 1 || len(asA(o["tasks"])) != 0 {
		t.Fatalf("the parent sees %v", o)
	}
	x := asM(l[0])
	if x["id"] != "r:"+retrySets("k1")[0].ID || x["kind"] != "retry" || x["tag"] != "g.a" || x["s"] != "fr" || x["done"] != false {
		t.Errorf("the child's own practice %v", x)
	}
	if c, o := taskCall(t, "DELETE", "/api/tasks", M{"kid": "k1", "id": x["id"]}, true); c != 200 || len(asA(o["own"])) != 0 || retrySets("k1")[0].Off == "" {
		t.Errorf("taken back: %d %v", c, o)
	}
	if c, _ := taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "retry", "tag": "g.a", "items": A{"fb|e1|2"}}, true); c != 200 {
		t.Errorf("then a new one: %d", c)
	}
}

func TestTaskProgress(t *testing.T) {
	fillKid(t)
	taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "lesson", "b": "fb", "ref": "l1"}, true)
	taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "set", "b": "mb", "ref": "1.1"}, true)
	_, o := taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "set", "b": "mb", "ref": "1.2"}, true)
	want := []struct{ doneN, of, n, pct float64 }{{2, 2, 4, 25}, {2, 3, 2, 50}, {2, 2, 2, 100}} // lesson l1: items right, half, blank and wrong; 1.1: one waits for a parent, one is not corrected yet
	for i, v := range asA(o["tasks"]) {
		x, w := asM(v), want[i]
		if !jsEq(x["doneN"], w.doneN) || !jsEq(x["of"], w.of) || !jsEq(x["n"], w.n) || !jsEq(x["pct"], w.pct) {
			t.Errorf("task %d: %v, want %+v", i, x, w)
		}
	}
	if _, o = taskCall(t, "GET", "/api/tasks", nil, false); asM(asA(o["tasks"])[0])["pct"] != nil {
		t.Errorf("the child's list has marks: %v", o)
	}
}

func TestErrorsPage(t *testing.T) {
	fillKid(t)
	type group struct {
		ID    string
		Wrong int
	}
	var o struct {
		Points []struct {
			Tag, Group string
			Seq        []string
		}
		Causes         map[string]int
		Wrong, Unknown int
		Groups         []group
	}
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=fr", true, &o); c != 200 || o.Wrong != 3 || len(o.Groups) != 1 || o.Groups[0] != (group{"g.", 3}) {
		t.Fatalf("French: %d %+v", c, o)
	}
	for _, p := range o.Points {
		if (p.Tag == "g.a" || p.Tag == "g") && p.Group != "g." {
			t.Errorf("%s is counted under %q", p.Tag, p.Group)
		}
		if p.Tag == "g.a" && strings.Join(p.Seq, "") != "cw" {
			t.Errorf("order of the answers: %v", p.Seq)
		}
	}
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=ma", true, &o); c != 200 || o.Wrong != 1 || o.Unknown != 1 || o.Groups[0] != (group{"m.mb-1", 1}) {
		t.Errorf("maths: %d %+v", c, o)
	}
	var q struct {
		Can   []string
		Wrong []string
		Busy  string
		Open  int
		Rows  []tRow
	}
	if statsGet(t, "/api/stats/errors?kid=k1&s=fr&tag=g.a", true, &q); strings.Join(q.Can, " ") != "fb|e1|2" || strings.Join(q.Wrong, " ") != "fb|e1|2" || q.Busy != "" {
		t.Errorf("can be practised %v %v", q.Can, q.Busy)
	}
	if statsGet(t, "/api/stats/errors?kid=k1&s=ma&tag=m.mb-1-1", true, &q); len(q.Can) != 0 || q.Open != 1 {
		t.Errorf("maths, not corrected yet: %v, %d open", q.Can, q.Open)
	}
	finishMaths()
	if statsGet(t, "/api/stats/errors?kid=k1&s=ma&tag=m.mb-1-1", true, &q); strings.Join(q.Can, " ") != "mb|1.1.2|" || q.Open != 0 {
		t.Errorf("maths can be practised %v, %d open", q.Can, q.Open)
	}
	_, x := taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "retry", "tag": "g.a", "items": A{"fb|e1|2"}}, true)
	if statsGet(t, "/api/stats/errors?kid=k1&s=fr&tag=g.a", true, &q); q.Busy == "" || q.Busy != asM(asA(x["tasks"])[0])["id"] {
		t.Error("a practice is waiting, the page does not hear it")
	}
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=ma&cause=slip", true, &q); c != 200 || len(q.Rows) != 0 {
		t.Errorf("cause: %d %v", c, q.Rows)
	}
	if c := statsGet(t, "/api/stats/errors?kid=k1&s=ma&cause=nonsense", true, nil); c != 400 {
		t.Errorf("unknown cause: %d", c)
	}
}

// Questions of several points in one practice: tag "mix" (French) or "m.mix" (maths).
func TestPracticeMixed(t *testing.T) {
	fillKid(t)
	finishMaths()
	var q struct {
		Point             any
		Can, Wrong, Taken []string
		Rows              []tRow
	}
	list := func(s, tag string) string {
		if c := statsGet(t, "/api/stats/errors?kid=k1&s="+s+"&tag="+tag, true, &q); c != 200 {
			t.Fatalf("%s: %d", tag, c)
		}
		return strings.Join(q.Can, " ")
	}
	one := func(s, tag string) []string { list(s, tag); return q.Can }
	all := map[string]bool{}
	for _, tag := range []string{"g.a", "g.b"} {
		for _, x := range one("fr", tag) {
			all[x] = true
		}
	}
	if l := list("fr", "mix"); len(all) < 2 || len(q.Can) != len(all) || q.Point != nil || len(q.Taken) != 0 || len(q.Rows) == 0 || len(q.Wrong) < len(q.Can) {
		t.Fatalf("the list of all points: %q, the points have %v", l, all)
	}
	two := A{q.Can[0], q.Can[1]}
	ask := M{"kid": "k1", "kind": "retry", "tag": "mix", "items": two}
	c, o := taskCall(t, "POST", "/api/tasks", ask, true)
	if c != 200 || len(asA(o["tasks"])) != 1 {
		t.Fatalf("mixed: %d %v", c, o)
	}
	x := asM(asA(o["tasks"])[0])
	if x["title"] != "Practise again: mixed questions" || x["s"] != "fr" || !jsEq(x["of"], 2) || !jsEq(x["before"], -1) || asM(x["point"])["zh"] != "混合练习" {
		t.Errorf("task %v", x)
	}
	slots := 0
	for _, p := range retrySets("k1")[0].Parts {
		for _, i := range p.Items {
			slots += len(i.Slots)
		}
	}
	if slots < 2 {
		t.Errorf("only %d places to answer", slots)
	}
	if c, _ := taskCall(t, "POST", "/api/tasks", ask, true); c != 409 || len(retrySets("k1")) != 1 {
		t.Errorf("asked twice: %d", c)
	}
	if list("fr", "mix"); len(q.Taken) != 2 {
		t.Errorf("already set: %v", q.Taken)
	}
	if c, _ := taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "retry", "tag": "mix", "items": A{"mb|1.1.2|"}}, true); c != 400 {
		t.Errorf("maths in a French practice: %d", c)
	}
	if c, o := taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "retry", "tag": "m.mix", "items": A{"mb|1.1.2|"}}, true); c != 200 || asM(asA(o["tasks"])[1])["s"] != "ma" {
		t.Errorf("maths: %d %v", c, o)
	}
	if c, _ := taskCall(t, "POST", "/api/retry", M{"tag": "mix"}, false); c != 400 {
		t.Errorf("a child makes no mixed practice: %d", c)
	}
	// the set opens for the child
	if c, _ := taskCall(t, "GET", "/api/retry/"+retrySets("k1")[0].ID, nil, false); c != 200 {
		t.Errorf("the child opens it: %d", c)
	}
}

// Undo after "remove", and a new day without setting the homework again.
func TestTaskUndoAndDate(t *testing.T) {
	fillKid(t)
	_, o := taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "lesson", "b": "fb", "ref": "l1", "note": "hello"}, true)
	_, o = taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "retry", "tag": "g.a", "items": A{"fb|e1|2"}, "due": "2026-12-30"}, true)
	hw, pr := asM(asA(o["tasks"])[0]), asM(asA(o["tasks"])[1])
	if pr["due"] != "2026-12-30" {
		t.Errorf("a practice with a day: %v", pr)
	}
	patch := func(x M, parent bool) (int, M) {
		x["kid"] = "k1"
		return taskCall(t, "PATCH", "/api/tasks", x, parent)
	}
	if c, _ := patch(M{"id": hw["id"], "due": "2027-01-05"}, false); c != 403 {
		t.Errorf("a child changes the day: %d", c)
	}
	c, o := patch(M{"id": hw["id"], "due": "2027-01-05"}, true)
	if x := asM(asA(o["tasks"])[0]); c != 200 || x["due"] != "2027-01-05" || x["note"] != "hello" || x["at"] != hw["at"] {
		t.Errorf("a new day: %d %v", c, x)
	}
	if c, o = patch(M{"id": hw["id"], "due": ""}, true); c != 200 || asM(asA(o["tasks"])[0])["due"] != "" {
		t.Errorf("no day: %d", c)
	}
	for name, x := range map[string]M{"bad day": {"id": hw["id"], "due": "soon"}, "nothing to change": {"id": hw["id"]}} {
		if c, _ := patch(x, true); c != 400 {
			t.Errorf("%s: %d", name, c)
		}
	}
	if c, _ := patch(M{"id": "nope", "due": ""}, true); c != 404 {
		t.Errorf("no such task: %d", c)
	}
	// removed and brought back: the same task, the same practice, at the same place
	for i, x := range []M{hw, pr} {
		if _, o = taskCall(t, "DELETE", "/api/tasks", M{"kid": "k1", "id": x["id"]}, true); len(asA(o["tasks"])) != 1 {
			t.Fatalf("removed: %v", o)
		}
		c, o = patch(M{"id": x["id"], "back": true}, true)
		l := asA(o["tasks"])
		if c != 200 || len(l) != 2 || asM(l[i])["id"] != x["id"] || asM(l[i])["ref"] != x["ref"] || asM(l[i])["at"] != x["at"] || asM(l[i])["due"] != map[int]string{0: "", 1: "2026-12-30"}[i] {
			t.Errorf("brought back: %d %v", c, l)
		}
	}
	if s := retrySets("k1"); len(s) != 1 || s[0].Off != "" || s[0].view("k1", false)["closed"] != false {
		t.Errorf("the practice waits again: %+v", s)
	}
	if c, _ := patch(M{"id": pr["id"], "back": true}, true); c != 404 {
		t.Errorf("brought back twice: %d", c)
	}
	// not when a new practice of the point was set meanwhile
	taskCall(t, "DELETE", "/api/tasks", M{"kid": "k1", "id": pr["id"]}, true)
	taskCall(t, "POST", "/api/tasks", M{"kid": "k1", "kind": "retry", "tag": "g.a", "items": A{"fb|e1|2"}}, true)
	if c, _ := patch(M{"id": pr["id"], "back": true}, true); c != 409 {
		t.Errorf("two practices of a point: %d", c)
	}
	// the child's own practice has no task
	taskCall(t, "DELETE", "/api/tasks", M{"kid": "k1", "id": asM(asA(asM(func() M { _, o := taskCall(t, "GET", "/api/tasks", nil, true); return o }())["tasks"])[1])["id"]}, true)
	taskCall(t, "POST", "/api/retry", M{"tag": "g.a"}, false)
	_, o = taskCall(t, "GET", "/api/tasks", nil, true)
	own := asM(asA(o["own"])[0])["id"]
	taskCall(t, "DELETE", "/api/tasks", M{"kid": "k1", "id": own}, true)
	if c, o = patch(M{"id": own, "back": true}, true); c != 200 || len(asA(o["own"])) != 1 {
		t.Errorf("the child's own practice brought back: %d %v", c, o)
	}
	if _, o = taskCall(t, "GET", "/api/tasks", nil, false); len(asA(o["tasks"])) != 1 || o["gone"] != nil {
		t.Errorf("the child sees what was removed: %v", o)
	}
}
