// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* exam-new statcompare (make statcompare): the numbers the pages show today next to the new ones (docs/plan-1b.md 3), for the owner's approval.
   Read only, children as 孩子 A, B. Old numbers: the rows of /api/report counted like parent.js (pts, agg) and the knowledge points of /api/know.
   For every question the difference is worked out again from the record; what does not add up is marked 要查 instead of getting a reason. */

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

type cmpLine struct {
	what, name         string // 科目 | 课程 | 单元 | 课 | 知识点
	oldN, newN         int    // -1: not shown
	oldPct, newPct     int
	oldGrade, newGrade string
	oldDone, newDone   string
	why                []string
	check              bool // a difference without a known reason
}

// cmpEx: one exercise (French) or one set (maths): the old marks, what the new numbers must be, and why they differ.
type cmpEx struct {
	n, qn       int     // old and expected number
	g, t, qok   float64 // old marks of marks; expected new score
	multi, half int     // items of several gaps; gaps with a part of the mark
	weight      bool    // gaps that count more or less than 1
	loose       int     // gaps that belong to no item
	closed      bool
}

func (x *cmpEx) add(y *cmpEx) {
	x.n, x.qn, x.g, x.t, x.qok = x.n+y.n, x.qn+y.qn, x.g+y.g, x.t+y.t, x.qok+y.qok
	x.multi, x.half, x.loose, x.weight = x.multi+y.multi, x.half+y.half, x.loose+y.loose, x.weight || y.weight
}

func oldPageGrade(p int) string { // parent.js pct
	switch {
	case p < 0:
		return ""
	case p >= 80:
		return "绿"
	case p >= 60:
		return "黄"
	}
	return "红"
}

func oldPointGrade(p int, n float64) string { // points.js
	switch {
	case n < knowMin:
		return "不足 5 题"
	case p >= 90:
		return "掌握"
	case p >= 75:
		return "75–89%"
	case p >= 60:
		return "60–74%"
	}
	return "需加强"
}

var gradeWord = map[string]string{"": "", "weak": "要补", "fair": "一般", "good": "良好", "secure": "掌握"}

func newGradeWord(g string, colour bool) string {
	if g != "" && !colour {
		return "不足 3 题"
	}
	return gradeWord[g]
}

// oldFrench: the exercises from the rows of today's report, with the expected new numbers from the records themselves.
func oldFrench(kid string) map[string]*cmpEx {
	o := map[string]*cmpEx{}
	for _, v := range frReport(kid) {
		r := v.(M)
		x := &cmpEx{closed: truthy(r["closed"])}
		o[jsStr(r["b"])+"|"+jsStr(r["id"])] = x
		if r["max"] == nil {
			continue
		}
		x.n, x.g, x.t = r["n"].(int), r["m"].(float64), r["max"].(float64)
		book, id := jsStr(r["b"]), jsStr(r["id"])
		rec, seen := knowLoad(exFile(kid, book, id)), 0
		rd := rec.firstMarking()
		for _, it := range exFind(exTests(book), id).Spec[id].Items {
			has, all := 0, true
			for _, z := range it.Slots {
				if y, ok := rd.Res[fmt.Sprint(z)]; ok {
					has++
					all = all && y.M >= y.Max
					x.weight = x.weight || y.Max != 1
					if y.M > 0 && y.M < y.Max {
						x.half++
					}
				}
			}
			seen += has
			if has > 0 {
				x.qn++
				if all {
					x.qok++
				}
			}
			if has > 1 {
				x.multi++
			}
		}
		x.loose = len(rd.Res) - seen
	}
	return o
}

func oldMaths(kid string) map[string]*cmpEx {
	o := map[string]*cmpEx{}
	l, _ := maReport(kid)
	for _, v := range l {
		r := v.(M)
		k := jsStr(r["b"]) + "|" + jsStr(r["set"])
		if o[k] == nil {
			o[k] = &cmpEx{}
		}
		if g, ok := map[string]float64{"c": 1, "p": .5, "w": 0}[jsStrOr(r["r1"], "")]; ok {
			o[k].add(&cmpEx{n: 1, qn: 1, g: g, t: 1, qok: g})
		}
	}
	return o
}

// line: old and new numbers of one place, and the reasons.
func cmpOf(what, name string, x *cmpEx, c cell) cmpLine {
	l := cmpLine{what: what, name: name, oldN: x.n, newN: c.N, oldPct: -1, newPct: c.Pct, newGrade: newGradeWord(c.Grade, c.Colour)}
	if x.t > 0 {
		l.oldPct = pctOf(x.g, x.t)
	}
	l.oldGrade = oldPageGrade(l.oldPct)
	if c.N != x.qn || c.Score != x.qok || x.loose > 0 {
		l.check = true
		l.why = append(l.why, fmt.Sprintf("要查：按记录应为 %d 题 %g 分，新数字是 %d 题 %g 分，%d 个空不属于任何小题", x.qn, x.qok, c.N, c.Score, x.loose))
	}
	if x.multi > 0 {
		l.why = append(l.why, fmt.Sprintf("按小题算（%d 个空是 %d 题）", x.n, x.qn))
	}
	if x.half > 0 {
		l.why = append(l.why, fmt.Sprintf("%d 个空只对一部分，现在算错", x.half))
	}
	if x.weight {
		l.why = append(l.why, "有的空原来不按 1 分算")
	}
	if len(l.why) == 0 && (l.oldN != l.newN || l.oldPct != l.newPct) {
		l.check = true
		l.why = append(l.why, "要查：没有找到原因")
	}
	if l.newGrade != map[string]string{"": "", "红": "要补", "黄": "一般", "绿": "掌握"}[l.oldGrade] {
		l.why = append(l.why, "等级线改了")
	}
	return l
}

func doneWord(b bool) string {
	if b {
		return "完成"
	}
	return "未完成"
}

func compareKid(kid string, s *statSet) []cmpLine {
	o := []cmpLine{}
	old := map[string]map[string]*cmpEx{"fr": oldFrench(kid), "ma": oldMaths(kid)}
	word := map[string]string{"fr": "法语", "ma": "数学"}
	for _, sub := range []string{"fr", "ma"} {
		sum := &cmpEx{}
		for _, x := range old[sub] {
			sum.add(x)
		}
		o = append(o, cmpOf("科目", word[sub], sum, cellOf(pick(s.rows, func(r *sRow) bool { return r.S == sub }))))
	}
	for _, c := range statCourses(kid) {
		by, all, sect := courseRows(s.rows, &c), []string{}, []cmpLine{}
		sumOf := func(ex []string) *cmpEx {
			x, seen := &cmpEx{}, map[string]bool{}
			for _, e := range ex {
				if y := old[c.S][c.Owner+"|"+e]; y != nil && !seen[e] {
					seen[e] = true
					x.add(y)
				}
			}
			return x
		}
		line := func(what, name string, ex []string) cmpLine {
			l := cmpOf(what, name, sumOf(ex), cellOf(gather(s.rows, by, ex)))
			if c.ID != c.Owner { // the old page leaves this course out
				l.oldN, l.oldPct, l.oldGrade = -1, -1, ""
				l.why = append(l.why, "旧页面没有这门课")
			}
			return l
		}
		for _, u := range c.Units {
			ex, les := []string{}, []cmpLine{}
			for _, x := range u.Lessons {
				l, done := line("课", strings.TrimSpace(x.ID+" "+x.T), x.Ex), len(x.Ex) > 0
				if c.S == "fr" {
					l.name = x.T
					for _, e := range x.Ex {
						y := old["fr"][c.Owner+"|"+e]
						done = done && y != nil && y.closed
					}
					done = done || (len(x.Ex) == 0 && x.Done)
				} else {
					done = x.Done
				}
				l.newDone = doneWord(x.Done)
				if c.ID == c.Owner {
					if l.oldDone = doneWord(done); done != x.Done {
						l.why = append(l.why, "“完成”改为孩子自己标记")
					}
				}
				ex = append(ex, x.Ex...)
				if l.oldN > 0 || l.newN > 0 || l.oldDone != l.newDone && l.oldDone != "" || x.Done {
					les = append(les, l)
				}
			}
			all = append(all, ex...)
			unit := u.T
			if c.S == "ma" {
				unit = u.ID + " " + u.T
			}
			if len(les) > 0 {
				sect = append(append(sect, line("单元", unit, ex)), les...)
			}
		}
		if len(sect) > 0 {
			o = append(append(o, line("课程", c.T, all)), sect...)
		}
	}
	for _, sub := range []string{"fr", "ma"} {
		o = append(o, comparePoints(kid, s, sub)...)
	}
	return o
}

type oldPoints struct {
	Rank []string
	Tags map[string]struct {
		Done, Wrong, Left float64
		W, All            *struct{ Done, Wrong float64 }
	}
}

func pointsToday(kid, sub string) (o oldPoints) {
	bs, w2 := kidBooks(kid, true), subWeight(sub)
	if sub == "ma" {
		bs = mathKnowBooks()
	}
	sets := []*ReSet{}
	for _, s := range retrySets(kid) {
		if strings.HasPrefix(s.Tag, "m.") == (sub == "ma") {
			sets = append(sets, s)
		}
	}
	rows, selfs, _ := knowRows(kid, bs, kFilter{})
	b, _ := json.Marshal(knowStats(dropMore(rows, w2), selfs, subTags(sub), mastered(sets), w2))
	json.Unmarshal(b, &o)
	return
}

func comparePoints(kid string, s *statSet, sub string) []cmpLine {
	o, tags, old := []cmpLine{}, subTags(sub), pointsToday(kid, sub)
	now := pointStats(pick(s.rows, func(r *sRow) bool { return r.S == sub }), tags, subWeight(sub))
	ids := []string{}
	for t := range now {
		ids = append(ids, t)
	}
	for t, x := range old.Tags {
		if now[t] == nil && (x.Done > 0 || x.All != nil) {
			ids = append(ids, t)
		}
	}
	sort.Strings(ids)
	for _, t := range ids {
		x, p := old.Tags[t], now[t]
		if p == nil {
			p = &pStat{Pct: -1}
		}
		n, wrong, wn, ww := x.Done, x.Wrong, x.Done, x.Wrong
		if x.All != nil {
			n, wrong, wn, ww = x.All.Done, x.All.Wrong, x.All.Done, x.All.Wrong
		} else if x.W != nil {
			wn, ww = x.W.Done, x.W.Wrong
		}
		if n == 0 { // a whole field of maths: today's pages show no number for it
			continue
		}
		l := cmpLine{what: "知识点", name: strings.TrimSpace(jsStrOr(tags[t]["n"], "") + " " + jsStrOr(tags[t]["zh"], t)), oldN: int(n), newN: p.N, oldPct: pctOf(wn-ww, wn), newPct: p.Pct, newGrade: newGradeWord(p.Grade, p.Colour)}
		l.oldGrade = oldPointGrade(l.oldPct, wn)
		if float64(p.N) != n || abs(p.Wrong-wrong) > 1e-9 || l.oldPct != l.newPct {
			l.check = true
			l.why = append(l.why, "要查：题数或错题数不同")
		}
		if l.oldGrade != l.newGrade {
			l.why = append(l.why, "等级线改了")
		}
		o = append(o, l)
	}
	return o
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// wasWeak: the line until step 1b: wrong in 30% or more.
func wasWeak(wrong, n float64) bool { return wrong >= .3*n }

// weakBy: the child's list with the old or the new line; the other conditions are the same (enough questions, something left to practise, at most 5).
func (o *oldPoints) weakBy(weak func(wrong, n float64) bool) []string {
	l := []string{}
	for _, t := range o.Rank {
		x := o.Tags[t]
		n, w := x.Done, x.Wrong
		if x.W != nil {
			n, w = x.W.Done, x.W.Wrong
		}
		if len(l) < 5 && x.Left > 0 && weak(w, n) {
			l = append(l, t)
		}
	}
	return l
}

func statCompareReport(w io.Writer) {
	num := func(n, p int) string {
		if n < 0 {
			return "—"
		} else if n == 0 {
			return "0 题"
		}
		return fmt.Sprintf("%d 题 %d%%", n, p)
	}
	total := 0
	fmt.Fprintln(w, "# 新旧数字对照（只读，没有改任何记录）")
	for i, k := range users.Kids {
		s := statRows(k.ID)
		l := compareKid(k.ID, s)
		a := accOf(s.rows)
		fmt.Fprintf(w, "\n## %s\n\n第一次检查 %d 题；等家长批改 %d 题；孩子自评 %d 题；读不出来的记录 %d 份\n", kidLetter(i), a.N, a.Wait, a.Self, s.damaged)
		last := ""
		for _, x := range l {
			group := map[string]string{"科目": "科目", "知识点": "知识点"}[x.what]
			if group == "" {
				group = "课程、单元、课"
			}
			if group != last {
				fmt.Fprintf(w, "\n### %s\n\n| | 名称 | 旧 | 旧颜色 | 新 | 新等级 | 正确率差 | 完成（旧/新） | 原因 |\n|---|---|---|---|---|---|---|---|---|\n", group)
				last = group
			}
			diff, done := "", ""
			if x.oldN > 0 && x.newN > 0 {
				diff = fmt.Sprintf("%+d", x.newPct-x.oldPct)
			}
			if x.newDone != "" {
				done = x.oldDone + " / " + x.newDone
			}
			if x.check {
				total++
			}
			fmt.Fprintf(w, "| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n", x.what, strings.ReplaceAll(x.name, "|", "/"), num(x.oldN, x.oldPct), x.oldGrade, num(x.newN, x.newPct), x.newGrade, diff, done, strings.Join(x.why, "；"))
		}
		fmt.Fprint(w, "\n### 孩子端“薄弱”名单\n\n")
		for _, sub := range []string{"fr", "ma"} {
			p, tags := pointsToday(k.ID, sub), subTags(sub)
			names := func(l []string) string {
				o := []string{}
				for _, t := range l {
					o = append(o, strings.TrimSpace(jsStrOr(tags[t]["n"], "")+" "+jsStrOr(tags[t]["zh"], t)))
				}
				if len(o) == 0 {
					return "没有"
				}
				return strings.Join(o, "、")
			}
			fmt.Fprintf(w, "- %s：旧（错 30%% 起）%s；新（低于 80%%）%s\n", csvWord[sub], names(p.weakBy(wasWeak)), names(p.weakBy(isWeak)))
		}
	}
	fmt.Fprintf(w, "\n要查的：%d\n", total)
}
