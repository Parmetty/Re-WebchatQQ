//go:build windows

package main

import (
	"log"
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmCloseTray  = 0x0010
	gwlpWndProc  = ^uintptr(3) // GWLP_WNDPROC = -4
	swHideWindow = 0           // SW_HIDE
)

var (
	procSetWindowLongPtrW        = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW          = user32.NewProc("CallWindowProcW")
	procFindWindowW              = user32.NewProc("FindWindowW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")

	closeToTrayMu        sync.Mutex
	closeToTrayInstalled bool
	closeToTrayOldProc   uintptr
	// 必须是包级变量，保证回调地址在进程生命周期内有效。
	closeToTrayWndProcCB = syscall.NewCallback(closeToTrayWndProc)
)

// installCloseToTraySoon 提前轮询本进程刚创建的 WebView2 顶层窗口并挂子类。
// go-webview2 在 Embed 完成前就会显示窗口，若用户此时点关闭，默认 WndProc 会销毁窗口并让
// WebView2 初始化回调崩掉；提前安装可把关闭从一开始就拦成隐藏到托盘。
func installCloseToTraySoon() {
	go func() {
		cls, _ := syscall.UTF16PtrFromString("webview")
		title, _ := syscall.UTF16PtrFromString("QQWeb 控制台")
		pid := uint32(os.Getpid())
		for i := 0; i < 1500; i++ {
			hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)))
			if hwnd != 0 {
				var wpid uint32
				procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&wpid)))
				if wpid == pid {
					installCloseToTray(hwnd)
					return
				}
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
}

// installCloseToTray 给 WebView2 顶层窗口挂子类过程：点关闭(X)只隐藏到托盘，
// 不销毁窗口、不结束进程。真正退出走托盘菜单「退出 QQWeb」。
func installCloseToTray(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	closeToTrayMu.Lock()
	defer closeToTrayMu.Unlock()
	if closeToTrayInstalled {
		return
	}
	old, _, err := procSetWindowLongPtrW.Call(hwnd, gwlpWndProc, closeToTrayWndProcCB)
	if old == 0 {
		log.Printf("[gui] 安装关闭到托盘失败: %v", err)
		return
	}
	closeToTrayOldProc = old
	closeToTrayInstalled = true
}

func closeToTrayWndProc(hwnd, msg, wp, lp uintptr) uintptr {
	if msg == wmCloseTray {
		_, _, _ = procShowWindow.Call(hwnd, swHideWindow)
		return 0
	}
	closeToTrayMu.Lock()
	old := closeToTrayOldProc
	closeToTrayMu.Unlock()
	if old == 0 {
		return 0
	}
	r, _, _ := procCallWindowProcW.Call(old, hwnd, msg, wp, lp)
	return r
}
