package app

// The stage's measurements.
const (
	// maxKey and minKey bound one square letter key, which sizes itself to
	// the room the stage has (see keyLayout).
	maxKey = 46
	minKey = 32
	keyGap = 6
	// sideMaxKey is the largest key on a side-by-side board. Its page runs
	// out of height before width, so the keys stay small enough for the
	// actions to fit under the longest word.
	sideMaxKey = 33
	// cellW and cellH are one character of the word, which is the largest
	// text in the window because it is the puzzle.
	cellW   = 44
	cellH   = 52
	wordGap = 10
	ruleH   = 3
	// ruleGap is between a letter and its rule. It shrinks with the word, as
	// the rest of the cell does.
	ruleGap = 6
	// minWordScale is the smallest the word shrinks to fit on one line,
	// before it wraps instead.
	minWordScale = 0.6
	// sideMinWordScale is the same on a side-by-side board, smaller because
	// a short page has no height for a word on several lines. Even the
	// longest bundled word then takes two lines shorter than one line of a
	// short word at full size.
	sideMinWordScale = 0.4
	pipSize          = 10
	// stageW is the widest the stage grows, so the scene stays one
	// composition on a wide window instead of spreading to its edges.
	stageW  = 720
	drawerW = 320
	// drawerCoversW is the narrowest window the stats drawer shares with the
	// stage. A narrower one, which only a browser tab can be, would leave
	// the stage a sliver beside it, so the drawer covers the stage instead.
	drawerCoversW = 760
	// shortH is the shortest window the board stacks in one column, which
	// needs about 530 px under the header. A shorter one, which only a
	// browser tab can be, lays it out side by side or scrolls it (see
	// boardShapeFor).
	shortH = 600
	// sideBySideW is the narrowest short window the board lays out side by
	// side in, which leaves the keyboard room for nine keys a row, so three
	// rows of keys and the actions fit under the word. The gallows column takes gallowsShare of the room, between
	// minGallowsColW and maxGallowsColW, with sideGap between the columns,
	// and the two together are at most sideStageW wide.
	sideBySideW    = 620
	gallowsShare   = 0.36
	minGallowsColW = 200
	maxGallowsColW = 270
	sideGap        = 24
	sideStageW     = 960
	// stagePad is the room left and right of the stage.
	stagePad = 24
	// labelColW is the label column of the per-difficulty breakdown.
	labelColW = 60
)
