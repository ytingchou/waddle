package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarketLifecycle(t *testing.T) {
	sandbox(t)
	c, _ := catalog()
	src := filepath.Join(t.TempDir(), "team-bots.json")
	if e := os.WriteFile(src, samples, 0600); e != nil {
		t.Fatal(e)
	}
	list := func() offer {
		v, e := market(context.Background(), c, request{Source: src, Remember: true}, false)
		if e != nil {
			t.Fatal(e)
		}
		return v.([]offer)[0]
	}
	install := func(o offer, i int) error {
		v := o.Versions[i]
		_, e := market(context.Background(), c, request{Source: src, ID: o.Local, Version: v.Version, Revision: o.Revision, Text: v.Prompt}, true)
		return e
	}
	b := list()
	if marketSource(c) != src || install(b, 1) != nil {
		t.Fatal("install")
	}
	file := filepath.Join(c.root, "bots", b.Local, "MEMORY.md")
	if e := os.WriteFile(file, []byte("private"), 0600); e != nil {
		t.Fatal(e)
	}
	prev := list()
	if strings.Contains(prev.Current, "private") || install(prev, 0) != nil || install(prev, 0) == nil {
		t.Fatal("update")
	}
	if list().Installed != "1.1.0" || install(list(), 1) != nil || list().Installed != "1.0.0" {
		t.Fatal("rollback")
	}
	if v, _ := readText(file); v != "private" {
		t.Fatal("memory")
	}
	if _, e := parseMarket([]byte(strings.Replace(string(samples), "會議決議助理", "password=bad", 1))); e == nil {
		t.Fatal("secret")
	}
	if _, e := readMarket(context.Background(), "http://example.org/team-bots.json"); e == nil {
		t.Fatal("http")
	}
}

func TestMarketHTTPS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("unexpected request")
		}
		if r.URL.Path == "/redirect/team-bots.json" {
			http.Redirect(w, r, "/team-bots.json", 302)
			return
		}
		w.Write(samples)
	}))
	defer srv.Close()
	old := upstream
	defer func() { upstream = old }()
	upstream = srv.Client()
	upstream.CheckRedirect = old.CheckRedirect
	if items, e := readMarket(context.Background(), srv.URL+"/team-bots.json"); e != nil || len(items) != 3 {
		t.Fatal(e)
	}
	for _, s := range []string{"/redirect/team-bots.json", "/team-bots.json?token=example"} {
		if _, e := readMarket(context.Background(), srv.URL+s); e == nil {
			t.Fatal("unexpected success")
		}
	}
}
