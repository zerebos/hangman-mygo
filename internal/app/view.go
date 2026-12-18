//go:build ignore

package app

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

// palette is the theme's colors plus the two the mygo theme has no token
// for: the rope's yellow and the best streak's blue.
type palette struct {
	*ui.Theme
	yellow, blue ui.Color
}

func paletteFor(t *ui.Theme) palette {
	if t.Dark {
		return palette{t, ui.Hex("#facc15"), ui.Hex("#60a5fa")}
	}
	return palette{t, ui.Hex("#ca8a04"), ui.Hex("#2563eb")}
}

// View builds the window from the state, for every frame.
func (a *App) View(c *ui.Context) {
	p := a.theme(c)

	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}

	if a.handleKeys(c) {
		a.keysPressed = true
	}
	a.pointsNow = a.advancePoints(c)
	a.bestHeld = a.advanceBest(c)

	ui.Column(c).Fill().Children(func() {
		a.header(c, p)
		// The stats drawer pushes the stage aside rather than lying over it,
		// so nothing on the board is ever hidden behind it. Its width springs
		// open and shut, and the keys read the same value, so they shrink in
		// step with it rather than jumping when it opens.
		body := ui.Row(c.Key("body")).Grow(1).AlignItems(ui.Stretch)
		target := float32(0)
		if a.showStats {
			target = 1
		}
		a.drawerShown = body.AnimateTo("drawer", target, ui.Smooth)
		a.drawerMoving = !body.Settled("drawer")
		body.Children(func() {
			a.stage(c, p)
			if a.drawerShown > 0.001 {
				a.drawer(c, p)
			}
		})
		a.shortcutBar(c, p)
	})

	if ui.AlertDialog(c, &a.confirmReset, resetTitle, resetStatsSummary(a.session.Stats()), resetCancel, resetOK) == 1 {
		a.resetStats()
	}

	// Last, so what the keys and the clicks of this frame did is read out
	// in this frame.
	if len(a.announcement) > 0 {
		text := strings.Join(a.announcement, " ")
		c.Announce(text)
		if a.opts.Announce != nil {
			a.opts.Announce(text)
		}
		a.announcement = nil
	}
}

// stageRoom is how wide the stage's content can be in this frame, beside
// the drawer.
func (a *App) stageRoom(c *ui.Context) float32 {
	w, h := c.Size()
	if boardShapeFor(w, h) == boardSideBySide {
		// The drawer always covers a short page, so it takes no room here.
		_, room := sideColumns(w)
		return room
	}
	if !a.drawerCovers(c) {
		w -= drawerW * a.drawerShown
	}
	return min(w, stageW) - 2*stagePad
}

// drawerCovers is whether the stats drawer lies over the stage in this
// frame, rather than beside it: on a narrow page, and on a short one, whose
// board has no room to give up.
func (a *App) drawerCovers(c *ui.Context) bool {
	w, h := c.Size()
	return w < drawerCoversW || boardShapeFor(w, h) != boardStacked
}

// keyboardLayout is how many letter keys go on a row in this frame, and how
// big each one is.
func (a *App) keyboardLayout(c *ui.Context) (perRow int, size float32) {
	return keyLayout(a.stageRoom(c))
}

// card is a raised surface: the theme's surface laid over the background at
// part alpha, so it sits one step above the page in both themes.
func card(c *ui.Context, p palette) ui.Element {
	return ui.Column(c).Background(p.Surface.Alpha(0.6)).Border(1, p.Border).Radius(12)
}

// eyebrow is a small upper-case section label, the quietest text there is.
func eyebrow(c *ui.Context, p palette, text string) ui.Element {
	return ui.Text(c, text).FontSize(11).Bold().TextColor(p.TextMuted).SingleLine()
}

// shortcutBar lists the shortcuts along the bottom of the window. It is
// quieter than the stage, but stays, because a tooltip only teaches a
// shortcut to someone who already suspects there is one.
func (a *App) shortcutBar(c *ui.Context, p palette) {
	if !a.keysTaught() {
		return
	}
	ui.Row(c).Wrap().Justify(ui.Center).Gap(18).Padding(8, 20).Opacity(0.85).Children(func() {
		legend := shortcutLegend(a.game, legendState{
			clueShown:    a.clueShown,
			summaryShown: a.summaryShown,
			canReplay:    a.canReplay(),
			canOpenFiles: a.canOpenFiles(),
		})
		for _, h := range legend {
			entry := ui.Row(c).Gap(6).AlignItems(ui.Center)
			if !h.live {
				entry.Opacity(0.4)
			}
			entry.Children(func() {
				ui.Text(c, h.shortcut.keys()).FontSize(11).Font("monospace").TextColor(p.TextMuted).
					Padding(1, 6).Radius(4).Border(1, p.Border)
				ui.Text(c, h.shortcut.label()).FontSize(11).TextColor(p.TextMuted)
			})
		}
	})
}
