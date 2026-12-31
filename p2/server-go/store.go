// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

/* Storage. Every record is read and written here, under the global lock (docs/development-design.md 5.1).
   A file is written next to the old one, flushed to the disk, renamed over it, and the folder is flushed: after a power cut there is
   the old file or the new one, never half of one. */

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

// Store: paths are relative to the folder of the records (DATA).
type Store interface {
	Write(rel string, b []byte) error  // replaces the whole file; missing folders are made
	Create(rel string, b []byte) error // a new file; os.ErrExist when there is one
	Remove(rel string) error           // no error when it is already gone
	Read(rel string) ([]byte, error)   // os.ErrNotExist when there is none, as the three below
	List(rel string) ([]string, error) // the names in a folder, sorted
	Stat(rel string) (fs.FileInfo, error)
	Open(rel string) (io.ReadSeekCloser, error) // for sending a file (photo, report)
}

type fileStore struct{}

var (
	store    Store = fileStore{}
	liveRoot       = filepath.Clean(env("LIVE_ROOT", "/path/to/live-site")) // the live site as a development computer sees it; the container uses /srv
	// storeStep is called before each step; the tests break one with it.
	storeStep = func(step, f string) error { return nil }
)

// liveGuard (D-012): on the Mac only the owner's release scripts may write to the live folders.
func liveGuard(f string) error {
	r, ok := strings.CutPrefix(filepath.Clean(f), liveRoot+"/")
	if !ok || os.Getenv("PROD_WRITE") == "1" {
		return nil
	}
	switch top, _, _ := strings.Cut(r, "/"); top {
	case "data", "public", "private", "bin":
		return errors.New("the live folder is not written without PROD_WRITE=1: " + f)
	}
	return nil
}

// file: the place of a record; reading is allowed everywhere, path is for writing.
func (fileStore) file(rel string) (string, error) {
	if !filepath.IsLocal(rel) || filepath.Clean(rel) == "." {
		return "", errors.New("not a file of the records: " + rel)
	}
	return filepath.Join(DATA, rel), nil
}

func (s fileStore) path(rel string) (string, error) {
	f, err := s.file(rel)
	if err != nil {
		return "", err
	}
	return f, liveGuard(f)
}

func (s fileStore) Read(rel string) ([]byte, error) {
	f, err := s.file(rel)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(f)
}

func (s fileStore) List(rel string) ([]string, error) {
	f, err := s.file(rel)
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(f)
	o := make([]string, len(ents))
	for i, e := range ents {
		o[i] = e.Name()
	}
	return o, err
}

func (s fileStore) Stat(rel string) (fs.FileInfo, error) {
	f, err := s.file(rel)
	if err != nil {
		return nil, err
	}
	return os.Stat(f)
}

func (s fileStore) Open(rel string) (io.ReadSeekCloser, error) {
	f, err := s.file(rel)
	if err != nil {
		return nil, err
	}
	h, err := os.Open(f)
	if err != nil { // not a nil *os.File in the interface
		return nil, err
	}
	return h, nil
}

func (s fileStore) Write(rel string, b []byte) error {
	f, err := s.path(rel)
	if err != nil {
		return err
	}
	return safeWrite(f, b)
}

func (s fileStore) Create(rel string, b []byte) error {
	f, err := s.path(rel)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(f); err == nil { // the global lock is held: nobody makes it in between
		return &os.PathError{Op: "create", Path: f, Err: os.ErrExist}
	} else if !os.IsNotExist(err) {
		return err
	}
	return safeWrite(f, b)
}

func (s fileStore) Remove(rel string) error {
	f, err := s.path(rel)
	if err != nil {
		return err
	}
	if err := os.Remove(f); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	return syncDir(filepath.Dir(f))
}

func safeWrite(f string, b []byte) (err error) {
	if err = safeMkdir(filepath.Dir(f)); err != nil {
		return err
	}
	t := fmt.Sprintf("%s.%d.tmp", f, os.Getpid())
	defer func() {
		if err != nil {
			os.Remove(t) // after the rename there is none
		}
	}()
	if err = storeStep("write", f); err != nil {
		return err
	}
	perm := os.FileMode(0644)
	switch filepath.Base(f) {
	case "users.json", "sessions.json", "agent.json":
		perm = 0600
	}
	h, err := os.OpenFile(t, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	_ = h.Chmod(perm)
	_, err = h.Write(b)
	if err == nil {
		err = storeStep("sync", f)
	}
	if err == nil {
		err = flush(h)
	}
	if e := h.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if err = storeStep("rename", f); err != nil {
		return err
	}
	if err = os.Rename(t, f); err != nil {
		return err
	}
	if err = storeStep("syncdir", f); err != nil {
		return err
	}
	return syncDir(filepath.Dir(f))
}

// safeMkdir makes the missing folders one by one and flushes the folder each of them is in.
func safeMkdir(d string) error {
	if st, err := os.Stat(d); err == nil && st.IsDir() {
		return nil
	}
	up := filepath.Dir(d)
	if up != d {
		if err := safeMkdir(up); err != nil {
			return err
		}
	}
	if err := storeStep("mkdir", d); err != nil {
		return err
	}
	if err := os.Mkdir(d, 0755); err != nil && !os.IsExist(err) {
		return err
	}
	return syncDir(up)
}

func syncDir(d string) error {
	if runtime.GOOS == "windows" { // it has no way to flush a folder
		return nil
	}
	h, err := os.Open(d)
	if err != nil {
		return err
	}
	defer h.Close()
	if err := flush(h); err != nil && !errors.Is(err, syscall.EINVAL) && !errors.Is(err, syscall.ENOTSUP) && !errors.Is(err, syscall.EPERM) && !errors.Is(err, syscall.EACCES) { // some file systems (SMB/FUSE) cannot flush a folder
		return err
	}
	return nil
}

// keep, drop and writeJ: the same with full paths, as the rest of the code has them; a failure ends the request.
func keep(f string, b []byte) {
	if err := store.Write(relData(f), b); err != nil {
		panic(err)
	}
}

func drop(f string) {
	if err := store.Remove(relData(f)); err != nil {
		panic(err)
	}
}

func writeJ(f string, v any) { keep(f, toJSON(v)) }

// readF, listF, hasF and recAny: reading with full paths, as the rest of the code has them.
func readF(f string) ([]byte, error)      { return store.Read(relData(f)) }
func statF(f string) (fs.FileInfo, error) { return store.Stat(relData(f)) }

// listF: the names in a folder of the records; none when it is not there yet.
func listF(d string) []string {
	l, _ := store.List(relData(d))
	return l
}

func hasF(f string) bool {
	if f == "" {
		return false
	}
	_, err := statF(f)
	return err == nil
}

// recAny is for showing only: nil when there is no record or it cannot be read.
func recAny(f string) any {
	b, err := readF(f)
	if err != nil {
		return nil
	}
	v, err := decodeAny(b)
	if err != nil {
		return nil
	}
	return v
}

// openF opens a file to send: a record through the store, a book or an answer file directly.
func openF(f string) (io.ReadSeekCloser, error) {
	if r, err := filepath.Rel(DATA, f); err == nil && filepath.IsLocal(r) {
		return store.Open(r)
	}
	h, err := os.Open(f)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// damaged: a record that is there but cannot be read. The request ends with it (apiEntry: 500), nothing is written, the file stays as it is.
type damaged struct{ file, why string }

func (d damaged) Error() string {
	return "record is damaged, left as it is: " + d.file + " (" + d.why + ")"
}

const damagedMsg = "This record cannot be read. Nothing was changed. Please tell a parent. / 记录读不出来，没有改动，请告诉家长。"

// readDoc: a record; nil when there is none yet. Everything that is changed and written back is read with it (or readStrict).
func readDoc(f string) M {
	b, err := readF(f)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		panic(damaged{f, err.Error()})
	}
	v, err := decodeAny(b)
	if err != nil {
		panic(damaged{f, fmt.Sprintf("%d bytes, %v", len(b), err)})
	}
	if asM(v) == nil {
		panic(damaged{f, "not an object"})
	}
	return asM(v)
}

// readStrict: the same, an empty record when there is none yet.
func readStrict(f string) M {
	if m := readDoc(f); m != nil {
		return m
	}
	return M{}
}

func relData(f string) string {
	r, err := filepath.Rel(DATA, f)
	if err != nil {
		panic(err)
	}
	return r
}

// openUsers reads the accounts at the start. Only a folder without accounts and without any record is a first installation: with a damaged
// file the site would ask whoever comes first for a new parent PIN and write over the accounts. So it does not start, and nothing is changed.
func openUsers() (*Users, error) {
	stop := func(why string) error {
		return fmt.Errorf("NOT STARTED, nothing was changed: %s: %s. Put the file back from a backup, then start again. / 没有启动，文件没有改动：账户文件有问题，请从备份放回，再启动", USERS, why)
	}
	b, err := os.ReadFile(USERS)
	if os.IsNotExist(err) {
		for _, d := range []string{"kids", "math", "plan", "time"} {
			if l, err := os.ReadDir(filepath.Join(DATA, d)); err != nil && !os.IsNotExist(err) {
				return nil, stop(err.Error())
			} else if len(l) > 0 {
				return nil, stop("the accounts are missing, but there are records in " + d)
			}
		}
		return &Users{Kids: []*Kid{}}, nil
	}
	if err != nil {
		return nil, stop(err.Error())
	}
	u, err := decodeUsers(b)
	if err != nil {
		return nil, stop(fmt.Sprintf("damaged (%d bytes, %v)", len(b), err))
	}
	if u.Parent == nil || u.Parent.Hash == "" { // the first thing ever written here is the parent's PIN
		return nil, stop("damaged (no parent in it)")
	}
	return u, nil
}

func decodeUsers(b []byte) (*Users, error) {
	u := &Users{}
	if err := json.Unmarshal(b, u); err != nil {
		return nil, err
	}
	if u.Kids == nil {
		u.Kids = []*Kid{}
	}
	return u, nil
}

func decodeSessions(b []byte, into map[string]*Sess) {
	var raw map[string]struct {
		Role string  `json:"role"`
		ID   string  `json:"id"`
		Exp  float64 `json:"exp"`
	}
	if json.Unmarshal(b, &raw) != nil {
		return
	}
	for k, v := range raw {
		into[k] = &Sess{Role: v.Role, ID: v.ID, Exp: int64(math.Floor(v.Exp))}
	}
}

// resetParentPIN safely updates the parent PIN offline without leaving users.json in an unstartable null state.
func resetParentPIN(pin string) error {
	if !validPin(pin) {
		return errors.New("PIN must be 4 to 32 characters")
	}
	if err := liveGuard(DATA); err != nil {
		return err
	}
	u, err := openUsers()
	if err != nil {
		return err
	}
	s, h := mkPin(pin)
	u.Parent = &Pin{Salt: s, Hash: h}
	if err := store.Write("users.json", toJSON(u)); err != nil {
		return err
	}
	sess := map[string]*Sess{}
	if b, err := readF(SESS); err == nil {
		decodeSessions(b, sess)
		changed := false
		for tok, x := range sess {
			if x.Role == "parent" {
				delete(sess, tok)
				changed = true
			}
		}
		if changed {
			if err := store.Write("sessions.json", toJSON(sess)); err != nil {
				return err
			}
		}
	}
	return nil
}
