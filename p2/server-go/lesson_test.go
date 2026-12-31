// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"strings"
	"testing"
)

// Phase 3, D-067: a full explanation for one child and one answer, in three languages, checked before anybody sees it.

func lsT(zh, en, fr string) M { return M{"zh": zh, "en": en, "fr": fr} }

// lsDoc: a small explanation of q1 (right answer 4) in which everything is in order.
func lsDoc() M {
	h := func(k string) M { return lsT(k+" 中", k+" en", k+" fr") }
	step := func(k string) M { return M{"step": h(k), "b": A{M{"p": h("reason")}, M{"m": "eq"}}} }
	return M{"F": M{"eq": `2+2=4`, "ab": `\overline{AB}`, "ans": `\boxed{x=4}`},
		"parts": A{M{"h": h("Problem"), "b": A{M{"orig": 1}, M{"tr": M{"zh": A{"求 {ab}。"}, "fr": A{"Trouver {ab}."}}}}},
			M{"h": h("Topic"), "b": A{M{"ul": A{lsT("**领域：**{ab}", "**Field:** {ab}", "**Domaine :** {ab}")}}}},
			M{"h": h("Idea"), "b": A{M{"p": h("idea")}}},
			M{"h": h("Solution"), "b": A{step("one"), step("two"), M{"m": "ans"}}},
			M{"h": h("Your answer"), "own": true, "b": A{M{"p": h("own")}}},
			M{"h": h("Next time"), "b": A{M{"p": h("next")}}}},
		"answers": M{"x1": M{"v": "4", "f": "ans"}}, "official": "agree"}
}

var lsKey = M{"parts": A{M{"mode": "auto", "fields": A{M{"fid": "x1", "kind": "num", "v": "4"}}}}}

func TestLessonCheck(t *testing.T) {
	if bad := lessonCheck(lsDoc(), lsKey); len(bad) != 0 {
		t.Fatalf("a good one is refused: %v", bad)
	}
	part := func(d M, i int) M { return asM(asA(d["parts"])[i]) }
	first := func(d M, i int) M { return asM(asA(part(d, i)["b"])[0]) }
	for name, x := range map[string]struct {
		f    func(M)
		says string
	}{
		"wrong answer":            {func(d M) { d["answers"] = M{"x1": M{"v": "5", "f": "ans"}} }, "official answer"},
		"no answer":               {func(d M) { d["answers"] = M{} }, "official answer"},
		"another number is shown": {func(d M) { asM(d["F"])["ans"] = `\boxed{x=5}` }, "official answer"},
		"disagrees":               {func(d M) { d["official"] = "differs" }, "official solution"},
		"French is missing":       {func(d M) { delete(asM(first(d, 2)["p"]), "fr") }, "fr"},
		"only the heading":        {func(d M) { asM(first(d, 2)["p"])["en"] = " " }, "en"},
		"unknown formula":         {func(d M) { first(d, 2)["p"] = lsT("{zz}", "{zz}", "{zz}") }, "zz"},
		"formula left out":        {func(d M) { first(d, 2)["p"] = lsT("看 {ab}", "see", "voir {ab}") }, "formulas"},
		"another number in fr":    {func(d M) { first(d, 2)["p"] = lsT("有 3 个", "3 of them", "il y en a 4") }, "numbers"},
		"dollar":                  {func(d M) { first(d, 2)["p"] = lsT("$x$", "$x$", "$x$") }, "code"},
		"LaTeX in the text":       {func(d M) { first(d, 2)["p"] = lsT(`\frac12`, `\frac12`, `\frac12`) }, "code"},
		"heading marks":           {func(d M) { first(d, 2)["p"] = lsT("## a", "## a", "## a") }, "code"},
		"bold not closed":         {func(d M) { first(d, 2)["p"] = lsT("**a", "**a", "**a") }, "code"},
		"tags":                    {func(d M) { first(d, 2)["p"] = lsT("<b>a", "<b>a", "<b>a") }, "code"},
		"no translation":          {func(d M) { part(d, 0)["b"] = A{M{"orig": 1}} }, "translation"},
		"no question":             {func(d M) { part(d, 0)["b"] = asA(part(d, 0)["b"])[1:] }, "question"},
		"one step":                {func(d M) { part(d, 3)["b"] = asA(part(d, 3)["b"])[:1] }, "steps"},
		"too short":               {func(d M) { d["parts"] = asA(d["parts"])[:4] }, "parts"},
		"unknown block":           {func(d M) { first(d, 2)["html"] = "x" }, "block"},
		"link in a formula":       {func(d M) { asM(d["F"])["eq"] = `\href{http://a.b}{x}` }, "eq"},
		"drawing with a script": {func(d M) {
			d["svg"] = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 9 9"><script>1</script></svg>`
		}, "drawing"},
		"drawing with an event": {func(d M) {
			d["svg"] = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 9 9"><path d="M0 0" onload="x()"/></svg>`
		}, "drawing"},
		"drawing with a link": {func(d M) {
			d["svg"] = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 9 9"><image href="http://a.b/c.png"/></svg>`
		}, "drawing"},
		"drawing that is broken":  {func(d M) { d["svg"] = `<svg viewBox="0 0 9 9"><path>` }, "drawing"},
		"drawing never shown":     {func(d M) { d["svg"] = lsSvg }, "drawing"},
		"place without a drawing": {func(d M) { first(d, 2)["aux"] = lsT("图", "figure", "figure"); delete(first(d, 2), "p") }, "drawing"},
	} {
		d := lsDoc()
		x.f(d)
		bad := strings.Join(lessonCheck(d, lsKey), "; ")
		if !strings.Contains(bad, x.says) {
			t.Errorf("%s: %q does not say %q", name, bad, x.says)
		}
	}
	d := lsDoc()
	d["svg"] = lsSvg
	part(d, 3)["b"] = append(A{M{"aux": lsT("图", "figure", "figure")}}, asA(part(d, 3)["b"])...)
	if bad := lessonCheck(d, lsKey); len(bad) != 0 {
		t.Errorf("a good drawing is refused: %v", bad)
	}
	d = lsDoc()
	delete(d, "answers")
	if bad := lessonCheck(d, M{"parts": A{M{"mode": "write"}}}); len(bad) != 0 {
		t.Errorf("a proof has no answer to compare: %v", bad)
	}
}

const lsSvg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 90 90"><g stroke="#111" fill="none"><path d="M0 0L9 9"/><circle cx="3" cy="3" r="2"/></g><text x="1" y="2" font-size="9">A</text></svg>`

func lsRun(t *testing.T, ids ...any) (int, M) {
	t.Helper()
	return apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": "lesson", "ids": A(ids), "ai": "claude", "model": "claude-sonnet-5-6", "effort": "high"}, true)
}
func lsSend(t *testing.T, pass, q string, d M, final bool) (int, M) {
	t.Helper()
	return arProgram(t, pass, "POST", "/api/agent/lesson", M{"kid": "k1", "book": "mb", "q": q, "lesson": d, "final": final})
}
func lsGet(t *testing.T, q string, parent bool) (int, M) {
	t.Helper()
	return apiCall(t, mathAPI, "GET", "/api/math/lesson?book=mb&kid=k1&qid="+q, nil, parent)
}
func lsState(t *testing.T, parent bool) M {
	t.Helper()
	_, o := apiCall(t, mathAPI, "GET", "/api/math/state?book=mb&kid=k1", nil, parent)
	return asM(o["lessons"])
}

func TestLessonWay(t *testing.T) {
	pass := pmSite(t)
	if c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": "lesson", "ids": A{"mb:a1:q2"}}, false); c != 403 {
		t.Errorf("a child orders explanations: %d", c)
	}
	if c, o := lsRun(t, "mb:a1:q2", "mb:a1:q4", "mb:a1:q9"); c != 200 || o["n"] != 2.0 {
		t.Fatalf("ordered: %d %v", c, o)
	}
	if v := arView(t); v["n"] != 2.0 || v["left"] != 2.0 {
		t.Errorf("the run: %v", v)
	}
	_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	l := asA(o["lessons"])
	if len(l) != 2 || len(asA(o["jobs"])) != 0 {
		t.Fatalf("jobs %v", o)
	}
	j := asM(l[0])
	if j["q"] != "q2" || j["model"] != "claude-sonnet-5-6" || j["effort"] != "high" || j["mark"] != "w" || len(asA(j["answers"])) != 1 || len(asA(j["work"])) != 1 || jsStrOr(j["ver"], "") == "" {
		t.Errorf("what the program gets: %v", j)
	}
	// a bad one is sent back with the reasons, nothing is stored; the last try is kept and flagged
	d := lsDoc()
	d["official"] = "differs"
	if c, o := lsSend(t, pass, "q4", d, false); c != 200 || len(asA(o["bad"])) == 0 || asM(lsState(t, true)["q4"])["st"] != "queued" {
		t.Errorf("sent back: %d %v", c, o)
	}
	lsSend(t, pass, "q4", d, true)
	if x := asM(lsState(t, true)["q4"]); x["st"] != "bad" || len(asA(x["bad"])) == 0 {
		t.Errorf("flagged for the parent: %v", x)
	}
	if c, o := lsSend(t, pass, "q2", lsDoc(), false); c != 200 || len(asA(o["bad"])) != 0 {
		t.Fatalf("taken: %d %v", c, o)
	}
	if v := arView(t); v["state"] != "done" {
		t.Errorf("the run is over: %v", v)
	}
	if c, _ := lsSend(t, pass, "q2", lsDoc(), false); c != 409 {
		t.Errorf("nobody asked for it any more: %d", c)
	}
	// the parent reads it, the child not
	c, x := lsGet(t, "q2", true)
	if c != 200 || len(asA(asM(x["lesson"])["parts"])) != 6 || x["model"] != "claude-sonnet-5-6" {
		t.Errorf("the parent: %d %v", c, x)
	}
	if c, x := lsGet(t, "q2", false); c != 403 || x["lesson"] != nil || len(lsState(t, false)) != 0 {
		t.Errorf("not given yet, but the child gets %d %v %v", c, x, lsState(t, false))
	}
	at := asM(lsState(t, true)["q2"])["at"]
	if c, _ := pmPage(t, A{}, "lessons", M{"q4": asM(lsState(t, true)["q4"])["at"]}); c != 409 {
		t.Errorf("a flagged one was given to the child: %d", c)
	}
	if c, _ := pmPage(t, A{}, "lessons", M{"q2": "2026-01-01"}); c != 409 {
		t.Errorf("not the one on the screen: %d", c)
	}
	if c, x := pmPage(t, A{}, "lessons", M{"q2": at}); c != 200 {
		t.Fatalf("given: %d %v", c, x)
	}
	// given: the child sees that there is one, but reads it only after a correction
	if x := lsState(t, false); asM(x["q2"]) == nil || x["q4"] != nil || asM(x["q2"])["model"] != nil {
		t.Errorf("the child is told: %v", x)
	}
	if c, x := lsGet(t, "q2", false); c != 403 || x["lesson"] != nil {
		t.Errorf("before a correction: %d", c)
	}
	if c, x := apiCall(t, mathAPI, "POST", "/api/math/check?book=mb", M{"set": "1.1", "qid": "q2", "ans": M{}, "seen": 1}, false); c != 200 {
		t.Fatal(c, x)
	}
	if c, x := lsGet(t, "q2", false); c != 200 || x["lesson"] == nil || x["kv"] != nil {
		t.Errorf("after a correction: %d %v", c, x["at"])
	}
	// a new attempt: closed again until its own correction
	st := load("k1", "mb")
	st["attempts"] = append(asA(st["attempts"]), mAtt("a9", "1.1", "2026-12-30T10:00:00.000Z", mRound(arAt, "q2", "w")))
	save("k1", "mb", st)
	if c, _ := lsGet(t, "q2", false); c != 403 {
		t.Errorf("a new attempt shows the answer: %d", c)
	}
}

func TestLessonAgain(t *testing.T) { // written again: the parent looks at it first; the one before stays in the record
	pass := pmSite(t)
	lsRun(t, "mb:a1:q2")
	lsSend(t, pass, "q2", lsDoc(), false)
	pmPage(t, A{}, "lessons", M{"q2": asM(lsState(t, true)["q2"])["at"]})
	if c, o := lsRun(t, "mb:a1:q2"); c != 200 {
		t.Fatal(c, o)
	}
	if x := asM(lsState(t, true)["q2"]); x["st"] != "queued" || lsState(t, false)["q2"] == nil {
		t.Errorf("while it is written the child keeps the one it has: %v", x)
	}
	d := lsDoc()
	asM(d["F"])["eq"] = "4=2+2"
	lsSend(t, pass, "q2", d, false)
	if lsState(t, false)["q2"] != nil {
		t.Error("the new one is shown without the parent")
	}
	if o := readDoc(lessonText("k1", "mb", "q2")); len(asA(o["old"])) != 1 || !jsEq(asM(asM(o["lesson"])["F"])["eq"], "4=2+2") || !jsEq(o["schemaVersion"], recSchema) {
		t.Errorf("record %v", len(o))
	}
}

func TestLessonFails(t *testing.T) {
	pass := pmSite(t)
	lsRun(t, "mb:a1:q2")
	for range runTries {
		arProgram(t, pass, "POST", "/api/agent/lesson", M{"kid": "k1", "book": "mb", "q": "q2", "fail": "no answer"})
	}
	if x := asM(lsState(t, true)["q2"]); x["st"] != "fail" || x["why"] != "no answer" {
		t.Errorf("given up: %v", x)
	}
	if f := asA(arView(t)["failed"]); len(f) != 1 || asM(f[0])["q"] != "q2" {
		t.Errorf("the run says so: %v", f)
	}
}

func TestModelAndEffort(t *testing.T) {
	pass := pmSite(t)
	run := func(kind, model, effort string) int {
		c, _ := apiCall(t, agentAdmin, "POST", "/api/agent/run", M{"kid": "k1", "kind": kind, "ids": A{"mb:a1:q2"}, "ai": "claude", "model": model, "effort": effort}, true)
		return c
	}
	if c := run("", "claude-sonnet-5-6", "medium"); c != 409 {
		t.Errorf("a model that has not passed the self-check marks: %d", c)
	}
	if run("lesson", "gpt-9", "medium") != 400 || run("", agentModel, "max") != 400 {
		t.Error("unknown model or level")
	}
	if c := run("", agentModel, "xhigh"); c != 200 {
		t.Fatal(c)
	}
	_, o := arProgram(t, pass, "GET", "/api/agent/jobs", nil)
	if x := asM(asA(asM(asA(o["jobs"])[0])["items"])[0]); x["model"] != agentModel || x["effort"] != "xhigh" {
		t.Errorf("the program is told: %v", x)
	}
}

func TestLessonProgramReasons(t *testing.T) { // what only the Mac can see (a formula KaTeX cannot show) counts like the checks of the site
	pass := pmSite(t)
	lsRun(t, "mb:a1:q2")
	send := func(final bool) M {
		_, o := arProgram(t, pass, "POST", "/api/agent/lesson", M{"kid": "k1", "book": "mb", "q": "q2", "lesson": lsDoc(), "final": final, "bad": A{"formula eq: no such command"}})
		return o
	}
	if o := send(false); len(asA(o["bad"])) != 1 || asM(lsState(t, true)["q2"])["st"] != "queued" {
		t.Errorf("saved with a broken formula: %v", o)
	}
	send(true)
	if x := asM(lsState(t, true)["q2"]); x["st"] != "bad" || len(asA(x["bad"])) != 1 || readDoc(lessonText("k1", "mb", "q2"))["lesson"] != nil {
		t.Errorf("the parent is told, nothing is kept to show: %v", x)
	}
}
