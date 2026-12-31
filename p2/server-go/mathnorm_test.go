// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"strings"
	"testing"
)

// F2.1: maths answer checking (math.go clean, evalExpr, checkField, gradeQ). One row per way of writing an answer.
// want is what a maths teacher expects. A row with bug != "" is a case where the code does something else: it is skipped
// with "BUG: ..." (tests only, the code is not changed here).
// F2.1 : vérification des réponses de maths. F2.1：数学答案判定的表格测试。

type normCase struct {
	name  string
	field M
	given any
	want  bool
	bug   string
}

func num(v string) M               { return M{"fid": "x1", "kind": "num", "v": v} }
func numTol(v string, t float64) M { return M{"fid": "x1", "kind": "num", "v": v, "tol": t} }
func set(vs ...string) M {
	a := A{}
	for _, v := range vs {
		a = append(a, v)
	}
	return M{"fid": "x1", "kind": "set", "vs": a}
}
func choice(v string) M { return M{"fid": "x1", "kind": "choice", "v": v} }

// numU, setU: fields with a unit, as in keys.json (D-034 rule 2).
func numU(v, u string) M { return M{"fid": "x1", "kind": "num", "v": v, "unit": u} }
func setU(u string, vs ...string) M {
	m := set(vs...)
	m["unit"] = u
	return m
}

func TestCheckFieldTable(t *testing.T) {
	cases := []normCase{
		// integers
		{"integer", num("16"), "16", true, ""},
		{"integer as a JSON number", num("16"), 16.0, true, ""},
		{"integer, leading zero", num("16"), "016", true, ""},
		{"integer, plus sign", num("16"), "+16", true, ""},
		{"integer written 16.0", num("16"), "16.0", true, ""},
		{"integer, spaces around", num("16"), "  16  ", true, ""},
		{"integer, wrong", num("16"), "15", false, ""},
		{"integer, thousands with a comma", num("1500"), "1,500", true, ""},
		{"integer, thousands with a space", num("1000"), "1 000", true, ""},
		{"integer, scientific", num("1000"), "1e3", true, ""},
		// decimals
		{"decimal with a point", num("3.5"), "3.5", true, ""},
		{"decimal without the 0", num("0.5"), ".5", true, ""},
		{"decimal with a comma (French)", num("3.5"), "3,5", true, ""},
		// D-034 rule 1: one number, a comma is a decimal point or a thousands separator; a set keeps the comma as separator
		{"comma: 1,500 read as thousands", num("1500"), "1,500", true, ""},
		{"comma: 1,500 read as 1.5", num("1.5"), "1,500", true, ""},
		{"comma: 1,500 is neither 15 nor 150", num("150"), "1,500", false, ""},
		{"comma: 0,75", num("3/4"), "0,75", true, ""},
		{"comma: negative -2,5", num("-2.5"), "-2,5", true, ""},
		{"comma: 1,500,000 thousands", num("1500000"), "1,500,000", true, ""},
		{"comma: two commas are not a decimal", num("1.5"), "1,5,0", false, ""},
		{"comma: wrong value", num("3.5"), "3,6", false, ""},
		{"comma: in a set it separates", set("3", "5"), "3,5", true, ""},
		{"comma: in a set it is not a decimal", set("3.5"), "3,5", false, ""},
		{"decimal key, fraction given", num("0.75"), "3/4", true, ""},
		{"decimal rounded, no tolerance", num("3.14159"), "3.14", false, ""},
		{"decimal inside the tolerance", numTol("10", .5), "10.4", true, ""},
		{"decimal outside the tolerance", numTol("10", .5), "10.6", false, ""},
		// fractions and mixed numbers
		{"fraction", num("3/4"), "3/4", true, ""},
		{"fraction with spaces", num("3/4"), "3 / 4", true, ""},
		{"fraction not reduced", num("3/4"), "6/8", true, ""},
		{"fraction as a decimal", num("3/4"), "0.75", true, ""},
		{"fraction, unicode ¾", num("3/4"), "¾", true, ""},
		{"fraction, wrong", num("3/4"), "4/3", false, ""},
		{"fraction key 72/7", num("72/7"), "72/7", true, ""},
		{"mixed number", num("11/4"), "2 3/4", true, ""},
		{"mixed number, unicode", num("11/4"), "2¾", true, ""},
		{"mixed number, negative", num("-11/4"), "-2 3/4", true, ""},
		{"mixed number 1 1/2", num("1.5"), "1 1/2", true, ""},
		{"division by zero", num("1"), "1/0", false, ""},
		// negative numbers
		{"negative", num("-5"), "-5", true, ""},
		{"negative, unicode minus", num("-5"), "−5", true, ""},
		{"negative, en dash", num("-5"), "–5", true, ""},
		{"negative, space after the sign", num("-5"), "- 5", true, ""},
		{"negative, sign missing", num("-5"), "5", false, ""},
		{"double minus", num("5"), "--5", true, ""},
		// units
		{"degrees sign", num("65"), "65°", true, ""},
		{"degrees º", num("65"), "65º", true, ""},
		{"degrees, deg", num("65"), "65 deg", true, ""},
		{"degrees, deg stuck", num("65"), "65deg", true, ""},
		{"degrees, word", num("65"), "65 degrees", true, ""},
		{"degrees, tolerance of a measured angle", numTol("90", 3), "88°", true, ""},
		{"cm with a space", num("12"), "12 cm", true, ""},
		{"cm stuck to the number", numU("12", "cm"), "12cm", true, ""},
		{"area unit cm²", numU("12", "cm²"), "12 cm²", true, ""},
		{"full stop at the end", num("5"), "5.", true, ""},
		// D-034 rule 3: one full stop at the end is ignored, nothing more
		{"full stop: two", num("5"), "5..", false, ""},
		{"full stop: .5. is 0.5", num("0.5"), ".5.", true, ""},
		{"full stop: .5. is not 5", num("5"), ".5.", false, ""},
		{"full stop: space before it", num("5"), "5 .", true, ""},
		{"full stop: decimal and a stop", num("3.14"), "3.14.", true, ""},
		{"full stop: alone", num("5"), ".", false, ""},
		{"full stop: after a fraction", num("3/4"), "3/4.", true, ""},
		{"full stop: after a set", set("2", "3"), "2, 3.", true, ""},
		{"full stop: after a unit", numU("12", "cm"), "12 cm.", true, ""},
		{"full stop: not for a choice", choice("circle"), "circle.", false, ""},
		// D-034 rule 2: a field with a unit takes that unit (any usual spelling, stuck or not) or none; another unit is wrong
		{"unit cm: none written", numU("12", "cm"), "12", true, ""},
		{"unit cm: with a space", numU("12", "cm"), "12 cm", true, ""},
		{"unit cm: capitals", numU("12", "cm"), "12 CM", true, ""},
		{"unit cm: word", numU("12", "cm"), "12 centimetres", true, ""},
		{"unit cm: wrong number", numU("12", "cm"), "13 cm", false, ""},
		{"unit cm: seconds instead", numU("12", "cm"), "12 s", false, ""},
		{"unit cm: m instead", numU("12", "cm"), "12 m", false, ""},
		{"unit cm: cm² instead", numU("12", "cm"), "12 cm²", false, ""},
		{"unit cm: units instead", numU("12", "cm"), "12 units", false, ""},
		{"unit cm: x = in front", numU("12", "cm"), "x = 12 cm", true, ""},
		{"unit cm: m = in front is a name", numU("12", "cm"), "m = 12", true, ""},
		{"unit cm: only the unit", numU("12", "cm"), "cm", false, ""},
		{"unit cm²: stuck", numU("12", "cm²"), "12cm²", true, ""},
		{"unit cm²: cm^2", numU("12", "cm²"), "12 cm^2", true, ""},
		{"unit cm²: sq cm", numU("12", "cm²"), "12 sq cm", true, ""},
		{"unit cm²: sq. cm", numU("12", "cm²"), "12 sq. cm", true, ""},
		{"unit cm²: field written cm^2", numU("12", "cm^2"), "12 cm²", true, ""},
		{"unit cm²: none written", numU("12", "cm²"), "12", true, ""},
		{"unit cm²: cm instead", numU("12", "cm²"), "12 cm", false, ""},
		{"unit °: sign", numU("30", "°"), "30°", true, ""},
		{"unit °: º", numU("30", "°"), "30º", true, ""},
		{"unit °: deg stuck", numU("30", "°"), "30deg", true, ""},
		{"unit °: degrees", numU("30", "°"), "30 degrees", true, ""},
		{"unit °: none written", numU("30", "°"), "30", true, ""},
		{"unit °: cm instead", numU("30", "°"), "30 cm", false, ""},
		{"unit °: s instead", numU("30", "°"), "30 s", false, ""},
		{"unit °: tolerance", M{"fid": "x1", "kind": "num", "v": "90", "tol": 3, "unit": "°"}, "88°", true, ""},
		{"unit °: sqrt is not s", numU("2√3", "°"), "2sqrt3°", true, ""},
		{"unit °: pi", numU("π/2", "°"), "pi/2", true, ""},
		{"unit °: percent", numU("0.25", "°"), "25%", true, ""},
		{"unit °: decimal comma", numU("22.5", "°"), "22,5°", true, ""},
		{"unit seconds: s", numU("5", "seconds"), "5 s", true, ""},
		{"unit seconds: s stuck", numU("5", "seconds"), "5s", true, ""},
		{"unit seconds: sec", numU("5", "seconds"), "5 sec", true, ""},
		{"unit seconds: seconds", numU("5", "seconds"), "5 seconds", true, ""},
		{"unit seconds: cm instead", numU("5", "seconds"), "5 cm", false, ""},
		{"unit seconds: minutes instead", numU("5", "seconds"), "5 minutes", false, ""},
		{"unit unknown to the list: its own word", numU("5", "dollars"), "5 dollars", true, ""},
		{"unit unknown to the list: another unit", numU("5", "dollars"), "5 cm", false, ""},
		{"unit °: a set", setU("°", "30", "60", "90"), "30°, 60°, 90°", true, ""},
		{"unit °: a set without units", setU("°", "30", "60", "90"), "30, 60, 90", true, ""},
		{"unit °: a set with one cm", setU("°", "30", "60", "90"), "30°, 60 cm, 90°", false, ""},
		{"unit °: a set in braces", setU("°", "30", "60"), "{30°, 60°}", true, ""},
		// unit "": as before, the unit words are ignored and 12cm stays wrong
		{"no unit: 12cm as before", num("12"), "12cm", false, ""},
		{"no unit: 12 cm² as before", num("12"), "12 cm²", false, ""},
		{"no unit: 12 s as before", num("12"), "12 s", true, ""},
		{"no unit: unit \"\" written out", numU("12", ""), "12 inches", true, ""},
		{"seconds", num("5"), "5 s", true, ""},
		{"units", num("5"), "5 units", true, ""},
		{"percent", num("0.25"), "25%", true, ""},
		{"x = in front", num("5"), "x = 5", true, ""},
		// square roots
		{"sqrt", num("√2"), "sqrt2", true, ""},
		{"sqrt with brackets", num("√2"), "sqrt(2)", true, ""},
		{"√ sign", num("√2"), "√2", true, ""},
		{"sqrt with a space", num("√2"), "sqrt 2", true, ""},
		{"2√3", num("2√3"), "2sqrt3", true, ""},
		{"2√3 as √12", num("2√3"), "√12", true, ""},
		{"2√3 written 2*sqrt(3)", num("2√3"), "2*sqrt(3)", true, ""},
		{"16+8√3 in another order", num("16+8√3"), "8√3 + 16", true, ""},
		{"(1+√5)/2", num("(1+√5)/2"), "(1 + sqrt(5))/2", true, ""},
		{"√3/2", num("√3/2"), "sqrt(3)/2", true, ""},
		{"sqrt rounded, no tolerance", num("√2"), "1.414", false, ""},
		{"sqrt rounded, tolerance", numTol("√2", .01), "1.41", true, ""},
		// pi
		{"pi", num("4π"), "4pi", true, ""},
		{"π", num("4π"), "4π", true, ""},
		{"pi with a space", num("4π"), "4 pi", true, ""},
		{"pi with *", num("4π"), "4*pi", true, ""},
		{"pi as a decimal, no tolerance", num("4π"), "12.566", false, ""},
		{"pi as a fraction", num("π/2"), "pi/2", true, ""},
		{"power", num("8"), "2^3", true, ""},
		// sets
		{"set", set("2", "3"), "2, 3", true, ""},
		{"set, other order", set("2", "3"), "3, 2", true, ""},
		{"set, and", set("2", "3"), "2 and 3", true, ""},
		{"set, semicolon", set("2", "3"), "2; 3", true, ""},
		{"set, &", set("2", "3"), "2 & 3", true, ""},
		{"set, no spaces", set("2", "3"), "2,3", true, ""},
		{"set with degrees", set("30", "60", "90"), "30°, 60°, 90°", true, ""},
		{"set, one missing", set("2", "3"), "2", false, ""},
		{"set, one too many", set("2", "3"), "2, 3, 4", false, ""},
		{"set, duplicate instead of a value", set("2", "3"), "2, 2", false, ""},
		{"set, the same value twice", set("2", "3"), "2, 3, 3", false, ""},
		{"set with a repeated value in the key", set("2", "2"), "2, 2", true, ""},
		{"set with a repeated value, given once", set("2", "2"), "2", false, ""},
		{"set, empty part", set("2", "3"), "2,, 3", true, ""},
		{"set in braces", set("2", "3"), "{2, 3}", true, ""},
		// D-034 rule 4: braces removed, order and spaces do not matter
		{"set in braces, other order, no spaces", set("2", "3"), "{3,2}", true, ""},
		{"set in braces, one too many", set("2", "3"), "{2, 3, 4}", false, ""},
		{"set in braces, one missing", set("2", "3"), "{2}", false, ""},
		{"braces only", set("2", "3"), "{}", false, ""},
		{"set, a letter", set("2", "3"), "2, x", false, ""},
		// choices
		{"choice", choice("circle"), "circle", true, ""},
		{"choice, capital", choice("circle"), "Circle", true, ""},
		{"choice, spaces", choice("circle"), " circle ", true, ""},
		{"choice, plural", choice("circle"), "circles", false, ""},
		{"choice, other", choice("circle"), "square", false, ""},
		// empty, long, letters
		{"empty", num("5"), "", false, ""},
		{"only spaces", num("5"), "   ", false, ""},
		{"nothing at all", num("5"), nil, false, ""},
		{"empty set", set("2", "3"), "", false, ""},
		{"empty choice", choice("circle"), "", false, ""},
		{"very long sum", num("5001"), strings.Repeat("1+", 5000) + "1", true, ""},
		{"very long number", num("5"), strings.Repeat("9", 100000), false, ""},
		{"very deep brackets", num("1"), strings.Repeat("(", 20000) + "1" + strings.Repeat(")", 20000), true, ""},
		{"bracket not closed at the end: closed (D-074, before: wrong)", num("1"), "(1", true, ""},
		{"bracket closed but never opened", num("1"), "1)", false, ""},
		{"word for a number", num("5"), "five", false, ""},
		{"letters", num("5"), "abc", false, ""},
		{"number and a letter", num("5"), "5a", false, ""},
		{"e alone", num("5"), "e", false, ""},
		{"x alone", num("5"), "x", false, ""},
		{"Infinity", num("5"), "Infinity", false, ""},
		{"NaN", num("5"), "NaN", false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := checkField(c.field, c.given)
			if c.bug != "" {
				if got == c.want {
					t.Errorf("marked as a BUG but the code is right now: %q -> %v; remove the bug note", c.given, got)
					return
				}
				t.Skip("BUG: " + c.bug)
			}
			if got != c.want {
				t.Errorf("checkField(%v, %.60q) = %v, want %v", c.field, c.given, got, c.want)
			}
		})
	}
}

func TestGradeQ(t *testing.T) {
	key := M{"parts": A{
		M{"part": "a", "mode": "auto", "fields": A{num("3/4"), M{"fid": "x2", "kind": "num", "v": "65"}}},
		M{"part": "b", "mode": "manual", "fields": A{}},
	}}
	auto := M{"parts": A{M{"part": "", "mode": "auto", "fields": A{num("3/4"), M{"fid": "x2", "kind": "num", "v": "65"}}}}}
	write := M{"parts": A{M{"part": "", "mode": "manual", "fields": A{}}}}
	cases := []struct {
		name  string
		key   M
		ans   M
		st    string
		write bool
		res   M
	}{
		{"all right", auto, M{"x1": "0.75", "x2": "65°"}, "c", false, M{"x1": true, "x2": true}},
		{"one wrong", auto, M{"x1": "0.75", "x2": "66"}, "w", false, M{"x1": true, "x2": false}},
		{"one empty", auto, M{"x1": "0.75"}, "w", false, M{"x1": true, "x2": false}},
		{"no answers", auto, nil, "w", false, M{"x1": false, "x2": false}},
		{"auto and a written part: the auto part decides st", key, M{"x1": "3/4", "x2": "65"}, "c", true, M{"x1": true, "x2": true}},
		{"only a written part waits for a parent", write, M{}, "pending", true, M{}},
		{"an answer for an unknown field is ignored", auto, M{"x1": "3/4", "x2": "65", "zz": "1"}, "c", false, M{"x1": true, "x2": true}},
	}
	for _, c := range cases {
		res, st, w := gradeQ(c.key, c.ans)
		if st != c.st || w != c.write || len(res) != len(c.res) {
			t.Errorf("%s: st %q write %v res %v", c.name, st, w, res)
			continue
		}
		for k, v := range c.res {
			if res[k] != v {
				t.Errorf("%s: res[%s] = %v, want %v", c.name, k, res[k], v)
			}
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("gradeQ without a key must not mark")
		}
	}()
	gradeQ(nil, M{})
}
