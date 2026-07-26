// Package services wires the domain packages together and is the only place
// the rest of the app (and the Wails bindings) talk to. It enforces the
// architectural rule that everything reaches the OS through WindowService.
package services

import (
	"time"

	"auto-window-switcher/internal/models"
	oswindows "auto-window-switcher/internal/windows"
)

// WindowService is the sole gateway to the Windows API. The scheduler depends
// on it only through the scheduler.Activator interface it satisfies.
type WindowService struct{}

// NewWindowService creates a WindowService.
func NewWindowService() *WindowService {
	return &WindowService{}
}

// List returns the currently open, eligible windows.
func (s *WindowService) List() ([]models.Window, error) {
	return oswindows.List()
}

// Activate brings the given window to the foreground.
func (s *WindowService) Activate(handle uint64) error {
	return oswindows.Activate(handle)
}

// SendTab sends a "next tab" shortcut to the (already activated) window. A
// short settle delay gives the freshly focused app time to be ready to
// receive the keystroke.
func (s *WindowService) SendTab(handle uint64, shortcut string) error {
	time.Sleep(120 * time.Millisecond)
	return oswindows.SendShortcut(shortcut)
}

// Title returns the window's current title (reflects the active tab).
func (s *WindowService) Title(handle uint64) string {
	return oswindows.Title(handle)
}
