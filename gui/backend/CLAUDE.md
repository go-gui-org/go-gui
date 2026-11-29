# Debugging native backends

Desktop is cgo-free (purego on macOS/Linux, syscalls on Windows). CGo remains
only on mobile (iOS/Android) and under opt-in `-tags hunspell` /
`-tags otoaudio`. The boundary rules below apply to the purego boundary the same
way they applied to CGo.

## Boundary blindness (CGo / purego)

Reading source cannot show whether a value survives the C↔Go boundary. A value
set in ObjC and read in Go looks correct on both sides and can still be lost in
the crossing. When a bug sits on this boundary:

- Add debug logging on **both** sides simultaneously in the first pass. stderr
  in C (`fprintf(stderr, ...); fflush(stderr)`), stderr in Go
  (`fmt.Fprintf(os.Stderr, ...)` or `log.Printf`).
- The purego boundary is blind in the same way. A send with the wrong argument
  or result types still runs and gives wrong values. On darwin/arm64,
  `objc.Send` puts each stack argument (an integer argument after the eighth) in
  an 8-byte slot, but Apple's ABI packs stack arguments by size, so a BOOL or a
  `uint16` there reaches AppKit at the wrong offset. Float and NSPoint/NSRect
  results need `darwinffi.FCaller` or `objc.Send`: `purego.SyscallN` returns
  only integer registers.
- On the per-frame paths use `msg`/`darwinffi.FCaller` (0 allocations);
  `objc.ID.Send` and `purego.RegisterFunc` allocate on every call. The renderer
  batches quads and caches encoder state, because a purego send costs ~2.4× a
  send inside C.
- If the log on one side never appears, the value was lost or the code path was
  never reached.

## Platform knowledge asymmetry

Cocoa APIs interact with AppKit internals (event masks, tracking areas,
responder chain, run-loop modes) in ways the API docs do not show. Standard
desktop behaviors that "just work" in a normal Cocoa app require correct
participation in these systems. When platform-native behavior is broken
(cursors, menus, title bar, window management):

- Ask for a **minimal native test program** (10-30 lines of ObjC) before
  modifying any go-gui code. Compare against a known-working variant (e.g.
  `[NSApp run]` vs custom event loop, plain NSView vs CAMetalLayer,
  `NSEventMaskAny` vs explicit mask). The test programs in
  `gui/backend/metal/test_*.m` (untracked, build with
  `clang -fobjc-arc -framework AppKit -framework Metal -framework QuartzCore`)
  are the pattern to copy.
- Ask "what would a Cocoa developer check first?" — the answer is usually event
  masks, tracking areas, or run-loop configuration, not application-level cursor
  or menu logic.

## IME activation contract

`NativePlatform.IMEStart` / `IMEStop` mean "an **editable text** widget has
focus", not "something has focus". The gui layer decides this per frame from the
arranged tree (`gui/ime_context.go`); a backend must not widen it.

The reason is not cosmetic. An active input context routes keystrokes through
the platform's text-input machinery, which on macOS turns Option+printable into
a dead key and swallows the app's shortcut (issue #393); on Windows it attaches
the IMM context, and on web it moves DOM focus into a hidden `<input>`. A
preedit that appears with no edit context is a dead key nobody asked for and
must be discarded, or it composes into the next keystroke. See
`docs/specs/ime-text-context.md`.
