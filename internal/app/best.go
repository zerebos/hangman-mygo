package app

import "strconv"

// bestMoment is a streak that has just beaten the best, waiting for its
// moment. The Best chip shows the old record until then.
type bestMoment struct {
	// from is the record that was beaten, and to the new one, or 0 when
	// there is no moment waiting.
	from, to uint32
}

// holdBest has the Best chip hold the beaten record until the new one's
// moment (newBestDelay), then take it and pop. With less motion the chip
// has the record at once, and does not pop.
func (a *App) holdBest(from, to uint32) {
	a.stopBest()
	if a.ctx == nil || a.ctx.Preferences().ReduceMotion {
		return
	}
	a.best.Set(bestMoment{from, to})
	a.bestTimer = a.ctx.After(newBestDelay, func() {
		a.bestTimer = nil
		a.best.Set(bestMoment{})
		a.bestPops.Set(a.bestPops.Peek() + 1)
	})
}

// stopBest stops the timer of the moment waiting, if there is one.
func (a *App) stopBest() {
	if a.bestTimer != nil {
		a.bestTimer()
		a.bestTimer = nil
	}
}

// followBest drops the moment waiting when Reset stats has thrown its
// record away, rather than popping a record that is gone. publish calls it.
func (a *App) followBest() {
	if m := a.best.Peek(); m.to != 0 && a.session.Stats().BestStreak != m.to {
		a.stopBest()
		a.best.Set(bestMoment{})
	}
}

// shownBest is the best streak as the Best chip shows it.
func shownBest(m bestMoment, best uint32) uint32 {
	if m.to != 0 {
		return m.from
	}
	return best
}

// bestChip is the best streak, which pops as it takes a new record.
func (a *App) bestChip() {
	best := a.view.Select(func(v *shown) uint32 { return v.Stats.BestStreak })
	popping(a.bestPops.Get, func() {
		chip("Best", func() string { return strconv.FormatUint(uint64(shownBest(a.best.Get(), best.Get())), 10) }, a.themed(bestBlue))
	})
}
