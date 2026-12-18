package app

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// View makes the window. It runs once, as the window opens. What it makes
// follows a.view, which every action fills (see publish), and the window's
// size, through a.sizes.
func (a *App) View() {
	c := ui.Current()
	a.ctx = c
	a.startTheme()
	a.drawerOpen = ui.AnimateTo(func() float32 {
		if a.showStats.Get() {
			return 1
		}
		return 0
	}, ui.Smooth)
	a.sizes = newSizes(a.drawerOpen)
	a.keys()
	ui.Column().Style(filled).Children(func() {
		a.header()
		// The stats drawer pushes the stage aside rather than lying over it,
		// so nothing on the board is ever hidden behind it. The keys size
		// themselves from the same spring, so they shrink in step with it
		// rather than jumping when it opens.
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			a.stage()
			a.drawer()
		})
		a.shortcutBar()
	})
	a.resetQuestion()
}

// drawerMoving is whether the stats drawer is on its way open or shut.
func (a *App) drawerMoving() bool { return !a.drawerOpen.Settled() }

// sizes is what the stage sizes itself from, worked out from the window's
// size as it changes. The view makes it, and the parts of the stage read it
// in their bindings.
type sizes struct {
	// shape is the board's shape (see boardShapeFor).
	shape *ui.Memo[boardShape]
	// room is how wide the stage's content can be, beside the stats drawer.
	room *ui.Memo[float32]
	// gallowsW is how wide the gallows column of a side-by-side board is.
	gallowsW *ui.Memo[float32]
	// keys is how many letter keys go on a row, and how big each one is.
	keys *ui.Memo[keyGrid]
	// drawerCovers is whether the stats drawer lies over the stage rather
	// than beside it: on a narrow page, and on a short one, whose board has
	// no room to give up.
	drawerCovers *ui.Memo[bool]
	// chipsBelow is whether the score chips have a row of their own under
	// the header, and wordmarkShown whether the header shows the wordmark.
	// A short page has no height to spare for a row of chips, so when it is
	// side by side they stay in the bar, and the wordmark makes room.
	chipsBelow, wordmarkShown *ui.Memo[bool]
}

// keyGrid is how many letter keys go on a row, and how big each one is (see
// keyLayout).
type keyGrid struct {
	perRow int
	size   float32
}

// newSizes works out the sizes from the window's size and from how far open
// the stats drawer is.
func newSizes(drawerOpen *ui.Animated) *sizes {
	window := ui.Current().Size()
	z := &sizes{}
	z.shape = ui.NewMemo(func() boardShape {
		w := window.Get()
		return boardShapeFor(w.Width, w.Height)
	})
	z.gallowsW = ui.NewMemo(func() float32 {
		gallows, _ := sideColumns(window.Get().Width)
		return gallows
	})
	z.drawerCovers = ui.NewMemo(func() bool {
		return window.Get().Width < drawerCoversW || z.shape.Get() != boardStacked
	})
	narrow := ui.NewMemo(func() bool { return window.Get().Width < chipsBelowW })
	z.chipsBelow = ui.NewMemo(func() bool { return narrow.Get() && z.shape.Get() != boardSideBySide })
	z.wordmarkShown = ui.NewMemo(func() bool { return !narrow.Get() || z.shape.Get() != boardSideBySide })
	z.room = ui.NewMemo(func() float32 {
		w := window.Get().Width
		if z.shape.Get() == boardSideBySide {
			// The drawer always covers a short page, so it takes no room
			// here.
			_, room := sideColumns(w)
			return room
		}
		if !z.drawerCovers.Get() {
			w -= drawerW * drawerOpen.Get()
		}
		return min(w, stageW) - 2*stagePad
	})
	z.keys = ui.NewMemo(func() keyGrid {
		perRow, size := keyLayout(z.room.Get())
		if z.shape.Get() == boardSideBySide {
			size = min(size, sideMaxKey)
		}
		return keyGrid{perRow, size}
	})
	return z
}

// eyebrow is a small upper-case section label, the quietest text there is.
func eyebrow[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(s.FontSize(11), bold, muted, s.SingleLine(true))
}

// shortcutBar lists the shortcuts along the bottom of the window. It is
// quieter than the stage, but stays, because a tooltip only teaches a
// shortcut to someone who already suspects there is one.
func (a *App) shortcutBar() {
	taught := a.view.Select(func(v *shown) bool { return v.KeysTaught })
	legend := a.view.SelectFunc(func(v *shown) []legendEntry { return v.Legend }, slices.Equal)
	key := s.Of(s.FontSize(11), s.Font("monospace"), muted, s.Padding(1, 6), s.Radius(4),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	ui.Show(taught, func() {
		ui.Row().Style(s.Wrap(true), s.Justify(s.Center), s.Gap(18), s.Padding(8, 20), s.Opacity(0.85)).Children(func() {
			// A row is made anew when its entry changes, as one going live.
			ui.For(legend, func(e legendEntry) legendEntry { return e }, func(e legendEntry) {
				ui.Row().Style(s.Gap(6), s.Align(s.Center), s.When(!e.live, s.Opacity(0.4))).Children(func() {
					ui.Text(e.shortcut.keys()).Style(key)
					ui.Text(e.shortcut.label()).Style(s.FontSize(11), muted)
				})
			})
		})
	})
}
