package services

import (
	"log"
	"sync"

	"auto-window-switcher/internal/models"
	"auto-window-switcher/internal/playlist"
	"auto-window-switcher/internal/scheduler"
	"auto-window-switcher/internal/storage"
)

// EventUpdate is the Wails event name carrying scheduler snapshots.
const EventUpdate = "scheduler:update"

// Emitter pushes events to the frontend. Implemented in main by a thin
// wrapper over the Wails runtime, so this package never imports Wails.
type Emitter interface {
	Emit(event string, data ...interface{})
}

// SchedulerService is the application coordinator. It owns the persisted
// settings + playlist, drives the scheduler, and forwards scheduler snapshots
// to the frontend as events.
type SchedulerService struct {
	mu       sync.Mutex
	windows  *WindowService
	store    *storage.Store
	sched    *scheduler.Scheduler
	emitter  Emitter
	settings models.Settings
}

// NewSchedulerService loads persisted settings and wires the scheduler's
// listener to forward snapshots through the (later-supplied) emitter.
func NewSchedulerService(windows *WindowService, store *storage.Store) *SchedulerService {
	settings, err := store.Load()
	if err != nil {
		log.Printf("config load failed, using defaults: %v", err)
	}

	svc := &SchedulerService{
		windows:  windows,
		store:    store,
		settings: settings,
	}
	svc.sched = scheduler.New(windows)
	svc.sched.SetListener(svc.onSnapshot)
	return svc
}

// SetEmitter installs the frontend event emitter once the Wails context is
// available (during startup).
func (s *SchedulerService) SetEmitter(e Emitter) {
	s.mu.Lock()
	s.emitter = e
	s.mu.Unlock()
}

func (s *SchedulerService) onSnapshot(snap scheduler.Snapshot) {
	s.mu.Lock()
	e := s.emitter
	s.mu.Unlock()
	if e != nil {
		e.Emit(EventUpdate, snap)
	}
}

// --- Window discovery -----------------------------------------------------

// ListWindows returns the currently open windows.
func (s *SchedulerService) ListWindows() ([]models.Window, error) {
	return s.windows.List()
}

// --- Settings -------------------------------------------------------------

// GetSettings returns a copy of the current settings.
func (s *SchedulerService) GetSettings() models.Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

// SetInterval updates the global switch interval and unit, then persists.
func (s *SchedulerService) SetInterval(value int, unit string) error {
	s.mu.Lock()
	s.settings.SwitchInterval = value
	s.settings.Unit = unit
	s.settings.Normalize()
	s.mu.Unlock()
	return s.persist()
}

// SetRepeat updates repeat mode and persists.
func (s *SchedulerService) SetRepeat(repeat bool) error {
	s.mu.Lock()
	s.settings.Repeat = repeat
	s.mu.Unlock()
	return s.persist()
}

// --- Playlist -------------------------------------------------------------

// defaultTabCount is used when a window is first opted into tab cycling.
const defaultTabCount = 3

// AddToPlaylist adds a detected window to the playlist (enabled by default,
// tab-switching off with sensible defaults ready to be turned on).
func (s *SchedulerService) AddToPlaylist(w models.Window) error {
	s.mu.Lock()
	s.settings.Playlist = playlist.Add(s.settings.Playlist, models.PlaylistItem{
		Title:       w.Title,
		ProcessName: w.ProcessName,
		Handle:      w.Handle,
		Enabled:     true,
		SwitchTabs:  false,
		TabCount:    defaultTabCount,
		TabShortcut: models.DefaultTabShortcut(w.ProcessName),
	})
	s.mu.Unlock()
	return s.persist()
}

// SetPlaylistItemTabs configures inner tab cycling for the item at index.
func (s *SchedulerService) SetPlaylistItemTabs(index int, switchTabs bool, tabCount int, tabShortcut string) error {
	s.mu.Lock()
	if index >= 0 && index < len(s.settings.Playlist) {
		item := &s.settings.Playlist[index]
		item.SwitchTabs = switchTabs
		if tabCount < 1 {
			tabCount = 1
		}
		item.TabCount = tabCount
		if tabShortcut == "" {
			tabShortcut = models.DefaultTabShortcut(item.ProcessName)
		}
		item.TabShortcut = tabShortcut
	}
	s.mu.Unlock()
	return s.persist()
}

// RemoveFromPlaylist removes the playlist item at index.
func (s *SchedulerService) RemoveFromPlaylist(index int) error {
	s.mu.Lock()
	s.settings.Playlist = playlist.Remove(s.settings.Playlist, index)
	s.mu.Unlock()
	return s.persist()
}

// MovePlaylistItem reorders the playlist, moving from -> to.
func (s *SchedulerService) MovePlaylistItem(from, to int) error {
	s.mu.Lock()
	s.settings.Playlist = playlist.Move(s.settings.Playlist, from, to)
	s.mu.Unlock()
	return s.persist()
}

// SetPlaylistItemEnabled toggles a playlist item on or off.
func (s *SchedulerService) SetPlaylistItemEnabled(index int, enabled bool) error {
	s.mu.Lock()
	s.settings.Playlist = playlist.SetEnabled(s.settings.Playlist, index, enabled)
	s.mu.Unlock()
	return s.persist()
}

// ClearPlaylist empties the playlist.
func (s *SchedulerService) ClearPlaylist() error {
	s.mu.Lock()
	s.settings.Playlist = []models.PlaylistItem{}
	s.mu.Unlock()
	return s.persist()
}

// --- Scheduler controls ---------------------------------------------------

// Start resolves the enabled playlist against the currently open windows and
// begins switching. Returns false if nothing can be played.
func (s *SchedulerService) Start() (bool, error) {
	open, err := s.windows.List()
	if err != nil {
		return false, err
	}

	s.mu.Lock()
	items := playlist.Resolve(s.settings.Playlist, open)
	interval := s.settings.IntervalSeconds()
	repeat := s.settings.Repeat
	s.mu.Unlock()

	return s.sched.Start(items, interval, repeat), nil
}

// Pause freezes the countdown.
func (s *SchedulerService) Pause() { s.sched.Pause() }

// Resume continues a paused countdown.
func (s *SchedulerService) Resume() { s.sched.Resume() }

// Stop halts switching.
func (s *SchedulerService) Stop() { s.sched.Stop() }

// Next jumps to the next window immediately.
func (s *SchedulerService) Next() { s.sched.Next() }

// Previous jumps to the previous window immediately.
func (s *SchedulerService) Previous() { s.sched.Previous() }

// GetState returns the current scheduler snapshot.
func (s *SchedulerService) GetState() scheduler.Snapshot {
	return s.sched.State()
}

// persist writes the current settings, logging (not failing) on error.
func (s *SchedulerService) persist() error {
	s.mu.Lock()
	settings := s.settings
	s.mu.Unlock()
	if err := s.store.Save(settings); err != nil {
		log.Printf("config save failed: %v", err)
		return err
	}
	return nil
}
