// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Detailed explanations of single questions, written on request by the program on the Mac (pipeline/mark_agent.py) by the rules of the parent.
   One text per question, shared by all children: nothing of a child is sent. A child sees it only after a parent shares it, and only where the official solution is open too.
   Parent:  POST /api/math/explain {qid, on: true|false}  asks for it (again) or takes the wish back;  {qid, share: true|false}  for the child in ?kid=
   Program: GET /api/agent/jobs has explain: [{book, q}];  POST /api/agent/explain {book, q, text} or {book, q, fail}
   data/math/_explain/<book>.json: {qid: {text, at, auto, tries, fail, share: {kid: time}}} */

import (
	"log"
	"path/filepath"
	"strings"
)

func expFile(id string) string { return filepath.Join(DATA, "math", "_explain", id+".json") }

func expLoad(id string) M { return readStrict(expFile(id)) }

// expText: the text that counts: one written on request, else the one delivered with the book (private/math/<book>/explain.json {qid: {text, at}}).
func expText(id, qid string, e M) (text, at any) {
	if e["text"] != nil {
		return e["text"], e["at"]
	}
	b := asM(asM(jsonCached(filepath.Join(privDir(id), "explain.json")))[qid])
	return b["text"], b["at"]
}

// expFor: what the parent (all) or the child (the text, when shared) may see.
func expFor(id, qid, kid string, parent bool) any {
	e := asM(expLoad(id)[qid])
	text, at := expText(id, qid, e)
	if e == nil && text == nil {
		return nil
	}
	shared := asM(e["share"])[kid] != nil
	if !parent {
		if !shared || text == nil {
			return nil
		}
		return M{"text": text}
	}
	return M{"text": text, "at": at, "auto": truthy(e["auto"]), "fail": e["fail"], "share": shared}
}

func explainAPI(c *Ctx, kid, id string) {
	x, s := c.body(), expLoad(id)
	qid := jsStrOr(x["qid"], "")
	if !truthy(asM(asM(jsonCached(solFile(id, qid)))["exercises"])[qid]) {
		errMsg(c, 404, "no such question")
		return
	}
	e := asM(s[qid])
	if e == nil {
		e = M{}
	}
	base, _ := expText(id, qid, e)
	if on, ok := x["on"].(bool); ok {
		if on {
			hash := jsStrOr(readM(agentFile())["hash"], "")
			if hash == "" {
				errMsg(c, 400, "The Mac is not connected.")
				return
			}
			defer wakeGo(func() { callMac(hash) }) // it does not ask by itself any more; when it is away, the wish waits for the next call
			e["auto"] = isoNow()
			delete(e, "tries")
			delete(e, "fail")
		} else {
			delete(e, "auto")
		}
	} else if on, ok := x["share"].(bool); ok && base != nil {
		sh := asM(e["share"])
		if sh == nil {
			sh = M{}
			e["share"] = sh
		}
		if on {
			sh[kid] = isoNow()
		} else {
			delete(sh, kid)
		}
	} else {
		errMsg(c, 400, "nothing to do")
		return
	}
	s[qid] = e
	writeJ(expFile(id), s)
	send(c, 200, expFor(id, qid, kid, true), nil)
}

func expJobs() A {
	o := A{}
	for _, bk := range mathKnowBooks() {
		id := strings.TrimPrefix(bk, mathPre)
		var s M
		func() {
			defer func() {
				if e := recover(); e != nil {
					if _, ok := e.(damaged); !ok {
						panic(e)
					}
					log.Println("explain jobs, book left out:", e)
					s = nil
				}
			}()
			s = expLoad(id)
		}()
		for q, v := range s {
			if truthy(asM(v)["auto"]) {
				o = append(o, M{"book": id, "q": q})
			}
		}
	}
	return o
}

// expResult takes a text, or the reason why there is none; after three failures the wish ends.
func expResult(c *Ctx) {
	d := c.body()
	id, q := jsStrOr(d["book"], ""), jsStrOr(d["q"], "")
	if !reBookRef.MatchString(id) || knowBook(mathPre+id) == nil {
		errMsg(c, 400, "bad book")
		return
	}
	s := expLoad(id)
	e := asM(s[q])
	if e == nil || !truthy(e["auto"]) {
		errMsg(c, 409, "not queued")
		return
	}
	if t := short(d["text"], 40000); t != "" {
		e["text"], e["at"] = t, isoNow()
		delete(e, "auto")
		delete(e, "tries")
		delete(e, "fail")
		delete(e, "share") // a new text: the parent looks at it first
	} else {
		n := jsNumOr0(e["tries"]) + 1
		e["tries"], e["fail"] = n, short(d["fail"], 300)
		if n >= 3 {
			delete(e, "auto")
		}
	}
	writeJ(expFile(id), s)
	send(c, 200, M{"ok": true}, nil)
}
