package main

import (
	"context"

	"encoding/pem"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRepoFormats(t *testing.T) {
	for _, addr := range []string{"https://org@dev.azure.com/org/Big%20Project/_git/catalog", "git@ssh.dev.azure.com:v3/org/project/catalog", "https://gitlab.corp/group/sub/project.git", "ssh://git@gitlab.corp:2222/team/bots.git", "git@gitlab.com:team/bots.git"} {
		remote, ref, e := privateRemote("git+" + addr + "#release/bots")
		if e != nil || ref != "refs/heads/release/bots" || strings.Contains(remote, "org@") {
			t.Fatal(addr, e)
		}
	}
	for _, addr := range []string{"file:///tmp/repo", "http://example.org/x/y", "https://user:secret@gitlab.com/u/repo.git", "https://org:pwd@dev.azure.com/org/p/_git/x", "https://gitlab.com/x/y?key=x", "git@-host:x/y", "git@host:x/y#--upload-pack", "ext::foo"} {
		if _, _, e := privateRemote("git+" + addr); e == nil {
			t.Fatal(addr)
		}
	}
}
func TestAuthenticatedGit(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux Git HTTP fixture")
	}
	sandbox(t)
	root := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(root, "gitconfig"))
	repo := filepath.Join(root, "group", "bots.git")
	if e := os.MkdirAll(repo, 0700); e != nil {
		t.Fatal(e)
	}
	git := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(string(out))
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-b", "main")
	if e := os.WriteFile(filepath.Join(repo, "team-bots.json"), samples, 0600); e != nil {
		t.Fatal(e)
	}
	git("add", "team-bots.json")
	git("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-m", "catalog")
	backend := &cgi.Handler{Path: filepath.Join(git("--exec-path"), "git-http-backend"), Env: []string{"GIT_PROJECT_ROOT=" + root, "GIT_HTTP_EXPORT_ALL=1"}}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pwd, _ := r.BasicAuth()
		if user != "fixture" || pwd != "local" {
			w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
			w.WriteHeader(401)
			return
		}
		backend.ServeHTTP(w, r)
	}))
	defer srv.Close()
	ca := filepath.Join(root, "ca.pem")
	if e := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("GIT_SSL_CAINFO", ca)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	src := "git+" + srv.URL + "/group/bots.git#main"
	if _, e := privateMarket(context.Background(), src); e == nil {
		t.Fatal("unexpected anonymous access")
	}
	git("config", "--global", "credential.helper", "!f() { echo username=fixture; echo password=local; }; f")
	if items, e := privateMarket(context.Background(), src); e != nil || len(items) != 3 {
		t.Fatal(e)
	}
}
