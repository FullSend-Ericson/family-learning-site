// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* algebra: marks algebra answers (kinds expr, exprset, eq, ineq, point, none, undef). The kinds num, set, choice of the geometry book stay in math.go.
   Four verdicts: right; right value but not the form asked for; wrong; not sure (the parent decides, never "wrong").
   Equal is decided exactly (polynomials over the rational numbers) where possible, else with fixed numbers put in for the letters.
   algebra : corrige les réponses d'algèbre ; en cas de doute, c'est le parent qui décide.
   algebra：批代数答案；写法不同但相等算对，形式不对单独提示，拿不准的交给家长。 */

import (
	"errors"
	"math"
	"math/big"
	"math/cmplx"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type verdict int

const (
	vNo verdict = iota
	vYes
	vForm // the value is right, the form asked for is not reached
	vAsk  // not sure: the parent decides
)

func (v verdict) String() string { return []string{"no", "yes", "form", "ask"}[v] }

var algKinds = map[string]bool{"expr": true, "exprset": true, "eq": true, "ineq": true, "point": true, "none": true, "undef": true}

func isAlgebra(f M) bool { return algKinds[jsStrOr(f["kind"], "")] }

func anyAlgebra(l []M) bool {
	for _, f := range l {
		if isAlgebra(f) {
			return true
		}
	}
	return false
}

/* ---------- reading what was typed ---------- */

type tok struct {
	k  byte // n number, v letter, r root, l log, f function (algfuncs.go), or the sign itself
	s  string
	x  *big.Rat
	sp bool // a space before it
}

// aNode: n number, v letter (also π and i), + sum, * product, - minus one kid, / fraction, ^ power, r root (index, radicand), l log (base, number)
// only in a field with "fns" (algfuncs.go): f function s (argument; log also its base), a absolute value, d degrees
type aNode struct {
	op  byte
	k   []*aNode
	x   *big.Rat
	s   string
	mix bool // mixed number 1 1/2
}

// how: the other ways a line can be meant. Only used to say "not sure" instead of "wrong".
type how struct {
	tight, bar, pow bool
	fn              fnSet // the functions this field may have
}

var otherWays = []how{{tight: true}, {bar: true}, {pow: true}, {tight: true, pow: true}}

var errRead = errors.New("cannot read")

var supers = map[rune]string{'⁰': "0", '¹': "1", '²': "2", '³': "3", '⁴': "4", '⁵': "5", '⁶': "6", '⁷': "7", '⁸': "8", '⁹': "9", '⁻': "-", '⁺': "+"}
var halves = map[rune][2]int64{'½': {1, 2}, '⅓': {1, 3}, '⅔': {2, 3}, '¼': {1, 4}, '¾': {3, 4}, '⅕': {1, 5}, '⅖': {2, 5}, '⅗': {3, 5}, '⅘': {4, 5}, '⅙': {1, 6}, '⅚': {5, 6}, '⅛': {1, 8}, '⅜': {3, 8}, '⅝': {5, 8}, '⅞': {7, 8}}
var algSigns = strings.NewReplacer("−", "-", "–", "-", "—", "-", "×", "*", "·", "*", "∙", "*", "•", "*", "⋅", "*", "÷", "/", "⁄", "/", "∕", "/", "**", "^", "’", "'",
	"≤", "<=", "≥", ">=", "⩽", "<=", "⩾", ">=", "=>", ">=", "=<", "<=", "\u00a0", " ", "\u202f", " ")
var reThousand = regexp.MustCompile(`^\d{1,3}(,\d{3})+(\.\d+)?$`)

func algClean(s string) string {
	s = jsTrim(algSigns.Replace(s))
	if strings.HasSuffix(s, ".") {
		s = jsTrim(s[:len(s)-1])
	}
	return s
}

func lexAlg(s string, up bool, fn fnSet) ([]tok, error) {
	if !up {
		s = strings.ToLower(s)
	}
	r, out, sp := []rune(s), []tok{}, false
	add := func(k byte, t string) { out = append(out, tok{k: k, s: t, sp: sp}); sp = false }
	for i := 0; i < len(r); {
		c := r[i]
		if k, t, n := fn.lex(r[i:]); n > 0 {
			add(k, t)
			i += n
			continue
		}
		switch {
		case unicode.IsSpace(c):
			sp = true
			i++
		case c >= '0' && c <= '9' || c == '.':
			j := i
			for j < len(r) && (r[j] >= '0' && r[j] <= '9' || (r[j] == '.' || r[j] == ',') && j+1 < len(r) && r[j+1] >= '0' && r[j+1] <= '9') {
				j++
			}
			if j == i {
				return nil, errRead
			}
			t := string(r[i:j])
			if reThousand.MatchString(t) && !strings.HasPrefix(t, "0") {
				t = strings.ReplaceAll(t, ",", "")
			}
			x, ok := new(big.Rat).SetString(strings.Replace(t, ",", ".", 1))
			if !ok || len(t) > 40 {
				return nil, errRead
			}
			out, sp = append(out, tok{k: 'n', s: t, x: x, sp: sp}), false
			i = j
		case halves[c] != [2]int64{}:
			out, sp = append(out, tok{k: 'n', s: "½", x: big.NewRat(halves[c][0], halves[c][1]), sp: sp}), false
			i++
		case supers[c] != "":
			add('^', "^")
			add('(', "(")
			t := ""
			for i < len(r) && supers[r[i]] != "" {
				t += supers[r[i]]
				i++
			}
			l, err := lexAlg(t, up, 0)
			if err != nil {
				return nil, err
			}
			out = append(out, l...)
			add(')', ")")
		case c == '√':
			add('r', "2")
			i++
		case c == '∛':
			add('r', "3")
			i++
		case c == '∜':
			add('r', "4")
			i++
		case c == 'π':
			add('v', "π")
			i++
		case strings.ContainsRune("+-*/^()_", c):
			add(byte(c), string(c))
			i++
		case c == '[' || c == '{':
			add('(', "(")
			i++
		case c == ']' || c == '}':
			add(')', ")")
			i++
		case c < 128 && unicode.IsLetter(c):
			rest, n := strings.ToLower(string(r[i:min(len(r), i+4)])), 1
			switch {
			case strings.HasPrefix(rest, "sqrt"):
				add('r', "2")
				n = 4
			case strings.HasPrefix(rest, "cbrt"):
				add('r', "3")
				n = 4
			case strings.HasPrefix(rest, "log"):
				add('l', "log")
				n = 3
			case strings.HasPrefix(rest, "ln"):
				add('l', "ln")
				n = 2
			case strings.HasPrefix(rest, "pi"):
				add('v', "π")
				n = 2
			default:
				add('v', string(c))
			}
			i += n
		default:
			return nil, errRead
		}
	}
	return out, nil
}

type algP struct {
	t    []tok
	i    int
	h    how
	bars bool // inside | |: the next | closes it
}

func (p *algP) k() byte {
	if p.i < len(p.t) {
		return p.t[p.i].k
	}
	return 0
}
func nNum(x *big.Rat) *aNode             { return &aNode{op: 'n', x: x} }
func nOp(op byte, kids ...*aNode) *aNode { return &aNode{op: op, k: kids} }
func bad() *aNode                        { panic(errRead) }
func (p *algP) starts(k byte) bool {
	return k == 'n' || k == 'v' || k == '(' || k == 'r' || k == 'l' || k == 'f' || k == '|' && !p.bars
}
func isLit(n *aNode) bool { return n.op == 'n' }
func inner(n *aNode) (neg bool, m *aNode) { // without the minus signs in front
	for n.op == '-' {
		neg, n = !neg, n.k[0]
	}
	return neg, n
}

func (p *algP) sum() *aNode {
	l := []*aNode{}
	for first := true; ; first = false {
		neg := false
		if k := p.k(); k == '+' || k == '-' {
			neg = k == '-'
			p.i++
		} else if !first {
			break
		}
		t := p.term()
		if neg {
			t = nOp('-', t)
		}
		l = append(l, t)
	}
	if len(l) == 1 {
		return l[0]
	}
	return &aNode{op: '+', k: l}
}

func (p *algP) term() *aNode {
	n := p.factor()
	for {
		switch k := p.k(); {
		case k == '*':
			p.i++
			n = nOp('*', n, p.factor())
		case k == '/':
			p.i++
			n = nOp('/', n, p.group())
		case p.starts(k):
			if p.t[p.i].k == 'n' && p.i > 0 && p.t[p.i-1].k == 'n' { // two numbers side by side
				return bad()
			}
			n = nOp('*', n, p.factor())
		default:
			return n
		}
	}
}

// group: what stands below a line or a root: one factor, or (other reading) everything written without a sign.
func (p *algP) group() *aNode {
	n := p.factor()
	for p.h.tight && p.starts(p.k()) {
		n = nOp('*', n, p.factor())
	}
	return n
}

func (p *algP) factor() *aNode {
	if p.k() == '-' {
		p.i++
		return nOp('-', p.factor())
	}
	b := p.prim()
	if p.k() == '°' {
		if b.op == 'f' { // sin(30)°
			return bad()
		}
		p.i++
		b = nOp('d', b)
	}
	if p.k() == '^' {
		p.i++
		return nOp('^', b, p.expo())
	}
	if p.h.pow && b.op == 'v' && p.k() == 'n' && !p.t[p.i].sp {
		return nOp('^', b, p.prim())
	}
	return b
}

func (p *algP) expo() *aNode {
	if p.k() == '-' {
		p.i++
		return nOp('-', p.expo())
	}
	e := p.prim()
	if p.k() == '^' {
		p.i++
		return nOp('^', e, p.expo())
	}
	return e
}

func (p *algP) prim() *aNode {
	if p.i >= len(p.t) {
		return bad()
	}
	t := p.t[p.i]
	p.i++
	switch t.k {
	case 'n':
		if t.x.IsInt() && !strings.ContainsAny(t.s, ".") { // 1½, 1 1/2, 1 296
			if p.k() == 'n' && p.t[p.i].s == "½" {
				p.i++
				return &aNode{op: 'n', x: new(big.Rat).Add(t.x, p.t[p.i-1].x), mix: true}
			}
			if p.i+2 < len(p.t) && p.k() == 'n' && p.t[p.i].sp && p.t[p.i+1].k == '/' && p.t[p.i+2].k == 'n' && p.t[p.i].x.IsInt() && p.t[p.i+2].x.IsInt() && p.t[p.i].x.Cmp(p.t[p.i+2].x) < 0 {
				a, b := p.t[p.i].x.Num(), p.t[p.i+2].x.Num()
				if new(big.Int).GCD(nil, nil, a, b).Cmp(big.NewInt(1)) == 0 {
					p.i += 3
					return &aNode{op: 'n', x: new(big.Rat).Add(t.x, new(big.Rat).SetFrac(a, b)), mix: true}
				}
			}
			for len(t.s) <= 3 && p.k() == 'n' && p.t[p.i].sp && len(p.t[p.i].s) == 3 && p.t[p.i].x.IsInt() {
				t.x = new(big.Rat).Add(new(big.Rat).Mul(t.x, big.NewRat(1000, 1)), p.t[p.i].x)
				p.i++
			}
		}
		if t.s == "½" {
			return nOp('/', nNum(new(big.Rat).SetInt(t.x.Num())), nNum(new(big.Rat).SetInt(t.x.Denom())))
		}
		return nNum(t.x)
	case 'v':
		return &aNode{op: 'v', s: t.s}
	case '(', '|':
		in, end := p.bars, byte(')')
		if p.bars = t.k == '|'; p.bars {
			end = '|'
		}
		n := p.sum()
		if p.k() != end {
			return bad()
		}
		p.i++
		p.bars = in
		if end == '|' {
			return nOp('a', n)
		}
		return n
	case 'f':
		return p.function(t.s)
	case 'r':
		x, _ := new(big.Rat).SetString(t.s)
		var a *aNode
		if p.k() == '(' {
			a = p.prim()
		} else {
			a = p.group()
		}
		return nOp('r', nNum(x), a)
	case 'l':
		base := nNum(big.NewRat(10, 1))
		if t.s == "ln" {
			base = &aNode{op: 'v', s: "ℯ"}
		}
		if p.k() == '_' {
			p.i++
			base = p.prim()
		}
		return nOp('l', base, p.factor())
	}
	return bad()
}

func parseAlg(s string, h how, up bool) (n *aNode, err error) {
	if h.bar { // one line for the whole: everything before / over everything after it
		d, at := 0, -1
		for i, c := range s {
			switch c {
			case '(', '[':
				d++
			case ')', ']':
				d--
			case '/':
				if d == 0 {
					if at >= 0 {
						return nil, errRead
					}
					at = i
				}
			}
		}
		if at < 0 {
			return nil, errRead
		}
		s = "(" + s[:at] + ")/(" + s[at+1:] + ")"
	}
	t, err := lexAlg(s, up, h.fn)
	if err != nil || len(t) == 0 {
		return nil, errRead
	}
	defer func() {
		if recover() != nil {
			n, err = nil, errRead
		}
	}()
	p := &algP{t: t, h: h}
	n = p.sum()
	if p.i != len(t) {
		return nil, errRead
	}
	return n, nil
}

func letters(n *aNode, to map[string]bool) {
	if n.op == 'v' && n.s != "π" && n.s != "ℯ" {
		to[n.s] = true
	}
	for _, k := range n.k {
		letters(k, to)
	}
}

func has(n *aNode, ok func(*aNode) bool) bool {
	if ok(n) {
		return true
	}
	for _, k := range n.k {
		if has(k, ok) {
			return true
		}
	}
	return false
}

/* ---------- exact: polynomials and quotients of polynomials ---------- */

type mono struct {
	c *big.Rat
	e map[string]int
}
type poly map[string]mono // key: the letters with their powers

func eKey(e map[string]int) string {
	l := []string{}
	for v, n := range e {
		if n != 0 {
			l = append(l, v+strconv.Itoa(n))
		}
	}
	sort.Strings(l)
	return strings.Join(l, " ")
}
func (p poly) add(c *big.Rat, e map[string]int) {
	k := eKey(e)
	if o, ok := p[k]; ok {
		c = new(big.Rat).Add(o.c, c)
	}
	if c.Sign() == 0 {
		delete(p, k)
	} else {
		p[k] = mono{c, e}
	}
}
func pConst(x *big.Rat) poly { p := poly{}; p.add(x, map[string]int{}); return p }
func pSum(a, b poly, s int64) poly {
	p := poly{}
	for _, m := range a {
		p.add(m.c, m.e)
	}
	for _, m := range b {
		p.add(new(big.Rat).Mul(m.c, big.NewRat(s, 1)), m.e)
	}
	return p
}

var errBig = errors.New("too big")

const maxDeg = 80

func pMul(a, b poly) (poly, error) {
	if len(a)*len(b) > 40000 {
		return nil, errBig
	}
	p := poly{}
	for _, x := range a {
		for _, y := range b {
			e, d := map[string]int{}, 0
			for v, n := range x.e {
				e[v] += n
			}
			for v, n := range y.e {
				e[v] += n
			}
			for _, n := range e {
				d += n
			}
			c := new(big.Rat).Mul(x.c, y.c)
			if d > maxDeg || c.Num().BitLen() > 3000 || c.Denom().BitLen() > 3000 {
				return nil, errBig
			}
			p.add(c, e)
		}
	}
	return p, nil
}
func (p poly) deg() (d int) {
	for _, m := range p {
		t := 0
		for _, n := range m.e {
			t += n
		}
		d = max(d, t)
	}
	return
}
func (p poly) isConst() bool { return p.deg() == 0 }

// times: p = c*q for a number c
func (p poly) times(q poly) *big.Rat {
	if len(p) != len(q) || len(p) == 0 {
		return nil
	}
	var c *big.Rat
	for k, m := range p {
		o, ok := q[k]
		if !ok {
			return nil
		}
		r := new(big.Rat).Quo(m.c, o.c)
		if c != nil && c.Cmp(r) != 0 {
			return nil
		}
		c = r
	}
	return c
}

// content: the common factor of whole-number coefficients (nil: not all whole), and whether a letter is in every term
func (p poly) content() (g *big.Int, letter bool) {
	g = new(big.Int)
	var low map[string]int
	for _, m := range p {
		if !m.c.IsInt() {
			return nil, false
		}
		g.GCD(nil, nil, g, new(big.Int).Abs(m.c.Num()))
		if low == nil {
			low = map[string]int{}
			for v, n := range m.e {
				low[v] = n
			}
		}
		for v := range low {
			low[v] = min(low[v], m.e[v])
		}
	}
	for _, n := range low {
		letter = letter || n > 0
	}
	return
}

type quot struct{ n, d poly }

var errZero = errors.New("division by zero")
var one = big.NewRat(1, 1)

// exact: the value as a quotient of polynomials; an error when there is a root, a log, i, a letter in an exponent, or it gets too big.
func exact(n *aNode) (quot, error) {
	no := quot{}
	switch n.op {
	case 'n':
		return quot{pConst(n.x), pConst(one)}, nil
	case 'v':
		if n.s == "i" || n.s == "ℯ" {
			return no, errRead
		}
		p := poly{}
		p.add(one, map[string]int{n.s: 1})
		return quot{p, pConst(one)}, nil
	case '-':
		a, err := exact(n.k[0])
		if err != nil {
			return no, err
		}
		return quot{pSum(poly{}, a.n, -1), a.d}, nil
	case '+':
		s := quot{poly{}, pConst(one)}
		for _, k := range n.k {
			a, err := exact(k)
			if err != nil {
				return no, err
			}
			if c := a.d.times(s.d); c != nil { // same denominator: keep the numbers small
				s.n = pSum(s.n, scale(a.n, new(big.Rat).Inv(c)), 1)
				continue
			}
			x, e1 := pMul(s.n, a.d)
			y, e2 := pMul(a.n, s.d)
			d, e3 := pMul(s.d, a.d)
			if err := errors.Join(e1, e2, e3); err != nil {
				return no, err
			}
			s = quot{pSum(x, y, 1), d}
		}
		return s, nil
	case '*', '/':
		a, e1 := exact(n.k[0])
		b, e2 := exact(n.k[1])
		if err := errors.Join(e1, e2); err != nil {
			return no, err
		}
		if n.op == '/' {
			if len(b.n) == 0 {
				return no, errZero
			}
			b.n, b.d = b.d, b.n
		}
		x, e3 := pMul(a.n, b.n)
		y, e4 := pMul(a.d, b.d)
		return quot{x, y}, errors.Join(e3, e4)
	case '^':
		a, e1 := exact(n.k[0])
		b, e2 := exact(n.k[1])
		if err := errors.Join(e1, e2); err != nil {
			return no, err
		}
		if !b.n.isConst() || !b.d.isConst() {
			return no, errRead
		}
		e := new(big.Rat)
		if len(b.n) > 0 {
			e.Quo(b.n[""].c, b.d[""].c)
		}
		if !e.IsInt() || !e.Num().IsInt64() || e.Num().Int64() > 400 || e.Num().Int64() < -400 {
			return no, errRead
		}
		m := e.Num().Int64()
		if m <= 0 && len(a.n) == 0 {
			return no, errZero
		}
		if m < 0 {
			a.n, a.d, m = a.d, a.n, -m
		}
		o := quot{pConst(one), pConst(one)}
		var err error
		for ; m > 0; m-- {
			if o.n, err = pMul(o.n, a.n); err != nil {
				return no, err
			}
			if o.d, err = pMul(o.d, a.d); err != nil {
				return no, err
			}
		}
		return o, nil
	}
	return no, errRead
}

func scale(p poly, c *big.Rat) poly {
	o := poly{}
	for _, m := range p {
		o.add(new(big.Rat).Mul(m.c, c), m.e)
	}
	return o
}

/* ---------- with numbers for the letters ---------- */

var nan = cmplx.NaN()

func fin(z complex128) bool { return !cmplx.IsNaN(z) && !cmplx.IsInf(z) && cmplx.Abs(z) < 1e200 }
func realPow(b, e float64, q int64) float64 { // q: denominator of the exponent, 0 = not known
	if b < 0 && q > 1 && q%2 == 1 {
		v := math.Pow(-b, e)
		if int64(math.Round(e*float64(q)))%2 != 0 {
			v = -v
		}
		return v
	}
	return math.Pow(b, e)
}

func evalAlg(n *aNode, at map[string]float64, cx bool) complex128 {
	k := make([]complex128, len(n.k))
	for i, c := range n.k {
		if k[i] = evalAlg(c, at, cx); !fin(k[i]) {
			return nan
		}
	}
	switch n.op {
	case 'n':
		f, _ := n.x.Float64()
		return complex(f, 0)
	case 'v':
		switch {
		case n.s == "π":
			return math.Pi
		case n.s == "ℯ":
			return math.E
		case n.s == "i" && cx:
			return 1i
		}
		return complex(at[n.s], 0)
	case '-':
		return -k[0]
	case '+':
		s := complex128(0)
		for _, x := range k {
			s += x
		}
		return s
	case '*':
		return k[0] * k[1]
	case '/':
		if cmplx.Abs(k[1]) < 1e-12 {
			return nan
		}
		return k[0] / k[1]
	case '^':
		if imag(k[0]) != 0 {
			if e := real(k[1]); imag(k[1]) == 0 && e == math.Trunc(e) && math.Abs(e) < 200 {
				return cmplx.Pow(k[0], k[1])
			}
			return nan
		}
		if imag(k[1]) != 0 || real(k[0]) == 0 && real(k[1]) <= 0 {
			return nan
		}
		q := int64(0)
		if x, err := exact(n.k[1]); err == nil && x.n.isConst() && x.d.isConst() && len(x.n) > 0 {
			if r := new(big.Rat).Quo(x.n[""].c, x.d[""].c); r.Denom().IsInt64() {
				q = r.Denom().Int64()
			}
		}
		return complex(realPow(real(k[0]), real(k[1]), q), 0)
	case 'r':
		if imag(k[1]) != 0 {
			return nan
		}
		return complex(realPow(real(k[1]), 1/real(k[0]), int64(real(k[0]))), 0)
	case 'a', 'd', 'f':
		return evalFn(n, k)
	case 'l':
		b, x := real(k[0]), real(k[1])
		if imag(k[0]) != 0 || imag(k[1]) != 0 || b <= 0 || b == 1 || x <= 0 {
			return nan
		}
		return complex(math.Log(x)/math.Log(b), 0)
	}
	return nan
}

var tryAt = []float64{0.7312, 1.3177, 2.2391, 3.7713, 0.2893, 5.1337, 1.8219}

// sameValue: 1 equal, 0 not equal, -1 not sure
func sameValue(a, b *aNode, f M) int {
	qa, ea := exact(a)
	qb, eb := exact(b)
	if errors.Is(ea, errZero) {
		return 0
	}
	if ea == nil && eb == nil {
		x, e1 := pMul(qa.n, qb.d)
		y, e2 := pMul(qb.n, qa.d)
		if e1 == nil && e2 == nil {
			return int(b01(len(pSum(x, y, -1)) == 0))
		}
	}
	vs := map[string]bool{}
	letters(a, vs)
	letters(b, vs)
	cx := jsEq(f["form"], "complex")
	if cx {
		delete(vs, "i")
	}
	l := []string{}
	for v := range vs {
		l = append(l, v)
	}
	sort.Strings(l)
	both, gap, rounds := 0, false, 10
	if len(l) > 0 && (has(a, isArc) || has(b, isArc)) {
		rounds = 30 // most numbers have no arcsin
	}
	for r := 0; r < rounds; r++ {
		at := map[string]float64{}
		for i, v := range l {
			at[v] = tryAt[(r+3*i)%len(tryAt)] + 0.01*float64(r)
			if r >= 6 && !truthy(f["pos"]) && (r+i)%2 == 0 {
				at[v] = -at[v]
			}
			if r >= 10 {
				at[v] /= 6
			}
		}
		x, y := evalAlg(a, at, cx), evalAlg(b, at, cx)
		if fin(x) != fin(y) {
			gap = true
		}
		if !fin(x) || !fin(y) {
			continue
		}
		both++
		if cmplx.Abs(x-y) > 1e-10*math.Max(1, math.Max(cmplx.Abs(x), cmplx.Abs(y))) {
			return 0
		}
	}
	if gap || both < 3 {
		return -1
	}
	return 1
}

/* ---------- the form ---------- */

// term: one product, taken apart. ok = only numbers, powers of letters and simplified roots.
type algTerm struct {
	up, down   *big.Int
	nUp, nDown int // numbers other than 1
	dec        bool
	v          map[string]string // letter -> power, "" = more than once
	root       string
	sums       []*aNode // brackets with a sum, above the line
	sumsDown   []*aNode
	exp        bool // a power of e is there
	untidy     bool // powers that are not worked out, negative exponents, roots not simplified
}

func splitTerm(n *aNode, down bool, t *algTerm) {
	num := func(x *big.Rat, lit bool) {
		a, b := x.Num(), x.Denom()
		if b.Cmp(big.NewInt(1)) != 0 {
			if !lit {
				t.untidy = true
			}
			t.dec = true
		}
		if down {
			a, b = b, a
		}
		t.up.Mul(t.up, a)
		t.down.Mul(t.down, b)
		if new(big.Int).Abs(x.Num()).Cmp(x.Denom()) != 0 {
			if down {
				t.nDown++
			} else {
				t.nUp++
			}
		}
	}
	letter := func(v, e string) {
		if _, twice := t.v[v]; twice {
			t.untidy = true
		}
		if strings.HasPrefix(v, "<^(ℯ") { // e^x times e^(2x)
			t.untidy = t.untidy || t.exp
			t.exp = true
		}
		if down {
			e = "/" + e
		}
		t.v[v] = e
	}
	switch n.op {
	case 'n':
		num(n.x, true)
	case 'v':
		letter(n.s, "1")
	case '-':
		t.up.Neg(t.up)
		splitTerm(n.k[0], down, t)
	case '*':
		splitTerm(n.k[0], down, t)
		splitTerm(n.k[1], down, t)
	case '/':
		splitTerm(n.k[0], down, t)
		splitTerm(n.k[1], !down, t)
	case '^':
		b, e := n.k[0], n.k[1]
		if e.op == '/' && isLit(e.k[0]) && isLit(e.k[1]) && b.op == 'v' { // t^(9/2)
			x := new(big.Rat).Quo(e.k[0].x, e.k[1].x)
			if x.Num().Cmp(e.k[0].x.Num()) != 0 {
				t.untidy = true
			}
			letter(b.s, x.RatString())
			return
		}
		switch {
		case !isLit(e) && b.op == 'n':
			letter("^"+algText(b)+"^"+algText(e), "1") // 2^y
		case !isLit(e):
			t.untidy = true
		case b.op == 'v':
			letter(b.s, e.x.RatString())
		case b.op == 'n' && e.x.IsInt() && e.x.Num().IsInt64() && e.x.Num().Int64() < 100:
			num(new(big.Rat).SetInt(new(big.Int).Exp(b.x.Num(), e.x.Num(), nil)), b.x.IsInt())
			if !b.x.IsInt() {
				t.untidy = true
			}
		case b.op == '+' && e.x.IsInt() && e.x.Num().IsInt64() && e.x.Num().Int64() < 20:
			for i := int64(0); i < e.x.Num().Int64(); i++ {
				if down {
					t.sumsDown = append(t.sumsDown, b)
				} else {
					t.sums = append(t.sums, b)
				}
			}
		default:
			t.untidy = true
		}
	case 'r':
		if t.root != "" || down || !rootSimple(n) {
			t.untidy = true
		}
		t.root += "r" + algText(n)
	case 'l':
		t.root += "l" + algText(n)
	case '+':
		if down {
			t.sumsDown = append(t.sumsDown, n)
		} else {
			t.sums = append(t.sums, n)
		}
	}
}

func newTerm(n *aNode) *algTerm {
	t := &algTerm{up: big.NewInt(1), down: big.NewInt(1), v: map[string]string{}}
	splitTerm(n, false, t)
	return t
}

// lowest: the numbers of the term are worked out and have no common factor
func (t *algTerm) lowest() bool {
	return t.nUp <= 1 && t.nDown <= 1 && (t.dec || new(big.Int).GCD(nil, nil, new(big.Int).Abs(t.up), new(big.Int).Abs(t.down)).Cmp(big.NewInt(1)) == 0)
}

// algText: a plain writing of the tree, to compare two pieces
func algText(n *aNode) string {
	switch n.op {
	case 'n':
		return n.x.RatString()
	case 'v':
		return n.s
	}
	l := []string{}
	for _, k := range n.k {
		l = append(l, algText(k))
	}
	return string(n.op) + n.s + "(" + strings.Join(l, ",") + ")"
}

// rootSimple: nothing more can be taken out of the root: no fraction inside, no factor that is a full power
func rootSimple(n *aNode) bool {
	q, err := exact(n.k[1])
	if err != nil || !q.d.isConst() {
		return false
	}
	ix := int(n.k[0].x.Num().Int64())
	p := scale(q.n, new(big.Rat).Inv(q.d[""].c))
	g, _ := p.content()
	if g == nil || g.Sign() == 0 || !g.IsInt64() || len(p) == 1 && p.isConst() && g.Int64() == 1 {
		return false
	}
	for d := int64(2); d < 2000; d++ {
		if x := new(big.Int).Exp(big.NewInt(d), big.NewInt(int64(ix)), nil); x.Cmp(g) > 0 {
			break
		} else if new(big.Int).Mod(g, x).Sign() == 0 {
			return false
		}
	}
	if len(p) == 1 {
		for _, m := range p {
			for _, e := range m.e {
				if e >= ix {
					return false
				}
			}
		}
	}
	return true
}

func sumTerms(n *aNode, neg bool, out []*aNode) []*aNode {
	switch {
	case n.op == '-':
		return sumTerms(n.k[0], !neg, out)
	case n.op == '+':
		for _, k := range n.k {
			out = sumTerms(k, neg, out)
		}
		return out
	}
	return append(out, n)
}

// tidySum: terms that are simplified products, no two alike
func tidySum(n *aNode) bool {
	seen := map[string]bool{}
	for _, k := range sumTerms(n, false, nil) {
		t := newTerm(k)
		if t.untidy || len(t.sums)+len(t.sumsDown) > 0 || !t.lowest() {
			return false
		}
		l := []string{t.root}
		for v, e := range t.v {
			l = append(l, v+"^"+e)
			if strings.HasPrefix(strings.TrimPrefix(e, "/"), "-") || strings.TrimPrefix(e, "/") == "0" {
				return false
			}
		}
		sort.Strings(l)
		s := strings.Join(l, " ")
		if seen[s] || t.up.Sign() == 0 && len(seen) > 0 {
			return false
		}
		seen[s] = true
	}
	return true
}

func isSum(n *aNode) bool { _, m := inner(n); return m.op == '+' }

func yesForm(ok bool) verdict {
	if ok {
		return vYes
	}
	return vForm
}

// prod: product of the brackets and of the rest, above (or below) the line, as written
func prod(n *aNode) (up, down poly, t *algTerm, ok bool) {
	t = newTerm(n)
	side := func(c *big.Int, sums []*aNode, below bool) (poly, bool) {
		p := pConst(new(big.Rat).SetInt(c))
		for v, e := range t.v {
			if strings.HasPrefix(e, "/") != below {
				continue
			}
			x, err := strconv.Atoi(strings.TrimPrefix(e, "/"))
			if err != nil || x < 0 || x > maxDeg {
				return nil, false
			}
			m := poly{}
			m.add(one, map[string]int{v: x})
			if p, err = pMul(p, m); err != nil {
				return nil, false
			}
		}
		for _, s := range sums {
			q, err := exact(s)
			if err != nil || !q.d.isConst() || has(s, func(x *aNode) bool { return x.op == '/' && !constant(x.k[1]) }) {
				return nil, false
			}
			if p, err = pMul(p, scale(q.n, new(big.Rat).Inv(q.d[""].c))); err != nil {
				return nil, false
			}
		}
		return p, true
	}
	up, ok1 := side(t.up, t.sums, false)
	down, ok2 := side(t.down, t.sumsDown, true)
	return up, down, t, ok1 && ok2 && t.root == ""
}

func constant(n *aNode) bool { v := map[string]bool{}; letters(n, v); return len(v) == 0 }

// oneBar: one product or one fraction (not a sum of fractions), nothing with a letter below a line inside a bracket
func oneBar(n *aNode) bool {
	if isSum(n) {
		q, err := exact(n)
		return err == nil && q.d.isConst() && !has(n, func(x *aNode) bool { return x.op == '/' })
	}
	t := newTerm(n)
	for _, s := range append(append([]*aNode{}, t.sums...), t.sumsDown...) {
		if has(s, func(x *aNode) bool { return x.op == '/' && !constant(x.k[1]) }) {
			return false
		}
	}
	return !has(n, negPower)
}

func negPower(x *aNode) bool {
	if x.op != '^' {
		return false
	}
	z := evalAlg(x.k[1], nil, false)
	return constant(x.k[1]) && fin(z) && real(z) < 0
}

// form: the value of g is right; is it written the way the question asks?
func form(g, key *aNode, want string) verdict {
	if v, done := formFn(g, key, want); done {
		return v
	}
	_, m := inner(g)
	switch want {
	case "", "value":
		return vYes
	case "number":
		if isLit(m) {
			return vYes
		}
		if m.op != '/' || !isLit(m.k[0]) {
			if m.op != '/' {
				return vForm
			}
		}
		_, a := inner(m.k[0])
		nb, b := inner(m.k[1])
		return yesForm(isLit(a) && isLit(b) && a.x.IsInt() && b.x.IsInt() && !nb && b.x.Num().Cmp(big.NewInt(1)) != 0 && new(big.Int).GCD(nil, nil, new(big.Int).Abs(a.x.Num()), b.x.Num()).Cmp(big.NewInt(1)) == 0)
	case "noneg":
		return yesForm(!has(g, negPower))
	case "expand":
		return yesForm(tidySum(g))
	case "simplify", "radical":
		if tidySum(g) {
			return vYes
		}
		if !isSum(g) { // one fraction or product with brackets: 4(x+2), (x+1)/(x+2)
			if want == "simplify" && has(key, func(x *aNode) bool { return x.op == '/' && !constant(x.k[1]) }) && len(newTerm(key).sums)+len(newTerm(key).sumsDown) > 0 {
				return form(g, key, "fraction")
			}
			if t := newTerm(g); len(t.sums) > 0 && !t.untidy && t.lowest() {
				for _, s := range append(append([]*aNode{}, t.sums...), t.sumsDown...) {
					if !tidySum(s) {
						return vForm
					}
				}
				return vAsk
			}
		}
		return vForm
	case "complex":
		if m.op == '/' && isLit(m.k[1]) && isSum(m.k[0]) {
			g = m.k[0]
		}
		return yesForm(tidySum(g) && !has(g, func(x *aNode) bool {
			return x.op == '^' && x.k[0].op == 'v' || x.op == '/' && has(x.k[1], func(y *aNode) bool { return y.op == 'v' })
		}))
	case "factor":
		_, _, t, ok := prod(g)
		_, _, k, _ := prod(key)
		if !ok || t.untidy && len(t.sums) == 0 || len(t.sumsDown) > len(k.sumsDown) || len(t.sums) < len(k.sums) {
			return vForm
		}
		for _, s := range t.sums {
			q, err := exact(s)
			if err != nil || !tidySum(s) {
				return vForm
			}
			c, letter := scale(q.n, new(big.Rat).Inv(q.d[""].c)).content()
			if letter || c == nil || c.Cmp(big.NewInt(1)) != 0 {
				return vForm
			}
		}
		return vYes
	case "fraction":
		if isLit(m) {
			return vYes
		}
		if isSum(g) {
			q, err := exact(key)
			if err == nil && q.d.isConst() && !has(key, func(x *aNode) bool { return x.op == '/' }) {
				return yesForm(tidySum(g))
			}
			if tidySum(g) { // 5/x - x: simplified, but not one fraction
				return vAsk
			}
			return vForm
		}
		n, d, t, ok := prod(g)
		kn, kd, _, kok := prod(key)
		if !ok || !kok || t.untidy && len(t.sums)+len(t.sumsDown) == 0 || n.deg() > kn.deg() || d.deg() > kd.deg() || has(g, negPower) {
			return vForm
		}
		for _, s := range append(append([]*aNode{}, t.sums...), t.sumsDown...) {
			if !tidySum(s) {
				return vForm
			}
		}
		a, _ := n.content()
		b, _ := d.content()
		return yesForm(a != nil && b != nil && new(big.Int).GCD(nil, nil, a, b).Cmp(big.NewInt(1)) == 0)
	case "common":
		return yesForm(oneBar(g))
	}
	return vAsk
}

/* ---------- the kinds ---------- */

var reNone = regexp.MustCompile(`(?i)^(no|none|∅|Ø|\{\s*\}|(there (is|are) )?(no|none)( real)? (solutions?|answers?|roots?)|(il n'y a )?(pas de|aucune) solution( réelle)?|impossible|empty( set)?)$`)
var reUndef = regexp.MustCompile(`(?i)^((it )?(is )?(undefined|undef|not defined|infinite|non définie?|pas définie?|does not exist|doesn't exist|n'existe pas)|(it has |there is )?no slope|(il n'y a )?pas de pente)$`)
var reWordAnd = regexp.MustCompile(`(?i)\s+(?:and|et|&)\s+`)
var reWordOr = regexp.MustCompile(`(?i)\s+(?:or|ou)\s+`)
var reDigit = regexp.MustCompile(`\d`)
var reOneLetter = regexp.MustCompile(`^[a-zA-Z]$`)

// cut: split at these signs, but not inside brackets
func cut(s, seps string) []string {
	out, d, b := []string{}, 0, 0
	for i, c := range s {
		switch {
		case strings.ContainsRune("([{", c):
			d++
		case strings.ContainsRune(")]}", c):
			d--
		case d == 0 && strings.ContainsRune(seps, c):
			out = append(out, s[b:i])
			b = i + len(string(c))
		}
	}
	return append(out, s[b:])
}

func hasUpper(s string) bool { return strings.ToLower(s) != s }

func keyNode(v string, fn fnSet) *aNode {
	n, err := parseAlg(algClean(v), how{fn: fn}, hasUpper(v))
	if err != nil {
		return nil
	}
	return n
}

// judge: one answer field of an algebra kind.
func judge(f M, given any) verdict {
	g := algClean(jsStrOr(given, ""))
	if g == "" {
		return vNo
	}
	if len(g) > 400 {
		return vAsk
	}
	fn := fnsOf(f)
	v := judgeAs(f, g, how{fn: fn})
	if v == vNo {
		for _, h := range otherWays {
			h.fn = fn
			if w := judgeAs(f, g, h); w == vYes || w == vForm {
				return vAsk
			}
		}
	}
	return v
}

func judgeAs(f M, g string, h how) verdict {
	switch jsStrOr(f["kind"], "") {
	case "expr":
		return judgeExpr(f, jsStrOr(f["v"], ""), g, h)
	case "exprset":
		return judgeSet(f, g, h)
	case "eq":
		return judgeEq(f, g, h)
	case "ineq":
		return judgeIneq(f, g, h)
	case "point":
		return judgePoints(f, g, h)
	case "none":
		return judgeWord(reNone, g)
	case "undef":
		return judgeWord(reUndef, g)
	}
	return vAsk
}

func judgeWord(re *regexp.Regexp, g string) verdict {
	if re.MatchString(g) {
		return vYes
	}
	if reDigit.MatchString(g) || re != reNone && reNone.MatchString(g) {
		return vNo
	}
	return vAsk
}

func judgeExpr(f M, v, g string, h how) verdict {
	key := keyNode(v, h.fn)
	if key == nil {
		return vAsk
	}
	if reNone.MatchString(g) || reUndef.MatchString(g) {
		return vNo
	}
	known := map[string]bool{}
	letters(key, known)
	own := len(known)
	for _, c := range jsStrOr(f["vars"], "") { // letters of the question
		known[string(c)] = true
	}
	parts := strings.Split(g, "=")
	if p := jsTrim(parts[0]); len(parts) > 1 && (reOneLetter.MatchString(p) || h.fn.greek(p)) && (own == 0 || !has(key, func(x *aNode) bool { return x.op == 'v' && strings.EqualFold(x.s, p) })) {
		parts = parts[1:] // x = ...
	}
	out := vAsk
	for _, p := range parts {
		n, err := parseAlg(p, h, hasUpper(v))
		if err != nil {
			return vAsk
		}
		vs := map[string]bool{}
		letters(n, vs)
		for x := range vs {
			if !known[x] && !(x == "i" && jsEq(f["form"], "complex")) {
				return vAsk
			}
		}
		switch sameValue(n, key, f) {
		case 0:
			if h.fn != 0 && forgotDegrees(n, key, f) {
				return vAsk
			}
			return vNo
		case -1:
			return vAsk
		}
		out = form(n, key, jsStrOr(f["form"], ""))
	}
	return out
}

func judgeSet(f M, g string, h how) verdict {
	if reNone.MatchString(g) {
		return vNo
	}
	g = reWordOr.ReplaceAllString(reWordAnd.ReplaceAllString(g, ";"), ";")
	if strings.HasPrefix(g, "{") && strings.HasSuffix(g, "}") {
		g = g[1 : len(g)-1]
	}
	parts := []string{}
	for _, p := range cut(g, ",;") {
		if p = jsTrim(p); p == "" {
			continue
		} else if strings.Contains(p, "±") {
			parts = append(parts, strings.ReplaceAll(p, "±", "+"), strings.ReplaceAll(p, "±", "-"))
		} else {
			parts = append(parts, p)
		}
	}
	want := strList(f["vs"])
	m, sure := make([][]verdict, len(parts)), true
	for i, p := range parts {
		m[i] = make([]verdict, len(want))
		readable := false
		for j, w := range want {
			m[i][j] = judgeExpr(f, w, p, h)
			readable = readable || m[i][j] != vAsk
		}
		sure = sure && readable
	}
	if !sure {
		return vAsk
	}
	if len(parts) != len(want) {
		return vNo
	}
	used, out := make([]bool, len(want)), vYes
	for i := range parts {
		at := -1
		for j := range want {
			if !used[j] && (m[i][j] == vYes || m[i][j] == vForm) {
				at = j
				break
			}
		}
		if at < 0 {
			for j := range want {
				if m[i][j] == vAsk {
					return vAsk
				}
			}
			return vNo
		}
		used[at] = true
		if m[i][at] == vForm {
			out = vForm
		}
	}
	return out
}

// sides: left minus right of an equation or inequality, as a quotient of polynomials
func sides(l, r string, h how, up bool) (a, b *aNode, q quot, err error) {
	a, e1 := parseAlg(l, h, up)
	b, e2 := parseAlg(r, h, up)
	if err = errors.Join(e1, e2); err == nil {
		q, err = exact(nOp('+', a, nOp('-', b)))
	}
	return
}

func judgeEq(f M, g string, h how) verdict {
	v := algClean(jsStrOr(f["v"], ""))
	kp, gp := strings.Split(v, "="), strings.Split(g, "=")
	if len(kp) != 2 || len(gp) != 2 {
		return vAsk
	}
	ka, kb, kq, err := sides(kp[0], kp[1], how{fn: h.fn}, hasUpper(v))
	if ka == nil || kb == nil || err != nil && h.fn == 0 {
		return vAsk
	}
	a, b, q, e2 := sides(gp[0], gp[1], h, hasUpper(v))
	if a == nil || b == nil || e2 != nil && h.fn == 0 {
		return vAsk
	}
	known, vs := map[string]bool{}, map[string]bool{}
	letters(ka, known)
	letters(kb, known)
	letters(a, vs)
	letters(b, vs)
	for x := range vs {
		if !known[x] {
			return vAsk
		}
	}
	if err != nil || e2 != nil {
		return sameSolved(a, b, ka, kb, f)
	}
	if q.n.times(kq.n) == nil {
		return vNo
	}
	if !q.d.isConst() {
		return vAsk
	}
	if jsEq(f["form"], "solved") {
		alone := func(x, y *aNode) bool {
			return x.op == 'v' && x.s == ka.s && !has(y, func(z *aNode) bool { return z.op == 'v' && z.s == x.s }) && tidySum(y)
		}
		return yesForm(alone(a, b) || alone(b, a))
	}
	return vYes
}

func judgePoints(f M, g string, h how) verdict {
	read := func(s string, h how) [][]*aNode {
		s = reWordAnd.ReplaceAllString(s, ",")
		out := [][]*aNode{}
		for _, p := range cut(s, ",;") {
			p = jsTrim(p)
			if !strings.HasPrefix(p, "(") || !strings.HasSuffix(p, ")") {
				return nil
			}
			p = p[1 : len(p)-1]
			l := cut(p, ";")
			if len(l) == 1 {
				l = cut(p, ",")
			}
			if len(l) < 2 {
				return nil
			}
			pt := []*aNode{}
			for _, c := range l {
				n, err := parseAlg(c, h, false)
				if err != nil {
					return nil
				}
				pt = append(pt, n)
			}
			out = append(out, pt)
		}
		return out
	}
	want, got := read(strings.Join(strList(f["vs"]), ","), how{fn: h.fn}), read(g, h)
	if want == nil || got == nil {
		return vAsk
	}
	if len(want) != len(got) {
		return vNo
	}
	used := make([]bool, len(want))
next:
	for _, p := range got {
	try:
		for j, w := range want {
			if used[j] || len(w) != len(p) {
				continue
			}
			for i := range w {
				if sameValue(p[i], w[i], f) != 1 {
					continue try
				}
			}
			used[j] = true
			continue next
		}
		return vNo
	}
	return vYes
}

/* ---------- inequalities ---------- */

// numSet: numbers that satisfy it, as a test, with the places where the test can change
type numSet struct {
	in    func(float64) bool
	ends  []float64
	alone bool // the letter stands alone
	v     string
}

func close9(a, b float64) bool {
	return a == b || math.Abs(a-b) < 1e-9*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

func numOf(n *aNode) (float64, bool) {
	z := evalAlg(n, nil, false)
	return real(z), constant(n) && fin(z)
}

var reIneq = regexp.MustCompile(`<=|>=|<|>`)
var reInf = regexp.MustCompile(`(?i)\s*(\+|-)?\s*(∞|infinity|infini|inf|oo)\s*`)
var reIn = regexp.MustCompile(`(?i)^[a-z]\s*(∈|in)\s*`)
var reUnion = regexp.MustCompile(`(?i)([)\]\[])\s*(?:u|∪)\s*([(\[\]])`)
var reAll = regexp.MustCompile(`(?i)^(ℝ|all real numbers|all reals|all numbers|tous les réels)$`)

func endOf(s string, h how) (float64, bool) {
	if m := reInf.FindStringSubmatch(s); m != nil && m[0] == s {
		return math.Inf(map[string]int{"-": -1}[m[1]]*2 + 1), true
	}
	n, err := parseAlg(s, h, false)
	if err != nil {
		return 0, false
	}
	return numOf(n)
}

func half(op string, e float64) func(float64) bool {
	return func(x float64) bool {
		if close9(x, e) {
			return strings.HasSuffix(op, "=")
		}
		return (x < e) == (op[0] == '<')
	}
}

var flip = map[string]string{"<": ">", ">": "<", "<=": ">=", ">=": "<="}

func readSet(s string, h how) (*numSet, bool) {
	s = jsTrim(s)
	if reAll.MatchString(s) {
		return &numSet{in: func(float64) bool { return true }, alone: true}, true
	}
	s = reIn.ReplaceAllString(s, "")
	s = reUnion.ReplaceAllString(s, "$1 or $2")
	join := func(l []string, and bool) (*numSet, bool) {
		o := &numSet{alone: true}
		fs := []func(float64) bool{}
		for _, p := range l {
			x, ok := readSet(p, h)
			if !ok || x.v != "" && o.v != "" && x.v != o.v {
				return nil, false
			}
			if x.v != "" {
				o.v = x.v
			}
			o.alone = o.alone && x.alone
			o.ends, fs = append(o.ends, x.ends...), append(fs, x.in)
		}
		o.in = func(x float64) bool {
			for _, f := range fs {
				if f(x) != and {
					return !and
				}
			}
			return and
		}
		return o, true
	}
	if l := reWordOr.Split(s, -1); len(l) > 1 {
		return join(l, false)
	}
	if l := reWordAnd.Split(s, -1); len(l) > 1 {
		return join(l, true)
	}
	ops := reIneq.FindAllString(s, -1)
	if len(ops) == 0 { // [a, b)
		if len(s) < 3 || !strings.ContainsRune("([]", rune(s[0])) || !strings.ContainsRune(")][", rune(s[len(s)-1])) {
			return nil, false
		}
		in := s[1 : len(s)-1]
		l := cut(in, ";")
		if len(l) == 1 {
			l = cut(in, ",")
		}
		if len(l) != 2 {
			return nil, false
		}
		a, ok1 := endOf(l[0], h)
		b, ok2 := endOf(l[1], h)
		if !ok1 || !ok2 || a >= b {
			return nil, false
		}
		o, lo, hi := &numSet{alone: true}, ">", "<"
		if s[0] == '[' {
			lo = ">="
		}
		if s[len(s)-1] == ']' {
			hi = "<="
		}
		for _, e := range []float64{a, b} {
			if !math.IsInf(e, 0) {
				o.ends = append(o.ends, e)
			}
		}
		o.in = func(x float64) bool {
			return (math.IsInf(a, 0) || half(lo, a)(x)) && (math.IsInf(b, 0) || half(hi, b)(x))
		}
		return o, true
	}
	p := reIneq.Split(s, -1)
	if len(ops) > 2 || len(ops) == 2 && ops[0][0] != ops[1][0] {
		return nil, false
	}
	o, fs := &numSet{alone: true}, []func(float64) bool{}
	for i, op := range ops {
		a, b, q, err := sides(p[i], p[i+1], h, false)
		if a == nil || b == nil {
			return nil, false
		}
		vs := map[string]bool{}
		letters(a, vs)
		letters(b, vs)
		if len(vs) != 1 {
			return nil, false
		}
		for v := range vs {
			if o.v != "" && o.v != v {
				return nil, false
			}
			o.v = v
		}
		var e float64
		if x, ok := numOf(b); ok && a.op == 'v' {
			e = x
		} else if x, ok := numOf(a); ok && b.op == 'v' {
			e, op = x, flip[op]
		} else {
			if err != nil || !q.d.isConst() || q.n.deg() != 1 {
				return nil, false
			}
			o.alone = false
			c, k, pi := new(big.Rat), new(big.Rat), new(big.Rat) // c·x + k + pi·π
			for _, m := range q.n {
				if m.e[o.v] != 0 {
					c = m.c
				} else if m.e["π"] != 0 {
					pi = m.c
				} else {
					k = m.c
				}
			}
			if c.Sign() == 0 { // the letter is gone: x-x+π<2
				return nil, false
			}
			if new(big.Rat).Quo(c, q.d[""].c).Sign() < 0 {
				op = flip[op]
			}
			e, _ = new(big.Rat).Neg(new(big.Rat).Quo(k, c)).Float64()
			if pi.Sign() != 0 {
				x, _ := new(big.Rat).Quo(pi, c).Float64()
				e -= x * math.Pi
			}
		}
		o.ends, fs = append(o.ends, e), append(fs, half(op, e))
	}
	o.in = func(x float64) bool {
		for _, f := range fs {
			if !f(x) {
				return false
			}
		}
		return true
	}
	return o, true
}

func judgeIneq(f M, g string, h how) verdict {
	v := algClean(jsStrOr(f["v"], ""))
	if n, err := parseAlg(reIneq.Split(v, 2)[0], how{fn: h.fn}, false); err == nil && len(reIneq.FindAllString(v, -1)) == 1 {
		if r, err := parseAlg(reIneq.Split(v, 2)[1], how{fn: h.fn}, false); err == nil {
			vs := map[string]bool{}
			letters(n, vs)
			letters(r, vs)
			if len(vs) > 1 {
				return judgeHalfPlane(v, g, h)
			}
		}
	}
	w, ok := readSet(v, how{fn: h.fn})
	if !ok {
		return vAsk
	}
	x, ok := readSet(g, h)
	if !ok || x.v != "" && w.v != "" && x.v != w.v {
		return vAsk
	}
	e := append(append([]float64{}, w.ends...), x.ends...)
	sort.Float64s(e)
	at := []float64{0}
	for i, a := range e {
		at = append(at, a)
		if i == 0 {
			at = append(at, a-1)
		}
		if i == len(e)-1 {
			at = append(at, a+1)
		} else if !close9(a, e[i+1]) {
			at = append(at, (a+e[i+1])/2)
		}
	}
	for _, a := range at {
		if w.in(a) != x.in(a) {
			return vNo
		}
	}
	return yesForm(x.alone)
}

func judgeHalfPlane(v, g string, h how) verdict {
	read := func(s string, h how) (poly, string, bool) {
		op, p := reIneq.FindAllString(s, -1), reIneq.Split(s, -1)
		if len(op) != 1 {
			return nil, "", false
		}
		_, _, q, err := sides(p[0], p[1], h, false)
		if err != nil || !q.d.isConst() {
			return nil, "", false
		}
		return scale(q.n, new(big.Rat).Inv(q.d[""].c)), op[0], true
	}
	k, kop, ok1 := read(v, how{fn: h.fn})
	x, xop, ok2 := read(g, h)
	if !ok1 || !ok2 {
		return vAsk
	}
	c := x.times(k)
	if c == nil {
		return vNo
	}
	if c.Sign() < 0 {
		xop = flip[xop]
	}
	if xop != kop {
		return vNo
	}
	return vYes
}

// hintsOf: why a field is not marked right: form = right value, other form asked for; ask = the parent looks at it. Stored with the check (a new, optional field).
func hintsOf(key, ans M) M {
	o := M{}
	for _, pv := range asA(key["parts"]) {
		p := asM(pv)
		if !jsEq(p["mode"], "auto") {
			continue
		}
		for _, fv := range asA(p["fields"]) {
			if f := asM(fv); isAlgebra(f) {
				switch judge(f, ans[jsStr(f["fid"])]) {
				case vForm:
					o[jsStr(f["fid"])] = "form"
				case vAsk:
					o[jsStr(f["fid"])] = "ask"
				}
			}
		}
	}
	return o
}

// waits: a written part that a parent must read before the question is marked (key part "wait": true).
func waits(key M) bool {
	for _, pv := range asA(key["parts"]) {
		if p := asM(pv); !jsEq(p["mode"], "auto") && truthy(p["wait"]) {
			return true
		}
	}
	return false
}
