package main

import (
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

/* ---------------- 审计 ---------------- */
type AuditEntry struct {
	Time   int64  `json:"t"`
	Event  string `json:"e"`
	Detail string `json:"d,omitempty"`
	IP     string `json:"ip,omitempty"`
	Device string `json:"dev,omitempty"`
}

var auditMu sync.Mutex

func audit(event, detail, ip, device string) {
	auditMu.Lock()
	defer auditMu.Unlock()
	e := AuditEntry{Time: time.Now().Unix(), Event: event, Detail: detail, IP: ip, Device: device}
	b, _ := json.Marshal(e)
	f, err := os.OpenFile(filepath.Join(dataDir, "audit.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, 0x0a))
}

func tailAudit(n int) []AuditEntry {
	p := filepath.Join(dataDir, "audit.jsonl")
	b, err := os.ReadFile(p)
	if err != nil {
		return []AuditEntry{}
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\x0a")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	out := make([]AuditEntry, 0, len(lines))
	for i := len(lines) - 1; i >= 0; i-- {
		var e AuditEntry
		if json.Unmarshal([]byte(lines[i]), &e) == nil {
			out = append(out, e)
		}
	}
	return out
}

/* ---------------- Host 白名单（挡 DNS rebinding） ---------------- */
func hostAllowed(r *http.Request) bool {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	if cfg.Domain != "" && host == strings.ToLower(cfg.Domain) {
		return true
	}
	for _, ip := range lanIPs() {
		if host == ip {
			return true
		}
	}
	for _, ip := range lanIPv6s() {
		if host == strings.ToLower(ip) {
			return true
		}
	}
	return false
}

/* ---------------- 限速（按 IP 令牌桶） ---------------- */
type bucket struct {
	tokens float64
	last   time.Time
	fails  int
	lock   time.Time
}

var (
	rlMu      sync.Mutex
	rlBuckets = map[string]*bucket{}
)

func allow(ip string, capacity, refillPerSec float64) bool {
	rlMu.Lock()
	defer rlMu.Unlock()
	b, ok := rlBuckets[ip]
	if !ok {
		b = &bucket{tokens: capacity, last: time.Now()}
		rlBuckets[ip] = b
	}
	now := time.Now()
	if !b.lock.IsZero() && now.Before(b.lock) {
		return false
	}
	b.tokens += now.Sub(b.last).Seconds() * refillPerSec
	if b.tokens > capacity {
		b.tokens = capacity
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func noteFailure(ip string) {
	rlMu.Lock()
	defer rlMu.Unlock()
	b, ok := rlBuckets[ip]
	if !ok {
		b = &bucket{tokens: 5, last: time.Now()}
		rlBuckets[ip] = b
	}
	b.fails++
	if b.fails >= 10 {
		b.lock = time.Now().Add(10 * time.Minute)
		b.fails = 0
		log.Printf("[sec] %s 连续失败，锁定 10 分钟", ip)
	}
}

func resetFailure(ip string) {
	rlMu.Lock()
	defer rlMu.Unlock()
	if b, ok := rlBuckets[ip]; ok {
		b.fails = 0
		b.lock = time.Time{}
	}
}

/* ---------------- 安全响应头 ---------------- */
func securityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Content-Security-Policy",
		"default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; "+
			"style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self' ws: wss:; "+
			"frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	h.Set("Permissions-Policy", "geolocation=(), camera=(), microphone=(), payment=()")
}

func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostAllowed(r) {
			http.Error(w, "bad host", http.StatusMisdirectedRequest)
			return
		}
		ip := clientIP(r)
		p := r.URL.Path
		// 回环=本机信任设备，不限速；静态资源/媒体/头像不限速；只对远程的 API/OneBot/配对入口限速
		if ip != "127.0.0.1" && ip != "::1" {
			limited := strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/onebot/") || p == "/pair"
			if limited && !allow(ip, 300, 10) {
				if strings.HasPrefix(p, "/onebot/") || strings.HasPrefix(p, "/api/") {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					w.WriteHeader(http.StatusTooManyRequests)
					_, _ = io.WriteString(w, "{\"status\":\"failed\",\"retcode\":429,\"message\":\"请求过于频繁，请稍后再试\"}")
				} else {
					http.Error(w, "too many requests", http.StatusTooManyRequests)
				}
				return
			}
		}
		securityHeaders(w)
		next.ServeHTTP(w, r)
	})
}