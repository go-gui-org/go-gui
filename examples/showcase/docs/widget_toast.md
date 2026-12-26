Non-blocking notifications with severity levels, auto-dismiss, and optional
action buttons. Toasts animate in/out and pause dismissal on hover.

## Usage

```go
w.Toast(gui.ToastCfg{
    Title:    "Saved",
    Body:     "Document saved.",
    Severity: gui.ToastSuccess,
})
```

## With Action Button

```go
w.Toast(gui.ToastCfg{
    Title:       "File deleted",
    Body:        "1 file moved to trash.",
    Severity:    gui.ToastWarning,
    ActionLabel: "Undo",
    OnAction: func(ctx gui.EventCtx) {
        // undo delete
    },
})
```

## Position

Toasts stack in the bottom-right corner by default. The corner is part of the
theme: set `ThemeCfg.ToastAnchor` to `ToastTopLeft`, `ToastTopRight`,
`ToastBottomLeft` or `ToastBottomRight`, then build the theme with `ThemeMaker`.
The Anchor choice in this demo does that. The developer cheat sheet has the
code, in "Toast position".

## With a Dialog Open

A toast is drawn above a dialog, alert or drawer. Its buttons work, and hover
over the body of the toast, not over a button, pauses its timer. A click on a
toast does not close a drawer. Escape still closes the dialog. A toast can cover
a dialog button in its corner until the toast goes away.

## API

| Method              | Description                   |
| ------------------- | ----------------------------- |
| w.Toast(cfg)        | Show toast, returns uint64 ID |
| w.ToastDismiss(id)  | Dismiss specific toast        |
| w.ToastDismissAll() | Dismiss all toasts            |

## Key Properties

| Property    | Type          | Description                         |
| ----------- | ------------- | ----------------------------------- |
| Title       | string        | Toast heading                       |
| Body        | string        | Toast message body                  |
| Severity    | ToastSeverity | Visual style (color accent)         |
| Duration    | time.Duration | Auto-dismiss delay (0 = 3s default) |
| ActionLabel | string        | Optional action button text         |

## Events

| Callback | Signature      | Fired when            |
| -------- | -------------- | --------------------- |
| OnAction | func(EventCtx) | Action button clicked |

## Severity

| Constant     | Use case         |
| ------------ | ---------------- |
| ToastInfo    | Informational    |
| ToastSuccess | Positive outcome |
| ToastWarning | Needs attention  |
| ToastError   | Critical failure |
