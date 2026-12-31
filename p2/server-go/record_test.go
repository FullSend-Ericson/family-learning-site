// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import "testing"

// A3 (docs/design/A3-record-versions.md 3.2-3.3): defaults for old records, answer version hash.
func TestRecMeta(t *testing.T) {
	cases := []struct {
		name    string
		book    string
		rec     any
		schema  int
		subject string
		kv      []string
	}{
		{"old course record", "fr-bk1", &ExRec{Rounds: []ExRound{{}, {}}}, 1, "fr", []string{"", ""}},
		{"new course record", "fr-bk1", &ExRec{SchemaVersion: 2, Subject: "fr", Rounds: []ExRound{{KV: "0011aabb"}}}, 2, "fr", []string{"0011aabb"}},
		{"upgraded: old rounds stay unknown", "fr-bk1", &ExRec{SchemaVersion: 2, Subject: "fr", Rounds: []ExRound{{}, {KV: "12345678"}}}, 2, "fr", []string{"", "12345678"}},
		{"maths practice part", mathPre + "math-geo", &ExRec{}, 1, "math", []string{}},
		{"nil course record", "fr-bk1", (*ExRec)(nil), 1, "fr", []string{}},
		{"old maths attempt", "math-geo", M{"rounds": A{M{"q": M{"1.1": M{"st": "c"}}}}}, 1, "math", []string{""}},
		{"new maths attempt", "math-geo", M{"schemaVersion": 2.0, "subject": "math", "rounds": A{M{"q": M{"1.1": M{"st": "c", "kv": "deadbeef"}, "1.2": M{"st": "w"}}}}}, 2, "math", []string{"deadbeef", ""}},
		{"record of phase 2", "fr-bk1", &ExRec{SchemaVersion: 4, Subject: "fr", Comment: &ExComment{Zh: "x"}, Rounds: []ExRound{{KV: "0011aabb"}}}, 4, "fr", []string{"0011aabb"}},
		{"record of 1b", "fr-bk1", &ExRec{SchemaVersion: 3, Subject: "fr", Rounds: []ExRound{{KV: "0011aabb", Sec: 60}}}, 3, "fr", []string{"0011aabb"}},
		{"something else", "p1", M{"answers": M{}}, 1, "en", []string{}},
	}
	for _, c := range cases {
		m := recMeta(c.book, c.rec)
		if m.Schema != c.schema || m.Subject != c.subject || len(m.KV) != len(c.kv) {
			t.Errorf("%s: got %+v", c.name, m)
			continue
		}
		for i := range c.kv {
			if m.KV[i] != c.kv[i] {
				t.Errorf("%s: kv %d = %q, want %q", c.name, i, m.KV[i], c.kv[i])
			}
		}
	}
}

func TestKvOf(t *testing.T) {
	a, _ := decodeAny([]byte(`{"parts":[{"mode":"auto","fields":[{"fid":"a","v":3,"kind":"num"}]}],"zz":1}`))
	b, _ := decodeAny([]byte(`{"zz":1,"parts":[{"fields":[{"kind":"num","v":3,"fid":"a"}],"mode":"auto"}]}`))
	c, _ := decodeAny([]byte(`{"zz":1,"parts":[{"fields":[{"kind":"num","v":4,"fid":"a"}],"mode":"auto"}]}`))
	ka, kb, kc := kvOf(a), kvOf(b), kvOf(c)
	if len(ka) != 8 || ka != kb {
		t.Errorf("key order must not matter: %q %q", ka, kb)
	}
	if ka == kc {
		t.Errorf("a changed answer must change the hash: %q", ka)
	}
	k1, k2 := kvOf([][]string{{"est"}, nil, {"a", "as"}}), kvOf([][]string{{"est"}, nil, {"a", "as", "à"}})
	if len(k1) != 8 || k1 == k2 {
		t.Errorf("course key: %q %q", k1, k2)
	}
	if kvOf([][]string{{"est"}}) != kvOf([][]string{{"est"}}) {
		t.Error("same answer, same hash")
	}
}

func TestKidAttemptHidesKV(t *testing.T) {
	a := M{"id": "a1", "rounds": A{M{"at": "x", "q": M{"1.1": M{"st": "c", "kv": "deadbeef"}}}}}
	k := kidAttempt(a)
	if _, has := asM(asM(asA(k["rounds"])[0])["q"])["1.1"].(M)["kv"]; has {
		t.Error("a child gets the answer version")
	}
	if asM(asM(asA(a["rounds"])[0])["q"])["1.1"].(M)["kv"] != "deadbeef" || jsStr(asM(asM(asA(k["rounds"])[0])["q"])["1.1"].(M)["st"]) != "c" {
		t.Error("the stored attempt must not change")
	}
	r := roundsFor([]ExRound{{KV: "12345678"}}, false)
	if r[0].KV != "" {
		t.Error("course rounds keep kv for a child")
	}
}

func TestRemarkMath(t *testing.T) {
	key := M{"parts": A{M{"mode": "auto", "fields": A{M{"fid": "a", "kind": "num", "v": 5.0}}}}}
	a := M{"rounds": A{M{"q": M{"1.1": M{"st": "w", "res": M{"a": false}, "kv": "00000000"}}, "ans": M{"1.1": M{"a": "5"}}}}}
	if !remarkMath(a, "1.1", key, "2026-12-05T08:00:00.000Z") {
		t.Fatal("nothing marked")
	}
	e := asM(asM(asA(a["rounds"])[0])["q"])["1.1"].(M)
	if e["kv"] != kvOf(key) || len(asA(a["remarked"])) != 1 {
		t.Errorf("remark %v %v", e, a["remarked"])
	}
}
