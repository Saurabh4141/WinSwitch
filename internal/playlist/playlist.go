// Package playlist holds pure operations on an ordered list of playlist
// items. It has no state and no dependencies beyond models, which keeps the
// add/remove/reorder logic trivial to test.
package playlist

import (
	"strings"

	"auto-window-switcher/internal/models"
)

// sameIdentity reports whether two items refer to the same logical window
// (title + process), independent of the volatile handle.
func sameIdentity(a, b models.PlaylistItem) bool {
	return strings.EqualFold(a.Title, b.Title) &&
		strings.EqualFold(a.ProcessName, b.ProcessName)
}

// Contains reports whether an item with the same identity already exists.
func Contains(items []models.PlaylistItem, item models.PlaylistItem) bool {
	for _, it := range items {
		if sameIdentity(it, item) {
			return true
		}
	}
	return false
}

// Add appends item unless an entry with the same identity already exists.
func Add(items []models.PlaylistItem, item models.PlaylistItem) []models.PlaylistItem {
	if Contains(items, item) {
		return items
	}
	return append(items, item)
}

// Remove deletes the item at index, returning the list unchanged if the index
// is out of range.
func Remove(items []models.PlaylistItem, index int) []models.PlaylistItem {
	if index < 0 || index >= len(items) {
		return items
	}
	out := make([]models.PlaylistItem, 0, len(items)-1)
	out = append(out, items[:index]...)
	out = append(out, items[index+1:]...)
	return out
}

// Move relocates the item at from to position to, shifting the rest. Out-of-
// range or no-op moves return the list unchanged.
func Move(items []models.PlaylistItem, from, to int) []models.PlaylistItem {
	n := len(items)
	if from < 0 || from >= n || to < 0 || to >= n || from == to {
		return items
	}
	out := append([]models.PlaylistItem(nil), items...)
	item := out[from]
	out = append(out[:from], out[from+1:]...)
	out = append(out[:to], append([]models.PlaylistItem{item}, out[to:]...)...)
	return out
}

// SetEnabled toggles the enabled flag on the item at index.
func SetEnabled(items []models.PlaylistItem, index int, enabled bool) []models.PlaylistItem {
	if index < 0 || index >= len(items) {
		return items
	}
	out := append([]models.PlaylistItem(nil), items...)
	out[index].Enabled = enabled
	return out
}

// Resolve returns the enabled items in order, each re-matched to a currently
// open window so its Handle points at a live window. Enabled items with no
// matching open window are skipped. The matched handle is written back onto
// the returned copies.
func Resolve(items []models.PlaylistItem, open []models.Window) []models.PlaylistItem {
	resolved := make([]models.PlaylistItem, 0, len(items))
	for _, it := range items {
		if !it.Enabled {
			continue
		}
		if w, ok := match(it, open); ok {
			it.Handle = w.Handle
			resolved = append(resolved, it)
		}
	}
	return resolved
}

// match finds the open window that best corresponds to a playlist item:
// prefer an exact title+process match, then fall back to same process +
// title prefix (titles often carry volatile suffixes like unread counts).
func match(item models.PlaylistItem, open []models.Window) (models.Window, bool) {
	for _, w := range open {
		if strings.EqualFold(w.Title, item.Title) &&
			strings.EqualFold(w.ProcessName, item.ProcessName) {
			return w, true
		}
	}
	for _, w := range open {
		if strings.EqualFold(w.ProcessName, item.ProcessName) &&
			item.Title != "" &&
			strings.HasPrefix(strings.ToLower(w.Title), strings.ToLower(firstToken(item.Title))) {
			return w, true
		}
	}
	return models.Window{}, false
}

// firstToken returns the leading segment of a title up to the first " - ",
// which is stable for most apps (e.g. "file.go - project - VS Code").
func firstToken(title string) string {
	if i := strings.Index(title, " - "); i > 0 {
		return title[:i]
	}
	return title
}
