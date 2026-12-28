package add

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
	"github.com/slobbe/appimage-manager/internal/cli/output"

	"github.com/spf13/cobra"
)

type service interface {
	Add(ctx context.Context, req app.AddRequest) (app.AddResult, error)
}

func NewCommand(rt *clienv.Runtime, service service) *cobra.Command {
	var githubRepo string
	var assetPattern string
	var tagPattern string
	var assetExcludePatterns []string
	var assetPreferPatterns []string
	var prerelease bool

	cmd := &cobra.Command{
		Use:     "add (<path> | --github <owner/repo>)",
		Aliases: []string{"a"},
		Short:   "Install an AppImage from a file or GitHub release",
		Long: `Install a local AppImage or download one from a GitHub release.
Only install AppImages you trust. Installation runs the AppImage to read metadata.

GitHub filters are case-sensitive. Quote patterns to prevent shell expansion.`,
		Example: `  aim add ./Example.AppImage
  aim add --github owner/repo
  aim add --github owner/repo --asset '*x86_64.AppImage'`,
		Args: func(cmd *cobra.Command, args []string) error {
			if githubRepo != "" && len(args) > 0 {
				return fmt.Errorf("provide either a local path or --github, not both")
			}
			if cmd.Flags().Changed("tag-pattern") && strings.TrimSpace(githubRepo) == "" {
				return fmt.Errorf("--tag-pattern requires --github")
			}
			if assetPattern != "" && githubRepo == "" {
				return fmt.Errorf("--asset requires --github")
			}
			for _, flag := range []struct {
				name     string
				patterns []string
			}{
				{"exclude", assetExcludePatterns},
				{"prefer", assetPreferPatterns},
			} {
				if len(flag.patterns) > 0 && strings.TrimSpace(githubRepo) == "" {
					return fmt.Errorf("--%s requires --github", flag.name)
				}
				for _, pattern := range flag.patterns {
					if strings.TrimSpace(pattern) == "" {
						return fmt.Errorf("--%s pattern must not be empty", flag.name)
					}
				}
			}
			if githubRepo == "" && len(args) != 1 {
				return fmt.Errorf("provide one AppImage path or use --github owner/repo")
			}
			if githubRepo != "" && !strings.Contains(githubRepo, "/") {
				return fmt.Errorf("--github must be in owner/repo format")
			}
			if prerelease && githubRepo == "" {
				return fmt.Errorf("--prerelease requires --github")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := rt.NewReporter(cmd.ErrOrStderr())

			req := app.AddRequest{
				GitHubRepo:           githubRepo,
				AssetPattern:         assetPattern,
				TagPattern:           tagPattern,
				AssetExcludePatterns: assetExcludePatterns,
				AssetPreferPatterns:  assetPreferPatterns,
				Prerelease:           prerelease,
				Activity:             reporter,
			}
			if len(args) == 1 {
				path, err := normalizeLocalAppImagePath(args[0])
				if err != nil {
					return err
				}
				req.Path = path
			}

			result, err := service.Add(cmd.Context(), req)
			if err != nil {
				reporter.Wait()
				return err
			}
			reporter.Wait()

			return output.Write(
				cmd.OutOrStdout(),
				rt.Config.JSON,
				struct {
					Status     string `json:"status"`
					Action     string `json:"action"`
					Path       string `json:"path,omitempty"`
					GitHubRepo string `json:"github_repo,omitempty"`
					Name       string `json:"name"`
					ID         string `json:"id"`
				}{
					Status:     "ok",
					Action:     "add",
					Path:       req.Path,
					GitHubRepo: req.GitHubRepo,
					Name:       result.App.Name,
					ID:         result.App.ID,
				},
				func(w io.Writer) error {
					message := "Installed " + result.App.Name
					if version := result.App.Version.String(); version != "" && version != "unknown" {
						message += " " + version
					}
					_, err := fmt.Fprintln(w, rt.Success(w, message))
					return err
				},
			)
		},
	}

	cmd.Flags().StringVar(&githubRepo, "github", "", "install from GitHub `owner/repo`")
	cmd.Flags().StringVar(&assetPattern, "asset", "", "match asset names by `pattern` (requires --github)")
	cmd.Flags().StringVar(&tagPattern, "tag-pattern", "", "match release tags, not titles, by `pattern` (requires --github)")
	cmd.Flags().StringArrayVar(&assetExcludePatterns, "exclude", nil, "exclude assets by `pattern` (repeatable; requires --github)")
	cmd.Flags().StringArrayVar(&assetPreferPatterns, "prefer", nil, "prefer assets by `pattern` with fallback (repeatable; requires --github)")
	cmd.Flags().BoolVar(&prerelease, "prerelease", false, "include prereleases (requires --github)")

	return cmd
}

func normalizeLocalAppImagePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("provide a non-empty AppImage path")
	}

	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		if path == "~" {
			path = home
		} else {
			path = filepath.Join(home, strings.TrimPrefix(path, "~/"))
		}
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve appimage path %q: %w", path, err)
	}

	return absolutePath, nil
}
