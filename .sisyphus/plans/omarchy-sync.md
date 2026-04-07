# Omarchy Sync — Full Build Plan

## TL;DR

> **Quick Summary**: Build a Go daemon + CLI that syncs Omarchy desktop configuration across machines via a private git repo. Watches config files in real-time, stages changes, pushes/pulls with 3-way merge, and bootstraps fresh installs to match existing machines.
> 
> **Deliverables**:
> - `omarchy-sync` Go binary — daemon + CLI in one
> - TOML manifest defining sync paths
> - Path manifest document (investigation output: exact paths, refresh-safety map, override conventions)
> - Systemd user service
> - Bootstrap flow (`omarchy-sync init`)
> - Package list sync (pacman explicit + AUR)
> 
> **Estimated Effort**: Large
> **Parallel Execution**: YES — 6 waves
> **Critical Path**: Task 1 → Task 5 → Task 8 → Task 12 → Task 15 → Final

---

## Context

### Original Request
Build "Omarchy Sync" — an iCloud-like service for Omarchy Linux desktops. Sync user config (keybinds, shell, editor, packages, scripts, app prefs) across machines via a private git repo. Two user stories: (1) multi-machine sync — change a keybind on machine A, machine B picks it up, (2) magic bootstrap — fresh install converges to your existing state.

### Interview Summary
**Key Discussions**:
- Guiding principle: "sync intent, not state" — universal config, never machine-specific
- One canonical state per user, no per-host overrides, no layering
- Go chosen for agent (single binary, fsnotify, system tooling fit)
- Git-based sync backend (natural versioning, diffing, conflict detection)
- TOML manifest (matches Omarchy ecosystem conventions)
- Git 3-way merge with conflict branch fallback
- Persistent daemon with fsnotify file watching
- Secrets (SSH, GPG, tokens) deferred to later effort
- Browser extension sync skipped entirely
- Package sync: explicit-only (pacman -Qqe + AUR)
- Personal scripts: sync executables in ~/.local/bin and ~/bin
- omarchy-update handling: re-apply synced configs after update via post-update hook
- Bootstrap auth: HTTPS + personal access token
- File deletions: require explicit `omarchy-sync rm` command (no auto-propagation)
- Package removals: additions only propagate, removal is per-machine
- Conflict notification: desktop notification (notify-send) + CLI status

**Research Findings**:
- Omarchy two-tier config: ~/.config/ (user) vs ~/.local/share/omarchy/ (distro git repo)
- Hyprland has 11 .conf files in ~/.config/hypr/, ALL regular files (no symlinks) — clean sync targets
- 6 symlinks in ~/.config/ point to theme-generated or distro files — must exclude
- NO standard user-override convention (no *-user.conf). Users edit shipped defaults directly.
- omarchy-refresh-config copies FROM distro defaults TO user config — RESETS, doesn't refresh
- ~/.config/omarchy/ is user-state dir (2.1M). current/theme/ is generated — exclude it.
- Hooks system at ~/.config/omarchy/hooks/ — integration point for post-sync
- go-git lacks 3-way merge — must shell out to git CLI for all operations
- fsnotify: no recursive watching, editors use atomic save (RENAME+CREATE not WRITE)
- age encryption: passphrase-based scrypt KDF, Go library available (filippo.io/age) — deferred

### Metis Review
**Identified Gaps** (addressed):
- omarchy-update resets synced configs → resolved: re-apply via post-update hook
- go-git can't merge → resolved: shell out to git CLI for everything
- fsnotify quirks → resolved: manual subdir walking, handle RENAME+CREATE, debounce at 500ms, content-hash loop suppression
- Bootstrap auth without SSH keys → resolved: HTTPS + token
- File deletion propagation → resolved: explicit `omarchy-sync rm` only
- Package removal policy → resolved: additions only
- Infinite sync loop risk → resolved: SHA-256 content-hash tracking
- Partial config write risk → resolved: atomic writes (tmp + os.Rename)
- Editor temp files entering repo → resolved: filter *.swp, *.swo, *~, *.bak.*, *.tmp at watcher level
- Large binaries in ~/bin → resolved: max file size check (1MB default) before staging

---

## Work Objectives

### Core Objective
Build a Go daemon that syncs Omarchy desktop configuration between machines through a private git repository, with real-time file watching, 3-way merge conflict resolution, and a bootstrap flow for fresh installs.

### Concrete Deliverables
- `omarchy-sync` binary (daemon + CLI commands)
- `manifest.toml` — default sync path configuration
- Path manifest document — exact paths, refresh-safety map, override conventions
- `omarchy-sync.service` — systemd user service unit
- Integration test suite (temp dirs as fake $HOME, real git repos)

### Definition of Done
- [ ] `omarchy-sync daemon` watches manifest paths, detects changes, commits, and pushes
- [ ] `omarchy-sync pull` fetches remote, merges, applies changes, reloads components
- [ ] `omarchy-sync init` bootstraps a fresh machine from existing repo
- [ ] `omarchy-sync status` shows sync state, pending changes, and conflicts
- [ ] `go test ./...` passes all tests
- [ ] `go build ./...` produces single binary
- [ ] Systemd service starts daemon on login, restarts on failure

### Must Have
- Real-time file watching with fsnotify
- Atomic file writes (tmp + rename) for all config applications
- Content-hash loop suppression (daemon ignores its own writes)
- 3-way merge with automatic conflict branch for failed merges
- Debounced event handling (500ms) to prevent commit storms
- Editor atomic save support (RENAME+CREATE events)
- Package list sync (explicit packages only, additions only)
- Reload commands per component (hyprctl reload, waybar restart, terminal signals, etc.)
- Post-update hook to re-apply synced configs after omarchy update
- TOML manifest with categories users can opt in/out of
- Lockfile to prevent concurrent daemon + CLI operations
- XDG_CONFIG_HOME support (never hardcode ~/.config/)
- Max file size check before staging (prevent binary bloat)
- Temp file filtering at watcher level (*.swp, *.swo, *~, *.bak.*, *.tmp)
- Desktop notification on conflict (notify-send)

### Must NOT Have (Guardrails)
- NEVER call `omarchy-refresh-config` from the daemon — it resets to distro defaults
- NEVER sync `~/.local/share/omarchy/` — distro git repo
- NEVER sync `~/.config/omarchy/current/theme/` — generated by theme system
- NEVER sync symlinks that point to theme or distro files (6 known symlinks)
- NEVER auto-propagate file deletions — require explicit `omarchy-sync rm`
- NEVER auto-remove packages — only additions sync
- NEVER write directly to target config path — always atomic via tmp + rename
- NO config validation before applying (if user broke their config, sync it as-is)
- NO rollback UI — git already has this, user can `git log` + `git checkout`
- NO per-machine overrides — one canonical state, period
- NO theme sync — themes are generated, not config
- NO selective sync profiles — no "work machine" vs "home machine"
- NO auto-conflict resolution — always surface conflicts to user
- NO TUI/GUI — CLI only
- NO multi-remote — one remote repo, one canonical state
- NO encryption layer — deferred to separate effort
- NO go-git for merge operations — shell to git CLI only

---

## Verification Strategy (MANDATORY)

> **ZERO HUMAN INTERVENTION** — ALL verification is agent-executed. No exceptions.

### Test Decision
- **Infrastructure exists**: NO (greenfield Go project)
- **Automated tests**: YES (TDD — tests written alongside implementation)
- **Framework**: Go standard `testing` package + `t.TempDir()` for integration tests
- **Approach**: Integration-heavy — real filesystem, real git repos in temp dirs, minimal mocking

### QA Policy
Every task MUST include agent-executed QA scenarios.
Evidence saved to `.sisyphus/evidence/task-{N}-{scenario-slug}.{ext}`.

- **CLI commands**: Use Bash — run command, check exit code, parse stdout/stderr
- **Daemon behavior**: Use tmux — start daemon, trigger file change, verify commit created
- **File operations**: Use Bash — create/modify files, verify content and permissions
- **Git operations**: Use Bash — inspect git log, branches, merge results

---

## Execution Strategy

### Parallel Execution Waves

```
Wave 1 (Foundation — start immediately, 3 parallel):
├── Task 1: Go project scaffold + CLI framework + Makefile [quick]
├── Task 2: Core domain types + constants [quick]
└── Task 3: Path manifest document (investigation deliverable) [writing]

Wave 2 (Core libraries — after Wave 1, 4 parallel):
├── Task 4: TOML manifest parser + validation (depends: 1, 2) [deep]
├── Task 5: Git operations layer — git CLI wrapper (depends: 1, 2) [deep]
├── Task 6: File sync engine — atomic writes + permissions (depends: 1, 2) [deep]
└── Task 7: Package list capture + diff (depends: 1, 2) [unspecified-high]

Wave 3 (Advanced components — after Wave 2, 4 parallel):
├── Task 8: 3-way merge engine + conflict branch (depends: 5) [deep]
├── Task 9: fsnotify watcher + debounce + loop suppression (depends: 4, 6) [deep]
├── Task 10: Config reload dispatcher (depends: 2) [unspecified-high]
└── Task 11: omarchy-update handler + post-update hook (depends: 5, 6) [unspecified-high]

Wave 4 (Assembly — after Wave 3, 3 parallel):
├── Task 12: Daemon state machine — outbound + inbound flows (depends: 5, 6, 8, 9, 10) [deep]
├── Task 13: CLI commands — init, push, pull, status, diff, config (depends: 5, 6, 7) [unspecified-high]
└── Task 14: Bootstrap flow — clone, apply, install, reload (depends: 5, 6, 7, 10) [deep]

Wave 5 (Deployment — after Wave 4, 2 parallel):
├── Task 15: Systemd service + sd_notify + hook integration (depends: 12) [unspecified-high]
└── Task 16: End-to-end integration tests (depends: 12, 13, 14) [deep]

Wave FINAL (4 parallel reviews, then user okay):
├── Task F1: Plan compliance audit (oracle)
├── Task F2: Code quality review (unspecified-high)
├── Task F3: Real manual QA (unspecified-high)
└── Task F4: Scope fidelity check (deep)
→ Present results → Get explicit user okay

Critical Path: Task 1 → Task 5 → Task 8 → Task 12 → Task 15 → F1-F4 → user okay
Parallel Speedup: ~60% faster than sequential
Max Concurrent: 4 (Waves 2, 3)
```

### Dependency Matrix

| Task | Depends On | Blocks | Wave |
|------|-----------|--------|------|
| 1 | — | 4, 5, 6, 7 | 1 |
| 2 | — | 4, 5, 6, 7, 10 | 1 |
| 3 | — | — | 1 |
| 4 | 1, 2 | 9 | 2 |
| 5 | 1, 2 | 8, 11, 12, 13, 14 | 2 |
| 6 | 1, 2 | 9, 11, 12, 13, 14 | 2 |
| 7 | 1, 2 | 13, 14 | 2 |
| 8 | 5 | 12 | 3 |
| 9 | 4, 6 | 12 | 3 |
| 10 | 2 | 12, 14 | 3 |
| 11 | 5, 6 | 15 | 3 |
| 12 | 5, 6, 8, 9, 10 | 15, 16 | 4 |
| 13 | 5, 6, 7 | 16 | 4 |
| 14 | 5, 6, 7, 10 | 16 | 4 |
| 15 | 12, 11 | — | 5 |
| 16 | 12, 13, 14 | — | 5 |
| F1-F4 | ALL | — | FINAL |

### Agent Dispatch Summary

- **Wave 1**: **3** — T1 → `quick`, T2 → `quick`, T3 → `writing`
- **Wave 2**: **4** — T4 → `deep`, T5 → `deep`, T6 → `deep`, T7 → `unspecified-high`
- **Wave 3**: **4** — T8 → `deep`, T9 → `deep`, T10 → `unspecified-high`, T11 → `unspecified-high`
- **Wave 4**: **3** — T12 → `deep`, T13 → `unspecified-high`, T14 → `deep`
- **Wave 5**: **2** — T15 → `unspecified-high`, T16 → `deep`
- **FINAL**: **4** — F1 → `oracle`, F2 → `unspecified-high`, F3 → `unspecified-high`, F4 → `deep`

---

## TODOs

- [ ] 1. Go Project Scaffold + CLI Framework + Makefile

  **What to do**:
  - Initialize Go module: `go mod init github.com/basecamp/omarchy-sync` (or appropriate module path)
  - Create `main.go` entry point that delegates to CLI command root
  - Set up CLI command structure using `cobra` or Go stdlib `flag` + subcommands. Cobra recommended for the subcommand tree (init, push, pull, status, diff, config, daemon, rm)
  - Create `Makefile` with targets: `build`, `test`, `vet`, `install` (copies binary to `~/.local/bin/`)
  - Set up directory structure: `cmd/` for CLI commands, `internal/` for packages
  - Add `.gitignore` for Go (binary, vendor, etc.)
  - Verify: `go build ./...` succeeds, `./omarchy-sync --help` prints usage

  **Must NOT do**:
  - Don't implement any command logic beyond printing "not implemented"
  - Don't add dependencies beyond cobra (if chosen)
  - Don't create any internal packages yet (those are separate tasks)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Standard Go project scaffolding, well-known patterns
  - **Skills**: []
    - No special skills needed — standard Go project setup

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with Tasks 2, 3)
  - **Blocks**: Tasks 4, 5, 6, 7 (all need go.mod and project structure)
  - **Blocked By**: None (can start immediately)

  **References**:

  **Pattern References**:
  - No existing Go code in this repo to follow (greenfield)

  **External References**:
  - Cobra CLI framework: `https://github.com/spf13/cobra` — for subcommand structure
  - Go project layout: `https://github.com/golang-standards/project-layout` — standard Go project structure (use `cmd/` + `internal/` pattern)

  **WHY Each Reference Matters**:
  - Cobra provides the `init`, `push`, `pull`, `status`, `diff`, `config`, `daemon`, `rm` subcommand tree cleanly
  - The project layout determines where all subsequent tasks place their code

  **Acceptance Criteria**:

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Binary builds and shows help
    Tool: Bash
    Preconditions: Go 1.22+ installed
    Steps:
      1. Run `go build -o omarchy-sync ./...`
      2. Run `./omarchy-sync --help`
      3. Assert stdout contains "init", "push", "pull", "status", "diff", "config", "daemon", "rm"
      4. Assert exit code is 0
    Expected Result: Binary compiles, help text lists all planned subcommands
    Failure Indicators: Build error, missing subcommand in help, non-zero exit
    Evidence: .sisyphus/evidence/task-1-build-and-help.txt

  Scenario: Subcommands print "not implemented" placeholder
    Tool: Bash
    Preconditions: Binary built
    Steps:
      1. Run `./omarchy-sync push`
      2. Assert stderr or stdout contains "not implemented" or similar placeholder
      3. Assert exit code is 1 (not implemented)
    Expected Result: Placeholder message, non-zero exit
    Failure Indicators: Panic, no output, zero exit code (should signal not-yet-implemented)
    Evidence: .sisyphus/evidence/task-1-placeholder-commands.txt

  Scenario: Makefile targets work
    Tool: Bash
    Preconditions: Makefile exists
    Steps:
      1. Run `make build`
      2. Assert binary exists at expected path
      3. Run `make test` (should pass even with no tests yet — `go test ./...` on empty is fine)
      4. Run `make vet`
    Expected Result: All targets succeed
    Failure Indicators: Make error, missing targets
    Evidence: .sisyphus/evidence/task-1-makefile.txt
  ```

  **Commit**: YES
  - Message: `feat: project scaffold with CLI skeleton`
  - Files: `go.mod`, `go.sum`, `main.go`, `cmd/`, `Makefile`, `.gitignore`
  - Pre-commit: `go build ./...`

---

- [ ] 2. Core Domain Types + Constants

  **What to do**:
  - Create `internal/domain/` package with types used across the codebase
  - Define `ManifestEntry` struct: path pattern, category, reload command, description
  - Define `SyncState` struct: last sync time, last commit hash, pending changes, conflicts
  - Define `Component` enum/constants: Hyprland, Waybar, Walker, Mako, Kitty, Ghostty, Alacritty, Tmux, Hypridle, Hyprsunset, Btop, Shell, Neovim, Git, Starship, etc.
  - Define `ReloadMethod` per component (maps to exact commands from investigation):
    - Hyprland → `hyprctl reload`
    - Waybar → `pkill -x waybar && uwsm-app -- waybar`
    - Mako → `makoctl reload`
    - Kitty → `killall -SIGUSR1 kitty`
    - Ghostty → `killall -SIGUSR2 ghostty`
    - Alacritty → `touch <config-path>` (watches mtime)
    - Tmux → `tmux source-file ~/.config/tmux/tmux.conf`
    - Walker → `systemctl --user restart elephant.service`
    - Hypridle → `pkill -x hypridle && uwsm-app -- hypridle`
    - Hyprsunset → `pkill -x hyprsunset && uwsm-app -- hyprsunset`
    - Btop → `pkill -SIGUSR2 btop`
  - Define `SyncConfig` struct: remote URL, auth token, repo path, poll interval
  - Define `ConflictInfo` struct: file path, our version, their version, base version, branch name
  - Define constants: default debounce (500ms), max file size (1MB), lockfile path, default repo path (`~/.local/share/omarchy-sync/repo/`), temp file patterns to ignore
  - Write table-driven unit tests for all type construction and validation

  **Must NOT do**:
  - Don't implement any behavior/methods beyond constructors and basic validation
  - Don't import external dependencies — pure Go types only
  - Don't hardcode `~/.config/` — use `$XDG_CONFIG_HOME` with fallback

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Pure type definitions with simple validation logic
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with Tasks 1, 3)
  - **Blocks**: Tasks 4, 5, 6, 7, 10 (all import domain types)
  - **Blocked By**: None (can start immediately, but needs go.mod from Task 1 to compile — co-created in Wave 1)

  **References**:

  **Pattern References**:
  - Reload commands discovered during investigation — see Metis findings in Context section above

  **External References**:
  - XDG Base Directory spec: `https://specifications.freedesktop.org/basedir-spec/latest/` — for `$XDG_CONFIG_HOME` handling

  **WHY Each Reference Matters**:
  - Reload commands are the ground truth from the real machine investigation. Each component's reload method was verified.
  - XDG spec ensures we never hardcode paths

  **Acceptance Criteria**:

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Domain types compile and tests pass
    Tool: Bash
    Preconditions: go.mod exists (from Task 1)
    Steps:
      1. Run `go test ./internal/domain/...`
      2. Assert all tests pass
      3. Verify each component has a reload command defined
      4. Verify default constants are sensible (debounce=500ms, maxFileSize=1MB)
    Expected Result: All tests pass, types are well-defined
    Failure Indicators: Compilation error, test failure
    Evidence: .sisyphus/evidence/task-2-domain-tests.txt

  Scenario: XDG_CONFIG_HOME respected
    Tool: Bash
    Preconditions: Domain package built
    Steps:
      1. In test, set XDG_CONFIG_HOME="/tmp/test-config"
      2. Call config home resolution function
      3. Assert result is "/tmp/test-config" not "~/.config/"
      4. Unset XDG_CONFIG_HOME
      5. Assert fallback is $HOME/.config/
    Expected Result: Respects env var, falls back correctly
    Failure Indicators: Hardcoded path, env var ignored
    Evidence: .sisyphus/evidence/task-2-xdg-config.txt
  ```

  **Commit**: YES
  - Message: `feat: core domain types and constants`
  - Files: `internal/domain/types.go`, `internal/domain/types_test.go`, `internal/domain/constants.go`
  - Pre-commit: `go test ./...`

---

- [ ] 3. Path Manifest Document (Investigation Deliverable)

  **What to do**:
  - Create `docs/path-manifest.md` with the complete investigation output
  - Document EVERY sync path with rationale, organized by category:
    - **Hyprland**: `~/.config/hypr/bindings.conf`, `input.conf`, `looknfeel.conf`, `autostart.conf`, `envs.conf`, `hypridle.conf`, `hyprlock.conf`, `hyprsunset.conf`. EXCLUDE `monitors.conf` (machine-specific), EXCLUDE `hyprland.conf` (sources others, may have machine-specific source lines)
    - **Waybar**: `~/.config/waybar/config.jsonc`, `~/.config/waybar/style.css`. Check for module scripts.
    - **Walker**: `~/.config/walker/config.toml`
    - **Mako**: SKIP — `~/.config/mako/config` is a symlink to theme-generated file
    - **Terminals**: `~/.config/kitty/kitty.conf`, `~/.config/alacritty/alacritty.toml`, `~/.config/ghostty/config`
    - **Tmux**: `~/.config/tmux/tmux.conf`, plugin list
    - **Shell**: `~/.bashrc`, `~/.zshrc`, starship.toml
    - **Editor**: `~/.config/nvim/` (init.lua, lazy-lock.json, lua/plugins/*.lua EXCEPT theme.lua symlink), VS Code/Cursor settings + keybindings
    - **Git**: `~/.gitconfig`, `~/.gitignore_global`
    - **Dev tooling**: `.npmrc`, `.cargo/config.toml`, mise/asdf tool-versions, `.editorconfig`
    - **Scripts**: `~/.local/bin/` (user executables), `~/bin/` (user executables)
    - **Packages**: Explicit pacman list, AUR explicit list, flatpak list
    - **Omarchy user state**: `~/.config/omarchy/extensions/`, `~/.config/omarchy/hooks/`, `~/.config/omarchy/branding/`, `~/.XCompose`
    - **System prefs**: `~/.config/mimeapps.list`, enabled systemd user services
  - Document **refresh-safety map**: which files `omarchy-refresh-*` overwrites (unsafe to sync naively) vs. which it leaves alone (safe)
  - Document **symlink exclusion list**: the 6 known symlinks and why each is excluded
  - Document **user-override convention**: "Omarchy has no standard override pattern. Users edit shipped defaults directly. Sync treats the entire file as the sync unit."
  - Also create the initial `manifest.toml` file with all paths categorized — this becomes the default manifest shipped with the binary
  - Verify every path listed actually exists on the real system by having the agent check

  **Must NOT do**:
  - Don't sync anything in `~/.config/omarchy/current/theme/`
  - Don't include machine-specific files (monitors.conf, etc.)
  - Don't list paths without verifying they exist

  **Recommended Agent Profile**:
  - **Category**: `writing`
    - Reason: Primarily a documentation task producing a structured investigation report
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with Tasks 1, 2)
  - **Blocks**: None directly (but the manifest.toml content informs Task 4's parser)
  - **Blocked By**: None (uses investigation data already gathered)

  **References**:

  **Pattern References**:
  - Investigation findings documented in this plan's Context section
  - Symlink list from exploration agent (6 known symlinks)
  - Reload commands from Metis analysis

  **External References**:
  - Omarchy spec in the repo root (the user's original spec document)
  - Omarchy skill docs from Context7 — config directory structure

  **WHY Each Reference Matters**:
  - The investigation data IS the source material for this document
  - The spec's "In scope" / "Out of scope" lists define what to include

  **Acceptance Criteria**:

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Path manifest covers all in-scope categories
    Tool: Bash
    Preconditions: docs/path-manifest.md exists
    Steps:
      1. grep for "Hyprland" in docs/path-manifest.md — assert found
      2. grep for "Waybar" — assert found
      3. grep for "Shell" — assert found
      4. grep for "Packages" — assert found
      5. grep for "monitors.conf" — assert found in EXCLUSION section, not in sync list
      6. grep for "current/theme" — assert found in EXCLUSION section
    Expected Result: All categories present, exclusions documented
    Failure Indicators: Missing category, excluded path in sync list
    Evidence: .sisyphus/evidence/task-3-manifest-coverage.txt

  Scenario: manifest.toml is valid TOML
    Tool: Bash
    Preconditions: manifest.toml exists
    Steps:
      1. Run `python3 -c "import tomllib; tomllib.load(open('manifest.toml', 'rb'))"` (or similar TOML validator)
      2. Assert exit code 0
      3. Assert file contains at least 5 categories
    Expected Result: Valid TOML, well-structured
    Failure Indicators: Parse error, missing categories
    Evidence: .sisyphus/evidence/task-3-manifest-toml-valid.txt

  Scenario: All listed paths exist on the real system
    Tool: Bash
    Preconditions: Running on Omarchy system
    Steps:
      1. Extract all paths from manifest.toml
      2. For each path, run `test -e <expanded_path>` or `test -d <expanded_path>`
      3. Report any paths that don't exist
    Expected Result: All paths exist (or are documented as "optional — may not exist on all installs")
    Failure Indicators: Path doesn't exist and isn't marked optional
    Evidence: .sisyphus/evidence/task-3-paths-verified.txt
  ```

  **Commit**: YES
  - Message: `docs: path manifest and default sync configuration`
  - Files: `docs/path-manifest.md`, `manifest.toml`
  - Pre-commit: —

---

- [ ] 4. TOML Manifest Parser + Validation + Path Resolution

  **What to do**:
  - Create `internal/manifest/` package
  - Parse `manifest.toml` using `BurntSushi/toml` (v1.6.0) into domain types
  - Support manifest structure:
    ```toml
    [categories.hyprland]
    enabled = true
    paths = [
      "~/.config/hypr/bindings.conf",
      "~/.config/hypr/input.conf",
      # ...
    ]
    exclude = ["~/.config/hypr/monitors.conf"]
    reload = "hyprctl reload"

    [categories.shell]
    enabled = true
    paths = ["~/.bashrc", "~/.zshrc", "~/.config/starship.toml"]
    ```
  - Resolve `~` to `$HOME`, respect `$XDG_CONFIG_HOME`
  - Expand glob patterns in paths (e.g., `~/.config/nvim/lua/plugins/*.lua`)
  - Validate: no duplicate paths across categories, no paths in exclusion list, all paths under $HOME
  - Filter by enabled categories
  - Support `exclude_patterns` for temp files: `*.swp`, `*.swo`, `*~`, `*.bak.*`, `*.tmp`
  - Return flat list of resolved absolute paths for the watcher
  - Detect and exclude symlinks that point to theme/distro targets
  - Table-driven tests: valid manifests, invalid manifests (bad TOML, missing fields, duplicate paths), glob expansion, XDG resolution

  **Must NOT do**:
  - Don't implement file watching (that's Task 9)
  - Don't implement git operations
  - Don't hardcode any paths

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Involves TOML parsing, glob expansion, XDG resolution, symlink detection — multiple concerns with edge cases
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with Tasks 5, 6, 7)
  - **Blocks**: Task 9 (watcher needs resolved paths)
  - **Blocked By**: Tasks 1, 2 (needs go.mod and domain types)

  **References**:

  **Pattern References**:
  - `manifest.toml` from Task 3 — the file this parser reads

  **External References**:
  - BurntSushi/toml v1.6.0: `https://github.com/BurntSushi/toml` — TOML parsing API
  - Go `filepath.Glob`: `https://pkg.go.dev/path/filepath#Glob` — native glob expansion

  **WHY Each Reference Matters**:
  - BurntSushi/toml is the recommended library (from Metis) — TOML 1.1 support, simplest API
  - filepath.Glob for expanding `*.lua` patterns in path specs

  **Acceptance Criteria**:

  - [ ] `go test ./internal/manifest/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Parse valid manifest with multiple categories
    Tool: Bash
    Preconditions: Test manifest file in testdata/
    Steps:
      1. Run test that parses a valid manifest with 3+ categories
      2. Assert each category has correct path count
      3. Assert disabled categories are filtered out
      4. Assert exclude patterns are applied
    Expected Result: Correct parsing, filtering, exclusion
    Failure Indicators: Wrong path count, disabled category included, excluded path present
    Evidence: .sisyphus/evidence/task-4-parse-valid.txt

  Scenario: Reject invalid manifest
    Tool: Bash
    Preconditions: Invalid test manifests in testdata/
    Steps:
      1. Test with malformed TOML — assert error
      2. Test with duplicate paths across categories — assert error
      3. Test with path outside $HOME — assert error
    Expected Result: Clear error messages for each invalid case
    Failure Indicators: Silently accepts invalid input
    Evidence: .sisyphus/evidence/task-4-reject-invalid.txt

  Scenario: XDG and glob resolution
    Tool: Bash
    Preconditions: Test with XDG_CONFIG_HOME set
    Steps:
      1. Set XDG_CONFIG_HOME to temp dir
      2. Create files matching a glob pattern in that dir
      3. Parse manifest with glob paths
      4. Assert resolved paths point to temp dir, not ~/.config/
      5. Assert glob expanded to correct files
    Expected Result: XDG respected, globs expanded correctly
    Failure Indicators: Hardcoded ~/.config/, glob not expanded
    Evidence: .sisyphus/evidence/task-4-xdg-glob.txt
  ```

  **Commit**: YES
  - Message: `feat: TOML manifest parser and validation`
  - Files: `internal/manifest/parser.go`, `internal/manifest/parser_test.go`, `internal/manifest/resolve.go`, `internal/manifest/testdata/`
  - Pre-commit: `go test ./...`

---

- [ ] 5. Git Operations Layer — CLI Wrapper

  **What to do**:
  - Create `internal/gitops/` package
  - Wrap `git` CLI commands via `os/exec`:
    - `Init(repoPath)` — `git init`
    - `Clone(url, path)` — `git clone <url> <path>`
    - `Add(repoPath, files)` — `git add <files>`
    - `Commit(repoPath, message)` — `git commit -m <message>`
    - `Push(repoPath)` — `git push origin main` with timeout (30s default)
    - `Pull(repoPath)` — `git pull origin main` (detect non-fast-forward)
    - `Status(repoPath)` — `git status --porcelain` parsed into structured output
    - `Diff(repoPath)` — `git diff` and `git diff --cached`
    - `Log(repoPath, n)` — `git log --oneline -n <n>`
    - `RemoteAdd(repoPath, url)` — `git remote add origin <url>`
    - `BranchCreate(repoPath, name)` — `git checkout -b <name>`
    - `BranchList(repoPath)` — `git branch --list`
    - `ConfigSet(repoPath, key, value)` — `git config <key> <value>` for user.name, user.email
  - Handle HTTPS auth: set `GIT_ASKPASS` or use credential helper with stored token
  - Handle errors: parse git stderr for known patterns (non-fast-forward, merge conflict, auth failure)
  - Add timeout wrapper for network operations (push, pull, clone)
  - Integration tests: create real git repos in `t.TempDir()`, test full init→commit→push→pull cycle between two repos
  - Test auth error handling: mock a bad credential scenario

  **Must NOT do**:
  - Don't use go-git library — shell out to git CLI only
  - Don't implement merge logic (that's Task 8)
  - Don't implement file staging from $HOME (that's Task 6)

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Many git operations, error parsing, auth handling, integration testing with real repos
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with Tasks 4, 6, 7)
  - **Blocks**: Tasks 8, 11, 12, 13, 14 (most features need git operations)
  - **Blocked By**: Tasks 1, 2

  **References**:

  **External References**:
  - Go `os/exec` package: `https://pkg.go.dev/os/exec` — for shelling out to git
  - Git credential helpers: `https://git-scm.com/docs/gitcredentials` — for HTTPS token auth

  **WHY Each Reference Matters**:
  - os/exec is the interface for all git operations — must handle stdin/stdout/stderr correctly
  - Credential helpers determine how HTTPS token auth works during push/pull/clone

  **Acceptance Criteria**:

  - [ ] `go test ./internal/gitops/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Full git lifecycle in temp dirs
    Tool: Bash
    Preconditions: git installed
    Steps:
      1. Create two temp dirs (repo-a as bare remote, repo-b as working copy)
      2. git init --bare repo-a
      3. Call Clone(repo-a, repo-b)
      4. Create a file in repo-b
      5. Call Add + Commit + Push from repo-b
      6. Clone repo-a to repo-c
      7. Verify repo-c has the committed file
    Expected Result: Full init→clone→commit→push→clone cycle works
    Failure Indicators: Any git operation fails, file missing in clone
    Evidence: .sisyphus/evidence/task-5-git-lifecycle.txt

  Scenario: Push rejection on non-fast-forward
    Tool: Bash
    Preconditions: Two clones of same bare repo
    Steps:
      1. Clone bare repo to repo-a and repo-b
      2. Commit different changes in repo-a and repo-b
      3. Push repo-a (succeeds)
      4. Push repo-b — assert returns non-fast-forward error
      5. Verify error is structured, not raw stderr
    Expected Result: Clean error type for push rejection
    Failure Indicators: Panic, unstructured error, silent failure
    Evidence: .sisyphus/evidence/task-5-push-rejection.txt

  Scenario: Timeout on unreachable remote
    Tool: Bash
    Preconditions: Git ops layer with timeout
    Steps:
      1. Set remote URL to unreachable address
      2. Call Push with 5s timeout
      3. Assert operation fails with timeout error within ~5s
    Expected Result: Timeout error, not hanging forever
    Failure Indicators: Hangs, no timeout, wrong error type
    Evidence: .sisyphus/evidence/task-5-timeout.txt
  ```

  **Commit**: YES
  - Message: `feat: git operations layer (CLI wrapper)`
  - Files: `internal/gitops/git.go`, `internal/gitops/git_test.go`, `internal/gitops/auth.go`
  - Pre-commit: `go test ./...`

---

- [ ] 6. File Sync Engine — Atomic Writes + Permissions

  **What to do**:
  - Create `internal/sync/` package
  - `StageFile(srcPath, repoPath)` — copy file from $HOME to sync repo, preserving relative path structure
  - `ApplyFile(repoPath, destPath)` — copy file from sync repo to $HOME using atomic write:
    1. Write to `<destPath>.omarchy-sync.tmp`
    2. `os.Chmod` to match original permissions (or 0644 default)
    3. `os.Rename` tmp to dest (atomic on same filesystem)
  - `StageAll(manifest, repoPath)` — stage all manifest paths that have changed
  - `ApplyAll(manifest, repoPath)` — apply all files from repo to $HOME
  - Content-hash tracking: maintain a map of `path → SHA-256` for files the daemon last wrote. Used by watcher (Task 9) to suppress loop.
  - Detect and skip symlinks: if a manifest path is a symlink, log warning and skip (don't follow into theme/distro files)
  - File size check: reject files > max size (1MB default) with warning
  - Handle missing dirs: create parent directories with 0755 before writing
  - Integration tests: copy files to/from temp dirs, verify content, permissions, atomic behavior (crash during write shouldn't corrupt target)

  **Must NOT do**:
  - Don't write directly to target path — ALWAYS use tmp + rename
  - Don't follow symlinks into theme/distro directories
  - Don't stage files matching exclude patterns (*.swp, etc.)

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Atomic writes, permission handling, content hashing, symlink detection — multiple filesystem concerns
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with Tasks 4, 5, 7)
  - **Blocks**: Tasks 9, 11, 12, 13, 14
  - **Blocked By**: Tasks 1, 2

  **References**:

  **External References**:
  - Go `os.Rename` atomicity: `https://pkg.go.dev/os#Rename` — atomic on same filesystem
  - Go `crypto/sha256`: `https://pkg.go.dev/crypto/sha256` — for content hashing

  **WHY Each Reference Matters**:
  - os.Rename guarantees atomicity on same filesystem — the core safety mechanism
  - SHA-256 for content-hash loop suppression (daemon ignores fsnotify for its own writes)

  **Acceptance Criteria**:

  - [ ] `go test ./internal/sync/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Atomic write safety
    Tool: Bash
    Preconditions: Temp dir as fake $HOME
    Steps:
      1. Create a config file at fake $HOME/config/test.conf with content "original"
      2. Call ApplyFile to write "updated" to that path
      3. Verify file content is "updated"
      4. Verify no .omarchy-sync.tmp file left behind
      5. Verify file permissions match original (or 0644 default)
    Expected Result: File updated atomically, no temp artifacts
    Failure Indicators: Temp file left behind, permissions wrong, content corrupt
    Evidence: .sisyphus/evidence/task-6-atomic-write.txt

  Scenario: Symlink detection and skip
    Tool: Bash
    Preconditions: Temp dir with a symlink
    Steps:
      1. Create a symlink at fake $HOME/config/mako/config → /some/theme/file
      2. Call StageFile on the symlink path
      3. Assert file was skipped with warning (not staged)
      4. Assert no error (graceful skip)
    Expected Result: Symlink skipped, warning logged, no error
    Failure Indicators: Symlink followed, file staged, error thrown
    Evidence: .sisyphus/evidence/task-6-symlink-skip.txt

  Scenario: Reject oversized file
    Tool: Bash
    Preconditions: Max size set to 1MB
    Steps:
      1. Create a 2MB file at fake $HOME/bin/large-binary
      2. Call StageFile on it
      3. Assert rejection with size error
    Expected Result: File rejected, clear error message with file size
    Failure Indicators: Large file staged, no size check
    Evidence: .sisyphus/evidence/task-6-oversize-reject.txt
  ```

  **Commit**: YES
  - Message: `feat: file sync engine with atomic writes`
  - Files: `internal/sync/stage.go`, `internal/sync/apply.go`, `internal/sync/hash.go`, `internal/sync/sync_test.go`
  - Pre-commit: `go test ./...`

---

- [ ] 7. Package List Capture + Diff

  **What to do**:
  - Create `internal/packages/` package
  - `CaptureExplicit()` — run `pacman -Qqe` and return sorted list of explicit packages
  - `CaptureAUR()` — run `pacman -Qqem` (foreign/AUR packages) and return sorted list
  - `CaptureFlatpak()` — run `flatpak list --app --columns=application` if flatpak is installed
  - `Diff(local, remote)` — compare two package lists, return added/removed
  - `InstallMissing(packages)` — run `omarchy-pkg-add <pkg>` for each missing official package, `omarchy-pkg-aur-add <pkg>` for AUR
  - Store package lists in repo as `packages/pacman-explicit.txt`, `packages/aur-explicit.txt`, `packages/flatpak.txt`
  - Merge strategy for packages: SET UNION. If machine A adds pkg-a and machine B adds pkg-b, result has both. Removals are per-machine only (never propagate).
  - Integration tests: use fixture files with captured `pacman -Qqe` output, test diff logic, test install command generation (don't actually install)

  **Must NOT do**:
  - Don't auto-remove packages — only additions propagate
  - Don't install packages without user confirmation during pull (add `--dry-run` flag)
  - Don't run actual installs in tests — verify generated command only

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Shell command wrapping, list diff logic, careful merge semantics
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with Tasks 4, 5, 6)
  - **Blocks**: Tasks 13, 14
  - **Blocked By**: Tasks 1, 2

  **References**:

  **External References**:
  - pacman query flags: `pacman -Qqe` (explicit), `pacman -Qqem` (foreign/AUR)
  - `omarchy-pkg-add` / `omarchy-pkg-aur-add` — Omarchy package install commands

  **WHY Each Reference Matters**:
  - `-Qqe` vs `-Qqem` distinguishes official vs AUR packages — critical for install routing
  - omarchy-pkg-add is the sanctioned install path (not raw pacman -S)

  **Acceptance Criteria**:

  - [ ] `go test ./internal/packages/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Package list diff detects additions
    Tool: Bash
    Preconditions: Fixture files with known package lists
    Steps:
      1. Local list: ["base", "git", "neovim"]
      2. Remote list: ["base", "git", "neovim", "ripgrep", "fd"]
      3. Call Diff(local, remote)
      4. Assert missing = ["fd", "ripgrep"] (sorted)
      5. Assert removed = [] (removals never flagged for install)
    Expected Result: Correct diff with additions only
    Failure Indicators: Wrong diff, removals flagged
    Evidence: .sisyphus/evidence/task-7-diff-additions.txt

  Scenario: Set-union merge
    Tool: Bash
    Preconditions: Two divergent package lists
    Steps:
      1. Base: ["git", "neovim"]
      2. Machine A adds "ripgrep": ["git", "neovim", "ripgrep"]
      3. Machine B adds "fd": ["fd", "git", "neovim"]
      4. Merge both lists
      5. Assert result: ["fd", "git", "neovim", "ripgrep"]
    Expected Result: Union of all packages, duplicates removed, sorted
    Failure Indicators: Missing package, duplicates, wrong order
    Evidence: .sisyphus/evidence/task-7-set-union.txt
  ```

  **Commit**: YES
  - Message: `feat: package list capture and diff`
  - Files: `internal/packages/capture.go`, `internal/packages/diff.go`, `internal/packages/install.go`, `internal/packages/packages_test.go`, `internal/packages/testdata/`
  - Pre-commit: `go test ./...`

---

- [ ] 8. 3-Way Merge Engine + Conflict Branch

  **What to do**:
  - Create `internal/merge/` package
  - `Pull(repoPath)` — fetch + attempt merge:
    1. `git fetch origin main`
    2. Check if diverged: `git rev-list --count HEAD..origin/main` and `git rev-list --count origin/main..HEAD`
    3. If no divergence or fast-forward: `git merge origin/main` (trivial)
    4. If diverged: `git merge origin/main` (3-way merge)
    5. If merge succeeds: done
    6. If merge fails (conflict): save conflicted state to conflict branch
  - `HandleConflict(repoPath, conflictFiles)`:
    1. `git checkout -b conflicts/<timestamp>`
    2. `git add .` (add conflict markers)
    3. `git commit -m "conflict: <files> at <timestamp>"`
    4. `git checkout main`
    5. `git merge --abort` (or `git reset --hard HEAD`)
    6. `git merge -X ours origin/main` (take local version, save theirs to branch)
    7. Return `ConflictInfo` with branch name, affected files
  - `ListConflicts(repoPath)` — list all `conflicts/*` branches
  - `ResolveConflict(repoPath, branch, strategy)` — accept ours or theirs for a conflict branch
  - Retry push after merge: if push fails (non-FF), pull+merge, push again. Max 3 retries with backoff.
  - Integration tests: create two repos that diverge on same file, test merge success + conflict handling

  **Must NOT do**:
  - Don't silently pick a winner on conflict — always create conflict branch
  - Don't delete conflict branches automatically
  - Don't use go-git — shell to git CLI only

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Complex git merge workflows, conflict resolution, branch management — core sync reliability
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with Tasks 9, 10, 11)
  - **Blocks**: Task 12 (daemon needs merge engine)
  - **Blocked By**: Task 5 (needs git operations layer)

  **References**:

  **Pattern References**:
  - `internal/gitops/git.go` from Task 5 — uses this layer for git commands

  **External References**:
  - Git merge strategies: `https://git-scm.com/docs/git-merge` — `-X ours` strategy for conflict fallback
  - Git rev-list: `https://git-scm.com/docs/git-rev-list` — for divergence detection

  **WHY Each Reference Matters**:
  - The `-X ours` strategy is the fallback after saving rejected content to conflict branch — takes local without losing theirs
  - rev-list detects divergence to decide whether 3-way merge is needed

  **Acceptance Criteria**:

  - [ ] `go test ./internal/merge/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Clean 3-way merge succeeds
    Tool: Bash
    Preconditions: Two repos diverged on DIFFERENT files
    Steps:
      1. Create bare remote, clone to repo-a and repo-b
      2. In repo-a: modify file-a.conf, commit, push
      3. In repo-b: modify file-b.conf, commit
      4. Call Pull(repo-b)
      5. Assert merge succeeded (no conflict)
      6. Assert repo-b has both changes
      7. Call Push(repo-b)
    Expected Result: 3-way merge succeeds, both changes present
    Failure Indicators: Merge failure on non-conflicting files
    Evidence: .sisyphus/evidence/task-8-clean-merge.txt

  Scenario: Conflict creates branch and preserves both versions
    Tool: Bash
    Preconditions: Two repos diverged on SAME file
    Steps:
      1. Create bare remote, clone to repo-a and repo-b
      2. Both modify same file with different content, commit
      3. Push repo-a
      4. Call Pull(repo-b) — expect conflict
      5. Assert a `conflicts/<timestamp>` branch exists in repo-b
      6. Checkout conflict branch, verify it contains "their" version
      7. Assert main branch has "our" version (local wins as fallback)
    Expected Result: Conflict branch created, local version wins on main, theirs preserved on branch
    Failure Indicators: No conflict branch, data loss, merge markers in main
    Evidence: .sisyphus/evidence/task-8-conflict-branch.txt

  Scenario: Push retry after non-fast-forward
    Tool: Bash
    Preconditions: Two repos, one pushes while other has pending push
    Steps:
      1. repo-a pushes first (succeeds)
      2. repo-b attempts push (fails: non-FF)
      3. Retry logic pulls, merges, pushes again
      4. Assert second push succeeds
    Expected Result: Automatic retry succeeds after merge
    Failure Indicators: Gives up without retrying, infinite retry
    Evidence: .sisyphus/evidence/task-8-push-retry.txt
  ```

  **Commit**: YES
  - Message: `feat: 3-way merge engine with conflict branch`
  - Files: `internal/merge/merge.go`, `internal/merge/conflict.go`, `internal/merge/merge_test.go`
  - Pre-commit: `go test ./...`

---

- [ ] 9. fsnotify Watcher + Debounce + Loop Suppression

  **What to do**:
  - Create `internal/watcher/` package
  - `NewWatcher(manifest, hashTracker)` — create watcher for all resolved manifest paths
  - Recursive directory watching: `filepath.Walk` all manifest directories, add each subdir to fsnotify
  - Watch for `CREATE`, `WRITE`, `RENAME`, `REMOVE` events (editors use RENAME+CREATE for atomic save)
  - Dynamic directory watching: on `CREATE` event for a directory, add it to watcher
  - Debounce: collect events for 500ms, then emit a single batch of changed paths
  - Loop suppression: before emitting, check each path against hash tracker (from Task 6). If hash matches last-written hash, suppress.
  - Temp file filtering: ignore events for paths matching `*.swp`, `*.swo`, `*~`, `*.bak.*`, `*.tmp`, `.git/`
  - Manifest filtering: ignore events for paths not in manifest (handles events from sibling files in watched dirs)
  - Output: channel of `[]ChangedPath` (batched after debounce)
  - Integration tests:
    - Create file, verify event emitted after debounce
    - Modify file via rename (simulating vim), verify single event
    - Write file with matching hash (simulating daemon write), verify event suppressed
    - Create temp file (.swp), verify event filtered

  **Must NOT do**:
  - Don't implement git staging (that's the daemon's job in Task 12)
  - Don't follow symlinks
  - Don't watch `~/.local/share/omarchy/` or `~/.config/omarchy/current/theme/`

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: fsnotify edge cases (recursive, atomic save, debounce, loop suppression) are the trickiest part of the daemon
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with Tasks 8, 10, 11)
  - **Blocks**: Task 12 (daemon needs watcher)
  - **Blocked By**: Tasks 4 (manifest for path resolution), 6 (hash tracker for loop suppression)

  **References**:

  **Pattern References**:
  - `internal/manifest/` from Task 4 — provides resolved paths to watch
  - `internal/sync/hash.go` from Task 6 — hash tracker for loop suppression

  **External References**:
  - fsnotify v1.9.0: `https://github.com/fsnotify/fsnotify` — file watching API
  - Go `filepath.Walk`: `https://pkg.go.dev/path/filepath#Walk` — for recursive dir discovery

  **WHY Each Reference Matters**:
  - fsnotify doesn't support recursive watching — must manually walk and add subdirs
  - Understanding fsnotify event types is critical for handling editor atomic saves

  **Acceptance Criteria**:

  - [ ] `go test ./internal/watcher/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Detect file edit with debounce
    Tool: Bash
    Preconditions: Watcher running on temp dir
    Steps:
      1. Start watcher on temp dir
      2. Write "content1" to watched file
      3. Immediately write "content2" to same file (within 500ms)
      4. Wait 600ms for debounce
      5. Assert exactly ONE batch emitted containing the file
    Expected Result: Debounced to single event despite two rapid writes
    Failure Indicators: Two events emitted, no event, wrong file path
    Evidence: .sisyphus/evidence/task-9-debounce.txt

  Scenario: Editor atomic save (rename pattern)
    Tool: Bash
    Preconditions: Watcher running on temp dir
    Steps:
      1. Create original file "config.conf"
      2. Write new content to "config.conf.tmp"
      3. Rename "config.conf.tmp" to "config.conf" (simulating vim atomic save)
      4. Wait for debounce
      5. Assert event emitted for "config.conf"
    Expected Result: RENAME detected as modification of config.conf
    Failure Indicators: No event, event for wrong file, event for .tmp file
    Evidence: .sisyphus/evidence/task-9-atomic-save.txt

  Scenario: Loop suppression (daemon's own write)
    Tool: Bash
    Preconditions: Watcher with hash tracker
    Steps:
      1. Register hash for "config.conf" with content "synced-content"
      2. Write "synced-content" to watched file (simulating daemon apply)
      3. Wait for debounce
      4. Assert NO event emitted (hash matched, suppressed)
    Expected Result: Event suppressed, no false positive
    Failure Indicators: Event emitted for daemon's own write
    Evidence: .sisyphus/evidence/task-9-loop-suppression.txt

  Scenario: Temp file filtered
    Tool: Bash
    Preconditions: Watcher running
    Steps:
      1. Create "config.conf.swp" in watched dir
      2. Wait for debounce
      3. Assert NO event emitted for .swp file
    Expected Result: Temp file ignored
    Failure Indicators: Event emitted for .swp file
    Evidence: .sisyphus/evidence/task-9-temp-filter.txt
  ```

  **Commit**: YES
  - Message: `feat: fsnotify watcher with debounce and loop suppression`
  - Files: `internal/watcher/watcher.go`, `internal/watcher/debounce.go`, `internal/watcher/filter.go`, `internal/watcher/watcher_test.go`
  - Pre-commit: `go test ./...`

---

- [ ] 10. Config Reload Dispatcher

  **What to do**:
  - Create `internal/reload/` package
  - `ReloadForPaths(changedPaths)` — given a list of changed config paths, determine which components need reloading and execute the commands
  - Map paths to components:
    - `~/.config/hypr/*.conf` → Hyprland (`hyprctl reload`)
    - `~/.config/waybar/*` → Waybar (`pkill -x waybar; sleep 0.5; uwsm-app -- waybar &`)
    - `~/.config/mako/*` → Mako (`makoctl reload`)
    - `~/.config/kitty/*` → Kitty (`killall -SIGUSR1 kitty`)
    - `~/.config/ghostty/*` → Ghostty (`killall -SIGUSR2 ghostty`)
    - `~/.config/alacritty/*` → Alacritty (`touch <changed-file>` — it watches mtime)
    - `~/.config/tmux/*` → Tmux (`tmux source-file ~/.config/tmux/tmux.conf` — if tmux is running)
    - `~/.config/walker/*` → Walker (`systemctl --user restart elephant.service`)
    - `~/.config/hypr/hypridle.conf` → Hypridle (`pkill -x hypridle; sleep 0.5; uwsm-app -- hypridle &`)
    - `~/.config/hypr/hyprsunset.conf` → Hyprsunset (`pkill -x hyprsunset; sleep 0.5; uwsm-app -- hyprsunset &`)
    - `~/.config/btop/*` → btop (`pkill -SIGUSR2 btop`)
    - Anything else → no reload needed (shell configs take effect on next shell session)
  - Deduplicate: if 3 hypr files changed, reload Hyprland ONCE
  - Execute reloads in order: Hyprland first (it's the compositor), then others
  - Handle gracefully: if a component isn't running (e.g., no tmux session), skip silently
  - Log each reload command executed
  - Also call `omarchy-hook post-sync <changed-paths>` after all reloads (user extensibility)

  **Must NOT do**:
  - Don't call `omarchy-refresh-*` — those reset to defaults
  - Don't block on reload commands that background processes (&)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Path matching, command execution, process management — straightforward but needs to handle many components
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with Tasks 8, 9, 11)
  - **Blocks**: Tasks 12, 14
  - **Blocked By**: Task 2 (needs component definitions)

  **References**:

  **Pattern References**:
  - `internal/domain/types.go` from Task 2 — component definitions and reload commands

  **WHY Each Reference Matters**:
  - Component→reload mapping defined in domain types is the source of truth for this dispatcher

  **Acceptance Criteria**:

  - [ ] `go test ./internal/reload/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Correct reload commands for changed paths
    Tool: Bash
    Preconditions: Reload dispatcher built
    Steps:
      1. Input: changed paths = ["~/.config/hypr/bindings.conf", "~/.config/hypr/input.conf", "~/.config/waybar/config.jsonc"]
      2. Assert Hyprland reload called ONCE (not twice despite 2 hypr files)
      3. Assert Waybar restart called ONCE
      4. Assert no other reloads called
    Expected Result: Deduplicated, correct commands per component
    Failure Indicators: Duplicate reloads, wrong commands, missing component
    Evidence: .sisyphus/evidence/task-10-reload-dispatch.txt

  Scenario: Graceful skip when component not running
    Tool: Bash
    Preconditions: Tmux not running
    Steps:
      1. Input: changed paths = ["~/.config/tmux/tmux.conf"]
      2. Call reload dispatcher
      3. Assert no error (graceful skip)
      4. Assert log mentions "tmux not running, skipping reload"
    Expected Result: No error, informative log
    Failure Indicators: Error thrown, panic
    Evidence: .sisyphus/evidence/task-10-graceful-skip.txt
  ```

  **Commit**: YES
  - Message: `feat: config reload dispatcher`
  - Files: `internal/reload/reload.go`, `internal/reload/reload_test.go`
  - Pre-commit: `go test ./...`

---

- [ ] 11. omarchy-update Handler + Post-Update Hook

  **What to do**:
  - Create `internal/update/` package
  - Install a hook at `~/.config/omarchy/hooks/post-update` that signals the daemon
  - Hook script: simple bash script that writes a signal file or sends SIGUSR1 to daemon PID
  - Daemon handler on receiving update signal:
    1. Pause the watcher (stop processing new events)
    2. Wait a short delay (2s) for update to finish writing files
    3. For each manifest path: check if content differs from repo version
    4. If yes: file was reset by omarchy-refresh. Re-apply synced version from repo using atomic write.
    5. Trigger appropriate reload commands for re-applied files
    6. Resume the watcher
  - Also handle the case where daemon starts AFTER an update occurred (check repo vs $HOME on startup)
  - Integration tests: simulate update by writing defaults to config files, verify daemon re-applies synced versions

  **Must NOT do**:
  - Don't push the reset files to remote (they're defaults, not user intent)
  - Don't call `omarchy-refresh-config` from the daemon

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Hook installation, signal handling, file comparison, re-apply logic
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with Tasks 8, 9, 10)
  - **Blocks**: Task 15 (systemd service needs to know about update handling)
  - **Blocked By**: Tasks 5 (git ops for repo comparison), 6 (sync engine for re-apply)

  **References**:

  **Pattern References**:
  - `~/.config/omarchy/hooks/` — existing hook directory structure (samples: battery-low, font-set, post-update, theme-set)
  - `internal/sync/apply.go` from Task 6 — for re-applying synced files
  - `internal/gitops/` from Task 5 — for comparing repo vs local

  **WHY Each Reference Matters**:
  - post-update.sample already exists in hooks/ — we're creating the real `post-update` hook
  - The re-apply logic uses the same atomic write path as normal sync applies

  **Acceptance Criteria**:

  - [ ] `go test ./internal/update/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Daemon re-applies after simulated update
    Tool: Bash
    Preconditions: Daemon running with synced config in repo
    Steps:
      1. Sync repo has "custom content" for ~/.config/hypr/bindings.conf
      2. Overwrite bindings.conf with "default content" (simulating omarchy-refresh)
      3. Send update signal to daemon (or write signal file)
      4. Wait for daemon to process
      5. Read bindings.conf — assert content is "custom content" (re-applied)
    Expected Result: Synced version restored after update reset
    Failure Indicators: File still has default content, daemon pushed defaults
    Evidence: .sisyphus/evidence/task-11-re-apply-after-update.txt

  Scenario: Reset files NOT pushed to remote
    Tool: Bash
    Preconditions: Daemon running, remote repo exists
    Steps:
      1. Overwrite config file with default (simulating refresh)
      2. Send update signal
      3. Wait for daemon to process
      4. Check git log of remote — assert no commit with default content
    Expected Result: No outbound push of default/reset content
    Failure Indicators: Commit with reset content appears in remote
    Evidence: .sisyphus/evidence/task-11-no-push-defaults.txt
  ```

  **Commit**: YES
  - Message: `feat: omarchy-update handler with post-update hook`
  - Files: `internal/update/handler.go`, `internal/update/hook.sh`, `internal/update/handler_test.go`
  - Pre-commit: `go test ./...`

---

- [ ] 12. Daemon State Machine — Outbound + Inbound Flows

  **What to do**:
  - Create `internal/daemon/` package
  - Orchestrate all components into two flows:
  - **Outbound flow** (local change → remote):
    1. Watcher (Task 9) emits batch of changed paths
    2. Sync engine (Task 6) stages files to repo
    3. Git ops (Task 5) commits with auto-generated message: `sync: <component> changes from <hostname>`
    4. Git ops pushes to remote
    5. If push fails (non-FF): merge engine (Task 8) pulls and merges, then retries push
    6. If conflict: notify user (notify-send + log)
  - **Inbound flow** (remote change → local):
    1. Poll remote on interval (configurable, default 5 min) via `git fetch` + check divergence
    2. If diverged: merge engine (Task 8) pulls and merges
    3. Sync engine (Task 6) applies changed files to $HOME (atomic writes)
    4. Reload dispatcher (Task 10) reloads affected components
    5. Run `omarchy-hook post-sync <changed-files>`
  - **Lockfile**: acquire lockfile at `~/.local/share/omarchy-sync/lock` on startup. CLI commands also acquire.
  - **Signal handling**: SIGTERM/SIGINT for graceful shutdown (finish current operation, release lock). SIGUSR1 for update handler (Task 11).
  - **Startup**: on daemon start, do an initial pull+apply to catch up with remote changes
  - **Logging**: structured logging to stderr (journald captures it from systemd)
  - Integration tests: full outbound+inbound cycle between two fake $HOME setups

  **Must NOT do**:
  - Don't implement CLI commands (that's Task 13)
  - Don't implement systemd integration (that's Task 15)
  - Don't block the outbound flow for inbound polling (use goroutines)

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Orchestrating 5+ packages, goroutine coordination, signal handling, state management — highest complexity task
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 4 (with Tasks 13, 14)
  - **Blocks**: Tasks 15, 16
  - **Blocked By**: Tasks 5, 6, 8, 9, 10

  **References**:

  **Pattern References**:
  - `internal/gitops/` from Task 5
  - `internal/sync/` from Task 6
  - `internal/merge/` from Task 8
  - `internal/watcher/` from Task 9
  - `internal/reload/` from Task 10
  - `internal/update/` from Task 11

  **WHY Each Reference Matters**:
  - The daemon is the glue — it imports and orchestrates all other packages

  **Acceptance Criteria**:

  - [ ] `go test ./internal/daemon/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Full outbound cycle — edit file, verify push
    Tool: Bash (with tmux for daemon)
    Preconditions: Daemon running with real git repos in temp dirs
    Steps:
      1. Start daemon with fake $HOME and local bare remote
      2. Modify a watched config file
      3. Wait for debounce (500ms) + commit + push
      4. Check bare remote git log — assert commit exists
      5. Check commit message contains hostname
    Expected Result: File change detected, committed, pushed to remote
    Failure Indicators: No commit, push failed, wrong message
    Evidence: .sisyphus/evidence/task-12-outbound-cycle.txt

  Scenario: Full inbound cycle — remote change applied locally
    Tool: Bash
    Preconditions: Daemon running, second clone exists
    Steps:
      1. In second clone: modify file, commit, push
      2. Wait for daemon's poll interval (or trigger manual pull)
      3. Check fake $HOME — assert file has remote's content
      4. Verify file was written atomically (no .tmp artifacts)
    Expected Result: Remote change pulled, applied, and live on local machine
    Failure Indicators: File not updated, stale content, temp file left
    Evidence: .sisyphus/evidence/task-12-inbound-cycle.txt

  Scenario: Lockfile prevents concurrent operations
    Tool: Bash
    Preconditions: Daemon running (lock held)
    Steps:
      1. Start daemon (acquires lock)
      2. Try to start second daemon instance
      3. Assert second instance fails with "lock held" error
      4. Stop first daemon
      5. Assert lock file released
    Expected Result: Second instance rejected, clean error message
    Failure Indicators: Two daemons run simultaneously, no error
    Evidence: .sisyphus/evidence/task-12-lockfile.txt

  Scenario: Graceful shutdown on SIGTERM
    Tool: Bash (with tmux)
    Preconditions: Daemon running
    Steps:
      1. Start daemon
      2. Trigger a file change
      3. Send SIGTERM during processing
      4. Assert daemon finishes current operation
      5. Assert lock file released
      6. Assert exit code 0
    Expected Result: Clean shutdown after current op, lock released
    Failure Indicators: Abrupt exit, lock not released, data corruption
    Evidence: .sisyphus/evidence/task-12-graceful-shutdown.txt
  ```

  **Commit**: YES
  - Message: `feat: daemon state machine`
  - Files: `internal/daemon/daemon.go`, `internal/daemon/outbound.go`, `internal/daemon/inbound.go`, `internal/daemon/daemon_test.go`
  - Pre-commit: `go test ./...`

---

- [ ] 13. CLI Commands — init, push, pull, status, diff, config, rm

  **What to do**:
  - Implement all `cmd/` subcommands:
  - `omarchy-sync init <repo-url>`:
    1. Create `~/.local/share/omarchy-sync/` data dir
    2. Store config (remote URL, auth token) in `~/.config/omarchy-sync/config.toml`
    3. Clone repo (or init + remote add if new)
    4. Apply all files from repo to $HOME
    5. Install missing packages
    6. Reload all components
    7. Enable systemd service
  - `omarchy-sync push`: acquire lock, stage all changed files, commit, push
  - `omarchy-sync pull`: acquire lock, fetch, merge, apply, reload
  - `omarchy-sync status`: show sync state — last sync, pending changes, conflicts, daemon running
  - `omarchy-sync diff`: show diff between $HOME and repo (what would be pushed)
  - `omarchy-sync config`: show/edit sync configuration
  - `omarchy-sync rm <path>`: explicitly remove a file from sync (git rm + commit + push)
  - `omarchy-sync daemon`: start the daemon in foreground (systemd calls this)
  - All commands acquire lockfile before operating (error if daemon holds it, with `--force` override)
  - Integration tests: full CLI invocations with real git repos

  **Must NOT do**:
  - Don't implement daemon logic (that's Task 12, called via `daemon` subcommand)
  - Don't implement interactive prompts — this is automation-first

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Many CLI commands with shared patterns, integrates multiple packages
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 4 (with Tasks 12, 14)
  - **Blocks**: Task 16
  - **Blocked By**: Tasks 5, 6, 7

  **References**:

  **Pattern References**:
  - `cmd/root.go` from Task 1 — command structure
  - `internal/gitops/` from Task 5 — git operations
  - `internal/sync/` from Task 6 — file operations
  - `internal/packages/` from Task 7 — package sync

  **Acceptance Criteria**:

  - [ ] `go test ./cmd/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: omarchy-sync status shows correct state
    Tool: Bash
    Preconditions: Initialized repo with some synced files
    Steps:
      1. Run `omarchy-sync status`
      2. Assert output shows "Last sync: <timestamp>"
      3. Modify a watched file
      4. Run `omarchy-sync status` again
      5. Assert output shows the modified file as "pending"
    Expected Result: Status accurately reflects sync state
    Failure Indicators: Wrong state, crash, missing info
    Evidence: .sisyphus/evidence/task-13-status.txt

  Scenario: omarchy-sync push stages and pushes changes
    Tool: Bash
    Preconditions: Initialized repo, local file modified
    Steps:
      1. Modify a watched config file
      2. Run `omarchy-sync push`
      3. Assert exit code 0
      4. Check remote git log — assert commit with the change
    Expected Result: Changes staged, committed, pushed
    Failure Indicators: Push failed, file not in commit
    Evidence: .sisyphus/evidence/task-13-push.txt

  Scenario: omarchy-sync rm removes file from sync
    Tool: Bash
    Preconditions: File synced in repo
    Steps:
      1. Run `omarchy-sync rm ~/.config/hypr/envs.conf`
      2. Assert exit code 0
      3. Assert file is git-rm'd from repo
      4. Assert file still exists on local disk (only removed from sync, not deleted)
    Expected Result: File removed from repo but preserved locally
    Failure Indicators: Local file deleted, file still in repo
    Evidence: .sisyphus/evidence/task-13-rm.txt
  ```

  **Commit**: YES
  - Message: `feat: CLI commands`
  - Files: `cmd/init.go`, `cmd/push.go`, `cmd/pull.go`, `cmd/status.go`, `cmd/diff.go`, `cmd/config.go`, `cmd/rm.go`, `cmd/daemon.go`
  - Pre-commit: `go test ./...`

---

- [ ] 14. Bootstrap Flow — Clone, Apply, Install, Reload

  **What to do**:
  - Create `internal/bootstrap/` package
  - `Bootstrap(repoURL, token)` — full fresh-install flow:
    1. Create data dir `~/.local/share/omarchy-sync/`
    2. Write config with remote URL + auth token to `~/.config/omarchy-sync/config.toml`
    3. Clone repo to `~/.local/share/omarchy-sync/repo/`
    4. Parse manifest from repo
    5. Apply ALL config files from repo to $HOME (atomic writes)
    6. Install missing packages: diff repo's package lists vs local, install missing with `omarchy-pkg-add` / `omarchy-pkg-aur-add`
    7. Reload ALL components (Hyprland, Waybar, terminals, etc.)
    8. Install post-update hook at `~/.config/omarchy/hooks/post-update`
    9. Install systemd service and enable it
    10. Start daemon
  - Handle conflicts with existing files: if $HOME file differs from repo AND from Omarchy defaults, warn user and take repo version (repo is canonical)
  - Handle missing components: if a reload target isn't installed (e.g., kitty not installed), skip
  - Progress reporting: print each step as it completes (for CLI UX)
  - Integration test: full bootstrap in temp dir with fake $HOME

  **Must NOT do**:
  - Don't auto-remove packages not in the list
  - Don't apply theme files (even if they're in the repo somehow)

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Orchestrates the entire first-run experience — many steps, error handling, progress reporting
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 4 (with Tasks 12, 13)
  - **Blocks**: Task 16
  - **Blocked By**: Tasks 5, 6, 7, 10

  **References**:

  **Pattern References**:
  - All internal packages from Tasks 4-10

  **Acceptance Criteria**:

  - [ ] `go test ./internal/bootstrap/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Full bootstrap from empty $HOME
    Tool: Bash
    Preconditions: Bare remote repo with synced configs + package lists
    Steps:
      1. Create empty fake $HOME with basic directory structure
      2. Run bootstrap with remote URL
      3. Assert all config files from repo exist in fake $HOME
      4. Assert file contents match repo
      5. Assert package install commands were generated (don't actually install in test)
      6. Assert post-update hook installed at ~/.config/omarchy/hooks/post-update
    Expected Result: Complete $HOME setup from repo
    Failure Indicators: Missing files, wrong content, hook not installed
    Evidence: .sisyphus/evidence/task-14-full-bootstrap.txt

  Scenario: Bootstrap with existing configs (non-default)
    Tool: Bash
    Preconditions: $HOME has user-modified configs that differ from both repo and defaults
    Steps:
      1. Create fake $HOME with custom bindings.conf
      2. Run bootstrap with repo that has DIFFERENT bindings.conf
      3. Assert repo version wins (canonical state)
      4. Assert warning was logged about overwriting existing file
    Expected Result: Repo content applied, user warned
    Failure Indicators: Existing content preserved (should be overwritten), no warning
    Evidence: .sisyphus/evidence/task-14-overwrite-existing.txt
  ```

  **Commit**: YES
  - Message: `feat: bootstrap flow for fresh installs`
  - Files: `internal/bootstrap/bootstrap.go`, `internal/bootstrap/bootstrap_test.go`
  - Pre-commit: `go test ./...`

---

- [ ] 15. Systemd Service + sd_notify + Hook Integration

  **What to do**:
  - Create `omarchy-sync.service` systemd user unit:
    ```ini
    [Unit]
    Description=Omarchy Sync Daemon
    After=network-online.target graphical-session.target
    Wants=network-online.target

    [Service]
    Type=notify
    ExecStart=%h/.local/bin/omarchy-sync daemon
    Restart=on-failure
    RestartSec=10
    WatchdogSec=120

    [Install]
    WantedBy=graphical-session.target
    ```
  - Integrate `coreos/go-systemd/v22` for `sd_notify`:
    - Send `READY=1` after initial pull+apply completes (daemon ready)
    - Send `WATCHDOG=1` on regular intervals (health check)
    - Send `STOPPING=1` on SIGTERM
  - Create `internal/service/` package for sd_notify wrapper
  - Add install/uninstall commands: `omarchy-sync service install` copies .service file, `systemctl --user daemon-reload && systemctl --user enable omarchy-sync`
  - Ensure omarchy-hook integration: after inbound sync applies, run `omarchy-hook post-sync`
  - Integration test: verify service file syntax (systemd-analyze verify if available), verify sd_notify calls in mock

  **Must NOT do**:
  - Don't run as a system service — user service only
  - Don't require root/sudo for any operation

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Systemd service configuration, sd_notify integration, hook management
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 5 (with Task 16)
  - **Blocks**: None
  - **Blocked By**: Tasks 12, 11

  **References**:

  **Pattern References**:
  - Existing omarchy systemd services: `WantedBy=graphical-session.target` pattern

  **External References**:
  - coreos/go-systemd v22: `https://github.com/coreos/go-systemd` — sd_notify Go API
  - systemd user services: `https://wiki.archlinux.org/title/Systemd/User` — Arch wiki on user services

  **WHY Each Reference Matters**:
  - go-systemd provides the sd_notify protocol — required for Type=notify service
  - The Arch wiki documents the graphical-session.target pattern Omarchy follows

  **Acceptance Criteria**:

  - [ ] `go test ./internal/service/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Service file is valid
    Tool: Bash
    Preconditions: Service file exists
    Steps:
      1. Run `systemd-analyze --user verify omarchy-sync.service` (if available)
      2. Alternatively, check required fields: [Unit], [Service] Type=notify, ExecStart, [Install] WantedBy
      3. Assert no syntax errors
    Expected Result: Valid systemd service definition
    Failure Indicators: Parse error, missing required fields
    Evidence: .sisyphus/evidence/task-15-service-valid.txt

  Scenario: Service install and enable
    Tool: Bash
    Preconditions: Binary built, service file exists
    Steps:
      1. Run `omarchy-sync service install`
      2. Assert service file copied to ~/.config/systemd/user/
      3. Assert `systemctl --user is-enabled omarchy-sync` returns "enabled"
    Expected Result: Service installed and enabled
    Failure Indicators: File not copied, not enabled
    Evidence: .sisyphus/evidence/task-15-service-install.txt
  ```

  **Commit**: YES
  - Message: `feat: systemd service with sd_notify and hook integration`
  - Files: `omarchy-sync.service`, `internal/service/notify.go`, `internal/service/install.go`, `internal/service/service_test.go`
  - Pre-commit: `go test ./...`

---

- [ ] 16. End-to-End Integration Tests

  **What to do**:
  - Create `e2e/` package with comprehensive integration tests
  - Test helper: `SetupTestEnv()` creates:
    - Two fake $HOME dirs (machine-a, machine-b) with full directory structure
    - One bare git remote
    - Pre-populated manifest.toml
    - Sample config files in both $HOME dirs
  - **Test: Full sync cycle**
    1. Init machine-a with remote → pushes config
    2. Init machine-b with same remote → pulls config from machine-a
    3. Modify config on machine-a → push → pull on machine-b → verify content matches
  - **Test: Conflict resolution**
    1. Both machines modify same file
    2. machine-a pushes first
    3. machine-b pulls → conflict detected → conflict branch created → local version preserved on main
  - **Test: Package list sync**
    1. machine-a has packages ["git", "neovim"]
    2. machine-b has packages ["git", "ripgrep"]
    3. After sync, both should have the union: ["git", "neovim", "ripgrep"]
  - **Test: omarchy-update recovery**
    1. machine-a has synced config
    2. Simulate omarchy-refresh by overwriting with defaults
    3. Trigger update handler
    4. Verify synced version re-applied
  - **Test: Large file rejection**
    1. Create 2MB file in ~/.local/bin/
    2. Attempt sync → assert rejection with size error
  - All tests use `t.TempDir()` and real git — no mocks

  **Must NOT do**:
  - Don't mock filesystem or git — test the real thing
  - Don't require network access (use bare local git repos)

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Complex multi-machine simulation, many scenarios, real filesystem+git operations
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 5 (with Task 15)
  - **Blocks**: None
  - **Blocked By**: Tasks 12, 13, 14 (needs all features implemented)

  **References**:

  **Pattern References**:
  - All `internal/` packages — e2e tests exercise the entire stack

  **Acceptance Criteria**:

  - [ ] `go test ./e2e/...` passes

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Two-machine full sync cycle
    Tool: Bash
    Preconditions: e2e test infrastructure built
    Steps:
      1. Run `go test ./e2e/ -run TestFullSyncCycle -v`
      2. Assert test passes
      3. Verify test log shows: init-a, push-a, init-b (pull), modify-a, push-a, pull-b, verify-b
    Expected Result: Full two-machine sync cycle passes
    Failure Indicators: Test failure, timeout, data mismatch
    Evidence: .sisyphus/evidence/task-16-full-sync.txt

  Scenario: All e2e tests pass
    Tool: Bash
    Preconditions: All implementation tasks complete
    Steps:
      1. Run `go test ./e2e/ -v -count=1`
      2. Assert all tests pass
      3. Assert no race conditions: `go test ./e2e/ -race`
    Expected Result: All e2e tests pass, no races
    Failure Indicators: Any test failure, race detected
    Evidence: .sisyphus/evidence/task-16-all-e2e.txt
  ```

  **Commit**: YES
  - Message: `feat: end-to-end integration tests`
  - Files: `e2e/helpers_test.go`, `e2e/sync_cycle_test.go`, `e2e/conflict_test.go`, `e2e/packages_test.go`, `e2e/update_recovery_test.go`
  - Pre-commit: `go test ./...`

---

## Final Verification Wave (MANDATORY — after ALL implementation tasks)

> 4 review agents run in PARALLEL. ALL must APPROVE. Present consolidated results to user and get explicit "okay" before completing.

- [ ] F1. **Plan Compliance Audit** — `oracle`
  Read the plan end-to-end. For each "Must Have": verify implementation exists (`grep` for function, `go doc` for package, `git log` for commit). For each "Must NOT Have": search codebase for forbidden patterns (e.g., `omarchy-refresh-config` calls, writes to `~/.local/share/omarchy/`, hardcoded `~/.config/`). Check evidence files exist in `.sisyphus/evidence/`. Compare deliverables against plan.
  Output: `Must Have [N/N] | Must NOT Have [N/N] | Tasks [N/N] | VERDICT: APPROVE/REJECT`

- [ ] F2. **Code Quality Review** — `unspecified-high`
  Run `go build ./...` + `go vet ./...` + `go test ./...`. Review all `.go` files for: panics in production paths, missing error handling, goroutine leaks, unclosed file handles, hardcoded paths. Check AI slop: excessive comments, over-abstraction, generic names (`data`/`result`/`item`). Verify each package has `*_test.go`.
  Output: `Build [PASS/FAIL] | Vet [PASS/FAIL] | Tests [N pass/N fail] | Files [N clean/N issues] | VERDICT`

- [ ] F3. **Real Manual QA** — `unspecified-high`
  Start from clean state. Build binary. Execute EVERY QA scenario from EVERY task — follow exact steps, capture evidence. Test cross-task integration: modify a hypr config, verify daemon stages it, push, pull on second repo, verify merge. Test edge cases: rapid saves, large file rejection, daemon restart recovery. Save to `.sisyphus/evidence/final-qa/`.
  Output: `Scenarios [N/N pass] | Integration [N/N] | Edge Cases [N tested] | VERDICT`

- [ ] F4. **Scope Fidelity Check** — `deep`
  For each task: read "What to do", read actual implementation. Verify 1:1 — everything in spec was built (no missing), nothing beyond spec was built (no creep). Check "Must NOT do" compliance. Detect cross-task contamination: Task N touching Task M's files. Flag unaccounted files.
  Output: `Tasks [N/N compliant] | Contamination [CLEAN/N issues] | Unaccounted [CLEAN/N files] | VERDICT`

---

## Commit Strategy

| Task | Commit Message | Key Files | Pre-commit Check |
|------|---------------|-----------|-----------------|
| 1 | `feat: project scaffold with CLI skeleton` | go.mod, main.go, cmd/, Makefile | `go build ./...` |
| 2 | `feat: core domain types and constants` | internal/domain/ | `go test ./...` |
| 3 | N/A (document only) | docs/path-manifest.md | — |
| 4 | `feat: TOML manifest parser and validation` | internal/manifest/ | `go test ./...` |
| 5 | `feat: git operations layer (CLI wrapper)` | internal/gitops/ | `go test ./...` |
| 6 | `feat: file sync engine with atomic writes` | internal/sync/ | `go test ./...` |
| 7 | `feat: package list capture and diff` | internal/packages/ | `go test ./...` |
| 8 | `feat: 3-way merge engine with conflict branch` | internal/merge/ | `go test ./...` |
| 9 | `feat: fsnotify watcher with debounce and loop suppression` | internal/watcher/ | `go test ./...` |
| 10 | `feat: config reload dispatcher` | internal/reload/ | `go test ./...` |
| 11 | `feat: omarchy-update handler with post-update hook` | internal/update/ | `go test ./...` |
| 12 | `feat: daemon state machine` | internal/daemon/ | `go test ./...` |
| 13 | `feat: CLI commands` | cmd/ | `go test ./...` |
| 14 | `feat: bootstrap flow for fresh installs` | internal/bootstrap/ | `go test ./...` |
| 15 | `feat: systemd service with sd_notify and hook integration` | omarchy-sync.service, internal/service/ | `go test ./...` |
| 16 | `feat: end-to-end integration tests` | e2e/ | `go test ./...` |

---

## Success Criteria

### Verification Commands
```bash
go build ./...           # Expected: clean build, single binary
go test ./...            # Expected: all tests pass
go vet ./...             # Expected: no issues
./omarchy-sync --help    # Expected: shows all commands
./omarchy-sync status    # Expected: shows sync state
```

### Final Checklist
- [ ] All "Must Have" present
- [ ] All "Must NOT Have" absent
- [ ] All tests pass (`go test ./...`)
- [ ] Binary builds clean (`go build ./...`)
- [ ] Daemon starts and watches files
- [ ] Push/pull cycle works with real git repo
- [ ] 3-way merge handles divergent changes
- [ ] Conflicts surface via notification + CLI status
- [ ] Bootstrap flow works on empty $HOME
- [ ] Package list sync detects and installs missing packages
- [ ] Systemd service starts daemon on login
- [ ] Post-update hook re-applies synced configs
