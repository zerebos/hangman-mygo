package app

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
)

// summary is the screen a match ends on: how it went, the match's numbers
// counting up one after another, and the way into the next match.
//
// It is made as it shows, and nothing changes the match while it shows, so
// it reads the match once. The streaks and the score follow the tally,
// which Reset stats can change under it.
func (a *App) summary() {
	g := a.game
	headline, outcome := matchHeadline(g)
	tone := bestBlue
	switch outcome {
	case game.MatchWon:
		tone = s.Palette.Success
	case game.MatchLost:
		tone = s.Palette.Danger
	}
	tally := a.view.Select(func(v *shown) [3]int {
		return [3]int{int(v.MatchPoints), int(v.Stats.Streak), int(v.Stats.BestStreak)}
	})

	ui.Column().Style(filled, s.Align(s.Center), s.Justify(s.Center), s.Gap(28), s.Padding(24)).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			eyebrow("MATCH OVER · " + subtitle(g))
			ui.Text(headline).Style(s.FontSize(40), bold, s.TextAlign(s.Center), s.TextColor(a.themed(tone)))
			if n := matchSummary(g, a.session); n != nil {
				ui.Text(n.text).Style(s.FontSize(14), s.TextAlign(s.Center), muted)
			}
		})
		// Both rows wrap, centered, on a page too narrow for them.
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.Center), s.Gap(12)).Children(func() {
			won, lost := g.WordsWon(), g.WordsLost()
			tiles := []struct {
				label  string
				value  func() int
				suffix string
				color  s.Color
			}{
				{"WORDS WON", func() int { return won }, fmt.Sprintf(" / %d", g.TotalWords()), s.Palette.Success},
				{"WORDS LOST", func() int { return lost }, "", s.Palette.Danger},
				{"MATCH POINTS", func() int { return tally.Get()[0] }, "", s.Palette.Text},
				{"STREAK", func() int { return tally.Get()[1] }, "", s.Palette.Success},
				{"BEST STREAK", func() int { return tally.Get()[2] }, "", bestBlue},
			}
			for i, tile := range tiles {
				a.countTile(i, tile.label, tile.value, tile.suffix, tile.color)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.Center), s.Gap(10), s.Align(s.Center)).Children(func() {
			if a.canReplay() {
				ui.PrimaryButton("Play " + subtitle(g) + " again").Style(s.Padding(10, 22)).
					Tooltip("Start a new match (Enter)").OnClick(a.playAgain)
			}
			for _, d := range game.Difficulties {
				if d == g.Difficulty() {
					continue
				}
				ui.Button(d.Label()).Style(s.Padding(10, 16)).OnClick(func() { a.setDifficulty(d) })
			}
			if a.canOpenFiles() {
				ui.Button("Open word list…").Style(s.Padding(10, 16)).OnClick(a.openWordList)
			}
		})
		if outcome == game.MatchWon {
			confetti()
		}
	})
}

// countTile is one number of the summary, rising into place and counting up
// from zero, each tile a beat after the one before it.
func (a *App) countTile(index int, label string, value func() int, suffix string, color s.Color) {
	t := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
		ui.KeyframeOptions{Delay: time.Duration(index) * 140 * time.Millisecond})
	ui.Column().Style(s.Width(132), s.Gap(4), s.Padding(14, 16), s.Radius(12), s.Background(s.Palette.Surface),
		ui.LiveOpacity(func() float32 { return min(1, t.Get()*4) }),
		ui.LivePose(func() s.Transform { return s.Transform{Y: 10 * (1 - min(1, t.Get()*2))} })).Children(func() {
		ui.Text(func() string { return fmt.Sprintf("%d%s", int(float32(value())*t.Get()+0.5), suffix) }).
			Style(s.FontSize(26), bold, s.TextColor(a.themed(color)), s.SingleLine(true))
		eyebrow(label)
	})
}
