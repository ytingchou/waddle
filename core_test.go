package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPlanCoalescesAndPauses(t *testing.T) {
	b := sandbox(t)
	now := time.Now().Truncate(time.Second)
	r, e := b.Exec("INSERT INTO plans(bot,goal,period,due) VALUES('assistant','test','weekly',?)", now.AddDate(0, 0, -22).Unix())
	if e != nil {
		t.Fatal(e)
	}
	n, _ := r.LastInsertId()
	act := func(a string) {
		t.Helper()
		if _, e := b.core(request{Action: a, Number: n}); e != nil {
			t.Fatal(e)
		}
	}
	tick := func(at time.Time, count int) {
		t.Helper()
		if e := b.tick(at); e != nil {
			t.Fatal(e)
		}
		var got int
		if e := b.QueryRow("SELECT count(*) FROM jobs").Scan(&got); e != nil || got != count {
			t.Fatal(got, e)
		}
	}
	act("pause")
	tick(now, 0)
	act("resume")
	tick(now, 1)
	tick(now, 1)
	v, e := b.view()
	if e != nil || len(v.Plans) != 1 || v.Plans[0].Due != now.AddDate(0, 0, 6).Unix() {
		t.Fatal(v, e)
	}
	later := now.AddDate(0, 0, 9)
	tick(later, 1)
	if _, e = b.Exec("UPDATE jobs SET state='decision'"); e != nil {
		t.Fatal(e)
	}
	tick(later, 1)
	if _, e = b.Exec("UPDATE jobs SET state='answered'"); e != nil {
		t.Fatal(e)
	}
	tick(later, 2)
	act("delete")
	tick(later.AddDate(0, 0, 30), 2)
	if _, e = b.Exec("INSERT INTO plans(bot,goal,period,due) VALUES('assistant','one','once',?)", now.Unix()); e != nil {
		t.Fatal(e)
	}
	tick(now, 3)
	tick(now, 3)
}
func TestRoundCheckpoint(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	b := sandbox(t)
	if b.checkTeam("assistant,assistant") || b.checkTeam("assistant,ghost") || b.checkTeam("assistant,architect,code-reviewer,weekly-reporter,jira-pm,automation,uiux-designer") {
		t.Fatal("invalid team")
	}
	path := t.TempDir()
	if e := os.WriteFile(filepath.Join(path, "pi"), []byte(`#!/bin/sh
case "$(cat)" in
 *approved-choice*) echo "final";;
 *第\ 2\ 位*) echo "[ASK_USER] choose";;
 *) echo "first";;
esac
`), 0700); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", path+":"+os.Getenv("PATH"))
	tx, e := b.Begin()
	if e != nil {
		t.Fatal(e)
	}
	n, e := queueRound(tx, "assistant,architect", "test", b.root)
	if e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	run := func() Job {
		t.Helper()
		j, e := b.claim()
		if e != nil {
			t.Fatal(e)
		}
		b.work(context.Background(), j)
		v, e := b.core(request{Action: "detail", Number: n})
		if e != nil {
			t.Fatal(e)
		}
		return v.(Job)
	}
	if j := run(); j.State != "decision" {
		t.Fatal(j)
	}
	q := request{Action: "answer", Number: n, Text: "approved-choice"}
	if _, e = b.core(q); e != nil {
		t.Fatal(e)
	}
	if _, e = b.core(q); e == nil {
		t.Fatal("double submit")
	}
	if j := run(); j.State != "answered" || strings.Count(j.Output, "[assistant]") != 1 || !strings.Contains(j.Output, "final") {
		t.Fatal(j)
	}
}
