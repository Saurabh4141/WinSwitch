package windows

import (
	"path/filepath"
	"unsafe"

	win "golang.org/x/sys/windows"
)

// isVisible reports whether the window is currently visible (WS_VISIBLE).
func isVisible(hwnd uintptr) bool {
	r, _, _ := procIsWindowVisible.Call(hwnd)
	return r != 0
}

// isIconic reports whether the window is minimized.
func isIconic(hwnd uintptr) bool {
	r, _, _ := procIsIconic.Call(hwnd)
	return r != 0
}

// exStyle returns the extended window style bits (GWL_EXSTYLE).
func exStyle(hwnd uintptr) uint32 {
	// index is a variable so the negative->uintptr conversion happens at
	// runtime (and is sign-extended), which a constant conversion forbids.
	index := int32(gwlExStyle)
	r, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(index))
	return uint32(r)
}

// isCloaked reports whether DWM is hiding the window (e.g. a virtual-desktop
// window on another desktop, or a suspended UWP app). Cloaked windows report
// as visible but should not be offered to the user.
func isCloaked(hwnd uintptr) bool {
	var cloaked uint32
	r, _, _ := procDwmGetWindowAttribute.Call(
		hwnd,
		uintptr(dwmwaCloaked),
		uintptr(unsafe.Pointer(&cloaked)),
		unsafe.Sizeof(cloaked),
	)
	if r != 0 { // non S_OK: assume not cloaked
		return false
	}
	return cloaked != 0
}

// Title returns the current title of the given window handle. It reflects the
// active tab in tabbed apps (browsers, VS Code, Explorer), which is how the
// scheduler detects when a tab cycle has wrapped around.
func Title(handle uint64) string {
	if handle == 0 {
		return ""
	}
	return windowText(uintptr(handle))
}

// windowText returns the window title, or "" if it has none.
func windowText(hwnd uintptr) string {
	length, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), length+1)
	return win.UTF16ToString(buf)
}

// processID returns the owning process id of the window.
func processID(hwnd uintptr) uint32 {
	var pid uint32
	procGetWindowThreadProcess.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

// processName returns the executable file name (e.g. "chrome.exe") for a pid,
// or "" if it cannot be determined. All errors are swallowed on purpose: a
// missing process name must never break window enumeration.
func processName(pid uint32) string {
	if pid == 0 {
		return ""
	}
	handle, err := win.OpenProcess(win.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer win.CloseHandle(handle)

	buf := make([]uint16, win.MAX_PATH)
	size := uint32(len(buf))
	if err := win.QueryFullProcessImageName(handle, 0, &buf[0], &size); err != nil {
		return ""
	}
	return filepath.Base(win.UTF16ToString(buf[:size]))
}

// currentThreadID returns the calling thread's id.
func currentThreadID() uint32 {
	r, _, _ := procGetCurrentThreadId.Call()
	return uint32(r)
}

// threadOf returns the thread id that created the given window.
func threadOf(hwnd uintptr) uint32 {
	r, _, _ := procGetWindowThreadProcess.Call(hwnd, 0)
	return uint32(r)
}
