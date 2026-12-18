package app

import (
	"reflect"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/settings"
)

// themeFade is how long the switch between light and dark takes.
const themeFade = 350 * time.Millisecond

// lightOf is how light the window is in theme t: 0 dark, 1 light.
func lightOf(t settings.Theme) float32 {
	if t == settings.Light {
		return 1
	}
	return 0
}

// themeFader is the fade between light and dark: how light the window was
// when the last switch began, when that was, and how light it is headed for.
type themeFader struct {
	from, to float32
	at       time.Time
	// loop runs the fade, one step a frame, while it lasts.
	loop *ui.FrameLoop
}

// startTheme gives the window the theme of the settings, with no fade into
// it, and makes the loop that later switches fade on.
//
// Every widget and every surface takes its colors from the theme, so fading
// this one value fades the whole window at once. A theme set from the frame
// loop takes effect in that frame, with no easing of its own, so the widgets
// keep up with the fade, and motion under way during it goes on.
func (a *App) startTheme() {
	c := ui.Current()
	l := lightOf(a.settings.Theme)
	a.light = ui.NewSignal(l)
	a.fade = themeFader{from: l, to: l}
	c.SetTheme(blendThemes(ui.DarkTheme(), ui.LightTheme(), l))
	a.fade.loop = ui.OnFrame(a.stepFade)
}

// fadeTheme fades the window to the theme of the settings, from wherever a
// fade under way has got to.
func (a *App) fadeTheme() {
	if a.fade.loop == nil {
		return
	}
	a.fade.from, a.fade.to, a.fade.at = a.light.Peek(), lightOf(a.settings.Theme), a.ctx.Now()
	a.fade.loop.Start()
}

// stepFade sets the frame's theme, part way through the fade, and says
// whether the fade goes on. With less motion it switches at once.
func (a *App) stepFade(f ui.Frame) bool {
	l := a.fade.to
	if t := float32(f.Now.Sub(a.fade.at)) / float32(themeFade); t < 1 && !a.ctx.Preferences().ReduceMotion {
		l = a.fade.from + (a.fade.to-a.fade.from)*ui.EaseInOut(max(t, 0))
	}
	a.light.Set(l)
	a.ctx.SetTheme(blendThemes(ui.DarkTheme(), ui.LightTheme(), l))
	return l != a.fade.to
}

// themed is a color for a style, as the theme shows it: a color of s.LightDark mixed as light as
// the window is, so it fades with the theme rather than switching half way,
// and any other color as it is.
func (a *App) themed(c s.Color) func() s.Color {
	return func() s.Color { return mixPair(c, a.light.Get()) }
}

// mixPair is c as it shows in a window light of the way from dark to light
// (see themed).
func mixPair(c s.Color, light float32) s.Color {
	lit, dark, ok := c.Pair()
	switch {
	case !ok:
		return c
	case light <= 0:
		return dark
	case light >= 1:
		return lit
	}
	return dark.MixOklab(lit, light)
}

// blendThemes is the theme t of the way from a to b: every color mixed in
// Oklab, so the midway colors keep their lightness and saturation instead of
// going through a dull gray, and everything else taken from whichever theme
// is nearer. Colors are found by reflection, so a color the theme gains in a
// later mygo blends too.
func blendThemes(a, b *ui.Theme, t float32) *ui.Theme {
	switch {
	case t <= 0:
		return a
	case t >= 1:
		return b
	}
	out := *a
	if t >= 0.5 {
		out = *b
	}
	va, vb, vo := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem(), reflect.ValueOf(&out).Elem()
	colorType := reflect.TypeOf(s.Color{})
	for i := range vo.NumField() {
		if vo.Field(i).Type() != colorType || !vo.Field(i).CanSet() {
			continue
		}
		ca := va.Field(i).Interface().(s.Color)
		cb := vb.Field(i).Interface().(s.Color)
		vo.Field(i).Set(reflect.ValueOf(ca.MixOklab(cb, t)))
	}
	return &out
}
