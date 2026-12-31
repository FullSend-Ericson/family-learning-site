// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* GET /api/stats/attempts.csv[?kid=]: the list of answers for Excel, one line per row of stats.go, all children together, the newest on top. Children are "孩子 A", "孩子 B" (their order in
   users.json); no names, no answers and no titles a parent wrote (D-6, D-057). */

import (
	"bytes"
	"encoding/csv"
	"sort"
	"strconv"
	"strings"
	"time"
)

var csvHead = []string{"日期", "时间", "孩子", "科目", "书或课程", "单元", "课或小节", "练习或题目", "小题", "练习标题", "知识点", "次要知识点", "性质", "第几次核对", "结果", "判定", "用时（秒；法语是整道练习的时间）", "错因", "已补好"}

var csvWord = map[string]string{"fr": "法语", "ma": "数学", "first": "第一次", "fix": "订正", "retry": "重练", "c": "对", "p": "部分对", "w": "错", "n": "未作答", "wait": "等家长批改",
	"auto": "自动", "parent": "家长", "ai": "AI 建议，家长确认", "self": "孩子自评", "knowledge": "知识不会", "slip": "粗心", "misread": "看错题"}

// csvCell: a text that begins like a formula is only text for Excel.
func csvCell(s string) string {
	if t := strings.TrimLeft(s, " \t\r\n\u00a0"); t != "" && strings.ContainsRune("=+-@", rune(t[0])) || s != "" && strings.ContainsRune("\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func kidLetter(i int) string { return "孩子 " + string(rune('A'+i)) }

type place struct{ course, unit, lesson string }

// places: where a question is in the contents: "fr|book|exercise", "ma|book|set". Of several lessons the first of the book's own course.
func places() map[string]place {
	o := map[string]place{}
	for _, c := range statCourses("") {
		if c.ID != c.Owner {
			continue
		}
		for _, u := range c.Units {
			for _, l := range u.Lessons {
				p := place{c.T, u.T, l.T}
				if c.S == "ma" {
					p.unit, p.lesson = u.ID+" "+u.T, l.ID+" "+l.T
				}
				for _, e := range l.Ex {
					if k := c.S + "|" + c.ID + "|" + e; o[k] == (place{}) {
						o[k] = p
					}
				}
			}
		}
	}
	return o
}

func statsCSV(c *Ctx, kid string) {
	if kid != "" && findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	at, title := places(), map[string]string{}
	for _, b := range books() {
		title["fr|"+b.ID] = b.Title
	}
	for _, id := range mathBookIDs() {
		title["ma|"+id] = jsStrOr(bookMeta(id)["title"], id)
	}
	tags := map[string]map[string]M{"fr": subTags("fr"), "ma": subTags("ma")}
	names := func(s string, l []string) string {
		o := []string{}
		for _, t := range l {
			v := tags[s][t]
			o = append(o, strings.TrimSpace(jsStrOr(v["n"], "")+" "+jsStrOr(v["zh"], t)))
		}
		return strings.Join(o, "；")
	}
	var b bytes.Buffer
	b.WriteString("\ufeff") // Excel reads the file as UTF-8 with this mark
	w := csv.NewWriter(&b)
	w.Write(csvHead)
	type kidRow struct {
		r   *sRow
		kid string
	}
	all := []kidRow{}
	for i, k := range users.Kids {
		if kid != "" && k.ID != kid {
			continue
		}
		rows := statRows(k.ID).rows
		for j := range rows {
			all = append(all, kidRow{&rows[j], kidLetter(i)})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].r.At > all[j].r.At }) // the newest on top; one check keeps its order
	for _, x := range all {
		line := csvLine(x.r, x.kid, at, title, names)
		for y := range line {
			line[y] = csvCell(line[y])
		}
		w.Write(line)
	}
	w.Flush()
	h := c.w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("Content-Disposition", `attachment; filename="attempts-`+dayOf(isoNow())+`.csv"`)
	h.Set("Content-Length", strconv.Itoa(b.Len()))
	h.Set("Cache-Control", "no-store")
	c.w.WriteHeader(200)
	c.w.Write(b.Bytes())
}

func csvLine(r *sRow, kid string, at map[string]place, title map[string]string, names func(string, []string) string) []string {
	key, book, exTitle := r.S+"|"+r.Book+"|"+r.Ex, r.Book, ""
	if r.S == "ma" {
		key, book = "ma|"+r.Book+"|"+r.Set, mathPre+r.Book
	}
	p, ok := at[key]
	if !ok {
		p.course = title[r.S+"|"+r.Book]
		if r.Set != "" {
			p.lesson = "家长组的练习" // its title was written by a parent
		}
	}
	if kb := knowBook(book); kb != nil && r.S == "fr" && kb.ex[r.Ex] != nil {
		exTitle = kb.ex[r.Ex].title
	}
	hour, sec, fixed, res := "", "", "", csvWord[r.Res]
	if t, err := time.Parse(time.RFC3339, r.At); err == nil {
		hour = t.In(homeZone).Format("15:04")
	}
	if r.Sec > 0 {
		sec = strconv.Itoa(r.Sec)
	}
	if r.Fixed {
		fixed = "是"
	}
	if r.Res == "self" {
		if res = "未自评"; r.Marked {
			res = "自评 " + strconv.Itoa(pctOf(r.Pt, 1)) + "%"
		}
	}
	return []string{dayOf(r.At), hour, kid, csvWord[r.S], p.course, p.unit, p.lesson, r.Ex, r.N, exTitle, names(r.S, r.Tags), names(r.S, r.More), csvWord[r.Kind], strconv.Itoa(r.Check), res, csvWord[r.By], sec, csvWord[r.Cause], fixed}
}
