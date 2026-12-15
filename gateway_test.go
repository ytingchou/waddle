package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGateway(t *testing.T) {
	for _, base := range []string{"http://example.org", "https://u:p@example.org", "https://example.org/?secret=x", "file:///abc"} {
		g := gateway{Base: base, Key: "key"}
		if g.validate() == nil {
			t.Fatalf("accepted %s", base)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" {
			t.Error("missing key")
		}
		if r.URL.Path == "/redirect/models" {
			http.Redirect(w, r, "/models", 302)
			return
		}
		if r.URL.Path == "/models" {
			w.Write([]byte(`{"data":[{"id":"demo"}]}`))
			return
		}
		var body struct {
			Messages []message
			Model    string
		}
		json.NewDecoder(r.Body).Decode(&body)
		if body.Model == "bad" {
			http.Error(w, "test secret", 401)
			return
		}
		if len(body.Messages) != 2 && len(body.Messages) != 14 {
			t.Error("unexpected history")
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"OK"}}]}`))
	}))
	defer srv.Close()
	a := webApp{}
	g := gateway{Base: srv.URL, Key: "test", Model: "demo"}
	run := func(path string) (any, error) { return a.configure(httptest.NewRequest("POST", path, nil), g) }
	if v, e := run("/models"); e != nil || v.([]string)[0] != "demo" {
		t.Fatal(v, e)
	}
	if _, e := run("/connect"); e != nil {
		t.Fatal(e)
	}
	if _, e := a.active.Load().chat(context.Background(), "role", request{Text: "問", History: make([]chatTurn, 9)}); e != nil {
		t.Fatal(e)
	}
	g.Model = "bad"
	if _, e := run("/connect"); e == nil || strings.Contains(e.Error(), "secret") || a.active.Load().Model != "demo" {
		t.Fatal("failed switch")
	}
	g.Base += "/redirect"
	if _, e := run("/models"); e == nil {
		t.Error("followed redirect")
	}
	run("/disconnect")
	if a.active.Load() != nil {
		t.Fatal("still connected")
	}
}
