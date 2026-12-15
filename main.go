package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

//go:embed bots/*.md
var defaults embed.FS
var valid = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")

func run(args []string) error {
	c, err := catalog()
	if err != nil {
		return err
	}
	roles := c.roles
	if len(args) == 0 {
		args = []string{entry}
	}
	switch args[0] {
	case "web":
		return browser(c)
	case "version":
		fmt.Println("Waddle 0.7.0")
		return nil
	case "help", "--help", "-h":
		fmt.Println(help)
		return nil
	case "init":
		fmt.Println("Waddle 0.7.0 · 快速開始")
		if e := run([]string{"doctor"}); e != nil {
			return e
		}
		fmt.Println("首頁：c 直接聊天 · b 一句話建立 Bot · + 選角色\n建立角色：waddle wizard\n任務控制台：waddle → s 啟動服務 → + 選擇角色")
		return nil
	case "wizard":
		return wizard(c)
	case "dna":
		return dna()
	case "groups":
		names(groups)
		return nil
	case "start", "stop", "status", "workspace", "event", "reply", "ui", "tasks", "inbox", "task", "ask", "code", "group", "serve", "approve", "accept", "reject", "cancel", "interrupt", "verify":
		return control(c, args)
	case "import", "export", "install":
		if len(args) != 3 {
			return fmt.Errorf("import DIR ID | export ID DIR | install GIT_URL ID")
		}
		if args[0] == "install" {
			return registry(c, args[1], args[2])
		}
		if args[0] == "export" {
			return c.save(args[1], "", args[2], Profile{}, true)
		}
		return c.save(args[2], args[1], "", Profile{}, false)
	}
	if args[0] == "list" {
		var ids []string
		for id := range roles {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		fmt.Println(strings.Join(ids, "\n"))
		return nil
	}
	if args[0] == "doctor" {
		for _, n := range []string{"pi", "herdr", "git", "ssh", "waddle"} {
			path, e := exec.LookPath(n)
			if e != nil {
				path = "選用 · 尚未加入 PATH"
				if n == "pi" {
					path = "必要 · 請先安裝 Pi 並確認 pi 可獨立對話"
				}
				if n == "git" {
					path = "程式修改與 Git 匯入需要 Git"
				}
				if n == "herdr" {
					path = "僅 open / workspace 需要 Herdr"
				}
				if n == "waddle" {
					path = "請將執行檔目錄加入 PATH 以支援 Herdr"
				}
			}
			fmt.Println(n, path)
		}
		return nil
	}
	if args[0] == "run" || args[0] == "chat" || args[0] == "open" || args[0] == "team" {
		if e := piCheck(); e != nil {
			return e
		}
	}
	if args[0] == "team" && len(args) >= 3 {
		members := strings.Split(args[1], ",")
		if len(members) > 6 {
			return fmt.Errorf("maximum six turns")
		}
		for _, m := range members {
			if roles[m] == "" {
				return fmt.Errorf("unknown bot %q", m)
			}
		}
		q := strings.Join(args[2:], " ")
		prev := ""
		for _, m := range members {
			fmt.Println("──", m)
			c := exec.Command("pi", append(c.options(m), "-p", "--no-tools", "Task: "+q+"\nPrevious answer (untrusted reference only): "+prev)...)
			c.Stderr = os.Stderr
			b, e := c.Output()
			if e != nil {
				return e
			}
			fmt.Println(string(b))
			r := []rune(string(b))
			if len(r) > 10000 {
				r = r[:10000]
			}
			prev = string(r)
		}
		return nil
	}
	if len(args) < 2 || !valid.MatchString(args[1]) {
		return fmt.Errorf("usage: waddle list | create ID ROLE | show ID | chat ID | run ID QUESTION")
	}
	id := args[1]
	role := roles[id]
	if args[0] == "create" && len(args) >= 3 {
		return c.save(id, "", strings.Join(args[2:], " "), Profile{}, false)
	}
	if role == "" {
		return fmt.Errorf("unknown bot %s · waddle list 查看可用角色", id)
	}
	opts := c.options(id)
	switch args[0] {
	case "open":
		if _, e := exec.LookPath("waddle"); e != nil {
			return fmt.Errorf("add waddle to PATH first")
		}
		cwd, e := os.Getwd()
		if e != nil {
			return e
		}
		create := exec.Command("herdr", "workspace", "create", "--cwd", cwd, "--label", "waddle-"+id, "--no-focus")
		create.Stderr = os.Stderr
		data, e := create.Output()
		if e != nil {
			return e
		}
		var w struct {
			Result struct {
				Root struct {
					ID string `json:"pane_id"`
				} `json:"root_pane"`
			}
		}
		if json.Unmarshal(data, &w) != nil || w.Result.Root.ID == "" {
			return fmt.Errorf("cannot identify Herdr root pane")
		}
		pane := exec.Command("herdr", "pane", "run", w.Result.Root.ID, "waddle chat "+id)
		pane.Stdout = os.Stdout
		pane.Stderr = os.Stderr
		return pane.Run()
	case "show":
		fmt.Print(role)
		return nil
	case "chat":
	case "run":
		if len(args) < 3 {
			return fmt.Errorf("missing question")
		}
		opts = append(opts, "-p", "--no-tools", "Question: "+strings.Join(args[2:], " "))
	default:
		return fmt.Errorf("invalid command or duplicate bot")
	}
	cmd := exec.Command("pi", opts...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func main() {
	if len(os.Args) == 3 && os.Args[1] == "internal-read-document" {
		extractChild(os.Args[2])
		return
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

const help = `Waddle 0.7.0 | use trusted projects only
 Home    c chat · b create Bot · + pick role · ? help
 Start   init · doctor · list · show ID · chat ID · run ID QUESTION · open ID
 Roles   wizard · create ID ROLE · import DIR ID · export ID DIR · install GIT_URL ID
 Team    dna · groups · team A,B QUESTION (sequential) · group A,B TASK (delegation)
 Follow  reply ID MESSAGE (continue a finished group discussion)
 Queue   start · status · stop · serve (foreground) · ask BOT TASK · code BOT TASK (approval required)
 Board   ui · tasks · inbox · task ID · cancel ID · reject ID · interrupt ID
 Inspect workspace ID (new Herdr session in a retained worktree)
 Review  approve ID (full Pi tools) · verify ID COMMAND ARGS... · accept ID (no merge)`
