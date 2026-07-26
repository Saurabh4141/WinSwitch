package main

import (
	"context"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"auto-window-switcher/internal/models"
	"auto-window-switcher/internal/scheduler"
	"auto-window-switcher/internal/services"
	"auto-window-switcher/internal/storage"
)

// App is the facade bound to the Wails frontend. It owns the service layer
// and delegates every call to it — no business logic lives here.
type App struct {
	ctx      context.Context
	schedSvc *services.SchedulerService
}

// NewApp constructs the service graph:
//
//	App -> SchedulerService -> WindowService -> Windows API
func NewApp() *App {
	store := storage.New()
	windowSvc := services.NewWindowService()
	schedSvc := services.NewSchedulerService(windowSvc, store)
	return &App{schedSvc: schedSvc}
}

// startup captures the Wails context and hooks up event emission.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.schedSvc.SetEmitter(&wailsEmitter{ctx: ctx})
}

// wailsEmitter adapts the Wails runtime to the services.Emitter interface so
// the service layer stays free of any Wails import.
type wailsEmitter struct {
	ctx context.Context
}

func (e *wailsEmitter) Emit(event string, data ...interface{}) {
	wailsruntime.EventsEmit(e.ctx, event, data...)
}

// --- Bound API (called from the frontend) ---------------------------------

// ListWindows returns the currently open, eligible windows.
func (a *App) ListWindows() ([]models.Window, error) { return a.schedSvc.ListWindows() }

// GetSettings returns the persisted settings.
func (a *App) GetSettings() models.Settings { return a.schedSvc.GetSettings() }

// GetState returns the current scheduler snapshot.
func (a *App) GetState() scheduler.Snapshot { return a.schedSvc.GetState() }

// SetInterval updates the global interval value and unit.
func (a *App) SetInterval(value int, unit string) error { return a.schedSvc.SetInterval(value, unit) }

// SetRepeat updates repeat mode.
func (a *App) SetRepeat(repeat bool) error { return a.schedSvc.SetRepeat(repeat) }

// AddToPlaylist adds a detected window to the playlist.
func (a *App) AddToPlaylist(w models.Window) error { return a.schedSvc.AddToPlaylist(w) }

// RemoveFromPlaylist removes the playlist item at index.
func (a *App) RemoveFromPlaylist(index int) error { return a.schedSvc.RemoveFromPlaylist(index) }

// MovePlaylistItem reorders the playlist, moving from -> to.
func (a *App) MovePlaylistItem(from, to int) error { return a.schedSvc.MovePlaylistItem(from, to) }

// SetPlaylistItemEnabled enables or disables the playlist item at index.
func (a *App) SetPlaylistItemEnabled(index int, enabled bool) error {
	return a.schedSvc.SetPlaylistItemEnabled(index, enabled)
}

// SetPlaylistItemTabs configures inner tab cycling for the item at index.
func (a *App) SetPlaylistItemTabs(index int, switchTabs bool, tabCount int, tabShortcut string) error {
	return a.schedSvc.SetPlaylistItemTabs(index, switchTabs, tabCount, tabShortcut)
}

// ClearPlaylist empties the playlist.
func (a *App) ClearPlaylist() error { return a.schedSvc.ClearPlaylist() }

// Start begins switching. Returns false if the playlist has nothing to play.
func (a *App) Start() (bool, error) { return a.schedSvc.Start() }

// Pause freezes the countdown.
func (a *App) Pause() { a.schedSvc.Pause() }

// Resume continues a paused countdown.
func (a *App) Resume() { a.schedSvc.Resume() }

// Stop halts switching.
func (a *App) Stop() { a.schedSvc.Stop() }

// Next jumps to the next window.
func (a *App) Next() { a.schedSvc.Next() }

// Previous jumps to the previous window.
func (a *App) Previous() { a.schedSvc.Previous() }
