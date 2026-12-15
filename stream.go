package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

func channel(w http.ResponseWriter) (func(string), func(error)) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	write := func(v any) { json.NewEncoder(w).Encode(v); http.NewResponseController(w).Flush() }
	sent := false
	return func(s string) {
		if s != "" {
			sent = true
			write(map[string]string{"text": s})
		}
	}, func(e error) {
		if e != nil {
			write(map[string]string{"error": e.Error()})
		} else if !sent {
			write(map[string]string{"error": "模型未回傳文字。"})
		} else {
			write(map[string]bool{"done": true})
		}
	}
}
func deltas(r io.Reader, emit func(string)) error {
	scanner := bufio.NewScanner(io.LimitReader(r, 16<<20))
	scanner.Buffer(nil, 2<<20)
	fail := errors.New("模型串流中斷或回應格式錯誤。")
	finished := false
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(line[5:])
		if data == "[DONE]" {
			return nil
		}
		var v struct {
			Choices []struct {
				Delta  message
				Finish string `json:"finish_reason"`
			}
			Error any
		}
		if json.Unmarshal([]byte(data), &v) != nil || v.Error != nil {
			return fail
		}
		if len(v.Choices) > 0 {
			emit(v.Choices[0].Delta.Content)
			finished = finished || v.Choices[0].Finish != ""
		}
	}
	if finished && scanner.Err() == nil {
		return nil
	}
	return fail
}
