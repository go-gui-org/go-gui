//go:build linux

package filedialog

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// fakeTool puts a script in PATH in place of a dialog tool. The script
// saves its arguments, one per line, then runs script. The returned
// function reads the arguments.
func fakeTool(t *testing.T, tool dialogTool, name, script string) func() []string {
	t.Helper()
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + argsFile + "'\n" + script + "\n"
	// #nosec G306 — the script must be executable
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	detectDialogTool()
	saved := detectedTool
	detectedTool = tool
	t.Cleanup(func() { detectedTool = saved })
	return func() []string {
		data, err := os.ReadFile(argsFile) // #nosec G304 — path made above
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(data)), "\n")
	}
}

func useLocale(t *testing.T, l gui.Locale) {
	t.Helper()
	saved := gui.CurrentLocale()
	gui.SetLocale(l)
	t.Cleanup(func() { gui.SetLocale(saved) })
}

// zenity ends with exit code 1 for Cancel and for an extra button. Only
// the extra button prints its label. Before #1567, Discard was taken for
// Cancel.
func TestZenitySaveDiscardResult(t *testing.T) {
	useLocale(t, gui.LocaleDeDE)
	for _, c := range []struct {
		name, script string
		want         gui.NativeDialogStatus
	}{
		{"save", "exit 0", gui.DialogOK},
		{"don't save", "echo 'Nicht speichern'; exit 1", gui.DialogDiscard},
		{"cancel", "exit 1", gui.DialogCancel},
		{"error", "exit 255", gui.DialogError},
	} {
		t.Run(c.name, func(t *testing.T) {
			fakeTool(t, toolZenity, "zenity", c.script)
			if r := ShowSaveDiscardDialog("T", "B", gui.AlertInfo); r.Status != c.want {
				t.Errorf("status = %v, want %v", r.Status, c.want)
			}
		})
	}
}

// The buttons have the texts of the app's locale, not of the system's.
func TestDialogButtonsFollowLocale(t *testing.T) {
	useLocale(t, gui.LocaleDeDE)
	message := func() { ShowMessageDialog("T", "B", gui.AlertInfo) }
	confirm := func() { ShowConfirmDialog("T", "B", gui.AlertInfo) }
	save := func() { ShowSaveDiscardDialog("T", "B", gui.AlertInfo) }
	for _, c := range []struct {
		name string
		tool dialogTool
		show func()
		want []string
	}{
		{"zenity message", toolZenity, message, []string{"--ok-label", "OK"}},
		{"zenity confirm", toolZenity, confirm,
			[]string{"--ok-label", "Ja", "--cancel-label", "Nein"}},
		{"zenity save", toolZenity, save,
			[]string{"--ok-label", "Speichern", "--cancel-label", "Abbrechen",
				"--extra-button", "Nicht speichern"}},
		// An older kdialog has no --ok-label.
		{"kdialog message", toolKdialog, message, nil},
		{"kdialog confirm", toolKdialog, confirm,
			[]string{"--yes-label", "Ja", "--no-label", "Nein"}},
		{"kdialog save", toolKdialog, save,
			[]string{"--yes-label", "Speichern", "--no-label", "Nicht speichern",
				"--cancel-label", "Abbrechen"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			name := "zenity"
			if c.tool == toolKdialog {
				name = "kdialog"
			}
			args := fakeTool(t, c.tool, name, "exit 0")
			c.show()
			var got []string
			all := args()
			for i, a := range all {
				if (strings.HasSuffix(a, "-label") || a == "--extra-button") && i+1 < len(all) {
					got = append(got, a, all[i+1])
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("labels = %q, want %q", got, c.want)
			}
		})
	}
}

func TestZenityFilterFollowsLocale(t *testing.T) {
	useLocale(t, gui.LocaleDeDE)
	if got := zenityFilter([]string{"txt"}); got != "Dateien | *.txt" {
		t.Errorf("filter = %q, want %q", got, "Dateien | *.txt")
	}
}
