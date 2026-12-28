# Changelog

All notable changes to AppImage Manager since 0.20.0 are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Added `aim edit` to change an app ID and its update source in one operation.
- Added `--clear-exclude` and `--clear-prefer` to clear GitHub asset filters without replacing the update source.
- Added suggestions for mistyped app IDs.
- Added download speeds to progress indicators.

### Changed

- Grouped commands by task in `aim --help` and added usage examples.
- Changed the `aim update` prompt to show how many apps will be updated.
- Replaced skip codes in `aim update` output with plain-language explanations.
- Changed `aim gen` to write man pages and shell completions to per-user directories by default. Use `--dir` to override the destination.

### Removed

- **Breaking:** Removed `AIM_INSTALL_SHELL_RC=1` from the installer. Configure shell completions in your shell startup file instead.
- **Breaking:** Removed `aim id`. Use `aim edit <app-id> --id <new-id>` or `--auto-id` instead.
- **Breaking:** Removed `aim update --set` and `--unset`. Use `aim edit <app-id>` with `--github <owner/repo>`, `--embedded`, or `--clear-source` instead.

## [0.20.0] - 2026-10-28

### Added

- Added `--tag-pattern` to filter GitHub releases by tag when installing an app or configuring its update source.
- Added `minimum_release_age_hours` to configure the wait for stable releases and `aim update --ignore-release-age` to bypass it for one run.
- Added deferred releases to both human-readable and JSON update results.

### Changed

- Made update checks and downloads run in parallel, with a separate progress indicator for each download.
- Delayed stable-only updates until the latest release was at least one hour old by default, without falling back to an older release.

[Unreleased]: https://github.com/slobbe/appimage-manager/compare/v0.20.0...dev/0.21.0
[0.20.0]: https://github.com/slobbe/appimage-manager/compare/v0.19.0...v0.20.0
