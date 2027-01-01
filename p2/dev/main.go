// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

// Runs the site from the source code, the same way on Windows, macOS, Linux and in Docker. Needs only Go. Guide: README.md
//
//	cd p2/dev && go run .            then open http://localhost:8080
//	go run . -port 9000              another port
//	go run . -build                  only build and put the site together, do not start it
//
// Everything it makes is in run/ in the main folder: run/exam-server, run/site (made new at every start), run/records (accounts and answers, kept).
// Pages are copied: after a change in p2/public or p2/server-go stop it (Ctrl-C) and start it again.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
)

const help = `Runs the site from the source code. Accounts and answers are kept in run/records.
从源码运行网站。账号和答题记录保存在 run/records。
Lance le site depuis le code source. Les comptes et les réponses sont gardés dans run/records.

  go run .               http://localhost:8080
  go run . -port 9000    http://localhost:9000
  go run . -build        run/site

`

func main() {
	log.SetFlags(0)
	port := flag.String("port", "8080", "port of the site / 网站的端口 / port du site")
	only := flag.Bool("build", false, "build only, do not start / 只编译和拼好网站，不启动 / compiler sans lancer")
	flag.Usage = func() { fmt.Fprint(os.Stderr, help); flag.PrintDefaults() }
	flag.Parse()
	root, err := top()
	check(err)
	run := filepath.Join(root, "run")
	site := filepath.Join(run, "site")
	exe := filepath.Join(run, "exam-server")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	check(os.RemoveAll(site))
	for _, d := range []string{"public/books", "public/mathbooks", "private/keys", "private/math", "private/media"} {
		check(os.MkdirAll(filepath.Join(site, filepath.FromSlash(d)), 0o755))
	}
	src := filepath.Join(root, "p2", "server-go")
	log.Println("building", src)
	c := command(src, "go", "build", "-o", exe, ".")
	c.Env = append(os.Environ(), "CGO_ENABLED=0")
	check(c.Run())
	check(os.CopyFS(filepath.Join(site, "public"), os.DirFS(filepath.Join(root, "p2", "public"))))
	check(os.CopyFS(site, os.DirFS(filepath.Join(root, "p2", "dev", "sample"))))
	if own := filepath.Join(root, "content"); exists(own) { // your own books: content/public, content/private (docs/SCAN.md)
		check(os.CopyFS(site, os.DirFS(own)))
	}
	if lib := filepath.Join(root, "public", "lib"); exists(lib) {
		check(os.CopyFS(filepath.Join(site, "public", "lib"), os.DirFS(lib)))
	} else {
		log.Println("public/lib is missing: no formulas, no PDF (README.md, 1)\n缺少 public/lib：公式和 PDF 显示不了\npublic/lib manque : ni formules ni PDF")
	}
	if *only {
		log.Println("built", exe, "and", site)
		return
	}
	records := filepath.Join(run, "records")
	check(os.MkdirAll(records, 0o755))
	log.Println("open http://localhost:" + *port + "   (Ctrl-C: stop / 停止 / arrêter)")
	c = command(run, exe)
	c.Env = append(os.Environ(), "PORT="+*port, "APP_ROOT="+site, "DATA_DIR="+records, "MAC_WAKE=127.0.0.1:9")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	check(c.Start())
	go func() { <-stop; c.Process.Kill() }()
	if err := c.Wait(); err != nil {
		var e *exec.ExitError
		if !errors.As(err, &e) || e.ExitCode() > 0 { // -1: stopped with Ctrl-C
			log.Fatal("the site stopped: ", err)
		}
	}
}

// top: the main folder, looked for from here upwards.
func top() (string, error) {
	d, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if exists(filepath.Join(d, "p2", "server-go", "go.mod")) {
			return d, nil
		}
		up := filepath.Dir(d)
		if up == d {
			return "", errors.New("start it inside the source folder: cd p2/dev, then go run .")
		}
		d = up
	}
}

func command(dir, name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.Dir, c.Stdout, c.Stderr = dir, os.Stdout, os.Stderr
	return c
}

func exists(f string) bool { _, err := os.Stat(f); return err == nil }

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "stopped:", err)
		os.Exit(1)
	}
}
