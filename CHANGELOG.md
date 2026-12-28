# Changelog

Notable changes to AppImage Manager are documented here, starting with v0.20.0.

## [Unreleased] v0.21.0

### Changed

- **Breaking:** Replaced `aim id` and the source-editing flags on `aim update` (`--set` and `--unset`) with `aim edit`.
- Grouped commands in help, added examples and error hints, and simplified progress and results.
- Made `aim gen` write man pages and shell completions to per-user directories by default. `--dir` still overrides the destination.

## v0.20.0 (2026-10-28)

### New

- Added `--tag-pattern` to GitHub add and update-source commands to persist release-tag filters for updates.
- Added `minimum_release_age_hours` and `aim update --ignore-release-age` to configure or bypass the wait, with deferred releases shown in human and JSON output.

### Changed

- Made update checks and AppImage downloads concurrent, with individual download progress indicators.
- Delayed stable-only AppImage updates until releases were one hour old by default, without falling back to older releases.
