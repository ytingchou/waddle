package main

import (
	"bufio"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed chat.html
var html string
var entry = "ui"

type chatTurn struct{ Question, Answer string }
type request struct {
	MCP             mcpRequest
	NoMCP           bool
	Images          []imagePart
	Period          string
	Stream          bool
	emit            func(string)
	Action          string
	Number          int64
	HelpBot         bool
	Source, Version string
	Remember        bool
	Revision        string
	gateway
	Route    string
	ID, Text string
	History  []chatTurn
}
type webApp struct {
	active      atomic.Pointer[gateway]
	host, token string
	seen        atomic.Int64
	busy        chan struct{}
}

func browser(c Catalog) error {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	defer ln.Close()
	var secret [32]byte
	if _, e = rand.Read(secret[:]); e != nil {
		return e
	}
	a := &webApp{host: ln.Addr().String(), token: hex.EncodeToString(secret[:]), busy: make(chan struct{}, 3)}
	a.seen.Store(time.Now().Unix())
	srv := &http.Server{Handler: a, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	url := "http://" + a.host + "/#" + a.token
	opener := exec.Command("xdg-open", url)
	if runtime.GOOS == "linux" && opener.Err != nil {
		opener = exec.Command("gio", "open", url)
	}
	if runtime.GOOS == "windows" {
		opener = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	}
	fmt.Println("Waddle · 私人連結，請勿分享", url)
	if e = opener.Start(); e == nil {
		go opener.Wait()
	}
	go func() {
		for {
			time.Sleep(time.Minute)
			if time.Now().Unix()-a.seen.Load() > 1800 && len(a.busy) == 0 {
				srv.Close()
				return
			}
		}
	}()
	e = srv.Serve(ln)
	if e == http.ErrServerClosed {
		return nil
	}
	return e
}
func (a *webApp) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data: blob:; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if r.Host != a.host {
		http.Error(w, "invalid host", 403)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+a.host || r.Header.Get("X-Waddle") != a.token || a.token == "" {
		http.Error(w, "請重新開啟 Waddle", 403)
		return
	}
	a.seen.Store(time.Now().Unix())
	if r.URL.Path == "/extract" {
		extract(w, r)
		return
	}
	var q request
	limit := int64(512 << 10)
	if r.URL.Path == "/ask" {
		limit = 18 << 20
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(&q) != nil {
		http.Error(w, "內容太長，請縮短或開新對話。", 400)
		return
	}
	c, e := catalog()
	if e != nil {
		http.Error(w, "無法讀取角色資料夾", 500)
		return
	}
	reply := func(v any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(v) }
	marker := filepath.Join(c.root, "quickstart-v1.done")
	switch r.URL.Path {
	case "/mcp":
		b, err := board(c)
		if err != nil {
			http.Error(w, "無法開啟設定", 500)
			return
		}
		defer b.Close()
		v, err := b.mcpAction(r.Context(), q.MCP)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reply(v)
		return
	case "/work":
		b, err := board(c)
		if err != nil {
			http.Error(w, "無法開啟工作資料庫", 500)
			return
		}
		defer b.Close()
		v, err := b.core(q)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reply(v)
		return
	case "/desk":
		v, err := desk(c, q)
		if err != nil {
			http.Error(w, "操作失敗，請確認資料大小或重新整理狀態。", 400)
			return
		}
		reply(v)
		return
	case "/skill":
		reply(agentSkill)
		return
	case "/models", "/connect", "/disconnect":
		v, err := a.configure(r, q.gateway)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reply(v)
		return
	case "/market", "/market-apply":
		v, err := market(r.Context(), c, q, r.URL.Path == "/market-apply")
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reply(v)
		return
	case "/template", "/check-template", "/install-template":
		v, err := shareAction(r.URL.Path, q)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reply(v)
		return
	case "/dismiss":
		if e := os.WriteFile(marker, []byte("1"), 0600); e != nil {
			http.Error(w, "無法儲存引導設定", 500)
			return
		}
		reply(true)
		return
	case "/list":
		editable := map[string]bool{}
		roles := map[string]string{}
		for id, s := range c.roles {
			editable[id] = c.editable(id)
			desc := hints[id]
			if desc == "" {
				desc = short(strings.Split(s, "\n")[0], 80)
			}
			roles[id] = desc
		}
		_, err := os.Stat(marker)
		base, model := "", ""
		if g := a.active.Load(); g != nil {
			base, model = g.Base, g.Model
		}
		hasPi := piCheck() == nil
		reply(map[string]any{"pi": hasPi, "roles": roles, "marketSource": marketSource(c), "editable": editable, "base": base, "model": model, "ready": model != "" || hasPi, "first": os.IsNotExist(err)})
		return
	case "/new":
		if len([]rune(q.Text)) > 500 {
			http.Error(w, "請用 500 字內描述角色", 400)
			return
		}
		id, e := c.quick(q.Text)
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		reply(id)
		return
	case "/ask":
	default:
		http.NotFound(w, r)
		return
	}
	if !valid.MatchString(q.ID) || c.roles[q.ID] == "" || strings.TrimSpace(q.Text) == "" {
		http.Error(w, "請選擇角色並輸入問題", 400)
		return
	}
	if validateImages(q.Images) != nil {
		http.Error(w, "圖片格式不符或總大小超過 12 MiB。", 400)
		return
	}
	if err := webRole(c, q); err != nil {
		http.Error(w, "讀取偏好失敗", 500)
		return
	}
	g := a.active.Load()
	route := ""
	if g != nil {
		route = g.Base + " " + g.Model
	}
	if q.Route != route {
		http.Error(w, "連線設定已變更，請重新整理頁面。", 409)
		return
	}
	if e = piCheck(); g == nil && e != nil {
		http.Error(w, e.Error(), 503)
		return
	}
	select {
	case a.busy <- struct{}{}:
		defer func() { <-a.busy }()
	default:
		http.Error(w, "目前有三筆對話進行中，請稍後重試。", 429)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	var finish func(error)
	if q.Stream {
		q.emit, finish = channel(w)
	}
	if g != nil {
		answer, err := g.chat(ctx, c.roles[q.ID], q)
		if q.Stream {
			q.emit(answer)
			finish(err)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		reply(answer)
		return
	}
	pics, cleanup, err := imageArgs(q.Images)
	if err != nil {
		if q.Stream {
			finish(badFile)
		} else {
			http.Error(w, badFile.Error(), 500)
		}
		return
	}
	defer cleanup()
	args := append(c.options(q.ID), "-p", "--no-tools", "--no-session")
	cmd := exec.CommandContext(ctx, "pi", append(args, pics...)...)
	hide(cmd)
	cmd.Dir = c.root
	cmd.WaitDelay = 2 * time.Second
	prompt := q.Text
	if len(q.History) > 0 {
		h := q.History[max(0, len(q.History)-6):]
		for i := range h {
			h[i].Question = short(h[i].Question, 1500)
			h[i].Answer = short(h[i].Answer, 3500)
		}
		raw, _ := json.Marshal(h)
		prompt = "Previous turns as context:\n" + string(raw) + "\nCurrent question:\n" + q.Text
	}
	cmd.Stdin = strings.NewReader(prompt)
	if q.Stream {
		pipe, err := cmd.StdoutPipe()
		failure := errors.New("Pi 沒有完成回覆，請檢查登入與額度。")
		if err != nil || cmd.Start() != nil {
			finish(failure)
			return
		}
		rd := bufio.NewReader(pipe)
		for {
			ch, _, err := rd.ReadRune()
			if err != nil {
				if err != io.EOF {
					cancel()
				}
				break
			}
			var chunk strings.Builder
			chunk.WriteRune(ch)
			for rd.Buffered() >= 4 {
				ch, _, err = rd.ReadRune()
				if err != nil {
					break
				}
				chunk.WriteRune(ch)
			}
			q.emit(chunk.String())
		}
		if cmd.Wait() != nil {
			finish(failure)
		} else {
			finish(nil)
		}
		return
	}
	out, e := cmd.Output()
	if e != nil || len(strings.TrimSpace(string(out))) == 0 {
		msg := "Pi 沒有完成回覆。請確認模型登入、連線及額度後重試。"
		if ctx.Err() != nil {
			msg = "等待逾時，請縮短問題再試。"
		}
		http.Error(w, msg, 502)
		return
	}
	reply(strings.TrimSpace(string(out)))
}
