package models

// Unit values accepted for the global switch interval.
const (
	UnitSeconds = "seconds"
	UnitMinutes = "minutes"
	UnitHours   = "hours"
)

// Tab-switching shortcut identifiers understood by the Windows layer.
const (
	TabCtrlTab      = "ctrl+tab"
	TabCtrlPageDown = "ctrl+pagedown"
)

// PlaylistItem is one entry in the switch playlist.
//
// Title + ProcessName form the stable identity used to re-resolve the live
// window handle on every start (handles are not stable across sessions, or
// even across a window being closed and reopened). Handle is the last known
// HWND, kept only as an optimisation / hint.
//
// SwitchTabs opts this window into inner tab cycling: when the rotation lands
// on it, it stays for TabCount turns, sending TabShortcut ("next tab") on each
// turn after the first, then moves on to the next window.
type PlaylistItem struct {
	Title       string `json:"title"`
	ProcessName string `json:"processName"`
	Handle      uint64 `json:"handle"`
	Enabled     bool   `json:"enabled"`
	SwitchTabs  bool   `json:"switchTabs"`
	TabCount    int    `json:"tabCount"`
	TabShortcut string `json:"tabShortcut"`
}

// DefaultTabShortcut returns the "next tab" shortcut that works for a given
// executable. Chromium browsers and VS Code use Ctrl+PageDown for strictly
// sequential tab navigation; most other tabbed shells (Explorer, Notepad,
// Windows Terminal) use Ctrl+Tab.
func DefaultTabShortcut(processName string) string {
	switch toLower(processName) {
	case "chrome.exe", "msedge.exe", "brave.exe", "opera.exe", "firefox.exe", "code.exe", "code - insiders.exe":
		return TabCtrlPageDown
	default:
		return TabCtrlTab
	}
}

func toLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// Settings is the full persisted configuration of the application.
type Settings struct {
	SwitchInterval int            `json:"switchInterval"`
	Unit           string         `json:"unit"`
	Repeat         bool           `json:"repeat"`
	Playlist       []PlaylistItem `json:"playlist"`
}

// DefaultSettings returns the configuration used on first run.
func DefaultSettings() Settings {
	return Settings{
		SwitchInterval: 15,
		Unit:           UnitSeconds,
		Repeat:         true,
		Playlist:       []PlaylistItem{},
	}
}

// IntervalSeconds normalises the configured interval to whole seconds,
// clamped to a sane minimum so the switcher can never busy-loop.
func (s Settings) IntervalSeconds() int {
	value := s.SwitchInterval
	if value < 1 {
		value = 1
	}
	switch s.Unit {
	case UnitMinutes:
		value *= 60
	case UnitHours:
		value *= 3600
	}
	if value < 1 {
		value = 1
	}
	return value
}

// Normalize fixes up any out-of-range or empty fields loaded from disk.
func (s *Settings) Normalize() {
	if s.SwitchInterval < 1 {
		s.SwitchInterval = 1
	}
	switch s.Unit {
	case UnitSeconds, UnitMinutes, UnitHours:
	default:
		s.Unit = UnitSeconds
	}
	if s.Playlist == nil {
		s.Playlist = []PlaylistItem{}
	}
}
