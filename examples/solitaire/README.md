# Solitaire

> **Framework:** games **Description:** Klondike solitaire with drag-and-drop,
> scoring, and auto-complete. Includes an arcade landing page.

![Preview](screenshot.png)

<!-- explorer: tags=games category=games run=go -->

---

## Run

```sh
go run ./examples/solitaire/
```

## What it demonstrates

Klondike solitaire with drag-and-drop, scoring, and auto-complete. Includes an
arcade landing page.

After each change, a solver in `solver.go` searches the position in the
background. If it proves that the game can no longer be won, a "YOU LOSE"
overlay shows, even if moves remain. The solver reads the face-down cards. Some
positions are too large to search completely. Then no overlay shows, and a later
position can still give a result. Press N for a new game or Esc for the menu.

See `main.go` for the view, `game.go` for the rules and `solver.go` for the
search.
