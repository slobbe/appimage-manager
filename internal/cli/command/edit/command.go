package edit

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
	"github.com/slobbe/appimage-manager/internal/cli/output"

	"github.com/spf13/cobra"
)

type service interface {
	EditApp(ctx context.Context, req app.EditAppRequest) (app.EditAppResult, error)
}

func NewCommand(rt *clienv.Runtime, service service) *cobra.Command {
	var options app.EditAppRequest
	var newID, githubRepo, assetPattern, tagPattern, prerelease string
	var clearExclude, clearPrefer bool

	exclusive := [][]string{
		{"id", "auto-id"}, {"github", "embedded", "clear-source"},
		{"exclude", "clear-exclude"}, {"prefer", "clear-prefer"},
	}
	cmd := &cobra.Command{
		Use:   "edit <app-id>",
		Short: "Change an installed AppImage's ID or update source",
		Long: `Change an installed AppImage's ID, update source, or GitHub filters without prompting.
Specify at least one edit option.

--github replaces the entire update source, even for the same repository.
When editing the saved GitHub source, omitted filters keep their values.
Use case-sensitive shell-style patterns such as '*.AppImage'. Quote them to prevent shell expansion.`,
		Example: `  aim edit example --id example-beta
  aim edit example --github owner/repo --asset '*x86_64.AppImage'
  aim edit example --clear-prefer`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("provide one app ID; run 'aim list' to see installed AppImages")
			}
			for _, group := range exclusive {
				var first string
				for _, flag := range group {
					if cmd.Flags().Changed(flag) {
						if first != "" {
							return fmt.Errorf("--%s cannot be combined with --%s", first, flag)
						}
						first = flag
					}
				}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			req := options
			req.ID = args[0]
			req.NewID = flagValue(cmd, "id", &newID)
			req.GitHubRepo = flagValue(cmd, "github", &githubRepo)
			req.AssetPattern = flagValue(cmd, "asset", &assetPattern)
			req.TagPattern = flagValue(cmd, "tag-pattern", &tagPattern)
			if cmd.Flags().Changed("prerelease") {
				if prerelease != "true" && prerelease != "false" {
					return clienv.UsageError(fmt.Errorf("--prerelease must be true or false"))
				}
				req.Prerelease = new(prerelease == "true")
			}
			if clearExclude {
				req.AssetExcludePatterns = []string{}
			}
			if clearPrefer {
				req.AssetPreferPatterns = []string{}
			}
			if err := validateOptions(cmd, req); err != nil {
				return clienv.UsageError(err)
			}

			reporter := rt.NewReporter(cmd.ErrOrStderr())
			req.Activity = reporter
			result, err := service.EditApp(cmd.Context(), req)
			reporter.Wait()
			if err != nil {
				return err
			}
			return writeResult(cmd, rt, result)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&newID, "id", "", "set the app ID to this value")
	flags.BoolVar(&options.AutoID, "auto-id", false, "derive the app ID from installed AppImage metadata")
	flags.StringVar(&githubRepo, "github", "", "replace the update source with a GitHub repository in owner/repo format")
	flags.BoolVar(&options.Embedded, "embedded", false, "replace the update source with embedded AppImage update information")
	flags.BoolVar(&options.ClearSource, "clear-source", false, "remove the saved update source")
	flags.StringVar(&assetPattern, "asset", "", "match asset names by `pattern` (empty to clear)")
	flags.StringVar(&tagPattern, "tag-pattern", "", "match release tags by `pattern` (empty to clear)")
	flags.StringVar(&prerelease, "prerelease", "", "include GitHub prereleases (`true|false`)")
	flags.StringArrayVar(&options.AssetExcludePatterns, "exclude", nil, "replace asset exclusions by `pattern` (repeatable)")
	flags.StringArrayVar(&options.AssetPreferPatterns, "prefer", nil, "replace asset preferences by `pattern` (repeatable, in order)")
	flags.BoolVar(&clearExclude, "clear-exclude", false, "clear the GitHub asset exclusion list")
	flags.BoolVar(&clearPrefer, "clear-prefer", false, "clear the GitHub asset preference list")
	for _, group := range exclusive {
		cmd.MarkFlagsMutuallyExclusive(group...)
	}

	return cmd
}

func flagValue[T any](cmd *cobra.Command, name string, value *T) *T {
	if cmd.Flags().Changed(name) {
		return value
	}
	return nil
}

func validateOptions(cmd *cobra.Command, req app.EditAppRequest) error {
	flags := cmd.Flags()
	if req.NewID != nil && strings.TrimSpace(*req.NewID) == "" {
		return fmt.Errorf("--id must not be empty")
	}
	if req.GitHubRepo != nil && strings.TrimSpace(*req.GitHubRepo) == "" {
		return fmt.Errorf("--github requires a repository in owner/repo format")
	}
	for _, list := range []struct {
		name     string
		patterns []string
	}{
		{"exclude", req.AssetExcludePatterns},
		{"prefer", req.AssetPreferPatterns},
	} {
		for _, pattern := range list.patterns {
			if strings.TrimSpace(pattern) == "" {
				return fmt.Errorf("--%s pattern must not be empty", list.name)
			}
		}
	}

	for _, name := range []string{"asset", "tag-pattern", "prerelease", "exclude", "prefer", "clear-exclude", "clear-prefer"} {
		if flags.Changed(name) && (flags.Changed("embedded") || flags.Changed("clear-source")) {
			return fmt.Errorf("--%s cannot be combined with --embedded or --clear-source", name)
		}
	}
	if req.NewID == nil && !req.AutoID && req.GitHubRepo == nil && !req.Embedded && !req.ClearSource &&
		req.AssetPattern == nil && req.TagPattern == nil && req.Prerelease == nil &&
		req.AssetExcludePatterns == nil && req.AssetPreferPatterns == nil {
		return fmt.Errorf("specify at least one edit option, for example --id new-id")
	}
	return nil
}

func writeResult(cmd *cobra.Command, rt *clienv.Runtime, result app.EditAppResult) error {
	if !rt.Config.JSON {
		if err := output.WriteWarnings(rt, cmd.ErrOrStderr(), result.Warnings); err != nil {
			return err
		}
	}

	status := "changed"
	if len(result.ChangedFields) == 0 {
		status = "unchanged"
	} else if len(result.Warnings) > 0 {
		status = "changed_with_warnings"
	}
	return output.Write(cmd.OutOrStdout(), rt.Config.JSON, struct {
		Status        string                 `json:"status"`
		Action        string                 `json:"action"`
		ID            string                 `json:"id"`
		PreviousID    string                 `json:"previous_id,omitempty"`
		ChangedFields []string               `json:"changed_fields"`
		Warnings      []app.OperationWarning `json:"warnings"`
	}{
		Status:        status,
		Action:        "edit",
		ID:            result.ID,
		PreviousID:    result.PreviousID,
		ChangedFields: append([]string{}, result.ChangedFields...),
		Warnings:      append([]app.OperationWarning{}, result.Warnings...),
	}, func(w io.Writer) error {
		if len(result.ChangedFields) == 0 {
			_, err := fmt.Fprintf(w, "No changes for %s.\n", result.ID)
			return err
		}
		message := fmt.Sprintf("Changed update source for %s", result.ID)
		if result.PreviousID != "" {
			message = fmt.Sprintf("Renamed %s → %s", result.PreviousID, result.ID)
			if len(result.ChangedFields) > 1 {
				message += " and changed its update source"
			}
		}

		_, err := fmt.Fprintln(w, rt.Success(w, message))
		return err
	})
}
