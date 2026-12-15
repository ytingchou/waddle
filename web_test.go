package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebAccess(t *testing.T) {
	sandbox(t)
	app := webApp{host: "127.0.0.1:12345", token: "test"}
	for _, tc := range []struct {
		host, origin, key string
		status            int
	}{
		{app.host, "https://example.org", "test", 403},
		{app.host, "http://" + app.host, "", 403},
		{"example.org", "http://" + app.host, "test", 403},
		{app.host, "http://" + app.host, "test", 200},
	} {
		req := httptest.NewRequest("POST", "http://"+tc.host+"/list", strings.NewReader("{}"))
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-Waddle", tc.key)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatalf("%v: %d", tc, w.Code)
		}
	}
}

func TestGuideSeen(t *testing.T) {
	sandbox(t)
	t.Setenv("PATH", t.TempDir())
	app := webApp{host: "127.0.0.1:12345", token: "secret"}
	for _, step := range []struct{ path, want string }{{"/list", `"first":true`}, {"/dismiss", "true"}, {"/list", `"first":false`}, {"/list", `"ready":false`}} {
		req := httptest.NewRequest("POST", "http://"+app.host+step.path, strings.NewReader("{}"))
		req.Header.Set("Origin", "http://"+app.host)
		req.Header.Set("X-Waddle", app.token)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		if w.Code != 200 || !strings.Contains(w.Body.String(), step.want) {
			t.Fatal(step, w.Body.String())
		}
	}
}

func TestPiProviderInheritance(t *testing.T) {
	c := Catalog{roles: map[string]string{"assistant": "hello"}, configs: map[string]Profile{}}
	for _, model := range []string{"", "inherit", "team/model"} {
		c.configs["assistant"] = Profile{Model: model}
		args := c.options("assistant")
		if len(args) != 2 && model != "team/model" {
			t.Fatal(args)
		}
		if model == "team/model" && (len(args) != 4 || args[2] != "--model" || args[3] != model) {
			t.Fatal(args)
		}
	}
}
