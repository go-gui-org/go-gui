Animated blinking text indicator for loading states. Alternates between two text
strings synced to the window's input cursor blink. Defaults to "..." / ".." if
no text is provided.

## Usage

```go
gui.Pulsar(gui.PulsarCfg{ID: "p1"}, w)
```

## Custom Text

```go
gui.Pulsar(gui.PulsarCfg{
    ID:    "typing",
    Text1: "Typing...",
    Text2: "Typing..",
    Size:  gui.SomeF(14),
}, w)
```

## Key Properties

| Property | Type    | Description                                               |
| -------- | ------- | --------------------------------------------------------- |
| ID       | string  | Names the wrapper; all pulsars blink together             |
| Text1    | string  | Shown while the cursor clock is on (default "...")        |
| Text2    | string  | Shown while it is off (default ".."); no fade             |
| Width    | float32 | Least width, so the layout stays still (0: measure Text1) |

## Appearance

| Property  | Type         | Description              |
| --------- | ------------ | ------------------------ |
| Color     | Color        | Text color               |
| Size      | Opt[float32] | Font size                |
| TextStyle | TextStyle    | Full text style override |
