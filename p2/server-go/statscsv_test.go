// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"encoding/csv"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// 1b step 7: the list of answers as a file for Excel. No names, not in the file and not in its name (D-6).

func csvGet(t *testing.T, q string) (*httptest.ResponseRecorder, [][]string) {
	t.Helper()
	u, _ := url.Parse("/api/stats/attempts.csv" + q)
	rec := httptest.NewRecorder()
	statsAPI(&Ctx{w: &rw{ResponseWriter: rec}, method: "GET", path: u.Path, q: u.Query(), parent: true})
	b := rec.Body.String()
	if rec.Code != 200 {
		return rec, nil
	}
	if !strings.HasPrefix(b, "\ufeff") {
		t.Error("without the mark Excel shows Chinese as nonsense")
	}
	l, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(b, "\ufeff"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rec, l
}

func TestCSV(t *testing.T) {
	fillKid(t)
	users.Kids[0].Name, users.Kids[1].Name = "Zebulon", "Quillan"
	putEx2 := func(r *ExRec) { r.Book = "fb"; writeJ(exFile("k2", "fb", r.ID), r) }
	putEx2(&ExRec{ID: "e3", State: "closed", UpdatedAt: d2, Rounds: []ExRound{rnd(d2, 0, "1")}})
	// a set the parent named after the child: neither the title nor the answers go out
	k1 := load("k1", "mb")
	k1["custom"] = A{M{"id": "p-1", "title": "for Zebulon", "qids": A{"1.1.1"}}}
	k1["attempts"] = append(asA(k1["attempts"]), mAtt("a9", "p-1", d4, mRound(d4, "1.1.1", "w")))
	save("k1", "mb", k1)

	rec, l := csvGet(t, "")
	n1, n2 := len(statRows("k1").rows), len(statRows("k2").rows)
	if n1 == 0 || n2 != 1 || len(l) != 1+n1+n2 {
		t.Fatalf("%d lines, the list has %d and %d rows", len(l), n1, n2)
	}
	all := rec.Body.String() + rec.Header().Get("Content-Disposition")
	for _, w := range []string{"Zebulon", "Quillan", "k1", "k2", "bad"} { // "bad" is what the child wrote
		if strings.Contains(all, w) {
			t.Errorf("%q is in the file", w)
		}
	}
	if h := rec.Header(); !strings.HasPrefix(h.Get("Content-Type"), "text/csv") || !strings.Contains(h.Get("Content-Disposition"), "attachment") {
		t.Errorf("header %v", h)
	}
	col := map[string]int{}
	for i, h := range l[0] {
		col[h] = i
	}
	find := func(kid, ex, n, kind string) map[string]string {
		for _, r := range l[1:] {
			if r[col["孩子"]] == kid && r[col["练习或题目"]] == ex && r[col["小题"]] == n && r[col["性质"]] == kind {
				o := map[string]string{}
				for h, i := range col {
					o[h] = r[i]
				}
				return o
			}
		}
		t.Errorf("no line %s %s %s %s in %v", kid, ex, n, kind, l)
		return map[string]string{}
	}
	want := func(r map[string]string, kv ...string) {
		for i := 0; i < len(kv); i += 2 {
			if r[kv[i]] != kv[i+1] {
				t.Errorf("%s: %q, want %q (%v)", kv[i], r[kv[i]], kv[i+1], r)
			}
		}
	}
	want(find("孩子 A", "e1", "2", "第一次"), "日期", "2026-12-01", "时间", "18:00", "科目", "法语", "书或课程", "French Book", "单元", "Part 1", "课或小节", "Lesson l1", "结果", "错", "判定", "自动", "用时（秒；法语是整道练习的时间）", "60", "知识点", "1 甲；3 听力")
	want(find("孩子 A", "e1", "3", "第一次"), "结果", "未作答")
	want(find("孩子 A", "e1", "2", "订正"), "结果", "对", "第几次核对", "2")
	want(find("孩子 A", "e2", "1", "第一次"), "结果", "自评 100%", "判定", "孩子自评")
	want(find("孩子 A", "e2", "2", "第一次"), "结果", "未自评")
	want(find("孩子 A", "1.1.3", "", "第一次"), "科目", "数学", "课或小节", "1.1 Angles", "结果", "等家长批改", "判定", "")
	want(find("孩子 A", "1.1.1", "", "重练"), "课或小节", "家长组的练习", "次要知识点", "方程")
	want(find("孩子 B", "e3", "1", "第一次"), "结果", "对", "用时（秒；法语是整道练习的时间）", "")

	if _, one := csvGet(t, "?kid=k2"); len(one) != 2 || one[1][col["孩子"]] != "孩子 B" {
		t.Errorf("one child: %v", one)
	}
}

// Excel runs a cell that begins with one of these signs as a formula.
func TestCSVFormula(t *testing.T) {
	for in, want := range map[string]string{"=1+1": "'=1+1", "+a": "'+a", "-a": "'-a", "@x": "'@x", "\tx": "'\tx", "\rx": "'\rx", "a=b": "a=b", "": "", "1.1 A": "1.1 A"} {
		if got := csvCell(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// The newest answers of all children are on top; the items of one check stay in their order.
func TestCSVNewestFirst(t *testing.T) {
	fillKid(t)
	writeJ(exFile("k2", "fb", "e1"), &ExRec{ID: "e1", Book: "fb", State: "closed", UpdatedAt: d2, Rounds: []ExRound{rnd("2026-12-02T20:00:00.000Z", 0, "1111")}})
	_, l := csvGet(t, "")
	if len(l) != 1+len(statRows("k1").rows)+3 {
		t.Fatalf("%d lines", len(l))
	}
	got := []string{}
	for _, r := range l[1:8] {
		got = append(got, r[0]+" "+r[1]+" "+r[2]+" "+r[7]+" "+r[8])
	}
	want := []string{"2026-12-03 18:00 孩子 A 1.2.1 ", "2026-12-03 18:00 孩子 A 1.2.2 ", "2026-12-02 20:00 孩子 B e1 1", "2026-12-02 20:00 孩子 B e1 2", "2026-12-02 20:00 孩子 B e1 3", "2026-12-02 18:00 孩子 A e1 2", "2026-12-02 18:00 孩子 A e1 3"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("order:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
