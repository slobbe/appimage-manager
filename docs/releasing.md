# Releasing `aim`

## Start a version

Create a development branch from `main`. The branch name supplies the version:

```sh
git switch -c dev/0.21.0 main
```

Add a `## [Unreleased]` section to `CHANGELOG.md` and record user-visible changes there. A comparison link is optional; promotion generates the version links.

## Publish a prerelease (optional)

Tag a tested commit on the matching `dev/X.Y.Z` branch:

```sh
git tag -a v0.21.0-rc.1 -m 'Release v0.21.0-rc.1'
git push origin refs/tags/v0.21.0-rc.1
```

The **Release** workflow verifies the commit, runs CI, and publishes a GitHub prerelease. Add fixes as new commits and create a new tag for each candidate. Do not move or replace a published tag.

## Publish a stable release

In **Actions → Promote release → Run workflow**, select `main` as the workflow ref and enter the development branch, such as `dev/0.21.0`.

Promotion finalizes the changelog entry and comparison links, runs CI on the candidate, fast-forwards `main`, creates the annotated stable tag, and publishes Linux amd64 and arm64 archives with `checksums.txt`. After successful publication, it deletes the development branch only if it still points to the published commit. Local branches remain.

## Retry a release

- **Before promotion:** Fix the failure on the development branch and run **Promote release** again. If `main` has advanced, merge it into the development branch first.
- **After tagging:** Run **Release** from `main` with the existing annotated tag. The workflow checks the tag and tests the commit before publishing a new release or resuming a draft. If the release is already public, it skips CI and publication and retries stable branch cleanup. Use a new version for code changes.

## Repository requirements

Protect `main`, `dev/*`, and release tags. The release identity needs permission to update development branches, fast-forward `main`, create tags, publish releases, and delete promoted branches.

## Local checks

Use the Go version from `go.mod`, GoReleaser from `.tool-versions`, and the audit tool versions pinned in `.github/workflows/ci.yml`.

```sh
go mod tidy -diff
go vet ./...
go test -race -coverprofile=coverage.out ./...
govulncheck ./...
shellcheck scripts/*.sh .github/scripts/*.sh

goreleaser check
goreleaser release --snapshot --clean
```

The snapshot writes to `dist/goreleaser`; `--clean` removes that output before the build.
