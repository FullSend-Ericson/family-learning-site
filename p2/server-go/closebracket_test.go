// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import "testing"

// D-074 rule 6 (owner): the √ key of the geometry keypad wrote "√(" and a child who left out the last bracket got ✗ for a right value.
// Brackets missing at the end are closed; everything else that cannot be read stays wrong. ² and ³ are powers, there is a key for ² now.
func TestClosingBracket(t *testing.T) {
	num := func(v string) M { return M{"kind": "num", "v": v} }
	set := M{"kind": "set", "vs": A{"sqrt(2)", "3sqrt(5)"}}
	for _, c := range []struct {
		f     M
		given string
		want  bool
	}{
		{num("5sqrt(2)"), "5√(2)", true}, {num("5sqrt(2)"), "5√(2", true}, {num("5sqrt(2)"), "5√2", true}, {num("5sqrt(2)"), "10/√(2", true},
		{num("5sqrt(2)"), "5√(2.", true}, {num("1+sqrt(3)"), "1+√(3", true}, {num("(1+sqrt(5))/2"), "(1+√(5", false}, {num("sqrt(3(4+1))"), "√(3(4+1", true},
		{num("sqrt(3)+1"), "√(3+1", false}, // read as √4: the missing bracket belongs at the end, never inside
		{num("5sqrt(2)"), "5√(3", false}, {num("5sqrt(2)"), "5√(", false}, {num("5sqrt(2)"), "5√()2", false}, {num("5sqrt(2)"), "5√2)", false}, {num("5"), "(", false}, {num("5"), ")5(", false},
		{set, "√(2), 3√(5)", true}, {set, "√(2, 3√(5", true}, {set, "√(2, 3√(6", false},
		{num("25"), "5²", true}, {num("8"), "2³", true}, {num("5"), "√(3²+4²)", true}, {num("5"), "√(3²+4²", true}, {num("25"), "5²²", false},
		{M{"kind": "num", "v": "5sqrt(2)", "unit": "cm"}, "5√(2 cm", true}, {M{"kind": "num", "v": "25", "unit": "cm²"}, "25 cm²", true}, {M{"kind": "num", "v": "25", "unit": "cm²"}, "5² cm²", true},
	} {
		if got := checkField(c.f, c.given); got != c.want {
			t.Errorf("checkField(%v, %q) = %v, want %v", c.f, c.given, got, c.want)
		}
	}
	if old, now, rule := rgField(num("5sqrt(2)"), "5√(2"); old || !now || ruleTitle[rule] != "6 closing bracket at the end" {
		t.Errorf("regrade: %v -> %v by rule %d", old, now, rule)
	}
}
