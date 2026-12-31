// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// storeRig: an empty data folder; steps() lists what the store did, failAt breaks one step.
func storeRig(t *testing.T) (steps func() []string, failAt func(step string)) {
	t.Helper()
	oldData, oldStep := DATA, storeStep
	DATA = t.TempDir()
	log, bad := []string{}, ""
	storeStep = func(step, f string) error {
		log = append(log, step+" "+filepath.Base(f))
		if step == bad {
			return errors.New("no power at " + step)
		}
		return nil
	}
	t.Cleanup(func() { DATA, storeStep = oldData, oldStep })
	return func() []string { l := log; log = []string{}; return l }, func(s string) { bad = s }
}

func filesIn(t *testing.T, dir string) (l []string) {
	t.Helper()
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			r, _ := filepath.Rel(dir, p)
			l = append(l, r)
		}
		return nil
	})
	return
}

func TestSafeWriteOrder(t *testing.T) {
	steps, _ := storeRig(t)
	if err := store.Write("a.json", []byte("one")); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(steps(), ", "); got != "write a.json, sync a.json, rename a.json, syncdir a.json" {
		t.Errorf("order: %s", got)
	}
	if err := store.Write("x/y/b.json", []byte("two")); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(steps(), ", "); got != "mkdir x, mkdir y, write b.json, sync b.json, rename b.json, syncdir b.json" {
		t.Errorf("new folders: %s", got)
	}
}

// Every step fails once: before the rename the old file is untouched, afterwards the new one is complete;
// never a half file, never a temporary one left.
func TestSafeWriteBroken(t *testing.T) {
	for _, step := range []string{"write", "sync", "rename", "syncdir"} {
		_, failAt := storeRig(t)
		if err := store.Write("a.json", []byte("old")); err != nil {
			t.Fatal(err)
		}
		failAt(step)
		if err := store.Write("a.json", []byte("newer")); err == nil {
			t.Errorf("%s: no error", step)
		}
		want := "old"
		if step == "syncdir" {
			want = "newer"
		}
		if b, _ := os.ReadFile(filepath.Join(DATA, "a.json")); string(b) != want {
			t.Errorf("%s: file is %q, want %q", step, b, want)
		}
		if l := filesIn(t, DATA); len(l) != 1 {
			t.Errorf("%s: files left: %v", step, l)
		}
		failAt("")
		if err := store.Write("a.json", []byte("again")); err != nil {
			t.Errorf("%s: writing again: %v", step, err)
		}
	}
}

func TestStoreCreateAndRemove(t *testing.T) {
	storeRig(t)
	if err := store.Create("w/p.jpg", []byte("photo")); err != nil {
		t.Fatal(err)
	}
	if err := store.Create("w/p.jpg", []byte("other")); !os.IsExist(err) {
		t.Errorf("an existing photo: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(DATA, "w/p.jpg")); string(b) != "photo" {
		t.Errorf("photo changed: %q", b)
	}
	if err := store.Remove("w/p.jpg"); err != nil {
		t.Error(err)
	}
	if err := store.Remove("w/p.jpg"); err != nil {
		t.Errorf("already gone: %v", err)
	}
	for _, p := range []string{"", ".", "../x.json", "a/../../x.json"} {
		if err := store.Write(p, []byte("x")); err == nil {
			t.Errorf("outside the folder of the records: %q", p)
		}
	}
}

// D-012: a program on the Mac never writes into the live folders. A temporary folder plays the live site here.
func TestLiveFoldersRefused(t *testing.T) {
	storeRig(t)
	old := liveRoot
	liveRoot = filepath.Join(t.TempDir(), "site")
	defer func() { liveRoot = old }()
	for _, c := range []struct {
		f, prod string
		ok      bool
	}{
		{liveRoot + "/data/users.json", "", false}, {liveRoot + "/data", "", false}, {liveRoot + "/public/x.js", "", false},
		{liveRoot + "/private/keys/a.json", "0", false}, {liveRoot + "/data/users.json", "1", true},
		{liveRoot + "-test/data/users.json", "", true}, {"/srv/data/users.json", "", true}, {liveRoot + "/pipeline/work/x", "", true},
	} {
		t.Setenv("PROD_WRITE", c.prod)
		if err := liveGuard(c.f); (err == nil) != c.ok {
			t.Errorf("%s PROD_WRITE=%q: %v", c.f, c.prod, err)
		}
	}
	t.Setenv("PROD_WRITE", "")
	DATA = liveRoot + "/data"
	if err := store.Write("x.json", []byte("x")); err == nil || len(filesIn(t, filepath.Dir(liveRoot))) != 0 {
		t.Errorf("the store wrote to the live folder: %v", err)
	}
}

// Only store.go touches files: a new direct write would skip the safe way.
func TestOnlyTheStoreWrites(t *testing.T) {
	re := regexp.MustCompile(`\bos\.(WriteFile|Create|CreateTemp|OpenFile|Rename|Remove|RemoveAll|Mkdir|MkdirAll|Truncate|Link|Symlink)\(`)
	ents, _ := os.ReadDir(".")
	for _, e := range ents {
		if n := e.Name(); strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, "_test.go") && n != "store.go" {
			b, _ := os.ReadFile(n)
			for i, l := range strings.Split(string(b), "\n") {
				if re.MatchString(l) {
					t.Errorf("%s:%d writes without the store: %s", n, i+1, strings.TrimSpace(l))
				}
			}
		}
	}
}
