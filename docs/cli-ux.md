# CLI UX specification

Make common tasks fast to read and easy to repeat. Show the result, not a log of the work.

## Commands and help

- Group top-level commands by task. Give each command a short verb phrase, accurate usage, and examples that users can adapt.
- Use **install** and **installed** for user actions and state. Keep command names literal: `aim add` installs an AppImage. Use `<app-id>` for the ID from `aim list`, and `<path>` for a file.
- State important side effects, trust requirements, and defaults in command help. Explain patterns in user terms and quote shell globs in examples.

## Results

- Write results to stdout. Use one short line for a successful change, such as `✓ Installed Example 1.2.3` or `✓ Renamed old → new`. Use a neutral message for unchanged or canceled operations.
- Align borderless tables. Emphasize headings and mute labels, not values. Keep paths and IDs easy to copy.
- For an empty list, explain what is missing and show how to install an app. Do not print an empty table.
- Show version changes as `old → new`. Distinguish available, applied, deferred, skipped, canceled, and failed updates. Never report skipped or failed checks as up to date.

## Errors and guidance

- Write diagnostics to stderr. Start with `error:` or `warning:` and identify the affected item. Preserve the useful cause.
- For usage errors, show the relevant syntax or help command, not the full help page. Suggest a correction when clear. Never execute a suggestion automatically.
- Give a next step when the user needs one. Avoid routine tips, banners, and repeated summaries.

## Terminal behavior

- Use the terminal palette: green check mark, bold red error prefix, bold yellow warning prefix, cyan commands or active values, bold headings, dim secondary text. Never rely on color alone.
- Decide color per stream. In `auto`, require a terminal and respect `NO_COLOR`. Honor `--color=always` and `--color=never`. Never style JSON.
- Render transient activity only on interactive stderr. Clear it before prompts and results. Do not delay fast operations to show progress.
- Preview changes before interactive confirmation. Name the action and scope. Show the default explicitly, for example `Update 2 apps? [y/N]`. Enter means no. `--yes` confirms without reading input. `--non-interactive` fails if input is required.

## Verification

Check help, success, empty results, invalid input, and relevant mixed outcomes. Test redirected streams and forced color. Preserve exit codes and JSON fields. With `--json`, keep stdout machine-readable, route prompts to stderr, and disable activity. Test the actual command boundary as well as individual formatters.
