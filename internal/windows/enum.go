package windows

import (
	"os"
	"sort"
	"strings"
	"sync"
	"syscall"

	"auto-window-switcher/internal/models"
)

// ownPID is this process's id, used to hide the app's own window(s) from the
// detected-windows list — you never want to switch to the switcher itself.
var ownPID = uint32(os.Getpid())

// EnumWindows invokes its callback synchronously, so a single package-level
// callback guarded by a mutex is safe and — crucially — avoids leaking a new
// syscall.NewCallback slot on every refresh (those can never be freed).
var (
	enumMu       sync.Mutex
	enumResult   []models.Window
	enumCallback = syscall.NewCallback(enumProc)
)

func enumProc(hwnd uintptr, _ uintptr) uintptr {
	// Return 1 to continue enumeration for every window.
	if !isVisible(hwnd) {
		return 1
	}
	if isCloaked(hwnd) {
		return 1
	}

	ex := exStyle(hwnd)
	// Skip tool windows (floating palettes etc.) unless they explicitly ask
	// to appear in the taskbar via WS_EX_APPWINDOW.
	if ex&wsExToolWindow != 0 && ex&wsExAppWindow == 0 {
		return 1
	}

	title := windowText(hwnd)
	if strings.TrimSpace(title) == "" {
		return 1
	}

	pid := processID(hwnd)
	if pid == ownPID {
		return 1 // never list our own window
	}
	enumResult = append(enumResult, models.Window{
		Handle:      uint64(hwnd),
		Title:       title,
		ProcessName: processName(pid),
		PID:         pid,
	})
	return 1
}

// List returns every eligible visible top-level window, sorted for a stable
// UI ordering (process name, then title).
func List() ([]models.Window, error) {
	enumMu.Lock()
	defer enumMu.Unlock()

	enumResult = enumResult[:0]
	procEnumWindows.Call(enumCallback, 0)

	out := make([]models.Window, len(enumResult))
	copy(out, enumResult)

	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if !strings.EqualFold(a.ProcessName, b.ProcessName) {
			return strings.ToLower(a.ProcessName) < strings.ToLower(b.ProcessName)
		}
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	})
	return out, nil
}
