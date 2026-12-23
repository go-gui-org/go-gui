# No --dirty: CI runs `go mod edit -replace` before every build, so the
# tree is always dirty at build time and every release binary would
# report a -dirty version.
VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS  = -X github.com/go-gui-org/go-gui/gui.Version=$(VERSION) \
           -X github.com/go-gui-org/go-gui/gui.Commit=$(COMMIT)

# CFBundleShortVersionString must be a bare dotted number, so drop the
# leading v that `git describe` puts on a tag.
BUNDLE_VER = $(patsubst v%,%,$(VERSION))

# Finished archives land here, separate from the loose binaries and
# staging directories under build/. The release workflow uploads from
# this directory.
DIST = dist

# Repo-local bin for the pinned linter. The pinned VERSION itself lives in
# tools/lint/go.mod -- see the $(LINT_BIN) rule below.
LINT_DIR = $(CURDIR)/.bin
LINT_BIN = $(LINT_DIR)/golangci-lint
LINT_ARGS ?=

.PHONY: build-linux build-windows build-macos build-wasm build-ios build-android build-examples \
	package-linux package-windows package-macos release clean test test-race vet lint lint-bin lint-cross lint-windows lint-js cross-compile coverage-gate prepush-race prepush-cover prepush prepush-full prepush-light review check bench bench-gate deps-doc deps-doc-check security gosec govulncheck large-files test-window-check deadcode generate-check tidy-check workflow-audit cov-report license-check ergonomics-audit ergo-ids ergo-pointeramend ergo-style ergonomics-audit-fix ergonomics-audit-fix-dry fmt-md fmt-md-check wayland-selftest

# Desktop builds are cgo-free: backend/gl uses X11/xgb + purego EGL on Linux
# and Win32 syscalls on Windows (#155), and the Metal backend calls AppKit and
# Metal through purego with no cgo (#1323). Only the mobile backends and the
# opt-in `-tags hunspell` / `-tags otoaudio` need cgo.
# GOOS/GOARCH are explicit: without them a macOS developer running
# `make release` gets a Mach-O binary in the "linux" tarball.  The
# purego backend cross-compiles cleanly, so this costs nothing on a
# Linux host either.
# Both architectures on every desktop platform.  The cgo-free
# cross-compile costs almost nothing and it covers arm64 Linux servers
# and Windows on ARM, which amd64-only archives left with nothing to
# download.
build-linux:
	@mkdir -p build
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
	go build -ldflags "$(LDFLAGS)" \
	  -o build/showcase-linux-amd64 ./examples/showcase/
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
	go build -ldflags "$(LDFLAGS)" \
	  -o build/showcase-linux-arm64 ./examples/showcase/

# -H windowsgui marks the PE as a GUI-subsystem image.  Without it the
# Windows loader allocates a console for the process, so every launch
# shows an empty terminal window behind the app window.
build-windows:
	@mkdir -p build
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
	go build -ldflags "$(LDFLAGS) -H windowsgui" \
	  -o build/showcase-windows-amd64.exe ./examples/showcase/
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 \
	go build -ldflags "$(LDFLAGS) -H windowsgui" \
	  -o build/showcase-windows-arm64.exe ./examples/showcase/

# Apple silicon only. The Metal backend has no cgo (#1323), and
# darwin/amd64 (Intel) is not supported: an Intel build stops at link
# (gui/backend/run_darwin_amd64.go). GOARCH is set, so the binary does
# not depend on the arch of the host, and the build runs on any host.
build-macos:
	@mkdir -p build
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
	  go build -ldflags "$(LDFLAGS)" \
	  -o build/showcase-macos ./examples/showcase/

build-wasm:
	GOOS=js GOARCH=wasm \
	go build -ldflags "$(LDFLAGS)" \
	  -o build/showcase.wasm ./examples/showcase/
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" build/
	cp gui/backend/web/gogui.js build/

build-ios:
	SDK=$$(xcrun --sdk iphoneos --show-sdk-path); \
	CC=$$(xcrun --sdk iphoneos --find clang); \
	cd examples/ios_demo && \
	CGO_ENABLED=1 GOOS=ios GOARCH=arm64 \
	  CC="$$CC" \
	  CGO_CFLAGS="-isysroot $$SDK -arch arm64 -miphoneos-version-min=15.0" \
	  CGO_LDFLAGS="-isysroot $$SDK -arch arm64 -miphoneos-version-min=15.0" \
	  go build -buildmode=c-archive -tags ios -o libgoguiapp.a .

build-android:
	go install golang.org/x/mobile/cmd/gomobile@latest
	gomobile init
	cd examples/android_demo && \
	gomobile bind -target=android/arm64,android/amd64 -androidapi 24 -o gogui.aar .

build-examples:
	@mkdir -p examples/bin; \
	failed=""; \
	EXTRA_FLAGS=""; \
	[ "$$(uname)" = Darwin ] && EXTRA_FLAGS="-Wl,-no_warn_duplicate_libraries"; \
	for dir in examples/*/; do \
		name=$$(basename "$$dir"); \
		case "$$name" in \
			ios_demo|android_demo|bin|internal) continue ;; \
		esac; \
		if ! CGO_LDFLAGS="$$EXTRA_FLAGS" go build -o "examples/bin/$$name" "./$$dir"; then \
			failed="$$failed $$name"; \
		fi; \
	done; \
	if [ -n "$$failed" ]; then \
		echo "ERROR: examples failed to build:$$failed"; \
		exit 1; \
	else \
		echo "All buildable examples compiled to examples/bin/."; \
	fi

# Packaging goes through cmd/buildapp on all three desktop targets, so
# each archive carries what its platform needs to look like an
# application: a .desktop entry and icon on Linux, an icon resource on
# Windows, a signed .app on macOS.
#
# Each binary is staged under its own build/pkg-* directory as plain
# "showcase" first, because buildapp takes the installed executable's
# name from the file's basename -- package it as "showcase-linux-amd64"
# and that string lands in the desktop entry's Exec= line.  buildapp
# reads the target architecture from the ELF/PE machine field, not from
# the name, so the two archives per platform get distinct names on their
# own.
#
# The release workflow calls these same targets, so CI and a local
# `make release` cannot drift apart.

package-linux: build-linux
	@mkdir -p build/pkg-linux-amd64 build/pkg-linux-arm64 $(DIST)
	cp build/showcase-linux-amd64 build/pkg-linux-amd64/showcase
	cp build/showcase-linux-arm64 build/pkg-linux-arm64/showcase
	go run ./cmd/buildapp -platform linux -o $(DIST) -version $(VERSION) \
	  -name "Go-Gui Showcase" -icon gui/default_icon.png \
	  build/pkg-linux-amd64/showcase
	go run ./cmd/buildapp -platform linux -o $(DIST) -version $(VERSION) \
	  -name "Go-Gui Showcase" -icon gui/default_icon.png \
	  build/pkg-linux-arm64/showcase

package-windows: build-windows
	@mkdir -p build/pkg-windows-amd64 build/pkg-windows-arm64 $(DIST)
	cp build/showcase-windows-amd64.exe build/pkg-windows-amd64/showcase.exe
	cp build/showcase-windows-arm64.exe build/pkg-windows-arm64/showcase.exe
	go run ./cmd/buildapp -platform windows -o $(DIST) -version $(VERSION) \
	  -name "Go-Gui Showcase" -icon gui/default_icon.png \
	  build/pkg-windows-amd64/showcase.exe
	go run ./cmd/buildapp -platform windows -o $(DIST) -version $(VERSION) \
	  -name "Go-Gui Showcase" -icon gui/default_icon.png \
	  build/pkg-windows-arm64/showcase.exe

# No -bundle-deps: the showcase links only /usr/lib, which every macOS
# already has. The frameworks load at run time (purego).
# -dmg writes the UDZO image next to the .app, so no hand-run hdiutil
# step remains; the image itself is left unsigned (the .app inside
# carries the signature, which is what Gatekeeper checks).
package-macos: build-macos
	@mkdir -p build/pkg-macos $(DIST)
	cp build/showcase-macos build/pkg-macos/showcase
	rm -rf "build/Go-Gui Showcase.app"
	go run ./cmd/buildapp -o build -dmg -version $(BUNDLE_VER) \
	  -name "Go-Gui Showcase" build/pkg-macos/showcase
	mv "build/go-gui-showcase-$(BUNDLE_VER).dmg" "$(DIST)/"

# Every desktop artifact the release workflow attaches.  package-macos
# needs a Mac; on Linux run package-linux and package-windows only.
release: package-linux package-windows package-macos build-wasm
	@ls -la $(DIST)

# Run all benchmarks with allocation reporting (matching CI baseline job).
bench:
	go test -bench=. -benchmem -count=5 -run='^$$' -timeout=30m ./gui/...

# Run targeted hot-path benchmarks for regression checking (matching CI gate job).
bench-gate:
	go test \
	  -bench='Benchmark(Layout|GenerateViewLayout|ViewFrame|ParseSvg|Tessellate|BuildDefsPathDataCache|RenderLayout|RenderSvg)' \
	  -benchmem -count=5 -run='^$$' -timeout=15m ./gui/...

# Remove all build artifacts: the two artifact directories plus the stray
# root-level binaries produced by bare `go build ./examples/<name>/` or
# `go build ./tools/<name>/` before -o conventions were documented. New
# binaries belong in build/ or examples/bin/, never the repo root.
clean:
	rm -rf build/
	rm -rf $(DIST)
	rm -rf $(LINT_DIR)
	rm -rf examples/bin/
	rm -f showcase fontviewer listbox get_started command_demo \
	  process_monitor scroll_demo depsdoc exportaudit \
	  ergonomics-audit readme_check

# Run all tests with explicit timeout.
# The gl backend must run cgo-free on Linux with a display: cgo + the
# LockOSThread-in-init pattern + purego EGL calls crash the runtime exit path
# (golang/go#80723). CGO_ENABLED=0 matches the backend's intended cgo-free
# build; it is a no-op on darwin (gl has no cgo files there).
test:
	CGO_ENABLED=0 go test -count=1 -timeout=5m ./gui/backend/gl/
	go test -count=1 -timeout=5m $$(go list ./... | grep -v '/gui/backend/gl')

# Run all tests with race detector enabled.
#
# gui/backend/gl is excluded rather than run cgo-free like the `test` target
# above: -race requires cgo, so CGO_ENABLED=0 and -race cannot both hold and
# the combination fails outright ("-race requires cgo"). Enabling cgo instead
# reintroduces the runtime exit crash that #162 pinned CGO_ENABLED=0 to avoid,
# so the package has no race-testable configuration on Linux at all. Nothing
# is lost that CI covers -- it runs `make lint`/`vet`, never this target.
test-race:
	go test -race -count=1 -timeout=10m $$(go list ./... | grep -v '/gui/backend/gl')

# Run go vet static analysis.
vet:
	go vet ./...
	go run ./tools/requiredid/cmd/requiredid ./...

# Build the pinned linter on demand, into a repo-local bin.
#
# The version lives in tools/lint/go.mod and nowhere else, so local and CI
# cannot drift -- the old scheme pinned v2.13.1 here and v2.13 (floating
# patch) in six CI steps, and checked the pin with a substring grep that
# also accepted 2.13.10.
#
# tools/lint is a SEPARATE module on purpose: a `tool` directive in the root
# go.mod took it from 40 to 246 lines and go.sum from 119 to 997, and every
# downstream sibling (go-charts, go-edit, go-kite, go-term, go-map, go-webview, go-video) would
# inherit that module graph for a linter they do not run.
#
# GOWORK=off because tools/lint sits inside the repo but is deliberately not
# a go.work member; without it go refuses to build a module the workspace
# does not use. The Go build cache makes every run after the first fast.
#
# GOOS/GOARCH/CGO_ENABLED/CC are neutralised for the BUILD of the linter:
# callers set them to pick the target being ANALYSED (lint-cross, and the
# CI's iOS steps and android job), and inheriting them here would cross-compile the
# linter itself into a binary the runner cannot execute. An empty GOOS or
# GOARCH means "host default" to the go command; CGO_ENABLED=0 makes the
# caller's CC irrelevant, which golangci-lint (pure Go) never needs.
$(LINT_BIN): tools/lint/go.mod tools/lint/go.sum
	GOWORK=off GOOS= GOARCH= CGO_ENABLED=0 GOFLAGS= GOBIN=$(LINT_DIR) \
	  go -C tools/lint install \
	  github.com/golangci/golangci-lint/v2/cmd/golangci-lint

# Named entry point for callers that want the binary without linting.
lint-bin: $(LINT_BIN)

# Run golangci-lint at the pinned version. LINT_ARGS passes extra flags
# through (CI's iOS steps need --build-tags ios).
#
# --allow-parallel-runners makes a second golangci-lint wait for the
# cache lock instead of failing. prepush runs lint, lint-windows and
# lint-js at the same time; without the flag two of the three fail
# on the lock, and only one GOOS gets linted.
lint: $(LINT_BIN)
	$(LINT_BIN) run --allow-parallel-runners $(LINT_ARGS) ./...

# Lint the GOOS-conditional files the default (GOOS=linux or darwin)
# build cannot see: every //go:build windows/js file was unlinted before
# CI added these steps. Linting is a type-check, not an execution, so
# each target analyses fine from any host. Mirror of the CI vet job's
# lint steps (issue #292).
lint-cross: lint-windows lint-js $(LINT_BIN)
	GOOS=darwin $(LINT_BIN) run --allow-parallel-runners ./...

# One GOOS each, so prepush can run them at the same time as `lint`.
# After an edit to gui/, each pass re-analyses almost the whole module
# (~50s), so running the three together saves ~50s over running them
# one after another.
lint-windows: $(LINT_BIN)
	GOOS=windows $(LINT_BIN) run --allow-parallel-runners ./...

lint-js: $(LINT_BIN)
	GOOS=js GOARCH=wasm $(LINT_BIN) run --allow-parallel-runners ./...

# Cross-compile the whole module with no C toolchain on the host, for
# every desktop target CI guards (issue #292). A new cgo import anywhere
# fails this; gui/audio's default Linux output is the pure-Go PulseAudio
# sink, so the oto/ALSA sink (-tags otoaudio) is built explicitly to
# keep it from bit-rotting. Mirror of the CI vet job's build steps.
cross-compile:
	for target in linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/arm64; do \
		echo "==> $$target"; \
		CGO_ENABLED=0 GOOS=$${target%/*} GOARCH=$${target#*/} \
		  go build ./...; \
	done
	go build -tags otoaudio ./gui/audio/...

# Enforce CI's coverage gates locally: 70% total over gui/ plus the
# per-package floors. The thresholds live in tools/coverage, shared
# with the CI coverage job (issue #292). Scope matches CI's
# ./gui/..., unlike cov-report's ./... report. The profile lands in
# build/, not /tmp: a default Windows install has no /tmp.
coverage-gate:
	@mkdir -p build
	go test -count=1 -coverprofile=build/coverage-gate.out ./gui/...
	go run ./tools/coverage gate build/coverage-gate.out

# test-race and coverage-gate for prepush, as two targets that
# prepush-full runs at the same time. CI keeps them apart too: its Test
# job runs -race with no coverage, its Coverage job coverage with no
# -race.
#
# They used to share one -race -coverprofile run. -race forces
# -covermode=atomic, and the race detector checks every atomic counter
# add, so tests that drive many frames in a loop ran 6-7 times slower:
# the gui package took ~198s that way, against ~39s for -race alone and
# ~33s for coverage alone.
#
# prepush-race leaves out two packages that -race cannot run:
#   - gui/backend/gl: -race needs cgo, and cgo crashes gl (see test-race).
#   - gui/audio: its TestMain exits before any test under -race (upstream
#     oto init race, gui/audio/audio_test.go).
# prepush-cover runs both, gl with CGO_ENABLED=0. Its profiles share the
# default set mode, so they merge into one. The merged profile keeps
# only gui/ lines, to match the ./gui/... scope of coverage-gate and CI.
#
# Each target gives its tests its own temp folder (TMPDIR on Unix, TMP
# and TEMP on Windows, which os.TempDir reads). Both run the same
# packages at the same time, and some tests write fixed names under
# os.TempDir: the image cache tests in gui write a fixture and delete
# it, so a shared folder let one run delete the other's file. The folder
# sits inside the caller's own temp folder, not a fixed /tmp path: go
# test builds and runs the test binaries there, and a caller whose /tmp
# is mounted noexec points TMPDIR somewhere else.
#
# No -count=1, unlike test and test-race: Go's test cache serves a
# package whose sources, env vars and read files did not change. A
# prepush re-run after a non-Go fix (CHANGELOG, lint) then takes seconds
# instead of minutes. CI's own test jobs keep their -count flags. The
# temp folders keep fixed names, so the env vars do not miss the cache.
#
# The folder name is short on purpose. On macOS TMPDIR is already about
# 50 bytes (/var/folders/xx/.../T/), and gui/instance tests make a Unix
# socket under os.TempDir: a socket path is limited to 103 bytes there,
# and go-gui-prepush-race/ pushed it past the limit. The trailing slash
# of the caller's TMPDIR is removed first, so the path has no "//":
# tests that compare a path from t.TempDir with a cleaned one fail on it.
test_tmp = d="$${TMPDIR:-$${TMP:-/tmp}}"; d="$${d%/}/ggp-$(1)"; \
	mkdir -p "$$d" && TMPDIR="$$d" TMP="$$d" TEMP="$$d"

prepush-race:
	$(call test_tmp,race) go test -race -timeout=10m \
	  $$(go list ./... | grep -v -e '/gui/backend/gl$$' -e '/gui/audio$$')

COV_DIR = /tmp/go-gui-prepush-cov
prepush-cover:
	@rm -rf $(COV_DIR) && mkdir -p $(COV_DIR)
	$(call test_tmp,cover) go test -timeout=10m \
	  -coverprofile=$(COV_DIR)/gui.out \
	  $$(go list ./gui/... | grep -v -e '/gui/backend/gl$$')
	$(call test_tmp,cover) CGO_ENABLED=0 go test -timeout=5m \
	  -coverprofile=$(COV_DIR)/gl.out ./gui/backend/gl/
	@{ echo 'mode: set'; \
	  grep -h '^github.com/go-gui-org/go-gui/gui/' $(COV_DIR)/gui.out \
	    $(COV_DIR)/gl.out; } > $(COV_DIR)/merged.out
	go run ./tools/coverage gate $(COV_DIR)/merged.out

# Keep-a-Changelog shape: breaking API changes must be under ### Changed with BREAKING label.
changelog-check:
	@go run ./tools/changelogcheck/

# Keep-a-Changelog presence: a user-facing branch must carry its Unreleased
# entry, rather than have it reconstructed in the release PR. No-op on the
# default branch, where there is no delta to judge.
changelog-entry-check:
	@go run ./tools/changelogentrycheck/

# Theme surface: removing, renaming or retyping an exported field of Theme,
# ThemeCfg or TextStyle needs a BREAKING entry under Unreleased (issue #846).
# No-op on the default branch, where there is no delta to judge.
theme-surface-check:
	@go run ./tools/themesurfacecheck/

# Test windows: a test builds its window with gui.NewTestWindow, which
# tears it down when the test ends. gui.NewWindow in a _test.go file is
# allowed only in the files listed in the tool (issue #1529).
test-window-check:
	@go run ./tools/testwindowcheck/

# Run non-duplicated validation steps for CI gate.
# test and lint run as separate CI jobs with OS matrices.
check: vet deps-doc-check large-files generate-check tidy-check fmt-md-check changelog-check changelog-entry-check theme-surface-check test-window-check ergo-ids ergo-pointeramend ergo-style

# Run all validation steps: test, vet, lint, and gate checks.
check-all: test lint check

# Check the headless Wayland harness for the native Wayland backend
# (#919): sway, weston and mutter in Docker. Needs a running Docker daemon,
# so it is not part of check or prepush. See scripts/wayland/README.md.
wayland-selftest:
	scripts/wayland/selftest.sh

# Recommended full local validation before pushing (issue #292):
# approximates the CI matrix from one host — race tests, linux + cross-
# GOOS lint, cgo-free cross-compiles, coverage gate, export audit. The
# .githooks/pre-push hook runs it on every push. It is a superset of
# check-all and faster, because its steps run at the same time. Omissions vs CI, by design: OS-matrix runs,
# coverage diff (needs a main baseline) and benchmark gate, WASM node
# tests, iOS/Android vet+lint (Xcode/NDK), Windows smoke test, release
# packaging. `make check` is the fast gate when only gate checks are
# wanted.
#
# tools/prepush runs `check`, then prepush-full or, for a branch that changes
# only Markdown and .github/ files, prepush-light. A pass is recorded, so the
# hook does not run the same gate on the same tree again.
#
# `check` runs first and alone: it is fast (~6s), and generate-check and
# tidy-check rewrite files that the other steps read. The rest run at the
# same time through tools/runparallel, which prints the output of
# each step as one block when all are done. The darwin lint pass of
# lint-cross is left out: on macOS it is the same analysis as `lint`.
prepush:
	@MAKE="$(MAKE)" go run ./tools/prepush

prepush-full:
	@MAKE="$(MAKE)" go run ./tools/runparallel \
	  prepush-race prepush-cover lint lint-windows lint-js cross-compile export-audit

# The tests that read Markdown: guide snippets, embedded sources and the
# CHANGELOG shape. `check` has already run vet, so a missing //go:embed file
# fails there.
prepush-light:
	go test ./examples/showcase/ ./examples/markdown/ ./tools/changelogcheck/

# Run the CodeRabbit review on the local branch, before the push.
#
# CodeRabbit on a PR often asks for changes. Each fix push then restarts
# the whole CI matrix (~7 min) and a new review (~10 min). Find those
# issues here first, and the PR needs fewer rounds.
#
# This is NOT part of `prepush`: it needs the network and a CodeRabbit
# login, it is slow, and its output changes from run to run. A gate that
# is flaky gets bypassed. Run it by hand, or from /shipit, before the
# first push. Install: https://docs.coderabbit.ai/cli (then `coderabbit auth login`).
# --plain prints text with no TUI. --base is the branch the PR targets: it
# defaults to main, and a stacked PR sets it with `make review REVIEW_BASE=<branch>`.
REVIEW_BASE ?= main
review:
	@command -v coderabbit >/dev/null 2>&1 || { \
	  echo "review: coderabbit CLI not found. See https://docs.coderabbit.ai/cli" >&2; \
	  exit 1; }
	coderabbit review --plain --base $(REVIEW_BASE)

# Format every tracked Markdown file with Prettier.
#
# The wrap width and prose-wrap mode live in .prettierrc, so they are not
# retyped per invocation -- CHANGELOG.md drifted for exactly that reason.
# Uses npx, so no repo-local node_modules is required.
#
# xargs batches the file list: on Windows npx is npx.cmd, and cmd.exe caps a
# command line at 8191 characters, which the full list exceeds.
MD_XARGS = git ls-files -z '*.md' | xargs -0 -s 6000

fmt-md:
	@$(MD_XARGS) npx --yes prettier --write

# Gate: fail if any tracked Markdown file is unformatted. Part of `check`,
# so the convention is enforced rather than remembered.
fmt-md-check:
	@$(MD_XARGS) npx --yes prettier --check

# Regenerate docs/dependencies.md from go.mod.
deps-doc:
	go run ./tools/depsdoc/ -w

# Check that docs/dependencies.md is up to date with go.mod.
deps-doc-check:
	go run ./tools/depsdoc/ > /tmp/deps-generated.md
	diff docs/dependencies.md /tmp/deps-generated.md || \
	  { echo "::error::docs/dependencies.md is out of date. Run 'make deps-doc'." >&2; exit 1; }
	rm -f /tmp/deps-generated.md

# Report non-test Go source files in gui/ over 800 lines, and fail if any
# exist. The threshold and the report live in tools/largefiles, shared with
# CI through this target (issue #1026).
large-files:
	@go run ./tools/largefiles/

# Check that go generate produces no changes to generated files.
generate-check:
	go generate ./...
	@if [ -n "$$(git diff --name-only -- '*_gen.go')" ]; then \
	  echo "::error::go generate produced changes to generated files. Run 'go generate ./...' and commit."; \
	  git diff -- '*_gen.go'; \
	  exit 1; \
	fi

# Report exported-but-unreachable functions (dead code).
deadcode:
	go run golang.org/x/tools/cmd/deadcode@latest \
	  -test \
	  ./...

# Check that go.mod and go.sum are tidy.
tidy-check:
	go mod tidy
	@git diff --exit-code go.mod go.sum || \
	  { echo "::error::go.mod or go.sum is not tidy. Run 'go mod tidy'."; \
	    git diff go.mod go.sum; \
	    exit 1; }

# Run security scans (gosec + govulncheck + license-check).
security: gosec govulncheck license-check

gosec:
	gosec -include=G101,G104,G107,G201,G202,G203,G204,G301,G302,G303,G304,G306,G401,G402,G501,G502,G503,G504,G505 \
	  -conf .gosec.json \
	  ./...

govulncheck:
	govulncheck ./...

# Verify all dependencies have permitted licenses.
license-check:
	go run github.com/google/go-licenses@latest check \
	  --allowed_licenses MIT,BSD-2-Clause,BSD-3-Clause,Apache-2.0,ISC \
	  --include_tests \
	  ./...

# Generate HTML coverage report in browser.
cov-report:
	go test -coverprofile=/tmp/go-gui-coverage.out -timeout=5m ./...
	go tool cover -html=/tmp/go-gui-coverage.out

# Audit workflow files for unpinned actions (excludes setup-go which uses major-version pinning by design).
workflow-audit:
	@grep -n 'uses:.*@v[0-9]' .github/workflows/*.yml | grep -v setup-go || true
	@echo "Lines above use version tags instead of SHAs."

# Report the API-surface measurements behind
# docs/specs/developer-ergonomics.md, then gate on hand-rolled widget
# IDs (docs/specs/widget-id-scoping.md) and on plain zero-meaningful
# Cfg fields (the Opt[T] rule in CLAUDE.md, mode opt) and on raw
# Padding/Color literals (mode literals: a Padding{...} or Color{...}
# reads as unset and silently takes the theme default). Modes ids, opt
# and literals exit non-zero on any finding, so they run last: the
# reports above still print either way.
ergonomics-audit:
	go run ./tools/ergonomics-audit/ -mode focus -gui . .
	go run ./tools/ergonomics-audit/ -mode callbacks -gui . .
	go run ./tools/ergonomics-audit/ -mode opt .
	go run ./tools/ergonomics-audit/ -mode ids .
	go run ./tools/ergonomics-audit/ -mode literals .
	go run ./tools/ergonomics-audit/ -mode theme .
	go run ./tools/ergonomics-audit/ -mode a11y .
	go run ./tools/ergonomics-audit/ -mode visual .
	go run ./tools/ergonomics-audit/ -mode spacing .
	go run ./tools/ergonomics-audit/ -mode deadcfg .
	go run ./tools/ergonomics-audit/ -mode pointeramend .

# The one pass/fail mode of ergonomics-audit, alone, for `check`: it
# gates hand-rolled `:` composition of widget IDs. Mirror of CI's
# "Ergo-audit IDs" vet step, which no local gate ran before; it was
# the most common CI failure (2 of 5 in the 100 runs to 2026-09-22).
# Under 1s, so `check` stays fast.
ergo-ids:
	go run ./tools/ergonomics-audit/ -mode ids .

# Gate AmendLayout hooks that read the pointer without pointerAmend
# (#978): a move across such a hook's bounds would skip the rebuild and
# freeze its enter and leave logic. Mirror of CI's "Ergo-audit
# pointerAmend" step. Gui-only AST scan, under 1s like ergo-ids.
ergo-pointeramend:
	go run ./tools/ergonomics-audit/ -mode pointeramend .

# The other pass/fail modes of ergonomics-audit, for `check`: raw
# literals, zero-meaningful Cfg fields, theme reads, A11Y forwarding,
# visual and spacing literals, dead Cfg fields. Mirror of CI's
# "Ergo-audit style" step. Before #1082 only ids and pointeramend
# gated, so 5 spacing literals reached main and broke
# `make ergonomics-audit`. All seven run in about 2s.
ergo-style:
	go run ./tools/ergonomics-audit/ -mode opt .
	go run ./tools/ergonomics-audit/ -mode literals .
	go run ./tools/ergonomics-audit/ -mode theme .
	go run ./tools/ergonomics-audit/ -mode a11y .
	go run ./tools/ergonomics-audit/ -mode visual .
	go run ./tools/ergonomics-audit/ -mode spacing .
	go run ./tools/ergonomics-audit/ -mode deadcfg .

# Insert a generated ID into every broken literal in this repo's tests
# and examples. Scoped away from gui/ deliberately: go-gui's own widget
# defects get hand-chosen IDs, because a shipped widget's ID is public
# identity rather than scaffolding. Run ergonomics-audit-fix-dry first and read the
# proposed IDs before letting it write.
ergonomics-audit-fix-dry:
	go run ./tools/ergonomics-audit/ -mode focus -gui . \
	  -fix-dry-run -fix-only '_test\.go$$|^examples/' .

ergonomics-audit-fix:
	go run ./tools/ergonomics-audit/ -mode focus -gui . \
	  -fix -fix-only '_test\.go$$|^examples/' .

# Gate the exported API surface (tools/exportaudit): every export in gui/
# must be referenced from outside gui/ — a consumer repo, an example, or
# the external test package — or carry a // exportaudit:keep marker.
# The consumer scan is authoritative: without the sibling repos an export
# used only there would misclassify, so the in-repo run is advisory.
# Only the "siblings missing" case is suppressed; a real gate failure
# (offenders found with siblings present) must exit non-zero.
export-audit:
	go run ./tools/exportaudit/ -mode gate -gui . .
	@if [ -d ../go-charts ] && [ -d ../go-edit ] && [ -d ../go-kite ] && [ -d ../go-term ] && [ -d ../go-map ] && [ -d ../go-webview ] && [ -d ../go-video ]; then \
	  go run ./tools/exportaudit/ -mode gate -gui . \
	    ../go-charts ../go-edit ../go-kite ../go-term ../go-map ../go-webview ../go-video; \
	else \
	  echo "exportaudit: sibling repos not found at ../go-*; run from a checkout with siblings present" >&2; \
	fi
