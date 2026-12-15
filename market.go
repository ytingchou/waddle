package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed team-bots.json
var samples []byte

type release struct{ Version, Prompt string }
type listing struct {
	ID, Name, Author, Description, Example string
	Versions                               []release
}
type offer struct {
	listing
	Local, Current, Revision, Installed string
}

var badMarket = errors.New("市集格式錯誤、版本重複或包含敏感內容，請聯絡維護者。")

func parseMarket(raw []byte) ([]listing, error) {
	var items []listing
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if len(raw) > 2<<20 || d.Decode(&items) != nil || d.Decode(new(any)) != io.EOF || len(items) == 0 || len(items) > 200 {
		return nil, badMarket
	}
	ids := map[string]bool{}
	for _, b := range items {
		if !valid.MatchString(b.ID) || ids[b.ID] || len(b.Versions) == 0 || strings.TrimSpace(b.Name) == "" || b.Author == "" {
			return nil, badMarket
		}
		ids[b.ID] = true
		versions := map[string]bool{}
		for _, r := range b.Versions {
			if r.Version == "" || versions[r.Version] || len(r.Prompt) > 65536 || strings.TrimSpace(r.Prompt) == "" || strings.TrimSpace(r.Prompt) != r.Prompt {
				return nil, badMarket
			}
			versions[r.Version] = true
			for _, s := range []string{b.Name, b.Author, b.Description, b.Example, r.Version, r.Prompt} {
				if scrub(s) != s || strings.Contains(s, masked) || strings.ContainsAny(s, "\x00\x1b") {
					return nil, badMarket
				}
			}
		}
	}
	return items, nil
}
func readMarket(ctx context.Context, src string) ([]listing, error) {
	if strings.HasPrefix(src, "git+") {
		return privateMarket(ctx, src)
	}
	if src == "" {
		return parseMarket(samples)
	}
	var reader io.ReadCloser
	if filepath.IsAbs(src) && filepath.Base(src) == "team-bots.json" {
		f, e := os.Open(src)
		if e != nil {
			return nil, errors.New("無法開啟本機 team-bots.json")
		}
		defer f.Close()
		st, e := f.Stat()
		if e != nil || !st.Mode().IsRegular() {
			return nil, badMarket
		}
		reader = f
	} else {
		u, e := url.Parse(src)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !strings.HasSuffix(u.Path, "/team-bots.json") {
			return nil, errors.New("請填入 team-bots.json 的 HTTPS 原始檔網址或完整本機路徑，不含登入資訊。")
		}
		ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		req, e := http.NewRequestWithContext(ctx, "GET", src, nil)
		if e != nil {
			return nil, badMarket
		}
		res, e := upstream.Do(req)
		if e != nil {
			return nil, errors.New("無法讀取市集，請檢查網路或改用本機 Git 副本。")
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return nil, errors.New("請使用可直接讀取的原始檔網址，私有庫請用本機 Git 副本。")
		}
		reader = res.Body
	}
	raw, e := io.ReadAll(io.LimitReader(reader, (2<<20)+1))
	if e != nil {
		return nil, badMarket
	}
	return parseMarket(raw)
}
func marketSource(c Catalog) string {
	if s, e := readText(filepath.Join(c.root, "market-source")); e == nil {
		return s
	}
	return os.Getenv("WADDLE_MARKET")
}
func market(ctx context.Context, c Catalog, q request, apply bool) (any, error) {
	src := strings.TrimSpace(q.Source)
	if strings.HasPrefix(src, "git+") {
		remote, ref, err := privateRemote(src)
		if err != nil {
			return nil, err
		}
		src = "git+" + remote + "#" + strings.TrimPrefix(ref, "refs/heads/")
	}
	items, e := readMarket(ctx, src)
	if e != nil {
		return nil, e
	}
	shareLock.Lock()
	defer shareLock.Unlock()
	c, e = catalog()
	if e != nil {
		return nil, badMarket
	}
	if !apply && q.Remember {
		if os.WriteFile(filepath.Join(c.root, "market-source"), []byte(src), 0600) != nil {
			return nil, errors.New("無法保存市集來源")
		}
	}
	offers := []offer{}
	for _, b := range items {
		id := "team-" + revision(src + "\n" + b.ID)[:18]
		o := offer{listing: b, Local: id}
		if c.roles[id] != "" {
			if !c.editable(id) {
				return nil, errors.New("本機角色與市集 ID 衝突")
			}
			s, e := c.publicPrompt(id)
			if e != nil {
				return nil, badMarket
			}
			o.Current = scrub(s)
			o.Revision = revision(s)
			o.Installed = "本機修改"
			for _, v := range b.Versions {
				if v.Prompt == s {
					o.Installed = v.Version
					break
				}
			}
		}
		if apply && q.ID == id {
			if q.Revision != o.Revision {
				return nil, errors.New("本機版本已變更，請重新整理")
			}
			for _, v := range b.Versions {
				if v.Version != q.Version || v.Prompt != q.Text {
					continue
				}
				if o.Revision == "" {
					e = c.save(id, "", v.Prompt, Profile{}, false)
				} else {
					old, err := c.publicPrompt(id)
					if err != nil || revision(old) != q.Revision {
						return nil, badMarket
					}
					e = replacePrompt(filepath.Join(c.root, "bots", id), old, v.Prompt)
				}
				if e != nil {
					return nil, errors.New("寫入失敗，請確認角色資料夾權限")
				}
				return id, nil
			}
		}
		offers = append(offers, o)
	}
	if apply {
		return nil, errors.New("市集內容已變更，請重新預覽")
	}
	return offers, nil
}
