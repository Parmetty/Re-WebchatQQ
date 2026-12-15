//go:build windows

package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW              = user32.NewProc("MessageBoxW")
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleProcessList    = kernel32.NewProc("GetConsoleProcessList")
)

func messageBox(title, text string, flags uint32) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), uintptr(flags))
}

// ownConsole：这个进程独占一个控制台（双击 exe 启动时为 true；从 cmd/pwsh 里启动通常 false）
func ownConsole() bool {
	var pids [8]uint32
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), 8)
	return n == 1
}

func openBrowser(url string) {
	_ = hideCmd(exec.Command("rundll32", "url.dll,FileProtocolHandler", url)).Start()
}