package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func exeDir() string {
	exe, _ := os.Executable()
	return filepath.Dir(exe)
}

func consoleAuth(w http.ResponseWriter, r *http.Request) bool {
	_, d := identity(r)
	if d == nil {
		http.Redirect(w, r, "/pair", http.StatusFound)
		return false
	}
	return true
}

// GET /console —— 本机小控制台（已配对会话也可看）
func consolePage(w http.ResponseWriter, r *http.Request) {
	if !consoleAuth(w, r) {
		return
	}
	b, err := webFS.ReadFile("web/console.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

// GET /api/console/log?which=snowluma|gateway|audit&tail=200
func consoleLog(w http.ResponseWriter, r *http.Request) {
	which := r.URL.Query().Get("which")
	n, _ := strconv.Atoi(r.URL.Query().Get("tail"))
	if n <= 0 || n > 1000 {
		n = 200
	}
	var p string
	switch which {
	case "gateway":
		p = filepath.Join(exeDir(), "logs", "qqweb.log")
	case "audit":
		p = filepath.Join(dataDir, "audit.jsonl")
	default:
		p = filepath.Join(exeDir(), "logs", "snowluma.log")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		http.Error(w, "日志不存在", http.StatusNotFound)
		return
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, strings.Join(lines, "\n"))
}

// POST /api/console/restart-bridge —— 重启托管 SnowLuma 子进程并重新注入
func consoleRestartBridge(w http.ResponseWriter, r *http.Request) {
	if !managed.Enabled {
		http.Error(w, "未启用托管模式", http.StatusBadRequest)
		return
	}
	managed.killChildForRestart()
	audit("console_restart_bridge", "", clientIP(r), "")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprint(w, "{\"status\":\"ok\"}")
}

// POST /api/console/quit —— 退出 QQWeb（同时结束托管的 SnowLuma 子进程）
func consoleQuit(w http.ResponseWriter, r *http.Request) {
	audit("console_quit", "", clientIP(r), "")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprint(w, "{\"status\":\"ok\"}")
	go func() {
		time.Sleep(300 * time.Millisecond)
		managed.shutdown()
		os.Exit(0)
	}()
}

// POST /api/console/open-snowluma —— 用默认浏览器打开 SnowLuma 自带的 WebUI（一般不需要）
func consoleOpenSnowluma(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "仅本机可用", http.StatusForbidden)
		return
	}
	_ = hideCmd(exec.Command("rundll32", "url.dll,FileProtocolHandler", "http://127.0.0.1:5099")).Start()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprint(w, "{\"status\":\"ok\"}")
}

var _ = json.Marshal
// GET /api/console/settings —— 网关地址与端口
func consoleSettingsHTTP(w http.ResponseWriter, r *http.Request) {
	urls := []string{"https://127.0.0.1:" + fmt.Sprint(cfg.HTTPSPort)}
	for _, ip := range lanIPs() {
		urls = append(urls, "https://"+ip+":"+fmt.Sprint(cfg.HTTPSPort))
	}
	for _, ip := range lanIPv6s() {
		urls = append(urls, "https://["+ip+"]:"+fmt.Sprint(cfg.HTTPSPort))
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"httpsPort": cfg.HTTPSPort, "httpPort": cfg.Port, "addresses": urls,
		"pairPath": "/pair", "consolePath": "/console", "domain": cfg.Domain,
	})
}

// POST /api/console/ports {httpsPort, httpPort} —— 保存端口（重启后生效）
func consoleSetPortsHTTP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		HTTPSPort int `json:"httpsPort"`
		HTTPPort  int `json:"httpPort"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if in.HTTPSPort < 1024 || in.HTTPSPort > 65535 || in.HTTPPort < 1024 || in.HTTPPort > 65535 || in.HTTPSPort == in.HTTPPort {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "{\"status\":\"failed\",\"message\":\"端口需在 1024-65535 且两个端口不能相同\"}")
		return
	}
	cfg.HTTPSPort = in.HTTPSPort
	cfg.Port = in.HTTPPort
	saveConfig()
	audit("console_ports", fmt.Sprintf("%d/%d", in.HTTPSPort, in.HTTPPort), clientIP(r), "")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprint(w, "{\"status\":\"ok\",\"needRestart\":true}")
}