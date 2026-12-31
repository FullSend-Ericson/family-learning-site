// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Math module: textbooks read like the book (explanation first, then problems), in-text Problems are
   "try first, then read the solution", exercise sets are auto-marked twice (first marking, corrections, second marking).
   Public:  public/mathbooks/<book>/book.json, chNN.json, fig/   (no answers, no solutions)
   Private: private/math/<book>/keys.json, solNN.json, orig/   (answer keys and solutions)
   Data:    data/math/<kid>/<book>.json, data/math/<kid>/ink/<book>~<key>.json, data/math/<kid>/reports/<id>.pdf */

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	reMathID  = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)
	reAnsKey  = regexp.MustCompile(`^[a-z]\d{1,2}$`)
	reSetSep  = regexp.MustCompile(`(?i),|;|\band\b|&`)
	reNumHead = regexp.MustCompile(`^\d*\.?\d+(?:e[-+]?\d+)?`)
)

const (
	inkMax  = 4000 // strokes on one board; math.js has the same number (INK_MAX)
	inkFull = "This board is full."
	inkIDs  = 100 // the last saves of a board kept by their ids
)

func mOkID(s string) bool { return reMathID.MatchString(s) && !strings.Contains(s, "..") }

type cacheEnt struct {
	mt time.Time
	sz int64
	v  any
}

var jcache = map[string]cacheEnt{}

func jsonCached(f string) any {
	st, err := os.Stat(f)
	if err != nil {
		return nil
	}
	if c, ok := jcache[f]; ok && c.mt.Equal(st.ModTime()) && c.sz == st.Size() {
		return c.v
	}
	v := readAny(f)
	jcache[f] = cacheEnt{st.ModTime(), st.Size(), v}
	return v
}

func bookDir(b string) string { return filepath.Join(PUB, "mathbooks", b) }
func privDir(b string) string { return filepath.Join(PRIV, "math", b) }
func bookMeta(b string) M {
	if !mOkID(b) {
		return nil
	}
	return asM(jsonCached(filepath.Join(bookDir(b), "book.json")))
}
func keysOf(b string) M {
	if k := asM(jsonCached(filepath.Join(privDir(b), "keys.json"))); k != nil {
		return k
	}
	return M{}
}

// jsParseInt mirrors parseInt(s, 10) and formats the result like String(n).padStart(2,'0').
func chapterFile(qid string) string {
	s := strings.TrimLeft(qid, " \t\n\r\v\f")
	if strings.HasPrefix(qid, "R") || strings.HasPrefix(qid, "C") {
		s = strings.TrimLeft(qid[1:], " \t\n\r\v\f")
	}
	sign := ""
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		if s[0] == '-' {
			sign = "-"
		}
		s = s[1:]
	}
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	n := "NaN"
	if i > 0 {
		f, _ := strconv.ParseFloat(sign+s[:i], 64)
		n = fmtNum(f)
	}
	for len(n) < 2 {
		n = "0" + n
	}
	return "sol" + n + ".json"
}
func solFile(b, qid string) string { return filepath.Join(privDir(b), chapterFile(qid)) }

func allSets(meta, st M) []M {
	o := []M{}
	for _, chv := range asA(meta["chapters"]) {
		ch := asM(chv)
		for _, sv := range asA(ch["sets"]) {
			s := M{"ch": ch["n"]}
			for k, v := range asM(sv) {
				s[k] = v
			}
			o = append(o, s)
		}
	}
	for _, cv := range asA(st["custom"]) {
		c := asM(cv)
		o = append(o, M{"id": c["id"], "title": c["title"], "kind": "practice", "qids": c["qids"], "ch": nil})
	}
	return o
}

/* ---------- answer checking ---------- */

var vulgar = map[rune]string{'½': "1/2", '⅓': "1/3", '⅔': "2/3", '¼': "1/4", '¾': "3/4", '⅕': "1/5", '⅖': "2/5", '⅗': "3/5", '⅘': "4/5",
	'⅙': "1/6", '⅚': "5/6", '⅛': "1/8", '⅜': "3/8", '⅝': "5/8", '⅞': "7/8"}

const vulgarSet = "½⅓⅔¼¾⅕⅖⅗⅘⅙⅚⅛⅜⅝⅞"

var (
	reDigVulgar = regexp.MustCompile(`(\d)\s*([` + vulgarSet + `])`)
	reVulgar    = regexp.MustCompile(`[` + vulgarSet + `]`)
	reMixed     = regexp.MustCompile(`(^|[^\d./])(\d+)\s+(\d+)\s*/\s*(\d+)`)
	reThousands = regexp.MustCompile(`\b\d{1,3}(?:,\d{3})+`)
	rePercent   = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*%`)
	reDegrees   = regexp.MustCompile(`°|º|degrees?|deg\b`)
	reUnits     = regexp.MustCompile(`\b(seconds?|secs?|s|cm|units?|inches|in)\b`)
	reSpaces    = regexp.MustCompile(`\s+`)
	reVarEq     = regexp.MustCompile(`^[a-z]=`)
)

// replaceNotFollowedBy emulates a global replace of re(?![chars]): a match followed by one of chars is
// rejected and the search resumes one character later, as a backtracking engine would.
func replaceNotFollowedBy(s string, re *regexp.Regexp, chars string, repl func(sub []string) string) string {
	var out strings.Builder
	pos, last := 0, 0
	for pos <= len(s) {
		loc := re.FindStringSubmatchIndex(s[pos:])
		if loc == nil {
			break
		}
		st, en := pos+loc[0], pos+loc[1]
		if en < len(s) && strings.IndexByte(chars, s[en]) >= 0 {
			_, w := utf8.DecodeRuneInString(s[st:])
			if w == 0 {
				w = 1
			}
			pos = st + w
			continue
		}
		sub := make([]string, len(loc)/2)
		for i := range sub {
			if loc[2*i] >= 0 {
				sub[i] = s[pos+loc[2*i] : pos+loc[2*i+1]]
			}
		}
		out.WriteString(s[last:st])
		out.WriteString(repl(sub))
		last = en
		if en == st {
			en++
		}
		pos = en
	}
	out.WriteString(s[last:])
	return out.String()
}

func clean(v any) string {
	s := ""
	if v != nil {
		s = jsStr(v)
	}
	s = strings.ToLower(s)
	s = reDigVulgar.ReplaceAllStringFunc(s, func(m string) string {
		sm := reDigVulgar.FindStringSubmatch(m)
		r, _ := utf8.DecodeRuneInString(sm[2])
		return "(" + sm[1] + "+" + vulgar[r] + ")"
	})
	s = reVulgar.ReplaceAllStringFunc(s, func(m string) string { r, _ := utf8.DecodeRuneInString(m); return "(" + vulgar[r] + ")" })
	s = replaceNotFollowedBy(s, reMixed, "0123456789.", func(g []string) string { return g[1] + "(" + g[2] + "+" + g[3] + "/" + g[4] + ")" })
	s = replaceNotFollowedBy(s, reThousands, "0123456789,", func(g []string) string { return strings.ReplaceAll(g[0], ",", "") })
	s = rePercent.ReplaceAllString(s, "($1/100)")
	s = strings.NewReplacer("−", "-", "–", "-", "—", "-", "×", "*", "·", "*", "÷", "/", "π", "pi", "√", "sqrt").Replace(s)
	s = reDegrees.ReplaceAllString(s, "")
	s = reUnits.ReplaceAllString(s, "")
	s = reSpaces.ReplaceAllString(s, "")
	s = reVarEq.ReplaceAllString(s, "")
	return s
}

type parseFail struct{}

/* Recursive-descent evaluator: numbers, + - * / ^, parentheses, sqrt, pi, implicit multiplication (2sqrt3, 3pi, 2(x)). */
func evalExpr(src any) (res float64) {
	s := []rune(clean(src))
	if len(s) == 0 {
		return math.NaN()
	}
	i := 0
	peek := func() rune {
		if i < len(s) {
			return s[i]
		}
		return 0
	}
	starts := func(w string) bool { return strings.HasPrefix(string(s[min(i, len(s)):]), w) }
	num := func() (float64, bool) {
		m := reNumHead.FindString(string(s[i:]))
		if m == "" {
			return 0, false
		}
		i += utf8.RuneCountInString(m)
		f, _ := strconv.ParseFloat(m, 64)
		return f, true
	}
	var expr, unary, unaryNoImplicit, power, atom func() float64
	atom = func() float64 {
		if peek() == '(' {
			i++
			v := expr()
			if peek() != ')' {
				panic(parseFail{})
			}
			i++
			return v
		}
		if starts("sqrt") {
			i += 4
			return math.Sqrt(unaryNoImplicit())
		}
		if starts("pi") {
			i += 2
			return math.Pi
		}
		n, ok := num()
		if !ok {
			panic(parseFail{})
		}
		return n
	}
	unaryNoImplicit = func() float64 {
		if peek() == '-' {
			i++
			return -unaryNoImplicit()
		}
		if peek() == '+' {
			i++
			return unaryNoImplicit()
		}
		return power()
	}
	power = func() float64 {
		b := atom()
		if peek() == '^' {
			i++
			e := unaryNoImplicit()
			b = math.Pow(b, e)
		}
		return b
	}
	implicitNext := func() bool {
		if i >= len(s) {
			return false
		}
		c := peek()
		return c == '(' || starts("sqrt") || starts("pi") || (c >= '0' && c <= '9') || c == '.'
	}
	unary = func() float64 {
		if peek() == '-' {
			i++
			return -unary()
		}
		if peek() == '+' {
			i++
			return unary()
		}
		return power()
	}
	term := func() float64 {
		v := unary()
		for {
			if peek() == '*' {
				i++
				v *= unary()
			} else if peek() == '/' {
				i++
				v /= unary()
			} else if implicitNext() {
				v *= power()
			} else {
				return v
			}
		}
	}
	expr = func() float64 {
		v := term()
		for {
			if peek() == '+' {
				i++
				v += term()
			} else if peek() == '-' {
				i++
				v -= term()
			} else {
				return v
			}
		}
	}
	defer func() {
		if e := recover(); e != nil {
			if _, ok := e.(parseFail); ok {
				res = math.NaN()
				return
			}
			panic(e)
		}
	}()
	v := expr()
	if i == len(s) {
		return v
	}
	return math.NaN()
}

func finite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }
func near(a, b float64, tol any) bool {
	if !finite(a) || !finite(b) {
		return false
	}
	if truthy(tol) {
		return math.Abs(a-b) <= jsNum(tol)+1e-9
	}
	return math.Abs(a-b) <= 1e-9*math.Max(1, math.Abs(b))
}

// The owner's marking rules (decision D-034). The live marking always uses rulesNew; rulesOld (none of them)
// is kept only for the read-only report regrade.go, never for a stored result.
// Règles de correction D-034. D-034 判分规则：线上判分只用 rulesNew，rulesOld 只给只读报告 regrade 用。
const (
	ruleComma  = 1 << iota // 1: one number: a comma is a decimal point (3,5 = 3.5) or a thousands separator (1,500 = 1500)
	ruleUnit               // 2: a field with a unit: that unit (any usual spelling, stuck or not) or none is right, another unit is wrong
	ruleStop               // 3: one full stop at the end is ignored (5. = 5)
	ruleBraces             // 4: a set may be written in braces ({2, 3})
	rulePick               // 5: letter choices: full marks only for exactly the key's letters, each letter beyond pick cancels a right one
	ruleClose              // 6: brackets missing at the end are closed: 5√(2 = 5√(2) (D-074)
	rulePower              // 7: ² and ³ after a number, a bracket or π are powers (D-074)
	rulesOld   = 0
	rulesNew   = ruleComma | ruleUnit | ruleStop | ruleBraces | rulePick | ruleClose | rulePower
)

// unitNames: the usual spellings of a unit, the first one is its name. Longer spellings are tried first.
var unitNames = [][]string{
	{"°", "º", "degrees", "degree", "degs", "deg"},
	{"s", "seconds", "second", "secs", "sec"},
	{"min", "minutes", "minute", "mins"},
	{"h", "hours", "hour", "hrs", "hr"},
	{"cm²", "cm^2", "sq cm", "sq. cm", "square cm", "square centimetres", "square centimeters"},
	{"cm³", "cm^3", "cubic cm"},
	{"cm", "centimetres", "centimeters", "centimetre", "centimeter"},
	{"mm²", "mm^2", "sq mm"},
	{"mm", "millimetres", "millimeters"},
	{"m²", "m^2", "sq m", "square metres", "square meters"},
	{"m³", "m^3", "cubic metres", "cubic meters"},
	{"km", "kilometres", "kilometers"},
	{"m", "metres", "meters", "metre", "meter"},
	{"in²", "in^2", "sq in", "square inches"},
	{"in", "inches", "inch"},
	{"ft", "feet", "foot"},
	{"units²", "units^2", "square units", "sq units"},
	{"units", "unit"},
	{"kg", "kilograms"},
	{"g", "grams", "gram"},
	{"l", "litres", "liters", "litre", "liter"},
	{"ml", "millilitres", "milliliters"},
}

var (
	unitOf  = map[string]string{} // spelling -> name
	reUnitW *regexp.Regexp
)

func init() {
	all := []string{}
	for _, l := range unitNames {
		for _, w := range l {
			unitOf[strings.ReplaceAll(w, " ", "")] = l[0]
			all = append(all, w)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return len(all[i]) > len(all[j]) })
	q := make([]string, len(all))
	for i, w := range all {
		q[i] = strings.ReplaceAll(regexp.QuoteMeta(w), " ", `\s*`)
	}
	reUnitW = regexp.MustCompile(strings.Join(q, "|"))
}

var rePower = regexp.MustCompile(`([0-9)πi.])([²³])`)

// readable (rules 6 and 7): one typed value as evalExpr can read it. Only brackets missing at the very end are added; a bracket closed too often stays as it is.
func readable(s string, rules int) string {
	if rules&rulePower != 0 {
		s = rePower.ReplaceAllStringFunc(s, strings.NewReplacer("²", "^2", "³", "^3").Replace)
	}
	if rules&ruleClose != 0 {
		open := 0
		for _, c := range s {
			if c == '(' {
				open++
			} else if c == ')' {
				if open--; open < 0 {
					return s
				}
			}
		}
		s += strings.Repeat(")", open)
	}
	return s
}

func asciiLetter(b byte) bool { return b >= 'a' && b <= 'z' }

// keepUnit (rule 2): removes the unit the field asks for (u) from an answer; ok = false when another known unit is written.
// A unit word must not touch another letter (sqrt, pi and x = are not units).
func keepUnit(g, u string) (string, bool) {
	s := strings.ToLower(g)
	want := strings.ToLower(strings.TrimSpace(u))
	if n, ok := unitOf[strings.ReplaceAll(want, " ", "")]; ok {
		want = n
	}
	var out strings.Builder
	last := 0
	for _, loc := range reUnitW.FindAllStringIndex(s, -1) {
		st, en := loc[0], loc[1]
		if (st > 0 && asciiLetter(s[st-1])) || (en < len(s) && asciiLetter(s[en])) {
			continue
		}
		if r := strings.TrimLeft(s[en:], " "); strings.HasPrefix(r, "=") { // m = 5: a name, not a unit
			continue
		}
		name := unitOf[reSpaces.ReplaceAllString(s[st:en], "")]
		if name == "" {
			name = s[st:en]
		}
		if name != want {
			return "", false
		}
		out.WriteString(s[last:st])
		out.WriteString(" ")
		last = en
	}
	out.WriteString(s[last:])
	r := out.String()
	if _, known := unitOf[strings.ReplaceAll(want, " ", "")]; !known && want != "" { // a unit word this list does not know: the field's own spelling only
		r = strings.ReplaceAll(r, want, " ")
	}
	return r, true
}

func checkField(f M, given any) bool { return checkFieldR(f, given, rulesNew) }

// checkFieldR marks one answer field with the rules given (rulesNew for the live marking).
func checkFieldR(f M, given any, rules int) bool {
	g := ""
	if given != nil {
		g = jsTrim(jsStr(given))
	}
	if g == "" {
		return false
	}
	if jsEq(f["kind"], "choice") {
		return strings.ToLower(g) == strings.ToLower(jsStr(f["v"]))
	}
	if isAlgebra(f) {
		return judge(f, g) == vYes
	}
	isSet := jsEq(f["kind"], "set")
	if rules&ruleStop != 0 && strings.HasSuffix(g, ".") {
		g = jsTrim(g[:len(g)-1])
	}
	if u := jsStrOr(f["unit"], ""); rules&ruleUnit != 0 && strings.TrimSpace(u) != "" {
		var ok bool
		if g, ok = keepUnit(g, u); !ok {
			return false
		}
	}
	if isSet {
		if rules&ruleBraces != 0 {
			g = strings.NewReplacer("{", " ", "}", " ").Replace(g)
		}
		parts := []float64{}
		for _, x := range reSetSep.Split(g, -1) {
			if x = jsTrim(x); x != "" {
				parts = append(parts, evalExpr(readable(x, rules)))
			}
		}
		want := []float64{}
		for _, w := range asA(f["vs"]) {
			want = append(want, evalExpr(w))
		}
		if len(parts) != len(want) {
			return false
		}
		for _, x := range parts {
			if !finite(x) {
				return false
			}
		}
		used := make([]bool, len(want))
		for _, v := range parts {
			k := -1
			for j, w := range want {
				if !used[j] && near(v, w, f["tol"]) {
					k = j
					break
				}
			}
			if k < 0 {
				return false
			}
			used[k] = true
		}
		return true
	}
	key := evalExpr(f["v"])
	g = readable(g, rules)
	if near(evalExpr(g), key, f["tol"]) {
		return true
	}
	return rules&ruleComma != 0 && strings.Contains(g, ",") && near(evalExpr(strings.ReplaceAll(g, ",", ".")), key, f["tol"])
}

/* -> res {fid:bool}, st 'c'|'w'|'pending'; write-mode questions wait for a parent */
func gradeQ(key M, ans M) (M, string, bool) { return gradeQR(key, ans, rulesNew) }

// gradeQR: gradeQ with the rules given; only regrade.go passes rulesOld (a report, nothing is stored).
func gradeQR(key M, ans M, rules int) (M, string, bool) {
	if key == nil {
		panic("no key")
	}
	res := M{}
	auto, ok, ask, write, wait := 0, 0, 0, false, false
	for _, pv := range asA(key["parts"]) {
		p := asM(pv)
		if !jsEq(p["mode"], "auto") {
			write, wait = true, wait || truthy(p["wait"])
			continue
		}
		for _, fv := range asA(p["fields"]) {
			f := asM(fv)
			auto++
			fid := jsStr(f["fid"])
			var given any
			if ans != nil {
				given = ans[fid]
			}
			if isAlgebra(f) && judge(f, given) == vAsk { // not sure: no mark, the parent decides
				res[fid] = nil
				ask++
				continue
			}
			r := checkFieldR(f, given, rules)
			res[fid] = r
			if r {
				ok++
			}
		}
	}
	st := "w"
	if auto == 0 {
		st = "pending"
	} else if ok == auto && !wait {
		st = "c"
	} else if ok+ask == auto { // not sure, or the explanation is still to be read by a parent
		st = "pending"
	}
	return res, st, write
}

/* ---------- storage ---------- */

func kidRoot(kid string) string   { return filepath.Join(DATA, "math", kid) }
func stFile(kid, b string) string { return filepath.Join(kidRoot(kid), b+".json") }
func blankState(k string) any {
	if k == "problems" {
		return M{}
	}
	return A{}
}
func load(kid, b string) M {
	o := readStrict(stFile(kid, b)) // a damaged file ends the request: a blank state would be saved over it
	for _, k := range []string{"problems", "attempts", "custom", "reports"} {
		if !truthy(o[k]) {
			o[k] = blankState(k)
		}
	}
	return o
}
func save(kid, b string, o M) {
	writeJ(stFile(kid, b), o)
}

func latestOf(st M, set any) M {
	l := []M{}
	for _, av := range asA(st["attempts"]) {
		a := asM(av)
		if a != nil && jsEq(a["set"], set) && !truthy(a["deleted"]) {
			l = append(l, a)
		}
	}
	sort.SliceStable(l, func(i, j int) bool { return jsStr(l[i]["createdAt"]) > jsStr(l[j]["createdAt"]) })
	if len(l) == 0 {
		return nil
	}
	return l[0]
}
func sameAttempt(a, b M) bool { return a != nil && b != nil && jsEq(a["id"], b["id"]) }

/* effective status of a question in a round: parent mark wins over automatic marking */
func eff(a M, qid string, r int) any {
	if v := asM(a["marks"])[qid+"|"+strconv.Itoa(r)]; truthy(v) {
		return v
	}
	rounds := asA(a["rounds"])
	if n := checksOf(a, qid); r >= 2 && r >= n && r-n < len(moreOf(a, qid)) {
		return asM(moreOf(a, qid)[r-n])["st"]
	}
	if r < len(rounds) {
		if R := asM(rounds[r]); R != nil {
			if q := asM(asM(R["q"])[qid]); q != nil {
				return q["st"]
			}
		}
	}
	return nil
}
func effIs(a M, qid string, r int, v string) bool { return jsEq(eff(a, qid, r), v) }

func released(a, st M, qid string) bool {
	if !closedQ(a, qid) {
		return false
	}
	if b, ok := a["rel"].(bool); ok && b {
		return true
	}
	return a["rel"] == nil && truthy(st["autoRel"])
}

/* an answer that waits for a parent (proof, drawing) keeps its solution closed until it is marked */
func waitingQ(a M, qid string) bool {
	r := triesOf(a, qid) - 1
	return r >= 0 && effIs(a, qid, r, "pending")
}

/* nothing written or typed for a hand-marked question */
func inkEmpty(kid, b, key string) bool {
	f := filepath.Join(kidRoot(kid), "ink", b+"~"+key+".json")
	o := asM(recAny(f))
	if o == nil {
		_, err := statF(f)
		return os.IsNotExist(err) // a damaged board is not an empty one
	}
	return (len(asA(o["strokes"])) == 0 && jsTrim(jsStrOr(o["text"], "")) == "")
}

func editableQ(a M, qid string) bool {
	switch checksOf(a, qid) {
	case 0:
		return true
	case 1:
		return !effIs(a, qid, 0, "c") && !(truthy(a["each"]) && effIs(a, qid, 0, "pending"))
	}
	return canCorrect(a, qid)
}

func cleanAns(o any) M {
	r := M{}
	for k, v := range asM(o) {
		if s, ok := v.(string); ok && reAnsKey.MatchString(k) {
			r[k] = u16slice(s, 120)
		}
	}
	return r
}

func solFigs(sol M, blocks any) M {
	figs := asM(sol["figs"])
	o := M{}
	var walk func(bl any)
	walk = func(bl any) {
		for _, bv := range asA(bl) {
			b := asM(bv)
			if b == nil {
				continue
			}
			if jsEq(b["t"], "fig") {
				id := jsStr(b["id"])
				if truthy(figs[id]) {
					o[id] = figs[id]
				}
			}
			if truthy(b["b"]) {
				walk(b["b"])
			}
		}
	}
	walk(blocks)
	return o
}

func strList(v any) []string {
	o := []string{}
	for _, x := range asA(v) {
		o = append(o, jsStr(x))
	}
	return o
}
func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func newMathAttempt(set any) M {
	n := isoNow()
	return M{"id": "a" + randHex(5), "set": set, "createdAt": n, "updatedAt": n, "draft": M{}, "rounds": A{}, "marks": M{}, "rel": nil, "schemaVersion": recSchema, "subject": "math"}
}

/* ---------- API ---------- */

func mathAPI(c *Ctx) {
	p, m, parent, me := c.path, c.method, c.parent, c.me
	q := c.q.Get
	kidOf := func() string {
		k := me.ID
		if parent {
			k = q("kid")
		}
		if findKid(k) != nil {
			return k
		}
		return ""
	}

	if p == "/api/math/books" && m == "GET" {
		o := []M{}
		for _, id := range mathBookNames() {
			b := bookMeta(id)
			if b == nil || (!parent && !mathMay(findKid(me.ID), id)) {
				continue
			}
			x := M{}
			for _, k := range []string{"id", "title", "sub"} {
				if v, ok := b[k]; ok {
					x[k] = v
				}
			}
			o = append(o, x)
		}
		send(c, 200, o, nil)
		return
	}
	book := q("book")
	meta := bookMeta(book)
	if meta == nil || (!parent && !mathMay(findKid(me.ID), book)) {
		errMsg(c, 404, "no such book")
		return
	}
	if !parent {
		meta = kidMeta(findKid(me.ID), book, meta)
	}

	if p == "/api/math/weight" {
		weightAPI(c)
		return
	}
	if p == "/api/math/work" || p == "/api/math/mark" || p == "/api/math/page" || p == "/api/math/lesson" || p == "/api/math/explain" || strings.HasPrefix(p, "/api/math/ai") || strings.HasPrefix(p, "/api/math/analysis") {
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
		} else if p == "/api/math/work" {
			workAPI(c, kid, book)
		} else if p == "/api/math/lesson" {
			lessonRead(c, kid, book)
		} else if !strings.HasPrefix(p, "/api/math/analysis") {
			markingAPI(c, kid, book)
		} else {
			anaAPI(c, kid, book)
		}
		return
	}

	if p == "/api/math/state" && m == "GET" {
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
			return
		}
		st := load(kid, book)
		if !parent {
			l := A{}
			for _, a := range asA(st["attempts"]) {
				if !truthy(asM(a)["deleted"]) {
					l = append(l, kidAttempt(asM(a)))
				}
			}
			st["attempts"] = l
			if reps := asA(st["reports"]); len(reps) > 0 {
				vis := A{}
				for _, rv := range reps {
					if r := asM(rv); r != nil && !truthy(r["hidden"]) {
						vis = append(vis, r)
					}
				}
				st["reports"] = vis
			}
		}
		st["lessons"] = lessonStates(kid, book, parent)
		if hasExtra(bookMeta(book)) {
			st["extra"] = parent || extraMay(findKid(kid), book)
		}
		send(c, 200, st, nil)
		return
	}
	if p == "/api/math/keys" && m == "GET" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		send(c, 200, keysOf(book), nil)
		return
	}
	if p == "/api/math/figcheck" && m == "GET" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		v := readAny(filepath.Join(privDir(book), "figcheck.json"))
		if v == nil {
			v = M{}
		}
		send(c, 200, v, nil)
		return
	}
	if p == "/api/math/orig" && m == "GET" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		fid := q("fid")
		if !mOkID(fid) {
			errMsg(c, 404, "not found")
			return
		}
		f := filepath.Join(privDir(book), "orig", fid+".png")
		if _, err := os.Stat(f); err != nil {
			errMsg(c, 404, "not found")
			return
		}
		c.stream(f, map[string]string{"Content-Type": "image/png", "Cache-Control": "private, max-age=3600"}, false)
		return
	}

	/* in-text Problem: try, then the solution unlocks */
	if p == "/api/math/problem" && m == "POST" {
		if parent {
			errMsg(c, 403, "children only")
			return
		}
		b := c.body()
		qid := jsStrOr(b["qid"], "")
		key := asM(keysOf(book)[qid])
		if key == nil || !jsEq(key["type"], "problem") || extraClosed(me.ID, book, qid) {
			errMsg(c, 404, "no such problem")
			return
		}
		st := load(me.ID, book)
		probs := asM(st["problems"])
		pr := asM(probs[qid])
		if !truthy(probs[qid]) || pr == nil {
			pr = M{"tries": A{}, "shown": false}
			probs[qid] = pr
		}
		tries := asA(pr["tries"])
		if truthy(b["giveUp"]) {
			pr["shown"], pr["gaveUp"], pr["shownAt"] = true, len(tries) == 0, isoNow()
		} else {
			if truthy(pr["shown"]) {
				errMsg(c, 409, "The solution is already open.")
				return
			}
			ans := cleanAns(b["ans"])
			res, stt, _ := gradeQ(key, ans)
			t := M{"at": isoNow(), "ans": ans, "res": res, "st": stt, "ink": truthy(b["ink"])}
			if h := hintsOf(key, ans); len(h) > 0 {
				t["hint"] = h
			}
			tries = append(tries, t)
			if len(tries) > 30 {
				tries = tries[len(tries)-30:]
			}
			pr["tries"] = tries
		}
		save(me.ID, book, st)
		send(c, 200, pr, nil)
		return
	}
	if p == "/api/math/psol" && m == "GET" {
		qid := q("qid")
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
			return
		}
		if !parent {
			if extraClosed(kid, book, qid) {
				errMsg(c, 404, "no such problem")
				return
			}
			st := load(kid, book)
			pr := asM(asM(st["problems"])[qid])
			if pr == nil || (len(asA(pr["tries"])) == 0 && !truthy(pr["shown"])) {
				errMsg(c, 403, "Try the problem first.")
				return
			}
			if !truthy(pr["shown"]) {
				pr["shown"], pr["shownAt"] = true, isoNow()
				save(kid, book, st)
			}
		}
		sol := asM(jsonCached(solFile(book, qid)))
		bl := asM(sol["problems"])[qid]
		if !truthy(bl) {
			errMsg(c, 404, "no solution")
			return
		}
		send(c, 200, M{"b": bl, "figs": solFigs(sol, bl)}, nil)
		return
	}
	if p == "/api/math/esol" && m == "GET" {
		qid := q("qid")
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
			return
		}
		if !parent {
			st := load(kid, book)
			sets := allSets(meta, st)
			var a M
			for _, av := range asA(st["attempts"]) {
				x := asM(av)
				if x == nil || truthy(x["deleted"]) || !released(x, st, qid) || !sameAttempt(latestOf(st, x["set"]), x) {
					continue
				}
				hit := false
				for _, s := range sets {
					if jsEq(s["id"], x["set"]) && contains(strList(s["qids"]), qid) {
						hit = true
						break
					}
				}
				if hit {
					a = x
					break
				}
			}
			if a == nil {
				errMsg(c, 403, "Solutions open when a parent allows it, after the second marking.")
				return
			}
			if waitingQ(a, qid) {
				errMsg(c, 403, "This answer is waiting for a parent to mark it.")
				return
			}
			if !truthy(a["solSeen"]) {
				a["solSeen"] = isoNow()
				save(kid, book, st)
			}
		}
		sol := asM(jsonCached(solFile(book, qid)))
		bl := asM(sol["exercises"])[qid]
		if !truthy(bl) {
			errMsg(c, 404, "no solution")
			return
		}
		o := M{"b": bl, "figs": solFigs(sol, bl)}
		if parent { // what a full answer needs, written by an AI from this solution
			if r := asM(asM(jsonCached(filepath.Join(privDir(book), "rubric.json")))[qid]); r != nil {
				o["rubric"] = r
			}
		}
		if x := expFor(book, qid, kid, parent); x != nil {
			o["explain"] = x
		}
		send(c, 200, o, nil)
		return
	}

	if p == "/api/math/check" && m == "POST" {
		checkAPI(c, book, meta)
		return
	}

	/* exercise sets */
	if p == "/api/math/set" && (m == "PUT" || m == "POST") {
		if parent {
			errMsg(c, 403, "children only")
			return
		}
		b := c.body()
		st := load(me.ID, book)
		var set M
		for _, s := range allSets(meta, st) {
			if jsEq(s["id"], b["set"]) {
				set = s
				break
			}
		}
		if set == nil {
			errMsg(c, 404, "no such set")
			return
		}
		qids := strList(set["qids"])
		a := latestOf(st, set["id"])
		if jsEq(b["action"], "new") {
			if a != nil && !setHandedIn(a, qids) {
				errMsg(c, 409, "Finish this attempt first.")
				return
			}
			prev := a
			a = newMathAttempt(set["id"])
			if prev != nil && truthy(prev["solSeen"]) {
				a["afterSol"] = prev["solSeen"] /* shown to the parent: started after reading the solutions */
			}
			st["attempts"] = append(asA(st["attempts"]), a)
			save(me.ID, book, st)
			send(c, 200, a, nil)
			return
		}
		if a == nil {
			a = newMathAttempt(set["id"])
			st["attempts"] = append(asA(st["attempts"]), a)
		}
		if truthy(b["attempt"]) && !jsEq(b["attempt"], a["id"]) {
			errMsg(c, 409, "This is not the current attempt. Reload the page.")
			return
		}
		draft := asM(a["draft"])
		if draft == nil {
			draft = M{}
			a["draft"] = draft
		}
		if bd := asM(b["draft"]); bd != nil {
			for _, qid := range qids {
				if truthy(bd[qid]) && editableQ(a, qid) {
					draft[qid] = cleanAns(bd[qid])
				}
			}
		}
		if bi := asM(b["ink"]); bi != nil {
			inked := asM(a["inked"])
			if inked == nil {
				inked = M{}
				a["inked"] = inked
			}
			for _, qid := range qids {
				if truthy(bi[qid]) && editableQ(a, qid) {
					inked[qid] = true
				}
			}
		}
		if jsEq(b["action"], "submit") {
			rounds := asA(a["rounds"])
			if truthy(a["each"]) {
				errMsg(c, 409, "This page is out of date. Reload it.")
				return
			}
			if len(rounds) >= 2 {
				errMsg(c, 409, "Both markings are done.")
				return
			}
			keys := keysOf(book)
			r := len(rounds)
			ansCopy, _ := decodeAny(toJSON(draft))
			rq := M{}
			round := M{"at": isoNow(), "q": rq, "ans": ansCopy}
			for _, qid := range qids {
				if r == 1 && effIs(a, qid, 0, "c") {
					rq[qid] = M{"st": "c", "keep": true}
					continue
				}
				res, stt, write := gradeQ(asM(keys[qid]), asM(draft[qid]))
				rq[qid] = M{"st": stt, "res": res, "kv": kvOf(keys[qid])}
				if write && stt == "pending" && len(res) == 0 && inkEmpty(me.ID, book, jsStr(a["id"])+"-"+qid) {
					rq[qid] = M{"st": "w", "res": res, "blank": true, "kv": kvOf(keys[qid])}
				}
			}
			a["rounds"] = append(rounds, round)
			stampMath(a)
			if r == 0 {
				keepFirstInk(me.ID, book, a, qids)
			}
		}
		a["updatedAt"] = isoNow()
		save(me.ID, book, st)
		send(c, 200, kidAttempt(a), nil)
		return
	}
	if p == "/api/math/attempt" && m == "PATCH" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
			return
		}
		b := c.body()
		st := load(kid, book)
		var a M
		for _, av := range asA(st["attempts"]) {
			if x := asM(av); x != nil && jsEq(x["id"], b["attempt"]) {
				a = x
				break
			}
		}
		if a == nil {
			errMsg(c, 404, "no such attempt")
			return
		}
		if x := asM(b["field"]); x != nil {
			key := asM(keysOf(book)[jsStrOr(x["qid"], "")])
			if key == nil {
				errMsg(c, 404, "no such question")
				return
			}
			if status, msg := partRight(a, key, x); status != 0 {
				errMsg(c, status, msg)
				return
			}
		}
		if truthy(b["mark"]) {
			mk := asM(b["mark"])
			round := -1
			if jsEq(mk["round"], 0) {
				round = 0
			} else if jsEq(mk["round"], 1) {
				round = 1
			}
			if round < 0 || round >= len(asA(a["rounds"])) || !truthy(asA(a["rounds"])[round]) {
				errMsg(c, 400, "that marking has not happened yet")
				return
			}
			marks := asM(a["marks"])
			if marks == nil {
				marks = M{}
				a["marks"] = marks
			}
			k := jsStr(mk["qid"]) + "|" + strconv.Itoa(round)
			if was, ok := mk["was"].(string); ok && !effIs(a, jsStr(mk["qid"]), round, was) {
				errMsg(c, 409, "changed on another device")
				return
			}
			partsOwn(a, k)
			v, has := mk["v"]
			if has && v == nil {
				delete(marks, k)
				markStamp(a, k, false)
			} else if s, ok := v.(string); ok && (s == "c" || s == "p" || s == "w") {
				marks[k] = s
				markStamp(a, k, true)
				if round == 0 {
					clearSugForMark(kid, book, a["id"], jsStr(mk["qid"]), s == "c")
				}
			} else {
				errMsg(c, 400, "bad mark")
				return
			}
		}
		if v, ok := b["rel"]; ok {
			if v == nil {
				a["rel"] = nil
			} else {
				a["rel"] = truthy(v)
			}
		}
		if v, ok := b["del"].(bool); ok && v {
			a["deleted"] = true
			clearAttemptQueue(kid, book, a["id"])
		}
		if v, ok := b["undel"].(bool); ok && v {
			delete(a, "deleted")
		}
		a["updatedAt"] = isoNow()
		save(kid, book, st)
		send(c, 200, a, nil)
		return
	}

	if p == "/api/math/settings" && m == "PATCH" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
			return
		}
		b := c.body()
		st := load(kid, book)
		if v, ok := b["autoRel"]; ok {
			st["autoRel"] = truthy(v)
		}
		save(kid, book, st)
		send(c, 200, M{"autoRel": truthy(st["autoRel"])}, nil)
		return
	}
	/* practice sets built from the wrong-question book */
	if p == "/api/math/custom" {
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
			return
		}
		st := load(kid, book)
		b := M{}
		if m != "GET" {
			b = c.body()
		}
		keys := keysOf(book)
		if m == "POST" {
			qids := A{}
			for _, x := range asA(b["qids"]) {
				if k := asM(keys[jsStr(x)]); k != nil && jsEq(k["type"], "exercise") {
					qids = append(qids, x)
				}
				if len(qids) >= 60 {
					break
				}
			}
			if len(qids) == 0 {
				errMsg(c, 400, "Choose at least one exercise.")
				return
			}
			cs := M{"id": "P" + randHex(4), "title": u16slice(jsStrOr(b["title"], "Practice"), 80), "qids": qids, "createdAt": isoNow()}
			st["custom"] = append(asA(st["custom"]), cs)
			save(kid, book, st)
			send(c, 200, cs, nil)
			return
		}
		if m == "DELETE" {
			l := A{}
			for _, cv := range asA(st["custom"]) {
				if !jsEq(asM(cv)["id"], b["id"]) {
					l = append(l, cv)
				}
			}
			st["custom"] = l
			save(kid, book, st)
			send(c, 200, M{"ok": true}, nil)
			return
		}
	}

	/* handwriting: key = p-<qid> (Problem) or <attempt>-<qid> */
	if p == "/api/math/ink" {
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
			return
		}
		key := q("key")
		if !mOkID(key) {
			errMsg(c, 400, "bad key")
			return
		}
		f := filepath.Join(kidRoot(kid), "ink", book+"~"+key+".json")
		if m == "GET" {
			o := readDoc(f)
			if o == nil {
				o = M{"strokes": A{}, "h": 0, "text": ""}
			}
			send(c, 200, o, nil)
			return
		}
		if m == "PUT" {
			if parent {
				errMsg(c, 403, "children only")
				return
			}
			st := load(kid, book)
			ok := false
			if strings.HasPrefix(key, "r.") || isKeptInk(key) { // the working of a practice set; what was handed in first never changes
				_, ok = workKey(kid, book, key)
			} else if strings.HasPrefix(key, "p-") {
				pr := asM(asM(st["problems"])[key[2:]])
				k := asM(keysOf(book)[key[2:]]) // only a problem of the book has a board
				ok = k != nil && jsEq(k["type"], "problem") && !extraClosed(kid, book, key[2:]) && !truthy(pr["shown"])
			} else {
				parts := strings.Split(key, "-")
				if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
					aid, qid := parts[0], parts[1]
					for _, av := range asA(st["attempts"]) {
						a := asM(av)
						if a != nil && jsEq(a["id"], aid) {
							ok = asM(keysOf(book)[qid]) != nil && inSet(st, meta, a, qid) && !truthy(a["deleted"]) && sameAttempt(latestOf(st, a["set"]), a) && editableQ(a, qid)
							break
						}
					}
				}
			}
			if !ok {
				errMsg(c, 409, "This answer is locked.")
				return
			}
			cur := readDoc(f) // a damaged board stays as it is
			if c.tooLarge || len(c.raw) > 4e6 {
				errMsg(c, 413, inkFull)
				return
			}
			b := c.body()
			strokes := asA(b["strokes"])
			if strokes == nil {
				strokes = A{}
			}
			if len(strokes) > inkMax { // refused, never cut: the page keeps what is on the board and says so
				errMsg(c, 413, inkFull)
				return
			}
			/* two devices: every save has an id, "on" is the save it goes on from. The last ids stay with the board: a save sent again (its answer
			   got lost) is known, and one that goes on from an older state is refused with the board as it is; the page joins the two.
			   Without "on" (a page from before) it is taken as always. Boards from before have no ids: "on" is "" for them. */
			ids, id, last := strList(cur["ids"]), jsStrOr(b["id"], ""), ""
			if len(ids) > 0 {
				last = ids[len(ids)-1]
			}
			if id == "" || len(id) > 16 || !mOkID(id) {
				id = randHex(4)
			}
			if contains(ids, id) {
				o := M{"ok": true}
				if id != last { // another device has saved since
					o["cur"] = cur
				}
				send(c, 200, o, nil)
				return
			}
			if on, ok := b["on"]; ok && !jsEq(on, last) {
				if cur == nil {
					cur = M{"strokes": A{}, "h": 0, "text": ""}
				}
				send(c, 409, M{"error": "This board was changed on another device.", "cur": cur}, nil)
				return
			}
			if ids = append(ids, id); len(ids) > inkIDs {
				ids = ids[len(ids)-inkIDs:]
			}
			text, _ := b["text"].(string)
			writeJ(f, M{"strokes": strokes, "h": jnum(orNum(b["h"], 0)), "text": u16slice(text, 20000), "at": isoNow(), "ids": ids})
			send(c, 200, M{"ok": true}, nil)
			return
		}
	}

	/* analysis reports (from Claude, another AI or a teacher): PDF uploaded by the parent, readable by the child */
	if p == "/api/math/report" {
		kid := kidOf()
		if kid == "" {
			errMsg(c, 404, "no such child")
			return
		}
		st := load(kid, book)
		id := q("id")
		f := ""
		if id != "" && mOkID(id) {
			f = filepath.Join(kidRoot(kid), "reports", id+".pdf")
		}
		findR := func() M {
			for _, rv := range asA(st["reports"]) {
				if r := asM(rv); r != nil && jsEq(r["id"], id) {
					return r
				}
			}
			return nil
		}
		if m == "GET" {
			r := findR()
			if r == nil || !hasF(f) {
				errMsg(c, 404, "no report")
				return
			}
			if !parent && truthy(r["hidden"]) {
				errMsg(c, 403, "Ask a parent to open this report.")
				return
			}
			c.stream(f, map[string]string{"Content-Type": "application/pdf", "Cache-Control": "no-store",
				"Content-Disposition": "inline; filename*=UTF-8''" + encodeURIComponent(jsStr(r["name"]))}, false)
			return
		}
		if !parent {
			errMsg(c, 403, "parent only")
			return
		}
		if m == "PUT" {
			buf := c.rawBody(40e6)
			if len(buf) < 5 || string(buf[:5]) != "%PDF-" {
				errMsg(c, 400, "Choose a PDF file.")
				return
			}
			nid := "r" + randHex(5)
			nf := filepath.Join(kidRoot(kid), "reports", nid+".pdf")
			keep(nf, buf)
			name := headerName(c, "X-Name", "report.pdf")
			title := headerName(c, "X-Title", "")
			st["reports"] = append(asA(st["reports"]), M{"id": nid, "name": u16slice(name, 120), "title": u16slice(title, 120), "size": len(buf), "at": isoNow(), "hidden": false})
			save(kid, book, st)
			send(c, 200, st["reports"], nil)
			return
		}
		if m == "PATCH" {
			r := findR()
			if r == nil {
				errMsg(c, 404, "no report")
				return
			}
			b := c.body()
			if v, ok := b["hidden"]; ok {
				r["hidden"] = truthy(v)
			}
			if v, ok := b["title"]; ok && v != nil {
				r["title"] = u16slice(jsStr(v), 120)
			}
			save(kid, book, st)
			send(c, 200, st["reports"], nil)
			return
		}
		if m == "DELETE" {
			if findR() == nil { // the files of all books are in one folder: only a report of this book
				errMsg(c, 404, "no report")
				return
			}
			l := A{}
			for _, rv := range asA(st["reports"]) {
				if !jsEq(asM(rv)["id"], id) {
					l = append(l, rv)
				}
			}
			st["reports"] = l
			save(kid, book, st)
			if f != "" {
				drop(f)
			}
			send(c, 200, st["reports"], nil)
			return
		}
	}
	errMsg(c, 404, "not found")
}
