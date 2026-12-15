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
	"time"
)

type panel struct {
	composing            bool
	draft                string
	b                    Board
	list                 []Job
	index, width, height int
	inbox, detail        bool
	msg                  string
}
type refresh time.Time

func tick() tea.Cmd           { return tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return refresh(t) }) }
func (m panel) Init() tea.Cmd { return tick() }
func (m *panel) reload() {
	id := 0
	if len(m.list) > m.index {
		id = m.list[m.index].ID
	}
	a, e := m.b.jobs(m.inbox)
	if e != nil {
		m.msg = e.Error()
		return
	}
	m.list = a
	m.index = 0
	for i, j := range a {
		if j.ID == id {
			m.index = i
		}
	}
}
func (m panel) Update(event tea.Msg) (tea.Model, tea.Cmd) {
	switch v := event.(type) {
	case tea.WindowSizeMsg:
		m.width = v.Width
		m.height = v.Height
	case refresh:
		m.reload()
		return m, tick()
	case tea.KeyMsg:
		if m.composing {
			switch v.Type {
			case tea.KeyEsc:
				m.composing = false
			case tea.KeyBackspace:
				r := []rune(m.draft)
				if len(r) > 0 {
					m.draft = string(r[:len(r)-1])
				}
			case tea.KeySpace:
				m.draft += " "
			case tea.KeyRunes:
				m.draft += clean(string(v.Runes))
			case tea.KeyEnter:
				a := strings.SplitN(strings.TrimSpace(m.draft), " ", 3)
				if len(a) != 3 || (a[0] != "group" && a[0] != "ask" && a[0] != "code") {
					m.msg = "Use ask BOT TASK, code BOT TASK or group GROUP TASK"
					break
				}
				if a[0] == "group" {
					if name := groups[a[1]]; name != "" {
						a[1] = name
					}
				} else if !valid.MatchString(a[1]) {
					m.msg = "Choose one Bot"
					break
				}
				id, e := m.b.add(a[1], a[2], a[0])
				if e != nil {
					m.msg = e.Error()
					break
				}
				m.composing = false
				m.inbox = false
				m.detail = false
				m.msg = fmt.Sprintf("Task #%d added", id)
				m.reload()
				m.index = 0
			}
			return m, nil
		}
		switch v.String() {
		case "+":
			m.composing = true
			m.draft = ""
			m.msg = ""
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.index > 0 {
				m.index--
			}
		case "down", "j":
			if m.index+1 < len(m.list) {
				m.index++
			}
		case "i":
			m.inbox = !m.inbox
			m.detail = false
			m.reload()
		case "enter":
			m.detail = !m.detail
		case "r":
			m.reload()
		case "x", "n", "a":
			if m.detail && len(m.list) > 0 {
				j := m.list[m.index]
				action := map[string]string{"x": "cancel", "n": "reject", "a": "approve"}[v.String()]
				if action == "approve" && j.State != "approval" {
					m.msg = "Use waddle accept ID after checking the worktree"
					break
				}
				if e := m.b.change(j.ID, action); e != nil {
					m.msg = e.Error()
				} else {
					m.msg = action + " #" + strconv.Itoa(j.ID)
					m.detail = false
				}
				m.reload()
			}
		}
	}
	return m, nil
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r >= 127 && r < 160 {
			return ' '
		}
		return r
	}, s)
}
func (m panel) View() string {
	if m.composing {
		return " WADDLE / New task    Enter submit · Esc back\n\n ask assistant Explain this API\n group engineering Design a queue\n code python-engineer Add tests (requires approval)\n\n > " + m.draft + "█\n " + m.msg
	}
	title := "Tasks"
	if m.inbox {
		title = "Needs you"
	}
	s := fmt.Sprintf(" WADDLE  /  %s    %d     + new   ↕ select   i inbox   enter details   q quit\n\n", title, len(m.list))
	if len(m.list) == 0 {
		s += " No tasks here. Try: waddle ask assistant \"Hello\"\n Start workers with: waddle serve\n"
	}
	limit := max(1, m.height-7)
	for i := max(0, m.index-limit+1); i < len(m.list) && i < max(0, m.index-limit+1)+limit; i++ {
		j := m.list[i]
		mark := " "
		if i == m.index {
			mark = "›"
		}
		if m.detail {
			if i != m.index {
				continue
			}
			s += fmt.Sprintf(" #%d   %s   %s   %s\n Project %s\n Tree %s  PORT %d\n Goal %s\n\n %s\n\n a approve full Pi access · n reject · x cancel · waddle task %d for logs\n", j.ID, j.Bot, j.Mode, j.State, clean(j.Dir), clean(j.Tree), j.Port, clean(j.Goal), short(clean(j.Output), max(80, (m.height-14)*m.width/2)), j.ID)
			continue
		}
		s += fmt.Sprintf("%s %4d  %-12s %-20s %s\n", mark, j.ID, j.State, short(j.Bot, 17), short(clean(j.Goal), max(8, (m.width-46)/2)))
	}
	return s + "\n " + m.msg + "\n"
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
		return b.daemon(a[0])
	case "serve":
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
			fmt.Printf("Task #%d • waddle task %d\n", id, id)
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
			fmt.Println("Task", next)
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
