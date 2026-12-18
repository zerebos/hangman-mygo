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

// view_test.go: the drawer and the Reset question.
func TestTheResetQuestionKeepsTheBoardOutOfItsWay(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{Stats: stats.Stats{Points: 500, WordsWon: 3, BestStreak: 3}})
	a.showStats = true
	tt.Frame()
	// The drawer springs open.
	tt.Advance(time.Second)
	if err := tt.Click("Reset stats"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(resetTitle) {
		t.Fatalf("no question on screen: %q", tt.Texts())
	}
	// A letter typed at the question is not guessed on the board behind it.
	tt.Key(0, ui.KeyE)
	tt.Key(ui.Cmd, ui.KeyH)
	if a.game.Guessed() != 0 {
		t.Errorf("the board took %q through the dialog", a.game.Guessed())
	}
	if err := tt.Click(resetCancel); err != nil {
		t.Fatal(err)
	}
	if a.session.Stats().Points != 500 {
		t.Fatal("Keep them threw the stats away")
	}
	if err := tt.Click("Reset stats"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(resetOK); err != nil {
		t.Fatal(err)
	}
	if !a.session.Stats().IsEmpty() {
		t.Errorf("stats %+v after Reset", *a.session.Stats())
	}
}

// view_test.go: the difficulty menu.
func TestPickingADifficultyStartsAMatchOnIt(t *testing.T) {
	a, tt, path := tester(t, settings.Settings{})
	chooseDifficulty(t, a, tt, "Insane")
	if a.game.Difficulty() != game.Insane || a.game.GuessBudget() != 6 {
		t.Fatalf("difficulty %v, budget %d", a.game.Difficulty(), a.game.GuessBudget())
	}
	saved := settings.Load(path)
	if game.Difficulty(saved.Difficulty) != game.Insane || saved.InFlight == nil {
		t.Errorf("saved %+v", saved)
	}
	// The pill already selected does nothing mid-match.
	word := a.game.Word()
	tt.Key(0, ui.KeyQ)
	chooseDifficulty(t, a, tt, "Insane")
	if a.game.Word() != word || !a.game.Guessed().Has('Q') {
		t.Error("re-clicking the difficulty in play threw the word away")
	}
}

func TestSwitchingMidWordChargesTheWordAndSaysSo(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	word := a.game.Word()
	tt.Key(0, wrongKey(a.game))
	chooseDifficulty(t, a, tt, "Hard")
	if a.session.Stats().WordsLost != 1 || a.session.Stats().ForDifficulty(game.Easy).WordsLost != 1 {
		t.Error("the abandoned word was not charged to Easy")
	}
	if !tt.HasText("Leaving " + word + " counts as a loss in my book.") {
		t.Errorf("texts %q", tt.Texts())
	}
}

// chooseDifficulty opens the difficulty dropdown and chooses label from it.
//
// The dropdown's own button shows the difficulty in play, so its item cannot
// be found by its text. The items are rows of one height in menu order, so
// the target's row is worked out from two items that are not the one in play.
func chooseDifficulty(t *testing.T, a *App, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(subtitle(a.game)); err != nil {
		t.Fatal(err)
	}
	var rows []int
	for i, d := range game.Difficulties {
		if d != a.game.Difficulty() {
			rows = append(rows, i)
		}
	}
	first, ok1 := tt.Find(game.Difficulties[rows[0]].Label())
	second, ok2 := tt.Find(game.Difficulties[rows[1]].Label())
	if !ok1 || !ok2 {
		t.Fatalf("the menu did not open: %q", tt.Texts())
	}
	step := (second.Y - first.Y) / float32(rows[1]-rows[0])
	target := 0
	for i, d := range game.Difficulties {
		if d.Label() == label {
			target = i
		}
	}
	tt.ClickAt(first.X+first.W/2, first.Y+first.H/2+step*float32(target-rows[0]))
	if tt.HasText(game.Difficulties[rows[0]].Label()) && game.Difficulties[rows[0]].Label() != subtitle(a.game) {
		t.Fatalf("the menu is still open after choosing %q", label)
	}
}

// view_test.go: the header's subtitle.
func TestLoadingAWordListToastsWhatItLoaded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.txt")
	if err := os.WriteFile(path, []byte("Alpha\nOmega\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := New(settings.Settings{}, Options{PickFile: func(done func(string, error)) { done(ReadFile(path)) }})
	tt := ui.NewTester(a.View, 1000, 800)
	tt.Key(ui.Cmd, ui.KeyO)
	tt.Frame()
	if a.game.Difficulty() != game.NoDifficulty || !tt.HasText("Loaded 2 words. New match!") {
		t.Errorf("texts %q", tt.Texts())
	}
	if !tt.HasText(customListSubtitle) {
		t.Error("the title bar does not say a list of your own is in play")
	}
}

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

// view_test.go: the window controls.
// fakeWindow records what the header's window controls asked of it.
type fakeWindow struct {
	maximized         bool
	minimized, closed int
}

func (w *fakeWindow) Minimize()         { w.minimized++ }
func (w *fakeWindow) Maximize()         { w.maximized = true }
func (w *fakeWindow) Unmaximize()       { w.maximized = false }
func (w *fakeWindow) IsMaximized() bool { return w.maximized }
func (w *fakeWindow) Close()            { w.closed++ }

func TestTheHeadersWindowControlsWorkTheWindow(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	if tt.HasText("Minimize") {
		t.Fatal("controls drawn with no window to control")
	}
	w := &fakeWindow{}
	a.SetWindow(w)
	tt.Frame()
	for _, label := range []string{"Minimize", "Maximize", "Restore", "Close"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}
	if w.minimized != 1 || w.maximized || w.closed != 1 {
		t.Errorf("window %+v", *w)
	}
}

// short_test.go: the header's chips and wordmark.
// fits reports whether the text s is on screen, whole.
func fits(t *testing.T, tt *ui.Tester, w, h int, s string) {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Errorf("%dx%d: no %q", w, h, s)
		return
	}
	if r.X < 0 || r.Y < 0 || r.X+r.W > float32(w)+0.5 || r.Y+r.H > float32(h)+0.5 {
		t.Errorf("%dx%d: %q at %+v runs off the page", w, h, s, r)
	}
}

// A phone held sideways fits the whole board, the actions under the keys
// included, and the result card once the word is won. On the narrowest of
// them the chips stay in the bar, and the wordmark makes room.
func TestAPhoneOnItsSideFitsTheWholeBoard(t *testing.T) {
	// The longest words of the bundled packs, with a category and a clue
	// shown, so each takes all the height a word can.
	longest := []string{"Floccinaucinihilipilification", "Verisimilitude", "Jigsaw Puzzle"}
	for _, size := range [][2]int{{844, 390}, {667, 375}, {sideBySideW, 375}} {
		for _, word := range longest {
			sideways(t, size[0], size[1], word)
		}
	}
}

// sideways checks one word on one sideways page.
func sideways(t *testing.T, w, h int, word string) {
	t.Helper()
	{
		a, tt := touchTester(true)
		a.loadWordList(fmt.Sprintf(`{"name": "Long", "words": [{"word": %q, "category": "Long words", "clue": "A long one."}]}`, word), nil)
		a.showClue()
		tt.SetSize(w, h)
		tt.Advance(2 * time.Second)
		for _, s := range []string{"A", "Z", "Hint", "Give up", "Score", "Word"} {
			fits(t, tt, w, h, s)
		}
		_, wordmark := tt.Find("Hangman!")
		if wordmark != (w >= chipsBelowW) {
			t.Errorf("%dx%d: wordmark shown %v", w, h, wordmark)
		}
		for _, r := range a.game.Word() {
			if 'A' <= r && r <= 'Z' {
				a.guess(r)
			}
		}
		tt.Frame()
		tt.Advance(3 * time.Second)
		// The list is one word, so the card leads to the match.
		fits(t, tt, w, h, "See the match")
	}
}

// short_test.go: the drawer.
// The drawer covers a short page rather than taking room its board needs.
func TestTheDrawerCoversAShortPage(t *testing.T) {
	_, _, before, after := openStats(t, 1000, 500)
	if before != after {
		t.Errorf("the A key moved from %v to %v under the drawer", before, after)
	}
}

// announce_test.go: the Reset question.
// A letter typed at the Reset question guesses nothing, so it says nothing.
func TestNothingIsReadOutBehindTheResetQuestion(t *testing.T) {
	a, tt := bananas(t)
	a.confirmReset = true
	tt.Frame()
	tt.Announcements()
	tt.Key(0, ui.KeyA)
	if said := tt.Announcements(); slices.ContainsFunc(said, func(s string) bool { return strings.Contains(s, "in the word") }) {
		t.Errorf("heard %q", said)
	}
}

// motion_test.go: the drawer.
// The drawer springs open and shut rather than jumping. Checked part way,
// because a drawer that jumped looks the same at rest, which is how a guard
// that stopped its spring got past every other test.
func TestTheDrawerSpringsOpenAndShut(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	for _, open := range []bool{true, false} {
		// By clicking, as a player does: a click can build the view twice in
		// one frame, which is where the broken guard bit. Open from the menu,
		// shut with the drawer's own close button.
		if open {
			if err := tt.Click("More"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Lifetime stats"); err != nil {
				t.Fatal(err)
			}
		} else if err := tt.Click("Close"); err != nil {
			t.Fatal(err)
		}
		if a.showStats != open {
			t.Fatalf("the menu left the stats at %v", a.showStats)
		}
		tt.Advance(100 * time.Millisecond)
		if a.drawerShown <= 0.05 || a.drawerShown >= 0.95 {
			t.Errorf("open %v: drawer at %v part way", open, a.drawerShown)
		}
		tt.Advance(2 * time.Second)
		if a.drawerMoving {
			t.Errorf("open %v: drawer still moving at rest", open)
		}
	}
}

// With the desktop asking for less motion, nothing travels: the drawer is
// open at once, and a wrong guess (shake, draw-on, sway, pip, flight) is
// settled the moment it lands. Swaps that fade still fade in place, as mygo
// keeps fades under less motion, so they are not checked here.
func TestLessMotionMeansNothingTravels(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Lifetime stats"); err != nil {
		t.Fatal(err)
	}
	if a.drawerShown != 1 {
		t.Errorf("drawer at %v with less motion", a.drawerShown)
	}
	tt.Key(0, wrongKey(a.game))
	if tt.FramePending() {
		t.Error("a wrong guess still animates with less motion")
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
