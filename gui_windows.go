//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"runtime"
	"sync"
	"syscall"

	"github.com/getlantern/systray"
	webview2 "github.com/jchv/go-webview2"
)

//go:embed assets/icon.ico
var trayIcon []byte

var (
	wvMu sync.Mutex
	wv   webview2.WebView
)

// 是否走 GUI（WebView2 窗口 + 托盘）。服务器/自动化可用 QQWEB_HEADLESS=1 关闭。
func shouldRunGUI() bool {
	if os.Getenv("QQWEB_HEADLESS") == "1" {
		return false
	}
	if os.Getenv("QQWEB_NO_GUI") == "1" {
		return false
	}
	return true
}

func interactive() bool {
	return (ownConsole() || shouldRunGUI()) && os.Getenv("QQWEB_HEADLESS") != "1" && os.Getenv("QQWEB_NO_BROWSER") != "1"
}

// 每显示器 DPI 感知（PerMonitorV2），避免 Windows 位图拉伸导致发虚/尺寸不对
func enableDPIAwareness() {
	p := user32.NewProc("SetProcessDpiAwarenessContext")
	if r, _, _ := p.Call(^uintptr(3)); r != 0 { // -4 = DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
		return
	}
	if r, _, _ := user32.NewProc("SetProcessDPIAware").Call(); r != 0 {
		return
	}
	shcore := syscall.NewLazyDLL("shcore.dll")
	shcore.NewProc("SetProcessDpiAwareness").Call(2)
}

func systemScale() float64 {
	dpi := 96
	if p := user32.NewProc("GetDpiForSystem"); p.Find() == nil {
		if v, _, _ := p.Call(); v > 0 {
			dpi = int(v)
		}
	}
	return float64(dpi) / 96.0
}

func startGUI(consoleURL string) {
	enableDPIAwareness()
	scale := systemScale()
	wW := uint(float64(1180) * scale)
	wH := uint(float64(840) * scale)
	// WebView2 用系统证书库；未信任本地 CA 时也允许打开（仅这个 WebView 进程）
	_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--ignore-certificate-errors")
	go func() {
		// 关键：Win32 窗口与消息循环必须固定在同一个 OS 线程上，
		// 否则 Go 调度器把 goroutine 迁移到别的线程后 GetMessageW 收不到本线程的消息，窗口会随机假死
		runtime.LockOSThread()
		installCloseToTraySoon()
		w := webview2.NewWithOptions(webview2.WebViewOptions{
			WindowOptions: webview2.WindowOptions{Title: "QQWeb 控制台", Width: wW, Height: wH, IconId: 1, Center: true},
		})
		if w == nil {
			log.Printf("[gui] WebView2 初始化失败（缺 Edge WebView2 运行时？），改用默认浏览器")
			openBrowser(consoleURL)
			return
		}
		installCloseToTray(uintptr(w.Window()))
		w.SetTitle("QQWeb 控制台")
		w.SetSize(int(wW), int(wH), webview2.HintNone)
		w.SetSize(int(float64(680)*scale), int(float64(500)*scale), webview2.HintMin)
		w.Navigate(consoleURL)
		wvMu.Lock()
		wv = w
		wvMu.Unlock()
		w.Run()
		// 正常关闭已被 installCloseToTray 拦截为隐藏到托盘；走到这里说明窗口真的销毁了。
		systray.Quit()
		managed.shutdown()
		os.Exit(0)
	}()
	systray.Run(onTrayReady, func() {})
}

var (
	procShowWindow          = user32.NewProc("ShowWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

func showAndNavigate(u string) {
	wvMu.Lock()
	w := wv
	wvMu.Unlock()
	if w == nil {
		return
	}
	w.Dispatch(func() {
		w.Navigate(u)
		if hwnd := uintptr(w.Window()); hwnd != 0 {
			procShowWindow.Call(hwnd, 9)
			procSetForegroundWindow.Call(hwnd)
		}
	})
}

func onTrayReady() {
	systray.SetIcon(trayIcon)
	systray.SetTitle("QQWeb")
	systray.SetTooltip("QQWeb 控制台")
	mConsole := systray.AddMenuItem("打开控制台", "")
	mChat := systray.AddMenuItem("打开聊天界面", "")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出 QQWeb", "")
	go func() {
		for {
			select {
			case <-mConsole.ClickedCh:
				showAndNavigate("https://127.0.0.1:" + fmt.Sprint(cfg.HTTPSPort) + "/console")
			case <-mChat.ClickedCh:
				showAndNavigate("https://127.0.0.1:" + fmt.Sprint(cfg.HTTPSPort) + "/")
			case <-mQuit.ClickedCh:
				systray.Quit()
				managed.shutdown()
				os.Exit(0)
			}
		}
	}()
}

var _ = syscall.Handle(0)
