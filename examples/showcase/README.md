# Showcase

> **Framework:** system, layout, theme **Description:** Full widget gallery with
> a dev-mode inspector. Catalog of every control and visual style.

![Preview](screenshot.png)

<!-- explorer: tags=system,layout,theme category=system run=go -->

---

## Run

```sh
go run ./examples/showcase/
```

## What it demonstrates

Full widget gallery with a dev-mode inspector. Catalog of every control and
visual style.

See `main.go` for the implementation.

## Open one component

`-component NAME` opens the demo for one component. With `-screenshot FILE` it
renders one frame to a PNG and exits, so a coding agent can check its work
without driving the window. `-h` lists every valid name by group. An unknown
name exits with status 2 and prints the same list.

```sh
go run ./examples/showcase -component button -screenshot /tmp/button.png
```

## Narrow windows and phones

Below 780 px wide the catalog leaves the side of the page. The page takes the
full width under a top bar, and the ☰ button opens the catalog as a drawer over
it. Picking an entry, tapping the dimmed page, ☰ or Esc closes the drawer. On a
wider window the ☰ in the catalog header slides the catalog shut. `nav.go`
holds the layout switch.

The catalog's selected fill glides to the next pick. `catalog_glide.go` draws it
behind the list and places it from the arranged row. A clicked row keeps its
hover fill until the selected fill arrives.

To try the web build at phone width:

```sh
cd examples/showcase
make serve   # then open http://localhost:8080 in a phone-sized viewport
```
