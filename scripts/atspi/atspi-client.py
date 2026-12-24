#!/usr/bin/env python3
"""A libatspi client for the Go-Gui accessibility bridge (#1677).

It waits for an application that has a window with a title, prints the whole
tree, and reports a node that appears twice. With --press NAME it runs the
first action of the node with that name, and prints every event that arrives.
"""

import argparse
import sys
import time

import pyatspi
from gi.repository import Atspi, GLib

EVENTS = (
    "object:state-changed",
    "object:children-changed",
    "object:property-change",
    "object:announcement",
    "window:activate",
)


def find_app(timeout):
    end = time.time() + timeout
    while time.time() < end:
        desktop = pyatspi.Registry.getDesktop(0)
        for app in desktop:
            if app is not None and app.childCount > 0:
                return app
        time.sleep(0.2)
    return None


def walk(node, depth, seen, out, problems):
    path = node.path if hasattr(node, "path") else str(hash(node))
    if path in seen:
        problems.append("duplicate node " + path)
        return
    seen.add(path)
    states = sorted(s.value_nick for s in node.getState().getStates())
    text = "%s%s %r [%s]" % (
        "  " * depth, node.getRoleName(), node.name, ",".join(states))
    try:
        action = node.queryAction()
        text += " actions=%s" % [
            action.getName(i) for i in range(action.nActions)]
    except NotImplementedError:
        pass
    try:
        value = node.queryValue()
        text += " value=%g (%g..%g)" % (
            value.currentValue, value.minimumValue, value.maximumValue)
    except NotImplementedError:
        pass
    out.append((text, node))
    for i in range(node.childCount):
        child = node.getChildAtIndex(i)
        if child is None:
            problems.append("missing child %d of %s" % (i, path))
            continue
        if child.parent != node:
            problems.append("wrong parent of child %d of %s" % (i, path))
        walk(child, depth + 1, seen, out, problems)


def on_event(event):
    print("event %s %d %d source=%r data=%r" % (
        event.type, event.detail1, event.detail2,
        event.source.name if event.source else None, event.any_data),
        flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--press", action="append", default=[])
    parser.add_argument("--wait", type=float, default=10)
    parser.add_argument("--listen", type=float, default=2)
    args = parser.parse_args()

    for name in EVENTS:
        pyatspi.Registry.registerEventListener(on_event, name)

    app = find_app(args.wait)
    if app is None:
        names = [a.name for a in pyatspi.Registry.getDesktop(0) if a]
        print("FAIL: no application with a window; desktop has", names)
        return 1
    nodes, problems = [], []
    walk(app, 0, set(), nodes, problems)
    print("\n".join(text for text, _ in nodes))
    print("nodes:", len(nodes), flush=True)

    presses = list(args.press)

    def press():
        if not presses:
            return False
        want = presses.pop(0)
        for _, node in nodes:
            if node.name == want:
                try:
                    ok = node.queryAction().doAction(0)
                except NotImplementedError:
                    continue
                except GLib.Error as error:
                    problems.append(
                        "press of %r failed: %s" % (want, error.message))
                    return True
                print("press %r -> %s" % (want, ok), flush=True)
                if not ok:
                    problems.append("press of %r was refused" % want)
                return True
        problems.append("nothing to press named %r" % want)
        return True

    GLib.timeout_add(500, press)
    GLib.timeout_add(
        int(args.listen * 1000), lambda: pyatspi.Registry.stop())
    pyatspi.Registry.start()

    if presses:
        problems.append("never pressed: %s (raise --listen)" % presses)
    for problem in problems:
        print("FAIL:", problem)
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
