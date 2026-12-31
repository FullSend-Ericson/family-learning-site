// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import "testing"

// A3 3.1: a parent's "right" / "not right" changes only that one slot; the machine verdict and the time are kept.

func exSample() (*ExSpec, [][]string) {
	spec := &ExSpec{Items: []ExItem{{N: "1", Slots: []int{1}}, {N: "2", Slots: []int{2}}, {N: "3", Slots: []int{3}}}}
	return spec, [][]string{{"est"}, {"sont"}, {"a"}}
}

// a record checked once with the old key: slot 1 right, 2 wrong, 3 right
func exChecked(t *testing.T) (*ExRec, *ExSpec, [][]string) {
	spec, key := exSample()
	r := exNew("bk", "e1")
	r.Rounds = append(r.Rounds, ExRound{At: "2026-12-01T10:00:00.000Z", Answers: map[string]string{"1": "est", "2": "sommes", "3": "a"}})
	r.markRound(0, key, spec)
	if r.Rounds[0].Res["1"].M != 1 || r.Rounds[0].Res["2"].M != 0 || r.Rounds[0].Res["3"].M != 1 {
		t.Fatalf("first marking %+v", r.Rounds[0].Res)
	}
	return r, spec, key
}

func TestOverrideOnlyThatSlot(t *testing.T) {
	cases := []struct {
		name   string
		newKey [][]string // the key file was changed after the check
	}{
		{"same key", nil},
		{"key of slots 1 and 3 changed", [][]string{{"était"}, {"sont"}, {"avait"}}},
		{"key of slot 2 changed too", [][]string{{"était"}, {"étaient"}, {"avait"}}},
	}
	for _, c := range cases {
		r, spec, key := exChecked(t)
		if c.newKey != nil {
			key = c.newKey
		}
		r.override("2", true, key, spec, "2026-12-02T08:00:00.000Z")
		rs := r.Rounds[0].Res
		if rs["1"].M != 1 || rs["3"].M != 1 || rs["1"].Mach != nil || rs["3"].Mach != nil {
			t.Errorf("%s: other slots changed: %+v", c.name, rs)
		}
		x := rs["2"]
		if x.M != 1 || x.Mach == nil || x.Mach.M != 0 || x.OvAt != "2026-12-02T08:00:00.000Z" {
			t.Errorf("%s: slot 2 = %+v", c.name, x)
		}
		if r.OvAt["2|sommes"] != "2026-12-02T08:00:00.000Z" || len(r.OvLog) != 1 || !r.OvLog[0].Right || r.OvLog[0].Slot != "2" {
			t.Errorf("%s: flag and time not kept: %+v %+v", c.name, r.OvAt, r.OvLog)
		}
		s := r.score(key, spec)
		if s["first"] != 3.0 || s["firstMach"] != 2.0 {
			t.Errorf("%s: score %v", c.name, s)
		}
		// the parent takes it back: the machine verdict comes back, not a new marking
		r.override("2", false, key, spec, "2026-12-02T09:00:00.000Z")
		rs = r.Rounds[0].Res
		if rs["2"].M != 0 || rs["2"].Mach != nil || rs["2"].OvAt != "" || rs["1"].M != 1 || rs["3"].M != 1 {
			t.Errorf("%s: after taking back %+v", c.name, rs)
		}
		if len(r.OvLog) != 2 || r.OvLog[1].Right || len(r.Ov) != 0 || len(r.OvAt) != 0 {
			t.Errorf("%s: log %+v ov %v", c.name, r.OvLog, r.Ov)
		}
		if _, ok := r.score(key, spec)["firstMach"]; ok {
			t.Errorf("%s: firstMach without an override", c.name)
		}
	}
}

func TestOverrideNextRound(t *testing.T) {
	r, spec, key := exChecked(t)
	r.override("2", true, key, spec, "2026-12-02T08:00:00.000Z")
	// the child writes the same answer again in round 2: the parent's decision applies, machine verdict kept
	r.Rounds = append(r.Rounds, ExRound{Answers: map[string]string{"1": "est", "2": "sommes", "3": "a"}})
	r.markRound(1, key, spec)
	x := r.Rounds[1].Res["2"]
	if x.M != 1 || x.Mach == nil || x.Mach.M != 0 || x.OvAt != "2026-12-02T08:00:00.000Z" {
		t.Errorf("second round slot 2 = %+v", x)
	}
	// a parent decision on round 2's answer does not touch round 1 when the answers differ
	r2, spec, key := exChecked(t)
	r2.Rounds = append(r2.Rounds, ExRound{Answers: map[string]string{"1": "est", "2": "sont", "3": "a"}})
	r2.markRound(1, key, spec)
	r2.override("2", false, key, spec, "2026-12-03T08:00:00.000Z")
	if r2.Rounds[0].Res["2"].M != 0 || r2.Rounds[1].Res["2"].M != 1 {
		t.Errorf("rounds %+v / %+v", r2.Rounds[0].Res, r2.Rounds[1].Res)
	}
}

func TestOverrideOldRecord(t *testing.T) {
	cases := []struct {
		name  string
		res   ExRes // slot 2 as an old file has it (no machine verdict stored)
		ov    map[string]float64
		right bool
		want  float64
		mach  bool
	}{
		// old override applied by the old code: the machine verdict is not known, this one slot is marked again
		{"old override taken back", ExRes{M: 1, Max: 1}, map[string]float64{"2|sommes": 1}, false, 0, false},
		// no override before: the stored result is the machine verdict
		{"no old override", ExRes{M: 0, Max: 1, Note: "near"}, map[string]float64{}, true, 1, true},
	}
	for _, c := range cases {
		spec, key := exSample()
		r := exNew("bk", "e1")
		r.Ov = c.ov
		r.Rounds = []ExRound{{Answers: map[string]string{"1": "est", "2": "sommes", "3": "x"}, Res: map[string]ExRes{"1": {M: 1, Max: 1}, "2": c.res, "3": {M: 1, Max: 1}}}}
		// slot 3 was stored right by an older key: it must stay as stored
		r.override("2", c.right, key, spec, "2026-12-04T08:00:00.000Z")
		rs := r.Rounds[0].Res
		if rs["2"].M != c.want || (rs["2"].Mach != nil) != c.mach || rs["3"].M != 1 || rs["1"].M != 1 {
			t.Errorf("%s: %+v", c.name, rs)
		}
		if c.mach && rs["2"].Mach.Note != "near" {
			t.Errorf("%s: machine note lost %+v", c.name, rs["2"].Mach)
		}
	}
}

func TestRemarkEx(t *testing.T) {
	r, spec, _ := exChecked(t)
	newKey := [][]string{{"est"}, {"sommes"}, {"avait"}}
	r.Rounds[0].KV = kvOf([][]string{{"est"}, {"sont"}, {"a"}})
	r.remark(newKey, spec, "2026-12-05T08:00:00.000Z")
	rs := r.Rounds[0].Res
	if rs["1"].M != 1 || rs["2"].M != 1 || rs["3"].M != 0 || r.Rounds[0].KV != kvOf(newKey) {
		t.Errorf("remark %+v kv %s", rs, r.Rounds[0].KV)
	}
	if len(r.Remarked) != 1 || r.Remarked[0].FirstFrom != 2 || r.Remarked[0].FirstTo != 2 || r.Remarked[0].To != kvOf(newKey) {
		t.Errorf("log %+v", r.Remarked)
	}
}
