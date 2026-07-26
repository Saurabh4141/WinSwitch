package windows

import (
	"fmt"
	"unsafe"
)

// Activate brings the window identified by handle to the foreground,
// restoring it first if it is minimized.
//
// Windows guards focus changes with the foreground lock so background apps
// cannot steal focus. Reliably switching from a background process (which is
// exactly what this app does on every tick) requires the full workaround:
//
//  1. Temporarily zero the foreground lock timeout.
//  2. Attach our input queue to both the current foreground thread and the
//     target thread, so we share their input state.
//  3. Nudge the input system with a synthetic ALT tap, which satisfies the
//     "process received user input" rule that gates SetForegroundWindow.
//  4. Raise and set the window, then detach and restore the timeout.
//
// Success is verified against GetForegroundWindow rather than the
// SetForegroundWindow return value, which is unreliable under this trick.
func Activate(handle uint64) error {
	if handle == 0 {
		return fmt.Errorf("activate: empty window handle")
	}
	hwnd := uintptr(handle)

	if isIconic(hwnd) {
		procShowWindow.Call(hwnd, swRestore)
	}

	foreground, _, _ := procGetForegroundWindow.Call()
	if foreground == hwnd {
		return nil
	}

	// 1. Relax the foreground lock timeout, remembering the old value.
	var prevTimeout uintptr
	procSystemParametersInfo.Call(spiGetForegroundLockTimeout, 0, uintptr(unsafe.Pointer(&prevTimeout)), 0)
	procSystemParametersInfo.Call(spiSetForegroundLockTimeout, 0, 0, spifSendChange)

	current := currentThreadID()
	fgThread := threadOf(foreground)
	targetThread := threadOf(hwnd)

	// 2. Attach input queues.
	attachFg := fgThread != 0 && fgThread != current
	attachTgt := targetThread != 0 && targetThread != current && targetThread != fgThread
	if attachFg {
		procAttachThreadInput.Call(uintptr(current), uintptr(fgThread), 1)
	}
	if attachTgt {
		procAttachThreadInput.Call(uintptr(current), uintptr(targetThread), 1)
	}

	// 3. Synthetic ALT tap to unlock foreground changes.
	procKeybdEvent.Call(vkMenu, 0, 0, 0)
	procKeybdEvent.Call(vkMenu, 0, keyEventKeyUp, 0)

	// 4. Raise the window.
	procShowWindow.Call(hwnd, swShow)
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)

	if attachTgt {
		procAttachThreadInput.Call(uintptr(current), uintptr(targetThread), 0)
	}
	if attachFg {
		procAttachThreadInput.Call(uintptr(current), uintptr(fgThread), 0)
	}
	procSystemParametersInfo.Call(spiSetForegroundLockTimeout, 0, prevTimeout, spifSendChange)

	if fg, _, _ := procGetForegroundWindow.Call(); fg != hwnd {
		return fmt.Errorf("activate: window did not reach the foreground")
	}
	return nil
}
