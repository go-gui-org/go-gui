# Go-Gui UX specification

This specification tells you how a Go-Gui widget behaves. It applies to the
widgets in `gui/`, to new widgets, and to the sibling repos.

## Documents

| Document                         | Contents                                  |
| -------------------------------- | ----------------------------------------- |
| [interaction.md](interaction.md) | Rules for keys, focus, popups and states. |
| [components.md](components.md)   | One matrix of widgets, and the known gaps |

The visual rules are in separate documents. This specification does not repeat
their values.

| Document                                                         | Contents                    |
| ---------------------------------------------------------------- | --------------------------- |
| [Style guide](../style-guide.md)                                 | Spacing, sizes, visual role |
| [Theme tokens](../theme-tokens.md)                               | Colors and theme fields     |
| [Typography](../typography.md)                                   | Text styles                 |
| [Consistency audit](../specs/widget-visual-consistency-audit.md) | Visual decisions (#335)     |

## Principles

- One behavior on all platforms. Only the shortcut modifier is different (Cmd on
  macOS, Ctrl on other platforms).
- A widget that a pointer can operate must also operate from the keyboard.
- Similar widgets use the same keys for the same actions.
- A state that changes what the user can do must be visible, and assistive
  technology must announce it.

## Authority

If two sources disagree, use the first source in this list that gives an answer:

1. This specification and the visual documents of Go-Gui.
2. [WAI-ARIA Authoring Practices Guide](https://www.w3.org/WAI/ARIA/apg/) (APG).
3. [Fluent 2](https://fluent2.microsoft.design/).

## Requirement words

- **MUST**: a widget that does not obey the rule has a defect.
- **SHOULD**: obey the rule, or record an exception.
- **MAY**: the widget chooses.

These three words are in capital letters where they state a rule.

## Exceptions

To record an exception:

1. Add a row to the Exceptions table in [components.md](components.md).
2. Write the widget, the rule ID and the reason.
3. If the conformance test has a case for the pair, change the case to assert
   the behavior of the exception.

## Conformance test

`gui/ux_conformance_test.go` holds one case for each pair of widget and tested
rule. A case name is `<rule ID>/<widget>`.

The map `uxKnownGaps` names the cases that do not obey their rule yet. The test
fails if a case that is not in the map breaks its rule. The test also fails if a
case in the map obeys its rule. Thus the map can only get smaller.

```bash
go test ./gui/ -run TestUXConformance -v
```

Do not add a new widget to `uxKnownGaps`.
