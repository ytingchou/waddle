package main

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func sandbox(t *testing.T) Board {
	t.Helper()
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("USERPROFILE", d)
	c, e := catalog()
	if e != nil {
		t.Fatal(e)
	}
	b, e := board(c)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { b.Close() })
	return b
}
func TestPrivate(t *testing.T) {
	b := sandbox(t)
	if e := b.save("mentor", "", "Teach Go", Profile{Thinking: "medium"}, false); e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join(b.root, "bots", "mentor")
	if e := os.WriteFile(filepath.Join(dir, "MEMORY.md"), []byte("SECRET"), 0600); e != nil {
		t.Fatal(e)
	}
	c, e := catalog()
	if e != nil || !strings.Contains(c.roles["mentor"], "SECRET") {
		t.Fatal(e)
	}
	dst := filepath.Join(t.TempDir(), "shared")
	if e = c.save("mentor", "", dst, Profile{}, true); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(dst, "MEMORY.md")); !os.IsNotExist(e) {
		t.Fatal("memory leak")
	}
	if e = c.save("copy", dst, "", Profile{}, false); e != nil {
		t.Fatal(e)
	}
	c, _ = catalog()
	if c.roles["copy"] != "Teach Go" || c.configs["copy"].Thinking != "medium" {
		t.Fatal("bad copy")
	}
}
func TestAtomicClaim(t *testing.T) {
	b := sandbox(t)
	other, e := board(b.Catalog)
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	if _, e = b.add("assistant", "test", "ask"); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	count := make(chan int, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			j, e := []Board{b, other}[i%2].claim()
			if e == nil {
				count <- j.ID
			} else if e != sql.ErrNoRows {
				t.Error(e)
			}
		}(i)
	}
	wg.Wait()
	if len(count) != 1 {
		t.Fatal(len(count))
	}
}
func TestDelegationAndReview(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fixture")
	}
	b := sandbox(t)
	repo := t.TempDir()
	old, _ := os.Getwd()
	defer os.Chdir(old)
	if e := os.Chdir(repo); e != nil {
		t.Fatal(e)
	}
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=a@example.org", "commit", "-qm", "base", "--allow-empty"}} {
		if out, e := exec.Command("git", args...).CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
	}
	bin := t.TempDir()
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	if e := os.WriteFile(filepath.Join(bin, "pi"), []byte(`#!/bin/sh
cat >/dev/null
case "$*" in
*Compare*) echo "@assistant please check";;
*--no-tools*) echo "static";;
*) echo demo > added; echo changed;;
esac
`), 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := b.add("architect,assistant", "test", "group"); e != nil {
		t.Fatal(e)
	}
	j, e := b.claim()
	if e != nil {
		t.Fatal(e)
	}
	b.work(context.Background(), j)
	rows, e := b.jobs(false)
	if e != nil || !strings.Contains(rows[0].Output, "[assistant] static") {
		t.Fatal(rows, e)
	}
	id, e := b.add("python-engineer", "edit", "code")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = b.claim(); e != sql.ErrNoRows {
		t.Fatal("approval bypass")
	}
	if b.change(int(id), "accept") == nil {
		t.Fatal("accept bypass")
	}
	if e = b.change(int(id), "approve"); e != nil {
		t.Fatal(e)
	}
	j, e = b.claim()
	if e != nil {
		t.Fatal(e)
	}
	b.work(context.Background(), j)
	rows, e = b.jobs(true)
	if e != nil || len(rows) != 1 || rows[0].State != "review" || rows[0].Port < 3100 {
		t.Fatal(rows, e)
	}
	if _, e = os.Stat("added"); !os.IsNotExist(e) {
		t.Fatal("workspace leaked")
	}
	if e = b.verify(j.ID, []string{"git", "ls-files", "--error-unmatch", "added"}); e != nil {
		t.Fatal(e)
	}
	if e = b.change(j.ID, "accept"); e != nil {
		t.Fatal(e)
	}
}

func TestGitRegistry(t *testing.T) {
	b := sandbox(t)
	repo := t.TempDir()
	dir := filepath.Join(repo, "bots")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if e := b.save("assistant", "", filepath.Join(dir, "buddy"), Profile{}, true); e != nil {
		t.Fatal(e)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "bots"}, {"-c", "user.name=T", "-c", "user.email=a@example.org", "commit", "-qm", "roles"}} {
		if v, e := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); e != nil {
			t.Fatal(e, string(v))
		}
	}
	if e := registry(b.Catalog, repo, "buddy"); e != nil {
		t.Fatal(e)
	}
	c, e := catalog()
	if e != nil || c.roles["buddy"] != c.roles["assistant"] {
		t.Fatal("Git import", e)
	}
}

func TestGroupCycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fixture")
	}
	b := sandbox(t)
	bin := t.TempDir()
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	if e := os.WriteFile(filepath.Join(bin, "pi"), []byte("#!/bin/sh\ncat >/dev/null\necho '@assistant loop'\n"), 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := b.add("assistant,architect", "test", "group"); e != nil {
		t.Fatal(e)
	}
	j, e := b.claim()
	if e != nil {
		t.Fatal(e)
	}
	b.work(context.Background(), j)
	rows, e := b.jobs(true)
	if e != nil || len(rows) != 1 || rows[0].State != "failed" {
		t.Fatal(e, rows)
	}
}
