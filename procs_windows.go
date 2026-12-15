//go:build windows

package main

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

// 隐藏子进程窗口（CREATE_NO_WINDOW），避免 GUI 程序拉起控制台子进程时黑框乱闪
func hideCmd(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}

// 直接读注册表判断 CA 是否在当前用户受信任根，不再每次 exec reg.exe（省掉闪烁与开销）
func caInstalledOS(tp string) bool {
	if tp == "" {
		return false
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, "Software\\Microsoft\\SystemCertificates\\Root\\Certificates\\"+tp, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	_ = k.Close()
	return true
}
