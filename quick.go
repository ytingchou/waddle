package main

import (
	"crypto/sha256"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os/exec"
	"strings"
)

// One description maps to one reusable role, even across restarts.
func (c Catalog) quick(description string) (string, error) {
	s := strings.Join(strings.Fields(description), " ")
	if s == "" {
		return "", fmt.Errorf("請用一句話描述 Bot 的工作")
	}
	id := fmt.Sprintf("my-%x", sha256.Sum256([]byte(s)))[:15]
	if c.roles[id] == s {
		return id, nil
	}
	if e := c.save(id, "", s, Profile{}, false); e != nil {
		return "", e
	}
	return id, nil
}

type returned struct{ err error }

func (m panel) talk(id string) (tea.Model, tea.Cmd) {
	m.page = ""
	if e := piCheck(); e != nil {
		m.msg = e.Error()
		return m, nil
	}
	cmd := exec.Command("pi", append(m.b.options(id), "--no-tools")...)
	return m, tea.ExecProcess(cmd, func(e error) tea.Msg { return returned{e} })
}
