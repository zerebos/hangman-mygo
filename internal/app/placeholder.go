package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// header is the bar above the stage: the wordmark, and where the window is
// dragged from.
func (a *App) header() {
	ui.Row().Style(s.Height(52), s.Padding(0, 20), s.Align(s.Center)).DragWindow().Children(func() {
		ui.Text("Hangman!").Style(s.FontSize(16), bold)
	})
}

// summary is the screen a match ends on.
func (a *App) summary() {
	ui.Column().Style(filled, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text("The match is over.").Style(s.FontSize(20), bold)
	})
}
