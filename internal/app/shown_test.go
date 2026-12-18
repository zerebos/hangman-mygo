package app

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
	"github.com/zerebos/hangman-mygo/internal/settings"
)

// dealt is a fresh app whose match is the words given, in order.
func dealt(t *testing.T, opts Options, words ...string) *App {
	t.Helper()
	a := New(settings.Settings{}, opts)
	g, err := game.FromWordsWithSeed(1, words...)
	if err != nil {
		t.Fatal(err)
	}
	a.game = g
	a.freshWord(nil)
	a.publish()
	return a
}

// watched opens a's view in a tester, and fails the test at its end if the
// view read a signal it does not follow, wrote one where writes are not
// allowed, or made an effect that follows nothing. Each is a binding that
// would never update.
func watched(t *testing.T, a *App) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(a.View, 1000, 800)
	t.Cleanup(func() {
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("signals read untracked: %v", got)
		}
		if got := tt.OwnedWrites(); len(got) > 0 {
			t.Errorf("signals written where they should not be: %v", got)
		}
		if got := tt.StaticEffects(); len(got) > 0 {
			t.Errorf("effects that follow nothing: %v", got)
		}
	})
	return tt
}

// The store shows the game as it stands after every action, so an action
// that forgets to publish leaves it behind here.
func TestEveryActionPublishes(t *testing.T) {
	a := dealt(t, Options{}, "BANANA", "KIWI", "FIG")
	same := func(after string) {
		t.Helper()
		if got, want := a.view.Peek(), snapshot(a); !reflect.DeepEqual(got, want) {
			t.Fatalf("after %s the store shows\n%+v\nbut the game is\n%+v", after, got, want)
		}
	}
	a.guess('B')
	same("a right guess")
	a.guess('Z')
	same("a wrong guess")
	a.guess('1')
	same("an invalid guess")
	a.hint()
	same("a hint")
	a.giveUp()
	same("giving up")
	a.nextWord()
	same("the next word")
	a.showClue()
	same("the clue")
	for _, r := range "KIWFG" {
		a.guess(r)
	}
	same("winning out")
	a.showSummary()
	same("the summary")
	a.playAgain()
	same("playing again")
	a.loadWordList("", nil)
	same("a list that would not load")
	a.loadWordList("PEAR\nPLUM\n", nil)
	same("a list loaded")
	a.setDifficulty(game.Hard)
	same("a new difficulty")
	a.resetStats()
	same("resetting the stats")
}

// The snapshot reads the game rather than keeping counts of its own.
func TestSnapshotReadsTheGame(t *testing.T) {
	a := dealt(t, Options{}, "BANANA")
	a.guess('N')
	a.guess('Q')
	v := a.view.Peek()
	if v.Keys['N'-'A'] != keyCorrect || v.Keys['Q'-'A'] != keyWrong || v.Keys['B'-'A'] != keyAvailable {
		t.Errorf("keys N %v, Q %v, B %v", v.Keys['N'-'A'], v.Keys['Q'-'A'], v.Keys['B'-'A'])
	}
	if v.LastGuess != 'Q' || v.Wrong != 1 || v.Left != a.game.RemainingGuesses() || v.Guesses != 2 {
		t.Errorf("last guess %c, %d wrong, %d left, %d guesses", v.LastGuess, v.Wrong, v.Left, v.Guesses)
	}
	if v.Notice != (notice{}) {
		t.Errorf("an ordinary guess left the notice %+v", v.Notice)
	}
}

// What an action says is read out once, as one announcement, as it ends.
func TestAnActionIsReadOutOnce(t *testing.T) {
	var heard []string
	a := dealt(t, Options{Announce: func(text string) { heard = append(heard, text) }}, "BANANA")
	heard = nil
	a.guess('Q')
	if len(heard) != 1 || !strings.Contains(heard[0], "Q") {
		t.Errorf("heard %q", heard)
	}
}

// The view follows the store: a typed letter guesses, and the texts that
// read the parts it changed show the change.
func TestTypingGuessesAndTheViewFollows(t *testing.T) {
	a := dealt(t, Options{}, "BANANA")
	tt := watched(t, a)
	left := a.game.RemainingGuesses()
	tt.Key(0, ui.KeyN)
	tt.Key(ui.Shift, ui.KeyQ)
	if !a.game.Guessed().Has('N') || !a.game.Guessed().Has('Q') {
		t.Fatalf("guessed %q", a.game.Guessed())
	}
	// Two cells of BANANA, and the played key.
	if n := count(tt, "N"); n != 3 {
		t.Errorf("N shows %d times: %q", n, tt.Texts())
	}
	if want := strings.Replace("N guesses left", "N", string(rune('0'+left-1)), 1); !tt.HasText(want) {
		t.Errorf("no %q in %q", want, tt.Texts())
	}
}

// Enter goes on only once the word is over.
func TestEnterDealsOnlyOnceTheWordIsOver(t *testing.T) {
	a := dealt(t, Options{}, "FIG", "KIWI")
	tt := watched(t, a)
	tt.Key(0, ui.KeyEnter)
	if a.game.WordNumber() != 1 {
		t.Fatal("Enter dealt a word mid-game")
	}
	for _, r := range a.game.Word() {
		tt.Key(0, ui.KeyA+ui.Key(r-'A'))
	}
	if !a.game.IsWon() {
		t.Fatalf("typing the word did not win it: guessed %q", a.game.Guessed())
	}
	tt.Key(0, ui.KeyEnter)
	if a.game.WordNumber() != 2 {
		t.Errorf("Enter after the win left word %d", a.game.WordNumber())
	}
	if !shows(tt, wordLabel(a.game.Word())) || count(tt, " ") != len(a.game.Word()) {
		t.Errorf("the next word does not show as blanks: %q", tt.Texts())
	}
}

// count is how many of the view's texts are exactly text.
func count(tt *ui.Tester, text string) int {
	n := 0
	for _, t := range tt.Texts() {
		if t == text {
			n++
		}
	}
	return n
}
