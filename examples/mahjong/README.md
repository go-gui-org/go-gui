# Mahjong Solitaire

> **Framework:** games **Description:** Mahjong Solitaire with SVG tile art,
> three layouts, undo, hints and a shuffle assist. Every deal can be cleared.

![Preview](screenshot.png)

<!-- explorer: tags=games,svg,input,animation category=games run=go -->

---

## Run

```sh
go run ./examples/mahjong/
```

Options:

| Flag               | Effect                                                                                                              |
| ------------------ | ------------------------------------------------------------------------------------------------------------------- |
| `-layout N`        | Start on layout N: 0 Turtle, 1 Fortress, 2 Pyramid                                                                  |
| `-seed N`          | Deal from seed N. 0 (the default) picks a random deal. The same nonzero seed on the same layout gives the same deal |
| `-atlas`           | Show every symbol in the tile atlas, with its id                                                                    |
| `-screenshot PATH` | Write a PNG of the first frame to PATH and exit                                                                     |

## How to play

The board holds 144 tiles in layers. Remove all of them, two at a time. A new
game builds the board tile by tile, from the bottom layer up. The board takes
clicks and hints when every tile has landed.

1. Click a free tile to select it.
2. Click a free tile that matches it. Both tiles go. If it does not match, both
   tiles are deselected.

A tile is free when no tile lies on top of it and its left side or its right
side is open. A blocked tile does not become selected. It flashes red and the
status line tells why.

Tiles match when they are the same. There are two exceptions: any flower matches
any other flower, and any season matches any other season.

You win when the board is empty. Fireworks go up and a "You Win!" banner shows
your moves and time, with a Play again button. When no free pair matches, the
game is stuck. Then you can undo, start again, or shuffle the remaining tiles.

The white dragon is a blank face. This is the style of the source art.

### Controls

| Action        | Mouse                     | Key             |
| ------------- | ------------------------- | --------------- |
| Select        | Click a free tile         |                 |
| Deselect      | Click the selected tile   | Esc             |
| Hint          | Hint                      | H (again: next) |
| Undo          | Undo                      | U, ⌘Z or Ctrl+Z |
| New game      | New                       | N               |
| Restart deal  | Restart                   | R               |
| Shuffle       | Shuffle (only when stuck) | S               |
| Choose layout | Turtle, Fortress, Pyramid | 1, 2, 3         |
| Shade blocked | Shade blocked tiles       | F               |

The sidebar shows the layout, tiles left, moves, time, and the number of free
matching pairs.

### Shuffle assist

Shuffle works only when no moves remain. It deals the faces of the remaining
tiles again over the same positions. It tries up to 200 random clearing orders,
the same search as a new deal, and uses the first that works. That search can
miss: some positions have no clearing order at all (for example two tiles
stacked on each other), and on others all 200 tries can fail. Then the faces are
dealt at random, which may not clear, and Undo or New is the way out. It counts
in "Shuffles used", and Undo puts the tiles back. The board never changes
without a player action.

## Code

| Path                 | Contents                                       |
| -------------------- | ---------------------------------------------- |
| `engine/`            | Rules. Does not import go-gui                  |
| `engine/tile.go`     | Faces, matching rules, the 144-tile deck       |
| `engine/layout.go`   | Positions, row runs, layout validation         |
| `engine/layouts.go`  | Turtle, Fortress and Pyramid as data           |
| `engine/board.go`    | Covered, left and right neighbours; free tiles |
| `engine/deal.go`     | The solvable deal                              |
| `engine/game.go`     | Select, remove, undo, hint, status, shuffle    |
| `atlas.go`           | Embeds the atlas; one SVG document per face    |
| `main.go`            | App state, actions, keyboard                   |
| `celebrate.go`       | Win fireworks and banner                       |
| `view.go`            | Board and sidebar                              |
| `internal/genatlas/` | Builds `assets/tiles.svg`                      |

Clicks and keys call engine methods. The view reads the engine state. No rule is
in a callback.

### Board coordinates

A position is `{X, Y, Z}`. X and Y are in half-tile units, so one tile covers
`[X, X+2) × [Y, Y+2)`. Z is the layer. With half units, a tile can sit between
two rows (the ends of the turtle) or across four tiles (its top tile).

The engine computes these from the positions:

- **Covered**: a tile on a higher layer overlaps it.
- **Blocked left / right**: a tile on the same layer is one tile to that side
  and shares a row.

### Add a layout

Add an entry to `layoutDefs` in `engine/layouts.go`. A layout is a list of row
runs `Run{Z, Y, X, N}`: N tiles on layer Z, starting at (X, Y). The tests check
each layout: 144 positions, no overlap on a layer, and full support under every
raised tile. They also clear 100 deals of each layout.

### Solvable deals

The deal plays the empty board forward. It picks two random free positions and
removes them, until no position is left. Whether a position is free does not
depend on its face. So each pair of positions gets two matching faces, and that
order clears the board. If the random order leaves tiles stuck, the deal tries
again.

## Tile atlas

`assets/tiles.svg` is the only source of the art. It holds one `<symbol>` per
design, 300 × 400 units, with these ids:

| Group      | Ids                                                                     |
| ---------- | ----------------------------------------------------------------------- |
| Characters | `man-1` … `man-9`                                                       |
| Circles    | `pin-1` … `pin-9`                                                       |
| Bamboo     | `sou-1` … `sou-9`                                                       |
| Winds      | `wind-east`, `wind-south`, `wind-west`, `wind-north`                    |
| Dragons    | `dragon-red`, `dragon-green`, `dragon-white`                            |
| Flowers    | `flower-plum`, `flower-orchid`, `flower-chrysanthemum`, `flower-bamboo` |
| Seasons    | `season-spring`, `season-summer`, `season-autumn`, `season-winter`      |
| Red fives  | `man-5-red`, `pin-5-red`, `sou-5-red` (not dealt)                       |
| Tile parts | `tile-front`, `tile-back`, `tile-blank` (not used by the game)          |

Each design is in the atlas once. At start-up `atlas.go` copies each face's
symbol into a small document that draws it with `<use>`. Go-Gui renders SVG
directly, so there is no raster step.

The game draws the tile body (face and side) with containers. The upstream
`tile-front` and `tile-back` use `<mask>` and blur filters. Go-Gui's SVG
renderer does not draw `<mask>`, so these two do not render correctly.

### Regenerate the atlas

```sh
git clone https://github.com/FluffyStuff/riichi-mahjong-tiles \
    ~/.x-repo/github.com/FluffyStuff/riichi-mahjong-tiles
go run ./examples/mahjong/internal/genatlas \
    -upstream ~/.x-repo/github.com/FluffyStuff/riichi-mahjong-tiles
go run ./examples/mahjong/ -atlas
```

The last command shows every symbol, so you can check the result. The generator
is not run by `go generate`: CI has no copy of the upstream art. Commit the
regenerated file.

## License

The upstream tile art is public domain (CC0 1.0). The flower and season faces
were made for this example and are also CC0 1.0. See
[`assets/LICENSE.md`](assets/LICENSE.md).
