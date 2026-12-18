package app

import (
	"runtime"

	"github.com/egoist/mygo/ui"
)

// giveUpKey gives up on the word with Cmd (Ctrl). It is G for "give up"
// rather than N, because browsers keep Ctrl+N for a new window and never let
// a page have it.
const (
	giveUpKey    = ui.KeyG
	giveUpLetter = "G"
)

// readWordKey reads the word out to screen readers with Cmd (Ctrl): each
// letter and blank, and the misses. The letters are guesses, and browsers
// keep many Ctrl+letter shortcuts, so it is a period instead.
const readWordKey = ui.KeyPeriod

// hintKeys is the modifiers of Hint's shortcut with H on goos
// (runtime.GOOS), and how the shortcut is spelled there. On a Mac desktop
// the menu bar's Hide Hangman takes ⌘H before the window sees it, so Hint
// adds Shift. A browser on a Mac has no such menu, and its GOOS is js.
func hintKeys(goos string) (ui.Modifiers, string) {
	if goos == "darwin" {
		return ui.Cmd | ui.Shift, "⇧⌘H"
	}
	return ui.Cmd, "Ctrl+H"
}

// keys turns the keyboard into guesses and shortcuts, for as long as the
// view lasts. mygo holds the window's shortcuts back while a dialog is open,
// so a letter typed at the Reset question is not guessed on the board behind
// it, and a focused button keeps Enter and Space.
func (a *App) keys() {
	hintMods, _ := hintKeys(runtime.GOOS)
	ui.Shortcut(hintMods, ui.KeyH, a.byKey(a.hint))
	ui.Shortcut(ui.Cmd, ui.KeyL, a.byKey(a.showClue))
	ui.Shortcut(ui.Cmd, giveUpKey, a.byKey(a.giveUp))
	ui.Shortcut(ui.Cmd, ui.KeyO, a.byKey(a.openWordList))
	ui.Shortcut(ui.Cmd, readWordKey, a.byKey(func() {
		a.say(wordSaid(a.game))
		a.publish()
	}))
	// Enter and Space go on to whatever follows a finished word, so they are
	// the window's only while there is one.
	over := a.view.Select(func(v *shown) bool { return v.WordOver })
	ui.Show(over, func() {
		ui.Shortcut(0, ui.KeyEnter, a.byKey(a.advance))
		ui.Shortcut(0, ui.KeySpace, a.byKey(a.advance))
	})
	for i := range 26 {
		key, letter := ui.KeyA+ui.Key(i), rune('A'+i)
		guess := a.byKey(func() { a.guess(letter) })
		ui.Shortcut(0, key, guess)
		ui.Shortcut(ui.Shift, key, guess)
	}
}

// byKey is action as a key runs it: the first key pressed also tells a
// touch-first window that a keyboard is there (see keysTaught).
func (a *App) byKey(action func()) func() {
	return func() {
		first := !a.keysPressed
		a.keysPressed = true
		action()
		if first {
			a.publish()
		}
	}
}

// advance goes on from a finished word: to the next word, to the match's
// summary after the last one, and to a new match from the summary.
func (a *App) advance() {
	switch {
	case !a.game.IsWordOver():
	case !a.game.IsMatchOver():
		a.nextWord()
	case a.summaryShown:
		a.playAgain()
	default:
		a.showSummary()
	}
}

// chord spells a Cmd shortcut the way the platform does.
func chord(letter string) string {
	if runtime.GOOS == "darwin" {
		return "⌘" + letter
	}
	return "Ctrl+" + letter
}

func (s shortcut) keys() string {
	switch s {
	case shortcutHint:
		_, spelled := hintKeys(runtime.GOOS)
		return spelled
	case shortcutClue:
		return chord("L")
	case shortcutChangeWord:
		return chord(giveUpLetter)
	case shortcutOpenWordList:
		return chord("O")
	}
	return "Enter"
}
