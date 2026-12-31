// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// memStore keeps the records in memory: what does not go through the store does not see them.
type memStore struct{ fstest.MapFS }

func (s memStore) Write(rel string, b []byte) error {
	s.MapFS[rel] = &fstest.MapFile{Data: append([]byte{}, b...), Mode: 0644, ModTime: time.Now()}
	return nil
}
func (s memStore) Create(rel string, b []byte) error {
	if s.MapFS[rel] != nil {
		return os.ErrExist
	}
	return s.Write(rel, b)
}
func (s memStore) Remove(rel string) error                    { delete(s.MapFS, rel); return nil }
func (s memStore) Read(rel string) ([]byte, error)            { return s.MapFS.ReadFile(rel) }
func (s memStore) Stat(rel string) (fs.FileInfo, error)       { return s.MapFS.Stat(rel) }
func (s memStore) Open(rel string) (io.ReadSeekCloser, error) { return nil, errors.New("not used") }
func (s memStore) List(rel string) ([]string, error) {
	l, err := s.MapFS.ReadDir(rel)
	o := []string{}
	for _, e := range l {
		o = append(o, e.Name())
	}
	return o, err
}

// The records are found again when they are not files at all: every function that reads them asks the store.
func TestRecordsComeFromTheStore(t *testing.T) {
	storeRig(t)
	old := store
	store = memStore{fstest.MapFS{}}
	defer func() { store = old }()

	st := load("k1", "b1")
	st["attempts"] = A{M{"id": "a1", "set": "1.1"}}
	save("k1", "b1", st)
	if len(asA(load("k1", "b1")["attempts"])) != 1 {
		t.Error("maths record not found")
	}
	exSave("k1", exNew("fb", "x1"))
	if exLoad("k1", "fb", "x1") == nil {
		t.Error("course record not found")
	}
	if knowLoad(exFile("k1", "fb", "x1")) == nil {
		t.Error("course record not found by the statistics")
	}
	retrySave("k1", &ReSet{ID: "20261223-120000-abcdef", Parts: []*RePart{}})
	if retryLoad("k1", "20261223-120000-abcdef") == nil || len(retrySets("k1")) != 1 {
		t.Error("practice set not found")
	}
	writeJ(lessonFile("k1", "fb"), M{"l1": "2026-12-23"})
	if len(lessonsDone("k1", "fb")) != 1 {
		t.Error("finished lessons not found")
	}
	writeJ(exSettingsFile("k1"), M{"check": "parent"})
	if exChecker("k1") != "parent" {
		t.Error("course settings not found")
	}
	writeJ(kidDir("k1")+"/e1.json", M{"id": "e1"})
	if len(listAttempts("k1")) != 1 {
		t.Error("exam record not found")
	}
	writeJ(weightFile(), M{"more": 0.25})
	if moreWeight() != 0.25 {
		t.Error("weight not found")
	}
	writeJ(timeFile("k1"), M{"2026-12-23": M{"fr": 5}})
	if len(readM(timeFile("k1"))) != 1 {
		t.Error("study time not found")
	}
	writeJ(kidRoot("k1")+"/ink/b1~a1-1.1.json", M{"strokes": A{M{"p": A{1, 2, 3}}}})
	if inkEmpty("k1", "b1", "a1-1.1") || len(inkKeys("k1", "b1")) != 1 {
		t.Error("handwriting not found")
	}
	keepFirstInk("k1", "b1", M{"id": "a1"}, []string{"1.1"})
	if inkEmpty("k1", "b1", "a1-1.1.first") {
		t.Error("handwriting of the first check not kept")
	}
	keep(workDir("k1")+"/b1~a1-1.1~1766500000000-k.jpg", []byte("x"))
	if l := workList("k1", "b1"); len(l["a1-1.1"]) != 1 {
		t.Errorf("photo list: %v", l)
	}
}

func TestStoreReads(t *testing.T) {
	_, _ = storeRig(t)
	if _, err := store.Read("a/b.json"); !os.IsNotExist(err) {
		t.Errorf("missing file: %v", err)
	}
	if l, err := store.List("a"); !os.IsNotExist(err) || len(l) != 0 {
		t.Errorf("missing folder: %v %v", l, err)
	}
	for _, f := range []string{"a/b.json", "a/a.json"} {
		if err := store.Write(f, []byte("12345")); err != nil {
			t.Fatal(err)
		}
	}
	if b, err := store.Read("a/b.json"); err != nil || string(b) != "12345" {
		t.Errorf("read: %q %v", b, err)
	}
	if l, err := store.List("a"); err != nil || strings.Join(l, " ") != "a.json b.json" {
		t.Errorf("list, sorted: %v %v", l, err)
	}
	if st, err := store.Stat("a/b.json"); err != nil || st.Size() != 5 {
		t.Errorf("stat: %v", err)
	}
	if h, err := store.Open("a/b.json"); err != nil {
		t.Error(err)
	} else {
		h.Close()
	}
	for _, p := range []string{"", "../x.json", "a/../../x.json"} {
		if _, err := store.Read(p); err == nil || os.IsNotExist(err) {
			t.Errorf("outside the folder of the records: %q %v", p, err)
		}
	}
}

// The live records may be read on the Mac (make regrade, keychanges), only writing is refused.
func TestLiveRecordsCanBeRead(t *testing.T) {
	storeRig(t)
	old := liveRoot
	liveRoot = t.TempDir()
	defer func() { liveRoot = old }()
	DATA = liveRoot + "/data"
	t.Setenv("PROD_WRITE", "")
	if err := os.MkdirAll(DATA, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(DATA+"/x.json", []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if b, err := store.Read("x.json"); err != nil || string(b) != "{}" {
		t.Errorf("read: %q %v", b, err)
	}
	if err := store.Write("x.json", []byte("[]")); err == nil {
		t.Error("written")
	}
}

// Outside store.go only these functions read files themselves: books, answers, media and pages, never a record.
func TestOnlyTheStoreReadsRecords(t *testing.T) {
	content := map[string]bool{}
	for _, f := range strings.Fields(`readAny jsonCached exTests exRead exSets knowBook mathBookNames mathKnowBook books loadBookMeta mediaList mediaFile resolveMediaPath checkMedia folderName
		serveStatic api mathAPI onlineReady onlineAPI bookFileSum bookFiles bookVer`) {
		content[f] = true
	}
	reads := map[string]bool{"ReadFile": true, "ReadDir": true, "Stat": true, "Lstat": true, "Open": true}
	ents, _ := os.ReadDir(".")
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || n == "store.go" {
			continue
		}
		set := token.NewFileSet()
		f, err := parser.ParseFile(set, n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || content[fn.Name.Name] {
				continue
			}
			ast.Inspect(fn, func(x ast.Node) bool {
				if s, ok := x.(*ast.SelectorExpr); ok {
					if p, ok := s.X.(*ast.Ident); ok && p.Name == "os" && reads[s.Sel.Name] {
						t.Errorf("%s: %s reads a file without the store", set.Position(s.Pos()), fn.Name.Name)
					}
				}
				return true
			})
		}
	}
}
