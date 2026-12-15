package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

type imagePart struct {
	Type string
	Data []byte
}

var badFile = errors.New("附件無法讀取，請檢查格式、大小與檔案內容。")

func validateImages(files []imagePart) error {
	if len(files) > 6 {
		return badFile
	}
	total := 0
	for _, f := range files {
		total += len(f.Data)
		cfg, kind, e := image.DecodeConfig(bytes.NewReader(f.Data))
		if e != nil || f.Type != "image/"+kind || cfg.Width > 2560 || cfg.Height > 2560 || total > 12<<20 {
			return badFile
		}
	}
	return nil
}
func imageArgs(files []imagePart) ([]string, func(), error) {
	if len(files) == 0 {
		return nil, func() {}, nil
	}
	dir, e := os.MkdirTemp("", "waddle-pics-")
	if e != nil {
		return nil, nil, e
	}
	cleanup := func() { os.RemoveAll(dir) }
	var args []string
	for i, f := range files {
		ext := ".png"
		if f.Type == "image/jpeg" {
			ext = ".jpg"
		}
		path := filepath.Join(dir, strconv.Itoa(i+1)+ext)
		if e = os.WriteFile(path, f.Data, 0600); e != nil {
			cleanup()
			return nil, nil, e
		}
		args = append(args, "@"+path)
	}
	return args, cleanup, nil
}
func multimodal(msgs []message, files []imagePart) any {
	if len(files) == 0 {
		return msgs
	}
	var out []any
	for _, m := range msgs[:len(msgs)-1] {
		out = append(out, m)
	}
	parts := []any{map[string]string{"type": "text", "text": msgs[len(msgs)-1].Content}}
	for _, f := range files {
		parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]string{"url": "data:" + f.Type + ";base64," + base64.StdEncoding.EncodeToString(f.Data)}})
	}
	return append(out, map[string]any{"role": "user", "content": parts})
}

var sheetName = regexp.MustCompile(`^xl/worksheets/sheet[0-9]+\.xml$`)
var slideName = regexp.MustCompile(`^ppt/slides/slide[0-9]+\.xml$`)

func document(data []byte, ext string) (string, error) {
	if ext == "pdf" {
		r, e := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
		if e != nil || r.NumPage() > 150 {
			return "", badFile
		}
		var buf strings.Builder
		for i := 1; i <= r.NumPage(); i++ {
			page, e := r.Page(i).GetPlainText(nil)
			if e != nil {
				return "", e
			}
			buf.WriteString(page + "\n")
			if buf.Len() > 180000 {
				return "", badFile
			}
		}
		return buf.String(), nil
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil || len(z.File) > 3000 {
		return "", badFile
	}
	var result strings.Builder
	var shared []string
	left := int64(24 << 20)
	parse := func(f *zip.File, table bool) error {
		if f.UncompressedSize64 > uint64(left) {
			return badFile
		}
		left -= int64(f.UncompressedSize64)
		rc, e := f.Open()
		if e != nil {
			return e
		}
		defer rc.Close()
		dec := xml.NewDecoder(io.LimitReader(rc, int64(f.UncompressedSize64)+1))
		var cell, kind string
		var rich strings.Builder
		for {
			tok, e := dec.Token()
			if e == io.EOF {
				return nil
			}
			if e != nil {
				return e
			}
			switch v := tok.(type) {
			case xml.StartElement:
				switch v.Name.Local {
				case "si":
					rich.Reset()
				case "c":
					kind = ""
					cell = ""
					for _, a := range v.Attr {
						if a.Name.Local == "t" {
							kind = a.Value
						}
						if a.Name.Local == "r" {
							cell = a.Value
						}
					}
				case "t", "v":
					var s string
					if dec.DecodeElement(&s, &v) != nil {
						return badFile
					}
					if table {
						rich.WriteString(s)
						continue
					}
					if ext == "xlsx" {
						if kind == "s" {
							n, e := strconv.Atoi(s)
							if e != nil || n < 0 || n >= len(shared) {
								return badFile
							}
							s = shared[n]
						}
						result.WriteString(cell + "=" + s + "\t")
					} else if v.Name.Local == "t" {
						result.WriteString(s)
					}
				case "br":
					result.WriteString("\n")
				case "tab":
					result.WriteString("\t")
				}
			case xml.EndElement:
				switch v.Name.Local {
				case "si":
					if len(shared) > 100000 {
						return badFile
					}
					shared = append(shared, rich.String())
				case "p", "row":
					result.WriteString("\n")
				}
			}
			if result.Len() > 180000 {
				return badFile
			}
		}
	}
	if ext == "xlsx" {
		for _, f := range z.File {
			if f.Name == "xl/sharedStrings.xml" {
				if e = parse(f, true); e != nil {
					return "", e
				}
			}
		}
	}
	for _, f := range z.File {
		if ext == "docx" && f.Name == "word/document.xml" || ext == "xlsx" && sheetName.MatchString(f.Name) || ext == "pptx" && slideName.MatchString(f.Name) {
			if ext != "docx" {
				result.WriteString("\n[" + f.Name + "]\n")
			}
			if e = parse(f, false); e != nil {
				return "", e
			}
		}
	}
	return result.String(), nil
}

// A short-lived process isolates parser crashes and timeouts from the chat server.
func extractChild(ext string) {
	data, e := io.ReadAll(io.LimitReader(os.Stdin, (10<<20)+1))
	if e != nil || len(data) > 10<<20 {
		os.Exit(1)
	}
	text, e := document(data, ext)
	if e != nil || strings.TrimSpace(text) == "" || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		os.Exit(1)
	}
	json.NewEncoder(os.Stdout).Encode(strings.TrimSpace(text))
}

var extracts = make(chan struct{}, 2)

func extract(w http.ResponseWriter, r *http.Request) {
	ext := r.URL.Query().Get("type")
	switch ext {
	case "pdf", "docx", "xlsx", "pptx":
	default:
		http.Error(w, badFile.Error(), 400)
		return
	}
	select {
	case extracts <- struct{}{}:
		defer func() { <-extracts }()
	default:
		http.Error(w, "請稍後再試。", 429)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	exe, e := os.Executable()
	if e != nil {
		http.Error(w, badFile.Error(), 500)
		return
	}
	cmd := exec.CommandContext(ctx, exe, "internal-read-document", ext)
	hide(cmd)
	cmd.Env = append(os.Environ(), "GOMEMLIMIT=160MiB", "GOTRACEBACK=none")
	cmd.Stdin = http.MaxBytesReader(w, r.Body, 10<<20)
	raw, e := cmd.Output()
	var s string
	if e != nil || json.Unmarshal(raw, &s) != nil {
		http.Error(w, "無法擷取文字。請使用未加密、較小的文件，掃描頁請改貼截圖。", 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, string(raw))
}
