package app

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
)

// The stage's styles that never change.
var (
	filled  = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	covered = s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
	muted   = s.TextColor(s.Palette.TextMuted)
	bold    = s.FontWeight(s.Bold)
	glyph   = s.Of(bold, s.Font("monospace"))
	keyFace = s.Of(bold, s.FontSize(16))
	// keyRadius rounds the played keys as the theme rounds its buttons, so a
	// key keeps its shape as it is played.
	keyRadius = ui.DarkTheme().Radius
)

// stage is the scene the game is played on, centered in the window: the
// gallows, the word under it, and the keyboard, which the result card takes
// the place of once the word is over. The stage and the match's summary
// take turns filling the scene: the one going shrinks back and fades as the
// other comes forward.
func (a *App) stage() {
	summary := a.view.Select(func(v *shown) bool { return v.SummaryShown })
	ui.Box().Style(s.Grow(1), s.Overflow(s.Clip)).Children(func() {
		ui.Show(summary, func() {
			ui.Column().Style(covered, sceneSwap).Children(a.summary)
		}, func() {
			ui.Column().Style(covered, sceneSwap).Children(a.board)
		})
	})
}

// board is the game itself, in the shape the window has room for (see
// boardShapeFor). A new shape makes the board anew, which only a window
// resized across a threshold does.
func (a *App) board() {
	ui.DynamicOn(a.sizes.shape.Get, func(shape boardShape) {
		switch shape {
		case boardSideBySide:
			ui.Row().Style(filled, s.Justify(s.Center), s.Padding(4, stagePad, 8), s.Gap(sideGap)).Children(func() {
				ui.Column().Style(s.Width(a.sizes.gallowsW), s.Height(s.Fill), s.Align(s.Center), s.Gap(10)).
					Children(a.scaffold)
				// The word's column is tighter than a stacked board's, because
				// the longest word with its clue needs every pixel of a short
				// page.
				ui.Column().Style(s.Width(a.sizes.room), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Gap(6)).
					Children(a.puzzle)
			})
		case boardScrolled:
			// A scroll has no height to give, so the gallows keeps its least.
			ui.ScrollView().Style(filled, s.Align(s.Center), s.Padding(4, stagePad, 12)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(stageW), s.Align(s.Center), s.Gap(10)).Children(func() {
					a.scaffold()
					a.puzzle()
				})
			})
		default:
			ui.Column().Style(filled, s.Align(s.Center), s.Padding(4, stagePad, 12)).Children(func() {
				ui.Column().Style(filled, s.MaxWidth(stageW), s.Align(s.Center), s.Gap(10)).Children(func() {
					a.scaffold()
					a.puzzle()
				})
			})
		}
	})
}

// scaffold is the gallows and what it has cost so far: the pips and the
// missed letters.
func (a *App) scaffold() {
	a.drawGallows()
	a.pips()
	a.missed()
}

// puzzle is the word and what plays it: the feedback line, and the keyboard
// or the result card, which take turns in one slot. The one going folds away
// under the one coming, and the slot springs to the new one's height, which
// carries the rows above with it.
func (a *App) puzzle() {
	a.word()
	a.feedback()
	over := a.view.Select(func(v *shown) bool { return v.WordOver })
	ui.Column().Style(s.Align(s.Center), a.glide()).Children(func() {
		ui.Show(over, func() {
			ui.Column().Style(cardSwap).Children(a.result)
		}, func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(keyGap), keysSwap).Children(func() {
				a.keyboard()
				a.actions()
			})
		})
	})
}

// pips is one dot per wrong guess the budget allows, under the gallows,
// with the count of guesses left beside them. It wraps the count under the
// pips in the narrow gallows column of a short page.
func (a *App) pips() {
	budget := a.view.Select(func(v *shown) int { return v.Budget })
	wrong := a.view.Select(func(v *shown) int { return v.Wrong })
	left := a.view.Select(func(v *shown) int { return v.Left })
	over := a.view.Select(func(v *shown) bool { return v.WordOver })
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.Center), s.Align(s.Center), s.Gap(14), a.glide()).Children(func() {
		ui.Row().Style(s.Gap(6)).Children(func() {
			// The budget changes only with the word list, so its pips are
			// made anew then.
			ui.DynamicOn(budget.Get, func(n int) {
				for step := range n {
					a.pip(step, wrong)
				}
			})
		})
		// One line, and wide enough for "10 guesses left", so the row never
		// wraps it as the count loses a digit.
		ui.Text(func() string {
			if n := left.Get(); n != 1 {
				return fmt.Sprintf("%d guesses left", n)
			}
			return "1 guess left"
		}).Style(s.FontSize(12), s.SingleLine(true), s.MinWidth(96), s.TextColor(func() s.Color {
			if left.Get() <= 2 && !over.Get() {
				return s.Palette.Danger
			}
			return s.Palette.TextMuted
		}))
	})
}

// pip is the step-th dot of the budget, red once wrong passes it. The pip
// the last wrong guess filled pops as it turns red, so the eye catches which
// one it was, and pulses: a halo behind it grows past it and fades out, so it
// ends invisible, and being absolute it moves nothing else.
func (a *App) pip(step int, wrong *ui.Memo[int]) {
	pulse := ui.NewAnimated(1, ui.Animation{})
	pop := ui.NewAnimated(1, ui.Animation{})
	onRise(wrong.Get, func(n int) {
		if n == step+1 {
			replay(pulse, ramp(pipPulse, ui.EaseOut))
			pop.Play(pipPop)
		}
	})
	round := s.Radius(pipSize / 2)
	ui.Box().Style(s.Width(pipSize), s.Height(pipSize)).Children(func() {
		ui.Box().Style(covered, round, s.Background(s.Palette.Danger),
			ui.LivePose(func() s.Transform { return s.Transform{Scale: 1 + 2*pipHalo/pipSize*pulse.Get()} }),
			ui.LiveOpacity(func() float32 { return pipHaloFade * (1 - pulse.Get()) }))
		ui.Box().Style(filled, round, ui.LivePose(ui.AnimatedPose{Scale: pop}), s.Background(func() s.Color {
			if step < wrong.Get() {
				return s.Palette.Danger
			}
			return s.Palette.TextMuted.Alpha(0.25)
		}))
	})
}

// missed is the letters guessed wrong, as small tiles under the gallows. A
// wrong guess flies here from its key, and the tiles already here make room.
// The row keeps its height while empty, so the first miss moves nothing. It
// wraps onto a second row in the narrow gallows column of a short page.
func (a *App) missed() {
	letters := a.view.SelectFunc(func(v *shown) []rune {
		var out []rune
		for i, k := range v.Keys {
			if k == keyWrong {
				out = append(out, rune('A'+i))
			}
		}
		return out
	}, slices.Equal)
	tile := s.Of(s.Width(26), s.Height(26), s.Align(s.Center), s.Justify(s.Center), s.Radius(6),
		s.Background(s.Palette.Danger.Alpha(0.15)), s.BorderWidth(1), s.BorderColor(s.Palette.Danger.Alpha(0.5)))
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(26), s.Gap(6), s.Wrap(true), s.Justify(s.Center), s.Align(s.Center), a.glide()).Children(func() {
		ui.For(letters, func(r rune) rune { return r }, func(r rune) {
			// The tile of the last miss flies in from its key, and glides
			// with the others from the next guess on.
			deal := a.view.Peek().Deal
			last := a.view.Select(func(v *shown) bool { return v.LastGuess == r })
			motion := s.Dynamic(func() s.Attr {
				if last.Get() {
					return flight(deal, r, 0)
				}
				return a.glide()
			})
			ui.Box().Style(tile, motion).Label(playedLabel(r, keyWrong)).Children(func() {
				ui.Text(string(r)).Style(s.FontSize(13), bold, s.TextColor(s.Palette.Danger))
			})
		})
	})
}

// word is the puzzle: the category above it, the letters, and the clue
// under it once asked for. Each word dealt is made anew, so its cells are
// the word's own, and the new word slides in as the old one slides out
// rather than swapping on the spot.
func (a *App) word() {
	deal := a.view.Select(func(v *shown) int { return v.Deal })
	ui.Box().Style(a.glide()).Children(func() {
		ui.DynamicOn(deal.Get, func(int) {
			ui.Column().Style(s.Align(s.Center), s.Gap(8), s.Padding(6, 0), wordSwap).Children(a.wordBody)
		})
	})
}

// wordBody is the word dealt last. It reads the word's cells once, because a
// word keeps its letters and their places, and follows only which of them
// show.
func (a *App) wordBody() {
	dealt := a.view.Peek()
	category := a.view.Select(func(v *shown) string { return v.Category })
	ui.Show(func() bool { return category.Get() != "" }, func() {
		ui.Text(category).Style(s.FontSize(11), bold, muted, s.Padding(2, 10), s.Radius(999),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	})
	scale := ui.NewMemo(func() float32 {
		least := float32(minWordScale)
		if a.sizes.shape.Get() == boardSideBySide {
			least = sideMinWordScale
		}
		return wordScale(a.sizes.room.Get(), dealt.Cells, least)
	})
	// A wrong guess shakes the word.
	shake := ui.NewAnimated(0, ui.Animation{})
	onRise(a.view.Select(func(v *shown) int { return v.Wrong }).Get, func(int) { shake.Play(shakeFrames) })
	ui.Row().Style(s.Wrap(true), s.Justify(s.Center), s.Gap(func() float32 { return wordGap * scale.Get() }),
		ui.LivePose(ui.AnimatedPose{X: shake})).
		Label(wordLabel(dealt.Word)).Children(func() {
		// Each cell of a letter flies from its own start on the letter's key,
		// the n-th one from the key's n-th stand-in (see key).
		seen := map[rune]int{}
		for i, cell := range dealt.Cells {
			a.wordCell(i, cell, seen[cell.Value], scale)
			seen[cell.Value]++
		}
	})
	// The clue opens a line for itself, so the rows under it move down to
	// make room instead of jumping.
	clue := a.view.Select(func(v *shown) string {
		if v.ClueShown {
			return v.Clue
		}
		return ""
	})
	ui.Show(func() bool { return clue.Get() != "" }, func() {
		ui.Text(clue).Style(s.FontSize(14), s.Italic(true), s.TextAlign(s.Center), muted, s.MaxWidth(560), clueReveal)
	})
}

// wordCell is the index-th character of the word: the glyph, and the rule
// it sits on. On a loss the letters the player never guessed are marked,
// because they are the answer rather than their work.
//
// index is the cell's place in the word, which is its place in the win
// reveal, and n its place among the cells of its letter, which is the flight
// it takes from the letter's key. scale is how much the word shrinks to fit
// on one line (see wordScale).
func (a *App) wordCell(index int, cell game.Cell, n int, scale *ui.Memo[float32]) {
	revealed := a.view.Select(func(v *shown) bool { return index < len(v.Cells) && v.Cells[index].Revealed })
	missed := a.view.Select(func(v *shown) bool {
		return v.Result == game.Lost && cell.Guessable && v.Keys[cell.Value-'A'] != keyCorrect
	})
	won := a.view.Select(func(v *shown) bool { return v.Result == game.Won })
	width := func() float32 {
		w := cellW * scale.Get()
		if !cell.Guessable {
			// A space or a slash is not a blank to fill in.
			w /= 2
		}
		return w
	}
	face := s.Of(glyph, s.Height(func() float32 { return cellH * scale.Get() }),
		s.FontSize(func() float32 { return 40 * scale.Get() }))
	ui.Column().Style(s.Width(width), s.Align(s.Center), s.Gap(func() float32 { return ruleGap * scale.Get() })).Children(func() {
		// A revealed glyph is a new element rather than the hidden one with
		// new text, because a shared element flies only as it appears. A
		// glyph the last guess revealed flies in from its key; the answer
		// shown on a loss was guessed by no one, and only appears. Once the
		// word is won, every glyph already there resolves left to right as
		// the flourish for finishing it.
		ui.Show(revealed, func() {
			var fly s.Attr
			if v := a.view.Peek(); v.LastGuess == cell.Value {
				fly = flight(v.Deal, cell.Value, n)
			}
			ui.Text(string(cell.Value)).Style(face, fly, winReveal.on(won.Get, index), s.TextColor(func() s.Color {
				if missed.Get() {
					return s.Palette.Danger
				}
				return s.Palette.Text
			}))
		}, func() {
			ui.Text(" ").Style(face)
		})
		if cell.Guessable {
			ui.Box().Style(s.Width(s.Fill), s.Height(ruleH), s.Radius(2), s.Background(func() s.Color {
				switch {
				case missed.Get():
					return s.Palette.Danger.Alpha(0.7)
				case revealed.Get():
					return s.Palette.Text.Alpha(0.55)
				}
				return s.Palette.TextMuted.Alpha(0.4)
			}))
		}
	})
}

// feedback is the line under the word: the latest notice, or the idle hint
// while there is nothing to report. A finished word says its piece in the
// result card instead. It is full width whatever it says, so it never
// squeezes the text while the line is empty.
func (a *App) feedback() {
	// line is what the feedback line says: a notice, or the idle hint.
	type line struct {
		text       string
		idle, good bool
	}
	said := a.view.Select(func(v *shown) line {
		switch {
		case v.WordOver:
			return line{idle: true}
		case v.Notice != (notice{}):
			return line{text: v.Notice.text, good: v.Notice.good}
		case !v.KeysTaught:
			return line{text: idleHintTouch, idle: true}
		}
		return line{text: idleHint, idle: true}
	})
	ui.Row().Style(s.Width(s.Fill), s.Height(24), s.Justify(s.Center), s.Align(s.Center), a.glide()).Children(func() {
		// One text whose content crossfades as the notice changes.
		ui.Text(func() string { return said.Get().text }).Style(s.FontSize(13), s.SingleLine(true),
			s.Italic(func() bool { return !said.Get().idle }),
			s.TextColor(func() s.Color {
				switch n := said.Get(); {
				case n.idle:
					return s.Palette.TextMuted
				case n.good:
					return s.Palette.Success
				}
				return s.Palette.Danger
			})).
			ContentTransition(ui.ContentTransition{})
	})
}

// keyboard is the alphabet in rows, two of thirteen wherever they fit. It is
// made anew for each word, whose letters the keys carry stand-ins for (see
// key), and when the room changes how many keys a row holds.
func (a *App) keyboard() {
	type layout struct{ deal, perRow int }
	deal := a.view.Select(func(v *shown) int { return v.Deal })
	at := ui.NewMemo(func() layout { return layout{deal.Get(), a.sizes.keys.Get().perRow} })
	ui.Column().Style(s.Gap(keyGap)).Children(func() {
		ui.DynamicOn(at.Get, func(l layout) {
			for start := 0; start < 26; start += l.perRow {
				ui.Row().Style(s.Gap(keyGap)).Children(func() {
					for i := start; i < min(start+l.perRow, 26); i++ {
						a.key(rune('A' + i))
					}
				})
			}
		})
	})
}

// key is one letter key. A key already played is a plain tile in the color
// its guess earned rather than a button, so clicking it again does nothing,
// and it says what it is to assistive technology itself: the letter, and
// what its guess found. A key left unplayed when the word ends stays a key.
func (a *App) key(letter rune) {
	label := string(letter)
	state := a.view.Select(func(v *shown) keyState { return v.Keys[letter-'A'] })
	size := func() float32 { return a.sizes.keys.Get().size }
	square := s.Of(s.Width(size), s.Height(size))
	played := func() bool { st := state.Get(); return st == keyCorrect || st == keyWrong }
	ui.Show(played, func() {
		fill := func() s.Color {
			if state.Get() == keyWrong {
				return s.Palette.Danger
			}
			return s.Palette.Success
		}
		// The tile comes in with an unplayed key's colors (keySettleMotion).
		// A keyboard made with the tile already played shows it settled.
		ui.Box().Style(square, s.Align(s.Center), s.Justify(s.Center), s.Radius(keyRadius), s.BorderWidth(1),
			s.Background(func() s.Color { return fill().Alpha(0.85) }), s.BorderColor(fill), s.TextColor(s.Hex("#ffffff")),
			keySettleMotion).
			Label(func() string { return playedLabel(letter, state.Get()) }).Children(func() {
			ui.Text(label).Style(keyFace)
		})
	}, func() {
		// The key is where its letter flies from once it is guessed: into
		// the word if it is there, and onto the missed row if it is not.
		//
		// A shared element pairs one element going with one coming, so a key
		// can start only one flight. A letter that fills several cells needs
		// one start for each, so the key carries a stand-in for each cell
		// after the first: a copy of its face under it, unseen until the
		// guess takes all of them away at once and each flies to its own
		// cell. The keyboard is made anew for each word, so the stand-ins
		// are the word's.
		v := a.view.Peek()
		ui.Box().Style(square).Children(func() {
			for n := 1; n < occurrences(v.Word, letter); n++ {
				ui.Box().Style(covered, s.Align(s.Center), s.Justify(s.Center), s.Radius(keyRadius),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					flight(v.Deal, letter, n)).
					IgnoreInput(true).AccessHidden(true).
					Children(func() { ui.Text(label).Style(keyFace) })
			}
			ui.Button(label).Style(square, s.Padding(0), keyFace, flight(v.Deal, letter, 0)).Tooltip("Guess " + label).
				OnClick(func() { a.guess(letter) })
		})
	})
}

// actions is the row under the keyboard: the two ways to get help, and
// giving up.
func (a *App) actions() {
	ui.Row().Style(s.Gap(8), s.Padding(6, 0, 0)).Children(func() {
		iconButton(iconEye, "Hint").
			Disabled(a.view.Select(func(v *shown) bool { return !v.CanHint })).
			Tooltip(a.view.Select(func(v *shown) string { return v.HintTooltip + " (" + shortcutHint.keys() + ")" })).
			OnClick(a.hint)
		iconButton(iconInfo, "Clue").
			Disabled(a.view.Select(func(v *shown) bool { return !v.CanShowClue })).
			Tooltip(a.view.Select(func(v *shown) string { return v.ClueTooltip + " (" + chord("L") + ")" })).
			OnClick(a.showClue)
		iconButton(iconFlag, "Give up").
			Tooltip("Give up on this word — counts as a loss (" + chord(giveUpLetter) + ")").
			OnClick(a.giveUp)
	})
}

// iconButton is a button with an icon before its label.
func iconButton(icon *ui.SVG, label string) ui.Element {
	return ui.Button("").Label(label).Children(func() {
		ui.Icon(icon)
		ui.Text(label).Style(s.SingleLine(true))
	})
}

// result is the card that takes the keyboard's place once the word is over:
// what happened, what the word was, and what comes next.
func (a *App) result() {
	won := a.view.Select(func(v *shown) bool { return v.Result == game.Won })
	tone := func() s.Color {
		if won.Get() {
			return s.Palette.Success
		}
		return s.Palette.Danger
	}
	headline := a.view.Select(func(v *shown) string {
		switch {
		case v.Notice != (notice{}):
			return v.Notice.text
		case v.Result == game.Won:
			return gameWon
		}
		return gameLost
	})
	matchOver := a.view.Select(func(v *shown) bool { return v.MatchOver })
	deal := a.view.Select(func(v *shown) int { return v.Deal })
	taught := a.view.Select(func(v *shown) bool { return v.KeysTaught })
	ui.Column().Style(s.Width(func() float32 { k := a.sizes.keys.Get(); return rowWidth(k.perRow, k.size) }),
		s.Gap(14), s.Padding(18, 22), s.Radius(14), s.BorderWidth(1),
		s.Background(func() s.Color { return tone().Alpha(0.1) }),
		s.BorderColor(func() s.Color { return tone().Alpha(0.45) })).Children(func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(headline).Style(s.FontSize(20), bold, s.TextColor(tone))
				ui.Show(func() bool { f := a.points.Get(); return won.Get() && f.points > 0 && f.deal == deal.Get() }, func() {
					a.pointsPill(tone)
				})
			})
			ui.Text(a.view.Select(func(v *shown) string { return "The word was " + v.Word }))
		})
		ui.Show(matchOver, func() {
			// The last word of the match: the button leads to its summary
			// rather than to a next word there is not.
			ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Text("That was the last word of the match.").Style(s.FontSize(13), muted)
				ui.Spacer()
				ui.PrimaryButton("See the match").Style(s.Padding(10, 22)).Tooltip("See the match (Enter)").
					OnClick(a.showSummary)
			})
		}, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Show(taught, func() {
					ui.Text("Press Enter for the next word.").Style(s.FontSize(13), muted)
				})
				ui.Spacer()
				ui.PrimaryButton("New Game").Style(s.Padding(10, 22)).Tooltip("Next word (Enter)").
					OnClick(a.nextWord)
			})
		})
	})
}

// wordLabel names the word's row for screen readers by its length alone,
// which tells them no more than the blanks on screen do.
func wordLabel(word string) string {
	return fmt.Sprintf("The word, %d letters", len([]rune(word)))
}

// playedLabel is what a played key, or a missed letter, says to assistive
// technology: the letter, and whether it was in the word.
func playedLabel(letter rune, state keyState) string {
	if state == keyCorrect {
		return string(letter) + ", in the word"
	}
	return string(letter) + ", not in the word"
}

// gallowsLabel names the drawing for screen readers, which cannot see it.
func gallowsLabel(wrong, budget int) string {
	return fmt.Sprintf("The gallows, %d of %d wrong guesses", wrong, budget)
}
