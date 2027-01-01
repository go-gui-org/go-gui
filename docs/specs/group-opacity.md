# Group opacity

Issue #1724. Status: **done**

## What

`Opacity` on a container fades the container and everything in it. One layout
pass, `layoutCascadeOpacity`, multiplies each shape's `Opacity` by that of the
shapes it is in. It runs after the `AmendLayout` hooks and the transitions, so
an opacity that those set is carried down too. A float reads it from the
container it was lifted from. The pass allocates nothing.

An unpainted shape (`shapeNone`) passes on what it inherits and ignores its own
value. Layer roots and hand-built wrappers leave `Opacity` at 0, which must not
hide what they hold.

## Render paths

Every backend and PDF export read the alpha of the render commands, so the fade
needs no backend work, with two exceptions:

- **Custom shaders** compute their own color. The amount faded travels in slot
  10 of the built-in block, and the GLSL and MSL wrappers scale the body's
  output.
- **Rich text** is shaped before drawing. A faded shape draws a copy of the runs
  with their alpha scaled.

Color emoji keep their own alpha where the backend draws them untinted.

## Rejected Approaches

- **An offscreen layer** per faded container. It is the only way to stop
  overlapping children from showing through each other, but it costs a full
  window pass for each faded container, supports one level, and needs new work
  in both web backends and in PDF export.
- **A second, opt-in field** for group opacity. Two similar fields invite the
  wrong choice.
- **Opacity per shape**, as before. Every caller that fades a subtree has to
  walk it, and most did not.
