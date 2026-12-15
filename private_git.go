package main

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var invalidRepo = errors.New("請貼上 HTTPS 或 SSH Clone 網址，不含密碼、Token 或查詢參數。分支可留空。")
var sshShort = regexp.MustCompile(`^git@([a-zA-Z0-9._-]+):(.+)$`)
var branchName = regexp.MustCompile(`^[\pL\pN_][\pL\pN_./-]{0,200}$`)
var hostName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

func privateRemote(src string) (string, string, error) {
	raw, branch, _ := strings.Cut(strings.TrimPrefix(src, "git+"), "#")
	if branch == "" {
		branch = "HEAD"
	}
	if !branchName.MatchString(branch) || strings.Contains(branch, "..") || strings.ContainsAny(raw, "\r\n\t\\?#") {
		return "", "", invalidRepo
	}
	if m := sshShort.FindStringSubmatch(raw); m != nil {
		raw = "ssh://git@" + m[1] + "/" + m[2]
	}
	u, e := url.Parse(raw)
	if e != nil || !hostName.MatchString(u.Hostname()) || strings.ContainsAny(u.Path, "\x00\r\n\\") || strings.Count(strings.Trim(u.Path, "/"), "/") < 1 {
		return "", "", invalidRepo
	}
	switch u.Scheme {
	case "https":
		if u.User != nil {
			// Azure's Clone button can prefix the organization as a redundant username.
			org := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")[0]
			if _, pwd := u.User.Password(); pwd || u.Hostname() != "dev.azure.com" || u.User.Username() != org {
				return "", "", invalidRepo
			}
			u.User = nil
		}
	case "ssh":
		if u.User == nil || u.User.String() != "git" {
			return "", "", invalidRepo
		}
	default:
		return "", "", invalidRepo
	}
	if branch != "HEAD" {
		branch = "refs/heads/" + branch
	}
	return u.String(), branch, nil
}

// Use an isolated bare repository. Never check out files or run repository scripts.
func privateMarket(ctx context.Context, src string) ([]listing, error) {
	remote, ref, e := privateRemote(src)
	if e != nil {
		return nil, e
	}
	git, e := exec.LookPath("git")
	if e != nil {
		return nil, errors.New("請安裝 Git 並重新開啟 Waddle，或改用本機目錄檔。")
	}
	tmp, e := os.MkdirTemp("", "waddle-market-")
	if e != nil {
		return nil, errors.New("無法建立暫存目錄")
	}
	defer os.RemoveAll(tmp)
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	run := func(out *bytes.Buffer, args ...string) error {
		cmd := exec.CommandContext(ctx, git, append([]string{"-c", "core.hooksPath=" + tmp + "/disabled-hooks", "-c", "http.followRedirects=false", "-c", "credential.interactive=false"}, args...)...)
		hide(cmd)
		cmd.Dir = tmp
		for _, v := range os.Environ() {
			k, _, _ := strings.Cut(v, "=")
			switch strings.ToUpper(k) {
			case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_TEMPLATE_DIR", "GIT_ASKPASS", "SSH_ASKPASS":
				continue
			}
			cmd.Env = append(cmd.Env, v)
		}
		cmd.Env = append(cmd.Env, "GIT_ALLOW_PROTOCOL=https:ssh", "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never", "GIT_SSH_COMMAND=ssh -o BatchMode=yes -o StrictHostKeyChecking=yes")
		cmd.WaitDelay = time.Second
		if out != nil {
			cmd.Stdout = out
		}
		return cmd.Run()
	}
	if run(nil, "init", "--bare", "--template=") != nil || run(nil, "fetch", "--no-tags", "--depth=1", "--no-recurse-submodules", "--", remote, ref) != nil {
		return nil, errors.New("無法同步私有庫。請確認 VPN、Clone 網址、分支及 Git 登入。SSH 需先信任主機並載入金鑰。")
	}
	var buf bytes.Buffer
	const file = "FETCH_HEAD:team-bots.json"
	if run(&buf, "cat-file", "-s", file) != nil {
		return nil, errors.New("所選分支的根目錄缺少 team-bots.json")
	}
	size, e := strconv.Atoi(strings.TrimSpace(buf.String()))
	if e != nil || size > 2<<20 {
		return nil, badMarket
	}
	buf.Reset()
	if run(&buf, "cat-file", "blob", file) != nil {
		return nil, badMarket
	}
	return parseMarket(buf.Bytes())
}
