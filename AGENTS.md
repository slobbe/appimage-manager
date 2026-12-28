# AppImage Manager (`aim`)

`aim` is a Go CLI for managing AppImages on Linux. During beta, backward compatibility is not required.

## Architecture

Only these imports are allowed between layers:

| Package | May import | Responsibility |
| --- | --- | --- |
| `cmd/aim` | `cli`, `app`, `infra` | Wire services and adapters at the entry point. |
| `internal/cli` | `app` | Parse input, call `app.Service`, and render results, prompts, and progress. |
| `internal/app` | `domain` | Own workflows, request and result types, and interfaces for external operations. |
| `internal/domain` | None | Keep models and rules independent of I/O, configuration, and presentation. |
| `internal/infra` | `app`, `domain` | Implement storage, filesystem, network, configuration, and desktop adapters. Keep business rules out of adapters. |

`app` defines the prompt and activity interfaces; `cli` implements them. Pass structured data such as activity kind, app ID, and byte counts. Keep user-facing wording in `cli`.

## CLI changes

Follow the [CLI UX specification](docs/cli-ux.md). Test human and JSON output separately.

## Changelog

Follow [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Under `## [Unreleased]`, write one short, past-tense bullet per user-visible change since the last release. Use `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, and `Security` in that order. Omit empty sections. Mark breaking changes with `**Breaking:**` and give the migration path.

Use `.github/scripts/changelog.sh` to manage comparison links and `## [X.Y.Z] - YYYY-MM-DD` headings. Keep the `v` prefix on Git tags only.
