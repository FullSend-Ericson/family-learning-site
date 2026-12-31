// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Course exercises (books with "format":"ex1"), see P2-design.md sections 3, 4 and 7.
   One record per child and exercise: data/kids/<kid>/ex/<book>/<exercise>.json.
   All marking of these books happens here; a child gets answers only for an exercise that is finished. */

import (
	"encoding/json"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ExItem struct {
	N       string  `json:"n"`
	Slots   []int   `json:"slots"`
	Mark    string  `json:"mark"`
	Pts     float64 `json:"pts"`
	Pick    int     `json:"pick"`
	Justify bool    `json:"justify"`
	Tap     [][]int `json:"tap"`  // words marked in a text: the places to find, each a list of word numbers
	Opt     []int   `json:"opt"`  // words that count neither way
	Opts    string  `json:"opts"` // the letters of a choice (only for answers a parent changes)
}

// ExWays: gaps that are marked together. Each way is a whole set of answers (per gap what is accepted); the ways may not be mixed.
type ExWays struct {
	Slots []int        `json:"slots"`
	Ways  [][][]string `json:"ways"`
}
type ExSpec struct {
	Items   []ExItem                          `json:"items"`
	BlankOk bool                              `json:"blankOk"`
	After   string                            `json:"after"`
	Whole   string                            `json:"whole"` // exercise without items: self | table | done
	Rows    int                               `json:"rows"`
	Sets    []ExWays                          `json:"sets"`
	mark    func(slot int, raw string) bool   // maths (mathknow.go): its own way to mark
	say     func(slot int, raw string) string // algebra: why not right: "form" (right value, other form asked for), "ask" (cannot be read for sure)
}
type ExTest struct {
	Key    map[string][][]string      `json:"key"`
	Info   map[string]json.RawMessage `json:"info"`
	Spec   map[string]*ExSpec         `json:"spec"`
	Locked map[string]json.RawMessage `json:"locked"`
	Tr     []json.RawMessage          `json:"tr"`
}
type ExRes struct {
	M    float64 `json:"m"`
	Max  float64 `json:"max"`
	Note string  `json:"note,omitempty"`
	Mach *ExMach `json:"mach,omitempty"` // A3: the machine's verdict, kept when a parent changed the mark
	OvAt string  `json:"ovAt,omitempty"` // A3: when the parent changed it
}
type ExMach struct {
	M    float64 `json:"m"`
	Note string  `json:"note,omitempty"`
}
type ExRound struct {
	At      string            `json:"at"`
	Answers map[string]string `json:"answers"`
	Res     map[string]ExRes  `json:"res"`
	KV      string            `json:"kv,omitempty"`  // A3: version of the answers used for this marking (kvOf)
	Sec     int               `json:"sec,omitempty"` // 1b: seconds the child worked for this check; 0 = not known
	Dk      bool              `json:"dk,omitempty"`  // sets: the child tapped "I don't know" before this check
}
type ExRun struct {
	At     string             `json:"at"`
	Closed bool               `json:"closed"`
	Draft  map[string]string  `json:"draft"`
	Rounds []ExRound          `json:"rounds"`
	Self   map[string]float64 `json:"self"`
	Ov     map[string]float64 `json:"ov"`
	Score  M                  `json:"score"`
	Sec    int                `json:"sec,omitempty"`

	Comment *ExComment `json:"comment,omitempty"`
}

// ExComment: what a parent writes to the child about an exercise, in up to three languages (phase 2, schemaVersion 4).
type ExComment struct {
	Zh string `json:"zh,omitempty"`
	En string `json:"en,omitempty"`
	Fr string `json:"fr,omitempty"`
	At string `json:"at"`
}
type ExRec struct {
	ID        string             `json:"id"`
	Book      string             `json:"book"`
	V         int                `json:"v"`
	State     string             `json:"state"` // open | closed
	Ready     bool               `json:"ready,omitempty"`
	CreatedAt string             `json:"createdAt"`
	UpdatedAt string             `json:"updatedAt"`
	Draft     map[string]string  `json:"draft"`
	Rounds    []ExRound          `json:"rounds"`
	Self      map[string]float64 `json:"self"`
	Ov        map[string]float64 `json:"ov"` // "slot|normalised answer" -> share of the mark (0..1), given by a parent
	Runs      []ExRun            `json:"runs"`
	// A3 (schemaVersion 2): written by the new program only, old files are read with defaults (record.go recMeta)
	SchemaVersion int               `json:"schemaVersion,omitempty"`
	Subject       string            `json:"subject,omitempty"`
	Tags          []string          `json:"tags,omitempty"`  // points of the exercise at the first check
	OvAt          map[string]string `json:"ovAt,omitempty"`  // same keys as Ov: when the parent decided
	OvLog         []ExOvLog         `json:"ovLog,omitempty"` // every "right" / "not right" of a parent
	Remarked      []ExRemark        `json:"remarked,omitempty"`
	Sec           int               `json:"sec,omitempty"` // 1b (schemaVersion 3): seconds that belong to no check: it waits for a parent, or nothing is marked here
	Comment       *ExComment        `json:"comment,omitempty"`
	Dk            bool              `json:"dk,omitempty"`  // sets (schemaVersion 5): "I don't know": what is empty counts as wrong at the next check
	Set           string            `json:"set,omitempty"` // sets: first finished as a part of this set (exset.go)
}

var (
	reExPath = regexp.MustCompile(`^/api/ex/([A-Za-z0-9_-]{1,64})/([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*)(?:/(check|reveal|self|done|redo|comment))?$`)
	reExKey  = regexp.MustCompile(`^(?:\d{1,3}|j[A-Za-z0-9]{1,6}|x|note|t\d{1,2}\.\d)$`)
	exBooks  = map[string]*exCache{}
)

type exCache struct {
	mod   time.Time
	size  int64
	dec   string // stamp of the decisions of the parents (exways.go)
	tests map[string]*ExTest
}

/* ---------- marking ---------- */

var accents = func() map[string]string {
	m := map[string]string{}
	for mark, pairs := range map[string]string{"́": "eéaáiíoóuúyý", "̀": "eèaàuùiìoò", "̂": "eêaâiîoôuû", "̈": "eëiïuüoöyÿaä", "̧": "cç", "̃": "nñaãoõ"} {
		r := []rune(pairs)
		for i := 0; i < len(r); i += 2 {
			m[string(r[i])+mark] = string(r[i+1])
		}
	}
	return m
}()
var exNFC, exPlain = func() (*strings.Replacer, *strings.Replacer) {
	a, b := []string{}, []string{}
	for k, v := range accents {
		a, b = append(a, k, v), append(b, v, k[:1])
	}
	return strings.NewReplacer(a...), strings.NewReplacer(b...)
}()
var exFold = strings.NewReplacer("’", "'", "‘", "'", "ʼ", "'", "‐", "-", "‑", "-", "–", "-", "—", "-", "−", "-", "œ", "oe", "æ", "ae",
	" ", " ", " ", " ", ".", " ", ",", " ", ";", " ", ":", " ", "!", " ", "?", " ", "\"", " ", "“", " ", "”", " ", "«", " ", "»", " ", "…", " ")

func exNorm(s string) string {
	s = strings.Join(strings.Fields(exFold.Replace(exNFC.Replace(strings.ToLower(s)))), " ")
	return strings.ReplaceAll(s, "' ", "'")
}

// exAns is exNorm plus the ways to write "no ending" in an agreement exercise.
func exAns(s string, blankOk bool) string {
	if blankOk {
		switch strings.TrimSpace(s) {
		case "-", "–", "—", "−", "∅", "Ø", "ø":
			return ""
		}
	}
	return exNorm(s)
}

func editDist(a, b string) int {
	x, y := []rune(a), []rune(b)
	p := make([]int, len(y)+1)
	for j := range p {
		p[j] = j
	}
	for i := 1; i <= len(x); i++ {
		last := p[0]
		p[0] = i
		for j := 1; j <= len(y); j++ {
			c := last
			if x[i-1] != y[j-1] {
				c++
			}
			last = p[j]
			p[j] = min(c, p[j]+1, p[j-1]+1)
		}
	}
	return p[len(y)]
}

// markSlot returns the share of the mark (0..1) and a hint that does not show the answer.
func markSlot(accepted []string, raw string, pick int, blankOk bool) (float64, string) {
	return markSlotR(accepted, raw, pick, blankOk, rulesNew)
}

// markSlotR: markSlot with the rules given (math.go rulesNew for the live marking; rulesOld only for regrade.go).
func markSlotR(accepted []string, raw string, pick int, blankOk bool, rules int) (float64, string) {
	a := exAns(raw, blankOk)
	if pick > 1 && rules&rulePick != 0 { // D-034 rule 5: score = max(0, right letters - letters beyond pick) / pick
		seen, n, ok := map[rune]bool{}, 0, 0
		for _, r := range a {
			if r < 'a' || r > 'z' || seen[r] {
				continue
			}
			seen[r] = true
			n++
			if strings.ContainsRune(strings.ToLower(accepted[0]), r) {
				ok++
			}
		}
		return float64(max(0, ok-max(0, n-pick))) / float64(pick), ""
	}
	if pick > 1 {
		seen, n, ok := map[rune]bool{}, 0, 0
		for _, r := range a {
			if r < 'a' || r > 'z' || seen[r] || n >= pick {
				continue
			}
			seen[r] = true
			n++
			if strings.ContainsRune(strings.ToLower(accepted[0]), r) {
				ok++
			}
		}
		return float64(ok) / float64(pick), ""
	}
	if a == "" && !blankOk {
		return 0, ""
	}
	note := ""
	for _, k := range accepted {
		k = exNorm(k)
		if k == a {
			return 1, ""
		}
		n := len([]rune(k))
		if a == "" || n < 3 {
			continue
		}
		if exPlain.Replace(k) == exPlain.Replace(a) {
			note = "accent"
		} else if d := editDist(k, a); note == "" && (d == 1 || (d == 2 && n >= 6)) {
			note = "near"
		}
	}
	return 0, note
}

type slotInfo struct {
	pick int
	max  float64
}

func (s *ExSpec) slots() map[int]slotInfo {
	o := map[int]slotInfo{}
	for _, it := range s.Items {
		p := max(it.Pick, 1)
		m := float64(p)
		if it.Pts > 0 {
			m = it.Pts / float64(len(it.Slots))
		}
		for _, n := range it.Slots {
			o[n] = slotInfo{p, m}
		}
	}
	return o
}

func hasAuto(key [][]string) bool {
	for _, k := range key {
		if k != nil {
			return true
		}
	}
	return false
}

// selfMax lists what the child compares with a model: item number, "j<n>" reason, "x" whole exercise, "t<row>" table row.
func (s *ExSpec) selfMax() map[string]float64 {
	o := map[string]float64{}
	for _, it := range s.Items {
		if it.Mark == "self" {
			o[it.N] = 1
			if it.Pts > 0 {
				o[it.N] = it.Pts
			}
		}
		if it.Justify {
			o["j"+it.N] = 1
		}
	}
	switch s.Whole {
	case "self":
		o["x"] = 1
	case "table":
		for i := 0; i < s.Rows; i++ {
			o["t"+strconv.Itoa(i)] = 1
		}
	}
	return o
}

// machineSlot: the machine's marking of one slot (share 0..1 and hint), never a parent's decision.
func machineSlot(j int, key [][]string, spec *ExSpec, si map[int]slotInfo, raw string) (float64, string) {
	if spec.mark != nil {
		if spec.mark(j, raw) {
			return 1, ""
		}
		if spec.say != nil {
			return 0, spec.say(j, raw)
		}
		return 0, ""
	}
	if it := spec.tapOf(j); it != nil {
		return tapMark(it, raw), ""
	}
	return markSlot(key[j-1], raw, si[j].pick, spec.BlankOk)
}

// withOv: the result of a slot from the machine's verdict plus a parent's decision on this answer, if there is one.
func (r *ExRec) withOv(id, ans string, mach ExMach, max float64, blankOk bool) ExRes {
	k := id + "|" + exAns(ans, blankOk)
	if v, ok := r.Ov[k]; ok && v*max > mach.M {
		return ExRes{M: v * max, Max: max, Mach: &ExMach{mach.M, mach.Note}, OvAt: r.OvAt[k]}
	}
	return ExRes{M: mach.M, Max: max, Note: mach.Note}
}

func (r *ExRec) markRound(i int, key [][]string, spec *ExSpec) {
	rd := &r.Rounds[i]
	rd.Res = map[string]ExRes{}
	si := spec.slots()
	key = r.keyOfRound(i, key, spec)
	for j, k := range key {
		if k == nil {
			continue
		}
		id := strconv.Itoa(j + 1)
		x := si[j+1]
		m, note := machineSlot(j+1, key, spec, si, rd.Answers[id])
		rd.Res[id] = r.withOv(id, rd.Answers[id], ExMach{m * x.max, note}, x.max, spec.BlankOk)
	}
}

// nextAnswers: what the next check marks: what is written now, and the answer before where that was right or nothing new is written.
func (r *ExRec) nextAnswers(key [][]string, spec *ExSpec) (ans map[string]string, any bool) {
	ans = map[string]string{}
	for i, k := range key {
		if k == nil {
			continue
		}
		s := strconv.Itoa(i + 1)
		d, has := r.Draft[s]
		if strings.TrimSpace(d) != "" {
			any = true
		}
		if len(r.Rounds) > 0 {
			last := r.Rounds[len(r.Rounds)-1]
			if x := last.Res[s]; x.M >= x.Max || !has || (strings.TrimSpace(d) == "" && !spec.BlankOk) {
				d = last.Answers[s]
			}
		}
		ans[s] = strings.TrimSpace(d)
	}
	return ans, any
}

// nextRound: the check a parent is about to do, marked by the machine; nothing is stored.
func nextRound(r *ExRec, key [][]string, spec *ExSpec) *ExRound {
	c := *r
	ans, _ := r.nextAnswers(key, spec)
	c.Rounds = append(append([]ExRound{}, r.Rounds...), ExRound{At: r.UpdatedAt, Answers: ans})
	c.markRound(len(c.Rounds)-1, key, spec)
	return &c.Rounds[len(c.Rounds)-1]
}

func (rd *ExRound) allRight() bool {
	for _, x := range rd.Res {
		if x.M < x.Max {
			return false
		}
	}
	return true
}

func (r *ExRec) score(key [][]string, spec *ExSpec) M {
	sum := func(rd ExRound) (m, t float64) {
		for _, x := range rd.Res {
			m += x.M
			t += x.Max
		}
		return
	}
	round := func(f float64) float64 { return math.Round(f*100) / 100 }
	o := M{}
	if n := len(r.Rounds); n > 0 {
		m, t := sum(r.Rounds[0])
		o["first"], o["max"] = round(m), round(t)
		if mach, ov := r.Rounds[0].machSum(); ov { // A3: the machine's first marking, when a parent changed it
			o["firstMach"] = round(mach)
		}
		if n > 1 {
			m, _ = sum(r.Rounds[n-1])
			o["fixed"] = round(m)
		}
	}
	if sm := spec.selfMax(); len(sm) > 0 && r.State == "closed" {
		g, t, left := 0.0, 0.0, 0
		for k, x := range sm {
			t += x
			if v, ok := r.Self[k]; ok {
				g += v * x
			} else {
				left++
			}
		}
		o["self"], o["selfMax"], o["selfLeft"] = round(g), round(t), left
	}
	return o
}

func (r *ExRec) everClosed() bool {
	if r == nil {
		return false
	}
	if r.State == "closed" {
		return true
	}
	for _, x := range r.Runs {
		if x.Closed {
			return true
		}
	}
	return false
}

// check adds one check of these answers; right = slots a parent accepts at the same time.
func (r *ExRec) check(ans map[string]string, right []string, key [][]string, spec *ExSpec, tags func() []string) {
	r.Rounds = append(r.Rounds, ExRound{At: isoNow(), Answers: ans, KV: kvOf(key), Sec: r.Sec, Dk: r.Dk})
	r.Sec, r.Dk = 0, false
	r.markRound(len(r.Rounds)-1, key, spec)
	if len(r.Rounds) == 1 && r.Tags == nil && tags != nil {
		r.Tags = tags()
	}
	for _, s := range right {
		if x := r.Rounds[len(r.Rounds)-1].Res[s]; x.M < x.Max {
			r.override(s, true, key, spec, isoNow())
		}
	}
	for i, k := range key {
		if k != nil {
			delete(r.Draft, strconv.Itoa(i+1))
		}
	}
	r.Ready = false
	if len(r.Rounds) >= 2 || r.Rounds[0].allRight() {
		r.close()
	}
}

func (r *ExRec) close() { r.State, r.Ready, r.Dk = "closed", false, false }

/* ---------- files ---------- */

func exTests(book string) map[string]*ExTest {
	if !validID(book) {
		return nil
	}
	m := asM(jsonCached(filepath.Join(PUB, "books", book, "meta.json")))
	if jsStrOr(m["format"], "") != "ex1" {
		return nil
	}
	f := filepath.Join(PRIV, "keys", book+".json")
	st, err := os.Stat(f)
	if err != nil {
		return nil
	}
	dec := stampOf(answersFile(book))
	if c := exBooks[book]; c != nil && c.mod.Equal(st.ModTime()) && c.size == st.Size() && c.dec == dec {
		return c.tests
	}
	t := exRead(book)
	if t == nil {
		return nil
	}
	if dec != "" {
		answersLay(book, t)
	}
	exBooks[book] = &exCache{st.ModTime(), st.Size(), dec, t}
	return t
}

// exRead: the answers as the book gives them, without the decisions of a parent.
func exRead(book string) map[string]*ExTest {
	b, err := os.ReadFile(filepath.Join(PRIV, "keys", book+".json"))
	if err != nil {
		return nil
	}
	t := map[string]*ExTest{}
	if err := json.Unmarshal(b, &t); err != nil {
		panic(err)
	}
	return t
}

func exFind(tests map[string]*ExTest, id string) *ExTest {
	for _, t := range tests {
		if t.Spec[id] != nil {
			return t
		}
	}
	return nil
}

func kidHasBook(kid, book string) bool {
	k := findKid(kid)
	if k == nil {
		return false
	}
	if k.Books == nil || contains(*k.Books, book) {
		return true
	}
	for _, b := range *k.Books { // another way into the same exercises (meta "uses"), for example a video course that uses the exercises of a textbook
		if u, _ := asM(jsonCached(filepath.Join(PUB, "books", b, "meta.json")))["uses"].(string); u == book {
			return true
		}
	}
	return false
}

/* ---------- lessons of a course: the child marks a lesson as done (data/kids/<kid>/ex/_lessons/<book>.json) ---------- */

var reLesson = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

func lessonFile(kid, book string) string {
	return filepath.Join(kidDir(kid), "ex", "_lessons", book+".json")
}

// courseLessons: the ids in the contents (public/books/<book>/course.json), nil when the book is not a course.
func courseLessons(book string) map[string]bool {
	if !validID(book) {
		return nil
	}
	secs, ok := asM(jsonCached(filepath.Join(PUB, "books", book, "course.json")))["sections"].([]any)
	if !ok {
		return nil
	}
	o := map[string]bool{}
	for _, x := range secs {
		ls, _ := asM(x)["les"].([]any)
		for _, l := range ls {
			if id, ok := asM(l)["id"].(string); ok {
				o[id] = true
			}
		}
	}
	return o
}

// lessonsDone reads the marks; a file that cannot be read is never overwritten.
func lessonsDone(kid, book string) M {
	b, err := readF(lessonFile(kid, book))
	if os.IsNotExist(err) {
		return M{}
	}
	if err != nil {
		panic(damaged{lessonFile(kid, book), err.Error()})
	}
	m := M{}
	if err := json.Unmarshal(b, &m); err != nil {
		panic(damaged{lessonFile(kid, book), err.Error()})
	}
	return m
}

func lessonAPI(c *Ctx, kid string) {
	book, id, done := c.q.Get("book"), "", false
	if c.method == "PUT" {
		if c.parent {
			errMsg(c, 403, "child only")
			return
		}
		b := c.body()
		book, id = jsStrOr(b["book"], ""), jsStrOr(b["id"], "")
		done, _ = b["done"].(bool)
	} else if c.method != "GET" {
		errMsg(c, 404, "not found")
		return
	}
	ids := courseLessons(book)
	if ids == nil || (!c.parent && !kidHasBook(kid, book)) {
		errMsg(c, 404, "no such book")
		return
	}
	m := lessonsDone(kid, book)
	if c.method == "PUT" {
		if !reLesson.MatchString(id) || !ids[id] {
			errMsg(c, 404, "no such lesson")
			return
		}
		if done {
			m[id] = isoNow()
		} else {
			delete(m, id)
		}
		writeJ(lessonFile(kid, book), m)
	}
	send(c, 200, M{"done": m}, nil)
}

func exDir(kid, book string) string      { return filepath.Join(kidDir(kid), "ex", book) }
func exFile(kid, book, id string) string { return filepath.Join(exDir(kid, book), id+".json") }
func exSettingsFile(kid string) string   { return filepath.Join(kidDir(kid), "ex", "_settings.json") }

// exChecker: who may mark, "self" (the child, the default) or "parent".
func exChecker(kid string) string {
	if jsStrOr(asM(recAny(exSettingsFile(kid)))["check"], "") == "parent" {
		return "parent"
	}
	return "self"
}

func exSettings(kid string) M {
	o := M{"check": exChecker(kid), "sets": "on", "delf": "junior"} // delf: the version French writing is marked for (essay.go)
	if jsEq(readM(exSettingsFile(kid))["delf"], "adult") {
		o["delf"] = "adult"
	}
	if !exSetsOn(kid) {
		o["sets"] = "off"
	}
	return o
}

func exLoad(kid, book, id string) *ExRec {
	b, err := readF(exFile(kid, book, id))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		panic(damaged{exFile(kid, book, id), err.Error()}) // never start a new record over one that cannot be read
	}
	r := &ExRec{}
	if err := json.Unmarshal(b, r); err != nil {
		panic(damaged{exFile(kid, book, id), err.Error()})
	}
	for _, m := range []*map[string]float64{&r.Self, &r.Ov} {
		if *m == nil {
			*m = map[string]float64{}
		}
	}
	if r.Draft == nil {
		r.Draft = map[string]string{}
	}
	return r
}

func exNew(book, id string) *ExRec {
	return &ExRec{ID: id, Book: book, State: "open", CreatedAt: isoNow(), Draft: map[string]string{}, Rounds: []ExRound{}, Self: map[string]float64{}, Ov: map[string]float64{}, Runs: []ExRun{}}
}

func exSave(kid string, r *ExRec) {
	r.V++
	r.UpdatedAt = isoNow()
	exWrite(kid, r)
}

// exWrite keeps version and time: for what is no work of the child (a comment). The day of a self-marked exercise is its UpdatedAt.
func exWrite(kid string, r *ExRec) {
	r.SchemaVersion, r.Subject = recSchema, recMeta(r.Book, r).Subject // A3: a record that is written anyway gets the new fields
	writeJ(exFile(kid, r.Book, r.ID), r)
}

/* ---------- what leaves the server ---------- */

// exView never contains an answer unless the exercise is finished (full = the one exercise that is open on screen).
func exView(kid string, tests map[string]*ExTest, t *ExTest, id, book string, r *ExRec, parent, full bool) M {
	spec, key := t.Spec[id], t.Key[id]
	o := M{"id": id, "state": "new"}
	if r != nil {
		runs := []M{}
		for _, x := range r.Runs {
			run := M{"at": x.At, "score": x.Score, "closed": x.Closed}
			if parent && x.Comment != nil {
				run["comment"] = x.Comment
			}
			runs = append(runs, run)
		}
		o = M{"id": id, "v": r.V, "state": r.State, "ready": r.Ready, "updatedAt": r.UpdatedAt, "rounds": roundsFor(r.Rounds, parent), "self": r.Self, "score": r.score(key, spec), "runs": runs}
		if full {
			o["draft"] = r.Draft
			if e := essayView(kid, book, id, r, parent); e != nil {
				o["essay"] = e
			}
		}
		if r.Comment != nil && (parent || r.State == "closed") { // it may hold the answer: the child sees it when the exercise is finished
			o["comment"] = r.Comment
		}
		n := 0
		for _, v := range r.Draft {
			if strings.TrimSpace(v) != "" {
				n++
			}
		}
		o["filled"] = n
		if parent {
			o["ov"] = r.Ov
			if full && r.Ready && r.State != "closed" && hasAuto(key) {
				o["next"] = nextRound(r, key, spec)
			}
		}
	}
	var set *exSet
	if r == nil || !r.everClosed() || r.Set != "" {
		set = exSetOf(kid, book, id)
	}
	if set != nil && r != nil {
		if !r.everClosed() {
			o["miss"], o["dk"] = exMissing(r, key, spec), r.Dk
		}
		if r.Set != "" {
			o["set"] = r.Set
		}
	}
	if spec.After != "" {
		open := parent || exLoad(kid, book, spec.After).everClosed()
		o["unlocked"] = open
		if open && full {
			o["content"] = t.Locked[id]
		}
	}
	if full && (parent || (r != nil && r.State == "closed" && (r.Set == "" || set == nil || set.finished(kid, book)))) {
		if r != nil {
			key = r.keyOfRound(len(r.Rounds)-1, key, spec)
		}
		o["ans"] = M{"key": key, "info": t.Info[id], "tr": exTranscript(t, id)}
		if v := openView(kid, book, id, r, parent); v != nil {
			o["opens"] = v
		}
	}
	return o
}

func exTranscript(t *ExTest, id string) []json.RawMessage {
	var in struct {
		Tr int `json:"tr"`
	}
	json.Unmarshal(t.Info[id], &in)
	o := []json.RawMessage{}
	cur := 0
	for _, g := range t.Tr {
		var h struct {
			K string `json:"k"`
			N int    `json:"n"`
		}
		json.Unmarshal(g, &h)
		if h.K == "part" {
			cur = h.N
		} else if in.Tr > 0 && cur == in.Tr && h.K == "sp" {
			o = append(o, g)
		}
	}
	return o
}

/* ---------- API ---------- */

// exComment: POST /api/ex/<book>/<id>/comment {zh, en, fr}; all empty takes it away.
func exComment(c *Ctx, kid string, r *ExRec, reply func()) {
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	if c.method != "POST" {
		errMsg(c, 405, "method not allowed")
		return
	}
	if r == nil || (len(r.Rounds) == 0 && r.State != "closed" && !r.Ready) {
		errMsg(c, 400, "nothing handed in yet")
		return
	}
	b := c.body()
	x := &ExComment{Zh: short(b["zh"], 1000), En: short(b["en"], 1000), Fr: short(b["fr"], 1000), At: isoNow()}
	if x.Zh+x.En+x.Fr == "" {
		x = nil
	}
	r.Comment = x
	exWrite(kid, r)
	reply()
}

func exAPI(c *Ctx) {
	p, m := c.path, c.method
	if p == "/api/ex/answers" { // of no child
		exAnswers(c)
		return
	}
	kid := c.me.ID
	if c.parent {
		kid = c.q.Get("kid")
	}
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	if p == "/api/ex/settings" && m == "GET" && c.parent {
		send(c, 200, exSettings(kid), nil)
		return
	}
	if p == "/api/ex/settings" && m == "PATCH" {
		if !c.parent {
			errMsg(c, 403, "parent only")
			return
		}
		b, o := c.body(), exSettings(kid)
		for k, v := range map[string][2]string{"check": {"self", "parent"}, "sets": {"on", "off"}, "delf": {"junior", "adult"}} {
			if b[k] == nil {
				continue
			}
			x := jsStrOr(b[k], "")
			if x != v[0] && x != v[1] {
				errMsg(c, 400, "bad setting")
				return
			}
			o[k] = x
		}
		if b["check"] == nil && b["sets"] == nil && b["delf"] == nil {
			errMsg(c, 400, "bad setting")
			return
		}
		writeJ(exSettingsFile(kid), o)
		o["ok"] = true
		send(c, 200, o, nil)
		return
	}
	if p == "/api/ex/lessons" {
		lessonAPI(c, kid)
		return
	}
	if p == "/api/ex/essay" {
		essayGive(c, kid)
		return
	}
	if p == "/api/ex/open" {
		openGive(c, kid)
		return
	}
	if p == "/api/ex/summary" && m == "GET" {
		o := M{}
		for _, b := range books() {
			if b.Format != "ex1" || (!c.parent && !kidHasBook(kid, b.ID)) {
				continue
			}
			tests := exTests(b.ID)
			total, done, ready := 0, 0, 0
			for _, t := range tests {
				total += len(t.Spec)
				for id := range t.Spec {
					if r := exLoad(kid, b.ID, id); r != nil {
						if r.everClosed() {
							done++
						}
						if r.Ready {
							ready++
						}
					}
				}
			}
			o[b.ID] = M{"total": total, "done": done, "ready": ready}
			if ls := courseLessons(b.ID); ls != nil {
				n := 0
				for id := range lessonsDone(kid, b.ID) {
					if ls[id] {
						n++
					}
				}
				asM(o[b.ID])["lessons"], asM(o[b.ID])["lessonsDone"] = len(ls), n
			}
		}
		send(c, 200, o, nil)
		return
	}
	if p == "/api/ex" && m == "GET" {
		book := c.q.Get("book")
		tests := exTests(book)
		if tests == nil || (!c.parent && !kidHasBook(kid, book)) {
			errMsg(c, 404, "no such book")
			return
		}
		o := M{}
		for _, t := range tests {
			for id, s := range t.Spec {
				if r := exLoad(kid, book, id); r != nil || s.After != "" {
					o[id] = exView(kid, tests, t, id, book, r, c.parent, false)
				}
			}
		}
		a := M{"check": exChecker(kid), "ex": o}
		if l := exSets(book).list; len(l) > 0 && exSetsOn(kid) {
			sets := M{}
			for _, s := range l {
				sets[s.ID] = s.IDs
			}
			a["sets"], a["half"] = sets, exSetsHalf(kid, book)
		}
		send(c, 200, a, nil)
		return
	}
	if mt := reExSet.FindStringSubmatch(p); mt != nil {
		exSetAPI(c, kid, mt[1], mt[2])
		return
	}
	mt := reExPath.FindStringSubmatch(p)
	if mt == nil {
		errMsg(c, 404, "not found")
		return
	}
	book, id, act := mt[1], mt[2], mt[3]
	tests := exTests(book)
	t := exFind(tests, id)
	if t == nil || (!c.parent && !kidHasBook(kid, book)) {
		errMsg(c, 404, "no such exercise")
		return
	}
	spec, key := t.Spec[id], t.Key[id]
	r := exLoad(kid, book, id)
	reply := func() { send(c, 200, exView(kid, tests, t, id, book, r, c.parent, true), nil) }
	if m == "GET" && act == "" {
		reply()
		return
	}
	if act == "comment" {
		exComment(c, kid, r, reply)
		return
	}
	if spec.After != "" && !c.parent && !exLoad(kid, book, spec.After).everClosed() {
		errMsg(c, 403, "locked")
		return
	}
	if act == "self" && !c.parent && openLocked(kid, book, id, jsStrOr(c.body()["k"], ""), r) {
		errMsg(c, 403, "a parent has marked this answer")
		return
	}
	set, was := exSetOf(kid, book, id), r.everClosed()
	if set != nil && !c.parent && (act == "check" || act == "reveal") && !set.single(kid, book, r) {
		errMsg(c, 403, "The exercises of this set are checked together. Load the page again.")
		return
	}
	selfWas := map[string]float64{} // what the child had marked itself: "reveal" of a parent writes over it
	if r != nil {
		selfWas = maps.Clone(r.Self)
	}
	exWork{spec, key, r, exChecker(kid) == "parent",
		func() *ExRec { return exNew(book, id) },
		func(r *ExRec) {
			if set != nil && !was && (act == "check" || act == "reveal") {
				r.Set = set.ID
			}
			if c.parent && act == "reveal" {
				if m := asM(c.body()["self"]); m != nil {
					openMarkParent(kid, r, m, selfWas)
				}
			}
			if act == "redo" { // only here: a refused redo must not take the order to the AI away
				clearExQueue(kid, book, id)
			}
			exSave(kid, r)
			if c.parent && (act == "check" || act == "reveal") {
				seenAdd(kid, book+"|"+id)
			}
		},
		func(r *ExRec) M { return exView(kid, tests, t, id, book, r, c.parent, true) },
		func() []string { return exTagsOf(book, id) }}.do(c, act)
}

/* ---------- one change of one record (an exercise, or a part of a practice set: know.go) ---------- */

type exWork struct {
	spec *ExSpec
	key  [][]string
	r    *ExRec // nil = not started
	wait bool   // only a parent may mark
	new  func() *ExRec
	save func(*ExRec)
	view func(*ExRec) M
	tags func() []string // points of the exercise, kept at the first check (nil: none)
}

func (w exWork) do(c *Ctx, act string) {
	m, spec, key, r := c.method, w.spec, w.key, w.r
	reply := func() { send(c, 200, w.view(r), nil) }
	b := c.body()
	auto, selfs := hasAuto(key), spec.selfMax()
	conflict := func(msg string) { send(c, 409, M{"error": msg, "cur": w.view(r)}, nil) }
	// takeDraft copies the child's answers; a slot that is already right cannot change.
	takeDraft := func() {
		d, ok := b["draft"].(map[string]any)
		if !ok {
			return
		}
		n := M{}
		for k, v := range d {
			s, ok := v.(string)
			if !ok || !reExKey.MatchString(k) {
				continue
			}
			lim := 20000
			if i, err := strconv.Atoi(k); err == nil {
				if i < 1 || i > len(key) {
					continue
				}
				if key[i-1] != nil {
					if lim = 300; spec.tapOf(i) != nil {
						lim = 9000
					}
					if len(r.Rounds) > 0 {
						if x := r.Rounds[len(r.Rounds)-1].Res[k]; x.M >= x.Max {
							continue
						}
					}
				}
			}
			n[k] = u16slice(s, lim)
		}
		r.Draft = map[string]string{}
		for k, v := range n {
			r.Draft[k] = v.(string)
		}
	}
	filled := func() bool {
		for k, v := range r.Draft {
			if k != "note" && strings.TrimSpace(v) != "" {
				return true
			}
		}
		return false
	}
	if c.parent && r != nil && b["v"] != nil && r.V != int(jsNumOr0(b["v"])) { // the page of a parent says which state it shows
		conflict("changed on another device")
		return
	}

	if m == "PATCH" && act == "" {
		if !c.parent {
			errMsg(c, 403, "parent only")
			return
		}
		if r == nil {
			errMsg(c, 404, "nothing to change")
			return
		}
		slot := jsStrOr(b["slot"], "")
		n, err := strconv.Atoi(slot)
		if err != nil || n < 1 || n > len(key) || key[n-1] == nil || len(r.Rounds) == 0 {
			errMsg(c, 400, "bad slot")
			return
		}
		r.override(slot, truthy(b["right"]), key, spec, isoNow()) // A3: only this slot, the machine verdict is kept
		if len(r.Rounds) == 1 && r.Rounds[0].allRight() {
			r.close()
		}
		w.save(r)
		reply()
		return
	}
	if m == "PUT" && act == "" {
		if c.parent {
			errMsg(c, 403, "only the child can write answers")
			return
		}
		if r == nil {
			r = w.new()
		} else if r.V != int(jsNumOr0(b["v"])) {
			conflict("changed on another device")
			return
		}
		if r.State == "closed" {
			conflict("finished")
			return
		}
		takeDraft()
		if dk, ok := b["dk"].(bool); ok {
			r.Dk = dk
		}
		r.Ready = false
		w.save(r)
		reply()
		return
	}
	if m != "POST" || act == "" {
		errMsg(c, 405, "method not allowed")
		return
	}
	if r == nil {
		r = w.new()
	}
	if !c.parent && act != "self" && act != "redo" {
		if r.V != int(jsNumOr0(b["v"])) {
			conflict("changed on another device")
			return
		}
		if r.State == "closed" {
			conflict("finished")
			return
		}
		takeDraft()
		r.Sec = min(secMax, r.Sec+secOf(b["sec"]))
	}
	if r.State == "closed" && (act == "check" || act == "reveal" || act == "done") {
		conflict("finished")
		return
	}
	wait := !c.parent && w.wait
	switch act {
	case "check":
		if !auto {
			errMsg(c, 400, "nothing to mark")
			return
		}
		ans, any := r.nextAnswers(key, spec)
		right := []string{} // a parent: other ways of writing that are right too
		if c.parent {
			right = strList(b["right"])
		}
		for _, s := range right {
			if n, err := strconv.Atoi(s); err != nil || n < 1 || n > len(key) || key[n-1] == nil {
				errMsg(c, 400, "bad slot")
				return
			}
		}
		if len(r.Rounds) == 0 && !any {
			errMsg(c, 400, "Write at least one answer first.")
			return
		}
		if spec.say != nil && !c.parent { // not sure what it means: never counted as wrong, the child writes it more clearly
			for s, v := range ans {
				if n, _ := strconv.Atoi(s); spec.say(n, v) == "ask" {
					errMsg(c, 400, "The program is not sure how to read “"+string([]rune(v)[:min(40, len([]rune(v)))])+"”. Write it with brackets, for example (2x+3)/(4y). This check is not counted.")
					return
				}
			}
		}
		if wait {
			r.Ready = true
			break
		}
		r.check(ans, right, key, spec, w.tags)
	case "reveal":
		if auto && len(r.Rounds) == 0 {
			errMsg(c, 400, "Check your answers first.")
			return
		}
		if !auto && len(selfs) == 0 {
			errMsg(c, 400, "nothing to show")
			return
		}
		if !auto && !filled() {
			errMsg(c, 400, "Write at least one answer first.")
			return
		}
		if wait {
			r.Ready = true
			break
		}
		if m := asM(b["self"]); c.parent && m != nil {
			for k, v := range m {
				if x := jsNum(v); selfs[k] == 0 || v == nil || (x != 0 && x != 0.5 && x != 1) {
					errMsg(c, 400, "bad mark")
					return
				}
			}
			for k, v := range m {
				r.Self[k] = jsNum(v)
			}
		}
		r.close()
	case "done":
		if auto || len(selfs) > 0 {
			errMsg(c, 400, "check this exercise instead")
			return
		}
		r.close()
	case "self":
		if r.State != "closed" {
			errMsg(c, 400, "not finished")
			return
		}
		k := jsStrOr(b["k"], "")
		if _, ok := selfs[k]; !ok {
			errMsg(c, 400, "bad item")
			return
		}
		v := jsNum(b["m"])
		if b["m"] == nil {
			delete(r.Self, k)
		} else if v == 0 || v == 0.5 || v == 1 {
			r.Self[k] = v
		} else {
			errMsg(c, 400, "bad mark")
			return
		}
	case "redo":
		if r.V == 0 || (!c.parent && r.State != "closed") {
			errMsg(c, 400, "not finished")
			return
		}
		runs := trimExRuns(append(r.Runs, ExRun{isoNow(), r.State == "closed", r.Draft, r.Rounds, r.Self, r.Ov, r.score(key, spec), r.Sec, r.Comment}))
		v := r.V
		set := r.Set
		r = w.new()
		r.V, r.Runs, r.Set = v, runs, set
	}
	w.save(r)
	reply()
}

// trimExRuns keeps at most 10 archived runs while always preserving the first run that holds an actual marking.
func trimExRuns(runs []ExRun) []ExRun {
	n := len(runs) - 10
	if n <= 0 {
		return runs
	}
	firstIdx := 0
	for i, x := range runs {
		if len(x.Rounds) > 0 || (x.Closed && len(x.Self) > 0) {
			firstIdx = i
			break
		}
	}
	first := runs[firstIdx]
	rest := make([]ExRun, 0, len(runs)-1)
	rest = append(rest, runs[:firstIdx]...)
	rest = append(rest, runs[firstIdx+1:]...)
	dropN := len(rest) - 9
	was := false
	for _, x := range rest[:dropN] {
		was = was || x.Closed
	}
	out := append([]ExRun{first}, rest[dropN:]...)
	if len(out) > 1 {
		out[1].Closed = out[1].Closed || was
	}
	return out
}

func jsNumOr0(v any) float64 {
	f := jsNum(v)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

/* ---------- course media: private/media/<book>.json lists the only files that can be served ---------- */

type MediaItem struct {
	Path  [][]string `json:"path"` // below MEDIA_DIR; each folder name in its possible spellings (composed or decomposed accents)
	Local string     `json:"local"`
	Size  int64      `json:"size"`
	Need  []string   `json:"need"` // a correction: a child must have finished one of these exercises
	All   bool       `json:"all"`  // ... all of these exercises
	Of    string     `json:"of"`   // the book of these exercises, when it is another one
}

type mediaCache struct {
	mod  time.Time
	size int64
	list map[string]*MediaItem
}

var mediaLists = map[string]*mediaCache{}

// mediaList keeps the parsed list: a video asks for it again with every range request.
func mediaList(book string) map[string]*MediaItem {
	f := filepath.Join(PRIV, "media", book+".json")
	st, err := os.Stat(f)
	if err != nil {
		return nil
	}
	if c := mediaLists[book]; c != nil && c.mod.Equal(st.ModTime()) && c.size == st.Size() {
		return c.list
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return nil
	}
	l := map[string]*MediaItem{}
	if json.Unmarshal(b, &l) != nil {
		return nil
	}
	mediaLists[book] = &mediaCache{st.ModTime(), st.Size(), l}
	return l
}

var reMediaPath = regexp.MustCompile(`^/media/([A-Za-z0-9_-]{1,64})/([A-Za-z0-9_-]{1,80})$`)

// mediaFile returns the file for /media/<book>/<id>, or the HTTP status that refuses it.
func mediaFile(me *Sess, rel string) (string, int) {
	if me == nil {
		return "", 401
	}
	mt := reMediaPath.FindStringSubmatch(rel)
	if mt == nil {
		return "", 404
	}
	book, id := mt[1], mt[2]
	it := mediaList(book)[id]
	if it == nil {
		return "", 404
	}
	if me.Role != "parent" {
		if !kidHasBook(me.ID, book) {
			return "", 403
		}
		of, n := book, 0
		if it.Of != "" {
			of = it.Of
		}
		if !exSetsOpen(me.ID, of, it.Need) {
			return "", 403
		}
		for _, e := range it.Need {
			if exLoad(me.ID, of, e).everClosed() {
				n++
			}
		}
		if len(it.Need) > 0 && (n == 0 || (it.All && n < len(it.Need))) {
			return "", 403
		}
	}
	var f string
	if it.Local != "" {
		f = filepath.Join(PRIV, "media-files", filepath.Base(it.Local))
	} else {
		if MEDIA == "" {
			return "", 404
		}
		f = MEDIA
		for _, names := range it.Path {
			hit := ""
			for _, n := range names {
				if n == "" || n == "." || n == ".." || strings.ContainsAny(n, "/\\\x00") {
					continue
				}
				if _, err := os.Stat(filepath.Join(f, n)); err == nil {
					hit = n
					break
				}
			}
			if hit == "" {
				return "", 404
			}
			f = filepath.Join(f, hit)
		}
	}
	if st, err := os.Stat(f); err != nil || !st.Mode().IsRegular() || st.Size() != it.Size {
		return "", 404
	}
	return f, 200
}

// exPresent lists exercise IDs that have a saved JSON record for (kid, book), avoiding per-item os.Stat calls over SMB.
func exPresent(kid, book string) map[string]bool {
	have := map[string]bool{}
	for _, n := range listF(exDir(kid, book)) {
		if id, ok := strings.CutSuffix(n, ".json"); ok {
			have[id] = true
		}
	}
	return have
}

// resolveMediaPath resolves a MediaItem on disk without touching any global cache so checkMedia can run concurrently at startup.
func resolveMediaPath(it *MediaItem) (string, bool) {
	if it == nil {
		return "", false
	}
	var f string
	if it.Local != "" {
		f = filepath.Join(PRIV, "media-files", filepath.Base(it.Local))
	} else {
		if MEDIA == "" {
			return "", false
		}
		f = MEDIA
		for _, names := range it.Path {
			hit := ""
			for _, n := range names {
				if n == "" || n == "." || n == ".." || strings.ContainsAny(n, "/\\\x00") {
					continue
				}
				if _, err := os.Stat(filepath.Join(f, n)); err == nil {
					hit = n
					break
				}
			}
			if hit == "" {
				return "", false
			}
			f = filepath.Join(f, hit)
		}
	}
	if st, err := os.Stat(f); err != nil || !st.Mode().IsRegular() || st.Size() != it.Size {
		return "", false
	}
	return f, true
}

// checkMedia reports at start-up which listed files are missing, so a wrong mount is visible in the container log.
// It is lock-free and never touches global mediaLists so it is safe to run in a background goroutine.
func checkMedia() []string {
	bad := []string{}
	fs, _ := filepath.Glob(filepath.Join(PRIV, "media", "*.json"))
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		list := map[string]*MediaItem{}
		if json.Unmarshal(b, &list) != nil {
			continue
		}
		book := strings.TrimSuffix(filepath.Base(f), ".json")
		for id, it := range list {
			if _, ok := resolveMediaPath(it); !ok {
				bad = append(bad, book+"/"+id)
			}
		}
	}
	sort.Strings(bad)
	return bad
}
