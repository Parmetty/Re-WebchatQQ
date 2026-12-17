package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// healthReady 与前端 applyBootstrap 的就绪判定保持一致。
func healthReady(h map[string]any) bool {
	if h == nil {
		return false
	}
	if up, _ := h["bridgeUp"].(bool); !up {
		return false
	}
	m, _ := h["managed"].(map[string]any)
	if m == nil {
		return true
	}
	if enabled, _ := m["enabled"].(bool); !enabled {
		return true
	}
	inj, _ := m["injected"].(bool)
	logged, _ := m["loggedIn"].(bool)
	return inj && logged
}

// /api/bootstrap：一次往返拿齐 健康状态 + 群列表 + 好友列表（隧道高延迟时把多次 RTT 压成 1 次）。
// 协议端尚未就绪时只做 2 秒内的快速探活，不调用会阻塞的列表接口；就绪后才并发拉列表。
func bootstrapHTTP(w http.ResponseWriter, r *http.Request) {
	hctx, hcancel := context.WithTimeout(r.Context(), 2500*time.Millisecond)
	h := healthPayload(hctx)
	hcancel()
	if !healthReady(h) {
		writeJSON(w, 200, map[string]any{"health": h, "groups": nil, "friends": nil})
		return
	}
	lctx, lcancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer lcancel()
	var groups, friends any
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		st, out, err := backend.Call(lctx, "get_group_list", []byte("{}"))
		if err == nil && st == 200 {
			var v struct {
				Data any `json:"data"`
			}
			if json.Unmarshal(out, &v) == nil {
				groups = v.Data
			}
		}
	}()
	go func() {
		defer wg.Done()
		st, out, err := backend.Call(lctx, "get_friend_list", []byte("{}"))
		if err == nil && st == 200 {
			var v struct {
				Data any `json:"data"`
			}
			if json.Unmarshal(out, &v) == nil {
				friends = v.Data
			}
		}
	}()
	wg.Wait()
	writeJSON(w, 200, map[string]any{"health": h, "groups": groups, "friends": friends})
}

func isDigits(s string) bool {
	if s == "" || len(s) > 20 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// /api/avatars：批量取头像（服务端并发抓取+磁盘缓存，返回 dataURL）——隧道下把 N 次往返压成 1 次
func avatarsBatchHTTP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Items []string `json:"items"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if len(in.Items) > 200 {
		in.Items = in.Items[:200]
	}
	res := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, it := range in.Items {
		parts := strings.SplitN(it, ":", 2)
		if len(parts) != 2 || parts[1] == "" {
			continue
		}
		typ, id := parts[0], parts[1]
		if (typ != "group" && typ != "user") || !isDigits(id) {
			continue
		}
		var key, target string
		if typ == "group" {
			key = "av_gh_" + id + "_100"
			target = fmt.Sprintf("https://p.qlogo.cn/gh/%s/%s/100", id, id)
		} else {
			key = "av_uin_" + id + "_100"
			target = fmt.Sprintf("https://q1.qlogo.cn/g?b=qq&nk=%s&s=100", id)
		}
		wg.Add(1)
		go func(it, key, target string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			p := filepath.Join(cacheDir, key)
			b, err := os.ReadFile(p)
			if err != nil || len(b) == 0 {
				if _, _, e := fetchToCache(key, target); e != nil {
					return
				}
				b, err = os.ReadFile(p)
				if err != nil || len(b) == 0 {
					return
				}
			}
			ct := http.DetectContentType(b)
			mime := strings.Split(ct, ";")[0]
			if !strings.HasPrefix(mime, "image/") {
				return
			}
			val := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)
			mu.Lock()
			res[it] = val
			mu.Unlock()
		}(it, key, target)
	}
	wg.Wait()
	writeJSON(w, 200, map[string]any{"avatars": res})
}
