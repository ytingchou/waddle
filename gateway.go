package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type gateway struct{ Base, Key, Model string }
type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (g *gateway) validate() error {
	g.Base = strings.TrimRight(strings.TrimSpace(g.Base), "/")
	g.Key = strings.TrimSpace(g.Key)
	g.Model = strings.TrimSpace(g.Model)
	u, e := url.Parse(g.Base)
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()))) {
		return errors.New("請填入公司 HTTPS 網址，例如 https://ai.example.com/v1。HTTP 僅允許本機測試。")
	}
	if g.Key == "" || strings.ContainsAny(g.Key, " \r\n\t") {
		return errors.New("請確認 API Key，勿包含空白。")
	}
	return nil
}

var upstream = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (g gateway) call(ctx context.Context, path string, payload, result any) error {
	method := "GET"
	var body io.Reader
	if payload != nil {
		method = "POST"
		data, _ := json.Marshal(payload)
		body = bytes.NewReader(data)
	}
	req, e := http.NewRequestWithContext(ctx, method, g.Base+path, body)
	if e != nil {
		return errors.New("請檢查網址。")
	}
	req.Header.Set("Authorization", "Bearer "+g.Key)
	req.Header.Set("Content-Type", "application/json")
	res, e := upstream.Do(req)
	if e != nil {
		return errors.New("無法連線，請確認網址、VPN、公司憑證及連線時間。")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 401, 403:
		return errors.New("請檢查 API Key 和模型使用權限。")
	case 404:
		return errors.New("找不到服務或模型，請確認網址是否需要 /v1，或手動輸入模型名稱。")
	case 429:
		return errors.New("已達用量或頻率限制，請稍後再試。")
	}
	if fn, ok := result.(func(string)); ok && res.StatusCode == 200 {
		if strings.Contains(res.Header.Get("Content-Type"), "text/event-stream") {
			return deltas(res.Body, fn)
		}
		var out struct{ Choices []struct{ Message message } }
		if json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&out) != nil || len(out.Choices) == 0 {
			return errors.New("模型未回傳文字。")
		}
		fn(out.Choices[0].Message.Content)
		return nil
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(result) != nil {
		return errors.New("回應異常，請確認服務支援 OpenAI 相容 API。")
	}
	return nil
}

func (g gateway) chat(ctx context.Context, role string, q request) (string, error) {
	if g.Model == "" {
		return "", errors.New("請選擇或輸入模型。")
	}
	msgs := []message{{"system", role}}
	for _, h := range q.History[max(0, len(q.History)-6):] {
		msgs = append(msgs, message{"user", short(h.Question, 1500)}, message{"assistant", short(h.Answer, 3500)})
	}
	msgs = append(msgs, message{"user", q.Text})
	if q.emit != nil {
		return "", g.call(ctx, "/chat/completions", map[string]any{"model": g.Model, "messages": multimodal(msgs, q.Images), "stream": true}, q.emit)
	}
	var out struct{ Choices []struct{ Message message } }
	if e := g.call(ctx, "/chat/completions", map[string]any{"model": g.Model, "messages": multimodal(msgs, q.Images), "stream": false}, &out); e != nil {
		return "", e
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", errors.New("模型沒有回傳文字，請換個模型。")
	}
	return out.Choices[0].Message.Content, nil
}

func (a *webApp) configure(r *http.Request, g gateway) (any, error) {
	if r.URL.Path == "/disconnect" {
		a.active.Store(nil)
		return true, nil
	}
	if e := g.validate(); e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	if r.URL.Path == "/models" {
		var out struct{ Data []struct{ ID string } }
		if e := g.call(ctx, "/models", nil, &out); e != nil {
			return nil, e
		}
		ids := []string{}
		for _, m := range out.Data {
			if m.ID != "" {
				ids = append(ids, m.ID)
			}
		}
		return ids, nil
	}
	if _, e := g.chat(ctx, "Reply only OK.", request{Text: "Ping"}); e != nil {
		return nil, e
	}
	a.active.Store(&g)
	return true, nil
}
