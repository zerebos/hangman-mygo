package app

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Everything here is feel only: no timing can change a rule, a score or the
// layout. An effect of an event (a wrong guess, a guess, a win) is an
// animated value made with the element it moves, played by a watch when the
// count of those events goes up, and resting on how the element looks at
// rest. Keyframes go straight to their last value when the desktop asks for
// less motion.

const (
	shakeDuration = 320 * time.Millisecond
	// shakeDistance is how far the shake throws the word row at its widest.
	shakeDistance = 5
	// shakeCycles is a multiple of half a cycle, so the wave ends on zero.
	shakeCycles  = 2.5
	shakeSamples = 24

	pipPulse    = 600 * time.Millisecond
	pipHalo     = 12
	pipHaloFade = 0.6

	keySettle = 240 * time.Millisecond
	drawOn    = 520 * time.Millisecond
)

// shakeOffset is the word row's offset delta of the way through a shake: a
// sine damped to nothing, so it starts and ends at zero.
func shakeOffset(delta float32) float32 {
	return shakeDistance * (1 - delta) * float32(math.Sin(float64(delta*shakeCycles)*2*math.Pi))
}

// shakeFrames samples shakeOffset, because Keyframes plays straight segments.
var shakeFrames = func() []ui.Keyframe {
	frames := make([]ui.Keyframe, shakeSamples+1)
	for i := range frames {
		delta := float32(i) / shakeSamples
		frames[i] = ui.Keyframe{
			At:    time.Duration(float32(shakeDuration) * delta),
			Value: shakeOffset(delta),
			Ease:  ui.Linear,
		}
	}
	return frames
}()

// ramp is a sequence from 0 to 1 over d along ease.
func ramp(d time.Duration, ease ui.Easing) []ui.Keyframe {
	return []ui.Keyframe{{Value: 0}, {At: d, Value: 1, Ease: ease}}
}

// replay plays frames on x from their first value. Play alone starts from
// the value x shows, which for a 0-to-1 effect played a second time is 1,
// so it would run from 1 to 1 and show nothing.
func replay(x *ui.Animated, frames []ui.Keyframe, options ...ui.KeyframeOptions) {
	x.Jump(frames[0].Value)
	x.Play(frames, options...)
}

// onRise runs play with count's new value each time it goes up. It skips
// the value count has as the watch is made, so an element made by a guess
// does not play that guess again.
func onRise(count func() int, play func(n int)) {
	first := true
	ui.Watch(count, func(n, prev int) {
		if !first && n > prev {
			play(n)
		}
		first = false
	})
}

// onBecoming runs play each time cond turns true, after the value it has as
// the watch is made.
func onBecoming(cond func() bool, play func()) {
	first := true
	ui.Watch(cond, func(on, _ bool) {
		if !first && on {
			play()
		}
		first = false
	})
}

// reveal is a staggered fade-in: letters resolving one after another, each
// rising the last few pixels into place.
type reveal struct {
	fade, step time.Duration
	rise       float32
}

// winReveal is the whole word resolving left to right, once, when it is won.
var winReveal = reveal{fade: 260 * time.Millisecond, step: 55 * time.Millisecond, rise: 7}

// on fades an element in as the index-th letter of the reveal each time
// play turns true, and returns the attributes that show it. Only the paint
// moves, so the row measures the same the whole way through.
func (r reveal) on(play func() bool, index int) s.Attr {
	t := ui.NewAnimated(1, ui.Animation{})
	onBecoming(play, func() {
		replay(t, ramp(r.fade, ui.EaseInOut), ui.KeyframeOptions{Delay: r.step * time.Duration(index)})
	})
	return s.Of(ui.LiveOpacity(t), ui.LivePose(func() s.Transform { return s.Transform{Y: r.rise * (1 - t.Get())} }))
}

// The layout transitions. Each element of the stage glides to where the
// layout puts it, and to its height, so a row that changes height carries
// the rest of the stage with it smoothly. A spring rather than a curve, so a
// change that lands on its way turns smoothly instead of stopping dead.
//
// The width takes its new value at once. The content is laid out at each
// size on the way, so a word slot easing to a longer word's width wrapped
// the word onto two lines while it was narrower.
var (
	glideMotion = ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Height: true, Colors: true})

	// keysSwap folds the keyboard down and away as the result card takes
	// its place, quickly, so the card after it is not kept waiting. For the
	// next word it comes back at once rather than waiting for the card to
	// go: the keys are where a guess flies from, and a player typing the
	// moment the word is dealt would otherwise see letters fly out of a
	// keyboard that is not there yet.
	keysSwap = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}}),
		s.Enter(s.Opacity(0), s.Y(16), s.Scale(0.97)),
		s.Exit(s.Opacity(0), s.Y(10), s.Scale(0.94)),
	)
	// cardSwap rises the result card into the keyboard's place once the
	// keyboard has gone, so the two never lie across each other. It leaves
	// fast, fading under the keyboard coming back.
	cardSwap = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut}, AfterExits: true}),
		s.Enter(s.Opacity(0), s.Y(24), s.Scale(0.94)),
		s.Exit(s.Opacity(0), s.Y(6), s.Scale(0.98)),
	)
	// wordSwap slides the old word up and out as the next comes up from
	// below.
	wordSwap = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Smooth}),
		s.Enter(s.Opacity(0), s.Y(14)),
		s.Exit(s.Opacity(0), s.Y(-14)),
	)
	// sceneSwap trades the stage for the match's summary and back: the one
	// going sinks back and fades as the other comes forward.
	sceneSwap = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Smooth}),
		s.Enter(s.Opacity(0), s.Scale(1.04)),
		s.Exit(s.Opacity(0), s.Scale(0.96)),
	)
	// clueReveal opens the clue's line and fades it in.
	clueReveal = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Smooth}),
		s.Enter(s.Collapse(true), s.Opacity(0), s.Y(-6)),
		s.Exit(s.Collapse(true), s.Opacity(0)),
	)
	// keySettleMotion fades a key just played from an unplayed key's colors
	// into the ones its guess earned, rather than snapping to them.
	keySettleMotion = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: keySettle, Ease: ui.EaseInOut, Oklab: true}, Colors: true}),
		s.Enter(s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text)),
	)
)

// glide is the stage's glide (see glideMotion), except while the stats
// drawer moves. The stage then follows the drawer frame by frame, and a
// glide would trail behind it.
func (a *App) glide() s.Attr {
	return s.Dynamic(func() s.Attr {
		if a.drawerMoving() {
			return s.Attr{}
		}
		return glideMotion
	})
}

// letterMatch is the identity a letter shares between its key and where it
// lands, so the one appearing flies from the one gone. The deal is part of
// it, so a letter of the word just played never flies into the keyboard of
// the next, and n tells apart the flights of one letter to several cells.
type letterMatch struct {
	deal   int
	letter rune
	n      int
}

// flight is the transition of either end of the n-th flight of letter on
// the word dealt deal.
//
// The flights of a letter in several cells all leave at once, and the later
// ones take a little longer to arrive, so they still read as a stream. They
// are not delayed instead: a flight waiting to leave is held at its start,
// and its start is in the keyboard, which may be moving (folding away under
// the result card, or rising back for the next word), so a waiting letter
// rode along with it and only then turned for the word.
func flight(deal int, letter rune, n int) s.Attr {
	anim := ui.Animation{Spring: ui.SpringOptions{Duration: flightTime + time.Duration(n)*flightStagger, Bounce: 0.15}}
	return ui.Animate(&ui.Transition{Animation: anim, Match: letterMatch{deal, letter, n}, Fly: true})
}

// flightTime is how long a letter's first flight takes, and flightStagger
// how much longer each later one of the same letter takes.
const (
	flightTime    = 420 * time.Millisecond
	flightStagger = 70 * time.Millisecond
)

// pipPop swells a pip to nearly twice its size and settles it back with a
// little overshoot.
var pipPop = []ui.Keyframe{
	{Value: 1},
	{At: 110 * time.Millisecond, Value: 1.9, Ease: ui.EaseOut},
	{At: 300 * time.Millisecond, Value: 0.85, Ease: ui.EaseInOut},
	{At: 450 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
}
