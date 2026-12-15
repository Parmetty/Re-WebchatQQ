package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

var qqMu sync.Mutex
var lastQQLaunch time.Time

// 从运行中的 QQ 进程自动记住路径；没有路径时用配置好的路径自动拉起 QQ（20 秒节流）
func managedQQAuto(pid int) {
	if pid > 0 {
		if cfg.QQPath == "" {
			if p := queryProcessPath(pid); p != "" {
				cfg.QQPath = p
				saveConfig()
			}
		}
		return
	}
	if cfg.QQPath == "" {
		return
	}
	if _, err := os.Stat(cfg.QQPath); err != nil {
		return
	}
	qqMu.Lock()
	if time.Since(lastQQLaunch) < 20*time.Second {
		qqMu.Unlock()
		return
	}
	lastQQLaunch = time.Now()
	qqMu.Unlock()
	_ = launchQQ()
}

func launchQQ() error {
	if cfg.QQPath == "" {
		return fmt.Errorf("未设置 QQ.exe 路径")
	}
	if _, err := os.Stat(cfg.QQPath); err != nil {
		return fmt.Errorf("QQ.exe 不存在: %v", err)
	}
	cmd := exec.Command(cfg.QQPath)
	cmd.Dir = filepath.Dir(cfg.QQPath)
	return cmd.Start()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func qqStatusHTTP(w http.ResponseWriter, r *http.Request) {
	exists := false
	if cfg.QQPath != "" {
		if st, err := os.Stat(cfg.QQPath); err == nil && !st.IsDir() {
			exists = true
		}
	}
	writeJSON(w, 200, map[string]any{"path": cfg.QQPath, "exists": exists, "managed": managedStatus()})
}

func qqSetPathHTTP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Path == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	st, err := os.Stat(in.Path)
	if err != nil || st.IsDir() {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "failed", "message": "路径不存在"})
		return
	}
	cfg.QQPath = in.Path
	saveConfig()
	audit("qq_path", in.Path, clientIP(r), "")
	writeJSON(w, 200, map[string]any{"status": "ok"})
}

func qqLaunchHTTP(w http.ResponseWriter, r *http.Request) {
	if err := launchQQ(); err != nil {
		writeJSON(w, 200, map[string]any{"status": "failed", "message": err.Error()})
		return
	}
	audit("qq_launch", cfg.QQPath, clientIP(r), "")
	writeJSON(w, 200, map[string]any{"status": "ok"})
}

func qqBrowseHTTP(w http.ResponseWriter, r *http.Request) {
	p, err := pickExeFile()
	if err != nil {
		writeJSON(w, 200, map[string]any{"status": "failed", "message": err.Error()})
		return
	}
	if p == "" {
		writeJSON(w, 200, map[string]any{"status": "cancelled"})
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "path": p})
}
