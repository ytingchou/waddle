package main

import (
	"strings"
	"testing"
)

func TestWebDesk(t *testing.T) {
	b := sandbox(t)
	defer b.Close()
	c := b.Catalog
	run := func(q request) any {
		t.Helper()
		v, e := desk(c, q)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	run(request{Action: "star", ID: "assistant"})
	run(request{Action: "note", ID: "assistant", Text: "private preference"})
	run(request{Action: "save", ID: "assistant", History: []chatTurn{{Question: "中文", Answer: "範例"}}})
	d := run(request{Action: "find", Text: "範例"}).(deskState)
	if !d.Bots["assistant"].Star || len(d.Saved) != 1 {
		t.Fatal(d)
	}
	n := d.Saved[0].ID
	if run(request{Action: "read", ID: "assistant", Number: n}).([]chatTurn)[0].Question != "中文" {
		t.Fatal("lost history")
	}
	if _, e := desk(c, request{Action: "read", ID: "architect", Number: n}); e == nil {
		t.Fatal("cross-role history")
	}
	if _, e := desk(c, request{Action: "approve", Number: n}); e == nil {
		t.Fatal("web cannot grant full tools")
	}
	run(request{Action: "remove", Number: n})
	if len(run(request{}).(deskState).Saved) != 0 {
		t.Fatal("not deleted")
	}
	if e := webRole(c, request{ID: "assistant"}); e != nil || !strings.Contains(c.roles["assistant"], "private preference") {
		t.Fatal(e)
	}
	if e := webRole(c, request{ID: "assistant", HelpBot: true}); e != nil || strings.Contains(c.roles["assistant"], "private preference") {
		t.Fatal("helper received preference")
	}
	v, e := shareAction("/template", request{ID: "assistant"})
	if e != nil || strings.Contains(v.(map[string]string)["text"], "private preference") {
		t.Fatal("leaked note")
	}
}
func TestChatStream(t *testing.T) {
	var s strings.Builder
	if e := deltas(strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\n\ndata: [DONE]\n"), func(v string) { s.WriteString(v) }); e != nil || s.String() != "你好" {
		t.Fatal(e)
	}
	if deltas(strings.NewReader("data: {}\n"), func(string) {}) == nil {
		t.Fatal("truncated response")
	}
}
