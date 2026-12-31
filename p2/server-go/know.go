// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Knowledge points of the course exercises, see P3-knowledge-design.md.
   Numbers: only the first marking of the first run, only slots the server marks; the unit is one item (小题).
   Practice sets: data/kids/<kid>/ex/_retry/<id>.json. The records of the exercises are only read here, never written. */

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	knowMin  = 5  // items before a point takes part in the ranking
	retryMax = 15 // items in one practice set
)

var (
	reKnow  = regexp.MustCompile(`^/api/know/([a-z]\.[a-z0-9-]{1,30})$`)
	reRetry = regexp.MustCompile(`^/api/retry/(\d{8}-\d{6}-[0-9a-f]{6})(?:/(\d{1,2})(?:/(check|reveal))?)?$`)
	kBooks  = map[string]*kBook{}
	kRecs   = map[string]*kRec{}
)

/* ---------- what the exercises are (public/books/<book>/book.js) ---------- */

type kEx struct {
	x        M
	unit     string // id of the unit
	title    string
	text     any // the text the exercise belongs to
	tags     []string
	skills   []string
	order    int
	items    map[string]M
	itemTags map[string][]string
	gapTags  map[string][][]string
	video    map[string]any
	more     map[string]bool // maths: the secondary ones of tags
	fids     []string        // maths: the answer fields, in the order of the slots
	write    bool            // maths: a part is marked by a parent
	ai       bool            // maths: the section was chosen by AI, the book only gives the chapter
}
type kBook struct {
	mod, kmod   time.Time
	size, ksize int64
	ex          map[string]*kEx
	tags        map[string]M
	list        []string
	tests       map[string]*ExTest // maths only
	sig         string             // maths only
}
type kRec struct {
	mod  time.Time
	size int64
	r    *ExRec
}

func strs(v any) []string {
	o := []string{}
	for _, x := range asA(v) {
		o = append(o, jsStr(x))
	}
	return o
}

// knowBook reads book.js ("window.BOOK=[...];\nwindow.BOOK.tags={...};") together with the tags of the answer file.
func knowBook(book string) *kBook {
	if id, ok := mathOf(book); ok {
		return mathKnowBook(id)
	}
	f, kf := filepath.Join(PUB, "books", book, "book.js"), filepath.Join(PRIV, "keys", book+".json")
	tests := exTests(book)
	st, err := os.Stat(f)
	ks, err2 := os.Stat(kf)
	if tests == nil || err != nil || err2 != nil {
		return nil
	}
	if b := kBooks[book]; b != nil && b.mod.Equal(st.ModTime()) && b.size == st.Size() && b.kmod.Equal(ks.ModTime()) && b.ksize == ks.Size() {
		return b
	}
	raw, err := os.ReadFile(f)
	if err != nil {
		return nil
	}
	s := string(raw)
	read := func(head string) any {
		i := strings.Index(s, head)
		if i < 0 {
			return nil
		}
		var v any
		if json.NewDecoder(strings.NewReader(s[i+len(head):])).Decode(&v) != nil {
			return nil
		}
		return v
	}
	b := &kBook{mod: st.ModTime(), kmod: ks.ModTime(), size: st.Size(), ksize: ks.Size(), ex: map[string]*kEx{}, tags: map[string]M{}, list: []string{}}
	for k, v := range asM(read("window.BOOK.tags=")) {
		b.tags[k] = asM(v)
		b.list = append(b.list, k)
	}
	sort.Strings(b.list)
	n := 0
	for _, u := range asA(read("window.BOOK=")) {
		t := asM(u)
		for _, e := range asA(t["ex"]) {
			x := asM(e)
			id := jsStr(x["id"])
			ot := exFind(tests, id)
			if ot == nil {
				continue
			}
			n++
			k := &kEx{x: x, unit: jsStr(t["id"]), title: jsStrOr(t["title"], ""), tags: strs(x["tags"]), skills: strs(x["skills"]), order: n, items: map[string]M{}, itemTags: map[string][]string{}, gapTags: map[string][][]string{}, video: map[string]any{}}
			if v, ok := x["text"].(string); ok {
				k.text = asM(t["texts"])[v]
			}
			if l := ot.Locked[id]; l != nil { // its text is not in the public file
				if v, err := decodeAny(l); err == nil && asM(v) != nil {
					k.x = M{}
					for _, m := range []M{x, asM(v)} {
						for q, z := range m {
							k.x[q] = z
						}
					}
				}
			}
			for _, i := range asA(k.x["items"]) {
				k.items[jsStr(asM(i)["n"])] = asM(i)
			}
			var in struct {
				Items map[string]struct {
					Tags    []string   `json:"tags"`
					GapTags [][]string `json:"gapTags"`
					Video   any        `json:"video"`
				} `json:"items"`
			}
			json.Unmarshal(ot.Info[id], &in)
			for i, v := range in.Items {
				if len(v.Tags) > 0 {
					k.itemTags[i] = v.Tags
				}
				k.gapTags[i] = v.GapTags
				if v.Video != nil {
					k.video[i] = v.Video
				}
			}
			b.ex[id] = k
		}
	}
	kBooks[book] = b
	return b
}

// slotTags: the finest level that has tags counts (gap, item, exercise); the skills of the exercise are always added.
func (k *kEx) slotTags(item string, i int) []string {
	t := k.tags
	if v := k.itemTags[item]; v != nil {
		t = v
	}
	if g := k.gapTags[item]; i >= 0 && i < len(g) && len(g[i]) > 0 {
		t = g[i]
	}
	o := []string{}
	for _, x := range t {
		if !strings.HasPrefix(x, "s.") && !contains(o, x) {
			o = append(o, x)
		}
	}
	for _, x := range k.skills {
		o = append(o, "s."+x)
	}
	return o
}

// show: what a list needs to print one item with an answer
func (k *kEx) show(n string) M {
	o := M{"text": jsStrOr(k.items[n]["text"], "")}
	for _, f := range []string{"opts", "gapOpts", "img"} {
		if v := k.items[n][f]; v != nil {
			o[f] = v
		}
	}
	if v := k.x["bank"]; v != nil {
		o["bank"] = v
	}
	return o
}

/* ---------- the child's work ---------- */

type kSlot struct {
	n      int
	tags   []string
	wrong  bool
	answer string
}
type kRow struct {
	book, ex, n string
	k           *kEx
	at          string
	slots       []kSlot
	closed      bool            // the exercise was finished once: its answers are open to the child
	more        map[string]bool // maths: points that count with the weight of a secondary point
	conf        bool            // maths: the point comes from the analysis of the child's steps
	slip        string          // maths: "slip" or "misread": no point is to blame
	att         string          // maths: the attempt
	res         M               // maths: field -> right
	half        bool            // maths: a parent marked it as partly right: half a mistake
}

// miss: how much of a mistake a wrong row is.
func (r *kRow) miss() float64 {
	if r.half {
		return .5
	}
	return 1
}

type kSelf struct {
	tags []string
	m    float64
}

func kidBooks(kid string, parent bool) []string {
	o := []string{}
	for _, b := range books() {
		if b.Format == "ex1" && b.Uses == "" && (parent || kidHasBook(kid, b.ID)) {
			o = append(o, b.ID)
		}
	}
	return o
}

func knowLoad(f string) *ExRec {
	st, err := statF(f)
	if err != nil {
		return nil
	}
	if c := kRecs[f]; c != nil && c.mod.Equal(st.ModTime()) && c.size == st.Size() {
		return c.r
	}
	b, err := readF(f)
	r := &ExRec{}
	if err != nil || json.Unmarshal(b, r) != nil {
		return nil
	}
	kRecs[f] = &kRec{st.ModTime(), st.Size(), r}
	return r
}

// firstMarking: the first round of the first run that was marked.
func (r *ExRec) firstMarking() *ExRound {
	for i := range r.Runs {
		if len(r.Runs[i].Rounds) > 0 {
			return &r.Runs[i].Rounds[0]
		}
	}
	if len(r.Rounds) > 0 {
		return &r.Rounds[0]
	}
	return nil
}

// firstSelf: the child's own marks of the first finished run.
func (r *ExRec) firstSelf() (map[string]float64, string) {
	for _, x := range r.Runs {
		if x.Closed && len(x.Self) > 0 {
			return x.Self, x.At
		}
	}
	if r.State == "closed" {
		return r.Self, r.UpdatedAt
	}
	return nil, ""
}

type kFilter struct {
	book, unit, from, to string
	tz                   int // minutes to add to UTC
}

func (f kFilter) in(at string) bool {
	return (f.from == "" || at >= f.from) && (f.to == "" || at < f.to)
}

func knowRows(kid string, bs []string, f kFilter) ([]kRow, []kSelf, int) {
	rows, selfs, wait := []kRow{}, []kSelf{}, 0
	for _, book := range bs {
		if f.book != "" && f.book != book {
			continue
		}
		if id, ok := mathOf(book); ok {
			a, b, n := mathRows(kid, id, f)
			rows, selfs, wait = append(rows, a...), append(selfs, b...), wait+n
			continue
		}
		names := listF(exDir(kid, book))
		if len(names) == 0 {
			continue
		}
		b := knowBook(book)
		if b == nil {
			continue
		}
		tests := exTests(book)
		for _, n := range names {
			id, ok := strings.CutSuffix(n, ".json")
			k := b.ex[id]
			if !ok || k == nil || (f.unit != "" && f.unit != k.unit) {
				continue
			}
			r := knowLoad(filepath.Join(exDir(kid, book), n))
			if r == nil {
				continue
			}
			t := exFind(tests, id)
			if t == nil { // the exercise is not in the book any more
				continue
			}
			spec := t.Spec[id]
			if rd := r.firstMarking(); rd != nil && f.in(rd.At) {
				for _, it := range spec.Items {
					row := kRow{book: book, ex: id, n: it.N, k: k, at: rd.At, closed: r.everClosed()}
					for i, s := range it.Slots {
						if x, ok := rd.Res[strconv.Itoa(s)]; ok {
							row.slots = append(row.slots, kSlot{s, k.slotTags(it.N, i), x.M < x.Max, rd.Answers[strconv.Itoa(s)]})
						}
					}
					if len(row.slots) > 0 {
						rows = append(rows, row)
					}
				}
			}
			if m, at := r.firstSelf(); len(m) > 0 && f.in(at) {
				for key, v := range m {
					n := key
					if k.items[n] == nil {
						n = strings.TrimPrefix(key, "j")
					}
					selfs = append(selfs, kSelf{k.slotTags(n, -1), v})
				}
			}
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.at != b.at {
			return a.at > b.at
		}
		return a.book < b.book || (a.book == b.book && a.k.order < b.k.order)
	})
	return rows, selfs, wait
}

/* ---------- practice sets ---------- */

type RePick struct {
	N     string            `json:"n"`
	Slots []int             `json:"slots"`
	First map[string]string `json:"first"` // the answers of the first marking
}
type RePart struct {
	Book  string   `json:"book"`
	Ex    string   `json:"ex"`
	Items []RePick `json:"items"`
	Rec   *ExRec   `json:"rec"`
}
type ReSet struct {
	ID        string    `json:"id"`
	Tag       string    `json:"tag"`
	CreatedAt string    `json:"createdAt"`
	Parts     []*RePart `json:"parts"`
	Off       string    `json:"off,omitempty"` // phase 2: taken back by a parent, when; the answers stay
	Due       string    `json:"due,omitempty"` // a review of old mistakes: the day it was made for (again.go)
}

// A practice of chosen questions of several points has one of these instead of a point; the first letters say the subject as for points.
const mixFr, mixMa = "mix", "m.mix"

func isMix(tag string) bool { return tag == mixFr || tag == mixMa }

func retryDir(kid string) string { return filepath.Join(kidDir(kid), "ex", "_retry") }

func retryLoad(kid, id string) *ReSet {
	if id == "" || id == ".." || strings.ContainsAny(id, "/\\\x00") { // a name, never a way to another folder
		return nil
	}
	b, err := readF(filepath.Join(retryDir(kid), id+".json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		panic(damaged{"practice set " + id, err.Error()})
	}
	s := &ReSet{}
	if err := json.Unmarshal(b, s); err != nil {
		panic(damaged{"practice set " + id, err.Error()})
	}
	for _, p := range s.Parts {
		for _, m := range []*map[string]float64{&p.Rec.Self, &p.Rec.Ov} {
			if *m == nil {
				*m = map[string]float64{}
			}
		}
		if p.Rec.Draft == nil {
			p.Rec.Draft = map[string]string{}
		}
	}
	return s
}

func retrySave(kid string, s *ReSet) {
	writeJ(filepath.Join(retryDir(kid), s.ID+".json"), s)
}

// retrySets: oldest first.
func retrySets(kid string) []*ReSet {
	o := []*ReSet{}
	for _, n := range listF(retryDir(kid)) {
		if id, ok := strings.CutSuffix(n, ".json"); ok {
			if s := retryLoad(kid, id); s != nil {
				o = append(o, s)
			}
		}
	}
	return o
}

type reWork struct {
	k    *kEx
	t    *ExTest
	spec *ExSpec
	key  [][]string
	pick []RePick
}

// work: the exercise cut down to the picked slots; nil when the exercise is no longer there.
func (p *RePart) work() *reWork {
	b, tests := knowBook(p.Book), kTests(p.Book)
	if b == nil || b.ex[p.Ex] == nil {
		return nil
	}
	t := exFind(tests, p.Ex)
	if t == nil {
		return nil
	}
	full, spec := t.Key[p.Ex], t.Spec[p.Ex]
	w := &reWork{k: b.ex[p.Ex], t: t, key: make([][]string, len(full)), spec: &ExSpec{BlankOk: spec.BlankOk, mark: spec.mark, say: spec.say}}
	for _, it := range spec.Items {
		for _, q := range p.Items {
			if q.N != it.N {
				continue
			}
			got := RePick{N: q.N, First: q.First}
			for _, s := range q.Slots {
				for _, z := range it.Slots {
					if z == s && s >= 1 && s <= len(full) && full[s-1] != nil {
						w.key[s-1] = full[s-1]
						got.Slots = append(got.Slots, s)
					}
				}
			}
			if len(got.Slots) > 0 {
				w.pick = append(w.pick, got)
			}
		}
		it.Justify = false
		w.spec.Items = append(w.spec.Items, it) // all items: a slot keeps the points it has in the exercise
	}
	for i := range w.spec.Items {
		w.spec.Items[i].Mark = "auto" // nothing here is marked by the child
	}
	for _, g := range spec.Sets { // the gaps that are not practised are filled in with the first way of the book: then only this way fits
		for _, s := range g.Slots {
			if s >= 1 && s <= len(w.key) && w.key[s-1] == nil {
				g.Ways = g.Ways[:1]
				break
			}
		}
		w.spec.Sets = append(w.spec.Sets, g)
	}
	if len(w.pick) == 0 {
		return nil
	}
	return w
}

// content: the exercise as the page shows it. Slots that are not practised are filled in ("fixed").
// Exercises that make no sense in pieces (listening, matching, order) are shown whole.
func (w *reWork) content(ex string) M {
	o := M{}
	for k, v := range w.k.x {
		if k != "after" && k != "goto" && k != "whole" && k != "slots" {
			o[k] = v
		}
	}
	whole := truthy(o["audio"]) || contains([]string{"order", "match", "match-image"}, jsStrOr(o["type"], ""))
	fixed, items, full := M{}, A{}, w.t.Key[ex]
	for _, v := range asA(w.k.x["items"]) {
		it := asM(v)
		n, picked := jsStr(it["n"]), false
		for _, q := range w.pick {
			picked = picked || q.N == n
		}
		given := truthy(it["given"])
		if !picked && !given && (!whole || jsStrOr(it["mark"], "") != "auto") {
			continue
		}
		c := M{}
		for k, x := range it {
			if k != "justify" {
				c[k] = x
			}
		}
		items = append(items, c)
		for _, s := range asA(it["slots"]) {
			if j := int(jsNumOr0(s)); j >= 1 && j <= len(full) && full[j-1] != nil && w.key[j-1] == nil {
				fixed[strconv.Itoa(j)] = full[j-1][0]
			}
		}
	}
	o["items"], o["fixed"], o["mode"] = items, fixed, "auto"
	if w.k.text != nil {
		o["textObj"] = w.k.text
	}
	return o
}

func (w *reWork) right(r *ExRec, q RePick, round int) bool {
	if len(r.Rounds) == 0 {
		return false
	}
	for _, s := range q.Slots {
		if x := r.Rounds[min(round, len(r.Rounds)-1)].Res[strconv.Itoa(s)]; x.Max == 0 || x.M < x.Max {
			return false
		}
	}
	return true
}

func (p *RePart) view(w *reWork, kid string, parent bool) M {
	r := p.Rec
	n := 0
	for _, v := range r.Draft {
		if strings.TrimSpace(v) != "" {
			n++
		}
	}
	o := M{"id": p.Ex, "v": r.V, "state": r.State, "updatedAt": r.UpdatedAt, "rounds": roundsFor(r.Rounds, parent), "self": M{}, "runs": A{}, "score": r.score(w.key, w.spec), "draft": r.Draft, "filled": n, "content": w.content(p.Ex)}
	if parent {
		o["ov"] = r.Ov
	}
	if parent || keyOpen(kid, p.Book, p.Ex, r.State == "closed") {
		o["ans"] = M{"key": r.keyOfRound(len(r.Rounds)-1, w.key, w.spec), "info": w.t.Info[p.Ex], "tr": exTranscript(w.t, p.Ex)}
	}
	return o
}

func (s *ReSet) view(kid string, parent bool) M {
	parts, n, first, last, open := A{}, 0, 0, 0, 0
	for _, p := range s.Parts {
		w := p.work()
		if w == nil || (!parent && !kHas(kid, p.Book)) {
			parts = append(parts, M{"book": p.Book, "ex": p.Ex, "gone": true})
			continue
		}
		if p.Rec.State != "closed" {
			open++
		}
		items := A{}
		for _, q := range w.pick {
			a, b := w.right(p.Rec, q, 0), w.right(p.Rec, q, 1)
			n++
			if a {
				first++
			}
			if b {
				last++
			}
			it := M{"n": q.N, "q": w.k.show(q.N), "slots": q.Slots, "first": q.First, "right": a, "right2": b}
			if len(p.Rec.Rounds) > 0 {
				it["again"] = p.Rec.Rounds[0].Answers
			}
			if parent || keyOpen(kid, p.Book, p.Ex, p.Rec.State == "closed") {
				k := M{}
				for _, z := range q.Slots {
					k[strconv.Itoa(z)] = w.key[z-1]
				}
				it["key"] = k
			}
			items = append(items, it)
		}
		parts = append(parts, M{"book": p.Book, "ex": p.Ex, "unit": w.k.title, "type": w.k.x["type"], "inst": w.k.x["inst"], "state": p.Rec.State, "rounds": len(p.Rec.Rounds), "filled": len(p.Rec.Draft), "items": items})
	}
	o := M{"id": s.ID, "tag": s.Tag, "createdAt": s.CreatedAt, "closed": open == 0 || s.Off != "", "n": n, "first": first, "last": last, "parts": parts}
	if s.Due != "" {
		o["due"] = s.Due
	}
	return o
}

// mastered: "book|exercise|slot" -> right at the first marking of the newest practice set that has it.
func mastered(sets []*ReSet) map[string]bool {
	o := map[string]bool{}
	for _, s := range sets {
		for _, p := range s.Parts {
			if len(p.Rec.Rounds) == 0 {
				continue
			}
			for _, q := range p.Items {
				for _, z := range q.Slots {
					x := p.Rec.Rounds[0].Res[strconv.Itoa(z)]
					o[p.Book+"|"+p.Ex+"|"+strconv.Itoa(z)] = x.Max > 0 && x.M >= x.Max
				}
			}
		}
	}
	return o
}

// of: what the item says about one point.
func (r *kRow) of(tag string, done map[string]bool) (has, wrong, tried, left bool, slots []int) {
	tried = true
	for _, s := range r.slots {
		if !contains(s.tags, tag) && !isMix(tag) {
			continue
		}
		has = true
		if s.wrong {
			wrong = true
			if s.n == 0 { // written by hand: nothing here can be practised on the page
				tried = false
				continue
			}
			slots = append(slots, s.n)
			ok, t := done[r.book+"|"+r.ex+"|"+strconv.Itoa(s.n)]
			tried = tried && t
			left = left || !ok
		}
	}
	return
}

/* ---------- lessons that teach a point (public/books/<book>/learn.json, made by c2_course.py) ---------- */

func learnOf(kid, tag string, parent bool, tags map[string]M) A {
	o := A{}
	for n := 0; tag != "" && n < 4; n++ {
		for _, b := range books() {
			if b.Format != "ex1" || (!parent && !kidHasBook(kid, b.ID)) {
				continue
			}
			for _, l := range asA(asM(jsonCached(filepath.Join(PUB, "books", b.ID, "learn.json")))[tag]) {
				c := M{"book": b.ID}
				for k, v := range asM(l) {
					c[k] = v
				}
				o = append(o, c)
			}
		}
		if len(o) > 0 {
			break
		}
		tag = jsStrOr(tags[tag]["parent"], "") // nothing for this point: the wider one
	}
	return o
}

/* ---------- API ---------- */

func knowAPI(c *Ctx) {
	p, m, kid := c.path, c.method, c.me.ID
	if c.parent {
		kid = c.q.Get("kid")
	}
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	if strings.HasPrefix(p, "/api/retry") {
		retryAPI(c, kid)
		return
	}
	mt := reKnow.FindStringSubmatch(p)
	if m != "GET" || (p != "/api/know" && mt == nil) {
		errMsg(c, 404, "not found")
		return
	}
	f := kFilter{c.q.Get("book"), c.q.Get("unit"), c.q.Get("from"), c.q.Get("to"), int(max(-900, min(900, jsNumOr0(c.q.Get("tz")))))}
	math := c.q.Get("subject") == "math" || (mt != nil && strings.HasPrefix(mt[1], "m."))
	bs := kidBooks(kid, c.parent)
	if math {
		bs = kidMathBooks(kid, c.parent)
	}
	tags := map[string]M{}
	for _, b := range bs {
		if k := knowBook(b); k != nil {
			for t, v := range k.tags {
				tags[t] = v
			}
		}
	}
	rows, selfs, wait := knowRows(kid, bs, f)
	sets := []*ReSet{}
	for _, s := range retrySets(kid) {
		if strings.HasPrefix(s.Tag, "m.") == math {
			sets = append(sets, s)
		}
	}
	w2 := 1.0
	if math {
		w2 = moreWeight()
		rows = dropMore(rows, w2)
	}
	done := mastered(sets)
	if mt != nil {
		if tags[mt[1]] == nil {
			errMsg(c, 404, "no such point")
			return
		}
		o := M{"tag": mt[1], "items": wrongItems(kid, rows, mt[1], done, c.parent), "weeks": weeks(rows, mt[1], f.tz, w2)}
		if math {
			st := knowStats(rows, selfs, tags, done, w2)
			o["learn"], o["stat"], o["subs"] = mathLearn(bs, mt[1], rows, tags), asM(st["tags"])[mt[1]], subStats(st, tags, mt[1])
		} else {
			l := learnOf(kid, mt[1], c.parent, tags)
			if len(l) == 0 && !c.parent {
				l = learnPages(kid, mt[1], rows)
			}
			o["learn"] = l
		}
		send(c, 200, o, nil)
		return
	}
	o := knowStats(rows, selfs, tags, done, w2)
	if math {
		mathExtra(o, kid, rows, sets, done, wait, c.parent)
	}
	rs := A{}
	for i := len(sets) - 1; i >= 0; i-- {
		v := sets[i].view(kid, c.parent)
		nd := 0
		for _, x := range asA(v["parts"]) {
			if q := asM(x); q["gone"] == true || q["state"] == "closed" {
				nd++
			}
		}
		v["done"], v["of"] = nd, len(sets[i].Parts)
		delete(v, "parts")
		rs = append(rs, v)
	}
	o["sets"], o["weeks"], o["min"], o["books"] = rs, weeks(rows, "", f.tz, w2), knowMin, bs
	send(c, 200, o, nil)
}

func weeks(rows []kRow, tag string, tz int, w2 float64) A {
	type w struct{ done, wrong float64 }
	ws := map[string]*w{}
	for i := range rows {
		bad := false
		if tag == "" {
			for _, s := range rows[i].slots {
				bad = bad || s.wrong
			}
		} else {
			var has bool
			if has, bad, _, _, _ = rows[i].of(tag, nil); !has {
				continue
			}
		}
		t, err := time.Parse(time.RFC3339, rows[i].at)
		if err != nil {
			continue
		}
		t = t.UTC().Add(time.Duration(tz) * time.Minute)
		k := t.AddDate(0, 0, -(int(t.Weekday())+6)%7).Format("2006-01-02") // Monday
		if ws[k] == nil {
			ws[k] = &w{}
		}
		n := 1.0
		if rows[i].more[tag] {
			n = w2
		}
		ws[k].done += n
		if bad {
			ws[k].wrong += n * rows[i].miss()
		}
	}
	ks := []string{}
	for k := range ws {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	o := A{}
	for _, k := range ks {
		o = append(o, M{"week": k, "done": ws[k].done, "wrong": ws[k].wrong})
	}
	return o
}

type kStat struct {
	done, gdone, left, can, tried, right, sn int
	wrong, gwrong, mwrong                    float64 // a partly right answer is half a mistake
	ssum                                     float64
	wdone, wwrong                            float64 // with weights; the same as done and wrong when there are none
	mdone, conf, ai                          int     // maths: as main point, confirmed by an analysis, section chosen by AI
	last                                     string
}

func knowStats(rows []kRow, selfs []kSelf, tags map[string]M, dn map[string]bool, w2 float64) M {
	T := map[string]*kStat{}
	at := func(t string) *kStat {
		if T[t] == nil {
			T[t] = &kStat{}
		}
		return T[t]
	}
	parents := map[string]bool{}
	for _, v := range tags {
		if p := jsStrOr(v["parent"], ""); p != "" {
			parents[p] = true
		}
	}
	total, wrongAll := 0, 0.0
	for i := range rows {
		r := &rows[i]
		bad, own, up := false, []string{}, map[string]bool{}
		for _, s := range r.slots {
			bad = bad || s.wrong
			for _, t := range s.tags {
				if !contains(own, t) {
					own = append(own, t)
				}
				for a, n := t, 0; a != "" && n < 6; a, n = jsStrOr(tags[a]["parent"], ""), n+1 {
					if parents[a] {
						up[a] = up[a] || s.wrong // once per item, however many points below it has
					}
				}
			}
		}
		total++
		if bad {
			wrongAll += r.miss()
		}
		for t, w := range up {
			k := at(t)
			k.gdone++
			if w {
				k.gwrong += r.miss()
			}
		}
		for _, t := range own {
			_, w, tried, left, _ := r.of(t, dn)
			k := at(t)
			k.done++
			k.last = max(k.last, r.at)
			n := 1.0
			if r.more[t] {
				n = w2
			} else {
				k.mdone++
				if w {
					k.mwrong += r.miss()
				}
				if r.k.ai && !r.conf && isSection(tags, t) {
					k.ai++
				}
			}
			k.wdone += n
			if r.conf {
				k.conf++
			}
			if w {
				k.wwrong += n * r.miss()
				k.wrong += r.miss()
				if tried {
					k.tried++
					if !left {
						k.right++
					}
				}
				if left {
					k.left++
					if r.closed {
						k.can++
					}
				}
			}
		}
	}
	ssum := 0.0
	for _, s := range selfs {
		ssum += s.m
		for _, t := range s.tags {
			k := at(t)
			k.sn++
			k.ssum += s.m
		}
	}
	ids, rank := []string{}, []string{}
	for t, k := range T {
		ids = append(ids, t)
		if k.wdone >= knowMin && !strings.HasPrefix(t, "s.") && !isSection(tags, t) {
			rank = append(rank, t)
		}
	}
	sort.Strings(ids)
	sort.Slice(rank, func(i, j int) bool {
		a, b := T[rank[i]], T[rank[j]]
		if x, y := a.wwrong*b.wdone, b.wwrong*a.wdone; x != y {
			return x > y
		}
		if a.wrong != b.wrong {
			return a.wrong > b.wrong
		}
		return rank[i] < rank[j]
	})
	out, weak := M{}, []string{}
	for _, t := range ids {
		k := T[t]
		out[t] = M{"done": k.done, "wrong": k.wrong, "left": k.left, "can": k.can, "last": k.last, "tried": k.tried, "right": k.right}
		if strings.HasPrefix(t, "m.") {
			v := asM(out[t])
			v["w"], v["main"], v["more"] = M{"done": k.wdone, "wrong": k.wwrong}, M{"done": k.mdone, "wrong": k.mwrong}, M{"done": k.done - k.mdone, "wrong": k.wrong - k.mwrong}
			v["conf"], v["ai"] = k.conf, k.ai
		} else if parents[t] {
			asM(out[t])["all"] = M{"done": k.gdone, "wrong": k.gwrong}
		}
		if k.sn > 0 {
			asM(out[t])["self"] = M{"n": k.sn, "avg": k.ssum / float64(k.sn)}
		}
	}
	for _, t := range rank {
		if k := T[t]; len(weak) < 5 && k.left > 0 && isWeak(k.wwrong, k.wdone) {
			weak = append(weak, t)
		}
	}
	self := M{"n": len(selfs)}
	if len(selfs) > 0 {
		self["avg"] = ssum / float64(len(selfs))
	}
	return M{"total": M{"done": total, "wrong": wrongAll}, "tags": out, "rank": rank, "weak": weak, "self": self}
}

// dropMore: with the weight 0 only the main points exist.
func dropMore(rows []kRow, w2 float64) []kRow {
	if w2 > 0 {
		return rows
	}
	for i := range rows {
		for j := range rows[i].slots {
			l := []string{}
			for _, t := range rows[i].slots[j].tags {
				if !rows[i].more[t] {
					l = append(l, t)
				}
			}
			rows[i].slots[j].tags = l
		}
	}
	return rows
}

func wrongItems(kid string, rows []kRow, tag string, dn map[string]bool, parent bool) A {
	o := A{}
	rows = append([]kRow{}, rows...)
	sort.SliceStable(rows, func(i, j int) bool { return !rows[i].more[tag] && rows[j].more[tag] })
	for i := range rows {
		r := &rows[i]
		_, wrong, tried, left, slots := r.of(tag, dn)
		if !wrong {
			continue
		}
		mine, key, open := M{}, M{}, parent || keyOpen(kid, r.book, r.ex, r.closed)
		for _, s := range r.slots {
			if contains2(slots, s.n) {
				mine[strconv.Itoa(s.n)] = s.answer
				if x := exFind(kTests(r.book), r.ex); open && x != nil && s.n <= len(x.Key[r.ex]) {
					key[strconv.Itoa(s.n)] = x.Key[r.ex][s.n-1]
				}
			}
		}
		x := M{"book": r.book, "ex": r.ex, "unit": r.k.title, "n": r.n, "inst": r.k.x["inst"], "q": r.k.show(r.n), "slots": slots, "mine": mine, "key": key, "at": r.at, "closed": r.closed, "tried": tried, "left": left}
		if v := r.k.video[r.n]; v != nil && (parent || r.closed) {
			x["video"] = v
		}
		if r.att != "" {
			res := M{}
			for j, f := range r.k.fids {
				res[strconv.Itoa(j+1)] = truthy(r.res[f])
			}
			x["res"], x["att"], x["more"] = res, r.att, r.more[tag]
			if len(slots) == 0 {
				x["hand"], x["slots"] = true, A{}
			}
			if r.half {
				x["half"] = true
			}
			if parent {
				x["conf"] = r.conf
			}
		}
		o = append(o, x)
	}
	return o
}

func contains2(l []int, n int) bool {
	for _, x := range l {
		if x == n {
			return true
		}
	}
	return false
}

func retryAPI(c *Ctx, kid string) {
	if c.path == "/api/retry" && c.method == "POST" {
		b := c.body()
		retryNew(c, kid, jsStrOr(b["tag"], ""), kFilter{book: jsStrOr(b["book"], "")}, truthy(b["all"]))
		return
	}
	mt := reRetry.FindStringSubmatch(c.path)
	if mt == nil {
		errMsg(c, 404, "not found")
		return
	}
	s := retryLoad(kid, mt[1])
	if s == nil || len(s.Parts) == 0 {
		errMsg(c, 404, "no such practice set")
		return
	}
	if mt[2] == "" {
		if c.method != "GET" {
			errMsg(c, 405, "method not allowed")
			return
		}
		v := s.view(kid, c.parent)
		if _, ok := mathOf(s.Parts[0].Book); ok {
			bs := kidMathBooks(kid, c.parent)
			rows, _, _ := knowRows(kid, bs, kFilter{})
			v["learn"] = mathLearn(bs, s.Tag, rows, knowBook(s.Parts[0].Book).tagsOr())
		} else {
			v["learn"] = learnOf(kid, s.Tag, c.parent, knowBook(s.Parts[0].Book).tagsOr())
		}
		send(c, 200, v, nil)
		return
	}
	i, _ := strconv.Atoi(mt[2])
	if i >= len(s.Parts) {
		errMsg(c, 404, "no such part")
		return
	}
	p := s.Parts[i]
	w := p.work()
	if w == nil || (!c.parent && !kHas(kid, p.Book)) {
		errMsg(c, 404, "This exercise is no longer there.")
		return
	}
	if c.method == "GET" && mt[3] == "" {
		send(c, 200, p.view(w, kid, c.parent), nil)
		return
	}
	if c.parent && c.method != "PATCH" {
		errMsg(c, 403, "only the child can practise")
		return
	}
	// never "wait for a parent": the exercise is finished, its answers are already open
	exWork{w.spec, w.key, p.Rec, false, func() *ExRec { return p.Rec }, func(r *ExRec) {
		r.V++
		r.UpdatedAt = isoNow()
		p.Rec = r
		retrySave(kid, s)
	}, func(r *ExRec) M { return p.view(w, kid, c.parent) }, nil}.do(c, mt[3])
}

func (b *kBook) tagsOr() map[string]M {
	if b == nil {
		return nil
	}
	return b.tags
}

// retryNew makes a practice set of the wrong items of one point; a set of that point that is not finished is opened again.
func retryNew(c *Ctx, kid, tag string, f kFilter, all bool) {
	if isMix(tag) { // only a parent chooses these, one by one
		errMsg(c, 400, "Nothing to practise here.")
		return
	}
	sets := retrySets(kid)
	for i := len(sets) - 1; i >= 0; i-- {
		if v := sets[i].view(kid, c.parent); sets[i].Tag == tag && v["closed"] == false {
			send(c, 200, M{"id": sets[i].ID, "old": true}, nil)
			return
		}
	}
	l, open := retryRows(kid, tag, f, all, c.parent, mastered(sets))
	if len(l) == 0 {
		if open > 0 {
			errMsg(c, 400, "Finish these exercises first, then practise them again.")
		} else {
			errMsg(c, 400, "Nothing to practise here.")
		}
		return
	}
	if len(l) > retryMax {
		l = l[:retryMax]
	}
	send(c, 200, M{"id": retryMake(kid, tag, l, "").ID}, nil)
}

// retryRows: the mistakes of one point that can be practised on the page, newest first, what was practised before comes last;
// open = how many are in exercises that are not finished (their answers are still closed).
func retryRows(kid, tag string, f kFilter, all, parent bool, dn map[string]bool) (l []kRow, open int) {
	bs := kidBooks(kid, parent)
	if strings.HasPrefix(tag, "m.") {
		bs = kidMathBooks(kid, parent)
	}
	rows, _, _ := knowRows(kid, bs, f)
	rows = dropMore(rows, moreWeight())
	sort.SliceStable(rows, func(i, j int) bool { return !rows[i].more[tag] && rows[j].more[tag] }) // maths: first the questions it is the main point of
	again := []kRow{}
	for _, r := range rows {
		_, wrong, tried, left, slots := r.of(tag, dn)
		if !wrong || (!left && !all) || len(slots) == 0 {
			continue
		}
		if !r.closed || (!strings.HasPrefix(r.book, mathPre) && !keyOpen(kid, r.book, r.ex, r.closed)) {
			open++
		} else if tried {
			again = append(again, r)
		} else {
			l = append(l, r)
		}
	}
	return append(l, again...), open
}

// retryMake writes a practice set of these questions. due: the day, for a review of old mistakes; else empty.
func retryMake(kid, tag string, l []kRow, due string) *ReSet {
	now := time.Now().UTC()
	s := &ReSet{ID: now.Format("20060102-150405-") + randHex(3), Tag: tag, CreatedAt: isoNow(), Due: due}
	for _, r := range l {
		var p *RePart
		for _, q := range s.Parts {
			if q.Book == r.book && q.Ex == r.ex {
				p = q
			}
		}
		if p == nil {
			p = &RePart{Book: r.book, Ex: r.ex, Rec: exNew(r.book, r.ex)}
			if old := exLoadAny(kid, r.book, r.ex); old != nil { // answers a parent accepted count here too
				for _, x := range old.Runs {
					for k, v := range x.Ov {
						p.Rec.Ov[k] = v
					}
				}
				for k, v := range old.Ov {
					p.Rec.Ov[k] = v
				}
			}
			s.Parts = append(s.Parts, p)
		}
		_, _, _, _, slots := r.of(tag, nil)
		q := RePick{r.n, slots, map[string]string{}}
		for _, x := range r.slots {
			if contains2(slots, x.n) {
				q.First[strconv.Itoa(x.n)] = x.answer
			}
		}
		p.Items = append(p.Items, q)
	}
	retrySave(kid, s)
	return s
}

// exLoadAny: the maths questions have no record of this kind.
func exLoadAny(kid, book, id string) *ExRec {
	if _, ok := mathOf(book); ok {
		return nil
	}
	return exLoad(kid, book, id)
}
