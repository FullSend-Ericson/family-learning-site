// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* The question in the original book, and "something is wrong here" (docs/book-finish.md, steps 1 and 2).
   GET   /api/orig?book=                   which questions have a picture; for a child also what it has reported itself
   GET   /api/orig/img?book=&q=[&a=1][&n=] the picture; a=1: the official answer, for the parent only; n: which page, when there are several
   POST  /api/orig/report {book,q,text?}   one report of a question; the same person again: the sentence goes to the report that is still open
   GET   /api/orig/reports                 all of them, the newest first (parent)
   PATCH /api/orig/reports {id,state}      open, fixed, fine (parent)
   The pictures lie in private/orig/<book>/ (made by pipeline/bookkit/origin.py): nothing there can be reached by its address, everything goes through origMay.
   Each report is a file of its own, reports/<id>.json; the answers of the children are not touched. */

import (
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	reOrigQ   = regexp.MustCompile(`^[\w][\w.\-]{0,79}$`)
	reRepID   = regexp.MustCompile(`^r\d{13}-[0-9a-f]{8}$`)
	repStates = []string{"open", "fixed", "fine"}
)

const repMax, repOpen = 500, 300 // letters of a sentence; open reports of one child

func origItems(book string) M {
	return asM(asM(jsonCached(filepath.Join(PRIV, "orig", book, "index.json")))["items"])
}

// origBook: may this person open the book? The same rules as for the book itself.
func origBook(c *Ctx, book string) bool {
	if !validID(book) {
		return false
	}
	if bookMeta(book) != nil {
		return c.parent || mathMay(findKid(c.me.ID), book)
	}
	return exTests(book) != nil && (c.parent || kidHasBook(c.me.ID, book))
}

// origClosed: "" = the child may see this question; "extra" = it does not exist for this child; else the exercise that comes first.
func origClosed(c *Ctx, book string) func(q string) string {
	if c.parent {
		return func(string) string { return "" }
	}
	kid := c.me.ID
	if meta := bookMeta(book); meta != nil {
		x := map[string]bool{}
		if !extraMay(findKid(kid), book) {
			for _, s := range allSets(meta, M{}) {
				for _, q := range asA(s["qids"]) {
					if extraSet(s) {
						x[jsStrOr(q, "")] = true
					}
				}
			}
		}
		return func(q string) string {
			if x[q] {
				return "extra"
			}
			return ""
		}
	}
	tests := exTests(book)
	return func(q string) string {
		if t := exFind(tests, q); t != nil && t.Spec[q].After != "" && !exLoad(kid, book, t.Spec[q].After).everClosed() {
			return t.Spec[q].After
		}
		return ""
	}
}

func origRoutes(c *Ctx) bool {
	if c.path != "/api/orig" && !strings.HasPrefix(c.path, "/api/orig/") {
		return false
	}
	switch c.method + " " + c.path {
	case "GET /api/orig":
		origList(c)
	case "GET /api/orig/img":
		origImg(c)
	case "POST /api/orig/report":
		reportAdd(c)
	case "GET /api/orig/reports":
		if requireParent(c) {
			send(c, 200, M{"items": reports(func(M) bool { return true })}, nil)
		}
	case "PATCH /api/orig/reports":
		if requireParent(c) {
			reportState(c)
		}
	default:
		errMsg(c, 404, "not found")
	}
	return true
}

func origList(c *Ctx) {
	book := c.q.Get("book")
	if !origBook(c, book) {
		errMsg(c, 404, "no such book")
		return
	}
	qs, as, closed := M{}, M{}, origClosed(c, book)
	for id, v := range origItems(book) {
		x := asM(v)
		if q, ok := strings.CutSuffix(id, "+a"); ok {
			if c.parent {
				as[q] = max(1, len(asA(x["f"])))
			}
		} else if c.parent {
			qs[id] = M{"kid": truthy(x["kid"]), "p": x["p"]}
		} else if truthy(x["kid"]) && closed(id) != "extra" {
			qs[id] = 1
		}
	}
	o := M{"q": qs}
	if c.parent {
		o["a"] = as
	}
	mine := A{}
	for _, r := range reports(func(r M) bool { return r["who"] == c.me.ID && r["book"] == book && r["state"] == "open" }) {
		mine = append(mine, asM(r)["q"])
	}
	o["mine"] = mine
	send(c, 200, o, nil)
}

func origImg(c *Ctx) {
	book, q, ans := c.q.Get("book"), c.q.Get("q"), c.q.Get("a") != ""
	if ans && !requireParent(c) {
		return
	}
	if !reOrigQ.MatchString(q) || !origBook(c, book) {
		errMsg(c, 404, "not found")
		return
	}
	name := q
	if ans {
		name += "+a"
	}
	x := asM(origItems(book)[name])
	if x == nil || (!c.parent && !truthy(x["kid"])) {
		errMsg(c, 404, "no picture of this question")
		return
	}
	switch w := origClosed(c, book)(q); w {
	case "":
	case "extra":
		errMsg(c, 404, "not found")
		return
	default:
		errMsg(c, 403, "another exercise comes first")
		return
	}
	if f := asA(x["f"]); len(f) > 0 {
		n, _ := strconv.Atoi(c.q.Get("n"))
		if n < 0 || n >= len(f) {
			errMsg(c, 404, "not found")
			return
		}
		name = jsStrOr(f[n], "")
	}
	c.stream(filepath.Join(PRIV, "orig", book, name+".jpg"), map[string]string{"Content-Type": "image/jpeg", "Cache-Control": "private, no-cache"}, true)
}

/* ---------- reports ---------- */

func reportFile(id string) string { return filepath.Join(DATA, "reports", id+".json") }

// reports: those that fit, the newest first. A file that cannot be read is left out of the list and stays where it is.
func reports(fits func(M) bool) A {
	o := A{}
	for _, f := range listF(filepath.Join(DATA, "reports")) {
		id, ok := strings.CutSuffix(f, ".json")
		if !ok || !reRepID.MatchString(id) {
			continue
		}
		if r := asM(recAny(reportFile(id))); r != nil && fits(r) {
			o = append(o, r)
		}
	}
	sort.SliceStable(o, func(i, j int) bool { return jsStrOr(asM(o[i])["at"], "") > jsStrOr(asM(o[j])["at"], "") })
	return o
}

func reportAdd(c *Ctx) {
	b := c.body()
	book, q, text := jsStrOr(b["book"], ""), jsStrOr(b["q"], ""), strings.TrimSpace(jsStrOr(b["text"], ""))
	if !reOrigQ.MatchString(q) || utf8.RuneCountInString(text) > repMax {
		errMsg(c, 400, "bad report")
		return
	}
	if !origBook(c, book) || origClosed(c, book)(q) == "extra" {
		errMsg(c, 404, "no such question")
		return
	}
	open := reports(func(r M) bool { return r["who"] == c.me.ID && r["state"] == "open" })
	for _, v := range open {
		if r := asM(v); r["book"] == book && r["q"] == q {
			if text != "" {
				r["text"] = text
				writeJ(reportFile(jsStrOr(r["id"], "")), r)
			}
			send(c, 200, M{"ok": true, "id": r["id"]}, nil)
			return
		}
	}
	if !c.parent && len(open) >= repOpen {
		errMsg(c, 429, "too many reports")
		return
	}
	id := "r" + strconv.FormatInt(nowMs(), 10) + "-" + randHex(4)
	writeJ(reportFile(id), M{"schemaVersion": 1, "id": id, "at": isoNow(), "who": c.me.ID, "role": c.me.Role, "book": book, "q": q, "text": text, "state": "open"})
	send(c, 200, M{"ok": true, "id": id}, nil)
}

func reportState(c *Ctx) {
	b := c.body()
	id, st := jsStrOr(b["id"], ""), jsStrOr(b["state"], "")
	if !contains(repStates, st) {
		errMsg(c, 400, "bad state")
		return
	}
	if !reRepID.MatchString(id) || !hasF(reportFile(id)) {
		errMsg(c, 404, "no such report")
		return
	}
	r := asM(recAny(reportFile(id)))
	if r == nil {
		errMsg(c, 500, "this report cannot be read")
		return
	}
	r["state"], r["stateAt"] = st, isoNow()
	writeJ(reportFile(id), r)
	send(c, 200, M{"ok": true}, nil)
}
