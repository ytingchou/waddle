package main

import (
	"bufio"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type Profile struct {
	Model, Thinking string
	Skills          []string
}
type Catalog struct {
	root    string
	roles   map[string]string
	configs map[string]Profile
}

func readText(path string) (string, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return "", e
	}
	if !st.Mode().IsRegular() || st.Size() > 65536 {
		return "", fmt.Errorf("invalid file %s", path)
	}
	b, e := os.ReadFile(path)
	return string(b), e
}
func profile(dir string) (Profile, string, error) {
	var p Profile
	st, e := os.Lstat(dir)
	if e != nil || !st.IsDir() {
		return p, "", fmt.Errorf("invalid bot folder %s", dir)
	}
	raw, e := readText(filepath.Join(dir, "bot.yaml"))
	if e != nil {
		return p, "", e
	}
	d := yaml.NewDecoder(strings.NewReader(raw))
	d.KnownFields(true)
	if e = d.Decode(&p); e != nil {
		return p, "", e
	}
	if !map[string]bool{"": true, "off": true, "minimal": true, "low": true, "medium": true, "high": true, "xhigh": true}[p.Thinking] || strings.HasPrefix(p.Model, "-") {
		return p, "", fmt.Errorf("invalid model or thinking")
	}
	soul, e := readText(filepath.Join(dir, "SOUL.md"))
	if e != nil || strings.TrimSpace(soul) == "" {
		return p, "", fmt.Errorf("missing SOUL.md in %s", dir)
	}
	for _, s := range p.Skills {
		if !valid.MatchString(s) || s == "memory" {
			return p, "", fmt.Errorf("invalid skill")
		}
		v, e := readText(filepath.Join(dir, s+".md"))
		if e != nil {
			return p, "", e
		}
		soul += "\nSkill " + s + "\n" + v
	}
	return p, soul, nil
}
func catalog() (Catalog, error) {
	home, e := os.UserHomeDir()
	c := Catalog{filepath.Join(home, ".waddle"), map[string]string{}, map[string]Profile{}}
	if e != nil {
		return c, e
	}
	dir := filepath.Join(c.root, "bots")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return c, e
	}
	files, _ := defaults.ReadDir("bots")
	for _, f := range files {
		b, _ := defaults.ReadFile("bots/" + f.Name())
		c.roles[strings.TrimSuffix(f.Name(), ".md")] = string(b)
	}
	files, e = os.ReadDir(dir)
	if e != nil {
		return c, e
	}
	for _, f := range files {
		id := strings.TrimSuffix(f.Name(), ".md")
		if !valid.MatchString(id) || c.roles[id] != "" {
			continue
		}
		path := filepath.Join(dir, f.Name())
		if f.IsDir() && id == f.Name() {
			p, s, e := profile(path)
			if e != nil {
				fmt.Fprintln(os.Stderr, id, e)
				continue
			}
			c.roles[id] = s
			c.configs[id] = p
			if v, e := readText(filepath.Join(path, "MEMORY.md")); e == nil && v != "" {
				c.roles[id] += "\nPrivate memory:\n" + v
			}
		} else if id != f.Name() {
			if s, e := readText(path); e == nil {
				c.roles[id] = s
			}
		}
	}
	return c, nil
}
func (c Catalog) options(id string) []string {
	p := c.configs[id]
	a := []string{"--append-system-prompt", "Waddle role " + id + "\n" + c.roles[id]}
	if p.Model != "" && p.Model != "inherit" {
		a = append(a, "--model", p.Model)
	}
	if p.Thinking != "" {
		a = append(a, "--thinking", p.Thinking)
	}
	return a
}
func (c Catalog) save(id, src, soul string, p Profile, export bool) error {
	if !valid.MatchString(id) || (!export && c.roles[id] != "") {
		return fmt.Errorf("invalid or duplicate ID")
	}
	dst := filepath.Join(c.root, "bots", id)
	if export {
		dst = soul
		soul = c.roles[id]
		if soul == "" {
			return fmt.Errorf("unknown bot")
		}
		p = c.configs[id]
		src = filepath.Join(c.root, "bots", id)
		if _, ok := c.configs[id]; ok {
			v, e := readText(filepath.Join(src, "SOUL.md"))
			if e != nil {
				return e
			}
			soul = v
		}
	}
	files := map[string]string{}
	if src != "" && !export {
		var e error
		p, _, e = profile(src)
		if e != nil {
			return e
		}
		soul, e = readText(filepath.Join(src, "SOUL.md"))
		if e != nil {
			return e
		}
	}
	if strings.TrimSpace(soul) == "" || len(soul) > 65536 {
		return fmt.Errorf("invalid instructions")
	}
	for _, s := range p.Skills {
		v, e := readText(filepath.Join(src, s+".md"))
		if e != nil {
			return e
		}
		files[s+".md"] = v
	}
	raw, e := yaml.Marshal(p)
	if e != nil {
		return e
	}
	files["bot.yaml"] = string(raw)
	files["SOUL.md"] = soul
	if !export {
		files["MEMORY.md"] = ""
	}
	if !map[string]bool{"": true, "off": true, "minimal": true, "low": true, "medium": true, "high": true, "xhigh": true}[p.Thinking] || strings.HasPrefix(p.Model, "-") {
		return fmt.Errorf("invalid model or thinking")
	}
	if e = os.Mkdir(dst, 0700); e != nil {
		return e
	}
	for name, v := range files {
		if e = os.WriteFile(filepath.Join(dst, name), []byte(v), 0600); e != nil {
			return e
		}
	}
	_, _, e = profile(dst)
	return e
}
func wizard(c Catalog) error {
	r := bufio.NewReader(os.Stdin)
	ask := func(q string) string { fmt.Print(q + " > "); s, _ := r.ReadString('\n'); return strings.TrimSpace(s) }
	fmt.Println("建立個人 Bot · 設定保存在 ~/.waddle/bots/ · 選填欄位按 Enter 略過")
	id := ask("Bot ID（小寫英文開頭，可用數字與連字號，例如 api-coach）")
	if !valid.MatchString(id) || c.roles[id] != "" {
		return fmt.Errorf("ID 格式不符或已存在。請用 waddle list 查看角色後重新選擇")
	}
	role := ask("角色與任務（例如：協助審查 FastAPI 錯誤處理）")
	p := Profile{Model: ask("Pi 模型 ID（選填）"), Thinking: ask("思考強度（選填，例如 medium）")}
	if e := c.save(id, "", role, p, false); e != nil {
		return e
	}
	fmt.Println("已建立角色，下一步：waddle chat", id)
	return nil
}
func dna() error {
	files, e := exec.Command("git", "ls-files").Output()
	if e != nil {
		return e
	}
	var found []string
	for _, path := range strings.Split(string(files), "\n") {
		base := filepath.Base(path)
		switch base {
		case "go.mod", "package.json", "pom.xml", "pyproject.toml", "requirements.txt", "build.gradle", "Dockerfile", "AGENTS.md", "Makefile":
			found = append(found, path)
		}
	}
	sort.Strings(found)
	fmt.Printf("Tracked project manifests (%d)\n%s\n", len(found), strings.Join(found, "\n"))
	return nil
}
func registry(c Catalog, url, id string) error {
	if !valid.MatchString(id) || strings.HasPrefix(url, "-") || strings.Contains(url, "::") {
		return fmt.Errorf("invalid registry or ID")
	}
	tmp, e := os.MkdirTemp("", "waddle")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	git := exec.Command("git", "-c", "protocol.ext.allow=never", "clone", "--depth=1", "--", url, tmp)
	git.Stderr = os.Stderr
	if e = git.Run(); e != nil {
		return e
	}
	dir := filepath.Join(tmp, "bots")
	if s, e := os.Lstat(dir); e != nil || !s.IsDir() {
		return fmt.Errorf("expected bots directory")
	}
	rev, e := exec.Command("git", "-C", tmp, "rev-parse", "HEAD").Output()
	if e != nil {
		return e
	}
	fmt.Println("Source", string(rev))
	if v, e := readText(filepath.Join(dir, id+".md")); e == nil {
		return c.save(id, "", v, Profile{}, false)
	}
	return c.save(id, filepath.Join(dir, id), "", Profile{}, false)
}
