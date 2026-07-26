package scheduler

import (
	"testing"
	"time"

	"auto-window-switcher/internal/models"
)

// TestTimerAdvances proves the countdown loop actually fires: with a 1s
// interval the scheduler should move off the first window on its own within a
// couple of seconds, without any manual Next() call.
func TestTimerAdvances(t *testing.T) {
	TabSettleDelay = 0
	act := newFake(nil)
	s := New(act)
	defer s.Stop()

	if ok := s.Start(windows(), 1, true); !ok {
		t.Fatal("Start returned false")
	}

	deadline := time.After(4 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatalf("timer never advanced; activations: %v", act.activated)
		default:
			act.mu.Lock()
			advanced := len(act.activated) >= 2 && act.activated[1] == 20
			act.mu.Unlock()
			if advanced {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}

// TestTimerSendsTabKey proves the timer drives tab cycling on a tab-switch
// window without manual input.
func TestTimerSendsTabKey(t *testing.T) {
	TabSettleDelay = 0
	act := newFake(map[uint64][]string{
		10: {"t1", "t2", "t3"},
	})
	s := New(act)
	defer s.Stop()

	s.Start([]models.PlaylistItem{
		{Title: "Editor", Handle: 10, Enabled: true, SwitchTabs: true, TabCount: 10, TabShortcut: "ctrl+tab"},
	}, 1, true)

	deadline := time.After(4 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("tab keystroke was never sent by the timer")
		default:
			act.mu.Lock()
			sent := len(act.tabs) >= 1
			act.mu.Unlock()
			if sent {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}
