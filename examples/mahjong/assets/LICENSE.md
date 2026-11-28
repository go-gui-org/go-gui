# Tile art license

## Upstream tiles

All tile faces except the flowers and seasons come from
[FluffyStuff/riichi-mahjong-tiles](https://github.com/FluffyStuff/riichi-mahjong-tiles),
the `Regular` set, at commit `26e127ba2117f45cdce5ea0225748cc0cfad3169`. The
upstream `LICENSE.md` says:

> This work is in the public domain. For more information, visit
> https://creativecommons.org/publicdomain/zero/1.0/.

The art is released under
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). The generator
copies the drawing unchanged. It removes only editor data (Inkscape and Sodipodi
metadata, unused definitions) and gives each id a tile prefix.

## Flower and season tiles

The upstream set is for Riichi Mahjong, which has no flowers or seasons. The
eight faces in `src/` (`flower-*.svg`, `season-*.svg`) were made for this
example. They are also released under
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

## Files

| File        | Source                                        |
| ----------- | --------------------------------------------- |
| `tiles.svg` | Generated from the two sources above          |
| `src/*.svg` | Flower and season faces made for this example |
