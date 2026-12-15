package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// 让 SnowLuma 把「自己账号发出的消息」（手机/电脑 QQ 客户端发的）也推送给网关，
// 否则客户端发图片/文字到应用内会不同步（默认 reportSelfMessage=false）。
func ensureSnowSelfEcho(snowDir string) {
	files, _ := filepath.Glob(filepath.Join(snowDir, "config", "onebot_*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var m map[string]any
		if json.Unmarshal(b, &m) != nil {
			continue
		}
		changed := false
		for _, k := range []string{"httpServers", "wsServers"} {
			arr, _ := m[k].([]any)
			for _, it := range arr {
				ob, _ := it.(map[string]any)
				if ob == nil {
					continue
				}
				if v, _ := ob["reportSelfMessage"].(bool); !v {
					ob["reportSelfMessage"] = true
					changed = true
				}
			}
		}
		if changed {
			out, err := json.MarshalIndent(m, "", "  ")
			if err == nil {
				_ = os.WriteFile(f, out, 0o600)
			}
		}
	}
}
