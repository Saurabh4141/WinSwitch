package scheduler

import (
	"sync"
	"testing"

	"auto-window-switcher/internal/models"
)

// fakeActivator records activations/tab presses and simulates each window's
// tabs as a cycle of titles: SendTab advances the cycle, Title reports the
// current one — so wrapping back to a seen title is observable.
type fakeActivator struct {
	mu        sync.Mutex
	activated []uint64
	tabs      []uint64
	titles    map[uint64][]string
	pos       map[uint64]int
}

func newFake(titles map[uint64][]string) *fakeActivator {
	return &fakeActivator{titles: titles, pos: map[uint64]int{}}
}

func (f *fakeActivator) Activate(h uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.activated = append(f.activated, h)
	return nil
}

func (f *fakeActivator) SendTab(h uint64, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tabs = append(f.tabs, h)
	if ts, ok := f.titles[h]; ok && len(ts) > 0 {
		f.pos[h] = (f.pos[h] + 1) % len(ts)
	}
	return nil
}

func (f *fakeActivator) Title(h uint64) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	ts, ok := f.titles[h]
	if !ok || len(ts) == 0 {
		return ""
	}
	return ts[f.pos[h]]
}

func (f *fakeActivator) last() uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.activated) == 0 {
		return 0
	}
	return f.activated[len(f.activated)-1]
}

// windows builds three simple non-tab playlist items A(10), B(20), C(30).
func windows() []models.PlaylistItem {
	return []models.PlaylistItem{
		{Title: "A", Handle: 10, Enabled: true},
		{Title: "B", Handle: 20, Enabled: true},
		{Title: "C", Handle: 30, Enabled: true},
	}
}

const bigInterval = 3600

func TestStartActivatesFirst(t *testing.T) {
	act := newFake(nil)
	s := New(act)
	defer s.Stop()

	if ok := s.Start(windows(), bigInterval, true); !ok {
		t.Fatal("Start returned false for a non-empty playlist")
	}
	if got := act.last(); got != 10 {
		t.Fatalf("expected first window (10) activated, got %d", got)
	}
	if st := s.State(); st.Status != StateRunning {
		t.Fatalf("expected running, got %s", st.Status)
	}
}

func TestStartEmptyPlaylist(t *testing.T) {
	s := New(newFake(nil))
	if ok := s.Start(nil, bigInterval, true); ok {
		t.Fatal("Start should return false for empty playlist")
	}
}

func TestNextAndPreviousWrap(t *testing.T) {
	act := newFake(nil)
	s := New(act)
	defer s.Stop()
	s.Start(windows(), bigInterval, true)

	s.Next() // -> B (20)
	if got := act.last(); got != 20 {
		t.Fatalf("after Next expected 20, got %d", got)
	}
	s.Next() // -> C (30)
	s.Next() // wraps -> A (10)
	if got := act.last(); got != 10 {
		t.Fatalf("Next past end should wrap to 10, got %d", got)
	}
	s.Previous() // wraps back -> C (30)
	if got := act.last(); got != 30 {
		t.Fatalf("Previous past start should wrap to 30, got %d", got)
	}
}

func TestPauseResumeStop(t *testing.T) {
	s := New(newFake(nil))
	s.Start(windows(), bigInterval, true)

	s.Pause()
	if st := s.State(); st.Status != StatePaused {
		t.Fatalf("expected paused, got %s", st.Status)
	}
	s.Resume()
	if st := s.State(); st.Status != StateRunning {
		t.Fatalf("expected running, got %s", st.Status)
	}
	s.Stop()
	if st := s.State(); st.Status != StateStopped {
		t.Fatalf("expected stopped, got %s", st.Status)
	}
}

// setupRunning wires a scheduler into the running state WITHOUT starting the
// ticker goroutine, so step() can be driven synchronously and deterministically.
func setupRunning(act Activator, items []models.PlaylistItem, interval int, repeat bool) *Scheduler {
	s := New(act)
	s.items = items
	s.interval = interval
	s.repeat = repeat
	s.winIndex = 0
	s.status = StateRunning
	s.landWindow(items[0])
	return s
}

func TestTabCyclesThenAdvancesOnWrap(t *testing.T) {
	TabSettleDelay = 0
	act := newFake(map[uint64][]string{
		10: {"A-tab1", "A-tab2", "A-tab3"}, // 3 distinct tabs, then wraps
	})
	items := []models.PlaylistItem{
		{Title: "Editor", Handle: 10, Enabled: true, SwitchTabs: true, TabCount: 10, TabShortcut: "ctrl+tab"},
		{Title: "Other", Handle: 20, Enabled: true},
	}
	s := setupRunning(act, items, 5, true)

	s.step() // tab -> A-tab2
	if s.winIndex != 0 || s.tabPos != 2 {
		t.Fatalf("step1: expected win0/tab2, got win%d/tab%d", s.winIndex, s.tabPos)
	}
	s.step() // tab -> A-tab3
	if s.winIndex != 0 || s.tabPos != 3 {
		t.Fatalf("step2: expected win0/tab3, got win%d/tab%d", s.winIndex, s.tabPos)
	}
	s.step() // tab wraps to A-tab1 (seen) -> advance to window 20
	if s.winIndex != 1 {
		t.Fatalf("step3: expected wrap to advance to win1, got win%d", s.winIndex)
	}
}

func TestSingleTabAdvancesImmediately(t *testing.T) {
	TabSettleDelay = 0
	act := newFake(map[uint64][]string{
		10: {"only-tab"}, // one tab: next-tab wraps instantly
	})
	items := []models.PlaylistItem{
		{Title: "App", Handle: 10, Enabled: true, SwitchTabs: true, TabCount: 10, TabShortcut: "ctrl+tab"},
		{Title: "Other", Handle: 20, Enabled: true},
	}
	s := setupRunning(act, items, 5, true)

	s.step() // only one tab -> wrap detected -> advance
	if s.winIndex != 1 {
		t.Fatalf("single-tab app should advance immediately, got win%d", s.winIndex)
	}
}

func TestTabCountCapsCycling(t *testing.T) {
	TabSettleDelay = 0
	act := newFake(map[uint64][]string{
		10: {"t1", "t2", "t3", "t4", "t5"}, // 5 tabs available
	})
	items := []models.PlaylistItem{
		{Title: "App", Handle: 10, Enabled: true, SwitchTabs: true, TabCount: 2, TabShortcut: "ctrl+tab"},
		{Title: "Other", Handle: 20, Enabled: true},
	}
	s := setupRunning(act, items, 5, true)

	// TabCount 2 means at most 2 tabs shown: one step advances to tab2, the
	// next must move to the window even though more tabs exist.
	s.step()
	if s.winIndex != 0 || s.tabPos != 2 {
		t.Fatalf("expected win0/tab2, got win%d/tab%d", s.winIndex, s.tabPos)
	}
	s.step()
	if s.winIndex != 1 {
		t.Fatalf("TabCount cap should force advance to win1, got win%d", s.winIndex)
	}
}
