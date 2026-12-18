package app

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
)

var (
	placeholderPage = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(16))
	placeholderWord = s.Of(s.FontSize(40), s.FontWeight(s.Bold), s.Font("monospace"))
	placeholderNote = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
)

// View makes the window. It runs once, as the window opens: the texts below
// follow the parts of a.view they read, and change as actions publish.
func (a *App) View() {
	a.ctx = ui.Current()
	a.keys()
	cells := a.view.SelectFunc(func(v *shown) []game.Cell { return v.Cells }, slices.Equal)
	ui.Column().Style(placeholderPage).Children(func() {
		ui.Text(a.view.Select(func(v *shown) string { return v.Category })).Style(placeholderNote)
		ui.Text(func() string { return spelled(cells.Get()) }).Style(placeholderWord)
		ui.Textf("%d guesses left", a.view.Select(func(v *shown) int { return v.Left })).Style(placeholderNote)
		ui.Text(a.view.Select(func(v *shown) string { return v.Notice.text }))
	})
}

// spelled is the word as the board shows it, a blank for each letter not
// found yet.
func spelled(cells []game.Cell) string {
	var b strings.Builder
	for i, cell := range cells {
		if i > 0 {
			b.WriteByte(' ')
		}
		switch {
		case cell.Revealed:
			b.WriteRune(cell.Value)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}
