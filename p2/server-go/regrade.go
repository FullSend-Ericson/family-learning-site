// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* regrade (D-034): which stored answers the new marking rules would judge differently. Read only: no folder is made,
   nothing is written, the first result stored in a record stays as it is (rule 1). Children are shown as Kid A, B...
   exam-new regrade [-v] [book]     -v: also qid/slot and the answer, for the parent
   regrade : quelles réponses enregistrées les nouvelles règles jugeraient autrement (lecture seule).
   regrade：列出新判分规则会判得不同的已存答案（只读，不改任何记录，第一次结果不变）。 */

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

var ruleTitle = []string{"several rules together", "1 decimal comma", "2 units", "3 full stop at the end", "4 set in braces", "5 letter choices (pick)", "6 closing bracket at the end", "7 ² and ³ as powers"}

// rgDiff: one stored answer that the old and the new rules mark differently. Rule 0 = no single rule explains it.
type rgDiff struct {
	kid, book, where, ans string
	old, now              float64 // share of the mark, 0..1
	rule                  int
}

// rgField: a maths answer field marked with the old and the new rules; the rule is the one that alone changes the result.
func rgField(f M, given any) (old, now bool, rule int) {
	old, now = checkFieldR(f, given, rulesOld), checkFieldR(f, given, rulesNew)
	if old != now {
		for k := 1; k < len(ruleTitle); k++ {
			if checkFieldR(f, given, 1<<(k-1)) != old {
				return old, now, k
			}
		}
	}
	return old, now, 0
}

func b01(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// regrade: every stored maths check (set checks and problem tries) and course round answer, marked again in memory only.
func regrade(kids []string, only string) (diffs []rgDiff, seen map[string]int) {
	seen = map[string]int{} // book -> answers looked at
	for _, b := range mathBookIDs() {
		if only != "" && only != b {
			continue
		}
		keys := keysOf(b)
		field := func(kid, where string, key M, ans M) {
			for _, pv := range asA(key["parts"]) {
				p := asM(pv)
				if !jsEq(p["mode"], "auto") {
					continue
				}
				for _, fv := range asA(p["fields"]) {
					f := asM(fv)
					fid := jsStr(f["fid"])
					var given any
					if ans != nil {
						given = ans[fid]
					}
					seen[b]++
					if old, now, rule := rgField(f, given); old != now {
						diffs = append(diffs, rgDiff{kid, b, where + " " + fid, jsStrOr(given, ""), b01(old), b01(now), rule})
					}
				}
			}
		}
		for _, kid := range kids {
			if !hasF(stFile(kid, b)) {
				continue
			}
			st := load(kid, b)
			for _, av := range asA(st["attempts"]) {
				a := asM(av)
				if a == nil || truthy(a["deleted"]) {
					continue
				}
				for i, rv := range asA(a["rounds"]) {
					rd := asM(rv)
					qs := []string{}
					for qid := range asM(rd["q"]) {
						qs = append(qs, qid)
					}
					sort.Strings(qs)
					for _, qid := range qs {
						e := asM(asM(rd["q"])[qid])
						if e == nil || truthy(e["keep"]) || truthy(e["blank"]) || keys[qid] == nil {
							continue
						}
						field(kid, fmt.Sprintf("attempt %s check %d %s", jsStr(a["id"]), i+1, qid), asM(keys[qid]), asM(asM(rd["ans"])[qid]))
					}
				}
			}
			probs := asM(st["problems"])
			qs := []string{}
			for qid := range probs {
				qs = append(qs, qid)
			}
			sort.Strings(qs)
			for _, qid := range qs {
				if keys[qid] == nil {
					continue
				}
				for i, tv := range asA(asM(probs[qid])["tries"]) {
					field(kid, fmt.Sprintf("problem %s try %d", qid, i+1), asM(keys[qid]), asM(asM(tv)["ans"]))
				}
			}
		}
	}
	for _, bk := range books() {
		if bk.Format != "ex1" || (only != "" && only != bk.ID) {
			continue
		}
		tests := exTests(bk.ID)
		ids := []string{}
		keyOf, specOf := map[string][][]string{}, map[string]*ExSpec{}
		for _, t := range tests {
			for id := range t.Spec {
				if hasAuto(t.Key[id]) && t.Spec[id].mark == nil {
					ids, keyOf[id], specOf[id] = append(ids, id), t.Key[id], t.Spec[id]
				}
			}
		}
		sort.Strings(ids)
		for _, kid := range kids {
			for _, id := range ids {
				r := knowLoad(exFile(kid, bk.ID, id)) // read only (exLoad would stop on a file it cannot read)
				if r == nil {
					continue
				}
				spec, key := specOf[id], keyOf[id]
				si := spec.slots()
				type rr struct {
					name string
					l    []ExRound
				}
				all := []rr{{"", r.Rounds}}
				for i, run := range r.Runs {
					all = append(all, rr{"run " + strconv.Itoa(i+1) + " ", run.Rounds})
				}
				for _, x := range all {
					for i, rd := range x.l {
						for j, k := range key {
							if k == nil {
								continue
							}
							slot := strconv.Itoa(j + 1)
							raw, ok := rd.Answers[slot]
							if !ok {
								continue
							}
							seen[bk.ID]++
							o, _ := markSlotR(k, raw, si[j+1].pick, spec.BlankOk, rulesOld)
							n, _ := markSlotR(k, raw, si[j+1].pick, spec.BlankOk, rulesNew)
							if o != n {
								diffs = append(diffs, rgDiff{kid, bk.ID, fmt.Sprintf("%s %sround %d slot %s", id, x.name, i+1, slot), raw, o, n, 5})
							}
						}
					}
				}
			}
		}
	}
	return diffs, seen
}

// regradeReport writes the report: one line per rule and book, then (verbose) one line per answer.
func regradeReport(w io.Writer, kids []string, only string, verbose bool) {
	label := map[string]string{}
	for i, k := range kids {
		label[k] = "Kid " + string(rune('A'+i))
	}
	diffs, seen := regrade(kids, only)
	fmt.Fprintf(w, "regrade: stored answers the new marking rules (D-034) would judge differently (site %s)\n", ROOT)
	fmt.Fprintln(w, "first result stays: this is a report only, no record is changed (a parent can still ask for a re-mark)")
	fmt.Fprintln(w, "up = wrong -> right (more marks), down = right -> wrong (fewer marks); a letter choice can move by part of a mark")
	books := []string{}
	for b := range seen {
		books = append(books, b)
	}
	sort.Strings(books)
	for _, b := range books {
		fmt.Fprintf(w, "book %s: %d answers looked at\n", b, seen[b])
		for rule := 1; rule <= len(ruleTitle); rule++ {
			k := rule % len(ruleTitle) // the lines of the single rules, then "several rules" only when there is one
			n, up, down := 0, 0, 0
			kidN := map[string]int{}
			for _, d := range diffs {
				if d.book == b && d.rule == k {
					n++
					kidN[label[d.kid]]++
					if d.now > d.old {
						up++
					} else {
						down++
					}
				}
			}
			if k == 0 && n == 0 {
				continue
			}
			who := []string{}
			for l, c := range kidN {
				who = append(who, fmt.Sprintf("%s %d", l, c))
			}
			sort.Strings(who)
			fmt.Fprintln(w, strings.TrimRight(fmt.Sprintf("  rule %-26s %4d answers  up %4d  down %4d  %s", ruleTitle[k], n, up, down, strings.Join(who, ", ")), " "))
		}
	}
	if len(books) == 0 {
		fmt.Fprintln(w, "no stored answers found")
	}
	if verbose {
		for _, d := range diffs {
			fmt.Fprintf(w, "  %s  %s %s  %q  %g -> %g  rule %s\n", label[d.kid], d.book, d.where, d.ans, d.old, d.now, ruleTitle[d.rule])
		}
	}
}

// regradeCLI: exam-new regrade [-v] [book]. Read only.
func regradeCLI(args []string) {
	verbose, only := false, ""
	for _, a := range args {
		if a == "-v" {
			verbose = true
		} else {
			only = a
		}
	}
	regradeReport(os.Stdout, kidIDs(), only, verbose)
}
