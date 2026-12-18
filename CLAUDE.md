# CLAUDE.md

A Go port of `../hangman-gpui` to mygo's native UI (`github.com/egoist/mygo/ui`), on mygo 1.0.
Read `README.md` first. The module's own copy of mygo (`go list -m -f '{{.Dir}}'
github.com/egoist/mygo`) has the `docs/ui/` that is the reference for every widget used here.
Verify a mygo API by compiling it or by grepping `ui/` for `func (el Element)` and
`func (c *Context)`.

## Commands

```sh
go vet ./... && go test ./...
gofmt -l .                      # must print nothing
HANGMAN_SHOTS=<absolute dir> go test ./internal/app -run TestShots   # PNGs of the view
go tool mygo vet ./internal/app # the view's signal graph
```

## Rules for the code

- The game also builds for browsers (`GOOS=js GOARCH=wasm`, or `go tool mygo build -platform
  web`). What differs lives in `main`, in `platform_desktop.go` (`!js`) and `platform_web.go`
  (`js`): where the settings go, the file picker, who draws the window controls, whether
  the device is touch-first, and how screen readers hear the game. The app only sees `Options`,
  where a nil `PickFile` means the window cannot open files, so nothing offers to, `Announce`
  reaches a browser's screen readers through a live region, since they cannot see the canvas,
  and `TouchFirst` hides what only a keyboard
  can use (`keysTaught`) until a key is pressed. Check both with `go vet ./... && GOOS=js GOARCH=wasm go vet .`.
- Browsers never give a page Ctrl+N, Ctrl+T or Ctrl+W, so no shortcut may use them.
- A tab can be any size, below the desktop window's minimum, so anything sized from the
  window needs a narrow fallback (`keyLayout`, `wordScale`, `chipsBelowW`, `drawerCoversW`, `boardShapeFor`).
- Only `internal/app` and the `main` package import mygo. `words`, `game`, `stats`, `settings`,
  `gallows` and `sounds` stay plain Go so their tests need no window and no audio device.
- Absent values are zero values: `game.NoDifficulty`, `game.InPlay`, `game.MatchRunning`, an empty
  category or clue, a pack `GuessBudget` of 0. Keep blank meaning absent at every boundary.
- The helpers in `internal/app/rules.go` take no UI types and are tested directly. Anything pulled
  out of the view should keep that shape. `switchDifficulty` and `loadWords` exist because the
  abandon charge depends on the order of statements: read the charge before the reset, and hand it
  back only on success.
- Every action that changes the game or the score ends with `App.persist`, on every guess rather
  than at exit, so killing the process is not a free reroll.
- The view runs once, as the window opens. The game and the session stay plain Go on `App`, and
  every action ends with `App.publish`, which copies what the view shows into the store `App.view`
  (`snapshot`, in `shown.go`) and reads out what the action said. Bindings `Select` the parts they
  read, so an action wakes only what it changed. State of the view's own (the drawer, the Reset
  question, the points on their way, the theme's lightness) is signals on `App`.

## mygo notes

- Structure that changes is `ui.Show`, `ui.For`, `ui.Dynamic` or `ui.DynamicOn`. A plain `if` or
  `for` in a component runs once. A component's body may read a signal only through `Peek`;
  `watched` in `shown_test.go` fails a test on reads that never update (`tt.Untracked`), writes
  made while the view is built (`tt.OwnedWrites`), and effects that follow nothing.
- An element made for its event plays its own sequence: an animated value made with it starts on
  its first frame. An element that stays replays from a watch (`onRise`, `onBecoming`). `Play`
  starts from the value shown, so a 0-to-1 effect goes through `replay`, which jumps to the first
  value first. Only sequences that start and end on the same value (the shake, the pops) use
  `Play` alone.
- Poses and opacities that animate go through `ui.LivePose` and `ui.LiveOpacity`, which apply them
  at paint without a binding.
- Layout motion is `ui.Animate(&ui.Transition{...})` on the element. Stage rows use `App.glide`,
  which drops the glide while the stats drawer moves, because the stage follows the drawer frame by
  frame. The glide animates height, not width: content is laid out at each width on the way, and a
  word easing to a wider slot wrapped.
- Every `s.Enter` and `s.Exit` spells out its `s.Opacity(0)`; 1.0 has no default fade.
- Timers are `ctx.After`, which returns its cancel. The points' flight and the Best chip's wait
  are signals moved on by timers, and `publish` calls `followPoints` and `followBest` so a new
  match or Reset drops what they no longer have.
- The light/dark fade (`themefade.go`) sets a blended theme from an `OnFrame` loop. A theme set
  there takes effect with no easing of its own, so nothing needs `DisableAnimations`, and motion
  during a fade still plays. The colors the theme has no token for (the rope's yellow, the best's
  blue, the drawer) are `s.LightDark` pairs mixed by `App.themed`, so they fade too.
- `Draw` follows no signal. It reads with `Peek`, and a watch calls `Repaint` (the gallows).
  Motion in a drawing is worked out from `Painter.Now` and asks for frames with `RepaintNext`
  (the gallows, the confetti).
- Exits leave as copies that take no room. `AfterExits` is what keeps the keyboard and the result
  card from lying across each other.
- Letters fly with `Transition{Match, Fly}`. A Match pairs one element going with one coming, so a
  key carries hidden stand-ins for each extra cell its letter fills. The match includes the deal,
  so a letter never flies into the next word's keyboard.
- A flight that carries something worth reading flies a copy and leaves the original in place,
  as the result card's points pill does (`pointsPill`), so the motion never takes away what
  the player still wants to read.
- Avoid `Blur` on anything that animates often: it draws into a bitmap every frame.
- Check motion part way, not only at rest: change something, `tt.Advance` a little, and read the
  value or crop the frame. A broken animation looks the same once it has finished. `tt.Image()`
  rasterizes on the CPU only when called; `Find` and `AccessAll` give bounds as shown, mid-motion.
- mygo holds window shortcuts back while a dialog is open, so typing at the Reset question guesses
  nothing. A focused button keeps Enter and Space.
- `mygo.Dialog.Open` blocks, so it runs on a goroutine and returns through `Window.Update`.
- Actions call `App.ctx` (the window's context, set by `View`) for toasts and announcements.
- On Windows and Linux the header draws the window controls (`HideWindowButtons`); maximize is
  marked `MaximizeButton()` for Windows 11's snap layouts, and the view calls `Maximize` itself.
  Whether the window is maximized is asked again whenever its size changes.

## Sound

- Every cue is synthesized in `internal/sounds` as mono samples at 48 kHz; there are no sound
  files. The app hands them to an `app.Speaker` (`main.go` wraps mygo's `audio.NewSound`), and
  tests pass a recorder and compare the exact samples, which works because synthesis is
  deterministic.
- Right letters climb a pentatonic scale one new note per distinct letter (`RightStep`), always
  landing on C6 on the last; misses fall one semitone each (`WrongStep`), landing on A2 on the
  budget's last guess. One guess is one note, however many cells it fills. A hint plays the miss
  it costs, then the letter it gives.
- `go run ./.scratch/tools/audition` plays every cue and a scripted word, and writes WAVs to
  `.scratch/tmp/audition`. It is a local tool: nothing committed may depend on it.
- Every cue must start without a click and have died away before it ends; the tests check the
  first sample and the last 50 ms, not just the last sample, which the closing fade forces quiet.
