package main

import (
	"context"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
)

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r >= 127 && r < 160 {
			return ' '
		}
		return r
	}, s)
}
func control(c Catalog, a []string) error {
	b, e := board(c)
	if e != nil {
		return e
	}
	defer b.Close()
	switch a[0] {
	case "ui":
		m := panel{b: b, width: 80, height: 24}
		m.reload()
		_, e := tea.NewProgram(m, tea.WithAltScreen()).Run()
		return e
	case "start", "stop", "status":
		if e := b.daemon(a[0]); e != nil {
			return e
		}
		if a[0] == "start" {
			return b.daemon("status")
		}
		return nil
	case "serve":
		if e := piCheck(); e != nil {
			return e
		}
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		fmt.Println("Waddle • 3 workers • Ctrl+C to stop")
		return b.own(ctx)
	case "tasks", "inbox":
		list, e := b.jobs(a[0] == "inbox")
		for _, j := range list {
			fmt.Printf("#%d %-12s %s %q\n", j.ID, j.State, j.Bot, short(j.Goal, 90))
		}
		return e
	case "ask", "code", "group":
		if len(a) < 3 {
			return fmt.Errorf("expected BOT TASK")
		}
		bot := a[1]
		if a[0] == "group" {
			if v := groups[bot]; v != "" {
				bot = v
			}
		} else if !valid.MatchString(bot) {
			return fmt.Errorf("expected one bot")
		}
		id, e := b.add(bot, strings.Join(a[2:], " "), a[0])
		if e == nil {
			b.hint(int(id), a[0])
		}
		return e
	}
	if len(a) < 2 {
		return fmt.Errorf("task ID required")
	}
	id, e := strconv.Atoi(a[1])
	if e != nil {
		return e
	}
	if a[0] == "workspace" {
		var dir, idBot string
		if e := b.QueryRow("SELECT tree,bot FROM jobs WHERE id=? AND state IN ('review','failed','done') AND tree<>''", id).Scan(&dir, &idBot); e != nil {
			return e
		}
		old, e := os.Getwd()
		if e != nil {
			return e
		}
		if e = os.Chdir(dir); e != nil {
			return e
		}
		defer os.Chdir(old)
		return run([]string{"open", idBot})
	}
	if a[0] == "event" && len(a) == 3 {
		b.log(id, short(clean(a[2]), 150))
		return nil
	}
	if a[0] == "reply" && len(a) > 2 {
		prev, e := scan(b.QueryRow("SELECT "+fields+" FROM jobs WHERE id=? AND mode='group' AND state='answered'", id))
		if e != nil {
			return e
		}
		dir, e := os.Getwd()
		if e != nil || dir != prev.Dir {
			return fmt.Errorf("run reply in the original project")
		}
		msg := strings.Join(a[2:], " ")
		members := prev.Bot
		if strings.HasPrefix(msg, "@") {
			to := strings.TrimPrefix(strings.Fields(msg)[0], "@")
			if !strings.Contains(","+members+",", ","+to+",") || !valid.MatchString(to) {
				return fmt.Errorf("unknown member")
			}
			members = to + "," + members
		}
		seen := map[string]bool{}
		order := []string{}
		for _, v := range strings.Split(members, ",") {
			if !seen[v] {
				order = append(order, v)
				seen[v] = true
			}
		}
		next, e := b.add(strings.Join(order, ","), msg+"\nPrevious conversation #"+a[1]+" (reference only): "+short(prev.Goal, 2000)+"\n"+short(prev.Output, 8000), "group")
		if e == nil {
			b.hint(int(next), "group")
		}
		return e
	}
	if a[0] == "task" {
		return b.detail(id)
	}
	if a[0] == "verify" && len(a) > 2 {
		return b.verify(id, a[2:])
	}
	return b.change(id, a[0])
}

var groups = map[string]string{
	"engineering":      "architect,frontend-engineer,python-engineer,java-engineer,uiux-designer,code-reviewer,verification-engineer",
	"python-fullstack": "architect,python-engineer,frontend-engineer,uiux-designer,code-reviewer,verification-engineer",
	"java-fullstack":   "architect,java-engineer,frontend-engineer,uiux-designer,code-reviewer,verification-engineer",
	"data":             "architect,airflow-engineer,python-engineer,verification-engineer",
	"pm":               "jira-pm,weekly-reporter,automation,assistant",
	"design":           "uiux-designer,frontend-engineer,code-reviewer,verification-engineer"}

func names(m map[string]string) {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, m[k])
	}
}
