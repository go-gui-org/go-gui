# Spec: semibold text

Issue #1725. Status: **implemented** (unreleased).

## Decision

Text has three weights: regular, semibold and bold. go-glyph v1.32.0 adds
`TypefaceSemibold` and `TypefaceSemiboldItalic`, and go-gui adds
`TextStyle.Semibold()`.

Semibold draws with the first of these that the family has:

1. A semibold face.
2. A variable face set to weight 600.
3. The bold face.
4. The regular face.

The default font on macOS (SF) is variable, so it draws a true semibold. The
default font on Linux (DejaVu Sans) has no semibold face, so semibold looks the
same as bold there. No theme role uses it.

The same change made go-glyph set the `wght` axis for bold, so a family that
ships only as a variable font (SF) now draws bold as bold. SVG text with
`font-weight: 600` now draws semibold on native builds too.

PDF output draws semibold as bold, because the built-in PDF fonts have no
semibold.

## Rejected Approaches

- **A numeric `Weight` field on `TextStyle`.** It touches every cache key, hash
  and style merge in two repositories, for one extra weight.
- **The `wght` axis only.** It has no effect on static fonts, and each style
  that asks for it costs one allocation.
