package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/settings"
)

func TestTheChipLeavesOutOnlyThePointsOnTheirWay(t *testing.T) {
	for _, tc := range []struct {
		phase pointsPhase
		want  uint32
	}{
		{pointsNone, 140},
		{pointsInCard, 100},
		{pointsFlying, 100},
		{pointsLanded, 140},
	} {
		if got := shownScore(pointsFlight{points: 40, phase: tc.phase}, 140); got != tc.want {
			t.Errorf("phase %v: the chip shows %d, want %d", tc.phase, got, tc.want)
		}
	}
}

// The Score chip keeps the old score while the points are in the card and
// on their way, takes them as they land, and asks for no frames after.
func TestTheScoreTakesTheWordsPointsAsTheyLand(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	winWord(a, tt)
	total := a.session.MatchPoints()
	label := a.points.Peek().label()
	if total == 0 || label != fmt.Sprintf("+%d", total) {
		t.Fatalf("score %d, points %q", total, label)
	}
	tt.Advance(pointsHold / 2)
	if !shows(tt, label) || shows(tt, fmt.Sprint(total)) {
		t.Errorf("in the card: texts %q", tt.Texts())
	}
	tt.Advance(pointsHold/2 + pointsTravel/2)
	if p := a.points.Peek().phase; p != pointsFlying || shows(tt, fmt.Sprint(total)) {
		t.Errorf("on the way: phase %v, texts %q", p, tt.Texts())
	}
	tt.Advance(pointsTravel)
	if p := a.points.Peek().phase; p != pointsLanded || a.landings.Peek() != 1 || !shows(tt, fmt.Sprint(total)) {
		t.Errorf("landed: phase %v, landings %d, texts %q", p, a.landings.Peek(), tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("the chip kept asking for frames once the points had landed")
	}
	if n := a.landings.Peek(); n != 1 {
		t.Errorf("the chip popped %d times for one word", n)
	}
}

// The copy flies from the card up to the chip rather than appearing there:
// a quarter of the way, it is between the two.
func TestThePointsFlyFromTheCardToTheChip(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	winWord(a, tt)
	label := a.points.Peek().label()
	tt.Advance(pointsHold / 2)
	card, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q in the card", label)
	}
	score, _ := tt.Find("Score")
	tt.Advance(pointsHold/2 + pointsTravel/4)
	// The header comes first, so this is the copy, not the card's points.
	copy, _ := tt.Find(label)
	if copy.Y >= card.Y-20 || copy.Y <= score.Y+score.H {
		t.Errorf("a quarter of the way, the copy is at %+v, from the card at %+v to the chip at %+v", copy, card, score)
	}
}

// The card keeps showing what the word earned after its copy has flown, so
// the points are still there to read.
func TestTheCardKeepsThePointsAfterTheyFly(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	winWord(a, tt)
	label := a.points.Peek().label()
	tt.Advance(pointsHold + pointsTravel/2)
	if n := count(tt, label); n != 2 {
		t.Errorf("on the way: %d copies of %q, want the card's and the flight's", n, label)
	}
	tt.Advance(pointsTravel + time.Second)
	if n := count(tt, label); n != 1 {
		t.Errorf("landed: %d copies of %q, want the card's", n, label)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(2 * time.Second)
	if shows(tt, label) {
		t.Error("the next word's board still shows the last word's points")
	}
}

// Enter during the hold deals the next word, and the points leave the card
// at once instead of leaving with it.
func TestTheNextWordSendsThePointsOnTheirWay(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	winWord(a, tt)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyEnter)
	if p := a.points.Peek().phase; p != pointsFlying {
		t.Errorf("after Enter the points are %v", p)
	}
	tt.Advance(pointsTravel + 100*time.Millisecond)
	if p := a.points.Peek().phase; p != pointsLanded || a.landings.Peek() != 1 {
		t.Errorf("phase %v, landings %d", p, a.landings.Peek())
	}
}

// A new match starts the score over, so the points of the last one are
// dropped rather than taken off a score that no longer has them, and the
// timer that would move them on is stopped.
func TestANewMatchDropsThePointsOnTheirWay(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	winWord(a, tt)
	a.setDifficulty(a.game.Difficulty() + 1)
	tt.Frame()
	if f := a.points.Peek(); f != (pointsFlight{}) {
		t.Errorf("points %+v", f)
	}
	tt.Advance(3 * time.Second)
	if a.landings.Peek() != 0 {
		t.Error("points the new match dropped landed in its chip")
	}
}

// With reduced motion nothing flies: the points stay in the card and the
// chip has them at once.
func TestReducedMotionKeepsThePointsInTheCard(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	tt.SetReduceMotion(true)
	winWord(a, tt)
	total := a.session.MatchPoints()
	tt.Frame()
	if !shows(tt, a.points.Peek().label()) || !shows(tt, fmt.Sprint(total)) {
		t.Errorf("texts %q", tt.Texts())
	}
	tt.Advance(3 * time.Second)
	if a.landings.Peek() != 0 {
		t.Error("the chip popped with less motion")
	}
}

// The Score chip swells as the points land, and the Best chip as it takes
// a new record. Checked part way, because a chip that never popped looks
// the same at rest.
func TestTheChipsPopAsSomethingLandsInThem(t *testing.T) {
	a, tt, _ := onAStreak(t, 2, 2)
	tt.Frame()
	width := func(s string) float32 {
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("no %q", s)
		}
		return r.W
	}
	score, best := width("Score"), width("Best")
	winWord(a, tt)
	// The pop is at its fullest 90 ms in (chipPop).
	tt.Advance(newBestDelay + 90*time.Millisecond)
	if got := width("Best"); got < best*1.08 {
		t.Errorf("the Best chip is %v wide as it takes the record, %v at rest", got, best)
	}
	tt.Advance(pointsHold + pointsTravel - newBestDelay)
	if got := width("Score"); got < score*1.08 {
		t.Errorf("the Score chip is %v wide as the points land, %v at rest", got, score)
	}
	tt.Advance(time.Second)
	if got := width("Score"); got != score {
		t.Errorf("the Score chip is %v wide once it has popped, %v before", got, score)
	}
}
