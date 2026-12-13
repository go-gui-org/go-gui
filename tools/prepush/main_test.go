package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLightOnly(t *testing.T) {
	cases := []struct {
		files []string
		want  bool
	}{
		{[]string{"README.md", "docs/a.md"}, true},
		{[]string{".github/workflows/ci.yml"}, true},
		{[]string{"README.md", "gui/a.go"}, false},
		{[]string{"gui/testdata/goldens/a.golden"}, false},
		{[]string{"go.mod"}, false},
		{[]string{"Makefile"}, false},
		{[]string{".githooks/pre-push"}, false},
		{nil, false}, // no change known: run everything
	}
	for _, c := range cases {
		if got := lightOnly(c.files); got != c.want {
			t.Errorf("lightOnly(%v) = %v, want %v", c.files, got, c.want)
		}
	}
}

func TestCovered(t *testing.T) {
	trees := map[string]string{"aaa": "t1", "bbb": "t2"}
	treeOf := func(sha string) string { return trees[sha] }
	const zero = "0000000000000000000000000000000000000000"
	cases := []struct {
		name, refs, tested string
		want               bool
	}{
		{"same tree", "refs/heads/x aaa refs/heads/x " + zero + "\n", "t1", true},
		{"other tree", "refs/heads/x bbb refs/heads/x " + zero + "\n", "t1", false},
		{"one of two differs", "a aaa a x\nb bbb b x\n", "t1", false},
		{"delete only", "(delete) " + zero + " refs/heads/x aaa\n", "t1", true},
		{"no refs", "", "t1", false},
		{"unknown commit", "a ccc a x\n", "", false},
		{"bad line", "junk\n", "t1", false},
	}
	for _, c := range cases {
		if got := covered(c.refs, c.tested, treeOf); got != c.want {
			t.Errorf("%s: covered = %v, want %v", c.name, got, c.want)
		}
	}
}

// testRepo makes a git repo in a temp folder, with a function that runs git
// in it and one that writes a file in it.
func testRepo(t *testing.T) (dir string, run func(args ...string) string, write func(name, body string)) {
	t.Helper()
	// Run from a hook, these would send the commits below to the real repo.
	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"} {
		t.Setenv(name, "") // restores the value after the test
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	dir = t.TempDir()
	run = func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir,
			"-c", "user.name=t", "-c", "user.email=t@example.com",
			"-c", "commit.gpgsign=false"}, args...)...)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return string(out)
	}
	write = func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	return dir, run, write
}

// The snapshot of an uncommitted tree must equal the tree of the commit made
// from it: /shipit runs the gate first and commits afterwards.
func TestSnapshotMatchesLaterCommit(t *testing.T) {
	dir, run, write := testRepo(t)
	write("a", "1")
	run("add", "a")
	run("commit", "-qm", "one")
	write("a", "2")
	write("new", "3")

	before, err := snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	if staged := run("diff", "--cached", "--name-only"); staged != "" {
		t.Errorf("snapshot changed the real index: %q", staged)
	}
	run("add", "-A")
	run("commit", "-qm", "two")
	if got := run("rev-parse", "HEAD^{tree}"); got != before+"\n" {
		t.Errorf("commit tree %q, snapshot %q", got, before)
	}

	// The history checks read HEAD, so no other commit counts, even one with the
	// same tree.
	head := strings.TrimSpace(run("rev-parse", "HEAD"))
	if got := headTree(dir, head); got != before {
		t.Errorf("headTree(HEAD) = %q, want %q", got, before)
	}
	run("commit", "-qm", "same tree", "--allow-empty")
	if got := headTree(dir, head); got != "" {
		t.Errorf("headTree(old commit) = %q, want empty", got)
	}
}

// A file changed with the same size and in the same clock tick as the index
// was written is "racily clean": git reads it again rather than trust its time.
// The snapshot must see that change too (#1503). The times are set by hand, so
// the test does not depend on timing. On Linux and macOS, git would also see
// the change in the file's ctime, which every write moves, so the test turns
// that check off: only the time check is left to find the change.
func TestSnapshotSeesARacilyCleanFile(t *testing.T) {
	dir, run, write := testRepo(t)
	run("config", "core.trustctime", "false")
	stamp := time.Now().Add(-time.Hour).Truncate(time.Second)
	touch := func(path string) {
		t.Helper()
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(dir, "a")
	write("a", "1")
	touch(file)
	run("add", "a")
	run("commit", "-qm", "one")
	// The index now says a was written in the same tick as the index itself,
	// and a keeps that time after it changes.
	touch(strings.TrimSpace(run("rev-parse", "--path-format=absolute", "--git-path", "index")))
	write("a", "2")
	touch(file)

	got, err := snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	if want := strings.TrimSpace(run("write-tree")); got != want {
		t.Errorf("snapshot %q, want %q: the change to a is missing", got, want)
	}
}
