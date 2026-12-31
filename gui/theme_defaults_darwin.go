package gui

// "System Font" is the family name of SF (SFNS.ttf), the face that native
// macOS apps use for text. It must be named: go-glyph resolves an empty
// family to Helvetica, which sets tighter than SF. This file also builds for
// iOS. A system without the family gets the go-glyph sans-serif fallback
// (Helvetica).
const defaultFontFamily = "System Font"
const defaultMonoFontFamily = "Menlo"
