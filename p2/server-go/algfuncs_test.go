// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"strings"
	"testing"
)

func fnKey(fns string, m M) M { m["fid"], m["fns"] = "x1", fns; return m }

// Answers with ln, e, sin, cos, tan …, ° and |x| (owner: ready for the books after these). Only a field that says so ("fns") reads them.
// Between two answers: " ; ", as | is a sign here.
func TestAlgebraFunctions(t *testing.T) {
	e := func(fns, v, form string) M { return fnKey(fns, M{"kind": "expr", "v": v, "form": form}) }
	set := func(fns, form string, vs ...string) M { return fnKey(fns, exs(form, vs...)) }
	for _, c := range []algCase{
		// ln, e, log
		{"ln", e("log", "ln(5)", "value"), "ln(5) ; ln 5 ; LN(5) ; -ln(1/5) ; ln(10)-ln(2) ; ln10-ln2 ; log_e(5)", "", "ln(6) ; log(5) ; 5 ; e^5", "ln( ; ln"},
		{"ln with a letter", e("log", "2ln(x)", "value"), "2ln(x) ; 2 ln x ; ln(x)*2 ; ln(x)+ln(x)", "", "ln(2x) ; ln(x)^2 ; ln(x)", "2ln(y)"},
		{"ln 2x is ln(2x)", e("log", "ln(2x)", "value"), "ln(2x) ; ln 2x ; ln 2 + ln x", "", "2ln(x)", ""},
		{"ln squared", e("log", "ln(x)^2+1", "simplify"), "ln(x)^2+1 ; (ln x)^2+1 ; 1+ln²(x) ; ln^2 x + 1", "ln(x)*ln(x)+1", "ln(x^2)+1 ; 2ln(x)+1", ""},
		{"e", e("log", "3e^2", "simplify"), "3e^2 ; 3e² ; 3*e^2 ; e^2*3", "3e*e", "3e ; 9e^2", "3x^2"},
		{"e with a letter", e("log", "2e^(3x)+1", "simplify"), "2e^(3x)+1 ; 1+2*e^(3x)", "2e^x*e^(2x)+1", "2e^3x+1 ; 2e^(3x)", ""},
		{"solve for x", e("log", "ln(7)/2", "value"), "ln(7)/2 ; 1/2 ln 7 ; x=ln(7)/2 ; ln(√7) ; ln(√(7)) ; 0.5ln(7)", "", "ln(7/2) ; 0.97", ""},
		{"a number is asked", e("log", "3", "number"), "3", "log_2(8) ; ln(e^3) ; log(1000)", "log_2(9)", ""},
		{"log base", e("log", "log_2(5)", "value"), "log_2(5) ; log_2 5 ; ln(5)/ln(2) ; log(5)/log(2) ; ln5/ln2", "", "log_5(2) ; log(5)", ""},
		// trigonometry
		{"sin", e("trig", "sin(x)", "value"), "sin(x) ; sin x ; sinx ; SIN(X) ; cos(π/2-x) ; tan x cos x", "", "cos(x) ; -sin(x) ; sin(2x)", "sin ; sin( ; sin(y) ; x sin"},
		{"double angle", e("trig", "2sin(x)cos(x)", "value"), "2sin(x)cos(x) ; 2 sin x cos x ; sin 2x ; sin(2x)", "", "2sin(x) ; sin(x)cos(x)", ""},
		{"squares", e("trig", "sin(x)^2", "simplify"), "sin(x)^2 ; sin^2(x) ; sin²x ; sin²(x) ; (sin x)^2 ; sin^2 x", "sin(x)sin(x)", "sin(x^2) ; 2sin(x) ; cos²x", ""},
		{"worked out", fnKey("trig", M{"kind": "expr", "v": "1", "form": "number", "vars": "x"}), "1", "sin²x+cos²x ; tan(45°) ; sin(π/2)", "sin(x) ; 0 ; tan(45)", ""},
		{"root", e("trig", "√(3)/2", "radical"), "√(3)/2 ; √3/2 ; 1/2√3", "sin(60°) ; cos(π/6) ; sin(π/3)", "1/2 ; √(3) ; sin(60)", ""},
		{"factor", e("trig", "(sin(x)-1)(sin(x)+1)", "factor"), "(sin(x)-1)(sin(x)+1) ; (sin x+1)(sin x-1)", "sin²x-1 ; -cos²x", "(sin(x)-1)^2", ""},
		{"one fraction", e("trig", "sin(x)/(1+cos(x))", "fraction"), "sin(x)/(1+cos(x)) ; sin x/(cos x+1)", "2sin(x)/(2+2cos(x))", "sin(x)/(1-cos(x))", "sin(x)/1+cos(x)"},
		{"the others", e("trig", "sec(x)", "value"), "sec(x) ; 1/cos(x) ; sec x ; csc(π/2-x)", "", "csc(x) ; cot(x) ; cos(x)", ""},
		{"cot", e("trig", "cot(x)", "value"), "cot(x) ; cos(x)/sin(x) ; 1/tan x", "", "tan(x)", ""},
		{"inverse", e("trig", "arcsin(x)", "value"), "arcsin(x) ; arcsin x ; sin^-1(x) ; sin⁻¹(x) ; sin^(-1)(x) ; asin(x) ; π/2-arccos(x)", "", "arccos(x) ; 1/sin(x) ; arctan(x)", ""},
		{"over a line", e("trig", "sin(x/2)", "value"), "sin(x/2)", "", "sin(2x)", "sin x/2"},
		{"degrees", e("trig", "30°", "number"), "30° ; 30.0° ; 30 °", "π/6 ; 60°/2", "60° ; π/3", "30"},
		{"negative degrees", e("trig", "-45°", "number"), "-45° ; -(45°)", "-90°/2", "45°", "-45"},
		{"radians", e("trig", "π/6", "value"), "π/6 ; 1/6π ; x=π/6 ; θ = π/6", "30°", "π/3 ; 30", ""},
		{"θ", e("trig", "2cos(θ)", "value"), "2cos(θ) ; 2 cos θ ; 2cosθ", "", "cos(θ) ; cos(2θ)", "2cos(x)"},
		{"all solutions", e("trig", "π/6+2πn", "value"), "π/6+2πn ; 2πn+π/6 ; π(1/6+2n)", "", "π/6+πn ; π/6", "π/6+2πk"},
		{"several", set("trig", "value", "π/6", "5π/6"), "π/6, 5π/6 ; 5π/6, π/6 ; θ=π/6 or θ=5π/6", "30°, 150°", "π/6 ; π/6, 7π/6", ""},
		{"both", e("trig log", "e^x*sin(x)", "value"), "e^x sin(x) ; sin(x)e^x ; e^x*sin x", "", "e^(x sin(x)) ; e^x cos(x)", ""},
		// |x|
		{"abs", e("abs", "|x-3|", "value"), "|x-3| ; |3-x| ; abs(x-3) ; |-(x-3)| ; √((x-3)^2)", "", "x-3 ; 3-x ; |x+3| ; |x|-3", "|x-3 ; ||"},
		{"abs in a product", e("abs", "2|x||y|", "value"), "2|x||y| ; |2x|*|y| ; |2xy| ; 2|x|*|y|", "", "2xy ; |x|+|y|", ""},
		{"abs in abs", e("abs", "||x|-1|", "value"), "||x|-1| ; |1-|x|| ; |(|x|-1)|", "", "|x|-1 ; |x-1|", ""},
		{"ln |x|", e("log abs", "ln(|x|)", "value"), "ln(|x|) ; ln|x| ; ln |x|", "", "ln(|2x|)", "ln(x)"},
		// the other kinds
		{"equation", fnKey("trig", M{"kind": "eq", "v": "y=2sin(x)"}), "y=2sin(x) ; y = 2 sin x ; 2sin(x)=y", "", "y=sin(x) ; y=2cos(x)", "y=2sin(z) ; y/2=sin(x)"},
		{"equation without functions", fnKey("log", M{"kind": "eq", "v": "y=2x+1"}), "y=2x+1 ; y-2x=1", "", "y=2x", ""},
		{"interval", fnKey("log", M{"kind": "ineq", "v": "x>ln(5)"}), "x>ln(5) ; x>ln 5 ; (ln(5),∞) ; ln(5)<x", "", "x<ln(5) ; x>5 ; x≥ln(5)", ""},
		{"point", fnKey("trig", M{"kind": "point", "vs": A{"(2, π/3)"}}), "(2,π/3) ; (2, 2π/6)", "", "(2,π/6)", ""},
		{"point with a function", fnKey("trig", M{"kind": "point", "vs": A{"(cos(20°), sin(20°))"}}), "(cos(20°),sin(20°)) ; (cos 20°, sin 20°)", "", "(sin(20°),cos(20°))", ""},
	} {
		for i, l := range []string{c.yes, c.form, c.no, c.ask} {
			if l == "" {
				continue
			}
			for _, a := range strings.Split(l, " ; ") {
				if got, want := judge(c.key, a), []verdict{vYes, vForm, vNo, vAsk}[i]; got != want {
					t.Errorf("%s: %q -> %s, want %s", c.name, a, got, want)
				}
			}
		}
	}
}

// A field that does not say so is read as before: letters stay letters, |, ° and θ are not known.
func TestAlgebraFunctionsOff(t *testing.T) {
	k := M{"kind": "expr", "v": "sin", "form": "value", "vars": "insx"}
	if judge(k, "n*i*s") != vYes || judge(k, "sin(x)") != vNo {
		t.Error("s, i, n are letters here")
	}
	for _, a := range []string{"|x|", "30°", "θ"} {
		if judge(ex("x", "value"), a) != vAsk {
			t.Errorf("%q is not known here", a)
		}
	}
	if judge(M{"kind": "expr", "v": "2e", "form": "value"}, "2*e") != vYes || judge(M{"kind": "expr", "v": "2e", "form": "value"}, "5.43656365691809") != vNo {
		t.Error("e is a letter here")
	}
}

// Nothing a child can type may stop the server, also with the functions.
func TestAlgebraFunctionsRubbish(t *testing.T) {
	k := fnKey("log trig abs", M{"kind": "expr", "v": "sin(x)+ln(x)+|x|", "form": "simplify"})
	for _, a := range []string{"|", "||", "|||", strings.Repeat("|", 399), strings.Repeat("|x", 199), "sin", "sinsin", strings.Repeat("sin", 130), "sin^", "sin^-", "sin^-1", "sin^-1^-1 x", "sec^-1(x)", "°", "°°", "x°°", "sin°", "sin(x)°", "ln_", "ln_2(x)", "log_", "log_0(x)", "log_1(x)", "ln(0)", "ln(-1)", "tan(90°)", "tan(π/2)", "e^e^e^e^e", "arcsin(2)", "θ=", "abs", "abs(", "sin(|)|", "(|x)|", "e", "ln()", "sin/2"} {
		if v := judge(k, a); v == vYes || v == vForm {
			t.Errorf("%q -> %s", a, v)
		}
	}
}
