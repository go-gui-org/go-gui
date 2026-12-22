# fcitx input on X11

Issue #1646. Status: **implemented**.

## Problem

Kylin V10 and UOS 20 have only fcitx 4 as an input method. fcitx 4 owns no IBus
name, so discovery found nothing and Chinese input did not start.

## Design

fcitx 4 and fcitx 5 serve `org.fcitx.Fcitx.InputMethod1` and `InputContext1`
under `org.freedesktop.portal.Fcitx` on the session bus. The shape is close to
IBus, so the client in `gui/backend/ibus` speaks both. A `protocol` value on the
session selects the names, the arguments and the decoders. The queue, the
writer, the backoff and the redial are shared.

Discovery tries IBus first, so a system that worked before does not change.

Two points are not obvious:

- The key time must be real. fcitx 4 toggles on a Shift tap only when the press
  and the release are less than 500 ms apart.
- The client addresses the daemon by its unique bus name. fcitx 4 broadcasts its
  signals and restarts its context numbers at each start. With the well-known
  name, text for another application could arrive after a restart, and calls
  would fail with "Invalid sender", which does not cause a redial.

## Limits

- Surrounding text is not supported, as with IBus.
- Where a desktop starts `ibus-daemon` itself, a fcitx user still gets IBus. The
  client does not read `XMODIFIERS`.

## Rejected Approaches

- **The classic `org.fcitx.Fcitx-N` interface (`CreateICv3`).** It needs more
  code and helps only an installation without the portal frontend. No such
  installation is reported.
- **A pure-Go XIM client.** It is a new wire protocol, and a synchronization
  error in it can block all keyboard input. Each known target has D-Bus.
- **A separate `fcitx` package.** It would copy the session, queue and writer
  code.
