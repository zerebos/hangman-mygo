package app

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
	"github.com/zerebos/hangman-mygo/internal/settings"
)

// chipsBelowW is the narrowest the bar holds the score chips in its middle.
// A narrower window, which only a browser tab can be, puts them on a row of
// their own under the bar.
const chipsBelowW = 680

// bestBlue is the best streak's color, which the theme has no token for.
var bestBlue = s.LightDark(s.Hex("#2563eb"), s.Hex("#60a5fa"))

// header is the one bar above the stage, and it is the window's title bar
// too: the wordmark, where the words come from, the score as chips, and a
// menu for everything else.
func (a *App) header() {
	bar := a.ctx.TitleBar()
	height := func() float32 { return max(bar.Get().Height, 52) }
	chipsBelow := a.sizes.chipsBelow
	ui.Row().Style(s.Height(height), s.Gap(16), s.Align(s.Center), s.Dynamic(func() s.Attr {
		b := bar.Get()
		right := b.Right + 12
		if a.window.Get() != nil {
			// Our own controls end the bar, flush with the window's corner.
			right = 0
		}
		return s.Padding(0, right, 0, b.Left+20)
	})).DragWindow().Children(func() {
		ui.Show(a.sizes.wordmarkShown, func() {
			ui.Text("Hangman!").Style(s.FontSize(16), bold)
		})
		a.difficultyMenu()
		// The score sits in the middle of the bar, between who you are and
		// what you can do.
		ui.Spacer()
		ui.Show(func() bool { return !chipsBelow.Get() }, func() {
			a.chips()
			ui.Spacer()
		})
		a.menu()
		a.windowControls(height)
	})
	ui.Show(chipsBelow, func() {
		ui.Row().Style(s.Justify(s.Center), s.Padding(0, 16, 8, 16)).Children(a.chips)
	})
}

// chips is the scoreboard: the match's score, the streaks and the word.
func (a *App) chips() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		chip("Score", a.view.Select(func(v *shown) string { return fmt.Sprint(v.MatchPoints) }), s.Palette.Text)
		chip("Streak", a.view.Select(func(v *shown) string { return fmt.Sprint(v.Stats.Streak) }), s.Palette.Success)
		chip("Best", a.view.Select(func(v *shown) string { return fmt.Sprint(v.Stats.BestStreak) }), bestBlue)
		chip("Word", a.view.Select(func(v *shown) string { return fmt.Sprintf("%d/%d", v.WordNumber, v.TotalWords) }),
			s.Palette.TextMuted)
	})
}

// chip is one number of the scoreboard, small enough to live in the header.
func chip[V ui.StringValue](label string, value V, color s.Color) ui.Element {
	return ui.Row().Style(s.Align(s.Baseline), s.Gap(6), s.Padding(5, 12), s.Radius(999),
		s.Background(s.Palette.Surface)).Children(func() {
		ui.Text(label).Style(s.FontSize(11), muted, s.SingleLine(true))
		// The digits roll as they change, as a counter's do.
		ui.Text(value).Style(s.FontSize(14), bold, s.TextColor(color), s.SingleLine(true)).
			ContentTransition(ui.ContentTransition{Numeric: true})
	})
}

// difficultyMenu is a dropdown showing where the words come from: the
// difficulty in play, or the name of a list of your own. Choosing the
// difficulty in play mid-match changes nothing; once the match is over it
// replays the list.
//
// The button is made anew when its label changes, because a menu button's
// label is fixed when it is made.
func (a *App) difficultyMenu() {
	label := a.view.Select(func(v *shown) string { return v.Subtitle })
	ui.DynamicOn(label.Get, func(label string) {
		ui.PopoverMenuButton(label, func(m *ui.Menu) {
			// The warning says "this word" and never the word, which is the
			// answer.
			if a.game.HasWordToLose() {
				m.Item("Switching counts this word as a loss").Disabled(true)
				m.Separator()
			}
			current := a.game.Difficulty()
			for _, d := range game.Difficulties {
				m.Item(d.Label()).Radio(current == d).OnClick(func() { a.setDifficulty(d) })
			}
		}).Tooltip("Difficulty")
	})
}

// menu holds what the stage has no room for: opening a list, giving up, the
// lifetime stats and the theme. Each item shows the shortcut that does the
// same, which keys handles. The menu is filled as it opens, so it reads the
// game as it is then.
func (a *App) menu() {
	ui.Button("").Label("More").Tooltip("More").Children(func() {
		ui.Icon(iconDots)
	}).PopoverMenuButton(func(m *ui.Menu) {
		if a.canOpenFiles() {
			m.Item("Open word list…").Shortcut(ui.Cmd, ui.KeyO).OnClick(a.openWordList)
		}
		m.Item("Give up on this word").Shortcut(ui.Cmd, giveUpKey).Disabled(a.game.IsWordOver()).OnClick(a.giveUp)
		m.Item("Read out the word").Shortcut(ui.Cmd, readWordKey).OnClick(func() {
			a.say(wordSaid(a.game))
			a.publish()
		})
		m.Separator()
		m.Item("Lifetime stats").Checked(a.showStats.Peek()).OnClick(func() { a.showStats.Set(!a.showStats.Peek()) })
		m.Item("Sound effects").Checked(!a.settings.Mute).OnClick(a.toggleSound)
		theme := "Dark mode"
		if a.settings.Theme == settings.Dark {
			theme = "Light mode"
		}
		m.Item(theme).OnClick(a.toggleTheme)
	})
}
