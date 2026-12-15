package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Never export c.roles for a profile: it contains the private memory.
func (c Catalog) publicPrompt(id string) (string, error) {
	if !valid.MatchString(id) || c.roles[id] == "" {
		return "", errors.New("找不到角色")
	}
	if _, ok := c.configs[id]; ok {
		_, s, e := profile(filepath.Join(c.root, "bots", id))
		return s, e
	}
	return c.roles[id], nil
}

var sensitiveLine = regexp.MustCompile(`(?i)\b(password|passwd|pwd|api[ _-]?key|access[ _-]?key|secret|authorization|credentials?|token)\b|\b(user(name)?|login|account)\s+is\s+|密令|口令|用户名|使用者名稱|身分證|帳戶|內部專案|\b[A-Z][12]\d{8}\b|(password|passwd|pwd|user(name)?|login|account|api[ _-]?key|access[ _-]?key|token|authorization|secret|credential|cookie|session|private[ _-]?key|bearer|host|server)["' ]*[:=]|bearer\s+|\b(sk-|gh[pousr]_|github_pat_|xox[baprs]-|AKIA|eyJ)[A-Za-z0-9_.-]{5,}|[A-Za-z0-9_+=/-]{32,}|@|://|www\.|\b(\d{1,3}\.){3}\d{1,3}\b|[a-z]:[\\/]|/(home|users|root)/|\+?\d[\d -]{8,}\d|帳號|账号|密碼|密码|金鑰|密钥|機密|机密|保密|內部限定|confidential|private key`)
var keyBlock = regexp.MustCompile(`(?is)-----BEGIN [^-]*KEY-----.*?(?:-----END [^-]*KEY-----|$)`)

const masked = "【已移除敏感內容】"

func scrub(s string) string {
	if keyBlock.MatchString(s) {
		return masked
	}
	lines := strings.Split(s, "\n")
	for i, v := range lines {
		if sensitiveLine.MatchString(v) {
			lines[i] = masked
		}
	}
	return strings.Join(lines, "\n")
}
func revision(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

var shareLock sync.Mutex

func (c Catalog) editable(id string) bool {
	p, ok := c.configs[id]
	return ok && len(p.Skills) == 0
}
func shareAction(path string, q request) (any, error) {
	shareLock.Lock()
	defer shareLock.Unlock()
	c, e := catalog()
	if e != nil {
		return nil, errors.New("無法讀取角色")
	}
	if path == "/template" {
		s, e := c.publicPrompt(q.ID)
		if e != nil {
			return nil, errors.New("無法讀取角色指令")
		}
		if len(s) > 65536 {
			return nil, errors.New("指令與技能合計超過 64 KiB，請先縮短。")
		}
		return map[string]string{"text": scrub(s), "revision": revision(s)}, nil
	}
	s := strings.TrimSpace(q.Text)
	if s == "" || len(s) > 65536 || strings.ContainsAny(s, "\x00\x1b") || scrub(s) != s || strings.Contains(s, masked) {
		return nil, errors.New("請移除敏感內容或遮罩，確認指令非空且不超過 64 KiB。")
	}
	if path == "/check-template" {
		return s, nil
	}
	if q.ID == "" {
		id := "shared-" + revision(s)[:16]
		for n := 2; c.roles[id] != ""; n++ {
			id = fmt.Sprintf("shared-%s-%d", revision(s)[:16], n)
		}
		if e = c.save(id, "", s, Profile{}, false); e != nil {
			return nil, errors.New("無法建立副本")
		}
		return id, nil
	}
	if !c.editable(q.ID) {
		return nil, errors.New("請選擇可更新的自訂 Bot")
	}
	old, e := c.publicPrompt(q.ID)
	if e != nil || revision(old) != q.Revision {
		return nil, errors.New("角色已變更，請重新預覽")
	}
	dir := filepath.Join(c.root, "bots", q.ID)
	if e = replacePrompt(dir, old, s); e != nil {
		return nil, errors.New("無法備份或更新，請確認寫入權限")
	}
	return q.ID, nil
}
func replacePrompt(dir, old, s string) error {
	f, e := os.CreateTemp(dir, ".previous-*.bak")
	if e != nil {
		return e
	}
	if _, e = f.WriteString(old); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	tmp, e := os.CreateTemp(dir, ".new-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	if _, e = tmp.WriteString(s); e != nil {
		tmp.Close()
		return e
	}
	if e = tmp.Close(); e != nil {
		return e
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, "SOUL.md"))
}
