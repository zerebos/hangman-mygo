package app

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
	"github.com/zerebos/hangman-mygo/internal/settings"
	"github.com/zerebos/hangman-mygo/internal/sounds"
	"github.com/zerebos/hangman-mygo/internal/stats"
)

// tester opens the view on a fresh app at the default window size, with the
// settings written to a temporary file.
func tester(t *testing.T, s settings.Settings) (*App, *ui.Tester, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	a := New(s, Options{Save: func(s settings.Settings) { s.Save(path) }})
	return a, watched(t, a), path
}

// onAStreak is a tester whose next win makes a streak of streak+1 against a
// best of best, with a recorder for the cues.
func onAStreak(t *testing.T, streak, best uint32) (*App, *ui.Tester, *recorder) {
	t.Helper()
	cues := &recorder{}
	a := New(settings.Settings{Stats: stats.Stats{Streak: streak, BestStreak: best}}, Options{Speaker: cues})
	return a, watched(t, a), cues
}

// recorder is a speaker that keeps what it was asked to play.
type recorder struct{ played [][]float32 }

func (r *recorder) Play(samples []float32, _ time.Duration) { r.played = append(r.played, samples) }

// heard reports whether the recorder played cue.
func (r *recorder) heard(cue []float32) bool {
	for _, s := range r.played {
		if reflect.DeepEqual(s, cue) {
			return true
		}
	}
	return false
}

// shows reports whether the view has a text that is exactly s. HasText
// would find the score's "150" inside the points' "+150".
func shows(tt *ui.Tester, s string) bool {
	for _, text := range tt.Texts() {
		if text == s {
			return true
		}
	}
	return false
}

// winWord guesses every letter of the word on the board.
func winWord(a *App, tt *ui.Tester) {
	for _, r := range a.game.Word() {
		if 'A' <= r && r <= 'Z' && !a.game.Guessed().Has(r) {
			tt.Key(0, ui.KeyA+ui.Key(r-'A'))
		}
	}
}

func wrongKey(g *game.Game) ui.Key {
	return ui.KeyA + ui.Key(wrongLetter(g)-'A')
}

func TestClickingAKeyGuessesItsLetter(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	letter := rune(a.game.Word()[0])
	if err := tt.Click(string(letter)); err != nil {
		t.Fatal(err)
	}
	if !a.game.Guessed().Has(letter) {
		t.Errorf("guessed %q after clicking %c", a.game.Guessed(), letter)
	}
}

func TestTypingALetterGuessesIt(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	tt.Key(0, ui.KeyQ)
	tt.Key(ui.Shift, ui.KeyX)
	if !a.game.Guessed().Has('Q') || !a.game.Guessed().Has('X') {
		t.Errorf("guessed %q", a.game.Guessed())
	}
}

// Ctrl+H spends a guess on a letter; a bare H is a guess of H, not a hint.
func TestCtrlHBuysALetterAndABareHGuessesOne(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	tt.Key(ui.Cmd, ui.KeyH)
	if a.game.WrongGuesses() != 1 || guessCount(a.game) != 1 {
		t.Fatalf("after Ctrl+H: %d wrong, guessed %q", a.game.WrongGuesses(), a.game.Guessed())
	}
	hinted := a.game.Guessed()
	tt.Key(0, ui.KeyH)
	if !a.game.Guessed().Has('H') || (!hinted.Has('H') && guessCount(a.game) != 2) {
		t.Errorf("a bare H did not guess H: %q", a.game.Guessed())
	}
}

func TestEnterDealsTheNextWordOnlyOnceTheWordIsOver(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	tt.Key(0, ui.KeyEnter)
	if a.game.WordNumber() != 1 {
		t.Fatal("Enter dealt a word mid-game")
	}
	tt.Key(ui.Cmd, giveUpKey)
	if !a.game.IsWordOver() || a.notice == nil || a.notice.text != gaveUp {
		t.Fatalf("Ctrl+G did not give up: %+v", a.notice)
	}
	tt.Key(0, ui.KeyEnter)
	if a.game.WordNumber() != 2 || a.game.IsWordOver() {
		t.Errorf("word %d after Enter", a.game.WordNumber())
	}
}

func TestWinningPlaysTheWinCueAndScores(t *testing.T) {
	cues := &recorder{}
	a := New(settings.Settings{}, Options{Speaker: cues})
	tt := watched(t, a)
	for _, r := range a.game.Word() {
		if 'A' <= r && r <= 'Z' && !a.game.Guessed().Has(r) {
			tt.Key(0, ui.KeyA+ui.Key(r-'A'))
		}
	}
	if !a.game.IsWon() || !cues.heard(sounds.Wood.WordWon()) || a.session.MatchPoints() == 0 {
		t.Errorf("won %v, heard the win %v, points %d", a.game.IsWon(), cues.heard(sounds.Wood.WordWon()), a.session.MatchPoints())
	}
	// The result card rises once the keyboard has folded away.
	tt.Advance(time.Second)
	if !tt.HasText("The word was " + a.game.Word()) {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTheSettingsFileFollowsEveryGuess(t *testing.T) {
	a, tt, path := tester(t, settings.Settings{})
	tt.Key(0, wrongKey(a.game))
	saved := settings.Load(path)
	if saved.InFlight == nil || saved.InFlight.Wrong != 1 {
		t.Errorf("saved %+v", saved.InFlight)
	}
	back := New(saved, Options{})
	if back.game.Word() != a.game.Word() || back.game.WrongGuesses() != 1 {
		t.Error("the next launch did not pick the word back up")
	}
}

// Each guess plays its cue: a right letter one step further up the scale
// than the last, a wrong one the knock, and the word's end its phrase. With
// the sound off, nothing plays.
func TestEachGuessPlaysItsCue(t *testing.T) {
	cues := &recorder{}
	a := New(settings.Settings{}, Options{Speaker: cues})
	g, err := game.FromWordsWithSeed(1, "ABC")
	if err != nil {
		t.Fatal(err)
	}
	a.game = g
	a.publish()
	tt := watched(t, a)
	tt.Key(0, ui.KeyA)
	tt.Key(0, ui.KeyB)
	tt.Key(0, ui.KeyZ)
	for _, want := range []struct {
		name string
		cue  []float32
	}{
		// ABC is three distinct letters, climbing to the octave on the last.
		{"first right", sounds.Wood.Right(sounds.Top - 2)},
		{"second right", sounds.Wood.Right(sounds.Top - 1)},
		// A list of your own allows six wrong guesses, so the first falls
		// from five semitones up, D3.
		{"first wrong", sounds.Wood.Wrong(sounds.WrongStep(0, a.game.GuessBudget()))},
	} {
		if !cues.heard(want.cue) {
			t.Errorf("did not hear the %s", want.name)
		}
	}
	tt.Key(0, ui.KeyC)
	if !cues.heard(sounds.Wood.Right(sounds.Top)) || !cues.heard(sounds.Wood.WordWon()) {
		t.Error("the last letter did not play its pluck and the win")
	}
	tt.Key(0, ui.KeyEnter)
	if !cues.heard(sounds.Wood.MatchWon()) {
		t.Error("the won match's summary played no phrase")
	}

	before := len(cues.played)
	a.toggleSound()
	fresh, err := game.FromWordsWithSeed(2, "AB")
	if err != nil {
		t.Fatal(err)
	}
	a.game = fresh
	a.freshWord(nil)
	a.publish()
	tt.Frame()
	tt.Key(0, ui.KeyA)
	tt.Key(0, ui.KeyZ)
	if len(cues.played) != before {
		t.Errorf("%d cues played with the sound off", len(cues.played)-before)
	}
}

// A hint plays the wrong note it costs and the right note it gives, the
// clue its glint, and a fresh word its own cue.
func TestHintsCluesAndFreshWordsHaveTheirOwnCues(t *testing.T) {
	cues := &recorder{}
	a := New(settings.Settings{}, Options{Speaker: cues})
	g, err := game.FromPackWithSeed(mustPack(t, `{"words": [
		{"word": "Cat", "clue": "It purrs."},
		{"word": "Dog", "clue": "It barks."}
	]}`), 1)
	if err != nil {
		t.Fatal(err)
	}
	a.game = g
	a.publish()
	tt := watched(t, a)

	tt.Key(ui.Cmd, ui.KeyH)
	// The first of three letters found, and the first of six misses spent.
	if !cues.heard(sounds.Wood.Hint(sounds.RightStep(0, 3), sounds.WrongStep(0, 6))) {
		t.Error("the hint did not play the cost and the letter")
	}
	tt.Key(ui.Cmd, ui.KeyL)
	if !cues.heard(sounds.Wood.Clue()) {
		t.Error("the clue played no cue")
	}
	if cues.heard(sounds.Wood.NewWord()) {
		t.Fatal("a fresh word's cue played before any word was dealt")
	}
	tt.Key(ui.Cmd, giveUpKey)
	tt.Key(0, ui.KeyEnter)
	if !cues.heard(sounds.Wood.NewWord()) {
		t.Error("the next word played no cue")
	}
}

// Giving up is a loss, and sounds and looks like one.
func TestGivingUpSoundsLikeLosing(t *testing.T) {
	cues := &recorder{}
	a := New(settings.Settings{}, Options{Speaker: cues})
	tt := watched(t, a)
	tt.Key(ui.Cmd, giveUpKey)
	if !cues.heard(sounds.Wood.WordLost()) {
		t.Error("giving up played no loss")
	}
	// And looks like one: the gallows is finished.
	budget := a.game.GuessBudget()
	if _, ok := tt.Find(gallowsLabel(budget, budget)); !ok {
		t.Errorf("the gallows is not finished after giving up: %q", tt.Texts())
	}
}

// A played key is a tile, not a button, so it names itself to assistive
// technology: the letter, and what its guess found.
func TestPlayedKeysSayWhatTheirGuessFound(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	right, wrong := rune(a.game.Word()[0]), wrongLetter(a.game)
	tt.Key(0, ui.KeyA+ui.Key(right-'A'))
	tt.Key(0, ui.KeyA+ui.Key(wrong-'A'))
	tt.Advance(time.Second)
	for _, label := range []string{playedLabel(right, keyCorrect), playedLabel(wrong, keyWrong)} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("no %q on screen", label)
		}
	}
	if err := tt.Click("Give up"); err != nil {
		t.Fatal(err)
	}
	if !a.game.IsWordOver() {
		t.Error("Give up did not give up")
	}
}
