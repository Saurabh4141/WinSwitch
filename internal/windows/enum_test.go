package windows

import "testing"

// TestListDetectsWindows is an integration check: it enumerates the live
// desktop and expects to find at least one eligible window. Because the built
// app is typically running during a manual test session, we also log whether
// its window shows up, which is a good end-to-end signal.
func TestListDetectsWindows(t *testing.T) {
	list, err := List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) == 0 {
		t.Fatal("List() returned no windows; expected at least one visible top-level window")
	}

	foundApp := false
	for _, w := range list {
		if w.Title == "" {
			t.Errorf("window with empty title leaked through filter: %+v", w)
		}
		if w.Title == "Auto Window Switcher" {
			foundApp = true
		}
	}

	t.Logf("detected %d windows; Auto Window Switcher present=%v", len(list), foundApp)
	for i, w := range list {
		if i >= 8 {
			t.Logf("  ... (%d more)", len(list)-8)
			break
		}
		t.Logf("  [%d] %-20s | %s", w.PID, w.ProcessName, w.Title)
	}
}
