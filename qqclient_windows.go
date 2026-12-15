//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 查询进程可执行文件路径
func queryProcessPath(pid int) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

// Windows 原生「打开文件」对话框选择 QQ.exe
func pickExeFile() (string, error) {
	comdlg32 := syscall.NewLazyDLL("comdlg32.dll")
	proc := comdlg32.NewProc("GetOpenFileNameW")

	buf := make([]uint16, 1024)
	title, _ := syscall.UTF16PtrFromString("选择 QQ.exe")
	filter, _ := syscall.UTF16PtrFromString("可执行文件 (*.exe)\x00*.exe\x00所有文件 (*.*)\x00*.*\x00\x00")

	type OPENFILENAMEW struct {
		LStructSize       uint32
		HwndOwner         uintptr
		HInstance         uintptr
		LpstrFilter       *uint16
		LpstrCustomFilter *uint16
		NMaxCustFilter    uint32
		NFilterIndex      uint32
		LpstrFile         *uint16
		NMaxFile          uint32
		LpstrFileTitle    *uint16
		NMaxFileTitle     uint32
		LpstrInitialDir   *uint16
		LpstrTitle        *uint16
		Flags             uint32
		NFileOffset       uint16
		NFileExtension    uint16
		LpstrDefExt       *uint16
		LCustData         uintptr
		LpfnHook          uintptr
		LpTemplateName    *uint16
		PvReserved        unsafe.Pointer
		DwReserved        uint32
		FlagsEx           uint32
	}
	ofn := OPENFILENAMEW{
		LStructSize: uint32(unsafe.Sizeof(OPENFILENAMEW{})),
		LpstrFilter: filter,
		LpstrFile:   &buf[0],
		NMaxFile:    uint32(len(buf)),
		LpstrTitle:  title,
		Flags:       0x00080000 | 0x00001000 | 0x00000008,
	}
	wvMu.Lock()
	w := wv
	wvMu.Unlock()
	if w != nil {
		ofn.HwndOwner = uintptr(w.Window())
	}
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return "", nil
	}
	return syscall.UTF16ToString(buf), nil
}
