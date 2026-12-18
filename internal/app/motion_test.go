package app

import (
	"bytes"
	"image"
	"reflect"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zerebos/hangman-mygo/internal/game"
	"github.com/zerebos/hangman-mygo/internal/settings"
)

// A shake that stopped off center would move the row for good.
func TestTheShakeStartsAndEndsExactlyWhereTheRowLives(t *testing.T) {
	if shakeOffset(0) != 0 || abs(shakeOffset(1)) > 1e-5 {
		t.Errorf("offsets %v and %v", shakeOffset(0), shakeOffset(1))
	}
	if last := shakeFrames[len(shakeFrames)-1]; last.At != shakeDuration || abs(last.Value) > 1e-5 {
		t.Errorf("last frame %+v", last)
	}
}

func TestTheShakeStaysInsideItsDistanceAndActuallyShakes(t *testing.T) {
	var widest float32
	for i := range 1000 {
		widest = max(widest, abs(shakeOffset(float32(i)/1000)))
	}
	if widest > shakeDistance || widest < shakeDistance/2 {
		t.Errorf("widest %v", widest)
	}
}

// Every effect is one-shot: once it has played, the window asks for no more
// frames and the board looks exactly as it does at rest.
func TestEveryEffectSettles(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	tt.Key(0, wrongKey(a.game))
	tt.Key(0, ui.KeyA+ui.Key(a.game.Word()[0]-'A'))
	if !tt.FrameRequested() {
		t.Fatal("a guess played no animation")
	}
	tt.Advance(3 * time.Second)
	if tt.FrameRequested() {
		t.Error("the board kept asking for frames after its animations")
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// A played sequence starts from the value it shows, so without the jump back
// to the first value every replay after the first of a 0-to-1 effect would
// sit at 1. The gallows drew its parts on only on the first wrong guess of a
// session that way.
func TestReplayPlaysFromTheStartEveryTime(t *testing.T) {
	var x *ui.Animated
	tt := ui.NewTester(func() { x = ui.NewAnimated(1, ui.Animation{}) }, 100, 100)
	frames := ramp(400*time.Millisecond, ui.Linear)
	for run := range 2 {
		replay(x, frames)
		// At once, not a moment later: a value that starts from where it
		// last was draws a new part whole for a frame.
		if got := x.Peek(); got != 0 {
			t.Errorf("run %d starts at %v", run, got)
		}
		tt.Advance(200 * time.Millisecond)
		if got := x.Peek(); got <= 0.3 || got >= 0.7 {
			t.Errorf("half way through run %d the value is %v", run, got)
		}
		tt.Advance(time.Second)
		if got := x.Peek(); got != 1 {
			t.Errorf("run %d ends at %v", run, got)
		}
	}
}

// Each thing a guess moves is moving part way through, and at rest
// afterwards: the letter flying into the word, the miss flying onto its row,
// the key settling into its color, and the gallows drawing its part on.
// Checked part way, because a broken animation looks the same once it has
// finished.
func TestAGuessMovesWhatItTouchesAndSettles(t *testing.T) {
	a := dealt(t, Options{}, "BANANA")
	tt := watched(t, a)
	tt.Advance(time.Second)
	boxOf := func(s string) ui.Rect {
		t.Helper()
		box, ok := tt.Find(s)
		if !ok {
			t.Fatalf("no %q on screen: %q", s, tt.Texts())
		}
		return box
	}
	// Both frames are cropped to the box the element has at rest, because
	// what is on its way may not be in its box yet.
	partWay := func(name string, key ui.Key, box func() ui.Rect) {
		t.Helper()
		tt.Key(0, key)
		tt.Advance(60 * time.Millisecond)
		early := tt.Image()
		tt.Advance(3 * time.Second)
		at := box()
		if d := difference(crop(early, at), crop(tt.Image(), at)); d < 1 {
			t.Errorf("%s: 60 ms in it looked as it does at rest (differs by %.2f)", name, d)
		}
	}
	// A miss's tile on the missed row and its played key share a label; the
	// key is the bigger of the two.
	missOf := func(letter rune, key bool) func() ui.Rect {
		return func() ui.Rect {
			t.Helper()
			for _, info := range tt.AccessAll() {
				if info.Name == playedLabel(letter, keyWrong) && (info.Bounds.W > 30) == key {
					return info.Bounds
				}
			}
			t.Fatalf("no played %c (the key: %v)", letter, key)
			return ui.Rect{}
		}
	}
	partWay("the right letter's flight", ui.KeyN, func() ui.Rect { return boxOf(wordLabel("BANANA")) })
	partWay("the missed tile's flight", ui.KeyQ, missOf('Q', false))
	partWay("the key settling", ui.KeyZ, missOf('Z', true))
	partWay("the gallows", ui.KeyX, func() ui.Rect { return boxOf(gallowsLabel(a.game.WrongGuesses(), a.game.GuessBudget())) })
}

// Winning resolves the letters found before the winning guess left to
// right, fading each in again: B, found first, is part way back in 100 ms
// after the win.
func TestAWonWordResolvesItsLettersAgain(t *testing.T) {
	a := dealt(t, Options{}, "BANANA")
	tt := watched(t, a)
	tt.Key(0, ui.KeyB)
	tt.Key(0, ui.KeyN)
	tt.Advance(2 * time.Second)
	tt.Key(0, ui.KeyA)
	tt.Advance(100 * time.Millisecond)
	early := tt.Image()
	tt.Advance(3 * time.Second)
	b, ok := tt.Find("B")
	if !ok {
		t.Fatalf("no B on screen: %q", tt.Texts())
	}
	if d := difference(crop(early, b), crop(tt.Image(), b)); d < 1 {
		t.Errorf("100 ms after the win, B looked as it does at rest (differs by %.2f)", d)
	}
}

// The first wrong guess of a later word draws its part on as the first word's
// did. The counts behind the effects start over with each word, and keyed by
// the count alone the gallows found its sequence already played and showed
// the part at once, with no sway, for every word after the first.
func TestASecondWordDrawsItsPartsOnToo(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	// Only the gallows' own box is compared, because other things move
	// after a wrong guess too.
	partWay := func() bool {
		tt.Key(0, wrongKey(a.game))
		box, ok := tt.Find(gallowsLabel(a.game.WrongGuesses(), a.game.GuessBudget()))
		if !ok {
			t.Fatal("no gallows on screen")
		}
		tt.Advance(60 * time.Millisecond)
		early := crop(tt.Image(), box)
		tt.Advance(3 * time.Second)
		return !sameImage(early, crop(tt.Image(), box))
	}
	if !partWay() {
		t.Fatal("the first word's wrong guess did not animate")
	}
	tt.Key(ui.Cmd, giveUpKey)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(2 * time.Second)
	if !partWay() {
		t.Error("the second word's first wrong guess appeared at once")
	}
}

func sameImage(a, b *image.RGBA) bool {
	return a.Rect == b.Rect && bytes.Equal(a.Pix, b.Pix)
}

// difference is the mean difference of two images, per channel, from 0 to
// 255, at the best of their alignments within a pixel either way. A box
// found part way through a glide sits at a fraction of a pixel, and cropping
// it rounds to one pixel or the next, which is not what these tests are
// asking about.
func difference(a, b *image.RGBA) float64 {
	if a.Rect != b.Rect {
		return 255
	}
	w, h := a.Rect.Dx(), a.Rect.Dy()
	best := 255.0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			total, n := 0, 0
			for y := max(0, -dy); y < min(h, h-dy); y++ {
				for x := max(0, -dx); x < min(w, w-dx); x++ {
					i, j := a.PixOffset(x, y), b.PixOffset(x+dx, y+dy)
					for c := range 4 {
						d := int(a.Pix[i+c]) - int(b.Pix[j+c])
						total += max(d, -d)
					}
					n += 4
				}
			}
			best = min(best, float64(total)/float64(n))
		}
	}
	return best
}

// crop copies the part of img under r, a box in DIPs at the tester's scale
// of 1.
func crop(img *image.RGBA, r ui.Rect) *image.RGBA {
	box := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
	out := image.NewRGBA(image.Rect(0, 0, box.Dx(), box.Dy()))
	for y := range box.Dy() {
		for x := range box.Dx() {
			out.Set(x, y, img.At(box.Min.X+x, box.Min.Y+y))
		}
	}
	return out
}

// When the winning letter is in several cells, all of its flights land with
// the word rather than late. A flight waiting to leave is held at its start,
// in the keyboard folding away, so staggered flights rode down toward the
// result card first and reached the word only after the win reveal was over.
func TestAWinningLetterInSeveralCellsLandsWithTheWord(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	g, err := game.FromWordsWithSeed(1, "BANANA")
	if err != nil {
		t.Fatal(err)
	}
	a.game = g
	a.freshWord(nil)
	a.publish()
	tt.Frame()
	tt.Key(0, ui.KeyB)
	tt.Key(0, ui.KeyN)
	tt.Advance(2 * time.Second)
	tt.Key(0, ui.KeyA)
	// The row itself glides as the result card replaces the keyboard, so it
	// is found again at each moment and only what is inside it compared.
	row := func() *image.RGBA {
		box, ok := tt.Find(wordLabel("BANANA"))
		if !ok {
			t.Fatal("no word on screen")
		}
		return crop(tt.Image(), box)
	}
	tt.Advance(700 * time.Millisecond)
	early := row()
	tt.Advance(3 * time.Second)
	// Close rather than equal: the row is still gliding its last fraction of
	// a pixel as the result card takes the keyboard's place, which differs
	// by about 2 in every cell alike. A letter still on its way differs by 5
	// or more.
	if d := difference(early, row()); d > 3 {
		t.Errorf("the word was still filling in 700 ms after the winning guess (differs by %.1f)", d)
	}
}

// A letter in several cells, typed while the keyboard is still rising back
// for a new word, lands with the word too: the keyboard is moving then as
// well, and a delayed flight rode along with it.
func TestALetterTypedAsTheKeyboardReturnsLandsWithTheWord(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	g, err := game.FromWordsWithSeed(1, "ZZZ", "BANANA")
	if err != nil {
		t.Fatal(err)
	}
	a.game = g
	a.freshWord(nil)
	a.publish()
	tt.Frame()
	for a.game.Word() != "BANANA" {
		tt.Key(ui.Cmd, giveUpKey)
		tt.Advance(time.Second)
		tt.Key(0, ui.KeyEnter)
	}
	// At once, while the keyboard is on its way back.
	tt.Advance(30 * time.Millisecond)
	tt.Key(0, ui.KeyA)
	row := func() *image.RGBA {
		box, ok := tt.Find(wordLabel("BANANA"))
		if !ok {
			t.Fatal("no word on screen")
		}
		return crop(tt.Image(), box)
	}
	tt.Advance(700 * time.Millisecond)
	early := row()
	tt.Advance(3 * time.Second)
	if d := difference(early, row()); d > 3 {
		t.Errorf("the word was still filling in 700 ms after the guess (differs by %.1f)", d)
	}
}

// The drawer springs open and shut rather than jumping. Checked part way,
// because a drawer that jumped looks the same at rest.
func TestTheDrawerSpringsOpenAndShut(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	for _, open := range []bool{true, false} {
		// By clicking, as a player does: open from the menu, shut with the
		// drawer's own close button.
		if open {
			if err := tt.Click("More"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Lifetime stats"); err != nil {
				t.Fatal(err)
			}
		} else if err := tt.Click("Close stats"); err != nil {
			t.Fatal(err)
		}
		if a.showStats.Peek() != open {
			t.Fatalf("the menu left the stats at %v", a.showStats.Peek())
		}
		tt.Advance(100 * time.Millisecond)
		if at := a.drawerOpen.Peek(); at <= 0.05 || at >= 0.95 {
			t.Errorf("open %v: drawer at %v part way", open, at)
		}
		tt.Advance(2 * time.Second)
		if a.drawerMoving() {
			t.Errorf("open %v: drawer still moving at rest", open)
		}
	}
}

// The stage holds its glide while the drawer moves, so the rows follow the
// drawer frame by frame rather than trailing behind it, and nothing is still
// on its way once the drawer comes to rest.
func TestTheStageComesToRestWithTheDrawer(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	tt.Frame()
	a.showStats.Set(true)
	tt.Frame()
	for i := 0; a.drawerMoving(); i++ {
		if i > 300 {
			t.Fatal("the drawer never came to rest")
		}
		tt.Advance(time.Second / 60)
	}
	// The drawer's own numbers are still counting up, so only the stage
	// beside it is compared.
	stage := func() (in []ui.AccessInfo) {
		for _, n := range tt.AccessAll() {
			if n.Bounds.X+n.Bounds.W <= 1000-drawerW {
				in = append(in, n)
			}
		}
		return in
	}
	rested := stage()
	tt.Advance(time.Second)
	later := stage()
	if len(later) != len(rested) {
		t.Fatalf("the stage had %d elements at rest and %d later", len(rested), len(later))
	}
	// The spring rests a hair before it lands, which the glide then carries,
	// so a fraction of a pixel is allowed.
	for i, n := range rested {
		r, l := n.Bounds, later[i].Bounds
		if abs(r.X-l.X) > 0.5 || abs(r.Y-l.Y) > 0.5 {
			t.Errorf("%q was at %+v when the drawer came to rest, and went on to %+v", n.Name, r, l)
		}
	}
}

// With the desktop asking for less motion, nothing travels: the drawer is
// open at once, and a wrong guess (shake, draw-on, sway, pip, flight) is in
// place the moment it lands. Colors and fades still change in place, as
// mygo keeps them under less motion, so only the key's settle runs on.
func TestLessMotionMeansNothingTravels(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	tt.SetReduceMotion(true)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Lifetime stats"); err != nil {
		t.Fatal(err)
	}
	if at := a.drawerOpen.Peek(); at != 1 {
		t.Errorf("drawer at %v with less motion", at)
	}
	tt.Advance(time.Second)
	tt.Key(0, wrongKey(a.game))
	tt.Frame()
	landed := tt.AccessAll()
	tt.Advance(keySettle + 20*time.Millisecond)
	if tt.FrameRequested() {
		t.Error("a wrong guess still animates with less motion")
	}
	if rest := tt.AccessAll(); !reflect.DeepEqual(landed, rest) {
		t.Error("something moved after a wrong guess landed with less motion")
	}
}

// Switching between light and dark fades the window through the colors in
// between, and arrives exactly on the other theme. With less motion asked
// for it switches at once.
func TestTheThemeFadesBetweenLightAndDark(t *testing.T) {
	// A point of bare background, left of the stage.
	background := func(tt *ui.Tester) int {
		return int(tt.Image().RGBAAt(4, 400).R)
	}
	a, tt, _ := tester(t, settings.Settings{})
	dark := background(tt)
	a.toggleTheme()
	tt.Frame()
	tt.Advance(themeFade / 2)
	mid := background(tt)
	tt.Advance(time.Second)
	light := background(tt)
	if !(dark < mid && mid < light) {
		t.Errorf("background went %d, %d, %d: not a fade from dark to light", dark, mid, light)
	}
	if light != 255 {
		t.Errorf("the light theme's background is %d, not white", light)
	}

	// The keys fade with the background rather than holding their color
	// until it is over: a button eases its own colors, which kept
	// restarting while the theme changed under it.
	a, tt, _ = tester(t, settings.Settings{})
	key, ok := tt.Find("Q")
	if !ok {
		t.Fatal("no Q key")
	}
	face := func() int { return int(tt.Image().RGBAAt(int(key.X+6), int(key.Y+6)).R) }
	before := face()
	a.toggleTheme()
	tt.Frame()
	tt.Advance(themeFade * 3 / 4)
	if got := face(); got < before+60 {
		t.Errorf("three quarters through the fade a key is at %d, from %d: it is not fading", got, before)
	}

	a, tt, _ = tester(t, settings.Settings{})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a.toggleTheme()
	tt.Frame()
	if got := background(tt); got != 255 {
		t.Errorf("with less motion the background is %d at once, not white", got)
	}
}

// A window opens in the theme its settings name, with no fade into it.
func TestTheWindowOpensInItsTheme(t *testing.T) {
	for _, tc := range []struct {
		theme settings.Theme
		want  uint8
	}{{settings.Light, 255}, {settings.Dark, 0x18}} {
		_, tt, _ := tester(t, settings.Settings{Theme: tc.theme})
		if got := tt.Image().RGBAAt(4, 400).R; got != tc.want {
			t.Errorf("theme %v: the background opens at %d, not %d", tc.theme, got, tc.want)
		}
		if tt.FrameRequested() {
			t.Errorf("theme %v: the window fades as it opens", tc.theme)
		}
	}
}

// The colors the theme has no token for fade with it: at either end they
// are their own side, and between they are on their way.
func TestTheColorsOfOurOwnFadeWithTheTheme(t *testing.T) {
	lit, dark, _ := bestBlue.Pair()
	if got := mixPair(bestBlue, 0); got != dark {
		t.Errorf("dark: %v, want %v", got, dark)
	}
	if got := mixPair(bestBlue, 1); got != lit {
		t.Errorf("light: %v, want %v", got, lit)
	}
	if mid := mixPair(bestBlue, 0.5); mid == lit || mid == dark {
		t.Errorf("half way, the blue is %v, one of its ends", mid)
	}
	if got := mixPair(s.Palette.Text, 0.5); got != s.Palette.Text {
		t.Error("a color of the theme's own was mixed")
	}
}

// Motion that starts during the theme fade plays, rather than jumping to
// its end: the drawer opened as the theme switches still springs open.
func TestTheDrawerSpringsDuringAThemeFade(t *testing.T) {
	a, tt, _ := tester(t, settings.Settings{})
	a.toggleTheme()
	a.showStats.Set(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if at := a.drawerOpen.Peek(); at <= 0.05 || at >= 0.95 {
		t.Errorf("the drawer is at %v part way through the fade", at)
	}
}
