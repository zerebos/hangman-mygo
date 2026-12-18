package app

import (
	"github.com/zerebos/hangman-mygo/internal/game"
	"github.com/zerebos/hangman-mygo/internal/stats"
)

// shown is what the window shows of the game. App.publish copies it out of
// the game after every action, into the store the view reads, so each part
// of the view follows only the fields it reads: a binding of the guesses
// left runs again when they change, and not when the notice does.
//
// It holds what the view would otherwise work out from the game, as the
// tooltips and the key states, so that the view only picks fields and
// snapshot is the one place that asks the game. Every field compares with
// ==, apart from Cells and Legend, which the view selects with SelectFunc.
type shown struct {
	// Deal counts the words dealt, so each word is a new one to the view.
	Deal int
	// Subtitle is where the words come from (see subtitle).
	Subtitle string
	Category string
	// Word is the answer. The view shows it only on the result card.
	Word  string
	Cells []game.Cell
	// Keys is how each letter's key looks, from A to Z.
	Keys [26]keyState
	// LastGuess is the letter of the last guess that landed, right or wrong,
	// or 0 since the word was dealt.
	LastGuess rune
	// Guesses is how many letters have landed on the word, hints included.
	Guesses int
	Wrong   int
	Budget  int
	// Left is how many wrong guesses the word can still afford.
	Left int
	// GaveUpFrom is how many wrong guesses the word had when it was given up
	// on, or -1 when it was not.
	GaveUpFrom int
	Result     game.Result
	// WordOver is whether the word is finished, won, lost or given up on.
	WordOver bool
	CanHint  bool
	// HintTooltip says what the Hint button does, or why it does nothing.
	HintTooltip string
	Clue        string
	ClueShown   bool
	CanShowClue bool
	ClueTooltip string
	// Notice is the latest message about the word. The zero notice is none.
	Notice       notice
	WordNumber   int
	TotalWords   int
	MatchOver    bool
	Outcome      game.MatchOutcome
	SummaryShown bool
	CanReplay    bool
	// KeysTaught is whether the window mentions the keyboard (see
	// App.keysTaught).
	KeysTaught  bool
	Legend      []legendEntry
	MatchPoints uint32
	Stats       stats.Stats
}

// snapshot is what the window shows of a's game now.
func snapshot(a *App) shown {
	g := a.game
	v := shown{
		Deal:         a.deal,
		Subtitle:     subtitle(g),
		Category:     g.Category(),
		Word:         g.Word(),
		Cells:        g.Cells(),
		LastGuess:    a.lastGuess,
		Guesses:      guessCount(g),
		Wrong:        g.WrongGuesses(),
		Budget:       g.GuessBudget(),
		Left:         g.RemainingGuesses(),
		GaveUpFrom:   a.gaveUpFrom,
		Result:       g.Result(),
		WordOver:     g.IsWordOver(),
		CanHint:      g.CanHint(),
		HintTooltip:  hintTooltipFor(g),
		Clue:         g.Clue(),
		ClueShown:    a.clueShown,
		CanShowClue:  canShowClue(g, a.clueShown),
		ClueTooltip:  clueTooltipFor(g, a.clueShown),
		WordNumber:   g.WordNumber(),
		TotalWords:   g.TotalWords(),
		MatchOver:    g.IsMatchOver(),
		Outcome:      g.MatchOutcome(),
		SummaryShown: a.summaryShown,
		CanReplay:    a.canReplay(),
		KeysTaught:   a.keysTaught(),
		Legend: shortcutLegend(g, legendState{
			clueShown:    a.clueShown,
			summaryShown: a.summaryShown,
			canReplay:    a.canReplay(),
			canOpenFiles: a.canOpenFiles(),
		}),
		MatchPoints: a.session.MatchPoints(),
		Stats:       *a.session.Stats(),
	}
	for i := range v.Keys {
		v.Keys[i] = keyStateOf(g, rune('A'+i))
	}
	if a.notice != nil {
		v.Notice = *a.notice
	}
	return v
}
