package main

import (
	"bufio"
	"crypto/sha1"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

// 本地 CA 的信任管理：只操作「当前用户」的受信任根（HKCU），不碰本机存储。
// 安装/删除都只在用户明确点「安装」或回车确认后执行。

func caThumbprint() string {
	if caFilePath == "" {
		return ""
	}
	b, err := os.ReadFile(caFilePath)
	if err != nil {
		return ""
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return ""
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		return ""
	}
	sum := sha1.Sum(c.Raw)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func caInstalled() bool {
	return caInstalledOS(caThumbprint())
}

func installCA() error {
	if caInstalled() {
		return nil
	}
	out, err := hideCmd(exec.Command("certutil", "-user", "-addstore", "-f", "Root", caFilePath)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("certutil: %v %s", err, string(out))
	}
	if !caInstalled() {
		return fmt.Errorf("安装后仍未在受信任根中检测到")
	}
	return nil
}

func uninstallCA() error {
	tp := caThumbprint()
	if tp == "" || !caInstalled() {
		return nil
	}
	out, err := hideCmd(exec.Command("certutil", "-user", "-delstore", "Root", tp)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("certutil: %v %s", err, string(out))
	}
	return nil
}

func isLocalReq(r *http.Request) bool {
	_, d := identity(r)
	return d != nil && d.Local
}

func caStatusHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"installed": caInstalled(), "thumbprint": caThumbprint(),
		"promptDone": cfg.CAPromptDone, "path": caFilePath,
	})
}

func caInstallHTTP(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "仅本机可操作", http.StatusForbidden)
		return
	}
	if err := installCA(); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "{\"status\":\"failed\",\"message\":%q}", err.Error())
		return
	}
	audit("ca_install", "", clientIP(r), "")
	fmt.Fprint(w, "{\"status\":\"ok\",\"installed\":true}")
}

func caRemoveHTTP(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "仅本机可操作", http.StatusForbidden)
		return
	}
	if err := uninstallCA(); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "{\"status\":\"failed\",\"message\":%q}", err.Error())
		return
	}
	audit("ca_remove", "", clientIP(r), "")
	fmt.Fprint(w, "{\"status\":\"ok\",\"installed\":false}")
}

func caDismissHTTP(w http.ResponseWriter, r *http.Request) {
	cfg.CAPromptDone = true
	saveConfig()
	fmt.Fprint(w, "{\"status\":\"ok\"}")
}

// 首次启动（控制台为交互终端时）问一次；非交互环境（后台任务/管道）跳过，由网页首次打开时询问。
func maybePromptCA() {
	if cfg.CAPromptDone || caInstalled() {
		return
	}
	fi, err := os.Stdin.Stat()
	if err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return
	}
	fmt.Println()
	fmt.Println("  是否把 QQWeb 本地根证书装进「当前用户 → 受信任的根证书颁发机构」？")
	fmt.Println("  （原因：让浏览器认可本机 8443 的 HTTPS，不再提示『不安全』；只影响当前 Windows 用户，可在设置页随时移除。）")
	fmt.Print("  [Y/n] ")
	rd := bufio.NewReader(os.Stdin)
	line, rerr := rd.ReadString('\n')
	if rerr != nil {
		return // 非交互（EOF）：不改状态，留给网页首次打开时询问
	}
	line = strings.TrimSpace(strings.ToLower(line))
	cfg.CAPromptDone = true
	saveConfig()
	if line == "" || line == "y" || line == "yes" {
		if err := installCA(); err != nil {
			fmt.Println("  安装失败：" + err.Error())
		} else {
			fmt.Println("  已安装本地根证书（当前用户受信任根）。")
		}
	} else {
		fmt.Println("  已跳过；以后可在网页 设置 → 安全 里安装。")
	}
	_ = io.Discard
}