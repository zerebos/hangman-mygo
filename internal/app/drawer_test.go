package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/settings"
	"github.com/zerebos/hangman-mygo/internal/stats"
)

// openStats opens the stats drawer on a window of w by h, once anything the
// resize set moving has settled, and says where the A key was before and
// after.
func openStats(t *testing.T, w, h float32) (a *App, tt *ui.Tester, before, after float32) {
	t.Helper()
	a, tt, _ = tester(t, settings.Settings{})
	tt.Resize(w, h)
	tt.Advance(2 * time.Second)
	keyX := func() float32 {
		r, ok := tt.Find("A")
		if !ok {
			t.Fatal("no A key")
		}
		return r.X
	}
	before = keyX()
	a.showStats.Set(true)
	tt.Frame()
	tt.Advance(2 * time.Second)
	return a, tt, before, keyX()
}

// On a page too narrow to share, the drawer lies over the stage, so the
// keys stay where they were, and the shade beside it closes it.
func TestTheDrawerCoversTheStageOnANarrowPage(t *testing.T) {
	for _, w := range []float32{390, drawerCoversW - 1} {
		a, tt, before, after := openStats(t, w, 844)
		if before != after {
			t.Errorf("%v px: the A key moved from %v to %v under the drawer", w, before, after)
		}
		// The shade shows on the strip of stage left of the drawer.
		tt.ClickAt(ui.Point{X: 10, Y: 300})
		tt.Advance(2 * time.Second)
		if a.showStats.Peek() {
			t.Errorf("%v px: tapping the shade left the drawer open", w)
		}
	}
}

// A window wide enough to share keeps the drawer beside the stage, which
// moves aside for it.
func TestTheDrawerSharesAWideWindow(t *testing.T) {
	for _, w := range []float32{drawerCoversW, 1000} {
		a, tt, before, after := openStats(t, w, 800)
		if before == after {
			t.Errorf("%v px: the stage did not move aside for the drawer", w)
		}
		// The keys shrink to the stage that is left, rather than running under
		// the drawer.
		for letter := 'A'; letter <= 'Z'; letter++ {
			if r, ok := tt.Find(string(letter)); !ok || r.X+r.W > w-drawerW {
				t.Errorf("%v px: the %c key at %+v is not left of the drawer", w, letter, r)
			}
		}
		tt.ClickAt(ui.Point{X: 10, Y: 300})
		tt.Frame()
		if !a.showStats.Peek() {
			t.Errorf("%v px: a click on the stage closed the drawer", w)
		}
	}
}

// The shade darkens the stage, not the drawer over it, so the drawer's own
// background is the same color covering a phone as beside a wide window.
func TestTheShadeLiesUnderTheDrawer(t *testing.T) {
	panel := func(w float32) [4]uint8 {
		_, tt, _, _ := openStats(t, w, 844)
		// A point in the panel's padding, by the right edge.
		px := tt.Image().RGBAAt(int(w)-8, 400)
		return [4]uint8{px.R, px.G, px.B, px.A}
	}
	if narrow, wide := panel(390), panel(1000); narrow != wide {
		t.Errorf("the drawer is %v over a phone's stage and %v beside a wide one", narrow, wide)
	}
}

// statsTester is a window whose lifetime tally has 500 points and 7 words
// won, with the drawer shut.
func statsTester(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	a, tt, _ := tester(t, settings.Settings{Stats: stats.Stats{Points: 500, WordsWon: 7, WordsLost: 3}})
	tt.Frame()
	return a, tt
}

// The drawer's numbers count up from zero as it opens, every time it opens.
func TestTheDrawersNumbersCountUpAsItOpens(t *testing.T) {
	a, tt := statsTester(t)
	for open := range 2 {
		a.showStats.Set(true)
		tt.Frame()
		tt.Advance(statCountDelay + statCount/3)
		if shows(tt, "500") || shows(tt, "70%") {
			t.Errorf("opening %d: the numbers were there at once: %q", open, tt.Texts())
		}
		tt.Advance(2 * time.Second)
		if !shows(tt, "500") || !shows(tt, "70%") || !shows(tt, "7") {
			t.Errorf("opening %d: the numbers never got there: %q", open, tt.Texts())
		}
		a.showStats.Set(false)
		tt.Frame()
		tt.Advance(time.Second)
	}
}

// With reduced motion the numbers are there as the drawer opens.
func TestReducedMotionShowsTheDrawersNumbersAtOnce(t *testing.T) {
	a, tt := statsTester(t)
	tt.SetReduceMotion(true)
	a.showStats.Set(true)
	tt.Frame()
	tt.Advance(statCountDelay)
	if !shows(tt, "500") || !shows(tt, "70%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

// A number that changes once counted shows its new value, rather than
// counting up from zero again.
func TestAWordWonWithTheDrawerOpenAddsToItsNumbers(t *testing.T) {
	a, tt := statsTester(t)
	a.showStats.Set(true)
	tt.Frame()
	tt.Advance(2 * time.Second)
	winWord(a, tt)
	tt.Advance(2 * time.Second)
	if !shows(tt, "8") {
		t.Errorf("words won did not go to 8: %q", tt.Texts())
	}
}
