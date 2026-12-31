// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Parent pages (public/parent-v2.html): everything a child did, in one list for all subjects, so that every page counts in the same way.
   GET  /api/report?kid=<id>          parent: {rows, lessons, probs, goals, time}
   POST /api/time {s,d,sec}           child: active seconds of one subject on one day (the page sends them once a minute)
   GET  /api/goals[?kid=]  PATCH {kid,goals:{fr:10}}   questions a day, per child and subject; 0 or null = no goal
   Accuracy is always the first marking. Nothing here changes a record. */

import (
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	reDay    = regexp.MustCompile(`^20\d\d-[01]\d-[0-3]\d$`)
	subjects = map[string]bool{"fr": true, "ma": true, "en": true}
)

func timeFile(kid string) string { return filepath.Join(DATA, "time", kid+".json") }
func planFile(kid string) string { return filepath.Join(DATA, "plan", kid+".json") }

// readM is for showing only: one damaged small file must not close the whole page. What is written back is read with readStrict.
func readM(f string) M {
	if m := asM(recAny(f)); m != nil {
		return m
	}
	return M{}
}

// seenAdd: a French exercise ("book|id") the parent has marked or looked at.
func seenAdd(kid, v string) {
	o := readStrict(planFile(kid))
	if l := strList(o["seen"]); !contains(l, v) {
		o["seen"] = append(l, v)
		writeJ(planFile(kid), o)
	}
}

func sumRound(rd *ExRound) (m, t float64, n, ok int) {
	for _, x := range rd.Res {
		m, t, n = m+x.M, t+x.Max, n+1
		if x.M >= x.Max {
			ok++
		}
	}
	return
}

func round2(f float64) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(f, 'f', 2, 64), 64)
	return v
}

// frReport: one row per exercise with a record.
func frReport(kid string) A {
	o := A{}
	for _, book := range kidBooks(kid, true) {
		have := exPresent(kid, book)
		if len(have) == 0 {
			continue
		}
		for _, t := range exTests(book) {
			for id, spec := range t.Spec {
				if !have[id] {
					continue
				}
				r := knowLoad(exFile(kid, book, id))
				if r == nil {
					continue
				}
				x := M{"s": "fr", "b": book, "id": id, "at": r.UpdatedAt, "closed": r.everClosed(), "runs": len(r.Runs)}
				if r.Ready {
					x["ready"] = true
				}
				if rd := r.firstMarking(); rd != nil {
					m, max, n, ok := sumRound(rd)
					x["at"], x["m"], x["max"], x["n"], x["ok"], x["by"] = rd.At, round2(m), round2(max), n, ok, "auto"
					L := r.Rounds
					for i := range r.Runs {
						if len(r.Runs[i].Rounds) > 0 {
							L = r.Runs[i].Rounds
							break
						}
					}
					if len(L) > 1 {
						m2, _, _, _ := sumRound(&L[len(L)-1])
						x["m2"] = round2(m2)
					}
					ov := false
					for _, v := range r.Ov {
						ov = ov || v > 0
					}
					if ov {
						x["by"] = "parent"
					}
				}
				if sm := spec.selfMax(); len(sm) > 0 {
					if v, at := r.firstSelf(); len(v) > 0 {
						g, max := 0.0, 0.0
						for k, z := range sm {
							if y, ok := v[k]; ok {
								g, max = g+y*z, max+z
							}
						}
						x["self"], x["selfMax"] = round2(g), round2(max)
						if x["by"] == nil {
							x["by"], x["at"] = "self", at
						}
					}
				}
				o = append(o, x)
			}
		}
	}
	return o
}

// maReport: one row per exercise question of a set that was started; r1, r2 = c | p | w | pending.
func maReport(kid string) (o A, probs M) {
	o, probs = A{}, M{}
	for _, b := range mathKnowBooks() {
		id := strings.TrimPrefix(b, mathPre)
		meta, st, keys := bookMeta(id), load(kid, id), keysOf(id)
		l := A{}
		for q, v := range asM(st["problems"]) {
			if p := asM(v); len(asA(p["tries"])) > 0 || truthy(p["shown"]) {
				l = append(l, q)
			}
		}
		probs[id] = l
		tags, sug := mathTags(id), sugLoad(kid, id)
		for _, cv := range asA(meta["chapters"]) {
			ch := asM(cv)
			for _, sv := range asA(ch["sets"]) {
				set := asM(sv)
				a, _ := mathFirst(st, set["id"])
				if a == nil {
					a = latestOf(st, set["id"])
				}
				if a == nil {
					continue
				}
				rounds := asA(a["rounds"])
				for _, q := range strList(set["qids"]) {
					x := M{"s": "ma", "b": id, "ch": ch["n"], "set": set["id"], "id": q, "a": a["id"], "at": a["updatedAt"]}
					if len(rounds) == 0 || (truthy(a["each"]) && checksOf(a, q) == 0) {
						if d := asM(asM(a["draft"])[q]); len(d) == 0 && !truthy(asM(a["inked"])[q]) {
							continue
						}
						x["r1"] = "open"
						o = append(o, x)
						continue
					}
					R := asM(rounds[0])
					if asM(asM(R["q"])[q]) == nil {
						continue
					}
					x["at"], x["r1"], x["by"] = checkedAt(a, q), eff(a, q, 0), "auto"
					if t := asM(tags[q]); t != nil {
						x["pt"], x["more"] = t["sec"], t["more"]
						if t["sec"] == nil {
							x["pt"] = t["ch"]
						}
					}
					if truthy(asM(asM(R["q"])[q])["blank"]) {
						x["blank"] = true
					}
					if truthy(asM(a["marks"])[q+"|0"]) {
						x["by"] = "parent"
						if jsEq(asM(asM(a["notes"])[q])["src"], "ai") {
							x["by"] = "ai"
						}
					}
					if checksOf(a, q) > 1 {
						x["r2"] = eff(a, q, 1)
					}
					for _, pv := range asA(asM(keys[q])["parts"]) {
						if !jsEq(asM(pv)["mode"], "auto") {
							x["hand"] = true
						}
					}
					if c := asM(asM(a["notes"])[q]); c != nil {
						x["note"] = c["t"]
						if c["tr"] != nil {
							x["noteTr"] = c["tr"]
						}
					}
					if v := asM(sug[q]); v != nil && jsEq(v["a"], a["id"]) {
						if v["sug"] != nil {
							x["ai"] = "sug"
						} else if v["auto"] != nil {
							x["ai"] = "auto"
						} else if v["fail"] != nil {
							x["ai"], x["fail"] = "fail", v["fail"]
						} else if v["out"] != nil {
							x["ai"] = "out"
						}
					}
					o = append(o, x)
				}
			}
		}
	}
	return
}

// enReport: one row per marked paper of an exam.
func enReport(kid string) A {
	o := A{}
	for _, a := range listAttempts(kid) {
		if truthy(a["deleted"]) || a["id"] == nil {
			continue
		}
		for p, v := range asM(a["rounds"]) {
			L := asA(v)
			if len(L) == 0 {
				continue
			}
			R := asM(L[0])
			m, max, n, ok := 0.0, 0.0, 0, 0
			for id, rv := range asM(R["res"]) {
				if ans, has := asM(R["answers"])[id]; has && !truthy(ans) {
					// a blank answer is wrong, but it is not a question the child did
					x := asM(rv)
					max += jsNumOr0(x["max"])
					continue
				}
				x := asM(rv)
				g, t := jsNumOr0(x["m"]), jsNumOr0(x["max"])
				m, max, n = m+g, max+t, n+1
				if g >= t {
					ok++
				}
			}
			if n > 0 {
				o = append(o, M{"s": "en", "b": bk(a), "id": a["id"], "t": a["test"], "p": p, "at": jsStrOr(R["at"], jsStrOr(a["updatedAt"], "")), "m": round2(m), "max": round2(max), "n": n, "ok": ok, "by": "auto", "closed": len(L) > 1})
			}
		}
	}
	return o
}

// reReport: one row per practice set.
func reReport(kid string) A {
	o := A{}
	for _, s := range retrySets(kid) {
		sub := "fr"
		if strings.HasPrefix(s.Tag, "m.") {
			sub = "ma"
		}
		total, done, n, ok, last := 0, 0, 0, 0, s.CreatedAt
		days := M{}
		for _, p := range s.Parts {
			for _, q := range p.Items {
				total += len(q.Slots)
			}
			if p.Rec == nil || len(p.Rec.Rounds) == 0 {
				continue
			}
			R := p.Rec.Rounds[0]
			for _, q := range p.Items {
				for _, z := range q.Slots {
					if x, has := R.Res[strconv.Itoa(z)]; has {
						n++
						if x.Max > 0 && x.M >= x.Max {
							ok++
						}
					}
				}
			}
			done++
			days[R.At] = jsNumOr0(days[R.At]) + float64(len(R.Res))
			if R.At > last {
				last = R.At
			}
		}
		o = append(o, M{"s": sub, "id": s.ID, "tag": s.Tag, "created": s.CreatedAt, "at": last, "parts": len(s.Parts), "partsDone": done, "total": total, "n": n, "ok": ok, "marks": days})
	}
	return o
}

func reportAPI(c *Ctx) {
	p, m := c.path, c.method
	kid := c.me.ID
	if c.parent {
		kid = c.q.Get("kid")
	}
	if p == "/api/time" {
		b := c.body()
		s, d, n := jsStrOr(b["s"], ""), jsStrOr(b["d"], ""), jsNumOr0(b["sec"])
		if m != "POST" || c.parent {
			errMsg(c, 403, "children only")
			return
		}
		if !subjects[s] || !reDay.MatchString(d) || !(n >= 1 && n <= 120) {
			errMsg(c, 400, "bad time")
			return
		}
		f := timeFile(kid)
		o := readStrict(f)
		day := asM(o[d])
		if day == nil {
			day = M{}
			o[d] = day
		}
		if v := jsNumOr0(day[s]) + float64(int(n)); v <= 86400 {
			day[s] = v
		}
		writeJ(f, o)
		send(c, 200, M{"ok": true}, nil)
		return
	}
	if p == "/api/home" {
		homeAPI(c)
		return
	}
	if p == "/api/tasks" {
		tasksAPI(c, kid)
		return
	}
	if p == "/api/phrases" {
		phrasesAPI(c)
		return
	}
	if p == "/api/goals" && m == "PATCH" {
		if !c.parent {
			errMsg(c, 403, "parent only")
			return
		}
		b := c.body()
		kid = jsStrOr(b["kid"], "")
		if findKid(kid) == nil {
			errMsg(c, 404, "no such child")
			return
		}
		o := readStrict(planFile(kid))
		g := asM(o["goals"])
		if g == nil {
			g = M{}
		}
		for s, v := range asM(b["goals"]) {
			n := jsNumOr0(v)
			if !subjects[s] || n != float64(int(n)) || n < 0 || n > 500 {
				errMsg(c, 400, "bad goal")
				return
			}
			if n == 0 {
				delete(g, s)
			} else {
				g[s] = n
			}
		}
		o["goals"] = g
		if v := jsStrOr(b["seen"], ""); v != "" && len(v) < 200 { // a self-marked French exercise the parent has looked at
			if l := strList(o["seen"]); !contains(l, v) {
				o["seen"] = append(l, v)
			}
		}
		writeJ(planFile(kid), o)
		send(c, 200, M{"goals": g}, nil)
		return
	}
	if m != "GET" {
		errMsg(c, http.StatusMethodNotAllowed, "bad method")
		return
	}
	if findKid(kid) == nil {
		errMsg(c, 404, "no such child")
		return
	}
	goals := asM(readM(planFile(kid))["goals"])
	if goals == nil {
		goals = M{}
	}
	if p == "/api/goals" {
		send(c, 200, M{"goals": goals}, nil)
		return
	}
	if p == "/api/report/first" && c.parent { // the marked answers of the run that counts, for an exercise done more than once
		o, book, id := M{"rounds": A{}}, c.q.Get("book"), c.q.Get("id")
		known := false
		for _, t := range exTests(book) {
			known = known || t.Spec[id] != nil
		}
		if known && findKid(kid) != nil {
			if r := exLoad(kid, book, id); r != nil {
				for _, x := range r.Runs {
					if len(x.Rounds) > 0 {
						o = M{"rounds": x.Rounds, "self": x.Self, "draft": x.Draft, "comment": x.Comment}
						break
					}
				}
			}
		}
		send(c, 200, o, nil)
		return
	}
	if p != "/api/report" {
		errMsg(c, 404, "not found")
		return
	}
	if !c.parent {
		errMsg(c, 403, "parent only")
		return
	}
	ma, probs := maReport(kid)
	rows := append(append(frReport(kid), ma...), enReport(kid)...)
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := asM(rows[i]), asM(rows[j])
		x, y := jsStrOr(a["at"], ""), jsStrOr(b["at"], "")
		return x > y || (x == y && jsStr(a["id"]) < jsStr(b["id"]))
	})
	les := M{}
	for _, b := range books() {
		if b.Course {
			les[b.ID] = lessonsDone(kid, b.ID)
		}
	}
	send(c, 200, M{"rows": rows, "practice": reReport(kid), "lessons": les, "probs": probs, "goals": goals, "time": readM(timeFile(kid)), "seen": readM(planFile(kid))["seen"], "check": exChecker(kid)}, nil)
}
