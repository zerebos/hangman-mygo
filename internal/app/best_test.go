package app

import (
	"testing"
	"time"

	"github.com/zerebos/hangman-mygo/internal/sounds"
)

func TestOnlyBeatingABestThatWasThereIsANewBest(t *testing.T) {
	for _, tc := range []struct {
		before, after uint32
		want          bool
	}{
		{0, 1, false}, // the first win sets the first best
		{2, 2, false}, // a tie, or a win below the best
		{2, 3, true},
	} {
		if got := isNewBest(tc.before, tc.after); got != tc.want {
			t.Errorf("best %d to %d: %v", tc.before, tc.after, got)
		}
	}
}

// The Best chip holds the beaten record a moment after the win, then takes
// the new one and pops, with a chime, and asks for no frames after.
func TestANewBestPopsTheBestChipWithAChime(t *testing.T) {
	a, tt, cues := onAStreak(t, 2, 2)
	winWord(a, tt)
	if !cues.heard(sounds.Wood.NewBest()) {
		t.Error("the new best played no chime")
	}
	tt.Advance(newBestDelay / 2)
	if m := a.best.Peek(); shownBest(m, 3) != 2 || a.bestPops.Peek() != 0 || !shows(tt, "2") {
		t.Errorf("before its moment: held %+v, pops %d, texts %q", m, a.bestPops.Peek(), tt.Texts())
	}
	tt.Advance(newBestDelay)
	if m := a.best.Peek(); m != (bestMoment{}) || a.bestPops.Peek() != 1 || !shows(tt, "3") {
		t.Errorf("after its moment: held %+v, pops %d, texts %q", m, a.bestPops.Peek(), tt.Texts())
	}
	tt.Advance(3 * time.Second)
	if tt.FrameRequested() || a.bestPops.Peek() != 1 {
		t.Errorf("frames still asked for %v, pops %d", tt.FrameRequested(), a.bestPops.Peek())
	}
}

// A win that only ties the best, or sets the very first one, is no record.
func TestATieOrAFirstBestIsNoMoment(t *testing.T) {
	for _, tc := range []struct{ streak, best uint32 }{{1, 2}, {0, 0}} {
		a, tt, cues := onAStreak(t, tc.streak, tc.best)
		winWord(a, tt)
		tt.Advance(2 * newBestDelay)
		if cues.heard(sounds.Wood.NewBest()) || a.bestPops.Peek() != 0 {
			t.Errorf("streak %d, best %d: chimed %v, pops %d", tc.streak, tc.best, cues.heard(sounds.Wood.NewBest()), a.bestPops.Peek())
		}
	}
}

// With reduced motion the chip shows the record at once and does not pop,
// but the chime still plays, because a sound is not motion.
func TestReducedMotionShowsTheNewBestAtOnce(t *testing.T) {
	a, tt, cues := onAStreak(t, 2, 2)
	tt.SetReduceMotion(true)
	winWord(a, tt)
	tt.Frame()
	if m := a.best.Peek(); m != (bestMoment{}) || a.bestPops.Peek() != 0 || !cues.heard(sounds.Wood.NewBest()) || !shows(tt, "3") {
		t.Errorf("held %+v, pops %d, chimed %v, texts %q", m, a.bestPops.Peek(), cues.heard(sounds.Wood.NewBest()), tt.Texts())
	}
}

// Resetting the stats before the moment drops it, rather than popping a
// record that is gone.
func TestResettingTheStatsDropsTheMoment(t *testing.T) {
	a, tt, _ := onAStreak(t, 2, 2)
	winWord(a, tt)
	a.resetStats()
	tt.Advance(2 * newBestDelay)
	if m := a.best.Peek(); a.bestPops.Peek() != 0 || m != (bestMoment{}) {
		t.Errorf("pops %d, held %+v", a.bestPops.Peek(), m)
	}
}
