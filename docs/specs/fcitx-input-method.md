# fcitx input on X11

Issues #1646 and #1661. Status: **implemented**.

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

### The classic interface (#1661)

Kylin V10 (juniper) ships fcitx 4.2.9.1 without `fcitx-ipcportal`. The only
interface on the bus is then the classic `org.fcitx.Fcitx.InputMethod`, which is
a third `protocol` value and is tried last. It differs from the portal one as
follows:

- The bus name is `org.fcitx.Fcitx-<display>`. The plain `org.fcitx.Fcitx` goes
  only to the first daemon on the bus, so it is the second choice.
- `CreateICv3` returns a number, and the context path is `/inputcontext_<n>`.
- `ProcessKeyEvent` takes the key type as an `int32` and returns an `int32`.
- `SetCapacity` takes a `uint32`. It asks for formatted preedit, so fcitx never
  sends the plain `UpdatePreedit` signal and no decoder for it exists.

fcitx chooses the initial state of a new context. It is inactive by default, but
the fcitx settings can change that. Go-Gui does not call `ActivateIM`: it would
override that choice, and the user turns the input method on with their own key.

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

- **The classic interface in place of the portal one.** It is less code, but it
  changes systems that work today, and sandboxed applications.
- **The classic interface under fixed names only (`org.fcitx.Fcitx`, then
  `-0`).** On a second display, it finds the daemon of the first one.
- **A pure-Go XIM client.** It is a new wire protocol, and a synchronization
  error in it can block all keyboard input. Each known target has D-Bus.
- **A separate `fcitx` package.** It would copy the session, queue and writer
  code.
