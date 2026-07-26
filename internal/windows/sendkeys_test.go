package windows

import (
	"os"
	"testing"

	"auto-window-switcher/internal/models"
)

// TestSendShortcutLive activates a real tabbed app (browser or editor) and
// injects a "next tab" shortcut, asserting the SendInput call succeeds.
// Gated behind AWS_ACTIVATE_TEST=1 so it never fires keystrokes in a normal
// test run. It cannot verify the tab visually changed, only that injection
// reaches the OS without error.
func TestSendShortcutLive(t *testing.T) {
	if os.Getenv("AWS_ACTIVATE_TEST") != "1" {
		t.Skip("set AWS_ACTIVATE_TEST=1 to run the live keystroke-injection test")
	}

	list, err := List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	var target *models.Window
	for i := range list {
		p := list[i].ProcessName
		if p == "chrome.exe" || p == "msedge.exe" || p == "firefox.exe" || p == "Code.exe" {
			target = &list[i]
			break
		}
	}
	if target == nil {
		t.Skip("no browser or VS Code window open to test tab switching")
	}

	if err := Activate(target.Handle); err != nil {
		t.Logf("Activate returned: %v", err)
	}
	shortcut := models.DefaultTabShortcut(target.ProcessName)
	if err := SendShortcut(shortcut); err != nil {
		t.Fatalf("SendShortcut(%q) on %q failed: %v", shortcut, target.ProcessName, err)
	}
	t.Logf("sent %q to %q (%q) OK", shortcut, target.Title, target.ProcessName)
}
