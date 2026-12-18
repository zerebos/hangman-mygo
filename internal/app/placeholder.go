package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// summary is the screen a match ends on.
func (a *App) summary() {
	ui.Column().Style(filled, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text("The match is over.").Style(s.FontSize(20), bold)
	})
}
