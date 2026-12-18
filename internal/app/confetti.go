package app

import (
	"math"
	"math/rand/v2"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// confettiLife is how long a burst is in the air, fading over its last
// third.
const confettiLife = 2600 * time.Millisecond

// gravity pulls the pieces down, in DIPs per second squared.
const gravity = 900

var confettiColors = []s.Color{
	s.Hex("#26ccff"), s.Hex("#a25afd"), s.Hex("#ff5e7e"), s.Hex("#88ff5a"),
	s.Hex("#fcff42"), s.Hex("#ffa62d"), s.Hex("#ff36ff"),
}

// piece is one piece of confetti: where it is thrown from, as fractions of
// the window, how fast, and how it looks and turns.
type piece struct {
	x, y   float32
	vx, vy float32 // DIPs per second
	w, h   float32
	spin   float32 // degrees per second
	color  s.Color
}

// newConfetti throws two bursts up and inwards from the lower corners.
func newConfetti() []piece {
	pieces := make([]piece, 0, 120)
	for side := range 2 {
		x, dir := float32(0.08), float32(1)
		if side == 1 {
			x, dir = 0.92, -1
		}
		for range 60 {
			angle := (55 + 25*rand.Float64()) * math.Pi / 180
			speed := 700 + 500*rand.Float64()
			pieces = append(pieces, piece{
				x: x, y: 0.95,
				vx:    dir * float32(math.Cos(angle)*speed),
				vy:    -float32(math.Sin(angle) * speed),
				w:     8 + 4*rand.Float32(),
				h:     5 + 4*rand.Float32(),
				spin:  (180 + 360*rand.Float32()) * float32(1-2*rand.IntN(2)),
				color: confettiColors[rand.IntN(len(confettiColors))],
			})
		}
	}
	return pieces
}

// confetti throws a burst over its parent as it is made. It takes no input,
// so what is under it stays usable, and with less motion it throws nothing.
// It works out where the pieces are from the clock as it paints, and asks
// for the next frame until they have landed.
func confetti() {
	pieces := newConfetti()
	thrown := ui.Current().Now()
	ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0)).
		IgnoreInput(true).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		t := float32(p.Now().Sub(thrown)) / float32(confettiLife)
		if t >= 1 || p.ReduceMotion() {
			return
		}
		p.RepaintNext()
		secs := t * float32(confettiLife.Seconds())
		fade := min(1, (1-t)*3)
		for _, pc := range pieces {
			x := r.X + pc.x*r.W + pc.vx*secs
			y := r.Y + pc.y*r.H + pc.vy*secs + gravity/2*secs*secs
			// Air drag, roughly: the pieces slow as they go, so they hang at
			// the top of their arc instead of shooting off the window.
			x -= pc.vx * secs * secs * 0.25
			p.Transform(ui.Rotation(pc.spin*secs).Around(x, y), func() {
				p.Fill(ui.Rect{X: x - pc.w/2, Y: y - pc.h/2, W: pc.w, H: pc.h}, pc.color.Alpha(fade), 1)
			})
		}
	})
}
