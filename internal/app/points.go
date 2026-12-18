package app

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pointsFlight is the points of the word just won. They stay in the result
// card, and a copy of them flies from there into the Score chip. The chip
// shows the score without them until the copy lands, so it rolls up as they
// arrive rather than as the word is won.
type pointsFlight struct {
	// points is what the word earned, or 0 when nothing is on its way.
	points uint32
	// total is the match's score with the points in it.
	total uint32
	// deal is the word they were won on.
	deal int
	// phase is where the copy is.
	phase pointsPhase
}

// pointsPhase is where the points of a won word are.
type pointsPhase int

const (
	// pointsNone means there are no points on their way.
	pointsNone pointsPhase = iota
	// pointsInCard means the copy sits in the result card, over the points
	// it is a copy of.
	pointsInCard
	// pointsFlying means the copy is on its way to the chip.
	pointsFlying
	// pointsLanded means the copy has reached the chip, and only the card
	// shows the points.
	pointsLanded
)

const (
	// pointsHold is how long the points sit in the card before they leave,
	// long enough to read them.
	pointsHold = 700 * time.Millisecond
	// pointsTravel is how long they take to reach the chip.
	pointsTravel = 600 * time.Millisecond
)

// label is the points as the card and the flight show them.
func (f pointsFlight) label() string { return "+" + strconv.FormatUint(uint64(f.points), 10) }

// shownScore is the match's score as the Score chip shows it: without the
// points whose copy is still on its way.
func shownScore(f pointsFlight, score uint32) uint32 {
	if f.phase == pointsInCard || f.phase == pointsFlying {
		score -= f.points
	}
	return score
}

// sendPoints puts the points of a word just won in the result card, and sets
// them off for the Score chip once they have been read. With less motion
// nothing flies, so the chip has them at once, and does not pop.
func (a *App) sendPoints(earned uint32) {
	a.stopPoints()
	f := pointsFlight{points: earned, total: a.session.MatchPoints(), deal: a.deal, phase: pointsInCard}
	if a.ctx == nil || a.ctx.Preferences().ReduceMotion {
		f.phase = pointsLanded
		a.points.Set(f)
		return
	}
	a.points.Set(f)
	a.pointsTimer = a.ctx.After(pointsHold, a.flyPoints)
}

// flyPoints sends the copy on its way from the card to the chip.
func (a *App) flyPoints() {
	f := a.points.Peek()
	if f.phase != pointsInCard {
		return
	}
	a.stopPoints()
	f.phase = pointsFlying
	a.points.Set(f)
	a.pointsTimer = a.ctx.After(pointsTravel, a.landPoints)
}

// landPoints puts the points in the chip, which pops as they land.
func (a *App) landPoints() {
	f := a.points.Peek()
	if f.phase != pointsFlying {
		return
	}
	a.pointsTimer = nil
	f.phase = pointsLanded
	a.points.Set(f)
	a.landings.Set(a.landings.Peek() + 1)
}

// stopPoints stops the timer that moves the points on, if one is running.
func (a *App) stopPoints() {
	if a.pointsTimer != nil {
		a.pointsTimer()
		a.pointsTimer = nil
	}
}

// followPoints keeps the points on their way in step with what an action
// did. publish calls it.
func (a *App) followPoints() {
	f := a.points.Peek()
	switch {
	case f.points == 0:
	case a.session.MatchPoints() != f.total:
		// A new match, or Reset stats, starts the score over, so the points
		// have no score left to land in.
		a.stopPoints()
		a.points.Set(pointsFlight{})
	case f.phase == pointsInCard && (f.deal != a.deal || a.summaryShown):
		// The card leaving, for the next word or the match's summary, sends
		// the copy on its way at once instead of taking it along.
		a.flyPoints()
	}
}

// pointsMatch is the identity the copy shares between the card and the
// chip, so the copy appearing at the chip flies from the one in the card.
type pointsMatch struct{ deal int }

// pointsInFlight is the transition of either end of the copy's flight from
// the card to the chip. The end at the chip fades into it as it lands.
func pointsInFlight(deal int) s.Attr {
	anim := ui.Animation{Spring: ui.SpringOptions{Duration: pointsTravel, Bounce: 0.1}}
	return s.Of(ui.Animate(&ui.Transition{Animation: anim, Match: pointsMatch{deal}, Fly: true, ScaleContent: true}),
		s.Exit(s.Opacity(0), s.Scale(0.6)))
}

// pointsPill is the points the word earned, beside the result's headline.
// While the copy sits over it, the pill's own number is clear, so the copy
// leaving shows it rather than doubling it.
func (a *App) pointsPill(tone func() s.Color) {
	inCard := ui.NewMemo(func() bool { return a.points.Get().phase == pointsInCard })
	label := ui.NewMemo(func() string { return a.points.Get().label() })
	ui.Box().Children(func() {
		ui.Text(label).Style(s.FontSize(20), bold, s.Padding(0, 10), s.Radius(999), s.SingleLine(true),
			s.Background(func() s.Color { return tone().Alpha(0.15) }),
			s.TextColor(func() s.Color {
				if inCard.Get() {
					return tone().Alpha(0)
				}
				return tone()
			}))
		ui.Show(inCard, func() {
			ui.Text(label).Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.FontSize(20), bold,
				s.TextColor(tone), s.Padding(0, 10), s.SingleLine(true), pointsInFlight(a.points.Peek().deal)).
				AccessHidden(true)
		})
	})
}

// scoreChip is the match's score. A copy of the points of a word just won
// flies into it from the result card (see pointsFlight), and it pops as
// they land.
func (a *App) scoreChip() {
	score := a.view.Select(func(v *shown) uint32 { return v.MatchPoints })
	flying := ui.NewMemo(func() bool { return a.points.Get().phase == pointsFlying })
	popping(a.landings.Get, func() {
		chip("Score", func() string { return strconv.FormatUint(uint64(shownScore(a.points.Get(), score.Get())), 10) },
			s.Palette.Text)
		// The copy's end of the flight, over the chip's number, while it is
		// on its way. It takes no room, so the chips around it stay put.
		ui.Show(flying, func() {
			ui.Text(a.points.Peek().label()).Style(s.Position(s.Absolute), s.Top(4), s.Right(10), s.FontSize(14), bold,
				s.TextColor(s.Palette.Success), s.SingleLine(true), pointsInFlight(a.points.Peek().deal)).
				AccessHidden(true)
		})
	})
}

// popping is a chip that swells once each time count goes up.
func popping(count func() int, children func()) {
	pop := ui.NewAnimated(1, ui.Animation{})
	onRise(count, func(int) { pop.Play(chipPop) })
	ui.Box().Style(ui.LivePose(ui.AnimatedPose{Scale: pop})).Children(children)
}

// chipPop swells a chip as something lands in it: the Score chip as the
// points arrive, and the Best chip as it takes a new record.
var chipPop = []ui.Keyframe{
	{Value: 1},
	{At: 90 * time.Millisecond, Value: 1.12, Ease: ui.EaseOut},
	{At: 320 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
}
