package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
	"github.com/zerebos/hangman-mygo/internal/words"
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

// fits reports whether what is named s is on the page, whole: a button's
// box, not only its label.
func fits(t *testing.T, tt *ui.Tester, w, h float32, s string) {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Errorf("%vx%v: no %q", w, h, s)
		return
	}
	if r.X < 0 || r.Y < 0 || r.X+r.W > w+0.5 || r.Y+r.H > h+0.5 {
		t.Errorf("%vx%v: %q at %+v runs off the page", w, h, s, r)
	}
}

// A phone held sideways fits the whole board, the actions under the keys
// included, and the result card once the word is won. On the narrowest of
// them the chips stay in the bar, and the wordmark makes room.
func TestAPhoneOnItsSideFitsTheWholeBoard(t *testing.T) {
	tallest := tallestBundledWords()
	for _, size := range [][2]float32{{844, 390}, {667, 375}, {sideBySideW, 375}} {
		for _, word := range tallest {
			sideways(t, size[0], size[1], word)
		}
	}
}

// tallestBundledWords is the longest word of each bundled pack and the
// longest phrase, which can wrap at its space, each given the longest
// category and the longest clue of any pack, so each takes the most height a
// bundled word can.
func tallestBundledWords() []words.Word {
	var longest []string
	var phrase, category, clue string
	for _, d := range game.Difficulties {
		word := ""
		for _, w := range game.BundledPack(d).Words() {
			if len(w.Word) > len(word) {
				word = w.Word
			}
			if strings.Contains(w.Word, " ") && len(w.Word) > len(phrase) {
				phrase = w.Word
			}
			if len(w.Category) > len(category) {
				category = w.Category
			}
			if len(w.Clue) > len(clue) {
				clue = w.Clue
			}
		}
		longest = append(longest, word)
	}
	if phrase != "" {
		longest = append(longest, phrase)
	}
	out := make([]words.Word, len(longest))
	for i, word := range longest {
		out[i] = words.Word{Word: word, Category: category, Clue: clue}
	}
	return out
}

// sideways checks one word on one sideways page.
func sideways(t *testing.T, w, h float32, word words.Word) {
	t.Helper()
	a, tt := touchTester(t, true)
	pack, err := json.Marshal(words.Pack{Name: "Long", List: []words.Word{word}})
	if err != nil {
		t.Fatal(err)
	}
	a.loadWordList(string(pack), nil)
	a.showClue()
	tt.Resize(w, h)
	tt.Advance(2 * time.Second)
	for _, s := range []string{"A", "Z", "Hint", "Give up", "Score", "Word"} {
		fits(t, tt, w, h, s)
	}
	_, wordmark := tt.Find("Hangman!")
	if wordmark != (w >= chipsBelowW) {
		t.Errorf("%vx%v: wordmark shown %v", w, h, wordmark)
	}
	for _, r := range a.game.Word() {
		if 'A' <= r && r <= 'Z' {
			a.guess(r)
		}
	}
	tt.Frame()
	tt.Advance(3 * time.Second)
	// The list is one word, so the card leads to the match.
	fits(t, tt, w, h, "See the match")
}

// The drawer covers a short page rather than taking room its board needs.
func TestTheDrawerCoversAShortPage(t *testing.T) {
	_, _, before, after := openStats(t, 1000, 500)
	if before != after {
		t.Errorf("the A key moved from %v to %v under the drawer", before, after)
	}
}
