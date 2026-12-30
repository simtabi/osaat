# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `--age-recipient` (on `osaat scan` and `osaat backup`) and the wizard now accept post-quantum `age1pq1...` recipients as well as the X25519 `age1...` ones. `secrets.ParseRecipient` picks the parser by prefix, and `restore.ParseRecipients` and `secrets.ParseRecipients` both go through it. `osaat backup --decrypt` already read either identity kind. age will not mix the two kinds in one file, so use one kind per archive.

### Changed

- `age.ParseX25519Recipient`, deprecated in `filippo.io/age` v1.4.0, is called in exactly one place, `secrets.ParseRecipient`, with one `//nolint:staticcheck` that gives the reason: existing `age1...` recipients keep working. The three blanket suppressions that sat in `restore/archive.go` and `secrets/writer.go` are gone, and the tests use hybrid identities except `TestWriteEncryptedX25519RoundTrip`, which keeps proving an X25519 recipient encrypts and decrypts.

### Security

- **The build uses Go 1.27.5**, which fixes GO-2026-7038 in the standard library.
  `golang.org/x/crypto` v0.62.0 replaces an older version with known vulnerabilities that this
  code does not call.

### Changed

- The terminal UI moved from the charmbracelet v1 stack to charm.land v2: `charm.land/bubbletea/v2` 2.3.0, `charm.land/lipgloss/v2` 2.1.1 and `charm.land/huh/v2` 2.0.3 (`charm.land/bubbles/v2` 2.2.2 comes in through huh). The live scan view returns a `tea.View` and reads `tea.KeyPressMsg`; the wizard form is unchanged. `go.mod` now says `go 1.26.0`, the floor huh v2 sets, so CI tests Go 1.26 and 1.27 and drops 1.25.
- `internal/wizard` has tests for the live scan view (phase, counters, completion and failure lines, the `q` quit key), and `TestNoCharmbraceletV1Import` fails on any `github.com/charmbracelet/` import under `src/` or a v1 bubbletea, bubbles, lipgloss or huh requirement in `go.mod`.
- `release.yml` calls simtabi/.github's shared `go-release.yml` at its `v0.1.0` release (`b3388da`), pinned as `@<commit>  # v0.1.0` so Dependabot can advance the commit and the tag comment together. v0.1.0 replaces the withdrawn `v1.0.0` and `v1.0.1`: it adds optional inputs only (`node-version` among them), fetches every owned org's Go modules from git rather than proxy.golang.org, and changes nothing a caller passes.
- `make check-build` asserts how many files it inspected in `build/`, not only that nothing is out of place: `make build` passes a floor of 2 (`targets.txt` and the binary) and `make cross` and `make dist` one per target plus `targets.txt` and `checksums.txt`, through `BUILD_LAYOUT_MIN`, so a check that reads an empty or wrong directory fails instead of passing.
- The Go module moved into `src/` and is now `github.com/simtabi/osaat/src`. `go.mod`, `cmd/`,
  `internal/`, `.goreleaser.yaml` and the build and release scripts live under `src/`;
  `scripts/bash-fallback.sh` stays at the root so its published URL keeps working. A release now
  also creates the `src/vX.Y.Z` tag Go resolves the module through.
- `build/` holds one folder per OS (`build/macos/`, `build/linux/`, `build/windows/`,
  `build/freebsd/`) with `osaat_<os>_<arch>[.exe]` binaries, one `build/checksums.txt` over
  `{os}/{file}` paths, and `build/archives/` only after `make dist`. There is no `build/dist/` any
  more: GoReleaser writes its scratch output to `.cache/goreleaser/`.
- `make build` writes `build/<host-os>/osaat` instead of `bin/osaat`. New targets: `make install`,
  `make cross`, `make dist` and `make check-build`.
- `src/scripts/build-all.sh` no longer deletes `build/` whole or rewrites the tracked
  `build/targets.txt`; it removes generated output only.

- Binaries ship on the GitHub release only. A release builds on a pushed `vX.Y.Z` tag (or a
  `vX.Y.Z-rc.N` pre-release), or on request for a tag already pushed
  (`gh workflow run release.yml --repo simtabi/osaat -f tag=vX.Y.Z`). `release.yml` is now a thin
  caller of simtabi/.github's shared `go-release.yml`, which checks the tag, takes the notes from
  this file, mirrors `src/vX.Y.Z`, runs GoReleaser and attests provenance. This replaces the
  dispatch-only, `-f confirm=release-go` workflow of this cycle, which never shipped.
- The README and installation guide offer two paths, in order: download the binary from the GitHub
  release and check it against `checksums.txt`, or build from source. No package-manager or
  `go install` path is offered.

### Removed

- The Homebrew cask (`simtabi/homebrew-tap`), Scoop and Winget publishing from
  `src/.goreleaser.yaml`, and the deploy keys, app token and `SKIP_SCOOP` / `SKIP_WINDOWS_PKGS`
  switches that fed them. The 0.1.1 cask is frozen: it stays in the tap and keeps working, and no
  release updates it.

### Added

- Tests that fail if `build/` holds anything but OS folders, its inputs, `checksums.txt` and
  `archives/`; if a Dockerfile, compose file or image-publishing step appears; or if the docs offer
  a `go install` path.
- Tests that fail if `release.yml` gains a branch push, schedule, pull-request or release trigger,
  stops calling the shared release workflow, or switches off the `src/vX.Y.Z` alias, and if
  `src/.goreleaser.yaml` gains any publishing block besides the GitHub release.

### Fixed

- **The command tests no longer write to the developer's home.** `src/cmd/osaat` tests ran commands that open the daily log under `$HOME/.config/osaat/logs`, so they wrote to the real home and failed wherever it was not writable. A `TestMain` now points `HOME` (and `USERPROFILE`) at a throwaway directory, and `TestCommandsUseTheTestHome` fails if that isolation is lost.
- Releases published with an empty description. `.goreleaser.yaml` set `changelog.disable: true`,
  which GoReleaser documents as also ignoring the `--release-notes` file. The setting is gone, so
  the release body is the tagged version's CHANGELOG section again.

## [0.1.1] - 2026-10-05

The first published release. `v0.1.0` was tagged, but its release run failed before building
anything, so no 0.1.0 binaries, packages or Homebrew cask exist. 0.1.1 ships the same code as
0.1.0 plus the fix below; the 0.1.0 section that follows describes what this release contains.

### Fixed

- The release workflow wrote the extracted release notes into the repository root, which left
  the tree dirty, so GoReleaser refused to build and the `v0.1.0` tag produced no release. The
  notes now go to the runner's temporary directory.

## [0.1.0] - 2026-10-05

First public release. The eleven phases of the build plan land in
one shippable binary.

### Added

- Initial scaffold: Go module, Cobra subcommand skeleton (`scan`, `diff`,
  `restore-help`, `install-schedule`, `backup`, `version`), GitHub Actions
  CI and release workflows, GoReleaser config, full Simtabi OSS document
  tree, and Dependabot configuration (weekly, Monday 06:00
  America/New_York).
- macOS application collector with seven enrichers:
  - filesystem walk of `/Applications`, `~/Applications`,
    `/System/Applications`, and the legacy `Utilities` subdirs
  - `Info.plist` decode via `howett.net/plist`, tolerant of fields
    that ship a dict where a string was expected
  - `system_profiler -xml SPApplicationsDataType` parse for source
    (App Store / identified developer / Apple) and signing authority
  - `mdls -name kMDItemWhereFroms` for download URL when present
  - `xattr -p com.apple.quarantine` for Gatekeeper agent (Safari /
    Chrome / etc.) recorded as a collector note
  - `mas list` cross-reference for App Store IDs and reinstall command
    (skipped if `mas` is not installed)
  - `brew list --cask --versions` cross-reference for cask names and
    reinstall command (skipped if `brew` is not installed)
  - `pkgutil --pkgs` exact-match cross-reference by `CFBundleIdentifier`
  - `codesign -dv --verbose=4` for signing status, team identifier,
    and primary authority (uses combined stdout+stderr capture since
    codesign writes to stderr)
- Canonical `AppRecord` data model under `internal/audit/`, with stable
  `osaat.report/v1` schema header and `omitempty` on every
  platform-specific field.
- JSON reporter (`internal/reporters/json.go`) with deterministic sort
  by case-insensitive name then bundle id, and a host metadata block
  identifying the tool version + commit + hostname.
- `osaat scan` wired to the orchestrator: detects darwin → macos when
  `--os auto`, runs the collector with structured logging, writes
  `report.<format>` files to `--out`. Currently supports `--format
  json`; CSV / Markdown / HTML and the wizard land in Phase 2.

- CSV, Markdown, and HTML reporters. CSV uses a stable column order
  matching the prompt spec; Markdown emits a summary by source +
  signing status followed by the main table; HTML is a single
  self-contained file with inline styling and vanilla-JS column
  sorting + a filter input.
- Restore manifest generation under `internal/restore/`. With
  `--with-restore`, `osaat scan` writes:
  - `Brewfile` — `cask "name"` for every Homebrew cask record and
    `mas "Name", id: N` for every App Store record with a known ID.
  - `mas-apps.txt` — one App Store ID per line, with name comments.
  - `RESTORE.md` — per-app checklist for everything outside Homebrew
    and Mac App Store (direct downloads, .pkg installers, App Store
    apps without a known ID, unknown source).
- `osaat diff <old.json> <new.json>` compares two reports. Records
  are matched on `BundleID` (macOS), `PkgID` (Linux/Unix), or
  `Name+Version` when neither is set. Outputs in `text` (default),
  `json` (schema `osaat.diff/v1`), or `markdown`. Exits 0 when clean,
  1 when differences are found.
- License extraction with three scanner modes:
  - `--license-mode checklist`: emits `look_here` / `look_for`
    pointers for every non-system app; no file reads.
  - `--license-mode best-effort`: reads
    `~/Library/Preferences/<BundleID>.plist` and
    `~/Library/Application Support/<BundleID>/<licen[cs]e>.plist`,
    matches field names and value patterns against license-shaped
    regexes, and emits findings tagged `high` / `medium` / `low`
    confidence.
  - `--license-mode aggressive`: best-effort plus a manual Keychain
    pointer in the checklist for the user to follow up on.
- `internal/secrets/`: canonical secrets file (schema
  `osaat.secrets/v1`) with categories grouped by source. License
  keys are stored in full, never redacted — protection comes from
  encryption at rest, not masking.
- Optional `--age-recipient <age1...>` encrypts the secrets file via
  `filippo.io/age`, producing `secrets.json.age` instead of
  `secrets.json`. Plain `secrets.json` is written with mode 600.
- `report.json` schema unchanged — license keys do not appear there.
- Go toolchain bumped to 1.24 (required by `filippo.io/age`); CI
  matrix updated to `1.24` and `1.25`.

- Interactive wizard via `charmbracelet/huh` — auto-triggers when
  stdin is a TTY and no scan-shaping flags are passed. Five groups:
  scope, output path + formats, license + encryption, insights, save
  profile. Always prompts for the output directory. Prints the
  equivalent non-interactive command on completion.
- `internal/wizard/scanview.go` — `charmbracelet/bubbletea` model for
  a live scan view (phase label, counters, elapsed time, ✓/✗ final
  state). Wired into the wizard form via `huh` (which itself runs on
  bubbletea); a future Phase 3 pass will route per-app progress
  events into this model.
- Named profiles in `~/.config/osaat/profiles/<name>.toml`
  (`osaat.profile/v1` schema). `--profile <name>` loads defaults
  whose flag wasn't explicitly set; profiles persist whatever the
  wizard's last "Save profile" page captures.
- Two new reporters:
  - **PDF** (`report.pdf`) — paginated A4 layout with title block,
    per-source summary, table with zebra rows and footer page
    numbers, built on the pure-Go `go-pdf/fpdf` library.
  - **Plain text** (`report.txt`) — labeled key-value blocks per
    record; grep-friendly, no rendering dependencies.
- New default format set: `pdf`, `markdown`, `txt`, `json`. CSV and
  HTML remain available.
- OS-aware default paths via `internal/paths`:
  - Outputs: `<Documents>/osaat/<YYYY-MM-DD>/` on every OS.
  - Config: `$HOME/.config/osaat/` on every OS (uniform layout
    regardless of platform conventions).
- Privacy-aware file logger (`internal/logging`):
  - Daily log at `~/.config/osaat/logs/osaat-<YYYY-MM-DD>.log` (mode 600).
  - `$HOME` paths are replaced with `~` in every record.
  - Hostname-shaped attribute keys are replaced with `[redacted]`.
  - No network telemetry. Logs are local-only.
  - In wizard mode the logger writes only to the file so the form
    rendering isn't corrupted by stderr output.
- `SHA256SUMS` written to the output directory listing the digest of
  every file produced — supports verifiable restore on the new
  machine.
- `--quiet` flag for headless runs that suppresses the per-file
  `wrote ...` lines.
- Cross-platform release matrix (`.goreleaser.yaml`):
  - macOS: amd64, arm64.
  - Linux: amd64, arm64, 386, armv7.
  - Windows: amd64, arm64, 386.
  - FreeBSD: amd64, arm64, 386.
  - Windows archives ship as `.zip`; the rest are `.tar.gz`.
- New deps: `charmbracelet/huh`, `charmbracelet/bubbletea`,
  `charmbracelet/lipgloss`, `pelletier/go-toml/v2`, `go-pdf/fpdf`,
  `mattn/go-isatty`.

- `scripts/bash-fallback.sh` — zero-dependency Bash 3.2 script that
  audits macOS applications and emits an `osaat.report/v1`-compatible
  JSON file. Uses `mdls`, `codesign`, `du`, `stat`, and `xattr` — no
  Go, no Homebrew, no Python. For the cold-start case where the Go
  binary isn't yet installed. End-to-end on the dev Mac: 296 apps,
  ~120 seconds, output round-trips through `osaat diff` against the
  Go binary's report.
- `docs/tools/bash-fallback.md` documents its capabilities and
  intentional limits (no licenses, no encryption, macOS only).
- Two macOS insight enrichers, gated on the `--insights` flag:
  - **Forgotten apps** (`--insights forgotten`): reads
    `kMDItemLastUsedDate` via `mdls` and flags apps whose last-used
    date is older than `--insights-forgotten-months` (default 6).
    Apps that have never been opened are flagged when their install
    date is past the same cutoff. System / sandbox / Homebrew-formula
    apps are excluded. End-to-end on the dev Mac: 87 of 296 apps
    flagged with a 6-month cutoff.
  - **Apple Silicon compatibility** (`--insights apple-silicon`):
    runs `lipo -archs` on each app's main executable; sets
    `apple_silicon` to true / false and adds an `"intel-only binary"`
    collector note for Intel-only apps. Left `null` when lipo can't
    locate the executable.
- `audit.MarkForgotten(records, months, now)` helper applies the
  forgotten flag in a post-collection pass. Returns the count for
  logging.
- `AppRecord.InstalledAt` and `AppRecord.LastUsedAt` are now
  `*time.Time` so they're cleanly omitted from JSON when unset
  (previously serialized as `"0001-01-01T00:00:00Z"`).
- Concurrent per-app enrichers — `mdls`, `xattr`, `codesign`,
  `last_used`, and `lipo` now run via a bounded worker pool
  (`DefaultParallelism = 16`, overridable with
  `macos.WithParallelism`). Each goroutine writes to a distinct
  record index, so the slice update is race-free under
  `go test -race`. Per-record work is preserved exactly — no
  reordering, no dropped fields. End-to-end on the dev Mac:
  ~57 seconds for the same 296-app scan that previously took ~98s,
  a roughly 1.7× speedup. CPU utilization climbed from ~45% to ~83%.
- Progress-callback hook on the macOS collector
  (`macos.WithProgressFn`). The callback fires at every enricher
  boundary with the enricher's short name. The wizard wires this to
  the bubbletea `ScanModel` so users see the current phase update
  live during a wizard-mode run.
- Bubbletea `ScanView` is now started by `osaat scan` in wizard
  mode: a `tea.Program` runs in a goroutine, receives `PhaseMsg`
  events through the progress hook, exits on `DoneMsg` once the
  collector returns, and yields the terminal back for the post-scan
  summary.
- `osaat install-schedule` ships, replacing the Phase 0 stub.
  `--daily`, `--weekly`, or `--monthly` selects the cadence (always
  at 06:00 local time, matching the Simtabi-wide convention).
  `--dry-run` prints the plan without touching disk; `--uninstall`
  is idempotent and tears down whatever was installed.
- `internal/schedule` package with two backends:
  - **launchd (macOS):** writes a LaunchAgent plist to
    `~/Library/LaunchAgents/<label>.plist` with the appropriate
    `StartCalendarInterval` block, loads with
    `launchctl bootstrap gui/$UID`. Stdout/stderr redirect to
    `~/.config/osaat/logs/launchd-{stdout,stderr}.log`.
  - **systemd (Linux):** writes a `Type=oneshot` `.service` and a
    `Persistent=true` `.timer` to `~/.config/systemd/user/`,
    `daemon-reload`s and `enable --now`s the timer.
- `--extra-arg <arg>` (repeatable) appends arbitrary flags to the
  scheduled scan command, so a scheduled run can carry insights /
  formats / license-mode that don't fit cleanly in a profile.
- `docs/tools/install-schedule.md` rewritten with the final flag
  reference, examples, and platform-specific paths.
- Linux collector — first cut. Three sub-collectors gated on
  whether their tool is on PATH, results merged into one record set:
  - **dpkg-query** (Debian / Ubuntu / Mint / etc.) — emits records
    with PkgID, Version, Maintainer (parsed into Author), Homepage
    (VendorURL), and an `apt install <name>` reinstall command.
    Half-installed and config-only packages are filtered out.
    Installed-Size is converted from dpkg's reported KB to bytes.
  - **rpm -qa** (Fedora / RHEL / openSUSE) — emits records with
    InstalledAt parsed from epoch, Vendor (Author), URL (VendorURL),
    and a `dnf install` / `zypper install` reinstall command picked
    by `/etc/os-release` sniffing. RPM's "(none)" placeholders are
    cleaned up.
  - **pacman -Q** (Arch / Manjaro / EndeavourOS) — name + version
    per package, with `pacman -S <name>` reinstall. We deliberately
    don't follow up with `-Qi` per package to keep scan time
    bounded; richer fields land in Phase 4b if needed.
- internal/collectors/linux/linux.go: orchestrator with
  runtime.GOOS guard, WithLogger / WithInsights / WithRunCmd /
  WithProgressFn options paralleling the macOS collector.
- Eight unit tests exercising the parsers against captured-output
  fixtures, including half-installed dpkg, "(none)" RPM fields,
  and alternate rpm frontends (dnf vs zypper). Tests run on every
  OS — they don't need a real package manager.
- cmd/osaat/scan: `--os linux` now invokes the new collector
  instead of erroring. On non-Linux hosts the collector returns a
  clear "requires linux" error.
- Three more Linux sub-collectors join the orchestrator:
  - **snap** (`snap list --color=never --unicode=never`) — captures
    name, version, publisher, and tracking channel. Channel-aware
    reinstall: stable channels get `snap install <name>`, non-stable
    channels get `snap install <name> --channel=<channel>`. The
    legacy verified-publisher Unicode checkmark is stripped if it
    leaks through.
  - **flatpak** (`flatpak list --app --columns=...`) — captures the
    flatpak application ID (PkgID), display name, version, branch,
    and origin. Reinstall includes the origin remote and a
    `//<branch>` suffix when the branch isn't `stable`.
  - **AppImage** — filesystem walk of `~/.local/bin`,
    `~/Applications`, `~/AppImages`, and `~/Downloads` (non-recursive)
    for files ending in `.AppImage` (case-insensitive). Records
    capture path, size, and mtime. AppImages don't carry reliable
    embedded version metadata, so reinstall is a humanized
    "(redownload AppImage — vendor-specific)" placeholder.
- Eight more unit tests covering snap header detection, verified-mark
  stripping, channel-aware reinstall, flatpak branch suffix, blank
  /non-ID-row skipping, AppImage extension matching (case-insensitive),
  and missing-directory tolerance.
- Unix/BSD collector at `internal/collectors/unix`:
  - **FreeBSD** uses `pkg query -a '%n\t%v\t%m\t%t\t%o\t%w\n'` to
    capture name, version, maintainer, install epoch, origin, and
    homepage. Reinstall: `pkg install -y <name>`.
  - **OpenBSD / NetBSD / DragonflyBSD** parse `pkg_info` output via
    regex matching `<name>-<version>  <description>`. Reinstall:
    `pkg_add <name>`.
  - The orchestrator dispatches on `runtime.GOOS` and surfaces a
    "unix collector does not support <goos>" error on unsupported
    Unix-likes (Solaris, AIX, etc.).
- cmd/osaat/scan: `--os unix` now invokes the real Unix collector
  instead of erroring out.
- Per-Linux restore manifests under `internal/restore/linux_lists.go`:
  - **apt-packages.txt** (one Debian package per line, `xargs -a ...
    sudo apt install -y` consumption)
  - **dnf-packages.txt** (one RPM package per line)
  - **pacman-packages.txt** (one Arch package per line)
  - **snap-list.txt** (one `snap install ...` per line, channel-aware)
  - **flatpak-list.txt** (one `flatpak install ...` per line, with
    remote + branch suffix)
- `restore.WriteAll` now gates each Linux list on the presence of
  records of that source — a macOS-only scan no longer leaves empty
  `apt-packages.txt` files behind. Brewfile and mas-apps.txt
  continue to be written unconditionally (existing behavior).
- 14 new tests across `internal/restore` and
  `internal/collectors/unix`, plus a Mac-only scan negative case
  asserting no Linux files are produced.
- CI matrix already covers `ubuntu-latest` alongside
  `macos-latest`; the Linux collector tests run on every push.
- `osaat backup` ships, replacing the Phase 0 stub. Two modes:
  - **Create:** `osaat backup --from <dir> --age-recipient <key>
    --out <file.tar.age>` bundles the known scan output set into a
    single age-encrypted tar archive.
  - **Decrypt:** `osaat backup --decrypt --in <file.tar.age>
    --age-key <path> --out <dir>` reverses the operation. `--age-key`
    falls back to `~/.age/key.txt` when present.
- `internal/restore/archive.go`: streaming `WriteArchive` /
  `DecryptArchive` built on `filippo.io/age` and stdlib
  `archive/tar`. Tar entry names are validated against absolute
  paths and `..` traversal. Known-set filtering by default;
  `--include-extras` copies every regular file in the source dir.
- `restore.ParseRecipients` / `restore.LoadIdentitiesFromFile`
  helpers — public so future subcommands (e.g. an `osaat secrets
  decrypt`) can reuse the same parsing path.
- `--quiet` is now a persistent root flag (was scan-only) so every
  subcommand can opt into the same suppression behavior.
- `docs/tools/backup.md` rewritten with the final reference,
  examples, exit codes, and the round-trip guarantee.

### Known limitations (deferred)

Corrected 2026-10-04: this section was written mid-build and still listed the Linux/Unix
collectors as unimplemented and the macOS collector as sequential, though both shipped in 0.1.0
(the collectors are under `internal/collectors/{linux,unix}`; the macOS collector runs a worker
pool). What was still deferred at 0.1.0, checked against the code:

- The live scan view receives only phase-boundary events, not one per app, so it cannot show the
  app currently being scanned.
- Linux "forgotten apps" by file access time is a no-op stub (`internal/collectors/linux/linux.go`).
- No `.desktop`-file enrichment (name, URL, icon) on Linux, and no pkgsrc/NetBSD collector; the
  BSD collectors cover FreeBSD `pkg` and OpenBSD `pkg_info`.
- `security dump-keychain` is not integrated; the aggressive license scan only points at it
  (`internal/licenses/aggressive.go`).

[Unreleased]: https://github.com/simtabi/osaat/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/simtabi/osaat/releases/tag/v0.1.1
[0.1.0]: https://github.com/simtabi/osaat/tree/v0.1.0
