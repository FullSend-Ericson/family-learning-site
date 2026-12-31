// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// French open answers and the AI (docs/plan-3g.md): only what is finished and open is sent, a suggestion counts for nothing, the child sees it after the parent has confirmed.

func opDoc(verdict string) M {
	return M{"verdict": verdict, "conf": "high", "comment": esTri("short"), "fixes": A{M{"from": "il sont", "to": "ils sont", "kind": "grammar", "why": esTri("plural")}}}
}
func opSite(t *testing.T) string {
	t.Helper()
	pass := esSite(t)
	putEx(&ExRec{ID: "e2", State: "closed", V: 4, CreatedAt: d3, UpdatedAt: d3, Draft: map[string]string{"1": "Parce que il sont contents.", "2": ""}, Self: map[string]float64{"1": 1}})
	return pass
}
func opRun(t *testing.T, ids ...any) (int, M) {
	t.Helper()
	return apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": "open", "ids": A(ids), "ai": "claude", "effort": "medium"}, true)
}
func opJobs(t *testing.T, pass string) A {
	t.Helper()
	_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	return asA(o["opens"])
}
func opSend(t *testing.T, pass string, key any, items M, final bool) (int, M) {
	t.Helper()
	return arProgram(t, pass, "POST", "/api/agent/open", M{"kid": "k1", "book": "fb", "id": "e2", "key": key, "items": items, "final": final})
}
func opGet(t *testing.T, parent bool) M {
	t.Helper()
	_, o := exCall(t, "GET", "/api/ex/fb/e2?kid=k1", nil, parent)
	return o
}
func opLine(t *testing.T) M {
	t.Helper()
	_, o := apiCall(t, statsAPI, "GET", "/api/stats/marking?kid=k1", nil, true)
	for _, v := range asA(o["items"]) {
		if asM(v)["ex"] == "e2" {
			return asM(v)
		}
	}
	return nil
}

func TestOpenWay(t *testing.T) {
	pass := opSite(t)
	before := opGet(t, true)
	v, key := asM(before["opens"]), any(nil)
	if key = v["key"]; key == nil || len(asA(v["can"])) != 1 || asA(v["can"])[0] != "1" { // item 2 is empty: nothing to send
		t.Fatalf("what can be sent: %v", v)
	}
	if l := opLine(t); l["state"] != "look" || len(asA(l["open"])) != 1 || l["ai"] != nil {
		t.Errorf("the line: %v", l)
	}
	if c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": "open", "ids": A{"fb|e2|1"}}, false); c != 403 {
		t.Errorf("a child starts the AI: %d", c)
	}
	if c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": "open", "ids": A{"fb|e2|1"}, "ai": "gemini"}, true); c != 409 {
		t.Errorf("only the Claude subscription: %d", c)
	}
	for _, id := range []string{"fb|e2|2", "fb|e2|9", "fb|e1|1", "fb|e5|x", "fb|e2", "xx|e2|1", "../fb|e2|1"} { // empty, not there, marked by the program, writing
		if c, _ := opRun(t, id); c != 400 {
			t.Errorf("%s is sent: %d", id, c)
		}
	}
	if c, o := opRun(t, "fb|e2|1"); c != 200 || o["n"] != 1.0 {
		t.Fatalf("order: %d %v", c, o)
	}
	j := opJobs(t, pass)
	if len(j) != 1 || len(asA(asM(j[0])["items"])) != 1 {
		t.Fatalf("jobs: %v", j)
	}
	if q := asM(asA(asM(j[0])["items"])[0]); q["k"] != "1" || q["answer"] != "Parce que il sont contents." || q["question"] != "q1" || asM(j[0])["effort"] != "medium" || asM(j[0])["name"] != nil {
		t.Errorf("job: %v", j[0])
	}
	if l := opLine(t); asM(l["ai"])["st"] != "queued" {
		t.Errorf("queued: %v", l)
	}
	if c, _ := opSend(t, "wrong", key, M{"1": opDoc("c")}, false); c != 401 {
		t.Errorf("without the pass: %d", c)
	}
	if c, _ := opSend(t, pass, "another", M{"1": opDoc("c")}, false); c != 409 {
		t.Errorf("for other answers: %d", c)
	}
	d := opDoc("p")
	asM(asA(d["fixes"])[0])["from"] = "elles sont"
	if c, o := opSend(t, pass, key, M{"1": d}, false); c != 200 || len(asM(o["bad"])) != 1 || len(opJobs(t, pass)) != 1 {
		t.Errorf("an invented quotation may be written again: %d %v", c, o)
	}
	if c, o := opSend(t, pass, key, M{"1": opDoc("p"), "2": opDoc("c")}, false); c != 200 || len(asM(o["bad"])) != 0 || len(opJobs(t, pass)) != 0 {
		t.Fatalf("a good one: %d %v", c, o)
	}
	if _, o := apiCall(t, agentAdmin, "GET", "/api/agent/run?kid=k1", nil, true); o["state"] != "done" || o["n"] != 1.0 {
		t.Errorf("the run: %v", o)
	}
	o := opGet(t, true)
	e := asM(asM(asM(o["opens"])["items"])["1"])
	if e["st"] != "sug" || asM(asM(o["opens"])["items"])["2"] != nil || o["v"] != before["v"] || asM(o["self"])["1"] != 1.0 {
		t.Errorf("a suggestion changes nothing: %v", o)
	}
	if k := opGet(t, false); k["opens"] != nil || strings.Contains(fmt.Sprint(k), "short") {
		t.Errorf("the child sees the suggestion: %v", k["opens"])
	}

	// the parent
	at := asM(e["sug"])["at"]
	give := func(parent bool, more M) (int, M) {
		b := M{"book": "fb", "id": "e2", "v": before["v"], "key": key, "marks": M{"1": 0.5, "2": 0}, "sugs": M{"1": at}}
		for k, v := range more {
			b[k] = v
		}
		return exCall(t, "POST", "/api/ex/open?kid=k1", b, parent)
	}
	for name, x := range map[string]struct {
		b    M
		code int
	}{"a mark is missing": {M{"marks": M{"1": 1}}, 400}, "a mark between": {M{"marks": M{"1": 0.7, "2": 0}}, 400}, "another state": {M{"v": 3}, 409}, "other answers": {M{"key": "x"}, 409},
		"another suggestion": {M{"sugs": M{"1": "2020"}}, 409}, "writing": {M{"id": "e5"}, 404}} {
		if c, o := give(true, x.b); c != x.code {
			t.Errorf("%s: %d %v", name, c, o)
		}
	}
	if c, _ := give(false, nil); c != 403 {
		t.Error("a child confirms")
	}
	if c, o := give(true, nil); c != 200 {
		t.Fatalf("confirmed: %d %v", c, o)
	}
	r := exLoad("k1", "fb", "e2")
	if r.Self["1"] != 0.5 || r.Self["2"] != 0 || r.UpdatedAt != d3 || r.State != "closed" || r.Draft["1"] != "Parce que il sont contents." {
		t.Errorf("the record: %+v", r)
	}
	k := asM(asM(asM(opGet(t, false)["opens"])["items"])["1"])
	if asM(k["comment"])["fr"] == "" || len(asA(k["fixes"])) != 1 || k["sug"] != nil || k["child"] != nil {
		t.Errorf("the child sees comment and corrections, nothing else: %v", k)
	}
	if l := opLine(t); l["state"] != "done" {
		t.Errorf("looked at: %v", l)
	}
	if c, _ := exCall(t, "POST", "/api/ex/fb/e2/self", M{"k": "1", "m": 1}, false); c != 403 || exLoad("k1", "fb", "e2").Self["1"] != 0.5 {
		t.Errorf("the child changes what the parent has confirmed: %d", c)
	}
	if m := asM(asM(asM(openLoad("k1", "fb", "e2")["items"])["1"])["mark"]); jsNum(m["child"]) != 1 || m["same"] != true {
		t.Errorf("what the child thought stays known: %v", m)
	}

	// done once more: everything here is void, the first marks are kept
	r.Runs, r.CreatedAt, r.V = append(r.Runs, ExRun{Closed: true, Self: r.Self}), "2026-12-26T09:00:00.000Z", r.V+1
	putEx(r)
	if x := asM(opGet(t, true)["opens"]); len(asM(x["items"])) != 0 || x["key"] == key {
		t.Errorf("the marks of another time: %v", x)
	}
	if opGet(t, false)["opens"] != nil {
		t.Error("the child sees the marks of another time")
	}
	if c, _ := opRun(t, "fb|e2|1"); c != 200 || len(asA(openLoad("k1", "fb", "e2")["old"])) != 1 {
		t.Error("the marks before are not kept")
	}
}

// Not finished: nothing is sent, nothing can be confirmed. Handed in and waiting for the parent: yes, when nothing is marked by the program.
func TestOpenOnlyFinished(t *testing.T) {
	pass := opSite(t)
	for _, x := range []struct {
		state string
		ready bool
		code  int
	}{{"open", false, 400}, {"open", true, 200}, {"closed", false, 200}} {
		putEx(&ExRec{ID: "e2", State: x.state, Ready: x.ready, V: 1, CreatedAt: d3, UpdatedAt: d3, Draft: map[string]string{"1": "a", "2": "b"}})
		if c, _ := opRun(t, "fb|e2|1", "fb|e2|2"); c != x.code {
			t.Errorf("%s, ready %v: %d", x.state, x.ready, c)
		}
	}
	// an order for an exercise that was opened again is dropped
	putEx(&ExRec{ID: "e2", State: "open", V: 2, CreatedAt: d3, UpdatedAt: d3, Draft: map[string]string{"1": "a", "2": "b"}})
	if j := opJobs(t, pass); len(j) != 0 || strings.Contains(fmt.Sprint(openLoad("k1", "fb", "e2")), "auto") {
		t.Errorf("still in the queue: %v", j)
	}
	// handed in: confirming closes it
	putEx(&ExRec{ID: "e2", State: "open", Ready: true, V: 3, CreatedAt: d3, UpdatedAt: d3, Draft: map[string]string{"1": "a", "2": "b"}})
	key := asM(opGet(t, true)["opens"])["key"]
	if c, o := exCall(t, "POST", "/api/ex/open?kid=k1", M{"book": "fb", "id": "e2", "v": 3, "key": key, "marks": M{"1": 1, "2": 0.5}, "notes": M{"2": M{"zh": "看第二行"}}, "comment": esTri("all")}, true); c != 200 {
		t.Fatalf("confirmed: %d %v", c, o)
	}
	r := exLoad("k1", "fb", "e2")
	if r.State != "closed" || r.Self["2"] != 0.5 || r.Comment == nil {
		t.Errorf("the record: %+v", r)
	}
	if x := asM(asM(opGet(t, false)["opens"])["items"]); len(x) != 1 || asM(asM(x["2"])["comment"])["zh"] != "看第二行" {
		t.Errorf("the sentence of the parent: %v", x)
	}
}

func TestOpenFails(t *testing.T) {
	pass := opSite(t)
	opRun(t, "fb|e2|1")
	key := openLoad("k1", "fb", "e2")["key"]
	for range runTries {
		if len(opJobs(t, pass)) != 1 {
			t.Fatal("given up too early")
		}
		opSend(t, pass, key, M{"1": M{"fail": "no answer"}}, true)
	}
	if len(opJobs(t, pass)) != 0 {
		t.Error("endless work")
	}
	if l := opLine(t); asM(l["ai"])["st"] != "fail" {
		t.Errorf("the parent is told: %v", l)
	}
	if _, o := apiCall(t, agentAdmin, "GET", "/api/agent/run?kid=k1", nil, true); o["state"] != "done" || len(asA(o["failed"])) != 1 || asM(asA(o["failed"])[0])["open"] != true {
		t.Errorf("the run: %v", o)
	}
	if _, err := os.Stat(sugFile("k1", "fb")); err == nil {
		t.Error("a file of suggestions for maths is made for a French book")
	}
}

func TestOpenCheck(t *testing.T) {
	if bad := openCheck(opDoc("c"), "Parce que il sont là"); len(bad) != 0 {
		t.Fatalf("a good one is refused: %v", bad)
	}
	for name, x := range map[string]struct {
		f    func(M)
		says string
	}{
		"no verdict":           {func(d M) { d["verdict"] = "ok" }, "verdict"},
		"not said how sure":    {func(d M) { delete(d, "conf") }, "conf"},
		"no French":            {func(d M) { delete(asM(d["comment"]), "fr") }, "fr"},
		"a kind nobody knows":  {func(d M) { asM(asA(d["fixes"])[0])["kind"] = "style" }, "kind"},
		"corrected to itself":  {func(d M) { asM(asA(d["fixes"])[0])["to"] = "il sont" }, "correction"},
		"an invented mistake":  {func(d M) { asM(asA(d["fixes"])[0])["from"] = "nous est" }, "correction"},
		"no reason in Chinese": {func(d M) { delete(asM(asM(asA(d["fixes"])[0])["why"]), "zh") }, "zh"},
	} {
		d := opDoc("p")
		x.f(d)
		if bad := strings.Join(openCheck(d, "Parce que il sont là"), "; "); !strings.Contains(bad, x.says) {
			t.Errorf("%s: %q does not say %q", name, bad, x.says)
		}
	}
}

// A page that is out of date asks for "again": the server refuses it, and the order to the AI stays. Accepted, the order goes.
func TestOpenRedoRefusedKeepsOrder(t *testing.T) {
	opSite(t)
	if c, _ := opRun(t, "fb|e2|1"); c != 200 {
		t.Fatal(c)
	}
	queued := func() bool { return truthy(asM(asM(openLoad("k1", "fb", "e2")["items"])["1"])["auto"]) }
	if !queued() {
		t.Fatal("not queued")
	}
	if c, _ := exCall(t, "POST", "/api/ex/fb/e2/redo?kid=k1", M{"v": 1}, true); c != 409 || !queued() {
		t.Errorf("refused redo: %d, still queued %v", c, queued())
	}
	if c, _ := exCall(t, "POST", "/api/ex/fb/e2/redo?kid=k1", M{"v": exLoad("k1", "fb", "e2").V}, true); c != 200 || queued() {
		t.Errorf("accepted redo: %d, still queued %v", c, queued())
	}
}

// A parent finishes an exercise and marks it: "child" is what the child had marked itself before, never the mark of the parent.
func TestOpenRevealChildField(t *testing.T) {
	for _, x := range []struct {
		self map[string]float64
		want any
	}{{map[string]float64{}, nil}, {map[string]float64{"1": 1}, 1.0}} {
		opSite(t)
		putEx(&ExRec{ID: "e2", State: "open", V: 4, CreatedAt: d3, UpdatedAt: d3, Draft: map[string]string{"1": "Parce qu'ils sont contents.", "2": "x"}, Self: x.self})
		if c, o := exCall(t, "POST", "/api/ex/fb/e2/reveal?kid=k1", M{"v": 4, "self": M{"1": 0.0}}, true); c != 200 {
			t.Fatal(c, o)
		}
		if m := asM(asM(asM(openLoad("k1", "fb", "e2")["items"])["1"])["mark"]); m == nil || jsNum(m["m"]) != 0 || !jsEq(m["child"], x.want) {
			t.Errorf("self before %v: mark %v", x.self, m)
		}
	}
}
