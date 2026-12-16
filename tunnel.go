package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

var (
	tunnelPlainMu   sync.RWMutex
	tunnelPlainAddr string
)

// 经隧道进来的请求：把 RemoteAddr 改成非回环的公网地址，防止 identity() 把隧道流量当本机信任设备
func tunnelEntry(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))
		if ip == "" {
			xff := r.Header.Get("X-Forwarded-For")
			if xff != "" {
				ip = strings.TrimSpace(strings.Split(xff, ",")[0])
			}
		}
		if parsed := net.ParseIP(ip); parsed == nil || parsed.IsLoopback() {
			ip = "198.18.0.2" // RFC2544 保留段，仅用于标记“非本机隧道流量”
		}
		r2 := r.Clone(r.Context())
		r2.RemoteAddr = net.JoinHostPort(ip, "12345")
		next.ServeHTTP(w, r2)
	})
}

type tunnelHolder struct {
	mu         sync.Mutex
	cmd        *exec.Cmd
	url        string
	provider   string
	errText    string
	prevDomain string
}

var tunnel tunnelHolder

var (
	cfURLRe  = regexp.MustCompile(`https://[a-z0-9-]+.trycloudflare.com`)
	lhrURLRe = regexp.MustCompile(`https://[a-z0-9-]+(?:.[a-z0-9-]+)*.lhr.life`)
)

func findCloudflared() string {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	for _, c := range []string{filepath.Join(dir, "cloudflared.exe"), filepath.Join(dir, "runtime", "cloudflared.exe")} {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	if p, err := exec.LookPath("cloudflared"); err == nil {
		return p
	}
	return ""
}

func findSSH() string {
	if p, err := exec.LookPath("ssh"); err == nil {
		return p
	}
	p := `C:WindowsSystem32OpenSSHssh.exe`
	if st, err := os.Stat(p); err == nil && !st.IsDir() {
		return p
	}
	return ""
}

func plainTunnelAddr() string {
	tunnelPlainMu.RLock()
	defer tunnelPlainMu.RUnlock()
	return tunnelPlainAddr
}

type tunnelStatusInfo struct {
	Running  bool   `json:"running"`
	URL      string `json:"url"`
	Provider string `json:"provider,omitempty"`
	Error    string `json:"error,omitempty"`
	QR       string `json:"qr,omitempty"`
}

func getTunnelInfo() tunnelStatusInfo {
	tunnel.mu.Lock()
	info := tunnelStatusInfo{Running: tunnel.cmd != nil, URL: tunnel.url, Provider: tunnel.provider, Error: tunnel.errText}
	tunnel.mu.Unlock()
	if info.URL != "" {
		if png, err := qrcode.Encode(info.URL+"/pair", qrcode.Medium, 220); err == nil {
			info.QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
		}
	}
	return info
}

func tunnelStatusHTTP(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, getTunnelInfo())
}

func tunnelStartHTTP(w http.ResponseWriter, r *http.Request) {
	_, d := identity(r)
	if d == nil || !d.Local {
		writeJSON(w, http.StatusForbidden, map[string]any{"status": "failed", "message": "仅本机可操作"})
		return
	}
	url, err := startTunnel()
	if err != nil {
		writeJSON(w, 200, map[string]any{"status": "failed", "message": err.Error()})
		return
	}
	cfg.TunnelAuto = true
	saveConfig()
	audit("tunnel_start", url, clientIP(r), "")
	writeJSON(w, 200, map[string]any{"status": "ok", "url": url})
}

func tunnelStopHTTP(w http.ResponseWriter, r *http.Request) {
	_, d := identity(r)
	if d == nil || !d.Local {
		writeJSON(w, http.StatusForbidden, map[string]any{"status": "failed", "message": "仅本机可操作"})
		return
	}
	cfg.TunnelAuto = false
	saveConfig()
	stopTunnel()
	audit("tunnel_stop", "", clientIP(r), "")
	writeJSON(w, 200, map[string]any{"status": "ok"})
}

type launched struct {
	url    string
	cmd    *exec.Cmd
	exited chan struct{}
}

// 启一个隧道进程并等它打印出公网 URL
func launchProvider(bin string, args []string, re *regexp.Regexp, wait time.Duration, logName, provider string) (*launched, error) {
	logPath := filepath.Join(exeDir(), "logs", logName)
	_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
	logf, _ := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	cmd := hideCmd(exec.Command(bin, args...))
	cmd.Dir = exeDir()
	outPipe, _ := cmd.StdoutPipe()
	errPipe, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动 %s 失败: %v", provider, err)
	}
	urlCh := make(chan string, 2)
	scan := func(rd io.Reader) {
		sc := bufio.NewScanner(rd)
		sc.Buffer(make([]byte, 64*1024), 1<<20)
		for sc.Scan() {
			line := sc.Text()
			clean := strings.TrimSpace(strings.Map(func(r rune) rune {
				if r < 32 {
					return -1
				}
				return r
			}, line))
			if logf != nil && clean != "" {
				_, _ = logf.WriteString(time.Now().Format("2006-01-02 15:04:05 ") + clean + "\n")
			}
			if m := re.FindString(line); m != "" {
				select {
				case urlCh <- m:
				default:
				}
			}
		}
	}
	go scan(outPipe)
	go scan(errPipe)
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	select {
	case url := <-urlCh:
		return &launched{url: url, cmd: cmd, exited: exited}, nil
	case <-exited:
		return nil, fmt.Errorf("%s 退出且未返回地址（详见 logs/%s）", provider, logName)
	case <-time.After(wait):
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("%s 在 %v 内未返回地址（详见 logs/%s）", provider, wait, logName)
	}
}

func applyTunnelDomain(url string) string {
	host := strings.TrimPrefix(url, "https://")
	if i := strings.Index(host, "/"); i >= 0 {
		host = host[:i]
	}
	tunnel.mu.Lock()
	tunnel.prevDomain = cfg.Domain
	tunnel.mu.Unlock()
	cfg.Domain = host
	saveConfig()
	ensureCert()
	return host
}

func finishTunnel(l *launched, provider string) string {
	url := l.url
	applyTunnelDomain(url)
	tunnel.mu.Lock()
	tunnel.cmd = l.cmd
	tunnel.url = url
	tunnel.provider = provider
	tunnel.errText = ""
	tunnel.mu.Unlock()
	go func() {
		<-l.exited
		tunnel.mu.Lock()
		wasOurs := tunnel.cmd == l.cmd
		if wasOurs {
			tunnel.cmd = nil
			tunnel.url = ""
			tunnel.provider = ""
		}
		prev := tunnel.prevDomain
		tunnel.mu.Unlock()
		if wasOurs {
			cfg.Domain = prev
			saveConfig()
			ensureCert()
		}
	}()
	return url
}

func startTunnel() (string, error) {
	tunnel.mu.Lock()
	if tunnel.cmd != nil && tunnel.url != "" {
		u := tunnel.url
		tunnel.mu.Unlock()
		return u, nil
	}
	tunnel.mu.Unlock()
	addr := plainTunnelAddr()
	if addr == "" {
		return "", fmt.Errorf("内部隧道入口尚未就绪，请稍后再试")
	}
	var errs []string
	// ① Cloudflare quick tunnel（无账号）
	if bin := findCloudflared(); bin != "" {
		if l, err := launchProvider(bin, []string{"tunnel", "--no-autoupdate", "--url", "http://" + addr}, cfURLRe, 20*time.Second, "cloudflared.log", "cloudflare"); err == nil {
			return finishTunnel(l, "cloudflare"), nil
		} else {
			errs = append(errs, "cloudflare: "+err.Error())
		}
	} else {
		errs = append(errs, "cloudflare: 未找到 cloudflared.exe")
	}
	// ② localhost.run（无账号，经 SSH）
	if ssh := findSSH(); ssh != "" {
		kh := filepath.Join(exeDir(), "logs", "known_hosts_lhr")
		args := []string{"-T", "-o", "StrictHostKeyChecking=accept-new", "-o", "UserKnownHostsFile=" + kh,
			"-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=30",
			"-R", "80:" + addr, "nokey@localhost.run"}
		if l, err := launchProvider(ssh, args, lhrURLRe, 25*time.Second, "localhost.run.log", "localhost.run"); err == nil {
			return finishTunnel(l, "localhost.run"), nil
		} else {
			errs = append(errs, "localhost.run: "+err.Error())
		}
	} else {
		errs = append(errs, "localhost.run: 未找到 ssh.exe")
	}
	msg := strings.Join(errs, "；")
	tunnel.mu.Lock()
	tunnel.errText = msg
	tunnel.mu.Unlock()
	return "", fmt.Errorf("%s", msg)
}

func stopTunnel() {
	tunnel.mu.Lock()
	cmd := tunnel.cmd
	tunnel.cmd = nil
	tunnel.url = ""
	tunnel.provider = ""
	prev := tunnel.prevDomain
	tunnel.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	cfg.Domain = prev
	saveConfig()
	ensureCert()
}