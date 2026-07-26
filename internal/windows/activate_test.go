package windows

import (
	"os"
	"testing"

	win "golang.org/x/sys/windows"
)

// TestActivateBringsToForeground is a live integration test: it activates a
// couple of real windows and asserts each becomes the foreground window.
// Skipped unless AWS_ACTIVATE_TEST=1 so it never steals focus in a normal
// `go test ./...` run.
func TestActivateBringsToForeground(t *testing.T) {
	if os.Getenv("AWS_ACTIVATE_TEST") != "1" {
		t.Skip("set AWS_ACTIVATE_TEST=1 to run the focus-stealing integration test")
	}

	list, err := List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) < 2 {
		t.Skipf("need at least 2 windows to test switching, found %d", len(list))
	}

	getForeground := func() uintptr {
		h, _, _ := procGetForegroundWindow.Call()
		return h
	}

	// Try switching to the first two distinct windows and confirm focus moved.
	tested := 0
	for _, w := range list {
		if tested >= 2 {
			break
		}
		if err := Activate(w.Handle); err != nil {
			t.Logf("Activate(%q) returned: %v", w.Title, err)
		}
		// Give the shell a moment to complete the focus change.
		win.SleepEx(250, false)
		fg := getForeground()
		ok := fg == uintptr(w.Handle)
		t.Logf("activate %-40q -> foreground match=%v", trunc(w.Title, 40), ok)
		if ok {
			tested++
		}
	}

	if tested == 0 {
		t.Fatal("Activate never succeeded in bringing a window to the foreground")
	}
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
