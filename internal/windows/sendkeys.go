package windows

import (
	"fmt"
	"unsafe"

	"auto-window-switcher/internal/models"
)

// Virtual-key codes and SendInput flags.
const (
	vkControl = 0x11
	vkTab     = 0x09
	vkNext    = 0x22 // Page Down
	vkPrior   = 0x21 // Page Up

	inputKeyboard = 1
	keyEventKeyUp = 0x0002
)

var procSendInput = user32.NewProc("SendInput")

// kbdInput mirrors Win32 KEYBDINPUT.
type kbdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// input mirrors Win32 INPUT for a keyboard event. On 64-bit the union that
// follows the type field is 8-byte aligned and sized to MOUSEINPUT (the
// largest member), so we pad accordingly: 4 (type) + 4 (align) + 24
// (KEYBDINPUT) + 8 (tail padding to a 32-byte union) = 40 bytes total.
type input struct {
	inputType uint32
	_         uint32
	ki        kbdInput
	_         [8]byte
}

func keyEvent(vk uint16, keyUp bool) input {
	in := input{inputType: inputKeyboard}
	in.ki.wVk = vk
	if keyUp {
		in.ki.dwFlags = keyEventKeyUp
	}
	return in
}

// SendShortcut synthesises a Ctrl+<key> chord to the foreground window,
// used to advance to the next tab in tabbed applications.
func SendShortcut(shortcut string) error {
	var key uint16
	switch shortcut {
	case models.TabCtrlPageDown:
		key = vkNext
	case models.TabCtrlTab, "":
		key = vkTab
	default:
		key = vkTab
	}

	inputs := []input{
		keyEvent(vkControl, false),
		keyEvent(key, false),
		keyEvent(key, true),
		keyEvent(vkControl, true),
	}

	n, _, err := procSendInput.Call(
		uintptr(len(inputs)),
		uintptr(unsafe.Pointer(&inputs[0])),
		unsafe.Sizeof(inputs[0]),
	)
	if int(n) != len(inputs) {
		return fmt.Errorf("SendInput injected %d of %d events: %w", n, len(inputs), err)
	}
	return nil
}
