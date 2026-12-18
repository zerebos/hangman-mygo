package app

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/gallows"
	"github.com/zerebos/hangman-mygo/internal/game"
)

const (
	// swayTime is how long the figure swings after a new part.
	swayTime = 2200 * time.Millisecond
	// swayAngle is how far it swings at first, in degrees, and swayLost how
	// far on the guess that loses the word.
	swayAngle = 4.5
	swayLost  = 11
	// swayCycles is how many swings it makes before it comes to rest.
	swayCycles = 3.5
	// partStep is how much longer the draw-on takes for each extra part,
	// when giving up spends several at once.
	partStep = 220 * time.Millisecond
	// penDot is the radius of the pen tip leading a stroke being drawn, in
	// design units.
	penDot = 5
)

// ropeYellow is the rope's color, which the theme has no token for.
var ropeYellow = s.LightDark(s.Hex("#ca8a04"), s.Hex("#facc15"))

// gallowsState is what the gallows draws from the game.
type gallowsState struct {
	wrong, budget int
	// from is the wrong guesses before the parts the last change drew on:
	// one fewer than wrong, or as many as the word had when it was given up
	// on, so the parts giving up spent draw on one after another.
	from int
}

// lost is whether the last guess is spent.
func (g gallowsState) lost() bool { return g.budget > 0 && g.wrong >= g.budget }

// drawGallows paints the gallows and as much of the victim as wrong guesses
// out of budget have earned. Package gallows is the geometry; this only maps
// it into the element's box, colors it, and moves it.
//
// The frame stays quiet in the muted text color, the rope is yellow, and the
// victim is drawn in the text color, the strongest contrast there is,
// because it is what you are meant to watch. When the last guess goes, the
// whole figure turns red.
//
// Two things move. The newest part draws itself on behind a pen tip, and the
// rope and the figure swing from the beam as the part lands, harder on the
// guess that loses the word, settling as a pendulum does. Both are worked
// out from the clock as the drawing paints, from when the part landed, and
// the drawing asks for the next frame only while one of them moves.
//
// Every line is roughened as a marker draws it: wobbling, tapered and run
// past its ends.
func (a *App) drawGallows() {
	c := ui.Current()
	state := a.view.Select(func(v *shown) gallowsState {
		from := max(v.Wrong-1, 0)
		if v.GaveUpFrom >= 0 && v.Result == game.Lost {
			from = v.GaveUpFrom
		}
		return gallowsState{wrong: v.Wrong, budget: v.Budget, from: from}
	})
	// landed is when the newest part landed, or zero while nothing has since
	// the drawing was made.
	var landed time.Time
	var box ui.Element
	box = ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(160), a.glide()).
		Label(func() string { g := state.Get(); return gallowsLabel(g.wrong, g.budget) }).
		Draw(func(pt *ui.Painter, r ui.Rect) {
			paintGallows(pt, r, state.Peek(), landed, mixPair(ropeYellow, a.light.Peek()))
		})
	onRise(func() int { return state.Get().wrong }, func(int) { landed = c.Now() })
	ui.Watch(state.Get, func(_, _ gallowsState) { box.Repaint() })
	// The rope fades with the theme, which a drawing does not follow by itself.
	ui.Watch(a.light.Get, func(_, _ float32) { box.Repaint() })
}

// paintGallows paints g into r, moving as it does landed ago, with the rope
// in rope.
func paintGallows(pt *ui.Painter, r ui.Rect, g gallowsState, landed time.Time, rope s.Color) {
	fit := gallows.Fit(r.W, r.H)
	if fit.Scale <= 0 {
		return
	}
	figure := s.Palette.Text
	if g.lost() {
		figure = s.Palette.Danger
	}
	colors := map[gallows.Ink]s.Color{
		gallows.Frame:  s.Palette.TextMuted,
		gallows.Rope:   rope,
		gallows.Figure: figure,
		gallows.Face:   figure,
	}

	settled := gallows.PartsDrawn(g.budget, g.from)
	drawn := gallows.PartsDrawn(g.budget, g.wrong)
	progress, swing := float32(1), float32(0)
	if g.wrong > 0 && !landed.IsZero() && !pt.ReduceMotion() {
		since := pt.Now().Sub(landed)
		drawFor := drawOn + partStep*time.Duration(max(drawn-settled-1, 0))
		progress = ui.EaseOut(min(float32(since)/float32(drawFor), 1))
		t := min(float32(since)/float32(swayTime), 1)
		angle := float32(swayAngle)
		if g.lost() {
			angle = swayLost
		}
		// A sine whose swing dies away, so it starts at rest, swings out as
		// the part lands, and ends exactly where it started.
		swing = angle * (1 - t) * (1 - t) * float32(math.Sin(float64(t)*swayCycles*2*math.Pi))
		if since < max(drawFor, swayTime) {
			pt.RepaintNext()
		}
	}

	// The figure is built whole and cut to the newest part's progress only
	// after it is roughened, so a hand-drawn line keeps its wobble while it
	// is drawn on instead of shimmering. The strokes from settled on are the
	// newest part's, and the face's when it arrives with that part.
	parts := gallows.FigureStrokes(g.budget, g.wrong, 1)
	fresh := len(parts)
	if drawn != settled {
		fresh = min(settled, len(parts))
	}
	look := func(st gallows.Stroke, seed int) gallows.Stroke {
		return st.Rough(uint64(seed)*7919+11, 1.4)
	}
	var still, hanging, drawing []gallows.Stroke
	for i, st := range gallows.FrameStrokes() {
		if st.Ink == gallows.Rope {
			hanging = append(hanging, look(st, i))
		} else {
			still = append(still, look(st, i))
		}
	}
	// The fresh strokes share the progress in turn, so several parts draw
	// on one after another; the face, after the last part, goes with it.
	partsFresh := max(drawn-settled, 1)
	for i, st := range parts {
		st = look(st, 100+i)
		if i >= fresh {
			turn := float32(min(i, drawn-1) - settled)
			own := min(max(progress*float32(partsFresh)-turn, 0), 1)
			st = st.Partial(own)
			if own < 1 && len(st.Points) > 0 {
				drawing = append(drawing, st)
			}
		}
		hanging = append(hanging, st)
	}

	at := func(q gallows.Point) (float32, float32) {
		m := fit.Map(q)
		return r.X + m.X, r.Y + m.Y
	}
	path := func(points []gallows.Point) *ui.Path {
		var path ui.Path
		for i, q := range points {
			x, y := at(q)
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		return &path
	}
	stroke := func(st gallows.Stroke) {
		if len(st.Points) < 2 {
			return
		}
		width, color := fit.LineWidth(st.Width), colors[st.Ink]
		// A marker's line: thinner toward both ends, segment by segment,
		// with a faint second pass alongside it.
		n := len(st.Points)
		for j := 1; j < n; j++ {
			u := float32(j) / float32(n)
			taper := 0.55 + 0.45*min(1, u/0.15, (1-u)/0.15)
			pt.StrokePath(path(st.Points[j-1:j+1]), width*taper, color)
		}
		pt.StrokePath(path(st.Points), width*0.35, color.Alpha(0.35))
	}

	for _, st := range still {
		stroke(st)
	}
	px, py := at(gallows.Pivot())
	pt.Transform(ui.Rotation(swing).Around(px, py), func() {
		for _, st := range hanging {
			stroke(st)
		}
		// The pen tip rides the end of each stroke still being drawn.
		if progress < 1 {
			for _, st := range drawing {
				if len(st.Points) == 0 {
					continue
				}
				x, y := at(st.Points[len(st.Points)-1])
				var dot ui.Path
				dot.Circle(x, y, penDot*fit.Scale*(1-progress*0.5))
				pt.FillPath(&dot, colors[st.Ink])
			}
		}
	})
}
