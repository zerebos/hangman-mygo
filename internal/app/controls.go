package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// controlW is how wide each window control is, as Windows draws its own.
const controlW = 46

var (
	iconMinimize = thin(`<path d="M5 12h14"/>`)
	iconMaximize = thin(`<rect x="5" y="5" width="14" height="14" rx="1"/>`)
	iconRestore  = thin(`<rect x="5" y="8" width="11" height="11" rx="1"/><path d="M8 8V6a1 1 0 0 1 1-1h9a1 1 0 0 1 1 1v9a1 1 0 0 1-1 1h-2"/>`)
	iconShut     = thin(`<path d="M6 6l12 12"/><path d="M18 6 6 18"/>`)
)

// thin is an icon in the hairline stroke of the system's window controls.
func thin(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

// controlHover is how quickly a window control takes its hover colors.
var controlHover = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 90 * time.Millisecond}, Colors: true})

// windowControls draws minimize, maximize and close at the header's full
// height, in place of the system's shorter ones, once the window is set
// (SetWindow). Maximize is marked as the window's maximize button, so
// Windows 11 shows its snap layouts over it.
func (a *App) windowControls(height func() float32) {
	ui.DynamicOn(a.window.Get, func(w Window) {
		if w == nil {
			return
		}
		// Whether the window is maximized changes its size, so it is asked
		// again whenever the size changes, however it was maximized.
		maximized := ui.NewSignal(w.IsMaximized())
		size := a.ctx.Size()
		ui.Watch(size.Get, func(ui.Size, ui.Size) { maximized.Set(w.IsMaximized()) })

		ui.Row().Style(s.Height(height)).Children(func() {
			windowControl("Minimize", iconMinimize, height, s.Palette.SurfaceHover, s.Palette.Text).OnClick(w.Minimize)
			windowControl(func() string {
				if maximized.Get() {
					return "Restore"
				}
				return "Maximize"
			}, func() *ui.SVG {
				if maximized.Get() {
					return iconRestore
				}
				return iconMaximize
			}, height, s.Palette.SurfaceHover, s.Palette.Text).MaximizeButton().OnClick(func() {
				if w.IsMaximized() {
					w.Unmaximize()
				} else {
					w.Maximize()
				}
				maximized.Set(w.IsMaximized())
			})
			windowControl("Close", iconShut, height, s.Hex("#c42b1c"), s.Hex("#ffffff")).OnClick(w.Close)
		})
	})
}

// windowControl is one window control, which takes hover and hoverText as
// the pointer comes over it.
func windowControl[L ui.StringValue, I ui.SVGValue](label L, icon I, height func() float32, hover, hoverText s.Color) ui.Element {
	return ui.ButtonBase().Label(label).Style(s.Width(controlW), s.Height(height),
		s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(hover), s.TextColor(hoverText)), controlHover).Children(func() {
		ui.Icon(icon).Style(s.FontSize(16))
	})
}
