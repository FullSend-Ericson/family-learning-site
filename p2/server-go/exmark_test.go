// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import "testing"

// F2.2: course marking (ex.go markSlot, exAns, exNorm, slots, selfMax, markRound, score). One row per way of writing an answer.
// A row with bug != "" is skipped with "BUG: ..." (tests only, the code is not changed here).
// F2.2 : correction des exercices du cours. F2.2：课程练习判分的表格测试。

func TestExNorm(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Est", "est"},
		{"  est  ", "est"},
		{"l’école", "l'école"},
		{"l' école", "l'école"},
		{"peut–être", "peut-être"},
		{"peut—être", "peut-être"},
		{"e\u0301te\u0301", "été"}, // accents typed as two characters
		{"œil", "oeil"},
		{"« bonjour ! »", "bonjour"},
		{"il est… parti.", "il est parti"},
		{"a\u00a0b", "a b"}, // no-break space
		{"", ""},
	}
	for _, c := range cases {
		if got := exNorm(c.in); got != c.want {
			t.Errorf("exNorm(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestExAnsBlank(t *testing.T) {
	cases := []struct {
		in      string
		blankOk bool
		want    string
	}{
		{"-", true, ""}, {"–", true, ""}, {"—", true, ""}, {"−", true, ""}, {"∅", true, ""}, {"Ø", true, ""}, {"ø", true, ""}, {" - ", true, ""},
		{"-", false, "-"}, {"∅", false, "∅"}, {"--", true, "--"}, {"e", true, "e"},
	}
	for _, c := range cases {
		if got := exAns(c.in, c.blankOk); got != c.want {
			t.Errorf("exAns(%q, %v) = %q, want %q", c.in, c.blankOk, got, c.want)
		}
	}
}

func TestMarkSlotTable(t *testing.T) {
	cases := []struct {
		name     string
		accepted []string
		raw      string
		pick     int
		blankOk  bool
		share    float64
		note     string
		bug      string
	}{
		{"exact", []string{"est"}, "est", 0, false, 1, "", ""},
		{"capitals", []string{"est"}, "EST", 0, false, 1, "", ""},
		{"spaces around", []string{"est"}, "  est ", 0, false, 1, "", ""},
		{"full stop", []string{"est"}, "est.", 0, false, 1, "", ""},
		{"second accepted answer", []string{"a", "as"}, "as", 0, false, 1, "", ""},
		{"key written with capitals", []string{"Récemment"}, "récemment", 0, false, 1, "", ""},
		{"wrong", []string{"est"}, "sont", 0, false, 0, "", ""},
		{"empty", []string{"est"}, "", 0, false, 0, "", ""},
		// accents
		{"accent missing", []string{"été"}, "ete", 0, false, 0, "accent", ""},
		{"wrong accent", []string{"été"}, "èté", 0, false, 0, "accent", ""},
		{"accent typed as two characters", []string{"été"}, "e\u0301te\u0301", 0, false, 1, "", ""},
		{"accent on a short key: no note", []string{"à"}, "a", 0, false, 0, "", ""},
		{"cedilla", []string{"reçu"}, "recu", 0, false, 0, "accent", ""},
		{"capital accent", []string{"Désormais"}, "DESORMAIS", 0, false, 0, "accent", ""},
		// near misses
		{"distance 1", []string{"maison"}, "maisom", 0, false, 0, "near", ""},
		{"distance 1, letter missing", []string{"chat"}, "cha", 0, false, 0, "near", ""},
		{"distance 1 on a 3-letter key", []string{"les"}, "lez", 0, false, 0, "near", ""},
		{"distance 1 on a 2-letter key: no note", []string{"de"}, "da", 0, false, 0, "", ""},
		{"distance 2, 6 letters", []string{"maison"}, "maizom", 0, false, 0, "near", ""},
		{"distance 1, 5 letters", []string{"chats"}, "chuts", 0, false, 0, "near", ""},
		{"distance 2 on 5 letters: no note", []string{"chats"}, "cheto", 0, false, 0, "", ""},
		{"distance 2, 6 letters, two changes", []string{"maison"}, "mazzon", 0, false, 0, "near", ""},
		{"distance 3: no note", []string{"maison"}, "mxxxon", 0, false, 0, "", ""},
		{"accent and a letter: near", []string{"élève"}, "eleve", 0, false, 0, "accent", ""},
		{"accent note wins over near", []string{"élève", "élèves"}, "eleves", 0, false, 0, "accent", ""},
		// apostrophes and dashes
		{"curly apostrophe", []string{"l'école"}, "l’école", 0, false, 1, "", ""},
		{"key with a curly apostrophe", []string{"qu’"}, "qu'", 0, false, 1, "", ""},
		{"space after the apostrophe", []string{"l'école"}, "l' école", 0, false, 1, "", ""},
		{"apostrophe missing", []string{"aujourd'hui"}, "aujourdhui", 0, false, 0, "near", ""},
		{"en dash", []string{"peut-être"}, "peut–être", 0, false, 1, "", ""},
		{"em dash", []string{"peut-être"}, "peut—être", 0, false, 1, "", ""},
		{"space instead of the hyphen", []string{"peut-être"}, "peut être", 0, false, 0, "near", ""},
		{"œ written oe", []string{"œil"}, "oeil", 0, false, 1, "", ""},
		// no ending (blankOk)
		{"blank: dash", []string{""}, "-", 0, true, 1, "", ""},
		{"blank: em dash", []string{""}, "—", 0, true, 1, "", ""},
		{"blank: ∅", []string{""}, "∅", 0, true, 1, "", ""},
		{"blank: nothing written", []string{""}, "", 0, true, 1, "", ""},
		{"blank: a letter is wrong", []string{""}, "e", 0, true, 0, "", ""},
		{"blank allowed, ending expected", []string{"es"}, "—", 0, true, 0, "", ""},
		{"blank allowed, ending written", []string{"es"}, "es", 0, true, 1, "", ""},
		{"no blankOk: dash is not empty", []string{""}, "-", 0, false, 0, "", ""},
		// pick: letters
		{"pick 2, both", []string{"BD"}, "bd", 2, false, 1, "", ""},
		{"pick 2, other order", []string{"BD"}, "D B", 2, false, 1, "", ""},
		{"pick 2, with commas", []string{"BD"}, "B, D", 2, false, 1, "", ""},
		{"pick 2, one right", []string{"BD"}, "bc", 2, false, .5, "", ""},
		{"pick 2, only one given", []string{"BD"}, "b", 2, false, .5, "", ""},
		{"pick 2, the same letter twice", []string{"BD"}, "bb", 2, false, .5, "", ""},
		{"pick 2, none", []string{"BD"}, "ac", 2, false, 0, "", ""},
		{"pick 2, empty", []string{"BD"}, "", 2, false, 0, "", ""},
		{"pick 2, three letters", []string{"BD"}, "bdc", 2, false, .5, "", ""},
		{"pick 2, all letters written", []string{"BD"}, "dbac", 2, false, 0, "", ""},
		// D-034 rule 5: score = max(0, right letters - letters beyond pick) / pick
		{"pick 2, three letters, one right", []string{"BD"}, "bca", 2, false, 0, "", ""},
		{"pick 2, three letters with commas", []string{"BD"}, "B, D, C", 2, false, .5, "", ""},
		{"pick 2, the same right letter three times", []string{"BD"}, "bbb", 2, false, .5, "", ""},
		{"pick 2, both and a repeat", []string{"BD"}, "bdd", 2, false, 1, "", ""},
		{"pick 3, four letters", []string{"ACE"}, "aceb", 3, false, 2.0 / 3, "", ""},
		{"pick 3, two right", []string{"ACE"}, "ac", 3, false, 2.0 / 3, "", ""},
		{"pick 3, five letters", []string{"ACE"}, "abcde", 3, false, 1.0 / 3, "", ""},
		{"pick 3", []string{"ACE"}, "eca", 3, false, 1, "", ""},
		{"pick 1 is a normal slot", []string{"B"}, "b", 1, false, 1, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			share, note := markSlot(c.accepted, c.raw, c.pick, c.blankOk)
			if c.bug != "" {
				if share == c.share && note == c.note {
					t.Errorf("marked as a BUG but the code is right now: %q -> %v; remove the bug note", c.raw, share)
					return
				}
				t.Skip("BUG: " + c.bug)
			}
			if share != c.share || note != c.note {
				t.Errorf("markSlot(%q, %q, %d, %v) = %v %q, want %v %q", c.accepted, c.raw, c.pick, c.blankOk, share, note, c.share, c.note)
			}
		})
	}
}

func TestSlotsAndSelfMax(t *testing.T) {
	spec := &ExSpec{Items: []ExItem{
		{N: "1", Slots: []int{1}},
		{N: "2", Slots: []int{2, 3}, Pts: 2},
		{N: "3", Slots: []int{4}, Pts: 3},
		{N: "4", Slots: []int{5}, Pick: 2},
		{N: "5", Mark: "self"},
		{N: "6", Mark: "self", Pts: 4, Justify: true},
		{N: "7", Slots: []int{6}, Justify: true},
	}}
	want := map[int]slotInfo{1: {1, 1}, 2: {1, 1}, 3: {1, 1}, 4: {1, 3}, 5: {2, 2}, 6: {1, 1}}
	got := spec.slots()
	if len(got) != len(want) {
		t.Errorf("slots %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("slot %d = %+v, want %+v", k, got[k], v)
		}
	}
	cases := []struct {
		name string
		spec *ExSpec
		want map[string]float64
	}{
		{"items", spec, map[string]float64{"5": 1, "6": 4, "j6": 1, "j7": 1}},
		{"whole: self", &ExSpec{Whole: "self"}, map[string]float64{"x": 1}},
		{"whole: table", &ExSpec{Whole: "table", Rows: 3}, map[string]float64{"t0": 1, "t1": 1, "t2": 1}},
		{"whole: done", &ExSpec{Whole: "done"}, map[string]float64{}},
		{"nothing", &ExSpec{}, map[string]float64{}},
	}
	for _, c := range cases {
		got := c.spec.selfMax()
		if len(got) != len(c.want) {
			t.Errorf("%s: %v", c.name, got)
			continue
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("%s: %s = %v, want %v", c.name, k, got[k], v)
			}
		}
	}
	if hasAuto([][]string{nil, nil}) || !hasAuto([][]string{nil, {"a"}}) || hasAuto(nil) {
		t.Error("hasAuto")
	}
}

func TestMarkRoundAndScore(t *testing.T) {
	spec := &ExSpec{Items: []ExItem{
		{N: "1", Slots: []int{1}},
		{N: "2", Slots: []int{2, 3}, Pts: 2},
		{N: "3", Slots: []int{4}, Pick: 2},
		{N: "4", Mark: "self", Pts: 2},
		{N: "5", Justify: true, Slots: []int{5}},
	}}
	key := [][]string{{"est"}, {"été"}, {"peut-être"}, {"BD"}, {"sont"}}
	cases := []struct {
		name    string
		answers map[string]string
		res     map[string]ExRes
		first   float64
	}{
		{"all right", map[string]string{"1": "est", "2": "été", "3": "peut–être", "4": "db", "5": "sont"},
			map[string]ExRes{"1": {M: 1, Max: 1}, "2": {M: 1, Max: 1}, "3": {M: 1, Max: 1}, "4": {M: 2, Max: 2}, "5": {M: 1, Max: 1}}, 6},
		{"accent, half a pick, near", map[string]string{"1": "est", "2": "ete", "3": "peut-etre", "4": "bc", "5": "sonts"},
			map[string]ExRes{"1": {M: 1, Max: 1}, "2": {M: 0, Max: 1, Note: "accent"}, "3": {M: 0, Max: 1, Note: "accent"}, "4": {M: 1, Max: 2}, "5": {M: 0, Max: 1, Note: "near"}}, 2},
		{"nothing written", map[string]string{}, map[string]ExRes{"1": {Max: 1}, "2": {Max: 1}, "3": {Max: 1}, "4": {Max: 2}, "5": {Max: 1}}, 0},
	}
	for _, c := range cases {
		r := exNew("bk", "e1")
		r.Rounds = []ExRound{{Answers: c.answers}}
		r.markRound(0, key, spec)
		for k, v := range c.res {
			if g := r.Rounds[0].Res[k]; g.M != v.M || g.Max != v.Max || g.Note != v.Note {
				t.Errorf("%s: slot %s = %+v, want %+v", c.name, k, g, v)
			}
		}
		s := r.score(key, spec)
		if s["first"] != c.first || s["max"] != 6.0 || s["fixed"] != nil || s["self"] != nil {
			t.Errorf("%s: score %v", c.name, s)
		}
	}
	// a slot with no key (written, marked by the child) gets no machine result
	r := exNew("bk", "e2")
	r.Rounds = []ExRound{{Answers: map[string]string{"1": "x", "2": "est"}}}
	r.markRound(0, [][]string{nil, {"est"}}, &ExSpec{Items: []ExItem{{N: "1", Slots: []int{1}}, {N: "2", Slots: []int{2}}}})
	if _, has := r.Rounds[0].Res["1"]; has || r.Rounds[0].Res["2"].M != 1 {
		t.Errorf("slot without a key: %+v", r.Rounds[0].Res)
	}
	// score: second round is "fixed", the first stays; self marks only when closed
	r = exNew("bk", "e3")
	r.Rounds = []ExRound{{Answers: map[string]string{"1": "x", "5": "sont"}}, {Answers: map[string]string{"1": "est", "5": "sont"}}}
	r.markRound(0, key, spec)
	r.markRound(1, key, spec)
	r.Self = map[string]float64{"4": .5}
	s := r.score(key, spec)
	if s["first"] != 1.0 || s["fixed"] != 2.0 || s["self"] != nil {
		t.Errorf("open: %v", s)
	}
	r.State = "closed"
	s = r.score(key, spec)
	if s["self"] != 1.0 || s["selfMax"] != 3.0 || s["selfLeft"] != 1 {
		t.Errorf("closed: self %v of %v, left %v", s["self"], s["selfMax"], s["selfLeft"])
	}
	// whole: table, marked by the child
	tb := &ExSpec{Whole: "table", Rows: 2}
	r = exNew("bk", "e4")
	r.State, r.Self = "closed", map[string]float64{"t0": 1, "t1": 0}
	if s := r.score(nil, tb); s["self"] != 1.0 || s["selfMax"] != 2.0 || s["selfLeft"] != 0 || s["first"] != nil {
		t.Errorf("table: %v", s)
	}
}
