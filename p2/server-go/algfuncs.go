// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* algfuncs: ln and e, sin cos tan cot sec csc and arcsin arccos arctan, degrees, |x| in algebra answers (for the books after these two).
   Only a field of the key with "fns" ("log", "trig", "abs", or several with a space between) is read this way; in all others letters stay letters.
   sin 2x is sin(2x), sin 2x cos x stops at cos, sin²x and sin^2(x) are the square, sin⁻¹(x) is arcsin(x), ln(x)^2 is the square of ln(x). An angle without ° is in radians.
   The page draws what is typed by the same rules (p2/public/math/formula.js). */

import (
	"math"
	"math/big"
	"math/cmplx"
	"strings"
)

type fnSet uint8

const (
	fnLog fnSet = 1 << iota
	fnTrig
	fnAbs
)

func fnsOf(f M) (s fnSet) {
	for _, w := range strings.Fields(jsStrOr(f["fns"], "")) {
		s |= map[string]fnSet{"log": fnLog, "trig": fnTrig, "abs": fnAbs}[w]
	}
	return
}

// the longer names first
var fnNames = []struct {
	typed, name string
	set         fnSet
}{{"arcsin", "arcsin", fnTrig}, {"arccos", "arccos", fnTrig}, {"arctan", "arctan", fnTrig}, {"asin", "arcsin", fnTrig}, {"acos", "arccos", fnTrig}, {"atan", "arctan", fnTrig},
	{"sin", "sin", fnTrig}, {"cos", "cos", fnTrig}, {"tan", "tan", fnTrig}, {"cot", "cot", fnTrig}, {"sec", "sec", fnTrig}, {"csc", "csc", fnTrig}, {"log", "log", fnLog}, {"ln", "ln", fnLog}, {"abs", "abs", fnAbs}}

const greekLetters = "θαβφω"

// lex: the sign that only a field with functions has, at the beginning of r; n = 0: none
func (s fnSet) lex(r []rune) (k byte, t string, n int) {
	if s == 0 {
		return
	}
	c := r[0]
	if c == 'ϕ' {
		c = 'φ'
	}
	low := strings.ToLower(string(r[:min(len(r), 6)]))
	for _, f := range fnNames {
		if s&f.set != 0 && strings.HasPrefix(low, f.typed) {
			return 'f', f.name, len(f.typed)
		}
	}
	switch {
	case s&fnTrig != 0 && (c == '°' || c == 'º'):
		return degSign, "°", 1
	case s&fnTrig != 0 && strings.ContainsRune(greekLetters, c):
		return 'v', string(c), 1
	case s&fnAbs != 0 && c == '|':
		return '|', "|", 1
	case s&fnLog != 0 && low[0] == 'e':
		return 'v', "ℯ", 1
	}
	return
}

func (s fnSet) greek(p string) bool {
	return s&fnTrig != 0 && len([]rune(p)) == 1 && strings.Contains(greekLetters, p)
}

const degSign = '°'

// function: what follows the name of a function: a base (log), a power, the argument
func (p *algP) function(name string) *aNode {
	n := &aNode{op: 'f', s: name}
	if name == "abs" {
		if p.k() != '(' {
			return bad()
		}
		return nOp('a', p.prim())
	}
	base := nNum(big.NewRat(10, 1))
	if name == "log" && p.k() == '_' {
		p.i++
		base = p.prim()
	}
	var pow *aNode
	if p.k() == '^' {
		p.i++
		pow = p.expo()
		if neg, m := inner(pow); neg && isLit(m) { // sin⁻¹ is arcsin, not 1/sin
			if m.x.Cmp(one) != 0 || name != "sin" && name != "cos" && name != "tan" {
				return bad()
			}
			n.s, pow = "arc"+name, nil
		}
	}
	n.k = []*aNode{p.argument()}
	if name == "log" {
		n.k = append(n.k, base)
	}
	if pow != nil {
		return nOp('^', n, pow)
	}
	return n
}

// argument: what stands in brackets, or the numbers, letters, roots and | | written behind the name, up to the next sign or function
func (p *algP) argument() *aNode {
	switch p.k() {
	case '(':
		return p.prim()
	case '-':
		p.i++
		return nOp('-', p.argument())
	case 'n', 'v', 'r', '|':
	default:
		return bad()
	}
	n := p.factor()
	for k := p.k(); k == 'v' || k == 'r' || k == '|' && !p.bars; k = p.k() {
		n = nOp('*', n, p.factor())
	}
	if p.h.tight && p.k() == '/' { // the other reading of sin x/2
		p.i++
		n = nOp('/', n, p.group())
	}
	return n
}

func isArc(n *aNode) bool { return n.op == 'f' && strings.HasPrefix(n.s, "arc") }

func evalFn(n *aNode, k []complex128) complex128 {
	switch n.op {
	case 'a':
		return complex(cmplx.Abs(k[0]), 0)
	case 'd':
		return k[0] * math.Pi / 180
	}
	x := real(k[0])
	if imag(k[0]) != 0 {
		return nan
	}
	over := func(a, b float64) complex128 {
		if math.Abs(b) < 1e-12 {
			return nan
		}
		return complex(a/b, 0)
	}
	s, c := math.Sincos(x)
	switch n.s {
	case "sin":
		return complex(s, 0)
	case "cos":
		return complex(c, 0)
	case "tan":
		return over(s, c)
	case "cot":
		return over(c, s)
	case "sec":
		return over(1, c)
	case "csc":
		return over(1, s)
	case "arcsin":
		return complex(math.Asin(x), 0) // NaN outside -1 to 1
	case "arccos":
		return complex(math.Acos(x), 0)
	case "arctan":
		return complex(math.Atan(x), 0)
	case "ln":
		if x > 0 {
			return complex(math.Log(x), 0)
		}
	case "log":
		if b := real(k[1]); x > 0 && imag(k[1]) == 0 && b > 0 && b != 1 {
			return complex(math.Log(x)/math.Log(b), 0)
		}
	}
	return nan
}

// inDegrees: the value itself is written with ° (not only an angle inside sin( ))
func inDegrees(n *aNode) bool {
	if n.op == 'f' {
		return false
	}
	if n.op == 'd' {
		return true
	}
	for _, k := range n.k {
		if inDegrees(k) {
			return true
		}
	}
	return false
}

// forgotDegrees: 30 where 30° is right: the parent looks at it
func forgotDegrees(g, key *aNode, f M) bool {
	return inDegrees(key) && !inDegrees(g) && sameValue(nOp('d', g), key, f) == 1
}

// atoms: every function is one letter, so that the rules for the form (factored, simplified, one fraction) hold for sin²x - 1 as for s² - 1
func atoms(n *aNode) *aNode {
	if n.op == 'f' || n.op == 'a' || n.op == '^' && n.k[0].s == "ℯ" && !isLit(n.k[1]) {
		return &aNode{op: 'v', s: "<" + algText(n) + ">"}
	}
	if n.op == 'v' && n.s == "ℯ" {
		return &aNode{op: 'v', s: "<e>"}
	}
	o := *n
	o.k = make([]*aNode, len(n.k))
	for i, k := range n.k {
		o.k[i] = atoms(k)
	}
	return &o
}

// formFn: the form of an answer with functions; done = false: there are none, the ordinary rules hold
func formFn(g, key *aNode, want string) (verdict, bool) {
	own := func(n *aNode) bool {
		return has(n, func(x *aNode) bool { return x.op == 'f' || x.op == 'a' || x.op == 'd' || x.op == 'v' && x.s == "ℯ" })
	}
	if !own(g) && !own(key) {
		return vNo, false
	}
	fn := func(x *aNode) bool { return x.op == 'f' }
	if has(g, fn) && !has(key, fn) || inDegrees(g) != inDegrees(key) { // sin(60°) for √3/2, π/6 for 30°
		return vForm, true
	}
	if want == "" || want == "value" {
		return vYes, true
	}
	if _, k := inner(key); k.op == 'd' {
		if _, m := inner(g); m.op == 'd' {
			return form(m.k[0], k.k[0], want), true
		}
		return vForm, true // 60°/2
	}
	if inDegrees(g) {
		return vAsk, true
	}
	return form(atoms(g), atoms(key), want), true
}

// sameSolved: equations that are no polynomials, y = 2sin(x): compared when both have the same letter alone
func sameSolved(a, b, ka, kb *aNode, f M) verdict {
	if ka.op != 'v' {
		ka, kb = kb, ka
	}
	if a.op != 'v' || a.s != ka.s {
		a, b = b, a
	}
	if ka.op != 'v' || a.op != 'v' || a.s != ka.s {
		return vAsk
	}
	return []verdict{vAsk, vNo, vYes}[sameValue(b, kb, f)+1]
}
