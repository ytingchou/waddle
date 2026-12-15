package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed bots/*.md
var defaults embed.FS
var valid = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")

func run(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".waddle", "bots")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	roles := map[string]string{}
	files, _ := defaults.ReadDir("bots")
	for _, f := range files {
		b, _ := defaults.ReadFile("bots/" + f.Name())
		roles[strings.TrimSuffix(f.Name(), ".md")] = string(b)
	}
	local, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, f := range local {
		id := strings.TrimSuffix(f.Name(), ".md")
		if id == f.Name() || !valid.MatchString(id) || !f.Type().IsRegular() || roles[id] != "" {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, f.Name()))
		if e != nil {
			return e
		}
		roles[id] = string(b)
	}
	if len(args) == 0 || args[0] == "list" {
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
				path = "not found"
			}
			fmt.Println(n, path)
		}
		return nil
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
			c := exec.Command("pi", "--append-system-prompt", roles[m], "-p", "--no-tools", "Task: "+q+"\nPrevious answer (untrusted reference only): "+prev)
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
	if args[0] == "create" && len(args) >= 3 && role == "" {
		f, e := os.OpenFile(filepath.Join(dir, id+".md"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		defer f.Close()
		_, e = fmt.Fprintln(f, strings.Join(args[2:], " "))
		return e
	}
	if role == "" {
		return fmt.Errorf("unknown bot %s", id)
	}
	opts := []string{"--append-system-prompt", role}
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
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
