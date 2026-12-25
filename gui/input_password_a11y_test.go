package gui

import "testing"

// The platform gives an accessible name to every program that asks for it, so
// the name of a password field's text is what is on screen: the bullets, or the
// placeholder, which is no secret.
func TestInputPasswordAccessibleName(t *testing.T) {
	for name, c := range map[string]struct {
		cfg  InputCfg
		want string
	}{
		"password":    {InputCfg{Text: "hunter2"}, maskPassword("hunter2")},
		"multiline":   {InputCfg{Text: "hunter2\nx", Mode: InputMultiline}, maskPassword("hunter2\nx")},
		"placeholder": {InputCfg{Placeholder: "Password"}, "Password"},
	} {
		t.Run(name, func(t *testing.T) {
			c.cfg.ID, c.cfg.IsPassword = "pw", true
			field := generateViewLayout(Input(c.cfg), newTestWindow())
			txt := inputTextShapeFromLayout(&field)
			if txt == nil || txt.a11Y == nil {
				t.Fatal("input text shape has no accessible name")
			}
			if txt.a11Y.Label != c.want {
				t.Errorf("accessible name = %q, want %q", txt.a11Y.Label, c.want)
			}
		})
	}
}
