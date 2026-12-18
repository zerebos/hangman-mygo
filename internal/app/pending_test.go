//go:build ignore

package app

// The tests below wait for the parts of the view they use. Each moves back
// to the file named above it once that part is ported.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
	"github.com/zerebos/hangman-mygo/internal/settings"
	"github.com/zerebos/hangman-mygo/internal/stats"
)

// view_test.go: the summary.
// The last word's result shows first; Enter opens the summary, whose numbers
// count up to the match's, and Enter again plays the difficulty again.
func TestAMatchEndsOnItsSummaryAndEnterPlaysItAgain(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	for a.game.WordNumber() < a.game.TotalWords() {
		tt.Key(ui.Cmd, giveUpKey)
		tt.Key(0, ui.KeyEnter)
	}
	tt.Key(ui.Cmd, giveUpKey)
	tt.Advance(time.Second)
	if a.summaryShown || !tt.HasText("See the match") {
		t.Fatalf("the last word skipped its result: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(3 * time.Second)
	if !a.summaryShown || !tt.HasText("You lost the match") || !tt.HasText("10") {
		t.Fatalf("summary %q", tt.Texts())
	}
	if tt.FramePending() {
		t.Error("the summary kept asking for frames once its numbers had counted up")
	}
	tt.Key(0, ui.KeyEnter)
	if a.summaryShown || a.game.IsMatchOver() || a.game.WordNumber() != 1 || a.game.Difficulty() != game.Easy {
		t.Errorf("after Play again: summary %v, word %d", a.summaryShown, a.game.WordNumber())
	}
}

// A won match throws confetti, and the confetti settles too.
func TestAWonMatchThrowsConfettiThatLands(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	g, err := game.FromWordsWithSeed(1, "AB")
	if err != nil {
		t.Fatal(err)
	}
	a.game = g
	tt.Key(0, ui.KeyA)
	tt.Key(0, ui.KeyB)
	tt.Key(0, ui.KeyEnter)
	if !a.summaryShown || len(a.confetti) == 0 {
		t.Fatalf("summary %v, confetti %d", a.summaryShown, len(a.confetti))
	}
	tt.Advance(4 * time.Second)
	if tt.FramePending() {
		t.Error("the confetti never landed")
	}
}

// A list loaded this session can be played again from its summary.
func TestAWordListOfYourOwnCanBePlayedAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.json")
	if err := os.WriteFile(path, []byte(`{"name":"Pets","words":[{"word":"Cat"},{"word":"Dog"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a := New(settings.Settings{}, Options{PickFile: func(done func(string, error)) { done(ReadFile(path)) }})
	tt := ui.NewTester(a.View, 1000, 800)
	tt.Key(ui.Cmd, ui.KeyO)
	for !a.game.IsMatchOver() {
		tt.Key(ui.Cmd, giveUpKey)
		// On the last word, Enter opens the summary.
		tt.Key(0, ui.KeyEnter)
	}
	tt.Advance(time.Second)
	if !a.summaryShown || !tt.HasText("Play Pets again") {
		t.Fatalf("summary %v, texts %q", a.summaryShown, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if a.game.IsMatchOver() || a.game.PackName() != "Pets" || a.game.WordNumber() != 1 || a.session.MatchPoints() != 0 {
		t.Errorf("after Play again: over %v, pack %q, word %d", a.game.IsMatchOver(), a.game.PackName(), a.game.WordNumber())
	}
}

// A window with no way to ask for a file, as in a browser, offers no Open
// word list anywhere, and one that can offers it on the board and on the
// summary alike.
func TestOpenWordListShowsOnlyWhereFilesCanBeOpened(t *testing.T) {
	pick := func(done func(string, error)) {}
	for _, picker := range []func(func(string, error)){nil, pick} {
		a := New(settings.Settings{}, Options{PickFile: picker})
		tt := ui.NewTester(a.View, 1000, 800)
		offered := picker != nil
		if got := tt.HasText(shortcutOpenWordList.label()); got != offered {
			t.Errorf("picker %v: the legend lists Open a word list: %v", offered, got)
		}
		for a.game.WordNumber() < a.game.TotalWords() {
			tt.Key(ui.Cmd, giveUpKey)
			tt.Key(0, ui.KeyEnter)
		}
		tt.Key(ui.Cmd, giveUpKey)
		tt.Key(0, ui.KeyEnter)
		tt.Advance(3 * time.Second)
		if !a.summaryShown {
			t.Fatalf("picker %v: no summary", offered)
		}
		if got := tt.HasText("Open word list…"); got != offered {
			t.Errorf("picker %v: the summary offers Open word list: %v", offered, got)
		}
	}
}

// motion_test.go: the theme fade.
// Switching between light and dark fades the window through the colors in
// between, and arrives exactly on the other theme. With less motion asked
// for it switches at once.
func TestTheThemeFadesBetweenLightAndDark(t *testing.T) {
	// A point of bare background, left of the stage.
	background := func(tt *ui.Tester) int {
		return int(tt.Image().RGBAAt(4, 400).R)
	}
	a, tt, _ := tester(t, settings.Settings{})
	dark := background(tt)
	a.toggleTheme()
	tt.Frame()
	tt.Advance(themeFade / 2)
	mid := background(tt)
	tt.Advance(time.Second)
	light := background(tt)
	if !(dark < mid && mid < light) {
		t.Errorf("background went %d, %d, %d: not a fade from dark to light", dark, mid, light)
	}
	if light != 255 {
		t.Errorf("the light theme's background is %d, not white", light)
	}

	// The keys fade with the background rather than holding their color
	// until it is over: a button eases its own colors, which kept
	// restarting while the theme changed under it.
	a, tt, _ = tester(t, settings.Settings{})
	key, ok := tt.Find("Q")
	if !ok {
		t.Fatal("no Q key")
	}
	face := func() int { return int(tt.Image().RGBAAt(int(key.X+6), int(key.Y+6)).R) }
	before := face()
	a.toggleTheme()
	tt.Frame()
	tt.Advance(themeFade * 3 / 4)
	if got := face(); got < before+60 {
		t.Errorf("three quarters through the fade a key is at %d, from %d: it is not fading", got, before)
	}

	a, tt, _ = tester(t, settings.Settings{})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a.toggleTheme()
	tt.Frame()
	if got := background(tt); got != 255 {
		t.Errorf("with less motion the background is %d at once, not white", got)
	}
}
