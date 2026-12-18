package app

import (
	"testing"
)

func TestTheBoardTakesAShapeThatFitsThePage(t *testing.T) {
	for _, tc := range []struct {
		w, h float32
		want boardShape
	}{
		{1000, 800, boardStacked},
		{880, 660, boardStacked}, // the desktop's smallest window
		{390, 844, boardStacked}, // a phone upright
		{844, 390, boardSideBySide},
		{sideBySideW, shortH - 1, boardSideBySide},
		{sideBySideW - 1, shortH - 1, boardScrolled},
	} {
		if got := boardShapeFor(tc.w, tc.h); got != tc.want {
			t.Errorf("%v by %v: %v, want %v", tc.w, tc.h, got, tc.want)
		}
	}
}

func TestTheGallowsColumnStaysWithinItsBounds(t *testing.T) {
	for _, w := range []float32{sideBySideW, 667, 844, 2000} {
		gallows, room := sideColumns(w)
		if gallows < minGallowsColW || gallows > maxGallowsColW {
			t.Errorf("%v px: a gallows column of %v", w, gallows)
		}
		if total := gallows + room + sideGap + 2*stagePad; total > w+0.01 {
			t.Errorf("%v px: the columns take %v", w, total)
		}
	}
}
