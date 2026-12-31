// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"strings"
	"testing"
)

// One line: the field of the key, then the answers with the verdict each must get.
// yes = right, form = right value but not the form asked for, no = wrong, ask = not sure: the parent decides.
type algCase struct {
	name string
	key  M
	yes  string // answers separated by " | "
	form string
	no   string
	ask  string
}

func ex(v, form string) M { return M{"fid": "x1", "kind": "expr", "v": v, "form": form} }
func exs(form string, vs ...string) M {
	l := A{}
	for _, v := range vs {
		l = append(l, v)
	}
	return M{"fid": "x1", "kind": "exprset", "vs": l, "form": form}
}

var algCases = []algCase{
	// ---------- one line and more for every form that is asked for ----------
	{"number", ex("-4", "number"), "-4 | −4 | -4. | r=-4 | -4.0 | (-4)", "3-7 | -8/2", "4 | -5 | 0", "abc"},
	{"number (2)", ex("3/2", "number"), "3/2 | 1.5 | 1,5 | 1 1/2 | 1½ | (3)/(2)", "6/4 | 1+1/2", "2/3 | -3/2", ""},
	{"number (3)", ex("1/8", "number"), "1/8 | 0.125 | .125", "2^-3 | 2/16", "8 | -8", ""},
	{"like terms", ex("8x-1", "simplify"), "8x-1 | -1+8x | 8*x-1 | 8·x − 1 | x8-1 | 8X-1 | (8x-1)", "3x+5x-1 | 8x-8+7 | (3x-8)+(5x+7)", "8x+1 | 8x | 7x-1", "8x-1 legos | 8x- | 8x--"},
	{"like terms (2)", ex("-x-2", "simplify"), "-x-2 | -2-x | -(x+2) | -1x-2", "3x-4x-2 | 3x+7-(4x+9)", "x-2 | -x+2", ""},
	{"like terms (3)", ex("-t^2-6t+21", "simplify"), "-t²-6t+21 | 21-6t-t^2 | -t^2 - 6 t + 21", "3(t+7)-t(t+9) | 3t+21-t^2-9t", "t^2-6t+21", ""},
	{"powers", ex("t^7", "simplify"), "t^7 | t⁷ | t^(7)", "t^3*t^4 | t^(3+4) | t*t^6", "t^12 | 7t | t^8", ""},
	{"powers (2)", ex("729x^12", "simplify"), "729x^12 | 3^6x^12 | 3^6*x^12", "(3x^2)^6 | 729(x^2)^6 | 3^6*x^(2*6)", "3x^12 | 18x^12 | 729x^8", ""},
	{"quotient", ex("5/(6z^4)", "simplify"), "5/(6z^4) | 5/(6*z^4) | (5/6)/z^4 | 5/6*1/z^4", "25/(30z^4) | 5/6*z^-4 | 25z^3/(30z^7) | 5z^3/(6z^7)", "5/(6z^3) | 6/(5z^4) | 5z^4/6", "5/6z^4"},
	{"quotient (2)", ex("4x^4/3", "simplify"), "4x^4/3 | 4/3x^4 | (4/3)x^4 | x^4*4/3", "8x^4/6 | 8x^8/(6x^4)", "4x^4 | 3x^4/4", ""},
	{"quotient (3)", ex("-2u^2/3", "simplify"), "-2u^2/3 | -(2u^2)/3 | -(2/3)u^2 | (-2u^2)/3 | 2u^2/(-3)", "-16u^2/24 | -4u^2/6", "2u^2/3", ""},
	{"no negative exponents", ex("1/125", "noneg"), "1/125 | 1/5^3 | 0.008", "5^-3 | 5^(-3)", "-1/125 | -125 | 125", ""},
	{"no negative exponents (2)", ex("2/x^8", "noneg"), "2/x^8 | 2/(x^3*x^5) | 2/x^(8)", "2x^-8 | 2x^(-3)/x^5 | 2*x⁻⁸", "x^8/2 | 1/(2x^8) | -2x^8", ""},
	{"no negative exponents (3)", ex("1/(6r^6)", "noneg"), "1/(6r^6) | (1/6)/r^6", "6^-1*r^-6 | r^-6/6", "r^6/6 | -6r^6", "1/6r^6"},
	{"expand", ex("x^2+9x", "expand"), "x^2+9x | 9x+x² | x^2 + 9*x", "x(x+9) | x*x+9x | x^2+4x+5x", "x^2+9 | x^2-9x", ""},
	{"expand (2)", ex("8x-12", "expand"), "8x-12 | -12+8x", "4(2x-3) | 16x/2-48/4", "8x+12 | 8x-3/4", ""},
	{"expand (3)", ex("x^2+3x+2", "expand"), "x^2+3x+2 | 2+3x+x^2", "(x+1)(x+2) | x^2+x+2x+2", "x^2+2 | x^2+3x", ""},
	{"factor", ex("6(2a-3)", "factor"), "6(2a-3) | (2a-3)6 | -6(3-2a) | -6(-2a+3) | 6*(2a-3)", "2(6a-9) | 12a-18 | 3(4a-6) | 12(a-3/2)", "6(2a+3) | 6(2a-18)", ""},
	{"factor, -1 taken out", ex("4(-2t^2+t+4)", "factor"), "4(-2t^2+t+4) | -4(2t^2-t-4) | 4(4+t-2t^2) | (2t^2-t-4)(-4)", "2(-4t^2+2t+8) | -8t^2+4t+16 | -2(4t^2-2t-8)", "-4(-2t^2+t+4) | 4(2t^2-t-4)", ""},
	{"factor (2)", ex("9z(z^2-3z+3)", "factor"), "9z(z^2-3z+3) | z*9(z^2-3z+3) | (9z)(z²-3z+3)", "9(z^3-3z^2+3z) | z(9z^2-27z+27) | 3z(3z^2-9z+9)", "9z(z^2-3z)", ""},
	{"factor (3)", ex("8x^2(-3+x^3)", "factor"), "(8x^2)(-3+x^3) | 8x^2(x^3-3) | -8x^2(3-x^3)", "8x(x^4-3x) | x^2(8x^3-24)", "8x^2(x^3+3)", ""},
	{"factor (4)", ex("(2x+3)(x-3)", "factor"), "(2x+3)(x-3) | (x-3)(2x+3) | (3-x)(-2x-3) | -(3-x)(2x+3)", "2x(x-3)+3(x-3) | 2x^2-3x-9", "(2x-3)(x-3)", ""},
	{"factor (5)", ex("2r(r-4)(r^2+1)", "factor"), "2r(r-4)(r^2+1) | (r^2+1)*2r*(r-4)", "(2r^2-8r)(r^2+1) | 2(r^2-4r)(r^2+1)", "2r(r+4)(r^2+1)", ""},
	{"factor (6)", ex("2(r+4)(r-7)", "factor"), "2(r+4)(r-7) | 2(r-7)(r+4)", "(2r+8)(r-7) | (r+4)(2r-14)", "2(r-4)(r-7)", ""},
	{"factor (7)", ex("(n+1)(n+2)/2", "factor"), "(n+1)(n+2)/2 | (n+2)(n+1)/2 | 1/2(n+1)(n+2)", "(n^2+3n+2)/2 | n(n+1)/2+n+1 | (n(n+1)+2(n+1))/2", "n(n+1)/2", ""},
	{"lowest fraction", ex("(-x^2+5)/x", "fraction"), "(-x^2+5)/x | (5-x^2)/x | -(x^2-5)/x | (x^2-5)/(-x)", "(-5x^2+25)/(5x) | 5(5-x^2)/(5x)", "(x^2-5)/x | 5-x^2", "5/x-x | -x^2+5/x"},
	{"lowest fraction (2)", ex("7/(3t-8)", "fraction"), "7/(3t-8) | -7/(8-3t)", "7t/(3t^2-8t) | 7t/(t(3t-8)) | 14/(6t-16)", "7/(3t+8)", "7/3t-8"},
	{"lowest fraction (3)", ex("3/(4x)", "fraction"), "3/(4x) | 3/4*1/x | (3/4)/x", "3(x+3)/(4x(x+3)) | 6/(8x) | 3x/(4x^2)", "4x/3 | 3/(4x^2)", "3/4x"},
	{"lowest fraction (4)", ex("(x^2-2)/3", "fraction"), "(x^2-2)/3 | 1/3(x^2-2)", "(3x^2-6)/9 | (x^2-3+1)/3", "(x^2-6)/3 | x^2-2", "x^2/3-2/3"},
	{"lowest fraction (5)", M{"kind": "expr", "v": "9", "form": "fraction", "vars": "x"}, "9 | 9.0", "18/2 | (18-36x)/(2-4x) | 9(1-2x)/(1-2x)", "18 | 1/9 | 9x", "9y"},
	{"lowest fraction (6)", ex("1/(12x)", "fraction"), "1/(12x)", "3x(x-1)/(9x^2(4x-4)) | 3/(36x)", "12x | 1/(12x^2)", "1/12x"},
	{"common denominator", ex("(23y-15)/(15y^2)", "common"), "(23y-15)/(15y^2) | (23y^2-15y)/(15y^3) | (20y^2-15y+3y^2)/(15y^3) | (46y-30)/(30y²)", "4/(3y)-(5-y)/(5y^2) | 20y/(15y^2)-(15-3y)/(15y^2)", "(23y+15)/(15y^2)", ""},
	{"common denominator (2)", ex("(3-6x^2)/(7x)", "common"), "(3-6x^2)/(7x) | (21-42x^2)/(49x) | 3(1-2x^2)/(7x)", "3/(7x)-6x/7 | 3/(7x)-6x^2/(7x)", "(3-6x)/(7x)", "(3-6x^2)/7x"},
	{"single fraction", ex("(5x-2)/(x(x-1))", "common"), "(5x-2)/(x(x-1)) | (5x-2)/(x^2-x) | (3x+2(x-1))/(x(x-1))", "3/(x-1)+2/x", "(5x+2)/(x(x-1))", ""},
	{"single fraction (2)", ex("-1/(z^2(z^2+1))", "common"), "-1/(z^2(z^2+1)) | (-1)/(z^4+z^2) | -1/(z^4+z^2) | (z^2-(z^2+1))/(z^2(z^2+1))", "1/(z^2+1)-1/z^2", "1/(z^2(z^2+1))", ""},
	{"value only", ex("n(n+1)/2", "value"), "n(n+1)/2 | (n^2+n)/2 | n*(n+1)/2 | 1/2n^2+1/2n | 0.5n(n+1)", "", "n(n-1)/2 | n^2", ""},
	{"equal numbers written as an equation", ex("6x^4", "simplify"), "(2x)(3x^3)=6x^4 | 6x^4", "", "(2x)(3x^3)=5x^4", ""},
	{"two answers", exs("value", "1/(3x^3)", "1/(6x^3)"), "1/(3x^3), 1/(6x^3) | 1/(6x^3) and 1/(3x^3) | 1/(6x^3); 1/(3x^3) | {1/(3x^3), 1/(6x^3)} | 1/(3x³) or 1/(6x³) | 1/(3x^3) et 1/(6x^3)", "", "1/(3x^3) | 1/(6x^3), 1/(6x^3) | 1/(3x^3), 1/(6x^3), 1/(12x^3) | no solution", "1/3x^3, 1/6x^3"},
	// ---------- other kinds of answers: several solutions, none, equations, inequalities, points, complex numbers, radicals, logarithms ----------
	{"solutions", exs("value", "3", "-2"), "3, -2 | x=3, x=-2 | x = -2 or x = 3 | {-2; 3}", "", "3 | 3, 2 | ∅", ""},
	{"solutions with a root", exs("value", "1+sqrt(2)", "1-sqrt(2)"), "1±√2 | 1+√2, 1-√2 | x=1±sqrt(2)", "", "1+√2 | ±√2", ""},
	{"no solution", M{"kind": "none"}, "no solution | No solutions. | none | ∅ | no real solutions | pas de solution | aucune solution", "", "0 | 5 | x=2", "blah"},
	{"line", M{"kind": "eq", "v": "y=2x+3"}, "y=2x+3 | 2x-y+3=0 | 2x+3=y | y-3=2x | 4x-2y=-6", "", "y=2x-3 | y=3x+2", "2x+3 | y"},
	{"line, y alone", M{"kind": "eq", "v": "y=2x+3", "form": "solved"}, "y=2x+3 | y=3+2x | 2x+3=y", "2x-y+3=0 | 2y=4x+6", "y=2x", ""},
	{"slope", ex("-2", "number"), "-2 | m=-2", "-10/5 | 10/(-5)", "2 | -1/2", ""},
	{"the line itself", M{"kind": "eq", "v": "3x-2y=-4"}, "3x-2y=-4 | y=3x/2+2 | y=1.5x+2 | 2y=3x+4", "", "y=2x/3+2", ""},
	{"slope of a vertical line", M{"kind": "undef"}, "undefined | not defined | no slope | undef. | non défini", "", "0 | 4.2", "hm"},
	{"inequality", M{"kind": "ineq", "v": "x>=-2"}, "[-2, ∞) | [-2,infinity) | x≥-2 | x>=-2 | -2≤x | [-2,+∞)", "", "(-2,∞) | x>-2 | x≤-2", "-2"},
	{"inequality (2)", M{"kind": "ineq", "v": "x<3"}, "(-∞,3) | x<3 | 3>x | (-inf,3)", "", "(-∞,3] | x>3 | (3,∞)", ""},
	{"inequality (3)", M{"kind": "ineq", "v": "-2<=x<=1"}, "[-2,1] | -2≤x≤1 | x≥-2 and x≤1 | 1>=x>=-2", "", "(-2,1) | x≤1 | -2≤x<1", ""},
	{"union", M{"kind": "ineq", "v": "x<1 or x>4"}, "x<1 or x>4 | (-∞,1)∪(4,∞) | x>4 or x<1 | (-∞,1) U (4,∞)", "", "1<x<4 | x<1", ""},
	{"half plane", M{"kind": "ineq", "v": "y>=2x+1"}, "y≥2x+1 | y-2x≥1 | 2x+1≤y | -2y≤-4x-2", "", "y≤2x+1 | y>2x+1", ""},
	{"point", M{"kind": "point", "vs": A{"(3,-2)"}}, "(3,-2) | (3, -2) | (3; -2) | (6/2,-2)", "", "(-2,3) | (3,2)", "3"},
	{"two points", M{"kind": "point", "vs": A{"(0,1)", "(2,5)"}}, "(0,1), (2,5) | (2,5) and (0,1)", "", "(0,1) | (1,0),(5,2)", ""},
	{"complex number", M{"kind": "expr", "v": "7-6i", "form": "complex"}, "7-6i | -6i+7 | 7 − 6i", "1+9i+6-15i | (1+9i)+(6-15i)", "7+6i | 7-6", ""},
	{"complex number (2)", M{"kind": "expr", "v": "8-i", "form": "complex"}, "8-i | -i+8 | 8-1i", "(2+3i)(1-2i) | 2-i-6i^2", "8+i | -4-i", ""},
	{"complex number (3)", M{"kind": "expr", "v": "3/25+29i/25", "form": "complex"}, "3/25+29i/25 | 3/25+(29/25)i | (3+29i)/25 | 0.12+1.16i", "(5+3i)/(3-4i)", "3/25-29i/25", ""},
	{"logarithm", ex("3", "number"), "3", "log_4(64) | log_4 64", "4 | 16", ""},
	{"logarithm (2)", ex("-4", "number"), "-4", "log_2(1/16)", "4 | 1/4", ""},
	{"logarithm (3)", ex("2^y+4", "value"), "2^y+4 | 4+2^y | x=2^y+4", "", "2^(y+4) | y^2+4", ""},
	{"log stays a log", ex("log_2(5)", "value"), "log_2(5) | log_2 5 | log(5)/log(2) | ln5/ln2", "", "log_5(2) | 2.32", ""},
	{"domain", M{"kind": "ineq", "v": "x>=-2"}, "x≥-2 | [-2,∞)", "", "x≥2", ""},
	{"two solutions of a root", exs("value", "3", "5"), "3, 5 | r=5, r=3", "", "3 | -3, -5", ""},
	{"root of a square (x > 0)", M{"kind": "expr", "v": "x", "form": "simplify", "pos": true}, "x", "sqrt(x^2) | √(x/(1-(x-1)/x))", "x^2 | 1/x | √x", ""},
	{"radical form", ex("4*sqrt(6)", "radical"), "4√6 | 4√(6) | 4sqrt6 | √6*4", "√96 | 2√24 | sqrt(16*6)", "√6 | 6√4", ""},
	{"root below the line", ex("sqrt(2)/2", "radical"), "√2/2 | √(2)/2 | (1/2)√2", "1/√2 | √(1/2)", "√2 | 2/√2", ""},
	{"cube root", M{"kind": "expr", "v": "p*cbrt(p^2)", "form": "radical", "pos": true}, "p∛(p^2) | p*cbrt(p^2) | p^(5/3)", "∛(p^5) | 3p∛(p^2)-2p∛(p^2)", "p∛p | p^(3/5)", ""},
	{"root of a power", M{"kind": "expr", "v": "22t^4*sqrt(t)", "form": "radical", "pos": true}, "22t^4√t | 22t^4*√(t) | 22t^(9/2)", "√(484t^9) | 22√(t^9)", "22t^4 | 22t√t", ""},
	{"pi", ex("6pi", "value"), "6π | 6pi | π*6 | 2*3π", "", "6 | 18.85", ""},
}

func TestAlgebra(t *testing.T) {
	for _, c := range algCases {
		for i, l := range []string{c.yes, c.form, c.no, c.ask} {
			want := []verdict{vYes, vForm, vNo, vAsk}[i]
			if l == "" {
				continue
			}
			for _, a := range strings.Split(l, " | ") {
				if got := judge(c.key, a); got != want {
					t.Errorf("%s: %q -> %s, want %s", c.name, a, got, want)
				}
			}
		}
	}
}

// Nothing a child can type may stop the server or take long.
func TestAlgebraRubbish(t *testing.T) {
	for _, a := range []string{"", " ", "(", ")", "((((((", "^", "x^", "x^^2", "1/0", "x/0", "0/0", "x^99999999", "(x+1)^9999", "((x+1)^60)^60", strings.Repeat("(", 5000), strings.Repeat("(x+1)", 20), "9^9^9^9", "√", "√()", "log", "log_", "log_1 5", "log(-1)", "±", "1±2±3±4±5±6", "=", "==", "a=b=c", "<", "x<", "<<<", "[", "[1", "[1,", "(,)", "∞", "🙂", "x'", "\\frac{1}{2}", "0^0", "0^-1", "x^x^x^x", "1e999", "2^2^2^2^2^2"} {
		for _, c := range algCases {
			if v := judge(c.key, a); v == vYes && a != "∞" {
				t.Errorf("%s: %q must not be right", c.name, a)
			}
		}
	}
}

// The answer of a question with an unsure field waits for the parent; a wrong field decides at once; the hints say why.
func TestAlgebraGrade(t *testing.T) {
	key := M{"type": "exercise", "parts": A{M{"part": "a", "mode": "auto", "fields": A{M{"fid": "a1", "kind": "expr", "v": "8x-1", "form": "simplify"}}},
		M{"part": "b", "mode": "auto", "fields": A{M{"fid": "b1", "kind": "expr", "v": "5/(6z^4)", "form": "simplify"}}}}}
	for _, c := range []struct{ a, b, st, ha, hb string }{
		{"8x-1", "5/(6z^4)", "c", "", ""},
		{"8x-1", "5/6z^4", "pending", "", "ask"},
		{"8x", "5/6z^4", "w", "", "ask"},
		{"3x+5x-1", "5/(6z^4)", "w", "form", ""},
		{"8x-1", "", "w", "", ""},
	} {
		ans := M{"a1": c.a, "b1": c.b}
		res, st, write := gradeQ(key, ans)
		h := hintsOf(key, ans)
		if st != c.st || write || jsStrOr(h["a1"], "") != c.ha || jsStrOr(h["b1"], "") != c.hb {
			t.Errorf("%q %q: %s %v %v", c.a, c.b, st, res, h)
		}
		if _, isBool := res["b1"].(bool); isBool == (c.hb == "ask") {
			t.Errorf("%q: an unsure field has no mark: %v", c.b, res["b1"])
		}
	}
}
