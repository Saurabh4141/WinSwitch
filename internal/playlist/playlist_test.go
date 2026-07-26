package playlist

import (
	"testing"

	"auto-window-switcher/internal/models"
)

func TestAddRemoveMove(t *testing.T) {
	var list []models.PlaylistItem
	list = Add(list, models.PlaylistItem{Title: "A", ProcessName: "a.exe", Enabled: true})
	list = Add(list, models.PlaylistItem{Title: "B", ProcessName: "b.exe", Enabled: true})
	// Duplicate identity is ignored.
	list = Add(list, models.PlaylistItem{Title: "A", ProcessName: "a.exe", Handle: 99})
	if len(list) != 2 {
		t.Fatalf("expected 2 items after duplicate add, got %d", len(list))
	}

	list = Move(list, 1, 0) // B, A
	if list[0].Title != "B" {
		t.Fatalf("Move failed, got order %s,%s", list[0].Title, list[1].Title)
	}

	list = Remove(list, 0) // A
	if len(list) != 1 || list[0].Title != "A" {
		t.Fatalf("Remove failed: %+v", list)
	}

	list = SetEnabled(list, 0, false)
	if list[0].Enabled {
		t.Fatal("SetEnabled(false) did not disable item")
	}
}

func TestResolveMatchesLiveWindows(t *testing.T) {
	items := []models.PlaylistItem{
		{Title: "Old Title", ProcessName: "chrome.exe", Handle: 1, Enabled: true},
		{Title: "Disabled", ProcessName: "code.exe", Handle: 2, Enabled: false},
		{Title: "Gone", ProcessName: "dead.exe", Handle: 3, Enabled: true},
	}
	open := []models.Window{
		// Same process, title changed (unread count) -> prefix fallback match.
		{Title: "Old Title - extra", ProcessName: "chrome.exe", Handle: 500},
	}

	resolved := Resolve(items, open)
	if len(resolved) != 1 {
		t.Fatalf("expected 1 resolved (enabled + open), got %d: %+v", len(resolved), resolved)
	}
	if resolved[0].Handle != 500 {
		t.Fatalf("expected re-resolved live handle 500, got %d", resolved[0].Handle)
	}
}
