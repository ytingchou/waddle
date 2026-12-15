package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSharePrivateState(t *testing.T) {
	sandbox(t)
	c, _ := catalog()
	if e := c.save("coach", "", "old", Profile{Model: "local-only"}, false); e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join(c.root, "bots", "coach")
	if e := os.WriteFile(filepath.Join(dir, "MEMORY.md"), []byte("private note"), 0600); e != nil {
		t.Fatal(e)
	}
	v, e := shareAction("/template", request{ID: "coach"})
	if e != nil || v.(map[string]string)["text"] != "old" {
		t.Fatal(v, e)
	}
	q := request{ID: "coach", Text: "new", Revision: revision("old")}
	if _, e = shareAction("/install-template", q); e != nil {
		t.Fatal(e)
	}
	if _, e = shareAction("/install-template", q); e == nil {
		t.Fatal("stale write")
	}
	c, _ = catalog()
	if c.configs["coach"].Model != "local-only" || !strings.Contains(c.roles["coach"], "private note") {
		t.Fatal("lost local state")
	}
	files, _ := filepath.Glob(filepath.Join(dir, ".previous-*.bak"))
	if len(files) != 1 {
		t.Fatal("missing backup")
	}
	if s, _ := readText(files[0]); s != "old" {
		t.Fatal("wrong backup")
	}
	for _, id := range []string{"assistant", "../coach", "missing"} {
		if _, e = shareAction("/install-template", request{ID: id, Text: "new", Revision: revision(c.roles[id])}); e == nil {
			t.Fatal(id)
		}
	}
}
func TestShareFilter(t *testing.T) {
	sandbox(t)
	for _, s := range []string{"password=sample", "API_KEY: sample", "帳號 alice", "a@example.org", "https://internal", "Bearer abc", "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----", "sk-123456789", "192.168.0.1", masked} {
		if scrub(s) != masked {
			t.Fatal(s)
		}
		if _, e := shareAction("/check-template", request{Text: s}); e == nil {
			t.Fatal("accepted", s)
		}
	}
}
