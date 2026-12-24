# Linux accessibility test harness

This harness runs the AT-SPI bridge (`gui/backend/atspi`) against the real
accessibility stack in a container, so no Linux machine is needed. The image
holds `at-spi2-core`, a libatspi client, the Orca screen reader, Xvfb and
openbox. It needs Docker (on macOS, Colima).

## Run it

1. Build an application for the container's CPU:

   ```sh
   env GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o .atspi/get_started ./examples/get_started
   ```

2. Read its tree with the libatspi client, and press a button:

   ```sh
   scripts/atspi/run.sh bash scripts/atspi/smoke.sh .atspi/get_started --press "Click Me"
   ```

3. Listen to Orca while Tab moves the focus:

   ```sh
   scripts/atspi/run.sh bash scripts/atspi/orca.sh .atspi/get_started 3
   ```

`smoke.sh` ends with an error if a node appears twice, a child does not name its
parent, or nothing has the name given to `--press`.

## Read the Orca output

- Orca's lines that start with `SPEECH OUTPUT` are the text it would speak.
  There is no sound card, so nothing is heard.
- The first Tab in a window can be silent. Orca looks for the focused widget
  when it sees the key, and does not announce a widget that it finds that way.
  To check what Orca says for a widget, move the focus more than once, for
  example in the showcase.
- A check of audible speech on a GNOME or KDE desktop is still a manual one.

## Tests

`go test ./gui/backend/atspi/` runs on Linux only. It needs `dbus-daemon`. The
test against the real registry also needs `at-spi2-core` and `Xvfb`, and skips
without them. CI sets `GOGUI_REQUIRE_ATSPI=1`, which makes that skip a failure.
