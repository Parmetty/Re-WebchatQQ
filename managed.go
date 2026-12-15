package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

// 托管模式：当 exe 同目录存在 runtime\snowluma\index.mjs 与 runtime\node\node.exe 时，
// QQWeb.exe 自动拉起 SnowLuma 子进程、完成 WebUI 登录/同意协议/改密、找 QQ 主进程注入、
// 读取 OneBot 配置并交给 Backend，最后把状态暴露到 /healthz 与设置页。
// 可用环境变量 QQWEB_MANAGED=0 关闭（此时可手工起 SnowLuma）。

type managedState struct {
	mu        sync.RWMutex
	Enabled   bool
	Node      string
	SnowDir   string
	WebUI     string
	Password  string
	Token     string
	TokenAt   int64
	QQFound   bool
	QQPid     int
	Injected  bool
	LoggedIn  bool
	UIN       string
	Nick      string
	LastError string
	LogPath   string
	Adopted   bool
	child     *exec.Cmd
	initPass  string
	restarts  int
	nextLoginAt time.Time
	echoDone    bool
}

var managed = &managedState{}

var managedHTTP = &http.Client{Timeout: 8 * time.Second}

func initManaged() {
	if os.Getenv("QQWEB_MANAGED") == "0" {
		return
	}
	exe, _ := os.Executable()
	base := filepath.Dir(exe)
	snow := filepath.Join(base, "runtime", "snowluma")
	node := filepath.Join(base, "runtime", "node", "node.exe")
	if _, err := os.Stat(filepath.Join(snow, "index.mjs")); err != nil {
		return // 没有 runtime：普通独立网关
	}
	if env := os.Getenv("QQWEB_NODE"); env != "" {
		node = env // 开发/调试可指定干净路径的 node（工作区若带 Low 完整性标签会拖低子进程）
	}
	if _, err := os.Stat(node); err != nil {
		node = "node"
	}
	_ = os.MkdirAll(filepath.Join(base, "logs", "tmp"), 0o755)
	managed.Enabled = true
	managed.Node = node
	managed.SnowDir = snow
	managed.WebUI = "http://127.0.0.1:5099"
	managed.Password = cfg.SnowlumaPassword
	managed.LogPath = filepath.Join(base, "logs", "snowluma.log")
	go managedLoop()
}

func (m *managedState) setErr(msg string) {
	m.mu.Lock()
	m.LastError = msg
	m.mu.Unlock()
}

func (m *managedState) snapshot() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return map[string]any{
		"enabled": m.Enabled, "qqFound": m.QQFound, "qqPid": m.QQPid,
		"injected": m.Injected, "loggedIn": m.LoggedIn, "uin": m.UIN, "nickname": m.Nick,
		"adopted": m.Adopted, "lastError": m.LastError, "restarts": m.restarts,
	}
}

func managedStatus() any {
	if !managed.Enabled {
		return nil
	}
	return managed.snapshot()
}

func (m *managedState) scanInitPass() {
	if m.initPass != "" {
		return
	}
	b, err := os.ReadFile(m.LogPath)
	if err != nil {
		return
	}
	if mm := initPassRe.FindSubmatch(b); mm != nil {
		m.mu.Lock()
		m.initPass = string(mm[1])
		m.mu.Unlock()
	}
}

func (m *managedState) webUp() bool {
	resp, err := managedHTTP.Get(m.WebUI + "/api/status")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode == 200
}

var initPassRe = regexp.MustCompile(`initial credentials: user=admin password=([0-9a-fA-F]+)`)

func (m *managedState) ensureChild() error {
	if m.webUp() {
		m.mu.Lock()
		m.Adopted = true
		m.mu.Unlock()
		return nil
	}
	m.mu.Lock()
	child := m.child
	m.mu.Unlock()
	if child != nil && child.Process != nil {
		// 还在跑但在启动中：等下一轮
		return nil
	}
	logf, err := os.OpenFile(m.LogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		logf = os.Stderr
	}
	cmd := hideCmd(exec.Command(m.Node, "index.mjs"))
	cmd.Dir = m.SnowDir
	tmp := filepath.Join(filepath.Dir(filepath.Dir(m.SnowDir)), "logs", "tmp")
	cmd.Env = append(os.Environ(), "TMP="+tmp, "TEMP="+tmp, "NO_COLOR=1")
	cmd.Stdout = logf
	cmd.Stderr = logf
	if err := cmd.Start(); err != nil {
		m.setErr("启动 SnowLuma 失败: " + err.Error())
		return err
	}
	m.mu.Lock()
	m.child = cmd
	m.Adopted = false
	m.restarts++
	m.mu.Unlock()
	go func() {
		_ = cmd.Wait()
		m.mu.Lock()
		m.child = nil
		m.mu.Unlock()
	}()
	// 解析初始密码（首次运行才打印）
	go func() {
		f, err := os.Open(m.LogPath)
		if err != nil {
			return
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			if mm := initPassRe.FindStringSubmatch(sc.Text()); mm != nil {
				m.mu.Lock()
				m.initPass = mm[1]
				m.mu.Unlock()
			}
		}
	}()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(500 * time.Millisecond)
		m.scanInitPass()
		if m.webUp() {
			return nil
		}
	}
	return fmt.Errorf("SnowLuma WebUI 未在 20 秒内就绪")
}

func (m *managedState) webCall(method, path, token string, body any) (int, map[string]any, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, m.WebUI+path, rd)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := managedHTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	out := map[string]any{}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out, nil
}

func (m *managedState) tryLogin(pass string) (string, bool, error) {
	st, j, err := m.webCall(http.MethodPost, "/api/login", "", map[string]string{"username": "admin", "password": pass})
	if err != nil {
		return "", false, err
	}
	if st != 200 {
		return "", false, fmt.Errorf("HTTP %d", st)
	}
	tok, _ := j["token"].(string)
	if tok == "" {
		return "", false, fmt.Errorf("no token")
	}
	mcp, _ := j["mustChangePassword"].(bool)
	return tok, mcp, nil
}

func (m *managedState) login() error {
	m.mu.RLock()
	next := m.nextLoginAt
	pass := m.Password
	m.mu.RUnlock()
	if time.Now().Before(next) {
		return fmt.Errorf("登录退避中")
	}
	m.scanInitPass()
	m.mu.RLock()
	initP := m.initPass
	m.mu.RUnlock()

	var tok string
	var mcp bool
	err := fmt.Errorf("缺少登录密码")
	if pass != "" {
		tok, mcp, err = m.tryLogin(pass)
	}
	if err != nil && initP != "" && initP != pass {
		tok, mcp, err = m.tryLogin(initP)
		if err == nil {
			pass = initP
		}
	}
	if err != nil {
		m.mu.Lock()
		m.nextLoginAt = time.Now().Add(60 * time.Second)
		m.mu.Unlock()
		return fmt.Errorf("WebUI 登录失败: %v", err)
	}
	// 同意协议（若要求）
	st, ag, _ := m.webCall(http.MethodGet, "/api/agreements", tok, nil)
	if st == 200 {
		if req, _ := ag["consentRequired"].(bool); req {
			ver, _ := ag["version"].(string)
			_, _, _ = m.webCall(http.MethodPost, "/api/agreements/record-consent", tok, map[string]string{"version": ver})
		}
	}
	if mcp {
		newPass := "Qq" + randHex(6) + "#" + randHex(4) + "9" // 满足 SnowLuma 口令强度规则（大小写/数字/特殊符号/≥10）
		st2, _, err2 := m.webCall(http.MethodPost, "/api/auth/change-password", tok, map[string]string{"oldPassword": pass, "newPassword": newPass})
		if err2 != nil || st2 != 200 {
			return fmt.Errorf("改密失败: http=%d err=%v", st2, err2)
		}
		cfg.SnowlumaPassword = newPass
		saveConfig()
		m.mu.Lock()
		m.Password = newPass
		m.mu.Unlock()
		tok, _, err = m.tryLogin(newPass)
		if err != nil {
			return fmt.Errorf("改密后登录失败: %v", err)
		}
	}
	m.mu.Lock()
	m.Token = tok
	m.TokenAt = time.Now().Unix()
	m.mu.Unlock()
	return nil
}

func (m *managedState) ensureToken() error {
	m.mu.RLock()
	tok := m.Token
	m.mu.RUnlock()
	if tok != "" {
		st, _, err := m.webCall(http.MethodGet, "/api/processes", tok, nil)
		if err == nil && st == 200 {
			return nil
		}
	}
	return m.login()
}

func (m *managedState) tick() {
	if err := m.ensureChild(); err != nil {
		m.setErr(err.Error())
		return
	}
	if err := m.ensureToken(); err != nil {
		m.setErr(err.Error())
		return
	}
	m.mu.RLock()
	tok := m.Token
	m.mu.RUnlock()
	st, j, err := m.webCall(http.MethodGet, "/api/processes", tok, nil)
	if err != nil || st != 200 {
		m.setErr(fmt.Sprintf("查询进程失败: http=%d err=%v", st, err))
		return
	}
	list, _ := j["list"].([]any)
	var picked map[string]any
	for _, it := range list {
		pm, _ := it.(map[string]any)
		if pm == nil {
			continue
		}
		picked = pm
		if inj, _ := pm["injected"].(bool); inj {
			break
		}
	}
	m.mu.Lock()
	m.LastError = ""
	m.QQFound = picked != nil
	if picked != nil {
		if p, ok := picked["pid"].(float64); ok {
			m.QQPid = int(p)
		}
		m.Injected, _ = picked["injected"].(bool)
		m.LoggedIn, _ = picked["loggedIn"].(bool)
		if acc, ok := picked["account"].(map[string]any); ok {
			if s, ok := acc["uin"].(string); ok {
				m.UIN = s
			}
			if s, ok := acc["nickname"].(string); ok {
				m.Nick = s
			}
		}
	} else {
		m.Injected = false
		m.LoggedIn = false
	}
	needLoad := picked != nil && !m.Injected
	pid := m.QQPid
	uin := m.UIN
	m.mu.Unlock()
	if picked != nil {
		managedQQAuto(pid)
	} else {
		managedQQAuto(0)
	}

	if needLoad && pid > 0 {
		_, _, _ = m.webCall(http.MethodPost, fmt.Sprintf("/api/processes/%d/load", pid), tok, map[string]any{})
	}
	if uin != "" {
		m.mu.RLock()
		done := m.echoDone
		m.mu.RUnlock()
		if !done && m.enableSelfEcho(uin) {
			m.mu.Lock()
			m.echoDone = true
			m.mu.Unlock()
		}
		syncOneBotFromSnowluma()
	}
}

// 控制台「重启桥」：杀掉子进程，由主循环自动拉起并重新登录/注入
func (m *managedState) killChildForRestart() {
	m.mu.Lock()
	cmd := m.child
	m.child = nil
	m.Token = ""
	m.TokenAt = 0
	m.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	time.Sleep(500 * time.Millisecond)
}

// 退出程序时结束子进程
func (m *managedState) shutdown() {
	m.mu.Lock()
	cmd := m.child
	m.child = nil
	m.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

// 通过 SnowLuma WebUI 配置接口打开 reportSelfMessage（客户端发消息也回推给网关）
func (m *managedState) enableSelfEcho(uin string) bool {
	m.mu.RLock()
	tok := m.Token
	m.mu.RUnlock()
	if tok == "" || uin == "" {
		return false
	}
	st, j, err := m.webCall(http.MethodGet, "/api/config/"+uin, tok, nil)
	if err != nil || st != 200 {
		return false
	}
	c, _ := j["config"].(map[string]any)
	if c == nil {
		return false
	}
	nets, _ := c["networks"].(map[string]any)
	changed := false
	for _, k := range []string{"httpServers", "wsServers", "httpClients", "wsClients"} {
		arr, _ := nets[k].([]any)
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
	if !changed {
		return true
	}
	st2, _, err2 := m.webCall(http.MethodPost, "/api/config/"+uin, tok, c)
	return err2 == nil && st2 == 200
}

func syncOneBotFromSnowluma() {
	if !managed.Enabled {
		return
	}
	p := filepath.Join(managed.SnowDir, "config", "onebot_"+managed.UIN+".json")
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var of onebotFile
	if json.Unmarshal(b, &of) != nil {
		return
	}
	changed := false
	if len(of.Networks.HTTPServers) > 0 {
		h := of.Networks.HTTPServers[0]
		host := h.Host
		if host == "" || host == "0.0.0.0" {
			host = "127.0.0.1"
		}
		base := fmt.Sprintf("http://%s:%d", host, h.Port)
		if cfg.OneBotHTTP != base || cfg.OneBotHTTPToken != h.AccessToken {
			cfg.OneBotHTTP, cfg.OneBotHTTPToken = base, h.AccessToken
			changed = true
		}
	}
	if len(of.Networks.WSServers) > 0 {
		h := of.Networks.WSServers[0]
		host := h.Host
		if host == "" || host == "0.0.0.0" {
			host = "127.0.0.1"
		}
		pu := h.Path
		if pu == "" {
			pu = "/"
		}
		ws := fmt.Sprintf("ws://%s:%d%s", host, h.Port, pu)
		if cfg.OneBotWS != ws || cfg.OneBotWSToken != h.AccessToken {
			cfg.OneBotWS, cfg.OneBotWSToken = ws, h.AccessToken
			changed = true
		}
	}
	if cfg.UIN != managed.UIN {
		cfg.UIN = managed.UIN
		changed = true
	}
	if changed {
		saveConfig()
		initBackend()
	}
}

func managedLoop() {
	t := time.NewTicker(2500 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		managed.tick()
	}
}