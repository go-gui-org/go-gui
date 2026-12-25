// prepush runs the gate behind `make prepush` and remembers what it tested, so
// that the pre-push hook does not run the same gate a second time.
//
// Usage, from the repo root:
//
//	go run ./tools/prepush           # run the gate, record the result
//	go run ./tools/prepush -covered  # exit 0 if the refs on stdin are tested
//
// The record is a hash of the tree that was tested (committed or not) plus the
// Go version and the state of each go.work sibling. It lives in the git
// directory. It is written only if the gate passes and nothing changed while it
// ran. Each run removes the old record when it starts, and a dry run (make -n)
// changes nothing. A tree says nothing about history, so the hook still runs
// changelog-entry-check, which reads commits and their messages.
//
// A branch that changes only Markdown and .github/ files gets a light gate:
// `make check` and the tests that read Markdown. Other non-Go files (goldens,
// go.mod, embedded assets) can change a test result, so they get the full gate.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const stampName = "prepush-stamp"

func main() {
	check := flag.Bool("covered", false, "report whether the pushed refs are tested")
	flag.Parse()
	if *check {
		if !pushCovered() {
			os.Exit(1)
		}
		return
	}
	if err := gate(); err != nil {
		fmt.Fprintln(os.Stderr, "prepush:", err)
		os.Exit(1)
	}
}

// dryRun reports whether MAKEFLAGS holds -n. The `make prepush` recipe holds
// $(MAKE), so make runs it even in a dry run. The inner makes inherit -n and
// pass with no work, so a gate that ran them would record an untested tree.
//
// Make 3.81 (macOS) and 4.x write the value in different ways: a bundle of
// letters with no dash first ("kn"), or long options first and the letters
// after them (" --no-print-directory -n"). Variable settings follow "--".
func dryRun(makeflags string) bool {
	argNext := false // the word is the argument of the option before it
	// Make writes a space inside an argument as "\ ", and a backslash as "\\".
	// Replace both before the split, so that such an argument stays one word.
	// What the argument holds does not matter here.
	joined := strings.NewReplacer(`\\`, "_", `\ `, "_").Replace(makeflags)
	for i, word := range strings.Fields(joined) {
		if argNext {
			argNext = false
			continue
		}
		if word == "--" {
			break
		}
		letters, dashed := strings.CutPrefix(word, "-")
		// Without a dash, only the first word is a bundle of letters. Later
		// words are option arguments, such as the folder of -I.
		if strings.HasPrefix(letters, "-") || strings.Contains(word, "=") || (!dashed && i > 0) {
			continue
		}
		for j, c := range letters {
			if c == 'n' {
				return true
			}
			// The rest of the word is the argument of this option. If there is
			// no rest, an option that must have an argument takes the next word.
			// -j, -l and -O can stand alone, so the next word can be a flag.
			if strings.ContainsRune("CfIjlOoW", c) {
				argNext = j == len(letters)-1 && strings.ContainsRune("CfIoW", c)
				break
			}
		}
	}
	return false
}

// gate runs `make check`, then the full or the light test stage.
func gate() error {
	if dryRun(os.Getenv("MAKEFLAGS")) {
		fmt.Println("prepush: dry run (-n): the gate does not run and records nothing")
		return nil
	}
	// Remove the old record first, so that a run that fails or stops leaves none.
	path, err := stampPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	before, beforeErr := key()
	// check goes first and alone: it is fast, and generate-check and tidy-check
	// rewrite files that the other steps read.
	if err := runMake("check"); err != nil {
		return err
	}
	stage := "prepush-full"
	if lightOnly(changedFiles()) {
		fmt.Println("prepush: only Markdown and .github/ changed: light gate")
		stage = "prepush-light"
	}
	if err := runMake(stage); err != nil {
		return err
	}
	after, afterErr := key()
	if beforeErr != nil || afterErr != nil || before != after {
		return nil // passed, but there is nothing safe to record
	}
	return os.WriteFile(path, []byte(after), 0o600)
}

func runMake(target string) error {
	bin := os.Getenv("MAKE")
	if bin == "" {
		bin = "make"
	}
	// #nosec G204 -- bin is the make that the caller named, target is a literal here
	cmd := exec.Command(bin, "--no-print-directory", target)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("make %s: %w", target, err)
	}
	return nil
}

// pushCovered reads the pre-push hook's ref lines and compares each pushed
// commit with the record. Any error means "not tested".
func pushCovered() bool {
	refs, err := io.ReadAll(os.Stdin)
	if err != nil {
		return false
	}
	path, err := stampPath()
	if err != nil {
		return false
	}
	// #nosec G304 -- the path is in this repo's git directory
	stamp, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	tree, env, _ := strings.Cut(string(stamp), "\n")
	nowEnv, err := environment()
	if err != nil || env != nowEnv {
		return false
	}
	return covered(string(refs), tree, func(sha string) string { return headTree(".", sha) })
}

// headTree returns the tree of sha if sha is the checked-out commit, else "".
// The hook still runs the checks that read history, and those read HEAD.
func headTree(dir, sha string) string {
	commit, err := git(dir, nil, "rev-parse", "--verify", "-q", sha+"^{commit}")
	if err != nil {
		return ""
	}
	head, err := git(dir, nil, "rev-parse", "HEAD")
	if err != nil || commit != head {
		return ""
	}
	tree, err := git(dir, nil, "rev-parse", "--verify", "-q", sha+"^{tree}")
	if err != nil {
		return ""
	}
	return tree
}

// covered reports whether every pushed commit has the tested tree. A ref line is
// "local-ref local-sha remote-ref remote-sha". A deletion has an all-zero local
// sha and sends no code. No lines at all means a run by hand: not covered.
func covered(refs, tested string, treeOf func(string) string) bool {
	lines := 0
	for line := range strings.Lines(refs) {
		f := strings.Fields(line)
		if len(f) != 4 {
			return false
		}
		lines++
		if strings.Trim(f[1], "0") == "" {
			continue
		}
		if tested == "" || treeOf(f[1]) != tested {
			return false
		}
	}
	return lines > 0
}

// lightOnly reports whether no changed file can affect a build, a lint or a test
// other than the Markdown readers.
func lightOnly(files []string) bool {
	for _, f := range files {
		if !strings.HasSuffix(f, ".md") && !strings.HasPrefix(f, ".github/") {
			return false
		}
	}
	return len(files) > 0
}

// changedFiles lists what the branch changes against origin/main, committed or
// not. It returns nil, which selects the full gate, when git cannot tell.
func changedFiles() []string {
	base, err := git(".", nil, "merge-base", "origin/main", "HEAD")
	if err != nil {
		return nil
	}
	// --no-renames: a .go file renamed to .md must still show as a .go change.
	diff, err := git(".", nil, "diff", "--name-only", "--no-renames", "-z", base)
	if err != nil {
		return nil
	}
	untracked, err := git(".", nil, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil
	}
	var files []string
	for f := range strings.SplitSeq(diff+"\x00"+untracked, "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files
}

// key is the record for the current state: the tree, then the environment.
func key() (string, error) {
	tree, err := snapshot(".")
	if err != nil {
		return "", err
	}
	env, err := environment()
	if err != nil {
		return "", err
	}
	return tree + "\n" + env, nil
}

// environment describes what the tree does not: the Go version, and the sibling
// modules that a go.work builds against.
func environment() (string, error) {
	out, err := exec.Command("go", "env", "GOVERSION", "GOWORK").Output()
	if err != nil {
		return "", fmt.Errorf("go env: %w", err)
	}
	version, work, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	var env strings.Builder
	env.WriteString(version)
	if work == "" || work == "off" {
		return env.String(), nil
	}
	dirs, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output()
	if err != nil {
		return "", fmt.Errorf("go list -m: %w", err)
	}
	root, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for dir := range strings.Lines(string(dirs)) {
		dir = strings.TrimSpace(dir)
		if rel, err := filepath.Rel(root, dir); err == nil && rel == "." {
			continue
		}
		tree, err := snapshot(dir)
		if err != nil {
			return "", err
		}
		env.WriteString(" " + tree)
	}
	return env.String(), nil
}

// snapshot returns the tree hash that `git add -A && git commit` would produce
// in dir. It works on a copy of the index, so the real one is not touched.
func snapshot(dir string) (string, error) {
	index, err := git(dir, nil, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp("", "prepush")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	copied := filepath.Join(tmp, "index")
	// A repo with no index yet starts from an empty one.
	//
	// Git compares a file's time with the index file's time to spot a file
	// changed in the tick the index was written, and then reads it again. The
	// copy must keep the index's time, or such a change is missed (#1503). The
	// time is read first: if git rewrites the index in between, the copy gets
	// an older time, which only makes git read more files again.
	if info, err := os.Stat(index); err == nil {
		// #nosec G304 -- the path is the index file that git reported
		data, readErr := os.ReadFile(index)
		if readErr != nil {
			return "", readErr
		}
		if err = os.WriteFile(copied, data, 0o600); err != nil {
			return "", err
		}
		if err = os.Chtimes(copied, info.ModTime(), info.ModTime()); err != nil {
			return "", err
		}
	}
	env := []string{"GIT_INDEX_FILE=" + copied}
	if _, err := git(dir, env, "add", "-A"); err != nil {
		return "", err
	}
	return git(dir, env, "write-tree")
}

func stampPath() (string, error) {
	return git(".", nil, "rev-parse", "--path-format=absolute", "--git-path", stampName)
}

func git(dir string, env []string, args ...string) (string, error) {
	// #nosec G204 -- the program is git, and the arguments come from this tool
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	// A hook can inherit GIT_DIR and friends. They would aim -C at the wrong repo.
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == "GIT_DIR" || name == "GIT_WORK_TREE" || name == "GIT_INDEX_FILE"
	}), env...)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimRight(string(out), "\n"), nil
}
