// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Step analysis of wrong maths questions, see P4-math-knowledge-design.md sections 11 and 13.
   A parent queues a question, exports the queue (made by the page), has it analysed outside and imports the result file.
   Format of the result: pipeline/math_src/ANALYSIS-FORMAT.md.
   data/math/<kid>/analysis/<book>.json: {question: {queued, a, hist:[...], undone, share}}; the newest entry of hist counts, nothing is ever removed.
   data/math/<kid>/work/<book>~<key>~<ms>-<k|p>.jpg: photos of drafts, k = added by the child, p = by a parent. */

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const workMax = 4 // photos per question

var reWorkFile = regexp.MustCompile(`^([A-Za-z0-9_-]+)~([A-Za-z0-9_.-]+)~(\d{13})-([kp])\.jpg$`)

func anaFile(kid, id string) string { return filepath.Join(kidRoot(kid), "analysis", id+".json") }

// anaLoad: a file that cannot be read is an error, never an empty list that would be saved over it.
func anaLoad(kid, id string) M { return readStrict(anaFile(kid, id)) }
func anaSave(kid, id string, o M) {
	writeJ(anaFile(kid, id), o)
}

func anaLast(e M) M {
	if h := asA(e["hist"]); len(h) > 0 {
		return asM(h[len(h)-1])
	}
	return nil
}

// anaEff: the analysis that changes the numbers; nil when there is none, it was undone, is unsure, or is about another attempt.
func anaEff(e M, att string) M {
	l := anaLast(e)
	if l == nil || truthy(e["undone"]) || jsStrOr(e["a"], "") != att || jsEq(l["conf"], "low") || jsEq(l["type"], "unclear") {
		return nil
	}
	return l
}

/* ---------- the child's working: handwriting and photos ---------- */

// photoMeta: does the JPEG still have anything besides the picture and its colour profile (Exif, XMP, IPTC, a comment)? The same blocks as stripMeta in
// know-math.js takes out. What cannot be read counts as yes.
func photoMeta(b []byte) bool {
	for i := 2; i+4 <= len(b); {
		m := b[i+1]
		if b[i] != 0xFF {
			return true
		}
		if m == 0xFF { // a fill byte
			i++
			continue
		}
		if m == 0xDA { // the picture itself begins
			return bytes.Contains(b[i:], []byte("Exif\x00\x00")) || bytes.Contains(b[i:], []byte("<x:xmpmeta"))
		}
		if m >= 0xE1 && m <= 0xEF && m != 0xE2 || m == 0xFE {
			return true
		}
		n := int(b[i+2])<<8 | int(b[i+3])
		if n < 2 || m == 0xE2 && !bytes.HasPrefix(b[i+4:min(len(b), i+2+n)], []byte("ICC_PROFILE\x00")) {
			return true
		}
		i += 2 + n
	}
	return true
}

// workKey: does this answer exist, and may the child still change its working?
func workKey(kid, id, key string) (exists, open bool) {
	if strings.HasPrefix(key, "r.") {
		p := mathPart(kid, id, key)
		return p != nil, p != nil && p.Rec.State != "closed"
	}
	aid, qid, ok := strings.Cut(key, "-")
	if !ok || isKeptInk(key) {
		return false, false
	}
	st := load(kid, id)
	for _, av := range asA(st["attempts"]) {
		if a := asM(av); a != nil && jsEq(a["id"], aid) {
			for _, s := range allSets(bookMeta(id), st) {
				if jsEq(s["id"], a["set"]) && contains(strList(s["qids"]), qid) {
					return true, !truthy(a["deleted"]) && sameAttempt(latestOf(st, a["set"]), a) && editableQ(a, qid)
				}
			}
		}
	}
	return false, false
}

func workDir(kid string) string { return filepath.Join(kidRoot(kid), "work") }

// workList: key -> photos, oldest first.
func workList(kid, id string) map[string]A {
	o := map[string]A{}
	for _, n := range listF(workDir(kid)) {
		if m := reWorkFile.FindStringSubmatch(n); m != nil && m[1] == id {
			ms := int64(jsNumOr0(m[3]))
			o[m[2]] = append(o[m[2]], M{"f": n, "at": time.UnixMilli(ms).UTC().Format("2006-01-02T15:04:05.000Z"), "by": m[4]})
		}
	}
	return o
}

func inkKeys(kid, id string) M {
	o := M{}
	for _, n := range listF(filepath.Join(kidRoot(kid), "ink")) {
		if k, ok := strings.CutPrefix(strings.TrimSuffix(n, ".json"), id+"~"); ok && strings.HasSuffix(n, ".json") && !inkEmpty(kid, id, k) {
			o[k] = true
		}
	}
	return o
}

// keepFirstInk copies the handwriting of the first marking: the correction is written over it.
func keepFirstInk(kid, id string, a M, qids []string) {
	for _, qid := range qids {
		f := filepath.Join(kidRoot(kid), "ink", id+"~"+jsStr(a["id"])+"-"+qid+".json")
		if b, err := readF(f); err == nil && len(b) > 0 {
			keep(strings.TrimSuffix(f, ".json")+".first.json", b)
		}
	}
}

func workAPI(c *Ctx, kid, id string) {
	f, key := c.q.Get("file"), c.q.Get("key")
	if f != "" {
		m := reWorkFile.FindStringSubmatch(f)
		if m == nil || m[1] != id || strings.Contains(f, "..") {
			errMsg(c, 404, "not found")
			return
		}
		p := filepath.Join(workDir(kid), f)
		if !hasF(p) {
			errMsg(c, 404, "not found")
			return
		}
		if c.method == "GET" {
			c.stream(p, map[string]string{"Content-Type": "image/jpeg", "Cache-Control": "private, max-age=3600"}, true)
			return
		}
		if c.method == "DELETE" {
			if _, open := workKey(kid, id, m[2]); !c.parent && (!open || m[4] != "k") {
				errMsg(c, 409, "This answer is locked.")
				return
			}
			drop(p)
			send(c, 200, M{"photos": workList(kid, id), "ink": inkKeys(kid, id)}, nil)
			return
		}
	}
	switch c.method {
	case "GET":
		send(c, 200, M{"photos": workList(kid, id), "ink": inkKeys(kid, id)}, nil)
	case "POST":
		if !mOkID(key) {
			errMsg(c, 400, "bad key")
			return
		}
		ok, open := workKey(kid, id, key)
		if !ok {
			errMsg(c, 404, "no such answer")
			return
		}
		if !c.parent && !open {
			errMsg(c, 409, "This answer is locked.")
			return
		}
		b := c.rawBody(4e6)
		if len(b) < 100 || !bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}) {
			errMsg(c, 400, "Choose a photo.")
			return
		}
		if photoMeta(b) { // the page removes it; a photo with its place and time is never kept
			errMsg(c, 400, "The photo still has its metadata.")
			return
		}
		if len(workList(kid, id)[key]) >= workMax {
			errMsg(c, 400, fmt.Sprintf("At most %d photos for one question.", workMax))
			return
		}
		by := "k"
		if c.parent {
			by = "p"
		}
		for ms := nowMs(); ; ms++ {
			p := filepath.Join(workDir(kid), fmt.Sprintf("%s~%s~%d-%s.jpg", id, key, ms, by))
			err := store.Create(relData(p), b)
			if os.IsExist(err) {
				continue
			}
			if err != nil {
				panic(err)
			}
			break
		}
		send(c, 200, M{"photos": workList(kid, id), "ink": inkKeys(kid, id)}, nil)
	default:
		errMsg(c, 405, "method not allowed")
	}
}

/* ---------- the result of an analysis ---------- */

var (
	anaTypes = map[string]string{"knowledge": "knowledge", "知识点": "knowledge", "知识点错误": "knowledge", "slip": "slip", "计算失误": "slip", "计算错误": "slip", "misread": "misread", "看错题": "misread", "抄错": "misread", "看错题或抄错": "misread", "unclear": "unclear", "看不清": "unclear", "没写完": "unclear"}
	anaConf  = map[string]string{"high": "high", "高": "high", "medium": "medium", "中": "medium", "low": "low", "低": "low"}
)

// pointOf accepts "m.mb-6-1" or the number in the book, "6.1".
func pointOf(b *kBook, v any) string {
	s := strings.TrimSpace(jsStrOr(v, ""))
	if t := b.tags[s]; t != nil && jsStrOr(t["parent"], "") != "" {
		return s
	}
	for id, t := range b.tags {
		if s != "" && jsStrOr(t["n"], "") == s {
			return id
		}
	}
	return ""
}

func short(v any, n int) string { return u16slice(strings.TrimSpace(jsStrOr(v, "")), n) }

// tri reads a text that may come in three languages, {zh, en, fr}: the main text is Chinese (or the first one there is), tr holds the others.
func tri(v any, n int) (string, M) {
	o := asM(v)
	if o == nil {
		return short(v, n), nil
	}
	t, tr := short(o["zh"], n), M{}
	for _, l := range []string{"en", "fr"} {
		if x := short(o[l], n); x != "" {
			if t == "" {
				t = x
			}
			tr[l] = x
		}
	}
	if len(tr) == 0 {
		return t, nil
	}
	return t, tr
}

// triInto stores such a text in e[k] and its translations in e["tr"][k].
func triInto(e M, k string, v any, n int) {
	t, tr := tri(v, n)
	e[k] = t
	if tr != nil {
		if asM(e["tr"]) == nil {
			e["tr"] = M{}
		}
		asM(e["tr"])[k] = tr
	}
}

// anaEntry checks one result; the text says what is wrong with it.
func anaEntry(b *kBook, r M, src string) (M, string) {
	typ, conf := anaTypes[strings.ToLower(short(r["type"], 40))], anaConf[strings.ToLower(short(r["confidence"], 40))]
	if typ == "" {
		return nil, "type must be knowledge, slip, misread or unclear"
	}
	if conf == "" {
		return nil, "confidence must be high, medium or low"
	}
	e := M{"at": isoNow(), "src": src, "type": typ, "conf": conf, "note": short(r["note"], 2000)}
	triInto(e, "error", r["error"], 2000)
	triInto(e, "should", r["should"], 2000)
	rd := A{}
	for _, x := range asA(r["reading"]) {
		if len(rd) < 60 {
			rd = append(rd, short(x, 1000))
		}
	}
	e["reading"] = rd
	if typ == "unclear" {
		return e, ""
	}
	s := jsNum(r["step"])
	if s != s || s < 1 || s > 200 || s != float64(int(s)) {
		return nil, "step must be the number of the first wrong step (1, 2, 3 ...)"
	}
	e["step"] = int(s)
	if p := pointOf(b, r["point"]); p != "" {
		e["point"] = p
	} else if typ == "knowledge" {
		return nil, fmt.Sprintf("point %q is not in the list of points", short(r["point"], 60))
	}
	return e, ""
}

// anaID: "<book>:<attempt>:<question>", as written by the export.
func anaID(id, v string) (att, qid string, ok bool) {
	l := strings.Split(strings.TrimSpace(v), ":")
	if len(l) != 3 || l[0] != id {
		return "", "", false
	}
	return l[1], l[2], true
}

func anaImport(kid, id string, data M, src string) (done, bad A) {
	b, o := knowBook(mathPre+id), anaLoad(kid, id)
	done, bad = A{}, A{}
	seen := map[string]bool{}
	for i, rv := range asA(data["results"]) {
		r := asM(rv)
		name := short(r["id"], 120)
		fail := func(why string) { bad = append(bad, M{"i": i + 1, "id": name, "q": short(r["q"], 20), "why": why}) }
		att, qid, ok := anaID(id, name)
		e := asM(o[qid])
		switch {
		case r == nil:
			fail("not an object")
			continue
		case !ok || e == nil || !jsEq(e["a"], att):
			fail("this id is not a question of the export of this child")
			continue
		case seen[qid]:
			fail("this question is in the file twice")
			continue
		case r["q"] != nil && strings.TrimSpace(jsStr(r["q"])) != qid:
			fail("q and id are different questions")
			continue
		}
		n, why := anaEntry(b, r, src)
		if why != "" {
			fail(why)
			continue
		}
		seen[qid] = true
		if l := anaLast(e); l != nil && !truthy(e["queued"]) { // the same file again changes nothing
			x, y := M{}, M{}
			for k, v := range l {
				x[k] = v
			}
			for k, v := range n {
				y[k] = v
			}
			delete(x, "at")
			delete(y, "at")
			if bytes.Equal(toJSON(x), toJSON(y)) {
				done = append(done, qid)
				continue
			}
		}
		e["hist"] = append(asA(e["hist"]), n)
		delete(e, "queued")
		delete(e, "undone")
		done = append(done, qid)
	}
	if len(done) > 0 {
		anaSave(kid, id, o)
	}
	return
}

func hasWork(kid, id, att, qid string) bool {
	ph, ink := workList(kid, id), inkKeys(kid, id)
	has := func(k string) bool { return len(ph[k]) > 0 || ink[k] != nil }
	if has(att+"-"+qid) || has(att+"-"+qid+".first") {
		return true
	}
	for _, s := range retrySets(kid) {
		for i, p := range s.Parts {
			if p.Book == mathPre+id && p.Ex == qid && has(fmt.Sprintf("r.%s.%d", s.ID, i)) {
				return true
			}
		}
	}
	return false
}

func anaAPI(c *Ctx, kid, id string) {
	b := knowBook(mathPre + id)
	if b == nil {
		errMsg(c, 404, "no knowledge points for this book")
		return
	}
	sub := strings.TrimPrefix(c.path, "/api/math/analysis")
	if !c.parent { // only what a parent has opened
		if c.method != "GET" || sub != "" {
			errMsg(c, 403, "parent only")
			return
		}
		o := M{}
		for q, v := range anaLoad(kid, id) {
			e := asM(v)
			if l := anaLast(e); l != nil && truthy(e["share"]) && !truthy(e["undone"]) { // taken back: not a word of it
				o[q] = M{"last": l}
			} else if l = anaEff(e, jsStrOr(e["a"], "")); l != nil && (jsEq(l["src"], "parent") || l["sid"] != nil) { // a parent has confirmed the cause: only what kind of mistake, not a word of the analysis
				o[q] = M{"last": M{"type": l["type"], "point": l["point"]}}
			}
		}
		send(c, 200, M{"q": o}, nil)
		return
	}
	o := anaLoad(kid, id)
	reply := func(x M) {
		_, _, on := onlineReady()
		x["q"], x["online"] = anaLoad(kid, id), on
		send(c, 200, x, nil)
	}
	if c.method == "GET" && sub == "" {
		w := M{}
		for _, s := range retrySets(kid) { // where the working of a practice is
			for i, p := range s.Parts {
				if p.Book == mathPre+id {
					w[p.Ex] = append(asA(w[p.Ex]), M{"key": fmt.Sprintf("r.%s.%d", s.ID, i), "at": s.CreatedAt, "rounds": p.Rec.Rounds, "closed": p.Rec.State == "closed"})
				}
			}
		}
		tg := M{}
		want := o
		if c.q.Get("tags") == "all" { // for an export: also questions that no AI has seen yet
			want = M{}
			for qid := range b.ex {
				want[qid] = true
			}
		}
		for qid := range want {
			if k := b.ex[qid]; k != nil {
				main, more := A{}, A{}
				for _, t := range k.tags {
					if k.more[t] {
						more = append(more, t)
					} else {
						main = append(main, t)
					}
				}
				tg[qid] = M{"main": main, "more": more}
			}
		}
		reply(M{"practice": w, "tags": tg})
		return
	}
	if c.method == "POST" && sub == "" {
		x := c.body()
		qid := jsStrOr(x["qid"], "")
		e := asM(o[qid])
		if x["on"] == false {
			if e != nil {
				delete(e, "queued")
				if len(asA(e["hist"])) == 0 {
					delete(o, qid)
				}
				anaSave(kid, id, o)
			}
			reply(M{})
			return
		}
		rows, _, _ := mathRows(kid, id, kFilter{})
		for i := range rows {
			if rows[i].ex != qid || !rows[i].slots[0].wrong {
				continue
			}
			if !hasWork(kid, id, rows[i].att, qid) {
				errMsg(c, 400, "There is no working for this question yet. Add a photo of the draft first.")
				return
			}
			if e == nil || !jsEq(e["a"], rows[i].att) {
				h := asA(e["hist"])
				e = M{"a": rows[i].att, "hist": A{}}
				if len(h) > 0 {
					e["old"] = h // of an attempt that does not count any more
				}
				o[qid] = e
			}
			if !truthy(e["queued"]) {
				e["queued"] = isoNow()
				anaSave(kid, id, o)
			}
			reply(M{})
			return
		}
		errMsg(c, 400, "Only questions that were wrong at the first marking can be analysed.")
		return
	}
	if c.method == "PATCH" && sub == "" {
		x := c.body()
		e := asM(o[jsStrOr(x["qid"], "")])
		l := anaLast(e)
		if l == nil {
			errMsg(c, 404, "no analysis")
			return
		}
		if v, ok := x["undone"].(bool); ok {
			delete(e, "undone")
			if v {
				e["undone"] = true
			}
		}
		if v, ok := x["share"].(bool); ok {
			e["share"] = v
		}
		typ, pt := jsStrOr(x["type"], ""), ""
		if v := x["point"]; v != nil {
			if pt = pointOf(b, v); pt == "" {
				errMsg(c, 400, "bad point")
				return
			}
			typ = "knowledge"
		}
		if typ != "" { // the parent's own verdict: a new entry, the old one stays in the history
			if (typ != "knowledge" && typ != "slip" && typ != "misread") || (typ == "knowledge" && pt == "") {
				errMsg(c, 400, "bad type")
				return
			}
			n := M{}
			for k, v := range l {
				n[k] = v
			}
			delete(n, "point")
			n["at"], n["src"], n["type"], n["conf"] = isoNow(), "parent", typ, "high"
			if pt != "" {
				n["point"] = pt
			}
			e["hist"] = append(asA(e["hist"]), n)
			delete(e, "undone")
		}
		anaSave(kid, id, o)
		reply(M{})
		return
	}
	if c.method == "POST" && sub == "/import" {
		d := asM(c.body())
		if !jsEq(d["format"], "math-analysis/1") || len(asA(d["results"])) == 0 {
			errMsg(c, 400, `This is not a result file: it needs "format":"math-analysis/1" and a list "results".`)
			return
		}
		done, bad := anaImport(kid, id, d, "import")
		reply(M{"done": done, "bad": bad})
		return
	}
	if c.method == "POST" && sub == "/online" {
		onlineAPI(c, kid, id)
		return
	}
	errMsg(c, 404, "not found")
}

/* ---------- reserved: analysis by the Gemini API. Off unless private/secrets/analysis.json says {"gemini":{"on":true,"model":"..."}}
   AND private/secrets/gemini.key exists AND private/math/analysis-prompt.md is there. The key is only read here; private/ is never served. ---------- */

func secret(n string) string { return filepath.Join(PRIV, "secrets", n) }

func onlineReady() (model, key string, ok bool) {
	g := asM(asM(readAny(secret("analysis.json")))["gemini"])
	if g["on"] != true {
		return "", "", false
	}
	b, err := os.ReadFile(secret("gemini.key"))
	_, err2 := os.Stat(filepath.Join(PRIV, "math", "analysis-prompt.md"))
	model, key = jsStrOr(g["model"], ""), strings.TrimSpace(string(b))
	return model, key, err == nil && err2 == nil && key != "" && regexp.MustCompile(`^[a-z0-9.-]{3,60}$`).MatchString(model)
}

// onlineAPI: {"id", "question": one entry of questions.json, "images": ["data:image/png;base64,..."]}. The call runs without the global lock.
func onlineAPI(c *Ctx, kid, id string) {
	model, key, ok := onlineReady()
	if !ok {
		errMsg(c, 403, "Online analysis is switched off.")
		return
	}
	x := c.bigBody(20e6)
	att, qid, good := anaID(id, jsStrOr(x["id"], ""))
	if e := asM(anaLoad(kid, id)[qid]); !good || !truthy(e["queued"]) || !jsEq(e["a"], att) {
		errMsg(c, 400, "Queue the question first.")
		return
	}
	prompt, err := os.ReadFile(filepath.Join(PRIV, "math", "analysis-prompt.md"))
	if err != nil {
		panic(err)
	}
	parts := A{M{"text": string(prompt) + "\n\nquestions.json:\n" + string(toJSON(M{"format": "math-questions/1", "questions": A{x["question"]}}))}}
	for _, v := range strList(x["images"]) {
		head, data, ok := strings.Cut(v, ";base64,")
		if t := strings.TrimPrefix(head, "data:"); ok && (t == "image/png" || t == "image/jpeg") && len(parts) < 12 {
			parts = append(parts, M{"inline_data": M{"mime_type": t, "data": data}})
		}
	}
	body := toJSON(M{"contents": A{M{"role": "user", "parts": parts}}, "generationConfig": M{"responseMimeType": "application/json"}})
	c.after = func() {
		res, use, err := geminiCall(model, key, body)
		mu.Lock()
		defer mu.Unlock()
		defer func() {
			if e := recover(); e != nil && !c.w.wrote {
				errMsg(c, 500, "The result could not be saved.")
			}
		}()
		if err != nil {
			errMsg(c, 502, err.Error())
			return
		}
		done, bad := anaImport(kid, id, res, "gemini")
		send(c, 200, M{"done": done, "bad": bad, "usage": use, "q": anaLoad(kid, id), "online": true}, nil)
	}
}

func geminiCall(model, key string, body []byte) (res, use M, err error) {
	q, err := http.NewRequest("POST", env("GEMINI_URL", "https://generativelanguage.googleapis.com")+"/v1beta/models/"+model+":generateContent", bytes.NewReader(body))
	if err != nil {
		return nil, nil, fmt.Errorf("GEMINI_URL is not an address.")
	}
	q.Header.Set("Content-Type", "application/json")
	q.Header.Set("x-goog-api-key", key)
	r, err := (&http.Client{Timeout: 3 * time.Minute}).Do(q)
	if err != nil {
		return nil, nil, fmt.Errorf("The analysis service cannot be reached.") // never the error itself: it could name the request
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 4e6))
	if r.StatusCode != 200 {
		return nil, nil, fmt.Errorf("The analysis service answered %d.", r.StatusCode)
	}
	var v struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Usage M `json:"usageMetadata"`
	}
	bad := fmt.Errorf("The analysis service sent no usable result.")
	if json.Unmarshal(b, &v) != nil || len(v.Candidates) == 0 {
		return nil, nil, bad
	}
	t := ""
	for _, p := range v.Candidates[0].Content.Parts {
		t += p.Text
	}
	i, j := strings.Index(t, "{"), strings.LastIndex(t, "}")
	if i < 0 || j < i {
		return nil, nil, bad
	}
	d, err := decodeAny([]byte(t[i : j+1]))
	if err != nil || len(asA(asM(d)["results"])) == 0 {
		return nil, nil, bad
	}
	return asM(d), v.Usage, nil
}
