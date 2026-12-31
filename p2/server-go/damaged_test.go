// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// what a power cut or a bad disk leaves behind
var broken = map[string]string{"empty": "", "half": `{"attempts":[{"id":"a1","rou`, "zeros": "\x00\x00\x00\x00", "not an object": `[1,2]`, "null": `null`, "two in one": `{"attempts":[]}{}`}

// mustStop runs f, which has to end with a damaged record, and compares the file byte by byte.
func mustStop(t *testing.T, name, file, content string, f func()) {
	t.Helper()
	if err := safeWrite(file, []byte(content)); err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() {
			if _, ok := recover().(damaged); !ok {
				t.Errorf("%s: not stopped", name)
			}
		}()
		f()
	}()
	if b, err := os.ReadFile(file); err != nil || string(b) != content {
		t.Errorf("%s: the file was changed: %q %v", name, b, err)
	}
}

func TestDamagedMathRecord(t *testing.T) {
	storeRig(t)
	for name, content := range broken {
		mustStop(t, name, stFile("k1", "b1"), content, func() {
			st := load("k1", "b1") // as every maths call does: load, change, save
			st["attempts"] = append(asA(st["attempts"]), M{"id": "new"})
			save("k1", "b1", st)
		})
	}
	mustStop(t, "analysis", anaFile("k1", "b1"), "{", func() { anaSave("k1", "b1", anaLoad("k1", "b1")) })
	mustStop(t, "suggestions", sugFile("k1", "b1"), "{", func() { writeJ(sugFile("k1", "b1"), sugLoad("k1", "b1")) })
}

func TestUnreadableMathRecord(t *testing.T) {
	storeRig(t)
	f := stFile("k1", "b1")
	if err := safeWrite(f, []byte(`{"attempts":[]}`)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(f, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(f, 0644)
	defer func() {
		if _, ok := recover().(damaged); !ok {
			t.Error("a file without the right to read it counts as a new record")
		}
	}()
	load("k1", "b1")
}

func TestMissingMathRecordIsNew(t *testing.T) {
	storeRig(t)
	st := load("k1", "b1")
	if len(asA(st["attempts"])) != 0 || asM(st["problems"]) == nil {
		t.Errorf("new record: %v", st)
	}
	save("k1", "b1", st)
	if _, err := os.Stat(filepath.Join(DATA, "math", "k1", "b1.json")); err != nil {
		t.Error(err)
	}
	if err := safeWrite(stFile("k2", "b1"), []byte(`{"attempts":[{"id":"a1"}]}`)); err != nil { // an old record without the other lists
		t.Fatal(err)
	}
	if st := load("k2", "b1"); len(asA(st["attempts"])) != 1 || asA(st["reports"]) == nil {
		t.Errorf("old record: %v", st)
	}
}
