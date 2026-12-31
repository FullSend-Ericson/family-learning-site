// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Automatic marking by a program on a Mac (not part of this repository).
   The program holds a pass, not a PIN: it can only fetch the questions a parent has ticked and hand in suggestions. Nothing counts before a parent confirms it.
   Parent: GET /api/agent/status, POST /api/agent/pass (makes a new pass, shown once), DELETE /api/agent/pass, POST /api/math/ai/queue {ids, on}
   Program ("Authorization: Bearer <pass>"): GET /api/agent/jobs, GET /api/agent/photo?kid&book&file, POST /api/agent/result {kid, book, format, results}, POST /api/agent/explain (explain.go)
   A run (click, telling the Mac, progress, reasons, clock) and POST /api/agent/state: agentrun.go
   data/agent.json: {hash, made, seen, last, run, schedule, gemini, geminiSet, ping}; only the hash of the pass is stored. No name of a child is sent. */

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func agentFile() string { return filepath.Join(DATA, "agent.json") }
func passHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// agentAPI answers the program; it is called before the sign-in check and checks the pass itself.
func agentAPI(c *Ctx) {
	cfg := readStrict(agentFile())
	have := jsStrOr(cfg["hash"], "")
	got, ok := strings.CutPrefix(c.r.Header.Get("Authorization"), "Bearer ")
	if !ok || have == "" || got == "" || subtle.ConstantTimeCompare([]byte(passHash(got)), []byte(have)) != 1 {
		errMsg(c, 401, "this pass is not valid")
		return
	}
	switch {
	case c.path == "/api/agent/jobs" && c.method == "GET":
		jobs, lessons, essays, opens := agentJobs(), lessonJobs(), essayJobs(), openJobs()
		cfg["seen"] = isoNow()
		runSeen(cfg, jobs, lessons, essays, opens)
		writeJ(agentFile(), cfg)
		send(c, 200, M{"jobs": jobs, "lessons": lessons, "essays": essays, "opens": opens, "explain": expJobs(), "format": "math-results/2", "gemini": geminiSet(cfg)}, nil)
	case c.path == "/api/agent/photo" && c.method == "GET":
		kid, f := c.q.Get("kid"), c.q.Get("file")
		x := reWorkFile.FindStringSubmatch(f)
		if findKid(kid) == nil || x == nil || !agentMay(kid, x[1], x[2]) {
			errMsg(c, 404, "not found")
			return
		}
		c.stream(filepath.Join(workDir(kid), f), map[string]string{"Content-Type": "image/jpeg", "Cache-Control": "no-store"}, false)
	case c.path == "/api/agent/state" && c.method == "POST":
		runState(c, cfg)
	case c.path == "/api/agent/lesson" && c.method == "POST":
		lessonResult(c, cfg)
	case c.path == "/api/agent/essay" && c.method == "POST":
		essayResult(c, cfg)
	case c.path == "/api/agent/open" && c.method == "POST":
		openResult(c, cfg)
	case c.path == "/api/agent/page" && c.method == "GET":
		essayPage(c)
	case c.path == "/api/agent/explain" && c.method == "POST":
		expResult(c)
	case c.path == "/api/agent/result" && c.method == "POST":
		d := c.body()
		kid, id := jsStrOr(d["kid"], ""), jsStrOr(d["book"], "")
		if findKid(kid) == nil || !reBookRef.MatchString(id) || knowBook(mathPre+id) == nil || !jsEq(d["format"], "math-results/2") {
			errMsg(c, 400, "bad result")
			return
		}
		s, l, bad := sugLoad(kid, id), A{}, A{}
		for _, v := range asA(d["results"]) { // only what is queued now
			_, q, ok := anaID(id, jsStrOr(asM(v)["id"], ""))
			if why := jsStrOr(asM(v)["fail"], ""); why != "" { // the program says itself why there is no result
				bad = append(bad, M{"id": short(asM(v)["id"], 120), "why": short(why, 200)})
			} else if ok && truthy(asM(s[q])["auto"]) {
				l = append(l, v)
			} else {
				bad = append(bad, M{"id": short(asM(v)["id"], 120), "why": "not queued"})
			}
		}
		src := "claude-code"
		if d["ai"] == "gemini" {
			src = "gemini"
		}
		done, b2 := sugImport(knowBook(mathPre+id), kid, id, s, M{"format": "math-results/2", "results": l}, src)
		bad = append(bad, b2...)
		for _, q := range done {
			e := asM(s[jsStr(q)])
			delete(e, "auto")
			delete(e, "fail")
			delete(e, "ai")
		}
		for _, v := range bad {
			if att, q, ok := anaID(id, jsStrOr(asM(v)["id"], "")); ok && truthy(asM(s[q])["auto"]) && jsEq(asM(s[q])["a"], att) {
				e := asM(s[q])
				n := jsNumOr0(e["tries"]) + 1
				e["tries"], e["fail"] = n, asM(v)["why"]
				if n >= 3 { // no endless work
					delete(e, "auto")
				}
			}
		}
		writeJ(sugFile(kid, id), s)
		if run := asM(cfg["run"]); run != nil {
			runSign(run)
		}
		cfg["last"] = M{"at": isoNow(), "n": len(done), "bad": len(bad)}
		writeJ(agentFile(), cfg)
		send(c, 200, M{"done": done, "bad": bad}, nil)
	default:
		errMsg(c, 404, "not found")
	}
}

// agentMay: is the question of this working queued?
func agentMay(kid, id, key string) bool {
	for q, v := range sugLoad(kid, id) {
		if e := asM(v); truthy(e["auto"]) {
			base := jsStr(e["a"]) + "-" + q
			if key == base || key == base+".first" {
				return true
			}
		}
	}
	for q, v := range lessonLoad(kid, id) { // an explanation of this answer is ordered
		if e := asM(v); truthy(e["auto"]) && key == jsStr(e["a"])+"-"+q {
			return true
		}
	}
	return false
}

func agentJobs() A {
	o := A{}
	for _, k := range users.Kids {
		o = append(o, kidJobs(k)...)
	}
	return o
}

// kidJobs: a damaged file of one child is logged and that child left out; the work of the other goes on.
func kidJobs(k *Kid) (o A) {
	defer func() {
		if e := recover(); e != nil {
			d, ok := e.(damaged)
			if !ok {
				panic(e)
			}
			log.Println("marking jobs, child left out:", d)
			o = nil
		}
	}()
	for _, bk := range mathKnowBooks() {
		id := strings.TrimPrefix(bk, mathPre)
		s, l, stale := sugLoad(k.ID, id), A{}, false
		if len(s) == 0 {
			continue
		}
		st := load(k.ID, id)
		for q, v := range s {
			e := asM(v)
			if !truthy(e["auto"]) {
				continue
			}
			a, task := markableAt(id, q, st, e["a"])
			if a == nil || task == "" || !sugFor(e, a, q) { // taken back or marked right since: nothing to wait for
				delete(e, "auto")
				stale = true
				continue
			}
			work, ans := workOf(k.ID, id, a, q, markCheck(a, q), task)
			l = append(l, M{"model": e["model"], "effort": e["effort"], "id": id + ":" + jsStr(a["id"]) + ":" + q, "q": q, "task": task, "ai": jsStrOr(e["ai"], "claude"), "tries": jsNumOr0(e["tries"]), "answers": ans, "work": work})
		}
		if stale {
			writeJ(sugFile(k.ID, id), s)
		}
		if len(l) > 0 {
			since := func(i int) string { q := jsStr(asM(l[i])["q"]); return jsStr(asM(s[q])["auto"]) + " " + q }
			sort.Slice(l, func(i, j int) bool { return since(i) < since(j) }) // first come, first marked
			o = append(o, M{"kid": k.ID, "book": id, "ver": bookVer(id), "items": l})
		}
	}
	return o
}

// workOf: the handwriting, photos and typed answers of a question. n > 0: a correction, marked like an answer of its own: only what was handed in that time.
func workOf(kid, id string, a M, q string, n int, task string) (work, ans A) {
	key, two := jsStr(a["id"])+"-"+q, triesOf(a, q) > 1
	work, ans = A{}, A{}
	ink := func(k2, when string) bool {
		d := readDoc(filepath.Join(kidRoot(kid), "ink", id+"~"+k2+".json"))
		if d == nil || (len(asA(d["strokes"])) == 0 && jsTrim(jsStrOr(d["text"], "")) == "") {
			return false
		}
		work = append(work, M{"kind": "handwriting", "when": when, "strokes": d["strokes"], "text": d["text"]})
		return true
	}
	if n > 0 {
		ink(key, "first marking")
	} else if !ink(key+".first", "first marking") {
		if two && task == "analyse" {
			ink(key, "maybe after correction")
		} else {
			ink(key, "first marking")
		}
	} else if two {
		ink(key, "maybe after correction")
	}
	for _, p := range workList(kid, id)[key] {
		work = append(work, M{"kind": "photo", "when": "maybe after correction", "file": asM(p)["f"]})
	}
	for i := n; i < triesOf(a, q) && (i < 2 || i == n); i++ {
		t, x := tryOf(a, q, i)
		ans = append(ans, M{"ans": x, "res": t["res"]})
	}
	return
}

// agentAdmin: the parent's side.
func agentAdmin(c *Ctx) {
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	cfg := readStrict(agentFile())
	switch {
	case c.path == "/api/agent/pass" && c.method == "POST":
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			panic(err)
		}
		t := hex.EncodeToString(b)
		writeJ(agentFile(), M{"hash": passHash(t), "made": isoNow(), "schedule": agentSchedule(cfg), "geminiSet": cfg["geminiSet"]}) // the clock and the limit stay as they were
		os.Chmod(agentFile(), 0600)
		send(c, 200, M{"pass": t}, nil)
	case c.path == "/api/agent/pass" && c.method == "DELETE":
		sch := agentSchedule(cfg)
		sch["on"] = false // "stop" stops the clock too; the questions stay in the queue
		writeJ(agentFile(), M{"schedule": sch, "geminiSet": cfg["geminiSet"]})
		send(c, 200, M{"on": false}, nil)
	case c.path == "/api/agent/status" && c.method == "GET":
		o := M{"on": jsStrOr(cfg["hash"], "") != "", "made": cfg["made"], "seen": cfg["seen"], "last": cfg["last"], "models": agentModels, "gemini": cfg["gemini"] == true, "geminiSet": geminiSet(cfg), "schedule": agentSchedule(cfg), "ping": pingView(cfg)}
		if c.q.Get("agree") != "" {
			o["agree"] = agentAgree()
		}
		send(c, 200, o, nil)
	case c.path == "/api/agent/ping" && c.method == "POST":
		pingRun(c, cfg)
	case c.path == "/api/agent/run":
		runAPI(c, cfg)
	case c.path == "/api/agent/schedule" && c.method == "PUT":
		schedulePut(c, cfg)
	case c.path == "/api/agent/gemini" && c.method == "PUT":
		geminiPut(c, cfg)
	default:
		errMsg(c, 404, "not found")
	}
}
