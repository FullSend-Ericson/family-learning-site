// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Family exam server (Go port of app/server.js + app/math.js). Standard library only.
   public/books/<id>      one folder per book: meta.json, book.js, audio, pictures (no answers)
   private/keys/<id>.json the answer key of each book, served only to a signed-in parent
   data/                  accounts and attempts, one JSON file per attempt
   MEDIA_DIR (optional)   read-only course media; /media/<book>/<id> serves only what private/media/<book>.json lists
   COOKIE_NAME, BANNER    for a second (test) instance: its own sign-in cookie and a line shown on every page
   The HTTP API and every file format are identical to the Node version, so the same public/, private/
   and data/ folders work with either server. */

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ROOT, PUB, PRIV, DATA, MEDIA string
	USERS, SESS                  string
	mu                           sync.Mutex // the Node server was single-threaded: every API call runs under this lock
	users                        *Users
	sessions                     map[string]*Sess
	fails                        = map[string]*failRec{}
	errTooLarge                  = errors.New("too large")
)

const DAY = int64(86400000)

type failRec struct {
	n        int
	inflight int
	until    int64
}
type Pin struct {
	Salt string `json:"salt"`
	Hash string `json:"hash"`
}
type Kid struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Salt  string          `json:"salt"`
	Hash  string          `json:"hash"`
	Books *[]string       `json:"books,omitempty"`
	Math  map[string]bool `json:"math,omitempty"` // maths books a parent opened or closed, see mathaccess.go
	Lang  string          `json:"lang,omitempty"` // buttons and explanations: both (French and English), fr, en; not there = nothing chosen
}
type Users struct {
	Parent *Pin   `json:"parent"`
	Kids   []*Kid `json:"kids"`
	Lang   string `json:"lang,omitempty"`
}
type Sess struct {
	Role string `json:"role"`
	ID   string `json:"id"`
	Exp  int64  `json:"exp"`
}

func nowMs() int64   { return time.Now().UnixMilli() }
func isoNow() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") }
func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func readAny(f string) any {
	b, err := os.ReadFile(f)
	if err != nil {
		return nil
	}
	v, err := decodeAny(b)
	if err != nil {
		return nil
	}
	return v
}

func saveUsers() { writeJ(USERS, users) }
func saveSess()  { writeJ(SESS, sessions) }

func hashPin(pin, salt string) string {
	return hex.EncodeToString(scryptKey(pin, []byte(salt), 16384, 8, 1, 32))
}
func mkPin(pin string) (string, string) {
	salt := randHex(12)
	return salt, hashPin(pin, salt)
}
func okPin(salt, hash, pin string) bool {
	a, _ := hex.DecodeString(hashPin(pin, salt))
	b, err := hex.DecodeString(hash)
	if err != nil {
		return false
	}
	return len(a) == len(b) && subtle.ConstantTimeCompare(a, b) == 1
}

var (
	reValidID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	COOKIE    = cookieName()
	reSid     = regexp.MustCompile(`(?:^|;\s*)` + COOKIE + `=([a-f0-9]{64})`)
	reKidPath = regexp.MustCompile(`^/api/kids/([A-Za-z0-9_-]+)$`)
	reReview  = regexp.MustCompile(`^/api/review/([A-Za-z0-9_-]+)$`)
	reAttempt = regexp.MustCompile(`^/api/attempts/([A-Za-z0-9_-]+)$`)
	reBookRef = regexp.MustCompile(`^[\w-]+$`)
	reDraftK  = regexp.MustCompile(`^[RL]\d{1,2}$`)
	reCover   = regexp.MustCompile(`(?i)^[\w.-]+\.(jpe?g|png|webp)$`)
)

func cookieName() string {
	if v := os.Getenv("COOKIE_NAME"); regexp.MustCompile(`^[a-z]{1,20}$`).MatchString(v) {
		return v
	}
	return "sid"
}

func validPin(v any) bool   { s, ok := v.(string); return ok && u16len(s) >= 4 && u16len(s) <= 32 }
func validID(s string) bool { return reValidID.MatchString(s) }
func validName(v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	n := u16len(jsTrim(s))
	return n >= 1 && n <= 40
}

func findKid(id string) *Kid {
	for _, k := range users.Kids {
		if k.ID == id {
			return k
		}
	}
	return nil
}

/* ---------- request context ---------- */

type rw struct {
	http.ResponseWriter
	wrote bool
}

func (x *rw) WriteHeader(c int)           { x.wrote = true; x.ResponseWriter.WriteHeader(c) }
func (x *rw) Write(b []byte) (int, error) { x.wrote = true; return x.ResponseWriter.Write(b) }

type Ctx struct {
	w        *rw
	r        *http.Request
	path     string
	method   string
	q        url.Values
	me       *Sess
	token    string
	parent   bool
	raw      []byte
	tooLarge bool
	after    func() // file streaming, run after the lock is released
}

var gzipPool = sync.Pool{
	New: func() any {
		w, _ := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
		return w
	},
}

func wantsGzip(r *http.Request) bool {
	return r != nil && r.Method == "GET" && r.Header.Get("Range") == "" && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
}

func gzipBytes(b []byte) ([]byte, bool) {
	var buf bytes.Buffer
	gw := gzipPool.Get().(*gzip.Writer)
	gw.Reset(&buf)
	_, werr := gw.Write(b)
	cerr := gw.Close()
	gzipPool.Put(gw)
	if werr != nil || cerr != nil || buf.Len() >= len(b) {
		return nil, false
	}
	return buf.Bytes(), true
}

func send(c *Ctx, code int, obj any, head map[string]string) {
	b := toJSON(obj)
	h := c.w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	for k, v := range head {
		h.Set(k, v)
	}
	if len(b) >= 512 && wantsGzip(c.r) {
		if gz, ok := gzipBytes(b); ok {
			h.Set("Content-Encoding", "gzip")
			h.Set("Vary", "Accept-Encoding")
			h.Set("Content-Length", strconv.Itoa(len(gz)))
			c.w.WriteHeader(code)
			c.w.Write(gz)
			return
		}
	}
	h.Set("Content-Length", strconv.Itoa(len(b)))
	c.w.WriteHeader(code)
	c.w.Write(b)
}

func errMsg(c *Ctx, code int, msg string) { send(c, code, M{"error": msg}, nil) }

type badReqErr struct{ err error }

func (e badReqErr) Error() string { return e.err.Error() }

// withUnlocked releases mu around CPU-heavy scrypt calls and always re-locks before returning.
func withUnlocked(fn func()) {
	mu.Unlock()
	defer mu.Lock()
	fn()
}

func revokeSessions(role, id, keepTok string) {
	changed := false
	for tok, s := range sessions {
		if tok == keepTok {
			continue
		}
		if s.Role == role && (id == "" || s.ID == id) {
			delete(sessions, tok)
			changed = true
		}
	}
	if changed {
		saveSess()
	}
}

func pruneFails(now int64) {
	if len(fails) < 200 {
		return
	}
	for k, v := range fails {
		if v.until <= now && v.n == 0 && v.inflight == 0 {
			delete(fails, k)
		}
	}
	if len(fails) >= 1000 {
		for k, v := range fails {
			if v.inflight > 0 || v.until > now || k == "parent" || findKid(k) != nil {
				continue
			}
			delete(fails, k)
			if len(fails) < 500 {
				break
			}
		}
	}
}

// body mirrors body(req): JSON object, {} when empty, 400 on bad JSON, 413 over 4 MB.
func (c *Ctx) body() M {
	if c.tooLarge || len(c.raw) > 4e6 {
		panic(errTooLarge)
	}
	if len(c.raw) == 0 {
		return M{}
	}
	v, err := decodeAny(c.raw)
	if err != nil {
		panic(badReqErr{err})
	}
	if m := asM(v); m != nil {
		return m
	}
	return M{}
}

// bigBody is body() with another limit.
func (c *Ctx) bigBody(max int) M {
	v, err := decodeAny(c.rawBody(max))
	if err != nil {
		panic(badReqErr{err})
	}
	return asM(v)
}

func (c *Ctx) rawBody(max int) []byte {
	if c.tooLarge || len(c.raw) > max {
		panic(errTooLarge)
	}
	return c.raw
}

// stream sends a file after the API lock is released.
func (c *Ctx) stream(f string, head map[string]string, withLen bool) {
	c.after = func() {
		fh, err := openF(f)
		if err != nil {
			errMsg(c, 404, "not found")
			return
		}
		defer fh.Close()
		h := c.w.Header()
		for k, v := range head {
			h.Set(k, v)
		}
		if withLen {
			if n, err := fh.Seek(0, io.SeekEnd); err == nil {
				h.Set("Content-Length", strconv.FormatInt(n, 10))
			}
			fh.Seek(0, io.SeekStart)
		}
		c.w.WriteHeader(200)
		io.Copy(c.w, fh)
	}
}

func who(r *http.Request) (*Sess, string) {
	m := reSid.FindStringSubmatch(strings.Join(r.Header.Values("Cookie"), "; "))
	if m == nil {
		return nil, ""
	}
	s := sessions[m[1]]
	if s == nil {
		return nil, ""
	}
	if s.Exp < nowMs() {
		delete(sessions, m[1])
		saveSess()
		return nil, ""
	}
	if s.Role == "kid" && findKid(s.ID) == nil {
		delete(sessions, m[1])
		saveSess()
		return nil, ""
	}
	return s, m[1]
}

func login(role, id string) string {
	token := randHex(32)
	kid := role == "kid"
	for t, s := range sessions {
		if s.Exp < nowMs() {
			delete(sessions, t)
		}
	}
	life := DAY / 2
	if kid {
		life = 90 * DAY
	}
	sessions[token] = &Sess{Role: role, ID: id, Exp: nowMs() + life}
	saveSess()
	c := COOKIE + "=" + token + "; HttpOnly; SameSite=Lax; Path=/"
	if kid {
		c += "; Max-Age=" + strconv.Itoa(90*86400)
	}
	return c
}

/* ---------- books ---------- */

type BookInfo struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Tests   []any   `json:"tests"`
	Order   float64 `json:"order"`
	Papers  any     `json:"papers,omitempty"`
	Parts   any     `json:"parts,omitempty"`
	RLabel  string  `json:"rLabel,omitempty"`
	RMin    float64 `json:"rMin,omitempty"`
	Subject string  `json:"subject,omitempty"`
	Exam    string  `json:"exam,omitempty"`
	Kind    string  `json:"kind,omitempty"`
	Series  string  `json:"series,omitempty"`
	Tags    any     `json:"tags,omitempty"`
	Cover   string  `json:"cover,omitempty"`
	Format  string  `json:"format,omitempty"`
	Course  bool    `json:"course,omitempty"`
	Uses    string  `json:"uses,omitempty"`
}

func optStr(v any) string {
	if truthy(v) {
		return jsStr(v)
	}
	return ""
}

type metaCacheEntry struct {
	mod  time.Time
	size int64
	info *BookInfo
}

var (
	booksMu       sync.Mutex
	bookMetaCache = map[string]*metaCacheEntry{}
)

func loadBookMeta(id string) *BookInfo {
	mf := filepath.Join(PUB, "books", id, "meta.json")
	st, err := os.Stat(mf)
	if err != nil {
		return nil
	}
	booksMu.Lock()
	if c := bookMetaCache[mf]; c != nil && c.mod.Equal(st.ModTime()) && c.size == st.Size() {
		booksMu.Unlock()
		return c.info
	}
	booksMu.Unlock()
	m := asM(readAny(mf))
	if m == nil {
		return nil
	}
	if s, ok := m["id"].(string); !ok || s != id {
		return nil
	}
	b := &BookInfo{ID: id, Title: jsStrOr(m["title"], id), Order: orNum(m["order"], 99)}
	if a, ok := m["tests"].([]any); ok {
		b.Tests = a
	} else {
		n := math.Floor(orNum(m["tests"], 4))
		if n < 0 || math.IsNaN(n) {
			n = 0
		}
		if n > 10000 {
			n = 10000
		}
		b.Tests = make([]any, int(n))
		for i := range b.Tests {
			b.Tests[i] = i + 1
		}
	}
	if a, ok := m["papers"].([]any); ok {
		b.Papers = a
	}
	if a, ok := m["parts"].([]any); ok {
		b.Parts = a
	}
	b.RLabel = optStr(m["rLabel"])
	if f := orNum(m["rMin"], 0); !math.IsInf(f, 0) {
		b.RMin = f
	}
	b.Subject, b.Exam, b.Kind, b.Series = optStr(m["subject"]), optStr(m["exam"]), optStr(m["kind"]), optStr(m["series"])
	b.Format, b.Uses = optStr(m["format"]), optStr(m["uses"])
	b.Course = truthy(m["course"])
	if a, ok := m["tags"].([]any); ok {
		t := make([]string, len(a))
		for i, x := range a {
			t[i] = jsStr(x)
		}
		b.Tags = t
	}
	if truthy(m["cover"]) && reCover.MatchString(jsStr(m["cover"])) {
		b.Cover = jsStr(m["cover"])
	}
	booksMu.Lock()
	bookMetaCache[mf] = &metaCacheEntry{mod: st.ModTime(), size: st.Size(), info: b}
	booksMu.Unlock()
	return b
}

func books() []*BookInfo {
	ents, _ := os.ReadDir(filepath.Join(PUB, "books"))
	o := []*BookInfo{}
	for _, e := range ents {
		if b := loadBookMeta(e.Name()); b != nil {
			o = append(o, b)
		}
	}
	sort.SliceStable(o, func(i, j int) bool {
		if o[i].Order != o[j].Order {
			return o[i].Order < o[j].Order
		}
		return localeLess(o[i].Title, o[j].Title)
	})
	return o
}

func validPaper(book string, test any) bool {
	for _, b := range books() {
		if b.ID == book {
			for _, t := range b.Tests {
				if jsEq(t, test) {
					return true
				}
			}
			return false
		}
	}
	return false
}

/* ---------- attempts ---------- */

func bk(a M) string {
	if truthy(a["book"]) {
		return jsStr(a["book"])
	}
	return "p1"
}
func kidDir(id string) string { return filepath.Join(DATA, "kids", id) }
func revFile(kid, id string) string {
	return filepath.Join(kidDir(kid), "reviews", id+".pdf")
}

func listAttempts(kid string) []M {
	o := []M{}
	for _, n := range listF(kidDir(kid)) {
		if !strings.HasSuffix(n, ".json") {
			continue
		}
		if m := asM(recAny(filepath.Join(kidDir(kid), n))); m != nil {
			o = append(o, m)
		}
	}
	return o
}

func blankShape(id, book string, test any, now string) M {
	return M{"id": id, "book": book, "test": test, "createdAt": now, "updatedAt": now, "v": 0,
		"draft": M{"R": M{}, "L": M{}}, "rounds": M{"R": A{}, "L": A{}}, "revealed": M{"R": false, "L": false},
		"overrides": M{}, "w": M{"p1": "", "p2": "", "q": "2"}, "marks": M{"w": nil, "s": nil}, "timer": M{"R": 0, "L": 0, "W": 0}}
}

func newestPerTest(list []M) []M {
	best := map[string]M{}
	order := []string{}
	for _, a := range list {
		if truthy(a["deleted"]) {
			continue
		}
		k := bk(a) + "|" + jsStr(a["test"])
		cur, ok := best[k]
		if !ok {
			order = append(order, k)
		}
		if !ok || jsStr(a["createdAt"]) > jsStr(cur["createdAt"]) {
			best[k] = a
		}
	}
	o := make([]M, 0, len(order))
	for _, k := range order {
		o = append(o, best[k])
	}
	return o
}

func isNewest(kid, id string) bool {
	for _, x := range newestPerTest(listAttempts(kid)) {
		if jsEq(x["id"], id) {
			return true
		}
	}
	return false
}

func kidCanSee(kid string, a M) bool {
	r := asM(a["review"])
	if r == nil || truthy(a["deleted"]) || !truthy(r["rel"]) {
		return false
	}
	return truthy(r["grant"]) || isNewest(kid, jsStr(a["id"]))
}

func cleanDraft(d any) M {
	o := M{}
	for k, v := range asM(d) {
		if s, ok := v.(string); ok && reDraftK.MatchString(k) {
			o[k] = u16slice(s, 300)
		}
	}
	return o
}

func headerName(c *Ctx, h, def string) string {
	v := c.r.Header.Get(h)
	if v == "" {
		return def
	}
	d, err := decodeURIComponent(v)
	if err != nil || d == "" {
		return def
	}
	return d
}

/* ---------- API ---------- */

func api(c *Ctx) {
	p, m := c.path, c.method
	c.me, c.token = who(c.r)
	me := c.me

	if p == "/api/me" && m == "GET" {
		var user any
		if me != nil {
			u := M{"role": me.Role, "id": me.ID}
			if me.Role == "kid" {
				if k := findKid(me.ID); k != nil {
					u["name"] = k.Name
					if k.Lang != "" {
						u["lang"] = k.Lang
					}
				}
			} else {
				u["name"] = "Parent"
			}
			if me.Role == "parent" {
				l := users.Lang
				if l == "" {
					l = "both"
				}
				u["lang"] = l
			}
			user = u
		}
		people := []M{}
		for _, k := range users.Kids {
			people = append(people, M{"id": k.ID, "name": k.Name})
		}
		o := M{"setup": users.Parent == nil, "user": user, "people": people}
		if v := os.Getenv("BANNER"); v != "" {
			o["banner"] = v
		}
		send(c, 200, o, nil)
		return
	}
	/* a child sees only the books the parent picked for them (no list = every book) */
	if p == "/api/books" && m == "GET" {
		if me == nil { // the names of hidden books are not for everybody on the network
			errMsg(c, 401, "sign in first")
			return
		}
		all := books()
		if me != nil && me.Role == "kid" {
			if k := findKid(me.ID); k != nil && k.Books != nil {
				f := []*BookInfo{}
				for _, b := range all {
					for _, id := range *k.Books {
						if id == b.ID {
							f = append(f, b)
							break
						}
					}
				}
				if len(f) > 0 || k.Books != nil {
					send(c, 200, f, nil)
					return
				}
			}
		}
		send(c, 200, all, nil)
		return
	}
	if p == "/api/setup" && m == "POST" {
		if users.Parent != nil {
			errMsg(c, 409, "already set up")
			return
		}
		b := c.body()
		if !validPin(b["pin"]) {
			errMsg(c, 400, "PIN must be at least 4 characters")
			return
		}
		pinStr := b["pin"].(string)
		var s, h string
		withUnlocked(func() { s, h = mkPin(pinStr) })
		if users.Parent != nil {
			errMsg(c, 409, "already set up")
			return
		}
		users.Parent = &Pin{s, h}
		saveUsers()
		send(c, 200, M{"ok": true}, map[string]string{"Set-Cookie": login("parent", "parent")})
		return
	}
	if p == "/api/login" && m == "POST" {
		b := c.body()
		w := jsStrOr(b["who"], "")
		var salt, hash string
		found := false
		if w == "parent" {
			if users.Parent != nil {
				salt, hash, found = users.Parent.Salt, users.Parent.Hash, true
			}
		} else if k := findKid(w); k != nil {
			salt, hash, found = k.Salt, k.Hash, true
		}
		fk := w
		if w != "parent" && !found {
			fk = "_unknown"
		}
		now := nowMs()
		pruneFails(now)
		f := fails[fk]
		if f == nil {
			f = &failRec{}
		}
		if f.until > now || f.n+f.inflight >= 5 {
			errMsg(c, 429, "Too many wrong PINs. Wait a minute and try again.")
			return
		}
		pin, isStr := b["pin"].(string)
		matched := false
		f.inflight++
		fails[fk] = f
		if found && isStr {
			withUnlocked(func() { matched = okPin(salt, hash, pin) })
		}
		f.inflight--
		if !matched {
			f.n++
			if f.n >= 5 {
				f.until = nowMs() + 60000
				f.n = 0
			}
			fails[fk] = f
			errMsg(c, 401, "That PIN is not right.")
			return
		}
		if fails[fk] == f && f.inflight == 0 {
			delete(fails, fk)
		} else if fails[fk] == f {
			f.n = 0
		}
		role := "kid"
		if w == "parent" {
			role = "parent"
		}
		send(c, 200, M{"ok": true}, map[string]string{"Set-Cookie": login(role, w)})
		return
	}
	if p == "/api/logout" && m == "POST" {
		if me != nil {
			delete(sessions, c.token)
			saveSess()
		}
		send(c, 200, M{"ok": true}, map[string]string{"Set-Cookie": COOKIE + "=; HttpOnly; SameSite=Lax; Path=/; Max-Age=0"})
		return
	}
	if p == "/api/agent/jobs" || p == "/api/agent/photo" || p == "/api/agent/result" || p == "/api/agent/explain" || p == "/api/agent/lesson" || p == "/api/agent/essay" || p == "/api/agent/open" || p == "/api/agent/page" || p == "/api/agent/state" {
		agentAPI(c)
		return
	}
	if me == nil {
		errMsg(c, 401, "sign in first")
		return
	}
	parent := me.Role == "parent"
	c.parent = parent
	if strings.HasPrefix(p, "/api/math/") {
		mathAPI(c)
		return
	}
	if p == "/api/ex" || strings.HasPrefix(p, "/api/ex/") {
		exAPI(c)
		return
	}
	if p == "/api/keychanges" || p == "/api/keychanges/keep" || p == "/api/keychanges/remark" {
		keychangesRoutes(c)
		return
	}
	if strings.HasPrefix(p, "/api/agent/") {
		agentAdmin(c)
		return
	}
	if statsRoutes(c) {
		return
	}
	if againRoutes(c) {
		return
	}
	if origRoutes(c) {
		return
	}
	if p == "/api/report" || p == "/api/report/first" || p == "/api/time" || p == "/api/goals" || p == "/api/home" || p == "/api/tasks" || p == "/api/phrases" {
		reportAPI(c)
		return
	}
	if strings.HasPrefix(p, "/api/know") || strings.HasPrefix(p, "/api/retry") {
		knowAPI(c)
		return
	}
	if p == "/api/key" && m == "GET" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		id := c.q.Get("book")
		if id == "" {
			id = "p1"
		}
		if !validID(id) {
			errMsg(c, 404, "not found")
			return
		}
		f := filepath.Join(PRIV, "keys", id+".json")
		if _, err := os.Stat(f); err != nil {
			errMsg(c, 404, "no key for this book")
			return
		}
		c.stream(f, map[string]string{"Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store"}, false)
		return
	}
	if p == "/api/prefs" && m == "PATCH" {
		b := c.body()
		l, _ := b["lang"].(string)
		if !parent { // a child chooses for itself, among the languages its pages have (no Chinese, D-061)
			k := (*Kid)(nil)
			if me != nil && me.Role == "kid" {
				k = findKid(me.ID)
			}
			if k == nil {
				errMsg(c, 403, "sign in first")
				return
			}
			if l != "both" && l != "fr" && l != "en" {
				errMsg(c, 400, "bad language")
				return
			}
			k.Lang = l
			saveUsers()
			send(c, 200, M{"ok": true}, nil)
			return
		}
		if l != "both" && l != "en" && l != "zh" {
			errMsg(c, 400, "bad language")
			return
		}
		users.Lang = l
		saveUsers()
		send(c, 200, M{"ok": true}, nil)
		return
	}
	if p == "/api/parent" && m == "PATCH" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		b := c.body()
		if !validPin(b["pin"]) {
			errMsg(c, 400, "PIN must be at least 4 characters")
			return
		}
		pinStr := b["pin"].(string)
		var s, h string
		withUnlocked(func() { s, h = mkPin(pinStr) })
		users.Parent = &Pin{s, h}
		saveUsers()
		revokeSessions("parent", "parent", c.token)
		send(c, 200, M{"ok": true}, nil)
		return
	}
	kidOut := func(k *Kid) M {
		var bl any
		if k.Books != nil {
			bl = *k.Books
		}
		return M{"id": k.ID, "name": k.Name, "books": bl, "math": mathRights(k)}
	}
	if p == "/api/kids" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		if m == "GET" {
			o := []M{}
			for _, k := range users.Kids {
				o = append(o, kidOut(k))
			}
			send(c, 200, o, nil)
			return
		}
		if m == "POST" {
			b := c.body()
			if !validName(b["name"]) || !validPin(b["pin"]) {
				errMsg(c, 400, "Enter a name and a PIN of at least 4 characters.")
				return
			}
			pinStr := b["pin"].(string)
			var s, h string
			withUnlocked(func() { s, h = mkPin(pinStr) })
			k := &Kid{ID: "k" + randHex(5), Name: jsTrim(b["name"].(string)), Salt: s, Hash: h}
			users.Kids = append(users.Kids, k)
			saveUsers()
			send(c, 200, M{"id": k.ID, "name": k.Name}, nil)
			return
		}
	}
	if mt := reKidPath.FindStringSubmatch(p); mt != nil {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		k := findKid(mt[1])
		if k == nil {
			errMsg(c, 404, "not found")
			return
		}
		if m == "PATCH" {
			b := c.body()
			name, hasName := b["name"]
			if hasName && name != nil && !validName(name) {
				errMsg(c, 400, "Enter a name.")
				return
			}
			if truthy(b["pin"]) && !validPin(b["pin"]) {
				errMsg(c, 400, "PIN must be at least 4 characters")
				return
			}
			bv, hasBooks := b["books"]
			var newBooks *[]string
			if hasBooks && bv != nil {
				a, ok := bv.([]any)
				if !ok {
					errMsg(c, 400, "bad books")
					return
				}
				l := []string{}
				for _, x := range a {
					if s := jsStr(x); reBookRef.MatchString(s) {
						l = append(l, s)
					}
					if len(l) >= 500 {
						break
					}
				}
				newBooks = &l
			}
			oldMath := k.Math
			var newMath map[string]bool
			hasMath := false
			if mv, ok := b["math"]; ok {
				if !mathRightsSet(k, mv) {
					errMsg(c, 400, "bad books")
					return
				}
				newMath, hasMath = k.Math, true
				k.Math = oldMath
			}
			var pinSalt, pinHash string
			setPin := false
			if truthy(b["pin"]) {
				pinStr := b["pin"].(string)
				withUnlocked(func() { pinSalt, pinHash = mkPin(pinStr) })
				if k = findKid(mt[1]); k == nil {
					errMsg(c, 404, "not found")
					return
				}
				setPin = true
			}
			if hasName && name != nil {
				k.Name = jsTrim(name.(string))
			}
			if hasMath {
				k.Math = newMath
			}
			if setPin {
				k.Salt, k.Hash = pinSalt, pinHash
				revokeSessions("kid", k.ID, "")
			}
			if hasBooks {
				k.Books = newBooks
			}
			saveUsers()
			send(c, 200, kidOut(k), nil)
			return
		}
		if m == "DELETE" {
			o := users.Kids[:0]
			for _, x := range users.Kids {
				if x != k {
					o = append(o, x)
				}
			}
			users.Kids = o
			saveUsers()
			send(c, 200, M{"ok": true}, nil)
			return
		}
	}
	if p == "/api/reviews" && m == "GET" {
		if parent {
			errMsg(c, 403, "children only")
			return
		}
		o := []M{}
		for _, a := range listAttempts(me.ID) {
			r := asM(a["review"])
			if r == nil || !truthy(r["rel"]) || truthy(a["deleted"]) {
				continue
			}
			o = append(o, M{"id": a["id"], "book": bk(a), "test": a["test"], "createdAt": a["createdAt"], "at": r["at"],
				"open": kidCanSee(me.ID, a), "req": truthy(r["req"])})
		}
		send(c, 200, o, nil)
		return
	}
	if mr := reReview.FindStringSubmatch(p); mr != nil {
		reviewAPI(c, mr[1])
		return
	}
	if p == "/api/attempts" && m == "GET" {
		if parent {
			kid := c.q.Get("kid")
			if findKid(kid) == nil {
				errMsg(c, 404, "no such child")
				return
			}
			send(c, 200, listAttempts(kid), nil)
			return
		}
		send(c, 200, newestPerTest(listAttempts(me.ID)), nil)
		return
	}
	if mt := reAttempt.FindStringSubmatch(p); mt != nil && m == "PUT" {
		attemptPut(c, mt[1])
		return
	}
	errMsg(c, 404, "not found")
}

func reviewAPI(c *Ctx, id string) {
	m, parent := c.method, c.parent
	kid := c.me.ID
	if parent {
		kid = c.q.Get("kid")
	}
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	f := filepath.Join(kidDir(kid), id+".json")
	cur := readDoc(f)
	if cur == nil || truthy(cur["deleted"]) {
		errMsg(c, 404, "no such attempt")
		return
	}
	now := isoNow()
	save := func() {
		cur["v"] = jnum(orNum(cur["v"], 0) + 1)
		cur["updatedAt"] = now
		writeJ(f, cur)
	}
	rf := revFile(kid, id)
	switch m {
	case "GET":
		rv := asM(cur["review"])
		if !truthy(cur["review"]) || !hasF(rf) {
			errMsg(c, 404, "no review")
			return
		}
		if !parent && !kidCanSee(kid, cur) {
			errMsg(c, 403, "Ask a parent to open this report.")
			return
		}
		c.stream(rf, map[string]string{"Content-Type": "application/pdf", "Cache-Control": "no-store",
			"Content-Disposition": "inline; filename*=UTF-8''" + encodeURIComponent(jsStrOr(rv["name"], "review.pdf"))}, true)
	case "PUT":
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		buf := c.rawBody(40e6)
		if len(buf) < 5 || string(buf[:5]) != "%PDF-" {
			errMsg(c, 400, "Choose a PDF file.")
			return
		}
		keep(rf, buf)
		name := headerName(c, "X-Name", "review.pdf")
		old := asM(cur["review"])
		rel := true
		if truthy(cur["review"]) {
			rel = truthy(old["rel"])
		}
		cur["review"] = M{"name": u16slice(name, 120), "size": len(buf), "at": now, "rel": rel, "grant": truthy(old["grant"]), "req": false}
		save()
		send(c, 200, cur, nil)
	case "DELETE":
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		delete(cur, "review")
		save()
		drop(rf) // last: broken off here, a file is left that nobody sees, not a record without its file
		send(c, 200, cur, nil)
	case "PATCH":
		rv := asM(cur["review"])
		if !truthy(cur["review"]) || rv == nil {
			errMsg(c, 404, "no review")
			return
		}
		b := c.body()
		if parent {
			if v, ok := b["rel"]; ok {
				rv["rel"] = truthy(v)
			}
			if v, ok := b["grant"]; ok {
				rv["grant"] = truthy(v)
				rv["req"] = false
			}
			save()
			send(c, 200, cur, nil)
			return
		}
		if bv, ok := b["req"].(bool); ok && bv && truthy(rv["rel"]) && !kidCanSee(kid, cur) {
			rv["req"] = true
			save()
		}
		send(c, 200, M{"ok": true}, nil)
	default:
		errMsg(c, 405, "method not allowed")
	}
}

func attemptPut(c *Ctx, id string) {
	parent := c.parent
	b := c.body()
	kid := c.me.ID
	if parent {
		kid = c.q.Get("kid")
	}
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	f := filepath.Join(kidDir(kid), id+".json")
	cur := readDoc(f)
	now := isoNow()
	if parent {
		if !validPaper(bk(b), b["test"]) {
			errMsg(c, 400, "bad attempt")
			return
		}
		if cur != nil && (bk(cur) != bk(b) || !jsEq(cur["test"], b["test"])) {
			errMsg(c, 409, "attempt belongs to another paper")
			return
		}
		a := M{}
		for k, v := range b {
			a[k] = v
		}
		prevV := 0.0
		if cur != nil {
			prevV = orNum(cur["v"], 0)
		}
		a["id"], a["v"], a["updatedAt"] = id, jnum(prevV+1), now
		delete(a, "review")
		had := cur != nil && truthy(cur["review"])
		if had && !truthy(b["deleted"]) {
			a["review"] = cur["review"]
		}
		writeJ(f, a)
		if had && truthy(b["deleted"]) {
			drop(revFile(kid, id))
		}
		send(c, 200, a, nil)
		return
	}
	/* a child can only change their own answers and essays */
	a := cur
	if a == nil {
		if !kidHasBook(kid, bk(b)) {
			errMsg(c, 403, "book not open")
			return
		}
		if !validPaper(bk(b), b["test"]) {
			errMsg(c, 400, "bad attempt")
			return
		}
		for _, x := range listAttempts(kid) {
			if jsEq(x["test"], b["test"]) && bk(x) == bk(b) && !truthy(x["deleted"]) {
				errMsg(c, 409, "an attempt already exists")
				return
			}
		}
		a = blankShape(id, bk(b), b["test"], now)
	}
	if truthy(a["deleted"]) {
		errMsg(c, 409, "deleted")
		return
	}
	if cur != nil && !isNewest(kid, id) {
		errMsg(c, 409, "not the current attempt")
		return
	}
	rounds, revealed := asM(a["rounds"]), asM(a["revealed"])
	draft := asM(a["draft"])
	if draft == nil {
		draft = M{}
		a["draft"] = draft
	}
	bd := asM(b["draft"])
	for _, s := range []string{"R", "L"} {
		if len(asA(rounds[s])) < 2 && !truthy(revealed[s]) {
			draft[s] = cleanDraft(bd[s])
		}
	}
	if isObject(b["w"]) {
		w := asM(b["w"])
		a["w"] = M{"p1": u16slice(jsStrOr(w["p1"], ""), 20000), "p2": u16slice(jsStrOr(w["p2"], ""), 20000), "q": u16slice(jsStrOr(w["q"], "2"), 3)}
	}
	if isObject(b["timer"]) {
		t := asM(b["timer"])
		a["timer"] = M{"R": jnum(orNum(t["R"], 0)), "L": jnum(orNum(t["L"], 0)), "W": jnum(orNum(t["W"], 0))}
	}
	a["v"] = jnum(orNum(a["v"], 0) + 1)
	a["updatedAt"] = now
	writeJ(f, a)
	send(c, 200, a, nil)
}

/* ---------- HTTP ---------- */

var MIME = map[string]string{".pdf": "application/pdf", ".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp", ".json": "application/json; charset=utf-8",
	".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".mp4": "video/mp4", ".vtt": "text/vtt; charset=utf-8", ".txt": "text/plain; charset=utf-8",
	".woff2": "font/woff2", ".woff": "font/woff", ".ttf": "font/ttf", ".svg": "image/svg+xml", ".css": "text/css; charset=utf-8"}
var longCache = map[string]bool{".mp3": true, ".png": true, ".woff2": true, ".woff": true, ".ttf": true, ".mp4": true, ".m4a": true, ".webp": true}
var gzipExt = map[string]bool{".html": true, ".js": true, ".css": true, ".json": true, ".vtt": true, ".txt": true, ".svg": true}

// normPath removes dot segments the way new URL() does.
func normPath(p string) string {
	if p == "" || p[0] != '/' {
		p = "/" + p
	}
	segs := strings.Split(p, "/")[1:]
	out := []string{}
	for i, s := range segs {
		ls, last := strings.ToLower(s), i == len(segs)-1
		switch ls {
		case ".", "%2e":
			if last {
				out = append(out, "")
			}
			continue
		case "..", ".%2e", "%2e.", "%2e%2e":
			if len(out) > 0 {
				out = out[:len(out)-1]
			}
			if last {
				out = append(out, "")
			}
			continue
		}
		out = append(out, s)
	}
	return "/" + strings.Join(out, "/")
}

type bufRW struct {
	hdr  http.Header
	code int
	buf  bytes.Buffer
}

func (b *bufRW) Header() http.Header { return b.hdr }
func (b *bufRW) WriteHeader(c int) {
	if b.code == 0 {
		b.code = c
	}
}
func (b *bufRW) Write(p []byte) (int, error) {
	if b.code == 0 {
		b.code = http.StatusOK
	}
	return b.buf.Write(p)
}

// signedIn: may this request send a big file? Asked before the file is read.
func signedIn(r *http.Request) (ok bool) {
	mu.Lock()
	defer mu.Unlock()
	defer func() { recover() }()
	me, _ := who(r)
	return me != nil
}

func apiEntry(w0 http.ResponseWriter, r *http.Request, p string) {
	brw := &bufRW{hdr: make(http.Header)}
	w := &rw{ResponseWriter: brw}
	c := &Ctx{w: w, r: r, path: p, method: r.Method, q: r.URL.Query()}
	max := int64(4e6)
	if (strings.HasPrefix(p, "/api/review/") || p == "/api/math/report" || p == "/api/math/analysis/online") && signedIn(r) {
		max = 40e6
	}
	if r.Body != nil {
		b, err := io.ReadAll(io.LimitReader(r.Body, max+1))
		if err != nil || int64(len(b)) > max {
			c.tooLarge = true
			io.Copy(io.Discard, io.LimitReader(r.Body, 40e6)) // the device is still sending: read it out, or it never sees the answer
		} else {
			c.raw = b
		}
	}
	mu.Lock()
	func() {
		defer func() {
			if e := recover(); e != nil {
				c.after = nil
				if e != errTooLarge {
					log.Println("api error:", p, e)
				}
				if !w.wrote {
					if _, ok := e.(damaged); ok {
						errMsg(c, 500, damagedMsg)
					} else if e == errTooLarge {
						errMsg(c, 413, "bad request")
					} else if _, ok := e.(badReqErr); ok {
						errMsg(c, 400, "bad request")
					} else {
						errMsg(c, 500, "storage error")
					}
				}
			}
		}()
		api(c)
	}()
	mu.Unlock()
	if c.after != nil {
		c.w = &rw{ResponseWriter: w0}
		c.after()
		return
	}
	if w.wrote {
		for k, vals := range brw.hdr {
			w0.Header()[k] = vals
		}
		code := brw.code
		if code == 0 {
			code = http.StatusOK
		}
		w0.WriteHeader(code)
		_, _ = w0.Write(brw.buf.Bytes())
	}
}

func serveStatic(w http.ResponseWriter, r *http.Request, p string) {
	rel, err := decodeURIComponent(p)
	if err != nil {
		b := toJSON(M{"error": "bad request"})
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(400)
		w.Write(b)
		return
	}
	if rel == "/" {
		rel = "/index.html"
	}
	base, mfile := PUB, ""
	if rel == "/media" || strings.HasPrefix(rel, "/media/") {
		code := 404
		func() {
			defer func() { recover() }()
			mu.Lock()
			defer mu.Unlock()
			me, _ := who(r)
			mfile, code = mediaFile(me, rel)
		}()
		if code != 200 || mfile == "" {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(code)
			if code == 404 {
				w.Write([]byte("Not found"))
			}
			return
		}
	}
	if strings.ContainsRune(rel, 0) {
		w.WriteHeader(403)
		return
	}
	f := filepath.Join(base, filepath.FromSlash(rel))
	if mfile != "" {
		f = mfile
	} else if !strings.HasPrefix(f, base+string(os.PathSeparator)) {
		w.WriteHeader(403)
		return
	} else if x, err := filepath.Rel(base, f); err != nil || !staticMath(r, x) || !staticBook(r, x) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(404)
		w.Write([]byte("Not found"))
		return
	}
	st, err := os.Stat(f)
	if err != nil || !st.Mode().IsRegular() {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(404)
		w.Write([]byte("Not found"))
		return
	}
	ext := strings.ToLower(filepath.Ext(f))
	h := w.Header()
	ct := MIME[ext]
	if ct == "" {
		ct = "application/octet-stream"
	}
	h.Set("Content-Type", ct)
	h.Set("Accept-Ranges", "bytes")
	if mfile != "" {
		h.Set("Cache-Control", "private, max-age=3600")
	} else if x := strings.ToLower(filepath.ToSlash(f)); longCache[ext] && (strings.Contains(x, "/mathbooks/") || strings.Contains(x, "/books/")) {
		h.Set("Cache-Control", "private, max-age=86400") // a book can be closed for a child
	} else if longCache[ext] {
		h.Set("Cache-Control", "public, max-age=86400")
	} else {
		h.Set("Cache-Control", "no-cache")
	}
	fh, err := os.Open(f)
	if err != nil {
		w.WriteHeader(404)
		return
	}
	defer fh.Close()
	if gzipExt[ext] && st.Size() >= 512 && wantsGzip(r) {
		mod := st.ModTime().UTC().Truncate(time.Second)
		h.Set("Last-Modified", mod.Format(http.TimeFormat))
		h.Set("Vary", "Accept-Encoding")
		if ims := r.Header.Get("If-Modified-Since"); ims != "" {
			if t, perr := http.ParseTime(ims); perr == nil && !mod.After(t) {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
		h.Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		gw := gzipPool.Get().(*gzip.Writer)
		gw.Reset(w)
		_, _ = io.Copy(gw, fh)
		_ = gw.Close()
		gzipPool.Put(gw)
		return
	}
	http.ServeContent(w, r, filepath.Base(f), st.ModTime(), fh)
}

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Referrer-Policy", "same-origin")
	p := normPath(r.URL.EscapedPath())
	if strings.HasPrefix(p, "/api/") {
		apiEntry(w, r, p)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	serveStatic(w, r, p)
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func absClean(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	return a
}

func main() {
	exe, _ := os.Executable()
	ROOT = absClean(env("APP_ROOT", filepath.Dir(exe)))
	PUB, PRIV = filepath.Join(ROOT, "public"), filepath.Join(ROOT, "private")
	DATA = absClean(env("DATA_DIR", filepath.Join(ROOT, "data")))
	if v := os.Getenv("MEDIA_DIR"); v != "" {
		MEDIA = absClean(v)
	}
	port := env("PORT", "8080")
	USERS, SESS = filepath.Join(DATA, "users.json"), filepath.Join(DATA, "sessions.json")
	if u, err := openUsers(); err != nil {
		log.Fatal(err)
	} else {
		users = u
	}
	if len(os.Args) > 1 && os.Args[1] == "keychanges" { // read only: no folder is made, nothing is written
		keychangesCLI(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "statcompare" { // read only: no folder is made, nothing is written
		statCompareReport(os.Stdout)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "regrade" { // D-034, read only: no folder is made, nothing is written
		regradeCLI(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "reset-parent" {
		if len(os.Args) < 3 {
			log.Fatal("usage: exam-server reset-parent <new-pin>")
		}
		if err := resetParentPIN(os.Args[2]); err != nil {
			log.Fatal(err)
		}
		fmt.Println("parent PIN updated; parent sessions cleared; kids untouched.")
		return
	}
	if err := liveGuard(DATA); err != nil {
		log.Fatal(err)
	}
	if err := safeMkdir(filepath.Join(DATA, "kids")); err != nil {
		log.Fatal(err)
	}
	sessions = map[string]*Sess{}
	if b, err := readF(SESS); err == nil {
		decodeSessions(b, sessions)
	}
	srv := &http.Server{Addr: ":" + port, Handler: http.HandlerFunc(handler), ReadHeaderTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute}
	go func() {
		if bad := checkMedia(); len(bad) > 0 {
			log.Println("course media not found:", strings.Join(bad, ", "))
		}
	}()
	go agentClockLoop()
	log.Println("Exam server on port " + port)
	log.Fatal(srv.ListenAndServe())
}
