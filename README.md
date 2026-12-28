# AppImage Manager (`aim`)

A CLI to install, inspect, and update AppImages on Linux.

[![release](https://img.shields.io/github/v/release/slobbe/appimage-manager?label=aim)](https://github.com/slobbe/appimage-manager/releases) [![license](https://img.shields.io/github/license/slobbe/appimage-manager)](LICENSE) [![go version](https://img.shields.io/github/go-mod/go-version/slobbe/appimage-manager?logo=go&color=03AAD3)](go.mod) [![ci status](https://github.com/slobbe/appimage-manager/actions/workflows/ci.yml/badge.svg)](https://github.com/slobbe/appimage-manager/actions/workflows/ci.yml)

> [!NOTE]
> `aim` is still in **beta**. Expect occasional bugs and breaking changes.

## Install

Install the latest release using the [install script](scripts/install.sh):

```sh
curl -fsSL https://raw.githubusercontent.com/slobbe/appimage-manager/main/scripts/install.sh | sh
```

The installer places `aim` in `~/.local/bin` and generates man pages and shell completions locally from the installed binary.

If `aim` is not found, make sure `~/.local/bin` is on your `PATH`.

<details>
<summary>Install a specific version</summary>

```sh
curl -fsSL https://raw.githubusercontent.com/slobbe/appimage-manager/main/scripts/install.sh \
  | AIM_VERSION=0.19.0 sh
```

</details>

## Common commands

### Add an AppImage

```sh
# add from a local file
aim add ./Example.AppImage

# add from a GitHub release
aim add --github owner/repo

# add a prerelease version from a GitHub release
aim add --github owner/repo --prerelease

# track releases with matching tag names
aim add --github owner/repo --tag-pattern 'desktop-*'
```

Use `--asset`, `--exclude`, and `--prefer` to select more precisely among GitHub release assets.

### Check and apply updates

```sh
# update all installed AppImages
aim update

# update a specific AppImage
aim update example-app

# check without applying updates
aim update --check

# bypass the minimum release age for this run
aim update --ignore-release-age
```

Updates wait until the selected release is at least **one hour old** by default. The waiting period applies only to stable-only AppImage update sources. Sources with prereleases enabled bypass it. Use `--ignore-release-age` to bypass the policy for a single update or check.

### Edit an app ID or update source

```sh
# replace the update source and track matching GitHub release tags
aim edit example-app --github owner/repo --tag-pattern 'desktop-*'

# enable prereleases without replacing an existing manual GitHub source
aim edit example-app --prerelease=true

# use the update information embedded in the installed AppImage
aim edit example-app --embedded

# remove the update source
aim edit example-app --clear-source

# derive the ID from the installed AppImage metadata
aim edit example-app --auto-id

# change the ID and replace the source in one operation
aim edit example-app --id new-id --github owner/repo
```

Use either `--id NEW` or `--auto-id` to change the ID. You can combine an ID change with source changes in one atomic edit. `aim edit` does not use the network or ask for confirmation. An edit that changes nothing succeeds, but `aim edit <current-id>` without edit flags is a usage error.

Use only one source mode: `--github owner/repo`, `--embedded`, or `--clear-source`. `--github` replaces the entire source, even for the same repository. It accepts filters and does not keep old filter settings. `--embedded` and `--clear-source` do not accept filters.

Without a source mode, you can edit filters only on an existing manual GitHub source. Filters you omit stay unchanged:

- Use `--asset ''` or `--tag-pattern ''` to clear the asset or tag pattern.
- Use `--prerelease=true` to enable prereleases or `--prerelease=false` to disable them. The flag requires a value.
- Repeat `--exclude` or `--prefer` to replace the corresponding list in the order given.
- Use `--clear-exclude` or `--clear-prefer` to clear the corresponding list.

### Remove an AppImage

```sh
aim remove example-app
```

### Update aim itself

```sh
aim selfupdate
aim selfupdate --prerelease
```

### Other useful commands and aliases

```sh
aim list                # list all managed AppImages
aim info example-app    # inspect an installed app by ID
aim paths               # show aim's config/storage/cache paths
aim diagnose            # check host FUSE compatibility
aim --help              # show help for aim
man aim                 # show man page for aim
```

### Global flags

- `--json`: write command results as JSON
- `--yes`: skip confirmation prompts
- `--non-interactive`: fail instead of prompting for input
- `--color=auto|always|never`: control color in human-readable output

## Configuration

To configure `aim`, edit `~/.config/aim/config.toml`. Available settings are:

```toml
appimage_dir = "~/Applications" # location for installed AppImages; default is "~/.local/share/aim/appimages"
minimum_release_age_hours = 12  # minimum age for stable-only AppImage updates; 0 disables; default is 1
```

Run `aim paths` to print the effective paths for the current environment. By default, aim uses:

- `~/.config/aim/config.toml` for configuration
- `~/.local/share/aim/apps.json` for managed-app state
- `~/.local/share/applications` for desktop entries
- `~/.local/share/icons` for icons

The locations follow `XDG_CONFIG_HOME` and `XDG_DATA_HOME` when those variables are set. The supported configuration settings are:

## License

[MIT](/LICENSE)
