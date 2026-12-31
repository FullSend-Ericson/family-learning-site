// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* mathaccess: which maths books a child may open. A book with "assign": true in book.json is closed until a parent opens it; the others are open.
   Kid.Math holds only what a parent has chosen: {"math-alg": true, "math-alg+extra": true, "math-geo": false}. "+extra" is the group of extra questions of a book.
   mathaccess : quels livres de maths un enfant peut ouvrir ; c'est le serveur qui bloque.
   mathaccess：每个孩子能打开哪些数学书；由服务器拦住，直接输网址也打不开。 */

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const extraMark = "+extra"

// extraSet: a set with questions that are not part of the book and do not count for the chapter
func extraSet(s M) bool { return truthy(s["extra"]) }

func hasExtra(meta M) bool {
	for _, s := range allSets(meta, M{}) {
		if extraSet(s) {
			return true
		}
	}
	return false
}

func mathMay(k *Kid, id string) bool {
	meta := bookMeta(id)
	if k == nil || meta == nil {
		return false
	}
	if v, ok := k.Math[id]; ok {
		return v
	}
	return !truthy(meta["assign"])
}

func extraMay(k *Kid, id string) bool { return k != nil && k.Math[id+extraMark] && mathMay(k, id) }

// mathRights: every maths book and extra group with yes or no, for the settings page.
func mathRights(k *Kid) M {
	o := M{}
	for _, id := range mathBookIDs() {
		o[id] = mathMay(k, id)
		if hasExtra(bookMeta(id)) {
			o[id+extraMark] = k.Math[id+extraMark]
		}
	}
	return o
}

// mathRightsSet takes the choices of a parent; false = something in it is not a maths book.
func mathRightsSet(k *Kid, v any) bool {
	in, known := asM(v), mathRights(k)
	if in == nil {
		return false
	}
	for id, y := range in {
		if _, ok := y.(bool); !ok || known[id] == nil {
			return false
		}
	}
	m := map[string]bool{}
	for id, y := range k.Math {
		m[id] = y
	}
	for id, y := range in {
		m[id] = y.(bool)
	}
	k.Math = m
	return true
}

// kidMeta: book.json as this child may use it: without the extra group as long as it is closed.
func kidMeta(k *Kid, id string, meta M) M {
	if extraMay(k, id) || !hasExtra(meta) {
		return meta
	}
	o, chs := M{}, A{}
	for x, v := range meta {
		o[x] = v
	}
	for _, cv := range asA(meta["chapters"]) {
		ch, sets := M{}, A{}
		for x, v := range asM(cv) {
			ch[x] = v
		}
		for _, sv := range asA(ch["sets"]) {
			if !extraSet(asM(sv)) {
				sets = append(sets, sv)
			}
		}
		ch["sets"] = sets
		chs = append(chs, ch)
	}
	o["chapters"] = chs
	return o
}

// extraClosed: is this one of the extra questions, and are they closed for this child?
func extraClosed(kid, id, qid string) bool {
	if extraMay(findKid(kid), id) {
		return false
	}
	for _, s := range allSets(bookMeta(id), M{}) {
		if extraSet(s) && contains(strList(s["qids"]), qid) {
			return true
		}
	}
	return false
}

// inSet: does the question belong to the set of this attempt? No when the set is gone or closed: the child does not see it any more.
func inSet(st, meta, a M, qid string) bool {
	for _, s := range allSets(meta, st) {
		if jsEq(s["id"], a["set"]) {
			return contains(strList(s["qids"]), qid)
		}
	}
	return false
}

// kidMathBooks: the books with points this child may open; the parent sees all of them.
func kidMathBooks(kid string, parent bool) []string {
	l := mathKnowBooks()
	if parent {
		return l
	}
	o, k := []string{}, findKid(kid)
	for _, b := range l {
		if mathMay(k, strings.TrimPrefix(b, mathPre)) {
			o = append(o, b)
		}
	}
	return o
}

// mathBookNames: the folders of the maths books; the books that a parent has to open come after the others, so the first book stays the first.
func mathBookNames() []string {
	ents, _ := os.ReadDir(filepath.Join(PUB, "mathbooks"))
	all, later := []string{}, []string{}
	for _, e := range ents {
		if truthy(bookMeta(e.Name())["assign"]) {
			later = append(later, e.Name())
		} else {
			all = append(all, e.Name())
		}
	}
	return append(all, later...)
}

// folderName: the folder that an address means. Some disks take MyBook and mybook for the same, others do not: the rights belong to the real name.
func folderName(dir, name string) string {
	l, _ := os.ReadDir(dir)
	same := name
	for _, e := range l {
		if e.Name() == name {
			return name
		}
		if strings.EqualFold(e.Name(), name) {
			same = e.Name()
		}
	}
	return same
}

// staticBook: may this file of a French or English book be sent? Only to somebody who is signed in, to a child only when it may see the book.
func staticBook(r *http.Request, rel string) bool {
	l := strings.Split(filepath.ToSlash(rel), "/")
	if len(l) < 3 || !strings.EqualFold(l[0], "books") {
		return true
	}
	mu.Lock()
	defer mu.Unlock()
	me, _ := who(r)
	return me != nil && (me.Role == "parent" || kidHasBook(me.ID, folderName(filepath.Join(PUB, "books"), l[1])))
}

// staticMath: may this file of a maths book be sent? rel is the cleaned place below public/. The caller holds no lock.
func staticMath(r *http.Request, rel string) bool {
	l := strings.Split(filepath.ToSlash(rel), "/")
	if len(l) < 3 || !strings.EqualFold(l[0], "mathbooks") {
		return true
	}
	mu.Lock()
	defer mu.Unlock()
	id := folderName(filepath.Join(PUB, "mathbooks"), l[1])
	meta := bookMeta(id)
	if meta == nil {
		return true // no book: nothing to protect, the file is looked for as always
	}
	me, _ := who(r)
	if me != nil && me.Role == "parent" {
		return true
	}
	var k *Kid
	if me != nil {
		k = findKid(me.ID)
	}
	isExtra := false
	relSub := strings.Join(l[2:], "/")
	for _, cv := range asA(meta["chapters"]) {
		if x := jsStrOr(asM(cv)["xfile"], ""); x != "" && strings.EqualFold(x, relSub) {
			isExtra = true
			break
		}
	}
	if k == nil { // nobody signed in: never serve extra questions; open books keep points/cover readable (release verify), and block content if any child has the book closed
		if isExtra || truthy(meta["assign"]) {
			return false
		}
		if strings.EqualFold(relSub, "points.json") || strings.EqualFold(relSub, "cover.jpg") {
			return true
		}
		for _, kid := range users.Kids {
			if v, ok := kid.Math[id]; ok && !v {
				return false
			}
		}
		return true
	}
	if !mathMay(k, id) {
		return false
	}
	if isExtra {
		return extraMay(k, id)
	}
	return true
}
