package main

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed web
var webFS embed.FS

const version = "0.9.20"

var startAt = time.Now()

type Config struct {
	Port             int    `json:"port"`
	HTTPSPort        int    `json:"httpsPort"`
	Domain           string `json:"domain"`
	Backend          string `json:"backend"`
	SnowlumaPassword string `json:"snowlumaPassword,omitempty"`
	CAPromptDone     bool   `json:"caPromptDone,omitempty"`
	QQPath           string `json:"qqPath,omitempty"`
	TunnelAuto       bool   `json:"tunnelAuto,omitempty"`
	TokenHash        string `json:"tokenHash"`
	TokenSalt        string `json:"tokenSalt"`
	OneBotHTTP       string `json:"onebotHttp"`
	OneBotHTTPToken  string `json:"onebotHttpToken"`
	OneBotWS         string `json:"onebotWs"`
	OneBotWSToken    string `json:"onebotWsToken"`
	UIN              string `json:"uin"`
	ConfigPath       string `json:"-"`
}

var cfg Config

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = cryptorand.Read(b)
	return hex.EncodeToString(b)
}

type onebotFile struct {
	Networks struct {
		HTTPServers []struct {
			AccessToken string `json:"accessToken"`
			Host        string `json:"host"`
			Port        int    `json:"port"`
		} `json:"httpServers"`
		WSServers []struct {
			AccessToken string `json:"accessToken"`
			Host        string `json:"host"`
			Port        int    `json:"port"`
			Path        string `json:"path"`
		} `json:"wsServers"`
	} `json:"networks"`
}

func findSnowLumaConfig() (string, string) {
	if p := os.Getenv("QQWEB_ONEBOT_CONFIG"); p != "" {
		return p, filepath.Base(p)
	}
	exe, _ := os.Executable()
	base := filepath.Dir(exe)
	wd, _ := os.Getwd()
	roots := []string{base, wd,
		filepath.Join(base, "snowluma"), filepath.Join(wd, "snowluma"),
		filepath.Join(base, "..", "snowluma"), filepath.Join(wd, "..", "snowluma"),
		filepath.Join(base, "step0", "snowluma"), filepath.Join(wd, "step0", "snowluma"),
		filepath.Join(base, "runtime", "snowluma"), filepath.Join(wd, "runtime", "snowluma"),
		filepath.Join(base, ".."), filepath.Join(wd, "..")}
	for _, r := range roots {
		if c, _ := filepath.Glob(filepath.Join(r, "config", "onebot_*.json")); len(c) > 0 {
			return c[0], filepath.Base(c[0])
		}
		if c, _ := filepath.Glob(filepath.Join(r, "onebot_*.json")); len(c) > 0 {
			return c[0], filepath.Base(c[0])
		}
	}
	return "", ""
}

func loadConfig() {
	exe, _ := os.Executable()
	wd, _ := os.Getwd()
	for _, dir := range []string{filepath.Dir(exe), wd} {
		p := filepath.Join(dir, "qqweb.json")
		if b, err := os.ReadFile(p); err == nil {
			if json.Unmarshal(b, &cfg) == nil {
				cfg.ConfigPath = p
				break
			}
		}
	}
	if cfg.ConfigPath == "" {
		cfg.ConfigPath = filepath.Join(filepath.Dir(exe), "qqweb.json")
	}
	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	if cfg.HTTPSPort == 0 {
		cfg.HTTPSPort = 8443
	}
	if cfg.Backend == "" {
		cfg.Backend = "onebot11"
	}

	if cfg.OneBotHTTP == "" || cfg.OneBotWS == "" {
		if path, base := findSnowLumaConfig(); path != "" {
			if b, err := os.ReadFile(path); err == nil {
				var of onebotFile
				if json.Unmarshal(b, &of) == nil {
					if len(of.Networks.HTTPServers) > 0 && cfg.OneBotHTTP == "" {
						h := of.Networks.HTTPServers[0]
						host := h.Host
						if host == "" || host == "0.0.0.0" {
							host = "127.0.0.1"
						}
						cfg.OneBotHTTP = fmt.Sprintf("http://%s:%d", host, h.Port)
						cfg.OneBotHTTPToken = h.AccessToken
					}
					if len(of.Networks.WSServers) > 0 && cfg.OneBotWS == "" {
						h := of.Networks.WSServers[0]
						host := h.Host
						if host == "" || host == "0.0.0.0" {
							host = "127.0.0.1"
						}
						p := h.Path
						if p == "" {
							p = "/"
						}
						cfg.OneBotWS = fmt.Sprintf("ws://%s:%d%s", host, h.Port, p)
						cfg.OneBotWSToken = h.AccessToken
					}
					if cfg.UIN == "" {
						cfg.UIN = strings.TrimSuffix(strings.TrimPrefix(base, "onebot_"), ".json")
					}
					log.Printf("[cfg] 已从 SnowLuma 读取 OneBot 配置: %s", path)
				}
			}
		}
	}
	if cfg.OneBotHTTP == "" {
		cfg.OneBotHTTP = "http://127.0.0.1:3000"
	}
	if cfg.OneBotWS == "" {
		cfg.OneBotWS = "ws://127.0.0.1:3001/"
	}
	saveConfig()
}

func saveConfig() {
	if b, err := json.MarshalIndent(cfg, "", "  "); err == nil {
		tmp := cfg.ConfigPath + ".tmp"
		if os.WriteFile(tmp, b, 0o600) == nil {
			_ = os.Rename(tmp, cfg.ConfigPath)
		}
	}
}

/* ---------------- 协议端转发（OneBot 合同；底层由 Backend 决定） ---------------- */
func proxyAction(w http.ResponseWriter, r *http.Request) {
	action := strings.TrimPrefix(r.URL.Path, "/onebot/api/")
	if action == "" {
		http.Error(w, "missing action", http.StatusBadRequest)
		return
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	st, out, err := backend.Call(r.Context(), action, body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, "{\"status\":\"failed\",\"message\":%q}", "协议端不可达: "+err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(st)
	_, _ = w.Write(out)
}

func relayWS(w http.ResponseWriter, r *http.Request) { backend.Events(w, r) }

/* ---------------- 头像 / 媒体代理（带 SSRF 防护） ---------------- */
var cacheDir = ""

func initCacheDir() {
	exe, _ := os.Executable()
	cacheDir = filepath.Join(filepath.Dir(exe), "cache")
	_ = os.MkdirAll(cacheDir, 0o755)
}

var allowedMediaHosts = []string{"qpic.cn", "qlogo.cn", "gtimg.cn", "qq.com", "qq.com.cn", "myqcloud.com"}

func hostAllowedMedia(h string) bool {
	h = strings.ToLower(h)
	for _, s := range allowedMediaHosts {
		if h == s || strings.HasSuffix(h, "."+s) {
			return true
		}
	}
	return false
}

func ipPrivate(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func fetchToCache(key, target string) (string, string, error) {
	p := filepath.Join(cacheDir, key)
	if st, err := os.Stat(p); err == nil && st.Size() > 0 && time.Since(st.ModTime()) < 7*24*time.Hour {
		b, _ := os.ReadFile(p)
		return p, http.DetectContentType(b), nil
	}
	u, err := url.Parse(target)
	if err != nil {
		return "", "", err
	}
	ips, err := net.LookupIP(u.Hostname())
	if err != nil || len(ips) == 0 {
		return "", "", fmt.Errorf("dns fail")
	}
	for _, ip := range ips {
		if ipPrivate(ip) {
			return "", "", fmt.Errorf("refuse private ip")
		}
	}
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return fmt.Errorf("too many redirects")
			}
			if !hostAllowedMedia(req.URL.Hostname()) {
				return fmt.Errorf("redirect to disallowed host")
			}
			return nil
		},
	}
	req, _ := http.NewRequest(http.MethodGet, target, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 QQWeb/"+version)
	req.Header.Set("Referer", "https://q.qq.com/")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("upstream %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil || len(b) == 0 {
		return "", "", fmt.Errorf("empty body")
	}
	ct := http.DetectContentType(b)
	if !strings.HasPrefix(ct, "image/") && !strings.HasPrefix(ct, "video/") && !strings.HasPrefix(ct, "application/octet-stream") {
		return "", "", fmt.Errorf("bad content-type %s", ct)
	}
	_ = os.WriteFile(p, b, 0o644)
	return p, ct, nil
}

func serveCached(w http.ResponseWriter, key, target string) {
	p, ct, err := fetchToCache(key, target)
	if err != nil {
		http.Error(w, "fetch failed", http.StatusNotFound)
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		http.Error(w, "read failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}

func avatarProxy(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	size := q.Get("size")
	if size == "" {
		size = "100"
	}
	if gid := q.Get("gid"); gid != "" {
		serveCached(w, "av_gh_"+gid+"_"+size, fmt.Sprintf("https://p.qlogo.cn/gh/%s/%s/%s", gid, gid, size))
		return
	}
	if uin := q.Get("uin"); uin != "" {
		serveCached(w, "av_uin_"+uin+"_"+size, fmt.Sprintf("https://q1.qlogo.cn/g?b=qq&nk=%s&s=%s", uin, size))
		return
	}
	http.Error(w, "missing gid/uin", http.StatusBadRequest)
}

func mediaProxy(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("u")
	if raw == "" {
		http.Error(w, "missing u", http.StatusBadRequest)
		return
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !hostAllowedMedia(u.Hostname()) {
		http.Error(w, "host not allowed", http.StatusForbidden)
		return
	}
	sum := sha1.Sum([]byte(raw))
	serveCached(w, "md_"+hex.EncodeToString(sum[:]), raw)
}

/* ---------------- 健康检查 / 配对页 ---------------- */
func healthPayload(ctx context.Context) map[string]any {
	res := map[string]any{"ok": true, "version": version, "backend": backend.Name(), "uptimeSec": int64(time.Since(startAt).Seconds())}
	res["managed"] = managedStatus()
	urls := []string{}
	for _, ip := range lanIPs() {
		urls = append(urls, "https://"+ip+":"+fmt.Sprint(cfg.HTTPSPort))
	}
	for _, ip := range lanIPv6s() {
		urls = append(urls, "https://["+ip+"]:"+fmt.Sprint(cfg.HTTPSPort))
	}
	res["addresses"] = urls
	res["httpsPort"] = cfg.HTTPSPort
	res["httpPort"] = cfg.Port
	data, err := backend.Probe(ctx)
	if err == nil {
		res["bridgeUp"] = true
		if data != nil {
			res["login"] = data
		}
	} else {
		res["bridgeUp"] = false
		res["error"] = err.Error()
	}
	return res
}

func health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2500*time.Millisecond)
	defer cancel()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(healthPayload(ctx))
}

func pairPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, pairHTML)
}

func pairSubmit(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if !allow("pair:"+ip, 5, 0.02) {
		http.Error(w, "尝试过于频繁，请稍后再试", http.StatusTooManyRequests)
		return
	}
	var in struct {
		Code     string `json:"code"`
		Token    string `json:"token"`
		Name     string `json:"name"`
		FP       string `json:"fp"`
		FPLegacy string `json:"fpLegacy"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if in.Name == "" {
		in.Name = "未命名设备"
	}
	req, err := createPairReq(strings.TrimSpace(in.Code), strings.TrimSpace(in.Token), in.Name, r.UserAgent(), ip, strings.TrimSpace(in.FP), strings.TrimSpace(in.FPLegacy))
	if err != nil {
		noteFailure(ip)
		audit("pair_fail", err.Error(), ip, "")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, `{"status":"failed","message":%q}`, err.Error())
		return
	}
	resetFailure(ip)
	audit("pair_request", req.Name, ip, "")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if req.Status == "approved" && req.SID != "" {
		setSessionCookie(w, req.SID)
		audit("pair_ok", req.Name, req.IP, req.DeviceID)
		fmt.Fprintf(w, `{"status":"approved","device":%q,"deviceToken":%q}`, req.DeviceID, req.DTok)
		return
	}
	fmt.Fprintf(w, `{"status":"pending","rid":%q}`, req.ID)
}

// 设备免确认恢复：手机在首次配对批准后拿到 deviceToken（localStorage），
// 之后会话过期/换网络/IP 变化时用它直接续上，无需主机再次手动批准。
func deviceResume(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if !allow("resume:"+ip, 30, 0.2) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"status": "failed", "message": "请求过于频繁"})
		return
	}
	var in struct {
		DeviceToken string `json:"deviceToken"`
		FP          string `json:"fp"`
		FPLegacy    string `json:"fpLegacy"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&in); err != nil || (strings.TrimSpace(in.DeviceToken) == "" && strings.TrimSpace(in.FP) == "" && strings.TrimSpace(in.FPLegacy) == "") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "failed", "message": "bad request"})
		return
	}
	h := hashSID(strings.TrimSpace(in.DeviceToken))
	fp := strings.TrimSpace(in.FP)
	fpLegacy := strings.TrimSpace(in.FPLegacy)
	authMu.Lock()
	var dev *Device
	if h != "" {
		for i := range devices {
			if devices[i].TokenHash != "" && devices[i].TokenHash == h && !devices[i].Revoked && !devices[i].Local {
				dev = &devices[i]
				break
			}
		}
	}
	if dev == nil {
		dev = findDeviceByFPLocked(fp, fpLegacy)
	}
	if dev == nil {
		authMu.Unlock()
		noteFailure(ip)
		writeJSON(w, http.StatusUnauthorized, map[string]any{"status": "failed", "message": "设备凭据无效或已撤销"})
		return
	}
	sid := newSessionLocked(dev.ID, ip)
	dev.IP = ip
	dev.LastSeen = time.Now().Unix()
	upgradeDeviceFPLocked(dev, fp, fpLegacy)
	saveDevices()
	authMu.Unlock()
	resetFailure(ip)
	setSessionCookie(w, sid)
	audit("device_resume", dev.Name, ip, dev.ID)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "name": dev.Name})
}

func pairStatus(w http.ResponseWriter, r *http.Request) {
	rid := r.URL.Query().Get("rid")
	authMu.Lock()
	req, ok := pairReqs[rid]
	authMu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !ok {
		fmt.Fprint(w, `{"status":"unknown"}`)
		return
	}
	if req.Status == "approved" && req.SID != "" {
		setSessionCookie(w, req.SID)
		audit("pair_ok", req.Name, req.IP, req.DeviceID)
		if req.DTok != "" {
			fmt.Fprintf(w, `{"status":"approved","device":%q,"deviceToken":%q}`, req.DeviceID, req.DTok)
		} else {
			fmt.Fprintf(w, `{"status":"approved","device":%q}`, req.DeviceID)
		}
		return
	}
	fmt.Fprintf(w, `{"status":%q}`, req.Status)
}

func pendingPairs(w http.ResponseWriter, r *http.Request) {
	authMu.Lock()
	defer authMu.Unlock()
	out := []map[string]any{}
	for _, p := range pairReqs {
		if p.Status == "pending" {
			out = append(out, map[string]any{"id": p.ID, "name": p.Name, "ua": p.UA, "ip": p.IP, "created": p.Created})
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"list": out})
}

func pairApprove(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in)
	req, err := approvePair(in.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	audit("pair_approve", req.Name, clientIP(r), req.DeviceID)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprintf(w, `{"status":"ok","device":%q}`, req.DeviceID)
}

func pairReject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in)
	rejectPair(in.ID)
	audit("pair_reject", in.ID, clientIP(r), "")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprint(w, `{"status":"ok"}`)
}

/* ---------------- 安全设置 API ---------------- */
func secInfo(w http.ResponseWriter, r *http.Request) {
	securityInfo(w, r)
}

func secRevokeDevice(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in)
	revokeDevice(in.ID)
	audit("device_revoke", in.ID, clientIP(r), "")
	fmt.Fprint(w, `{"status":"ok"}`)
}

func secLogoutAll(w http.ResponseWriter, r *http.Request) {
	_, d := identity(r)
	except := ""
	if d != nil {
		except = d.ID
	}
	logoutAll(except)
	audit("logout_all", "", clientIP(r), except)
	fmt.Fprint(w, `{"status":"ok"}`)
}

func secSetToken(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current"`
		Next    string `json:"next"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in)
	if !verifyAccessToken(in.Current) {
		noteFailure(clientIP(r))
		http.Error(w, "当前令牌不正确", http.StatusUnauthorized)
		return
	}
	if len(in.Next) < 12 {
		http.Error(w, "新令牌至少 12 位", http.StatusBadRequest)
		return
	}
	salt := randHex(16)
	sum, err := pbkdf2Key(in.Next, salt)
	if err != nil {
		http.Error(w, "hash error", http.StatusInternalServerError)
		return
	}
	cfg.TokenSalt = salt
	cfg.TokenHash = sum
	saveConfig()
	audit("token_change", "", clientIP(r), "")
	fmt.Fprint(w, `{"status":"ok"}`)
}

func secRotateCode(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TTL int `json:"ttl"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&in)
	d := defaultPairTTL
	if in.TTL > 0 {
		d = time.Duration(in.TTL) * time.Second
	}
	if d < minPairTTL {
		d = minPairTTL
	}
	if d > maxPairTTL {
		d = maxPairTTL
	}
	rotatePairCode(d)
	code, ttl := currentPairCode()
	audit("paircode_rotate", "", clientIP(r), "")
	fmt.Fprintf(w, `{"status":"ok","code":%q,"ttl":%d}`, code, ttl)
}

// 仅本机（回环）可设置自定义访问令牌
func secSetTokenLocal(w http.ResponseWriter, r *http.Request) {
	_, d := identity(r)
	if d == nil || !d.Local {
		writeJSON(w, http.StatusForbidden, map[string]any{"status": "failed", "message": "仅本机可设置"})
		return
	}
	var in struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "failed", "message": "bad json"})
		return
	}
	tok := strings.TrimSpace(in.Token)
	if len(tok) < 8 || len(tok) > 128 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "failed", "message": "访问令牌长度需为 8-128 个字符"})
		return
	}
	salt := randHex(16)
	sum, err := pbkdf2Key(tok, salt)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "failed", "message": "hash error"})
		return
	}
	cfg.TokenSalt = salt
	cfg.TokenHash = sum
	saveConfig()
	audit("token_set", "", clientIP(r), d.ID)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// 仅本机（回环）可重置访问令牌，返回一次性明文
func secResetToken(w http.ResponseWriter, r *http.Request) {
	_, d := identity(r)
	if d == nil || !d.Local {
		http.Error(w, "仅本机可重置访问令牌", http.StatusForbidden)
		return
	}
	tok := "qqw-" + randHex(4) + "-" + randHex(4) + "-" + randHex(4)
	salt := randHex(16)
	sum, err := pbkdf2Key(tok, salt)
	if err != nil {
		http.Error(w, "hash error", http.StatusInternalServerError)
		return
	}
	cfg.TokenSalt = salt
	cfg.TokenHash = sum
	saveConfig()
	audit("token_reset", "", clientIP(r), d.ID)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprintf(w, `{"status":"ok","token":%q}`, tok)
}

/* ---------------- 静态资源 ---------------- */
func staticHandler() http.Handler {
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}
	fsrv := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case p == "/" || strings.HasSuffix(p, ".html"):
			w.Header().Set("Cache-Control", "no-cache")
		case strings.HasSuffix(p, ".js") || strings.HasSuffix(p, ".css") || strings.HasSuffix(p, ".svg") ||
			strings.HasSuffix(p, ".ico") || strings.HasSuffix(p, ".png") || strings.HasSuffix(p, ".webmanifest"):
			w.Header().Set("Cache-Control", "public, max-age=600")
		}
		fsrv.ServeHTTP(w, r)
	})
}

func main() {
	log.SetFlags(0)
	loadConfig()
	initLogFile()
	initBackend()
	initManaged()
	initCacheDir()
	initAuth()
	certPath, keyPath := ensureCert()

	st := staticHandler()
	mux := http.NewServeMux()

	// 公开：配对页
	mux.HandleFunc("/pair", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			pairPage(w, r)
		case http.MethodPost:
			pairSubmit(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/pair/status", pairStatus)
	mux.HandleFunc("/api/auth/resume", deviceResume)
	mux.HandleFunc("/ca.crt", func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile(filepath.Join(certDir(), "ca.crt"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", "attachment; filename=qqweb-ca.crt")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("/pair.js", func(w http.ResponseWriter, r *http.Request) {
		sub, _ := fs.Sub(webFS, "web")
		b, err := fs.ReadFile(sub, "pair.js")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write(b)
	})

	// 需要身份
	mux.HandleFunc("/healthz", requireAuth(health))
	mux.HandleFunc("/api/pair/pending", requireAuth(pendingPairs))
	mux.HandleFunc("/api/pair/approve", requireAuth(requireMutate(pairApprove)))
	mux.HandleFunc("/api/pair/reject", requireAuth(requireMutate(pairReject)))
	mux.HandleFunc("/api/security", requireAuth(secInfo))
	mux.HandleFunc("/api/security/revoke-device", requireAuth(requireMutate(secRevokeDevice)))
	mux.HandleFunc("/api/security/logout-all", requireAuth(requireMutate(secLogoutAll)))
	mux.HandleFunc("/api/security/token", requireAuth(requireMutate(secSetToken)))
	mux.HandleFunc("/api/security/paircode", requireAuth(requireMutate(secRotateCode)))
	mux.HandleFunc("/api/security/token/reset", requireAuth(requireMutate(secResetToken)))
	mux.HandleFunc("/api/security/token/set", requireAuth(requireMutate(secSetTokenLocal)))
	mux.HandleFunc("/console", consolePage)
	mux.HandleFunc("/api/console/log", requireAuth(consoleLog))
	mux.HandleFunc("/api/console/restart-bridge", requireAuth(requireMutate(consoleRestartBridge)))
	mux.HandleFunc("/api/console/quit", requireAuth(requireMutate(consoleQuit)))
	mux.HandleFunc("/api/console/open-snowluma", requireAuth(requireMutate(consoleOpenSnowluma)))
	mux.HandleFunc("/api/console/settings", requireAuth(consoleSettingsHTTP))
	mux.HandleFunc("/api/console/ports", requireAuth(requireMutate(consoleSetPortsHTTP)))
	mux.HandleFunc("/api/sets", requireAuth(setsHTTP))
	mux.HandleFunc("/api/console/tunnel", requireAuth(tunnelStatusHTTP))
	mux.HandleFunc("/api/console/tunnel/start", requireAuth(requireMutate(tunnelStartHTTP)))
	mux.HandleFunc("/api/console/tunnel/stop", requireAuth(requireMutate(tunnelStopHTTP)))
	mux.HandleFunc("/api/console/qq", requireAuth(qqStatusHTTP))
	mux.HandleFunc("/api/console/qq/path", requireAuth(requireMutate(qqSetPathHTTP)))
	mux.HandleFunc("/api/console/qq/launch", requireAuth(requireMutate(qqLaunchHTTP)))
	mux.HandleFunc("/api/console/qq/browse", requireAuth(requireMutate(qqBrowseHTTP)))
	mux.HandleFunc("/api/security/ca", requireAuth(caStatusHTTP))
	mux.HandleFunc("/api/security/ca/install", requireAuth(requireMutate(caInstallHTTP)))
	mux.HandleFunc("/api/security/ca/remove", requireAuth(requireMutate(caRemoveHTTP)))
	mux.HandleFunc("/api/security/ca/dismiss", requireAuth(requireMutate(caDismissHTTP)))
	mux.HandleFunc("/api/bootstrap", requireAuth(bootstrapHTTP))
	mux.HandleFunc("/api/avatars", requireAuth(avatarsBatchHTTP))
	mux.HandleFunc("/onebot/api/", requireAuth(requireMutate(proxyAction)))
	mux.HandleFunc("/onebot/ws", requireAuth(relayWS))
	mux.HandleFunc("/avatar", requireAuth(avatarProxy))
	mux.HandleFunc("/media", requireAuth(mediaProxy))

	// 静态页面：未配对 → 跳配对页
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if _, d := identity(r); d == nil {
			http.Redirect(w, r, "/pair", http.StatusFound)
			return
		}
		st.ServeHTTP(w, r)
	})

	handler := guard(mux)

	// 仅本机回环的内部明文入口：专供隧道（cloudflared / localhost.run）回连；
	// 经 tunnelEntry 把来源伪造成非回环地址，避免隧道流量被当成“本机免配对”。
	go func() {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Printf("[tunnel] 内部入口启动失败: %v", err)
			return
		}
		tunnelPlainMu.Lock()
		tunnelPlainAddr = ln.Addr().String()
		tunnelPlainMu.Unlock()
		_ = http.Serve(ln, tunnelEntry(handler))
	}()

	// HTTP 只做跳转
	go func() {
		redirect := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host := r.Host
			if h, _, err := net.SplitHostPort(host); err == nil {
				host = h
			}
			if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
				host = "[" + host + "]"
			}
			target := "https://" + host + ":" + strconv.Itoa(cfg.HTTPSPort) + r.URL.RequestURI()
			http.Redirect(w, r, target, http.StatusPermanentRedirect)
		})
		srv := &http.Server{Addr: fmt.Sprintf("0.0.0.0:%d", cfg.Port), Handler: redirect, ReadHeaderTimeout: 10 * time.Second}
		log.Printf("[net] HTTP :%d 仅用于跳转 HTTPS", cfg.Port)
		_ = srv.ListenAndServe()
	}()

	srv := &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", cfg.HTTPSPort),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: serverCertificate},
	}
	ln, lerr := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", cfg.HTTPSPort))
	if lerr != nil {
		handleListenError(lerr)
		return
	}
	banner()
	startCAAsk()
	consoleURL := "https://127.0.0.1:" + fmt.Sprint(cfg.HTTPSPort) + "/console"
	go func() {
		if err := srv.ServeTLS(ln, certPath, keyPath); err != nil {
			msg := "QQWeb 已停止：" + err.Error()
			log.Println(msg)
			if interactive() {
				messageBox("QQWeb", msg, 0x10)
			}
		}
	}()
	if cfg.TunnelAuto {
		go func() {
			time.Sleep(2500 * time.Millisecond)
			_, _ = startTunnel()
		}()
	}
	if shouldRunGUI() {
		startGUI("https://127.0.0.1:" + fmt.Sprint(cfg.HTTPSPort) + "/")
		return
	}
	if ownConsole() && os.Getenv("QQWEB_NO_BROWSER") != "1" {
		openBrowser(consoleURL)
	}
	select {}
}

// 端口被占：先看是不是已经有一个 QQWeb 在跑；是就开浏览器到它的控制台
func handleListenError(err error) {
	url := "https://127.0.0.1:" + fmt.Sprint(cfg.HTTPSPort)
	if isQQWebRunning(cfg.HTTPSPort) {
		msg := "QQWeb 已经在运行：\n" + url + "/console"
		fmt.Println(msg)
		if interactive() {
			openBrowser(url + "/console")
			messageBox("QQWeb 已在运行", msg, 0x40)
		}
		os.Exit(0)
	}
	msg := "QQWeb 启动失败：端口 " + fmt.Sprint(cfg.HTTPSPort) + " 无法监听（可能被其它程序占用）。\n" + err.Error()
	fmt.Println(msg)
	if interactive() {
		messageBox("QQWeb 启动失败", msg, 0x10)
	}
	os.Exit(1)
}

func lanIPs() []string {
	var out []string
	ifaces, _ := net.Interfaces()
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				out = append(out, ipnet.IP.String())
			}
		}
	}
	return out
}

func lanIPv6s() []string {
	var out []string
	ifaces, _ := net.Interfaces()
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() != nil {
				continue
			}
			ip := ipn.IP
			if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsLoopback() || ip.IsUnspecified() {
				continue
			}
			out = append(out, ip.String())
		}
	}
	return out
}

func banner() {
	fmt.Println()
	fmt.Println("  QQWeb " + version + "   HTTPS=" + fmt.Sprint(cfg.HTTPSPort) + "   OneBot=" + cfg.OneBotHTTP)
	fmt.Println("  证书指纹(SHA-256): " + certFingerprint)
	fmt.Println("  本地根CA: " + filepath.Join(certDir(), "ca.crt") + "   指纹: " + caFingerprint)
	fmt.Println("  （把根CA装进系统信任一次，浏览器就不再提示不安全；手机可访问 https://<本机IP>:" + fmt.Sprint(cfg.HTTPSPort) + "/ca.crt 下载）")
	if code, ttl := currentPairCode(); code != "" {
		fmt.Println("  配对码: " + code + "   （" + fmt.Sprint(ttl) + " 秒内有效，一次性）")
	}
	for _, ip := range lanIPv6s() {
		fmt.Println("  公网IPv6: https://[" + ip + "]:" + fmt.Sprint(cfg.HTTPSPort))
	}
	for i, ip := range lanIPs() {
		fmt.Println("  局域网: https://" + ip + ":" + fmt.Sprint(cfg.HTTPSPort))
		if i == 0 {
			if q, err := qrcode.New("https://"+ip+":"+fmt.Sprint(cfg.HTTPSPort)+"/pair", qrcode.Medium); err == nil {
				fmt.Print(q.ToSmallString(false))
			}
		}
	}
	fmt.Println("  本机: https://127.0.0.1:" + fmt.Sprint(cfg.HTTPSPort) + "  （回环免配对）")
	fmt.Println("  控制台: https://127.0.0.1:" + fmt.Sprint(cfg.HTTPSPort) + "/console")
	fmt.Println()
}

func initLogFile() {
	dir := filepath.Join(exeDir(), "logs")
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.OpenFile(filepath.Join(dir, "qqweb.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	log.SetOutput(io.MultiWriter(f, os.Stderr))
}

func startCAAsk() {
	go func() {
		time.Sleep(1500 * time.Millisecond)
		maybePromptCA()
	}()
}

// 探测本机指定端口上是否已有 QQWeb 实例（忽略自签证书）
func isQQWebRunning(port int) bool {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	cl := &http.Client{Timeout: 1500 * time.Millisecond, Transport: tr}
	resp, err := cl.Get("https://127.0.0.1:" + fmt.Sprint(port) + "/healthz")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return false
	}
	var j map[string]any
	if json.NewDecoder(resp.Body).Decode(&j) != nil {
		return false
	}
	_, ok := j["version"]
	return ok
}
