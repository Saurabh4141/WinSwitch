// Package scheduler drives the single global switch timer. It is completely
// decoupled from the Windows API: it acts on windows through the injected
// Activator interface and reports progress through a listener callback, so it
// can be unit-tested and never imports OS or UI code.
//
// Tab cycling is dynamic. When the rotation lands on a window that opts into
// tab switching, each subsequent turn sends the app's "next tab" shortcut and
// then reads the window title. Because browsers, VS Code and Explorer all put
// the active tab in the title, a title we have already seen this visit means
// the tabs have wrapped around — so there are no new tabs and we move on to
// the next window. This needs no per-app knowledge and avoids re-showing the
// same window when it has fewer tabs than configured.
package scheduler

import (
	"sync"
	"time"

	"auto-window-switcher/internal/models"
)

// TabSettleDelay is how long to wait after sending a "next tab" keystroke
// before reading the (updated) window title. Overridable in tests.
var TabSettleDelay = 220 * time.Millisecond

// State is the lifecycle state of the scheduler.
type State string

const (
	StateStopped State = "stopped"
	StateRunning State = "running"
	StatePaused  State = "paused"
)

// Activator performs the OS side effects the scheduler needs. Implemented by
// the window service so the scheduler stays OS-agnostic.
type Activator interface {
	Activate(handle uint64) error
	SendTab(handle uint64, shortcut string) error
	Title(handle uint64) string
}

// Snapshot is the observable state pushed to the listener on every change and
// every one-second countdown tick. It is JSON/TS friendly for the frontend.
type Snapshot struct {
	Status           State                `json:"status"`
	CurrentIndex     int                  `json:"currentIndex"`
	Current          *models.PlaylistItem `json:"current"`
	Next             *models.PlaylistItem `json:"next"`
	CurrentTab       int                  `json:"currentTab"`
	CurrentTabTotal  int                  `json:"currentTabTotal"`
	RemainingSeconds int                  `json:"remainingSeconds"`
	IntervalSeconds  int                  `json:"intervalSeconds"`
	Repeat           bool                 `json:"repeat"`
	PlaylistLength   int                  `json:"playlistLength"`
}

// Scheduler runs the switch loop on its own goroutine.
type Scheduler struct {
	mu        sync.Mutex
	activator Activator
	listener  func(Snapshot)

	status   State
	interval int // seconds
	repeat   bool
	items    []models.PlaylistItem

	winIndex  int             // current playlist window
	tabPos    int             // 1-based tab position within the current window
	seen      map[string]bool // titles already shown this visit (for wrap detection)
	remaining int

	stopCh chan struct{}
	doneCh chan struct{}
}

// New creates a stopped scheduler that acts on windows via the given Activator.
func New(activator Activator) *Scheduler {
	return &Scheduler{activator: activator, status: StateStopped, seen: map[string]bool{}}
}

// SetListener registers a callback invoked (outside the lock) on every state
// change and countdown tick.
func (s *Scheduler) SetListener(fn func(Snapshot)) {
	s.mu.Lock()
	s.listener = fn
	s.mu.Unlock()
}

// maxTabsFor is the upper bound on tabs to cycle for an item; the rotation may
// stop earlier if the tabs wrap around first.
func maxTabsFor(item models.PlaylistItem) int {
	if item.SwitchTabs && item.TabCount >= 1 {
		return item.TabCount
	}
	return 1
}

// Start (re)starts the loop over the given resolved, enabled playlist items.
// Any previous run is stopped first. Returns false if there is nothing to play.
func (s *Scheduler) Start(items []models.PlaylistItem, intervalSeconds int, repeat bool) bool {
	s.Stop()

	s.mu.Lock()
	if len(items) == 0 || intervalSeconds < 1 {
		s.mu.Unlock()
		return false
	}
	s.items = append([]models.PlaylistItem(nil), items...)
	s.interval = intervalSeconds
	s.repeat = repeat
	s.winIndex = 0
	s.remaining = intervalSeconds
	s.status = StateRunning
	s.stopCh = make(chan struct{})
	s.doneCh = make(chan struct{})
	first := s.items[0]
	s.mu.Unlock()

	go s.run(s.stopCh, s.doneCh)

	s.landWindow(first)
	s.mu.Lock()
	snap := s.snapshotLocked()
	s.mu.Unlock()
	s.notify(snap)
	return true
}

// Pause freezes the countdown without losing position.
func (s *Scheduler) Pause() {
	s.mu.Lock()
	if s.status == StateRunning {
		s.status = StatePaused
	}
	snap := s.snapshotLocked()
	s.mu.Unlock()
	s.notify(snap)
}

// Resume continues a paused countdown.
func (s *Scheduler) Resume() {
	s.mu.Lock()
	if s.status == StatePaused {
		s.status = StateRunning
	}
	snap := s.snapshotLocked()
	s.mu.Unlock()
	s.notify(snap)
}

// Stop halts the loop and resets to the stopped state.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	stop, done := s.stopCh, s.doneCh
	running := s.status != StateStopped && stop != nil
	if running {
		s.status = StateStopped
		s.stopCh = nil
	}
	s.mu.Unlock()

	if running {
		close(stop)
		<-done
	}

	s.mu.Lock()
	s.winIndex = 0
	s.tabPos = 1
	s.remaining = 0
	s.seen = map[string]bool{}
	snap := s.snapshotLocked()
	s.mu.Unlock()
	s.notify(snap)
}

// Next jumps to the following window immediately and resets the countdown.
func (s *Scheduler) Next() { s.jump(+1) }

// Previous jumps to the preceding window immediately and resets the countdown.
func (s *Scheduler) Previous() { s.jump(-1) }

func (s *Scheduler) jump(delta int) {
	s.mu.Lock()
	if s.status == StateStopped || len(s.items) == 0 {
		s.mu.Unlock()
		return
	}
	n := len(s.items)
	s.winIndex = ((s.winIndex+delta)%n + n) % n
	s.remaining = s.interval
	item := s.items[s.winIndex]
	s.mu.Unlock()

	s.landWindow(item)
	s.mu.Lock()
	snap := s.snapshotLocked()
	s.mu.Unlock()
	s.notify(snap)
}

// run is the countdown goroutine. It ticks once per second; the tick drives
// the UI countdown and, on reaching zero, moves to the next tab or window.
func (s *Scheduler) run(stop, done chan struct{}) {
	defer close(done)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			s.mu.Lock()
			if s.status != StateRunning {
				snap := s.snapshotLocked()
				s.mu.Unlock()
				s.notify(snap)
				continue
			}
			s.remaining--
			if s.remaining > 0 {
				snap := s.snapshotLocked()
				s.mu.Unlock()
				s.notify(snap)
				continue
			}
			s.mu.Unlock()

			if !s.step() {
				s.mu.Lock()
				s.status = StateStopped
				s.stopCh = nil
				snap := s.snapshotLocked()
				s.mu.Unlock()
				s.notify(snap)
				return
			}

			s.mu.Lock()
			snap := s.snapshotLocked()
			s.mu.Unlock()
			s.notify(snap)
		}
	}
}

// step performs one move: advance a tab on the current window if it still has
// unseen tabs, otherwise move to the next window. Returns false when repeat is
// off and the playlist is exhausted. OS calls happen outside the lock.
func (s *Scheduler) step() bool {
	s.mu.Lock()
	if len(s.items) == 0 {
		s.mu.Unlock()
		return false
	}
	cur := s.items[s.winIndex]
	canTab := s.activator != nil && cur.Handle != 0 &&
		cur.SwitchTabs && s.tabPos < maxTabsFor(cur)
	handle := cur.Handle
	shortcut := cur.TabShortcut
	s.mu.Unlock()

	if canTab {
		_ = s.activator.Activate(handle)
		_ = s.activator.SendTab(handle, shortcut)
		time.Sleep(TabSettleDelay)
		newTitle := s.activator.Title(handle)

		s.mu.Lock()
		if newTitle == "" || s.seen[newTitle] {
			// Wrapped around (or title unreadable) → no new tabs, move on.
			cont := s.advanceWindowLocked()
			if !cont {
				s.mu.Unlock()
				return false
			}
			item := s.items[s.winIndex]
			s.remaining = s.interval
			s.mu.Unlock()
			s.landWindow(item)
			return true
		}
		s.seen[newTitle] = true
		s.tabPos++
		s.remaining = s.interval
		s.mu.Unlock()
		return true
	}

	s.mu.Lock()
	cont := s.advanceWindowLocked()
	if !cont {
		s.mu.Unlock()
		return false
	}
	item := s.items[s.winIndex]
	s.remaining = s.interval
	s.mu.Unlock()
	s.landWindow(item)
	return true
}

// advanceWindowLocked moves winIndex to the next window, honouring repeat.
// Returns false when repeat is off and the playlist is exhausted. Caller holds
// the lock.
func (s *Scheduler) advanceWindowLocked() bool {
	if len(s.items) == 0 {
		return false
	}
	if s.winIndex+1 >= len(s.items) {
		if !s.repeat {
			return false
		}
		s.winIndex = 0
		return true
	}
	s.winIndex++
	return true
}

// landWindow activates a window and seeds the tab-cycle state with its current
// title. OS calls happen outside the lock.
func (s *Scheduler) landWindow(item models.PlaylistItem) {
	title := ""
	if s.activator != nil && item.Handle != 0 {
		_ = s.activator.Activate(item.Handle)
		if item.SwitchTabs {
			time.Sleep(TabSettleDelay)
			title = s.activator.Title(item.Handle)
		}
	}
	s.mu.Lock()
	s.tabPos = 1
	s.seen = map[string]bool{}
	if title != "" {
		s.seen[title] = true
	}
	s.mu.Unlock()
}

func (s *Scheduler) notify(snap Snapshot) {
	s.mu.Lock()
	fn := s.listener
	s.mu.Unlock()
	if fn != nil {
		fn(snap)
	}
}

// State returns the current snapshot.
func (s *Scheduler) State() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked()
}

// snapshotLocked builds a Snapshot. Caller holds the lock.
func (s *Scheduler) snapshotLocked() Snapshot {
	snap := Snapshot{
		Status:           s.status,
		CurrentIndex:     s.winIndex,
		RemainingSeconds: s.remaining,
		IntervalSeconds:  s.interval,
		Repeat:           s.repeat,
		PlaylistLength:   len(s.items),
	}
	if s.status == StateStopped {
		snap.CurrentIndex = 0
		snap.RemainingSeconds = 0
		return snap
	}
	if s.winIndex >= 0 && s.winIndex < len(s.items) {
		cur := s.items[s.winIndex]
		snap.Current = &cur
		if cur.SwitchTabs {
			snap.CurrentTab = s.tabPos
		}
	}
	if len(s.items) > 0 {
		nextIdx := s.winIndex + 1
		if nextIdx >= len(s.items) {
			if s.repeat {
				nextIdx = 0
			} else {
				nextIdx = -1
			}
		}
		if nextIdx >= 0 {
			nxt := s.items[nextIdx]
			snap.Next = &nxt
		}
	}
	return snap
}
