package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	defaultPairTTL = 10 * time.Minute
	minPairTTL     = 60 * time.Second
	maxPairTTL     = 24 * time.Hour
	sessionTTL     = 7 * 24 * time.Hour // 滑动
	sessionIdle    = 72 * time.Hour     // 闲置失效
	pbkdf2Iter     = 210000
	cookieName     = "qqweb_sid"
)

type Device struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	UA        string   `json:"ua"`
	IP        string   `json:"ip"`
	Created   int64    `json:"created"`
	LastSeen  int64    `json:"lastSeen"`
	Scope     string   `json:"scope"`
	Local     bool     `json:"local"`
	Revoked   bool     `json:"revoked"`
	TokenHash string   `json:"tokenHash,omitempty"`
	FP        string   `json:"fp,omitempty"`
	FPAlt     []string `json:"fpAlt,omitempty"`
}

type Session struct {
	Hash     string `json:"hash"`
	DeviceID string `json:"deviceId"`
	Created  int64  `json:"created"`
	LastSeen int64  `json:"lastSeen"`
	Expires  int64  `json:"expires"`
	IP       string `json:"ip"`
}

type PairReq struct {
	ID       string `json:"id"`
	Code     string `json:"-"`
	Name     string `json:"name"`
	UA       string `json:"ua"`
	IP       string `json:"ip"`
	Created  int64  `json:"created"`
	Status   string `json:"status"` // pending / approved / rejected
	DeviceID string `json:"deviceId,omitempty"`
	SID      string `json:"-"`
	DTok     string `json:"-"`
	FP       string `json:"-"`
	FPLegacy string `json:"-"`
}

var (
	authMu     sync.Mutex
	devices    []Device
	sessions   []Session
	pairReqs   = map[string]*PairReq{}
	pairCode   string
	pairExpire time.Time
	dataDir    string
)

func initAuth() {
	exe, _ := os.Executable()
	dataDir = filepath.Join(filepath.Dir(exe), "data")
	_ = os.MkdirAll(dataDir, 0o700)
	loadJSON(filepath.Join(dataDir, "devices.json"), &devices)
	loadJSON(filepath.Join(dataDir, "sessions.json"), &sessions)
	// 本机（回环）视为已配对的主机设备
	local := findLocalDevice()
	if local == nil {
		d := Device{ID: randID(8), Name: "本机（回环）", UA: "loopback", IP: "127.0.0.1", Created: time.Now().Unix(), LastSeen: time.Now().Unix(), Scope: "full", Local: true}
		devices = append(devices, d)
		saveDevices()
	}
	ensureAccessToken()
	rotatePairCode(defaultPairTTL)
	go func() {
		for {
			time.Sleep(time.Hour)
			authMu.Lock()
			pruneSessions()
			authMu.Unlock()
		}
	}()
}

func findLocalDevice() *Device {
	for i := range devices {
		if devices[i].Local {
			return &devices[i]
		}
	}
	return nil
}

func loadJSON(p string, v any) {
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, v)
	}
}
func saveJSON(p string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	tmp := p + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, p)
	}
}
func saveDevices()  { saveJSON(filepath.Join(dataDir, "devices.json"), devices) }
func saveSessions() { saveJSON(filepath.Join(dataDir, "sessions.json"), sessions) }

func randID(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

/* ---------------- 访问令牌（第二因素） ---------------- */
func ensureAccessToken() {
	if cfg.TokenHash != "" && cfg.TokenSalt != "" {
		return
	}
	tok := "qqw-" + randID(4) + "-" + randID(4) + "-" + randID(4)
	salt := randID(16)
	sum, err := pbkdf2.Key(sha256.New, tok, []byte(salt), pbkdf2Iter, 32)
	if err != nil {
		log.Fatalf("pbkdf2: %v", err)
	}
	cfg.TokenSalt = salt
	cfg.TokenHash = hex.EncodeToString(sum)
	saveConfig()
	fmt.Println()
	fmt.Println("  ================ 访问令牌（只显示这一次） ================")
	fmt.Println("    " + tok)
	fmt.Println("    配对新设备时需要输入它；丢了就在本机设置里重置。")
	fmt.Println("  ========================================================")
	fmt.Println()
}

func verifyAccessToken(tok string) bool {
	if tok == "" || cfg.TokenHash == "" {
		return false
	}
	sum, err := pbkdf2.Key(sha256.New, tok, []byte(cfg.TokenSalt), pbkdf2Iter, 32)
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(cfg.TokenHash)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(sum, want) == 1
}

/* ---------------- 配对码 ---------------- */
func rotatePairCode(ttl time.Duration) {
	if ttl < minPairTTL {
		ttl = minPairTTL
	}
	if ttl > maxPairTTL {
		ttl = maxPairTTL
	}
	authMu.Lock()
	defer authMu.Unlock()
	pairCode = fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	pairExpire = time.Now().Add(ttl)
	_ = os.WriteFile(filepath.Join(dataDir, "pair-code.txt"), []byte(pairCode+"\x0a"), 0o600)
}

func currentPairCode() (string, int) {
	authMu.Lock()
	defer authMu.Unlock()
	if time.Now().After(pairExpire) {
		return "", 0
	}
	return pairCode, int(time.Until(pairExpire).Seconds())
}

func addFPAltLocked(d *Device, fp string) {
	fp = strings.TrimSpace(fp)
	if fp == "" || fp == d.FP {
		return
	}
	for _, a := range d.FPAlt {
		if a == fp {
			return
		}
	}
	d.FPAlt = append(d.FPAlt, fp)
	if len(d.FPAlt) > 4 {
		d.FPAlt = d.FPAlt[len(d.FPAlt)-4:]
	}
}

// upgradeDeviceFPLocked 把新指纹升为当前指纹，并保留旧指纹/旧算法指纹作为别名；
// 这样升级后老版本配对记录还能命中一次，随后自动迁移到 v2。
func upgradeDeviceFPLocked(d *Device, fp, fpLegacy string) {
	fp = strings.TrimSpace(fp)
	fpLegacy = strings.TrimSpace(fpLegacy)
	if fp == "" {
		// 只有旧算法指纹请求时只登记为别名，不能把已升级的 v2 指纹降级。
		if d.FP == "" {
			d.FP = fpLegacy
		} else {
			addFPAltLocked(d, fpLegacy)
		}
		return
	}
	if d.FP != fp {
		old := d.FP
		d.FP = fp
		addFPAltLocked(d, old)
	}
	addFPAltLocked(d, fpLegacy)
}

func deviceHasFPLocked(d *Device, fps ...string) bool {
	for _, fp := range fps {
		fp = strings.TrimSpace(fp)
		if fp == "" {
			continue
		}
		if d.FP == fp {
			return true
		}
		for _, a := range d.FPAlt {
			if a == fp {
				return true
			}
		}
	}
	return false
}

func findDeviceByFPLocked(fps ...string) *Device {
	for i := range devices {
		d := &devices[i]
		if d.Local || d.Revoked {
			continue
		}
		if deviceHasFPLocked(d, fps...) {
			return d
		}
	}
	return nil
}

func createPairReq(code, token, name, ua, ip, fp, fpLegacy string) (*PairReq, error) {
	authMu.Lock()
	defer authMu.Unlock()
	// 机器指纹命中已批准设备：直接复用该设备并建会话，不用主机再批准（也不需要配对码/令牌）
	if d := findDeviceByFPLocked(fp, fpLegacy); d != nil {
		dtok := randID(32)
		d.TokenHash = hashSID(dtok)
		if name != "" {
			d.Name = clip(name, 40)
		}
		d.UA = clip(ua, 120)
		d.IP = ip
		d.LastSeen = time.Now().Unix()
		upgradeDeviceFPLocked(d, fp, fpLegacy)
		saveDevices()
		sid := newSessionLocked(d.ID, ip)
		req := &PairReq{ID: randID(8), Name: d.Name, UA: d.UA, IP: ip, Created: time.Now().Unix(), Status: "approved", DeviceID: d.ID, SID: sid, DTok: dtok, FP: d.FP, FPLegacy: fpLegacy}
		pairReqs[req.ID] = req
		return req, nil
	}
	codeOK := code != "" && !time.Now().After(pairExpire) && code == pairCode
	tokenOK := token != "" && verifyAccessToken(token)
	if !codeOK && !tokenOK {
		if code == "" && token == "" {
			return nil, errors.New("配对码和访问令牌任填一个")
		}
		if code != "" && !tokenOK {
			return nil, errors.New("配对码或访问令牌不正确")
		}
		return nil, errors.New("访问令牌不正确")
	}
	// 配对码一次性：用过就作废
	if codeOK {
		pairExpire = time.Now().Add(-time.Second)
	}
	req := &PairReq{ID: randID(8), Name: clip(name, 40), UA: clip(ua, 120), IP: ip, Created: time.Now().Unix(), Status: "pending", FP: fp, FPLegacy: fpLegacy}
	pairReqs[req.ID] = req
	return req, nil
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func approvePair(id string) (*PairReq, error) {
	authMu.Lock()
	defer authMu.Unlock()
	req, ok := pairReqs[id]
	if !ok || req.Status != "pending" {
		return nil, errors.New("配对请求不存在或已处理")
	}
	dtok := randID(32)
	// 同一指纹已经有活动设备时，直接复用，避免并发/多浏览器产生重复设备。
	if d := findDeviceByFPLocked(req.FP, req.FPLegacy); d != nil {
		d.Name = req.Name
		d.UA = req.UA
		d.IP = req.IP
		d.LastSeen = time.Now().Unix()
		d.TokenHash = hashSID(dtok)
		upgradeDeviceFPLocked(d, req.FP, req.FPLegacy)
		saveDevices()
		req.DTok = dtok
		req.SID = newSessionLocked(d.ID, req.IP)
		req.Status = "approved"
		req.DeviceID = d.ID
		return req, nil
	}
	d := Device{ID: randID(8), Name: req.Name, UA: req.UA, IP: req.IP, Created: time.Now().Unix(), LastSeen: time.Now().Unix(), Scope: "full", TokenHash: hashSID(dtok), FP: req.FP}
	if d.FP == "" {
		d.FP = req.FPLegacy
	}
	if req.FPLegacy != "" && req.FPLegacy != d.FP {
		d.FPAlt = append(d.FPAlt, req.FPLegacy)
	}
	devices = append(devices, d)
	saveDevices()
	req.DTok = dtok
	sid := newSessionLocked(d.ID, req.IP)
	req.Status = "approved"
	req.DeviceID = d.ID
	req.SID = sid
	return req, nil
}

func rejectPair(id string) {
	authMu.Lock()
	defer authMu.Unlock()
	if req, ok := pairReqs[id]; ok {
		req.Status = "rejected"
		delete(pairReqs, id)
	}
}

/* ---------------- 会话 ---------------- */
func hashSID(sid string) string {
	sum := sha256.Sum256([]byte(sid))
	return hex.EncodeToString(sum[:])
}

func newSessionLocked(deviceID, ip string) string {
	sid := randID(32)
	now := time.Now()
	sessions = append(sessions, Session{
		Hash: hashSID(sid), DeviceID: deviceID, Created: now.Unix(),
		LastSeen: now.Unix(), Expires: now.Add(sessionTTL).Unix(), IP: ip,
	})
	saveSessions()
	return sid
}

func pruneSessions() {
	now := time.Now().Unix()
	keep := sessions[:0]
	for _, s := range sessions {
		if s.Expires > now && now-s.LastSeen < int64(sessionIdle.Seconds()) {
			keep = append(keep, s)
		}
	}
	sessions = keep
	saveSessions()
}

func findSession(sid string) (*Session, *Device) {
	if sid == "" {
		return nil, nil
	}
	h := hashSID(sid)
	now := time.Now().Unix()
	for i := range sessions {
		s := &sessions[i]
		if s.Hash != h {
			continue
		}
		if s.Expires < now || now-s.LastSeen > int64(sessionIdle.Seconds()) {
			return nil, nil
		}
		for j := range devices {
			if devices[j].ID == s.DeviceID && !devices[j].Revoked {
				// 滑动续期
				s.LastSeen = now
				s.Expires = time.Now().Add(sessionTTL).Unix()
				devices[j].LastSeen = now
				return s, &devices[j]
			}
		}
		return nil, nil
	}
	return nil, nil
}

func setSessionCookie(w http.ResponseWriter, sid string) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: sid, Path: "/", HttpOnly: true, Secure: true,
		SameSite: http.SameSiteStrictMode, MaxAge: int(sessionTTL.Seconds()),
	})
}

func revokeSession(hash string) {
	authMu.Lock()
	defer authMu.Unlock()
	keep := sessions[:0]
	for _, s := range sessions {
		if s.Hash != hash {
			keep = append(keep, s)
		}
	}
	sessions = keep
	saveSessions()
}

func revokeDevice(id string) {
	authMu.Lock()
	defer authMu.Unlock()
	for i := range devices {
		if devices[i].ID == id {
			devices[i].Revoked = true
		}
	}
	keep := sessions[:0]
	for _, s := range sessions {
		if s.DeviceID != id {
			keep = append(keep, s)
		}
	}
	sessions = keep
	saveDevices()
	saveSessions()
}

func logoutAll(exceptDevice string) {
	authMu.Lock()
	defer authMu.Unlock()
	keep := sessions[:0]
	for _, s := range sessions {
		if exceptDevice != "" && s.DeviceID == exceptDevice {
			keep = append(keep, s)
			continue
		}
		if d := deviceByIDLocked(s.DeviceID); d != nil && d.Local {
			keep = append(keep, s)
		}
	}
	sessions = keep
	saveSessions()
}

func deviceByIDLocked(id string) *Device {
	for i := range devices {
		if devices[i].ID == id {
			return &devices[i]
		}
	}
	return nil
}

/* ---------------- 中间件 ---------------- */
func isLoopback(ip string) bool {
	return ip == "127.0.0.1" || ip == "::1" || strings.HasPrefix(ip, "127.")
}

func clientIP(r *http.Request) string {
	host := r.RemoteAddr
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if host == "::1" {
		return "127.0.0.1"
	}
	return host
}

func pbkdf2Key(tok, salt string) (string, error) {
	sum, err := pbkdf2.Key(sha256.New, tok, []byte(salt), pbkdf2Iter, 32)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sum), nil
}

// 当前请求的身份：回环=本机设备（免配对），远程=必须有效会话
func identity(r *http.Request) (*Session, *Device) {
	ip := clientIP(r)
	if isLoopback(ip) {
		if d := findLocalDevice(); d != nil && !d.Revoked {
			return nil, d
		}
	}
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}
	return findSession(c.Value)
}

func requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, d := identity(r)
		if d == nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status":"failed","retcode":401,"message":"未配对或会话已失效"}`))
			return
		}
		next(w, r)
	}
}

func requireMutate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !sameOriginOK(r) {
			http.Error(w, "cross-site request blocked", http.StatusForbidden)
			return
		}
		if r.Header.Get("X-QQWeb") != "1" {
			http.Error(w, "missing X-QQWeb header", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func sameOriginOK(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		// 非浏览器客户端（curl）不带 Origin，允许（仍需令牌/cookie）
		return true
	}
	o := strings.TrimSuffix(origin, "/")
	return o == "https://"+r.Host || o == "http://"+r.Host
}

/* ---------------- 安全信息 ---------------- */
func securityInfo(w http.ResponseWriter, r *http.Request) {
	code, ttl := currentPairCode()
	authMu.Lock()
	var pend []map[string]any
	for _, p := range pairReqs {
		if p.Status == "pending" {
			pend = append(pend, map[string]any{"id": p.ID, "name": p.Name, "ua": p.UA, "ip": p.IP, "created": p.Created})
		}
	}
	var devs []Device
	for _, d := range devices {
		if d.Revoked {
			continue
		}
		devs = append(devs, d)
	}
	nsess := len(sessions)
	authMu.Unlock()
	sort.Slice(devs, func(i, j int) bool { return devs[i].Created > devs[j].Created })
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprintf(w, `{"pairCode":%q,"pairTtl":%d,"pending":%s,"devices":%s,"sessions":%d,"certFp":%q,"audit":%s,"managed":%s}`,
		code, ttl, jsonStr(pend), jsonStr(devs), nsess, certFingerprint, jsonStr(tailAudit(30)), jsonStr(managedStatus()))
}

func jsonStr(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func auditTailJSON() string { return jsonStr(tailAudit(50)) }
