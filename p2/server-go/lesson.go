// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* A full explanation for one child and one answer (phase 3, D-067), written by Claude on the Mac in Chinese, English and French at once.
   The texts that come with a book and explain.go are another thing and stay as they are.
   Parent:  POST /api/agent/run {kid, kind: "lesson", ids, model, effort} orders them (agentrun.go); GET /api/math/lesson?book=&kid=&qid=;
            POST /api/math/page {lessons: {question: at}} gives them to the child (pagemark.go)
   Child:   GET /api/math/lesson?book=&qid=   only when it was given, and only after a correction (or when the first answer was right): the answer is in it
   Program: GET /api/agent/jobs has lessons: [...]; POST /api/agent/lesson {kid, book, q, lesson, final, bad: [what KaTeX cannot show]} answers {bad: [reasons]}: write it again; final: keep the reasons for the parent
            or {kid, book, q, fail}
   In the child's folder: lesson/<book>.json {question: {a, auto, tries, fail, at, bad, model, effort, share}} and lesson/<book>~<question>.json with the text:
   lesson {F: {name: LaTeX}, parts: [{h, own, b: [...]}], answers: {fid: {v, f}}, official: agree|differs, svg}. Every formula stands once, in F; the texts name it: {name}.
   A text is {zh, en, fr}. Kinds: p; ul, ol: [text]; m: name; orig (the question of the book); tr: {zh: [..], fr: [..]}; aux: caption (the drawing); step: text with b. */

import (
	"encoding/xml"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
)

const (
	lessonOld  = 3    // so many earlier texts stay in the record
	lessonRef  = "|L" // the end of the name of an explanation in a run
	lessonBads = 12
)

func lessonDir(kid string) string           { return filepath.Join(kidRoot(kid), "lesson") }
func lessonIndex(kid, id string) string     { return filepath.Join(lessonDir(kid), id+".json") }
func lessonText(kid, id, qid string) string { return filepath.Join(lessonDir(kid), id+"~"+qid+".json") }
func lessonLoad(kid, id string) M           { return readStrict(lessonIndex(kid, id)) }

/* ---------- the check ---------- */

var (
	reLessonKey  = regexp.MustCompile(`\{([A-Za-z][A-Za-z0-9]{0,23})\}`)
	reLessonName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,23}$`)
	reDigits     = regexp.MustCompile(`\d+`)
	reTexBad     = regexp.MustCompile(`\\(href|url|includegraphics|html\w*|def|gdef|newcommand|let|input)\b|\$`)
	svgTags      = map[string]bool{"svg": true, "g": true, "path": true, "line": true, "polyline": true, "polygon": true, "circle": true, "ellipse": true, "rect": true, "text": true, "tspan": true, "title": true, "desc": true, "defs": true, "marker": true}
	lessonLangs  = []string{"zh", "en", "fr"}
)

type lessonLook struct {
	f     M
	bad   []string
	orig  bool
	tr    bool
	aux   bool
	steps int
}

func (l *lessonLook) say(where, s string, a ...any) {
	l.bad = append(l.bad, where+": "+fmt.Sprintf(s, a...))
}

// lessonCheck: what is wrong with an explanation; empty = it may be shown. key: the right answers of the question.
func lessonCheck(d, key M) []string {
	l := &lessonLook{f: asM(d["F"])}
	for k, v := range l.f {
		if s, _ := v.(string); !reLessonName.MatchString(k) || strings.TrimSpace(s) == "" || len(s) > 2000 || reTexBad.MatchString(s) {
			l.say("formula "+short(k, 30), "not allowed")
		}
	}
	parts := asA(d["parts"])
	if len(parts) < 6 || len(parts) > 12 {
		l.say("parts", "%d parts, there must be 6 to 12", len(parts))
	}
	for i, v := range parts {
		p, w := asM(v), fmt.Sprintf("part %d", i+1)
		l.text(w+" heading", p["h"])
		if len(asA(p["b"])) == 0 {
			l.say(w, "is empty")
		}
		l.blocks(w, asA(p["b"]), true)
	}
	if !l.orig {
		l.say("question", "the place of the question of the book (orig) is missing")
	}
	if !l.tr {
		l.say("translation", "the translation of the question is missing")
	}
	if l.steps < 2 {
		l.say("steps", "%d steps, a solution has at least 2", l.steps)
	}
	if s, _ := d["svg"].(string); s != "" || l.aux {
		if why := svgBad(s); why != "" {
			l.say("drawing", "%s", why)
		} else if !l.aux {
			l.say("drawing", "it is not shown anywhere (aux)")
		}
	}
	if d["official"] != "agree" {
		l.say("official solution", "the explanation does not agree with the official solution: %s", short(d["why"], 300))
	}
	fields, _ := mathFields(key)
	for _, f := range fields {
		fid := jsStr(f["fid"])
		x := asM(asM(d["answers"])[fid])
		v, _ := x["v"].(string)
		show, _ := l.f[jsStr(x["f"])].(string)
		if !checkField(f, v) || show == "" || !strings.Contains(strings.Join(reDigits.FindAllString(show, -1), ""), strings.Join(reDigits.FindAllString(v, -1), "")) {
			l.say("answer "+fid, "%q (shown as %q) is not the official answer", short(v, 60), short(show, 80))
		}
	}
	sort.Strings(l.bad)
	return l.bad
}

func (l *lessonLook) blocks(w string, b A, top bool) {
	for i, v := range b {
		x, at, n := asM(v), fmt.Sprintf("%s, block %d", w, i+1), 0
		for k, y := range x {
			switch k {
			case "p":
				l.text(at, y)
			case "ul", "ol":
				if len(asA(y)) == 0 {
					l.say(at, "an empty list")
				}
				for _, z := range asA(y) {
					l.text(at, z)
				}
			case "m":
				if s, _ := y.(string); l.f[s] == nil {
					l.say(at, "the formula %q is not in F", short(y, 30))
				}
			case "orig":
				l.orig = true
			case "tr":
				l.tr = true
				l.translation(at, asM(y))
			case "aux":
				l.aux = true
				l.text(at, y)
			case "step":
				l.steps++
				l.text(at, y)
				if len(asA(x["b"])) == 0 || !top {
					l.say(at, "a step without a text, or a step in a step")
				} else {
					l.blocks(at, asA(x["b"]), false)
				}
			case "b":
				if x["step"] == nil {
					l.say(at, "block unknown")
				}
				continue
			default:
				l.say(at, "block %q unknown", short(k, 20))
			}
			n++
		}
		if n != 1 {
			l.say(at, "block with %d kinds, there must be one", n)
		}
	}
}

// text: complete in three languages, the same formulas and numbers in each, no code.
func (l *lessonLook) text(at string, v any) {
	t := asM(v)
	s := map[string]string{}
	for _, g := range lessonLangs {
		x, _ := t[g].(string)
		if s[g] = strings.TrimSpace(x); s[g] == "" {
			l.say(at, "%s is missing", g)
			return
		}
	}
	l.same(at, s)
	letters := func(x string, f func(rune) bool) (n int) {
		for _, r := range reLessonKey.ReplaceAllString(x, "") {
			if f(r) {
				n++
			}
		}
		return
	}
	if n := letters(s["en"], unicode.IsLetter); n >= 25 && (letters(s["zh"], func(r rune) bool { return unicode.Is(unicode.Han, r) }) == 0 || s["fr"] == s["en"]) {
		l.say(at, "not translated: zh or fr is the English text")
	}
}

func (l *lessonLook) same(at string, s map[string]string) {
	keys, nums := map[string]string{}, map[string]string{}
	for g, x := range s {
		k := []string{}
		for _, m := range reLessonKey.FindAllStringSubmatch(x, -1) {
			if l.f[m[1]] == nil {
				l.say(at, "the formula {%s} is not in F", m[1])
			}
			k = append(k, m[1])
		}
		rest := reLessonKey.ReplaceAllString(x, " ")
		if strings.ContainsAny(rest, "$\\#{}<>`^_") || strings.Count(rest, "**")%2 == 1 || strings.Contains(strings.ReplaceAll(rest, "**", ""), "*") {
			l.say(at, "code in the text (%s): %s", g, short(x, 120))
		}
		d := reDigits.FindAllString(rest, -1)
		sort.Strings(k)
		sort.Strings(d)
		keys[g], nums[g] = strings.Join(slices.Compact(k), " "), strings.Join(slices.Compact(d), " ")
	}
	for g := range s {
		if keys[g] != keys["zh"] {
			l.say(at, "the formulas differ: zh has %s, %s has %s", keys["zh"], g, keys[g])
		}
		if nums[g] != nums["zh"] {
			l.say(at, "the numbers differ: zh has %s, %s has %s", nums["zh"], g, nums[g])
		}
	}
}

// translation of the question: the same paragraphs in Chinese and French.
func (l *lessonLook) translation(at string, t M) {
	zh, fr := asA(t["zh"]), asA(t["fr"])
	if len(zh) == 0 || len(zh) != len(fr) {
		l.say(at, "the translation has %d paragraphs in zh and %d in fr", len(zh), len(fr))
		return
	}
	for i := range zh {
		a, _ := zh[i].(string)
		b, _ := fr[i].(string)
		if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
			l.say(at, "the translation has an empty paragraph")
			return
		}
		l.same(at, map[string]string{"zh": a, "fr": b})
	}
}

// svgBad: a drawing is shown only as a picture (<img>), where no script runs; what does not belong into a drawing is refused all the same.
func svgBad(s string) string {
	if s == "" {
		return "it is missing"
	}
	if len(s) > 40000 {
		return "it is too large"
	}
	d, depth, n := xml.NewDecoder(strings.NewReader(s)), 0, 0
	for {
		t, err := d.Token()
		if err != nil {
			if depth == 0 && n > 0 && err.Error() == "EOF" {
				return ""
			}
			return "it is not complete: " + err.Error()
		}
		switch e := t.(type) {
		case xml.StartElement:
			if n++; !svgTags[e.Name.Local] || (n == 1) != (e.Name.Local == "svg") {
				return "<" + short(e.Name.Local, 20) + "> is not allowed"
			}
			depth++
			box := false
			for _, a := range e.Attr {
				k, v := strings.ToLower(a.Name.Local), strings.ToLower(a.Value)
				box = box || k == "viewbox"
				if strings.HasPrefix(k, "on") || k == "href" || k == "style" || k == "src" || strings.Contains(v, "javascript:") || strings.Contains(strings.ReplaceAll(v, "url(#", ""), "url(") {
					return k + " is not allowed"
				}
			}
			if n == 1 && !box {
				return "the viewBox is missing"
			}
		case xml.EndElement:
			depth--
		case xml.Directive, xml.ProcInst:
			return "only the drawing itself is allowed"
		}
	}
}

/* ---------- ordering, writing ---------- */

// lessonIDs: the answers a parent ticked; right ones too.
func lessonIDs(kid string, ids A) []runQ {
	l, st := []runQ{}, map[string]M{}
	for _, v := range ids {
		s := jsStrOr(v, "")
		id, _, _ := strings.Cut(s, ":")
		att, qid, ok := anaID(id, s)
		if !ok || !reBookRef.MatchString(id) || knowBook(mathPre+id) == nil {
			continue
		}
		if st[id] == nil {
			st[id] = load(kid, id)
		}
		for _, av := range asA(st[id]["attempts"]) {
			if a := asM(av); a != nil && jsEq(a["id"], att) && !truthy(a["deleted"]) && triesOf(a, qid) > 0 {
				l = append(l, runQ{kid: kid, book: id, qid: qid + lessonRef, att: att, task: "lesson"})
			}
		}
	}
	return l
}

func lessonQueue(l []runQ, ai, model, effort string) {
	files := map[string]M{}
	for _, q := range l {
		s := files[q.book]
		if s == nil {
			s = lessonLoad(q.kid, q.book)
			files[q.book] = s
		}
		qid := strings.TrimSuffix(q.qid, lessonRef)
		e := asM(s[qid])
		if e == nil {
			e = M{}
			s[qid] = e
		}
		e["a"], e["auto"], e["ai"], e["model"], e["effort"] = q.att, isoNow(), ai, model, effort
		for _, k := range []string{"tries", "fail", "bad"} {
			delete(e, k)
		}
	}
	for id, s := range files {
		writeJ(lessonIndex(l[0].kid, id), s)
	}
}

// lessonJobs: what the program gets for each explanation. Only the answers and the working, no name.
func lessonJobs() A {
	o := A{}
	for _, k := range users.Kids {
		o = append(o, kidLessonJobs(k)...)
	}
	return o
}

func kidLessonJobs(k *Kid) (o A) {
	defer func() {
		if e := recover(); e != nil {
			d, ok := e.(damaged)
			if !ok {
				panic(e)
			}
			log.Println("lesson jobs, child left out:", d)
			o = nil
		}
	}()
	for _, bk := range mathKnowBooks() {
		id := strings.TrimPrefix(bk, mathPre)
		s := lessonLoad(k.ID, id)
		qs := []string{}
		for q, v := range s {
			if truthy(asM(v)["auto"]) {
				qs = append(qs, q)
			}
		}
		sort.Strings(qs)
		if len(qs) == 0 {
			continue
		}
		st := load(k.ID, id)
		stale := false
		for _, q := range qs {
			e := asM(s[q])
			a := attemptOf(st, e["a"])
			if a == nil || triesOf(a, q) == 0 {
				delete(e, "auto")
				stale = true
				continue
			}
			work, ans := workOf(k.ID, id, a, q, 0, "analyse")
			x := M{"kid": k.ID, "book": id, "ver": bookVer(id), "id": id + ":" + jsStr(a["id"]) + ":" + q, "q": q, "task": "mark", "tries": jsNumOr0(e["tries"]), "model": e["model"], "effort": e["effort"], "mark": eff(a, q, 0), "answers": ans, "work": work}
			if n := asM(asM(a["notes"])[q]); n["src"] == "ai" { // never the parent's own words: a name could be in them
				x["note"] = n["t"]
			}
			o = append(o, x)
		}
		if stale {
			writeJ(lessonIndex(k.ID, id), s)
		}
	}
	return o
}

func attemptOf(st M, id any) M {
	for _, av := range asA(st["attempts"]) {
		if a := asM(av); a != nil && jsEq(a["id"], id) && !truthy(a["deleted"]) {
			return a
		}
	}
	return nil
}

// lessonResult: the program hands one in, or says why there is none.
func lessonResult(c *Ctx, cfg M) {
	d := c.body()
	kid, id, q := jsStrOr(d["kid"], ""), jsStrOr(d["book"], ""), jsStrOr(d["q"], "")
	if findKid(kid) == nil || !reBookRef.MatchString(id) || knowBook(mathPre+id) == nil {
		errMsg(c, 400, "bad book")
		return
	}
	s := lessonLoad(kid, id)
	e := asM(s[q])
	a := attemptOf(load(kid, id), e["a"])
	if e == nil || !truthy(e["auto"]) || a == nil {
		errMsg(c, 409, "not queued")
		return
	}
	if run := asM(cfg["run"]); run != nil {
		runSign(run)
		writeJ(agentFile(), cfg)
	}
	if why := short(d["fail"], 300); why != "" {
		e["tries"], e["fail"] = jsNumOr0(e["tries"])+1, why
		if jsNumOr0(e["tries"]) >= runTries {
			delete(e, "auto")
		}
		writeJ(lessonIndex(kid, id), s)
		send(c, 200, M{"bad": A{}}, nil)
		return
	}
	key, l := asM(keysOf(id)[q]), asM(d["lesson"])
	bad := lessonCheck(l, key)
	if !effIs(a, q, 0, "c") && !slices.ContainsFunc(asA(l["parts"]), func(p any) bool { return asM(p)["own"] == true }) {
		bad = append(bad, "own: the part about the mistake of the child is missing")
	}
	for _, v := range asA(d["bad"]) { // what the program found: it alone has KaTeX
		bad = append(bad, short(v, 300))
	}
	bad = bad[:min(len(bad), lessonBads)]
	if len(bad) > 0 {
		if d["final"] == true {
			e["bad"], e["badAt"] = bad, isoNow()
			e["tries"], e["fail"] = runTries, short(strings.Join(bad, "; "), 300)
			delete(e, "auto")
			writeJ(lessonIndex(kid, id), s)
		}
		send(c, 200, M{"bad": bad}, nil)
		return
	}
	at, f := isoNow(), lessonText(kid, id, q)
	r := M{"schemaVersion": recSchema, "subject": "math", "a": e["a"], "n": triesOf(a, q), "at": at, "kv": kvOf(key), "by": e["ai"], "model": e["model"], "effort": e["effort"], "lesson": l}
	if p := readStrict(f); p["lesson"] != nil {
		x := M{"at": p["at"], "model": p["model"], "effort": p["effort"], "a": p["a"], "lesson": p["lesson"]}
		old := append(asA(p["old"]), x)
		r["old"] = old[max(0, len(old)-lessonOld):]
	}
	writeJ(f, r)
	s[q] = M{"a": e["a"], "at": at, "ai": e["ai"], "model": e["model"], "effort": e["effort"]} // a new text: the parent looks at it first
	writeJ(lessonIndex(kid, id), s)
	send(c, 200, M{"bad": A{}}, nil)
}

/* ---------- reading ---------- */

// lessonStates: for the parent how far each one is; for the child only those it was given.
func lessonStates(kid, id string, parent bool) M {
	o := M{}
	for q, v := range lessonLoad(kid, id) {
		e := asM(v)
		if !parent {
			if e["share"] != nil && e["at"] != nil {
				o[q] = M{"at": e["at"]}
			}
			continue
		}
		x := M{"a": e["a"], "at": e["at"], "model": e["model"], "effort": e["effort"], "share": e["share"] != nil}
		switch {
		case truthy(e["auto"]):
			x["st"] = "queued"
		case e["bad"] != nil:
			x["st"], x["bad"] = "bad", e["bad"]
		case jsNumOr0(e["tries"]) >= runTries:
			x["st"], x["why"] = "fail", e["fail"]
		default:
			x["st"] = "ready"
		}
		o[q] = x
	}
	return o
}

// lessonOpen: the child has done its part: a correction, or right the first time. A new attempt begins closed.
func lessonOpen(st, meta M, q string) bool {
	for _, s := range allSets(meta, st) {
		if contains(strList(s["qids"]), q) {
			if a := latestOf(st, s["id"]); a != nil && (triesOf(a, q) >= 2 || (triesOf(a, q) == 1 && effIs(a, q, 0, "c"))) {
				return true
			}
		}
	}
	return false
}

func lessonRead(c *Ctx, kid, id string) {
	q := c.q.Get("qid")
	if c.method != "GET" || asM(keysOf(id)[q]) == nil {
		errMsg(c, 404, "no such question")
		return
	}
	e := asM(lessonLoad(kid, id)[q])
	if !c.parent && (e["share"] == nil || !lessonOpen(load(kid, id), kidMeta(findKid(kid), id, bookMeta(id)), q)) {
		errMsg(c, 403, "Correct your answer once first.")
		return
	}
	r := readStrict(lessonText(kid, id, q))
	if r["lesson"] == nil || !jsEq(r["at"], e["at"]) {
		errMsg(c, 404, "no explanation")
		return
	}
	o := M{"at": r["at"], "model": r["model"], "effort": r["effort"], "lesson": r["lesson"]}
	if c.parent {
		f, _ := mathFields(asM(keysOf(id)[q]))
		o["proof"], o["share"] = len(f) == 0, e["share"] != nil // proof: no answer the program could compare
	}
	send(c, 200, o, nil)
}

// lessonGive: the explanations on the parent's screen are for the child now. In memory only.
func lessonGive(s, a, want M) (status int, msg string) {
	for q, at := range want {
		e := asM(s[q])
		if e == nil || jsStrOr(at, "") == "" || !jsEq(e["at"], at) || !jsEq(e["a"], a["id"]) {
			return 409, "The explanation of question " + short(q, 20) + " has changed. Load the page again."
		}
		if e["share"] == nil {
			e["share"] = isoNow()
		}
	}
	return 0, ""
}
