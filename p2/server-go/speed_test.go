// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

// countStore counts how often a request looks into the records: on the NAS every look takes much longer than on the Mac.
type countStore struct {
	Store
	stat, read, list int
}

func (s *countStore) Stat(r string) (fs.FileInfo, error) { s.stat++; return s.Store.Stat(r) }
func (s *countStore) Read(r string) ([]byte, error)      { s.read++; return s.Store.Read(r) }
func (s *countStore) List(r string) ([]string, error)    { s.list++; return s.Store.List(r) }

// How long the child's home page waits: an invented child who has done every set of the geometry book and every exercise of four French books (every third
// question wrong, corrected later). Only by hand, with the texts of a site copy; the records are made here and thrown away:
//
//	SPEED_ROOT=<run folder>/root [SPEED_SMALL=1] go test -run TestSpeed -v .
func TestSpeed(t *testing.T) {
	root := os.Getenv("SPEED_ROOT")
	if root == "" {
		t.Skip("SPEED_ROOT is not set")
	}
	stSite(t)
	ROOT, PUB, PRIV = root, filepath.Join(root, "public"), filepath.Join(root, "private")
	day := func(i int) string {
		return time.Now().UTC().AddDate(0, 0, -60+i%55).Format("2006-01-02") + "T18:00:00.000Z"
	}
	book := func(rel string) M {
		b, err := os.ReadFile(filepath.Join(root, rel))
		o := M{}
		if err != nil || json.Unmarshal(b, &o) != nil {
			t.Fatal(rel, err)
		}
		return o
	}
	small := os.Getenv("SPEED_SMALL") != "" // a child who has done about 130 questions and 60 exercises
	n, atts := 0, A{}
	for _, cv := range asA(book("public/mathbooks/math-geo/book.json")["chapters"]) {
		for _, sv := range asA(asM(cv)["sets"]) {
			if small && n >= 130 {
				break
			}
			s, first, again := asM(sv), []string{}, []string{}
			for _, q := range strList(s["qids"]) {
				if n++; n%3 == 0 {
					first, again = append(first, q, "w"), append(again, q, "c")
				} else {
					first = append(first, q, "c")
				}
			}
			atts = append(atts, mAtt(fmt.Sprint("a", len(atts)), jsStr(s["id"]), day(n), mRound(day(n), first...), mRound(day(n), again...)))
		}
	}
	save("k1", "math-geo", M{"attempts": atts})
	ex := 0
	for _, bk := range []string{"fr-bk-2", "fr-bk-3", "french-bk-4", "fr-bk1"} {
		for _, tv := range book("private/keys/" + bk + ".json") {
			for id, k := range asM(asM(tv)["key"]) {
				res, all := "", ""
				for i := range asA(k) {
					res, all = res+string("110"[i%3]), all+"1"
				}
				if small && ex >= 60 {
					break
				}
				if ex++; res != "" {
					writeJ(exFile("k1", bk, id), &ExRec{ID: id, Book: bk, State: "closed", UpdatedAt: day(ex), Rounds: []ExRound{rnd(day(ex), 60, res), rnd(day(ex), 30, all)}})
				}
			}
		}
	}
	t.Logf("invented child: %d maths questions in %d sets, %d French exercises", n, len(atts), ex)
	count := &countStore{Store: store}
	store = count
	defer func() { store = count.Store }()
	for _, p := range []string{"/api/home", "/api/progress"} {
		l, size, code := []float64{}, 0, 0
		for i := 0; i < 25; i++ {
			count.stat, count.read, count.list = 0, 0, 0
			rec, t0 := httptest.NewRecorder(), time.Now()
			c := &Ctx{w: &rw{ResponseWriter: rec}, method: "GET", path: p, q: url.Values{}, me: &Sess{Role: "kid", ID: "k1"}}
			if p == "/api/home" {
				homeAPI(c)
			} else {
				againRoutes(c)
			}
			l, size, code = append(l, float64(time.Since(t0).Microseconds())/1000), rec.Body.Len(), rec.Code
			if i == 0 && code == 200 {
				var o struct{ Review any }
				json.Unmarshal(rec.Body.Bytes(), &o)
				t.Logf("%s first %.0f ms, review %v", p, l[0], o.Review)
			}
		}
		sort.Float64s(l)
		t.Logf("%s looks into the records: %d times is a file there, %d files read, %d folders", p, count.stat, count.read, count.list)
		t.Logf("%s status %d, %d bytes: median %.1f ms, slowest %.1f ms", p, code, size, l[len(l)/2], l[len(l)-1])
	}
	rows := statRows("k1").rows
	for _, s := range []struct {
		name string
		f    func()
	}{
		{"statRows", func() { statRows("k1") }},
		{"statCourses", func() { statCourses("k1") }},
		{"coursesOf", func() { coursesOf("k1") }},
		{"gradesOf", func() { gradesOf("k1") }},
		{"pointsOut fr", func() { pointsOut(pick(rows, func(r *sRow) bool { return r.S == "fr" }), "fr") }},
		{"weakFor both", func() { weakFor("k1", true); weakFor("k1", false) }},
		{"reviewHome", func() { reviewHome("k1") }},
		{"frReport", func() { frReport("k1") }},
	} {
		s.f()
		t0 := time.Now()
		for i := 0; i < 10; i++ {
			s.f()
		}
		t.Logf("part %-13s %.1f ms", s.name, float64(time.Since(t0).Microseconds())/10000)
	}
}
