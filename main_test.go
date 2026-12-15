package main

import "testing"

func TestBot(t *testing.T) {
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("USERPROFILE", d)
	for _, id := range []string{"../bad", "assistant", "-bad"} {
		if run([]string{"create", id, "test"}) == nil {
			t.Fatal(id)
		}
	}
	for _, a := range [][]string{{"create", "helper", "help"}, {"show", "helper"}, {"show", "architect"}} {
		if err := run(a); err != nil {
			t.Fatal(err)
		}
	}
	if run([]string{"create", "helper", "changed"}) == nil {
		t.Fatal("overwrite")
	}
}
