// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import "testing"

// Every sign that has a key on the maths pads (p2/public/math/formula.js, kid.js) is read by the marking.
func TestKeySigns(t *testing.T) {
	geo := func(v string) M { return M{"kind": "num", "v": v} }
	for _, c := range []struct {
		f     M
		given string
	}{
		{geo("12"), "3×4"}, {geo("32"), "2^5"}, {geo("2"), "8^(1/3)"}, {geo("2+3π"), "3π+2"}, {geo("-1/2"), "-1/2"}, {geo("49"), "(3+4)²"},
		{M{"kind": "expr", "form": "value", "v": "log_2(5)", "vars": "log"}, "log_2(5)"}, {M{"kind": "expr", "form": "value", "v": "log_2(5)", "vars": "log"}, "log_2 5"},
		{M{"kind": "expr", "v": "cbrt(5)"}, "∛(5)"}, {M{"kind": "expr", "v": "2*x^3", "vars": "x"}, "2·x^3"}, {M{"kind": "expr", "v": "2*x^2", "vars": "x"}, "2x²"},
		{M{"kind": "exprset", "form": "value", "vs": A{"2+sqrt(3)", "2-sqrt(3)"}}, "2±√(3)"}, {M{"kind": "eq", "v": "y=2x+1", "vars": "xy"}, "y=2x+1"},
		{M{"kind": "ineq", "v": "x<=3", "vars": "x"}, "x≤3"}, {M{"kind": "ineq", "v": "x>=3", "vars": "x"}, "x≥3"}, {M{"kind": "ineq", "v": "x<1 or x>4", "vars": "x"}, "x<1 or x>4"},
		{M{"kind": "ineq", "v": "(-∞,3]∪[5,∞)", "vars": "x"}, "(-∞,3]∪[5,∞)"}, {M{"kind": "ineq", "v": "(-∞,3]∪[5,∞)", "vars": "x"}, "(-∞,3] or [5,∞)"},
		{M{"kind": "point", "vs": A{"(1/2, -3)"}}, "(1/2,-3)"}, {M{"kind": "none", "v": "none"}, "none"},
	} {
		if !checkField(c.f, c.given) {
			t.Errorf("%v: %q is not right", c.f, c.given)
		}
	}
}
