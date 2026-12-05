package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestLinuxInstallWritesFullExecPath runs the generated install.sh and
// checks that the installed menu entry names the program by its full
// path, so the menu finds it without $prefix/bin on PATH (#1412). The
// prefixes include characters the Desktop Entry spec makes us escape.
func TestLinuxInstallWritesFullExecPath(t *testing.T) {
	needInstallSh(t)
	pkg := unpackLinuxPackage(t)

	// percent keeps the bare name: GLib cannot find a program whose path
	// holds %, whichever way the entry spells it (see installShTmpl).
	cases := []struct {
		name, arg string
		bare      bool
	}{
		{"plain", "", false},
		{"space", "with space", false},
		{"special", "odd $x \"q\" `b` \\s 'a' ;&*?", false},
		{"relative", "rel", false},
		{"percent", "p%f", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			work := t.TempDir()
			prefix := filepath.Join(work, c.arg)
			args := []string{filepath.Join(pkg, "install.sh")}
			switch c.name {
			case "plain":
				prefix = filepath.Join(work, ".local") // the default, under HOME
			case "relative":
				args = append(args, c.arg) // resolved against the working dir
			default:
				args = append(args, prefix)
			}
			cmd := exec.Command("sh", args...) // #nosec G204 -- test script
			cmd.Dir = work
			// PWD too: with Env set, Go does not add it for Dir, and sh
			// would then use getcwd, which resolves symlinks in TMPDIR.
			cmd.Env = append(os.Environ(), "HOME="+work, "PWD="+work)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("install.sh: %v\n%s", err, out)
			}

			bin := filepath.Join(prefix, "bin", "showcase")
			if fi, err := os.Stat(bin); err != nil || fi.Mode().Perm() != 0o755 {
				t.Fatalf("installed binary %q: %v", bin, err)
			}
			entry := filepath.Join(prefix, "share", "applications", "local.gogui.showcase.desktop")
			raw, err := os.ReadFile(entry) // #nosec G304 -- test temp dir
			if err != nil {
				t.Fatal(err)
			}
			var execLine string
			for line := range strings.SplitSeq(string(raw), "\n") {
				if v, ok := strings.CutPrefix(line, "Exec="); ok {
					execLine = v
				}
			}
			if c.bare {
				if execLine != "showcase" {
					t.Errorf("Exec=%s, want the bare name showcase", execLine)
				}
				return
			}
			got, err := desktopExecArg(execLine)
			if err != nil {
				t.Fatalf("Exec=%s: %v", execLine, err)
			}
			if got != bin {
				t.Errorf("Exec=%s\nnames %q, want %q", execLine, got, bin)
			}
			// The rest of the entry is copied unchanged.
			if !strings.Contains(string(raw), "Terminal=false\n") {
				t.Errorf("entry lost its other lines:\n%s", raw)
			}
		})
	}
}

// TestLinuxInstallReplacesEntryLikeInstall covers what install -D did
// for the entry before install.sh wrote it itself: new folders are 755
// under a strict umask, and an existing symlink at the destination is
// replaced, not written through. The symlink here points at the
// package's own entry, which writing through it would empty.
func TestLinuxInstallReplacesEntryLikeInstall(t *testing.T) {
	needInstallSh(t)
	pkg := unpackLinuxPackage(t)
	src := filepath.Join(pkg, "share", "applications", "local.gogui.showcase.desktop")
	before, err := os.ReadFile(src) // #nosec G304 -- test temp dir
	if err != nil {
		t.Fatal(err)
	}
	prefix := filepath.Join(t.TempDir(), "p")
	apps := filepath.Join(prefix, "share", "applications")
	entry := filepath.Join(apps, "local.gogui.showcase.desktop")
	if err = os.MkdirAll(apps, 0o750); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(src, entry); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "-c", `umask 077 && exec sh "$0" "$1"`, // #nosec G204 -- test script
		filepath.Join(pkg, "install.sh"), prefix)
	if out, rerr := cmd.CombinedOutput(); rerr != nil {
		t.Fatalf("install.sh: %v\n%s", rerr, out)
	}

	if after, _ := os.ReadFile(src); string(after) != string(before) { // #nosec G304 -- test temp dir
		t.Errorf("the package's entry changed:\n%s", after)
	}
	fi, err := os.Lstat(entry)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm() != 0o644 {
		t.Errorf("installed entry mode = %v, want a regular 644 file", fi.Mode())
	}
	if raw, _ := os.ReadFile(entry); !strings.Contains(string(raw), `Exec="`) { // #nosec G304 -- test temp dir
		t.Errorf("installed entry has no full path:\n%s", raw)
	}
	left, _ := filepath.Glob(filepath.Join(apps, "*.tmp.*"))
	if len(left) > 0 {
		t.Errorf("temp files left behind: %v", left)
	}

	// A fresh prefix: the applications folder is new.
	fresh := filepath.Join(t.TempDir(), "q")
	cmd = exec.Command("sh", "-c", `umask 077 && exec sh "$0" "$1"`, // #nosec G204 -- test script
		filepath.Join(pkg, "install.sh"), fresh)
	if out, rerr := cmd.CombinedOutput(); rerr != nil {
		t.Fatalf("install.sh: %v\n%s", rerr, out)
	}
	for _, dir := range []string{
		filepath.Join(fresh, "share"),
		filepath.Join(fresh, "share", "applications"),
	} {
		dfi, serr := os.Stat(dir)
		if serr != nil {
			t.Fatal(serr)
		}
		if dfi.Mode().Perm() != 0o755 {
			t.Errorf("%s: mode %v, want 755", dir, dfi.Mode().Perm())
		}
	}
}

// needInstallSh skips where install.sh cannot run as these tests expect:
// off Linux (it uses GNU install -D), without sh, or with % in the temp
// root, where install.sh keeps the bare name by design.
func needInstallSh(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("install.sh uses GNU install -D; it runs on Linux only")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	if strings.Contains(os.TempDir(), "%") {
		t.Skip("the temp folder's path holds %, so install.sh keeps the bare name")
	}
}

// unpackLinuxPackage builds a Linux package and unpacks it, keeping file
// modes, and returns its root directory.
func unpackLinuxPackage(t *testing.T) string {
	t.Helper()
	bin := crossStub(t, "linux", "amd64", "showcase")
	out := t.TempDir()
	if err := build(bundleOpts{
		Platform: "linux", Binary: bin, OutDir: out, Version: "1",
		Icon: writeTestPNG(t, 256),
	}); err != nil {
		t.Fatal(err)
	}
	body, mode := readTarGz(t, filepath.Join(out, "showcase-1-linux-amd64.tar.gz"))
	dir := t.TempDir()
	for name, data := range body {
		dst := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(data), os.FileMode(mode[name])); err != nil { // #nosec G115 -- tar mode
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "showcase-1-linux-amd64")
}

// desktopExecArg reads an Exec value that holds one argument, as a menu
// does: the string escapes first, then %% for a literal %, then the
// double quotes with their backslash escapes.
func desktopExecArg(v string) (string, error) {
	var s strings.Builder
	for i := 0; i < len(v); i++ {
		if v[i] != '\\' || i+1 == len(v) {
			s.WriteByte(v[i])
			continue
		}
		i++
		switch v[i] {
		case 's':
			s.WriteByte(' ')
		case '\\':
			s.WriteByte('\\')
		default:
			return "", fmt.Errorf("unexpected string escape \\%c", v[i])
		}
	}
	q := s.String()
	if len(q) < 2 || q[0] != '"' || q[len(q)-1] != '"' {
		return "", fmt.Errorf("argument %q is not quoted", q)
	}
	q = strings.ReplaceAll(q[1:len(q)-1], "%%", "%")
	var arg strings.Builder
	for i := 0; i < len(q); i++ {
		c := q[i]
		if c == '\\' && i+1 < len(q) && strings.IndexByte("\"`$\\", q[i+1]) >= 0 {
			i++
			c = q[i]
		} else if c == '"' || c == '`' || c == '$' || c == '\\' {
			return "", fmt.Errorf("unescaped %c in %q", c, q)
		}
		arg.WriteByte(c)
	}
	return arg.String(), nil
}
