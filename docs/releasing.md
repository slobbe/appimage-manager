# Releasing `aim`

`main` tracks stable releases. Develop each version on `dev/X.Y.Z` and target that branch with pull requests. The Git tag sets the version in the published binary. `go.mod` sets the Go toolchain version, not the app version.

## Start a version

Create a development branch from current `main`. For example:

```sh
git switch -c dev/0.21.0 main
bash .github/scripts/changelog.sh prepare v0.21.0
```

Commit the new `## [Unreleased]` section and its comparison link with the first changes. The link compares the previous tag with `dev/0.21.0` and identifies the pending version. Add at least one user-visible change before releasing. Push the branch to `origin`.

Promotion converts the heading to `## [0.21.0] - YYYY-MM-DD` and changes the comparison target to `v0.21.0`. Release notes contain only the section body, not the comparison links.

## Publish a prerelease (optional)

From the tested development commit, create and push an annotated SemVer tag:

```sh
git tag -a v0.21.0-rc.1 -m 'Release v0.21.0-rc.1'
git push origin refs/tags/v0.21.0-rc.1
```

**Release** verifies that the commit is on the matching `dev/X.Y.Z` branch or `main`, runs CI on that commit, and publishes a GitHub prerelease. It reads notes from the matching pending or dated section. It does not change `main`, finalize the changelog, or delete the branch.

After the first release candidate, add fixes as new commits. Do not rewrite history. Never move or replace a published tag.

## Publish a stable release

In **Actions → Promote release → Run workflow**, select `main` as the workflow ref and enter the development branch, for example `dev/0.21.0`.

1. **Prepare** checks that `main` can fast-forward to the branch. It dates the matching changelog section in UTC and pushes a changelog-only commit if needed.
2. **CI** checks that exact commit, including the race detector, 60% coverage threshold, security audits, and GoReleaser snapshot.
3. **Promote** checks that the branch still points to the tested commit, then pushes `main` and the annotated stable tag atomically. It never force-pushes `main`.
4. **Release** runs as a reusable workflow. It verifies tag ancestry and the CI commit before publishing Linux amd64 and arm64 archives and `checksums.txt`. The explicit call is necessary because tag pushes made with `GITHUB_TOKEN` do not start a push workflow.
5. **Cleanup** deletes the remote development branch only after successful publication and only if its tip still matches the published commit. Local branches are not deleted.

## Recover from failure

- **Before promotion:** fix the failure on the development branch and run **Promote release** again. A retry preserves the original changelog date. If `main` has advanced, merge it into the development branch first.
- **After tagging:** run **Release** from `main` with the existing annotated tag. Manual runs and direct tag pushes run CI on the tagged commit. Stable tags must be on `main` and have a dated changelog entry. A retry can resume a draft; it skips published assets and retries cleanup. For code changes, use a new version instead.
- **Branch changed during publication:** cleanup leaves the branch intact. Review the additional commits before deleting it.

## Repository setup

GitHub requires manually dispatched workflows to exist on the default branch. For the first rollout, land the workflow and release tooling on `main` separately from unreleased application changes, then merge `main` into the development branch. Publish the renamed branch with `git push -u origin dev/0.21.0`. Retarget any open pull requests before retiring the old remote branch.

Protect `main`, `dev/*`, and release tags against untrusted changes. Repository rules must permit the promotion identity to push the changelog commit, fast-forward `main`, create annotated tags, publish releases, and delete the promoted branch. If rules block these operations, configure an approved release identity rather than disabling protections.

## Local checks

Run `make` to list local development shortcuts. CI runs the tools directly. Use Go from `go.mod`, GoReleaser from `.tool-versions`, and the audit tool versions in `.github/workflows/ci.yml`. With ShellCheck on `PATH` and full Git history, run:

```sh
go mod tidy -diff
go vet ./...
go test -race ./...
bash .github/scripts/check-architecture.sh
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
shellcheck scripts/*.sh .github/scripts/*.sh

goreleaser check
goreleaser release --snapshot --clean
```

The snapshot replaces `dist/goreleaser/` without publishing.
