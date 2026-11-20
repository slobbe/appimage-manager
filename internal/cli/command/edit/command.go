package edit

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/activity"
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

	cmd := &cobra.Command{
		Use:   "edit <current-id>",
		Short: "Edit an integrated app ID or update source",
		Long: `Edit the ID, update source, or GitHub filters of an integrated app without prompting.

--github replaces the entire update source, even for the same repository.
Without a replacement option, filter flags edit the saved GitHub source.
Omitted filters keep their saved values when editing that source.`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return err
			}
			if strings.TrimSpace(args[0]) == "" {
				return fmt.Errorf("app id is required")
			}
			return cmd.ValidateFlagGroups()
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

			reporter := activity.NewReporter(cmd.ErrOrStderr(), rt.ActivityEnabled(cmd.ErrOrStderr()))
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
	flags.StringVar(&assetPattern, "asset", "", "match GitHub AppImage asset names using filepath.Match syntax; use an empty value to clear")
	flags.StringVar(&tagPattern, "tag-pattern", "", "match GitHub release tags using case-sensitive filepath.Match syntax; use an empty value to clear")
	flags.StringVar(&prerelease, "prerelease", "", "include GitHub prereleases with --prerelease=true or exclude them with --prerelease=false")
	flags.StringArrayVar(&options.AssetExcludePatterns, "exclude", nil, "replace the GitHub asset exclusion list (repeatable, filepath.Match syntax)")
	flags.StringArrayVar(&options.AssetPreferPatterns, "prefer", nil, "replace the GitHub asset preference list in order (repeatable, filepath.Match syntax)")
	flags.BoolVar(&clearExclude, "clear-exclude", false, "clear the GitHub asset exclusion list")
	flags.BoolVar(&clearPrefer, "clear-prefer", false, "clear the GitHub asset preference list")
	cmd.MarkFlagsMutuallyExclusive("id", "auto-id")
	cmd.MarkFlagsMutuallyExclusive("github", "embedded", "clear-source")
	cmd.MarkFlagsMutuallyExclusive("exclude", "clear-exclude")
	cmd.MarkFlagsMutuallyExclusive("prefer", "clear-prefer")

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
		return fmt.Errorf("specify at least one edit option")
	}
	return nil
}

func writeResult(cmd *cobra.Command, rt *clienv.Runtime, result app.EditAppResult) error {
	if !rt.Config.JSON {
		if err := output.WriteWarnings(cmd.ErrOrStderr(), result.Warnings); err != nil {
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
		message := fmt.Sprintf("Edited %s", result.ID)
		if result.PreviousID != "" {
			message += fmt.Sprintf(" (previous ID: %s)", result.PreviousID)
		}
		message += ". Changed fields: " + strings.Join(result.ChangedFields, ", ") + "."
		_, err := fmt.Fprintln(w, rt.Success(w, message))
		return err
	})
}
