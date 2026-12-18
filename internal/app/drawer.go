package app

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
	"github.com/zerebos/hangman-mygo/internal/stats"
)

// drawerBackground is half way from the theme's background to its surface,
// a step below the cards that sit on it.
var drawerBackground = func() s.Color {
	l, d := ui.LightTheme(), ui.DarkTheme()
	return s.LightDark(l.Background.Mix(l.Surface, 0.5), d.Background.Mix(d.Surface, 0.5))
}()

// drawer is the lifetime stats, in a panel along the right edge beside the
// stage, because the tally is worth reading while you play. On a page too
// narrow to share (see sizes.drawerCovers) it covers the stage instead, over
// a shade that closes it when tapped.
//
// It is made while it shows at all, so each opening makes it afresh and its
// numbers count up again.
func (a *App) drawer() {
	covers := a.sizes.drawerCovers
	window := a.ctx.Size()
	width := func() float32 {
		if covers.Get() {
			return min(drawerW, window.Get().Width)
		}
		return drawerW
	}
	shown := ui.NewMemo(func() bool { return a.drawerOpen.Get() > 0.001 })
	ui.Show(shown, func() {
		// The shade comes before the drawer, because a later sibling draws
		// on top, and the drawer must lie over the shade.
		ui.Show(covers, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0),
				s.Background(s.Hex("#000000")), ui.LiveOpacity(func() float32 { return 0.4 * a.drawerOpen.Get() })).
				AccessHidden(true).OnClick(func() { a.showStats.Set(false) })
		})
		// The outer box is as wide as the drawer is open and clips. The
		// panel in it keeps its full width, so it slides in from the edge
		// rather than being laid out anew at every width on the way.
		ui.Box().Style(s.Shrink(0), s.Overflow(s.ClipX),
			s.Width(func() float32 { return width() * a.drawerOpen.Get() }),
			s.Dynamic(func() s.Attr {
				if covers.Get() {
					return s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Right(0))
				}
				return s.Attr{}
			})).Children(func() { a.drawerPanel(width) })
	})
}

func (a *App) drawerPanel(width func() float32) {
	tally := a.view.Select(func(v *shown) stats.Stats { return v.Stats })
	ui.Column().Style(s.Width(width), s.Height(s.Fill), s.Gap(16), s.Padding(18, 20),
		s.Background(a.themed(drawerBackground)), s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text("Lifetime stats").Style(s.FontSize(16), bold)
			ui.Spacer()
			ui.Button("").Label("Close stats").Tooltip("Close").Children(func() {
				ui.Icon(iconClose)
			}).OnClick(func() { a.showStats.Set(false) })
		})
		// The tally scrolls between the title and Reset stats, which stay
		// put, because a phone held sideways is shorter than the tally.
		ui.ScrollView().Style(s.Grow(1), s.Gap(16)).Children(func() {
			tiles := []statTile{
				{"POINTS", func(st stats.Stats, t float32) string { return counted(st.Points)(t) }, s.Palette.Text},
				{"WIN RATE", func(st stats.Stats, t float32) string { return percent(st.WinRate() * t) }, s.Palette.Text},
				{"WORDS WON", func(st stats.Stats, t float32) string { return counted(st.WordsWon)(t) }, s.Palette.Success},
				{"WORDS LOST", func(st stats.Stats, t float32) string { return counted(st.WordsLost)(t) }, s.Palette.Danger},
				{"STREAK", func(st stats.Stats, t float32) string { return counted(st.Streak)(t) }, s.Palette.Success},
				{"BEST STREAK", func(st stats.Stats, t float32) string { return counted(st.BestStreak)(t) }, bestBlue},
				{"MATCHES W / L / T", func(st stats.Stats, t float32) string {
					return counted(st.MatchesWon)(t) + " / " + counted(st.MatchesLost)(t) + " / " + counted(st.MatchesTied)(t)
				}, s.Palette.Text},
			}
			// Two tiles a row, and the matches on a row of their own.
			for i := 0; i < len(tiles); i += 2 {
				ui.Row().Style(s.Gap(12)).Children(func() {
					for j := i; j < min(i+2, len(tiles)); j++ {
						a.stat(tally, j, tiles[j])
					}
				})
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
			ui.Column().Style(s.Gap(6)).Children(func() {
				breakdownRow(func() { eyebrow("LEVEL") }, func() {
					for _, h := range []string{"POINTS", "WON", "LOST", "PLAYED"} {
						ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() { eyebrow(h) })
					}
				})
				for _, d := range game.Difficulties {
					breakdownRow(func() {
						ui.Text(d.Label()).Style(s.FontSize(13), muted)
					}, func() {
						for _, cell := range []struct {
							value func(b stats.Bucket) string
							color s.Color
						}{
							{func(b stats.Bucket) string { return fmt.Sprint(b.Points) }, s.Palette.Text},
							{func(b stats.Bucket) string { return fmt.Sprint(b.WordsWon) }, s.Palette.Success},
							{func(b stats.Bucket) string { return fmt.Sprint(b.WordsLost) }, s.Palette.Danger},
							{func(b stats.Bucket) string { return fmt.Sprint(b.MatchesPlayed()) }, s.Palette.TextMuted},
						} {
							ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
								ui.Text(func() string { st := tally.Get(); return cell.value(st.ForDifficulty(d)) }).
									Style(s.FontSize(13), bold, s.TextColor(cell.color))
							})
						}
					})
				}
			})
		})
		ui.Button("").Label("Reset stats").Tooltip("Throw away every point, streak and tally").
			Style(s.TextColor(s.Palette.Danger), s.BorderWidth(1), s.BorderColor(s.Palette.Danger.Alpha(0.6))).
			Children(func() {
				ui.Icon(iconDelete)
				ui.Text("Reset stats").Style(s.SingleLine(true))
			}).OnClick(func() { a.confirmReset.Set(true) })
	})
}

// resetQuestion asks before Reset stats throws the tally away. Reset is
// destructive, so Keep them is the default, and Enter keeps the stats.
func (a *App) resetQuestion() {
	tally := a.view.Select(func(v *shown) stats.Stats { return v.Stats })
	ui.AlertDialog(a.confirmReset, resetTitle, func() string {
		st := tally.Get()
		return resetStatsSummary(&st)
	},
		ui.AlertButton{Label: resetCancel},
		ui.AlertButton{Label: resetOK, Destructive: true, OnClick: a.resetStats},
	)
}

// statTile is one number of the drawer: its caption, its value from the
// tally as it reads t of the way through counting up (from 0 to 1), and its
// color.
type statTile struct {
	label string
	value func(st stats.Stats, t float32) string
	color s.Color
}

// counted is a number that counts up from zero.
func counted[N uint32 | uint64](n N) func(t float32) string {
	return func(t float32) string { return fmt.Sprint(N(float64(n)*float64(t) + 0.5)) }
}

// Counting up, as the drawer opens: how long one tile takes, and how long
// each waits after the one before it, after statCountDelay for the drawer to
// start sliding in.
const (
	statCount      = 700 * time.Millisecond
	statStagger    = 80 * time.Millisecond
	statCountDelay = 120 * time.Millisecond
)

// stat is one number over its caption. Its number counts up from zero as the
// drawer opens, a beat after the tile before it, as the summary's do. Once
// counted, a number that changes rolls to its new value, as the header's
// chips do.
func (a *App) stat(tally *ui.Memo[stats.Stats], index int, tile statTile) {
	t := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: statCount, Value: 1, Ease: ui.EaseOut}},
		ui.KeyframeOptions{Delay: statCountDelay + time.Duration(index)*statStagger})
	counting := ui.NewMemo(func() bool { return t.Get() < 1 })
	value := s.Of(s.FontSize(20), bold, s.TextColor(a.themed(tile.color)), s.SingleLine(true))
	ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2), s.Padding(10, 12), s.Radius(10),
		s.Background(s.Palette.Surface)).Children(func() {
		ui.Show(counting, func() {
			ui.Text(func() string { return tile.value(tally.Get(), t.Get()) }).Style(value)
		}, func() {
			ui.Text(func() string { return tile.value(tally.Get(), 1) }).Style(value).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
		eyebrow(tile.label)
	})
}

// breakdownRow is one line of the per-difficulty table: a label column wide
// enough for its own heading, then four numbers on a shared grid.
func breakdownRow(label, cells func()) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(labelColW), s.Shrink(0)).Children(label)
		cells()
	})
}
