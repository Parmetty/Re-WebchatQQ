package main

import (
	"crypto/ecdsa"
	"crypto/tls"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"log"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var certFingerprint string
var caFingerprint string
var caFilePath string

func fp(der []byte) string {
	sum := sha256.Sum256(der)
	s := hex.EncodeToString(sum[:])
	parts := make([]string, 0, 16)
	for i := 0; i+2 <= len(s) && len(parts) < 16; i += 2 {
		parts = append(parts, s[i:i+2])
	}
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ":"
		}
		out += p
	}
	return out
}

func certDir() string {
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "certs")
}

func sanValues() ([]string, []net.IP) {
	hostname, _ := os.Hostname()
	dns := []string{"localhost", hostname}
	ips := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	for _, s := range lanIPs() {
		if p := net.ParseIP(s); p != nil {
			ips = append(ips, p)
		}
	}
	for _, s := range lanIPv6s() {
		if p := net.ParseIP(s); p != nil {
			ips = append(ips, p)
		}
	}
	if cfg.Domain != "" {
		dns = append(dns, cfg.Domain)
	}
	return dns, ips
}

func leafCovers(c *x509.Certificate) bool {
	dns, ips := sanValues()
	have := map[string]bool{}
	for _, d := range c.DNSNames {
		have["d:"+d] = true
	}
	for _, ip := range c.IPAddresses {
		have["i:"+ip.String()] = true
	}
	for _, d := range dns {
		if !have["d:"+d] {
			return false
		}
	}
	for _, ip := range ips {
		if !have["i:"+ip.String()] {
			return false
		}
	}
	return true
}

func writePEM(path, typ string, der []byte) {
	_ = os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}), 0o600)
}

// ensureCert 生成本地根 CA（certs/ca.crt + ca.key）与由它签发的服务器叶子证书（cert.pem/key.pem）。
// 根 CA 只需在每台设备（Windows 证书存储 / 手机系统 CA）信任一次，之后浏览器不再报「不安全」。
func ensureCert() (string, string) {
	dir := certDir()
	_ = os.MkdirAll(dir, 0o700)
	caCertPath := filepath.Join(dir, "ca.crt")
	caKeyPath := filepath.Join(dir, "ca.key")
	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")
	caFilePath = caCertPath

	// 1) 根 CA
	var caCert *x509.Certificate
	var caKey *ecdsa.PrivateKey
	if cb, err := os.ReadFile(caCertPath); err == nil {
		if blk, _ := pem.Decode(cb); blk != nil {
			caCert, _ = x509.ParseCertificate(blk.Bytes)
		}
	}
	if kb, err := os.ReadFile(caKeyPath); err == nil {
		if blk, _ := pem.Decode(kb); blk != nil {
			caKey, _ = x509.ParseECPrivateKey(blk.Bytes)
		}
	}
	if caCert == nil || caKey == nil || time.Now().After(caCert.NotAfter.Add(-365*24*time.Hour)) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			log.Fatalf("gen CA key: %v", err)
		}
		serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		tmpl := &x509.Certificate{
			SerialNumber:          serial,
			Subject:               pkix.Name{CommonName: "QQWeb Local CA", Organization: []string{"QQWeb"}},
			NotBefore:             time.Now().Add(-time.Hour),
			NotAfter:              time.Now().AddDate(10, 0, 0),
			KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
			BasicConstraintsValid: true,
			IsCA:                  true,
			MaxPathLen:            0,
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
		if err != nil {
			log.Fatalf("create CA cert: %v", err)
		}
		writePEM(caCertPath, "CERTIFICATE", der)
		kb, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			log.Fatalf("marshal CA key: %v", err)
		}
		writePEM(caKeyPath, "EC PRIVATE KEY", kb)
		caCert, _ = x509.ParseCertificate(der)
		caKey = key
		log.Printf("[tls] 已生成本地根 CA: %s", caCertPath)
	}
	caFingerprint = fp(caCert.Raw)

	// 2) 叶子证书：有效期 365 天，SAN 覆盖所有当前网卡 IP；不足 30 天或 IP 变化则重签
	need := true
	if cb, err := os.ReadFile(certPath); err == nil {
		if blk, _ := pem.Decode(cb); blk != nil {
			if lc, err := x509.ParseCertificate(blk.Bytes); err == nil {
				if time.Now().Before(lc.NotAfter.Add(-30*24*time.Hour)) && time.Now().After(lc.NotBefore) &&
					leafCovers(lc) && lc.CheckSignatureFrom(caCert) == nil {
					need = false
					certFingerprint = fp(lc.Raw)
				}
			}
		}
	}
	if need {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			log.Fatalf("gen leaf key: %v", err)
		}
		serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		dns, ips := sanValues()
		tmpl := &x509.Certificate{
			SerialNumber:          serial,
			Subject:               pkix.Name{CommonName: "QQWeb", Organization: []string{"QQWeb"}},
			NotBefore:             time.Now().Add(-time.Hour),
			NotAfter:              time.Now().Add(365 * 24 * time.Hour),
			KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
			ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			BasicConstraintsValid: true,
			DNSNames:              dns,
			IPAddresses:           ips,
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &key.PublicKey, caKey)
		if err != nil {
			log.Fatalf("create leaf cert: %v", err)
		}
		writePEM(certPath, "CERTIFICATE", der)
		kb, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			log.Fatalf("marshal leaf key: %v", err)
		}
		writePEM(keyPath, "EC PRIVATE KEY", kb)
		certFingerprint = fp(der)
		log.Printf("[tls] 已签发服务器证书 SAN=%v %v", dns, ips)
	}
	return certPath, keyPath
}

var (
	certCacheMu  sync.Mutex
	certCache    *tls.Certificate
	certCacheMod time.Time
)

// TLS 握手时按需重读证书（域名/地址变化后 ensureCert 重签，不需要重启进程）
func serverCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	certPath := filepath.Join(certDir(), "cert.pem")
	keyPath := filepath.Join(certDir(), "key.pem")
	st, err := os.Stat(certPath)
	if err != nil {
		return nil, err
	}
	certCacheMu.Lock()
	defer certCacheMu.Unlock()
	if certCache == nil || !st.ModTime().Equal(certCacheMod) {
		c, err := tls.LoadX509KeyPair(certPath, keyPath)
		if err != nil {
			return nil, err
		}
		certCache = &c
		certCacheMod = st.ModTime()
	}
	return certCache, nil
}
