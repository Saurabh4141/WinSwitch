// Package windows is the ONLY package that talks to the Windows API.
// Everything above it (services, scheduler) depends on the small typed
// surface exposed here — List and Activate — never on syscalls directly.
package windows

import (
	win "golang.org/x/sys/windows"
)

// Win32 constants used across the package.
const (
	gwlExStyle = -20

	wsExToolWindow = 0x00000080
	wsExAppWindow  = 0x00040000

	dwmwaCloaked = 14

	swRestore = 9
	swShow    = 5

	spiGetForegroundLockTimeout = 0x2000
	spiSetForegroundLockTimeout = 0x2001
	spifSendChange              = 0x0002

	vkMenu = 0x12 // ALT
)

var (
	user32   = win.NewLazySystemDLL("user32.dll")
	kernel32 = win.NewLazySystemDLL("kernel32.dll")
	dwmapi   = win.NewLazySystemDLL("dwmapi.dll")

	procEnumWindows             = user32.NewProc("EnumWindows")
	procIsWindowVisible         = user32.NewProc("IsWindowVisible")
	procGetWindowTextW          = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW    = user32.NewProc("GetWindowTextLengthW")
	procGetWindowLongPtrW       = user32.NewProc("GetWindowLongPtrW")
	procGetWindowThreadProcess  = user32.NewProc("GetWindowThreadProcessId")
	procGetForegroundWindow     = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow     = user32.NewProc("SetForegroundWindow")
	procShowWindow              = user32.NewProc("ShowWindow")
	procIsIconic                = user32.NewProc("IsIconic")
	procBringWindowToTop        = user32.NewProc("BringWindowToTop")
	procAttachThreadInput       = user32.NewProc("AttachThreadInput")
	procSystemParametersInfo    = user32.NewProc("SystemParametersInfoW")
	procKeybdEvent              = user32.NewProc("keybd_event")
	procGetCurrentThreadId      = kernel32.NewProc("GetCurrentThreadId")
	procDwmGetWindowAttribute   = dwmapi.NewProc("DwmGetWindowAttribute")
)
