package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func (m *panel) press(k tea.KeyType, s string) {
	n, _ := m.Update(tea.KeyMsg{Type: k, Runes: []rune(s)})
	*m = n.(panel)
}
func TestNewUserFlow(t *testing.T) {
	b := sandbox(t)
	m := panel{b: b, width: 44, height: 12}
	m.reload()
	if !strings.Contains(m.View(), "啟動") {
		t.Fatal(m.View())
	}
	m.press(tea.KeyRunes, "+")
	m.press(tea.KeyEnter, "")
	m.press(tea.KeyRunes, "問題")
	m.press(tea.KeyLeft, "")
	m.press(tea.KeyRunes, "一")
	if m.draft != "問一題" {
		t.Fatal(m.draft)
	}
	m.press(tea.KeyEnter, "")
	if m.selected().Bot != "assistant" || m.selected().Goal != "問一題" {
		t.Fatal(m.View())
	}
	if _, e := b.Exec("UPDATE jobs SET state='answered', output=?", strings.Repeat("第一段測試文字\n", 80)+"結束"); e != nil {
		t.Fatal(e)
	}
	m.press(tea.KeyEnter, "")
	m.press(tea.KeyEnd, "")
	if !strings.Contains(m.View(), "結束") {
		t.Fatal(m.View())
	}
	for _, l := range strings.Split(m.View(), "\n") {
		if ansi.StringWidth(l) > m.width {
			t.Fatal(l)
		}
	}
}
func TestApprovalConfirmation(t *testing.T) {
	b := sandbox(t)
	_, e := b.Exec("INSERT INTO jobs(bot,state,goal,dir,mode) VALUES('assistant','approval','test','.','code')")
	if e != nil {
		t.Fatal(e)
	}
	m := panel{b: b, width: 80, height: 24}
	m.reload()
	m.press(tea.KeyEnter, "")
	m.press(tea.KeyRunes, "a")
	m.press(tea.KeyEsc, "")
	m.reload()
	if m.selected().State != "approval" {
		t.Fatal(m.View())
	}
	m.press(tea.KeyRunes, "a")
	m.press(tea.KeyRunes, "y")
	if m.selected().State != "queued" {
		t.Fatal(m.View())
	}
}
func TestNoPiStart(t *testing.T) {
	b := sandbox(t)
	t.Setenv("PATH", t.TempDir())
	if e := b.daemon("start"); e == nil || !strings.Contains(e.Error(), "PATH") {
		t.Fatal(e)
	}
}

func TestOneSentenceBot(t *testing.T) {
	b := sandbox(t)
	m := panel{b: b, width: 70, height: 20}
	for i := 0; i < 2; i++ {
		m.press(tea.KeyRunes, "b")
		m.press(tea.KeyRunes, "幫我整理會議待辦")
		m.press(tea.KeyEnter, "")
		if m.page != "pick" || !strings.Contains(m.View(), "幫我整理會議待辦") || len(m.b.roles) != 13 {
			t.Fatal(m.View())
		}
		m.press(tea.KeyEsc, "")
	}
	m.press(tea.KeyRunes, "c")
	if m.b.online() {
		t.Fatal("chat started the worker service")
	}
}
