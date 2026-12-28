package update

import (
	"context"
	"fmt"
	"io"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
	"github.com/slobbe/appimage-manager/internal/cli/output"
	"github.com/slobbe/appimage-manager/internal/cli/prompt"

	"github.com/spf13/cobra"
)

type service interface {
	Update(ctx context.Context, req app.UpdateRequest) (app.UpdateResult, error)
}

func NewCommand(rt *clienv.Runtime, service service) *cobra.Command {
	var checkOnly bool
	var ignoreReleaseAge bool

	cmd := &cobra.Command{
		Use:     "update [app-id]",
		Aliases: []string{"u"},
		Short:   "Update installed AppImages",
		Long:    "Check one or all installed AppImages and confirm before installing updates.",
		Example: `  aim update --check
  aim update localsend
  aim update --yes`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fmt.Errorf("provide one app ID or omit it to update all apps")
			}
			return nil
		},
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := rt.NewReporter(cmd.ErrOrStderr())

			confirmation := &updatePrompter{
				rt:  rt,
				in:  cmd.InOrStdin(),
				out: confirmationOutput(cmd, rt.Config.JSON),
				options: prompt.ConfirmOptions{
					AutoConfirm:    rt.Config.Yes,
					NonInteractive: rt.Config.NonInteractive,
				},
			}
			req := app.UpdateRequest{
				CheckOnly:        checkOnly,
				IgnoreReleaseAge: ignoreReleaseAge,
				Activity:         reporter,
				Confirmation:     confirmation,
			}
			if len(args) > 0 {
				req.Target = args[0]
			}

			result, err := service.Update(cmd.Context(), req)
			if err != nil {
				reporter.Wait()
				return err
			}
			reporter.Wait()
			if !rt.Config.JSON {
				if err := writeUpdateFailures(rt, cmd.ErrOrStderr(), result.Failures); err != nil {
					return err
				}
				if err := writeUpdateSkips(rt, cmd.ErrOrStderr(), result.Skipped); err != nil {
					return err
				}
				if err := output.WriteWarnings(rt, cmd.ErrOrStderr(), result.Warnings); err != nil {
					return err
				}
			}

			status := updateStatus(req, result)
			updated := updatedCount(result)
			err = output.Write(
				cmd.OutOrStdout(),
				rt.Config.JSON,
				struct {
					Status    string                 `json:"status"`
					Action    string                 `json:"action"`
					Target    string                 `json:"target,omitempty"`
					Applied   bool                   `json:"applied"`
					Checked   int                    `json:"checked"`
					Available int                    `json:"available"`
					Updated   int                    `json:"updated"`
					Failed    int                    `json:"failed"`
					Skipped   []app.UpdateSkip       `json:"skipped"`
					Updates   []app.UpdateCandidate  `json:"updates"`
					Deferred  []app.UpdateDeferred   `json:"deferred"`
					Failures  []app.UpdateFailure    `json:"failures"`
					Warnings  []app.OperationWarning `json:"warnings"`
				}{
					Status:    status,
					Action:    "update",
					Target:    req.Target,
					Applied:   result.Applied,
					Checked:   result.Checked,
					Available: len(result.Updates),
					Updated:   updated,
					Failed:    len(result.Failures),
					Skipped:   itemsOrEmpty(result.Skipped),
					Updates:   itemsOrEmpty(result.Updates),
					Deferred:  itemsOrEmpty(result.Deferred),
					Failures:  itemsOrEmpty(result.Failures),
					Warnings:  itemsOrEmpty(result.Warnings),
				},
				func(w io.Writer) error {
					return writeResult(rt, w, req, result, confirmation.declined)
				},
			)
			if err != nil {
				return err
			}
			if len(result.Failures) > 0 {
				return clienv.SilentFailure()
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&checkOnly, "check", false, "check for updates without applying them")
	cmd.Flags().BoolVar(&ignoreReleaseAge, "ignore-release-age", false, "ignore the minimum release age for this update or check")

	return cmd
}

func count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

func writeResult(rt *clienv.Runtime, w io.Writer, req app.UpdateRequest, result app.UpdateResult, declined bool) error {
	available, updated := len(result.Updates), updatedCount(result)
	if req.CheckOnly && available > 0 {
		if err := writeUpdateCandidates(rt, w, result.Updates); err != nil {
			return err
		}
	}
	if err := writeUpdateDeferrals(rt, w, result.Deferred, time.Now()); err != nil {
		return err
	}

	failed, skipped, deferred := len(result.Failures), len(result.Skipped), len(result.Deferred)
	var parts []string
	switch {
	case req.CheckOnly && available > 0:
		parts = append(parts, count(available, "update")+" available")
	case updated > 0:
		name := count(updated, "app")
		if req.Target != "" {
			name = req.Target
		}
		parts = append(parts, "Updated "+name)
	case declined || (!req.CheckOnly && available > 0 && failed == 0):
		parts = append(parts, "Update canceled")
	case failed > 0 && !req.CheckOnly:
		parts = append(parts, "No updates applied")
	case deferred == 0 && skipped == 0 && failed == 0:
		text := "All apps are up to date"
		if req.Target != "" {
			text = req.Target + " is up to date"
		} else if result.Checked == 0 {
			return output.WriteNoApps(rt, w)
		}
		_, err := fmt.Fprintln(w, rt.Muted(w, text))
		return err
	}
	if deferred > 0 && (len(parts) > 0 || skipped+failed > 0) {
		parts = append(parts, fmt.Sprintf("%d deferred", deferred))
	}
	if skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", skipped))
	}
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", failed))
	}
	if len(result.Warnings) > 0 {
		parts = append(parts, count(len(result.Warnings), "warning"))
	}
	if len(parts) > 0 {
		text := strings.Join(parts, ", ")
		if updated > 0 && failed == 0 {
			text = rt.Success(w, text)
		}
		if _, err := fmt.Fprintln(w, text); err != nil {
			return err
		}
	}
	if req.CheckOnly && available > 0 {
		command := "aim update"
		if req.Target != "" {
			command += " " + req.Target
		}
		if req.IgnoreReleaseAge {
			command += " --ignore-release-age"
		}
		_, err := fmt.Fprintln(w, rt.Muted(w, "Run "+command+" to apply."))
		return err
	}
	return nil
}

type updatePrompter struct {
	rt       *clienv.Runtime
	declined bool
	in       io.Reader
	out      io.Writer
	options  prompt.ConfirmOptions
}

func (p *updatePrompter) ConfirmUpdates(ctx context.Context, updates []app.UpdateCandidate) (bool, error) {
	if p.options.RequiresInput() {
		if err := writeUpdateCandidates(p.rt, p.out, updates); err != nil {
			return false, err
		}
	}
	confirmed, err := prompt.ConfirmYesNo(ctx, p.in, p.out, "Update "+count(len(updates), "app")+"?", p.options)
	p.declined = err == nil && !confirmed
	return confirmed, err
}

func confirmationOutput(cmd *cobra.Command, jsonOutput bool) io.Writer {
	if jsonOutput {
		return cmd.ErrOrStderr()
	}
	return cmd.OutOrStdout()
}

func writeUpdateFailures(rt *clienv.Runtime, w io.Writer, failures []app.UpdateFailure) error {
	for _, failure := range failures {
		if _, err := fmt.Fprintln(w, rt.Error(w, failure.AppID+": "+failure.Error)); err != nil {
			return err
		}
	}
	return nil
}

func writeUpdateSkips(rt *clienv.Runtime, w io.Writer, skipped []app.UpdateSkip) error {
	for _, skip := range skipped {
		reason := strings.ReplaceAll(string(skip.Reason), "_", " ")
		if skip.SourceKind != "" {
			reason += fmt.Sprintf(" (%s)", skip.SourceKind)
		}
		if _, err := fmt.Fprintln(w, rt.Warning(w, "skipped "+skip.AppID+": "+reason)); err != nil {
			return err
		}
	}
	if len(skipped) > 0 {
		_, err := fmt.Fprintln(w, rt.Muted(w, "Set an update source with aim edit <id> --github owner/repo."))
		return err
	}
	return nil
}

func writeUpdateDeferrals(rt *clienv.Runtime, w io.Writer, deferred []app.UpdateDeferred, now time.Time) error {
	for _, item := range deferred {
		if _, err := fmt.Fprintf(w, "Deferred %s  %s → %s (eligible in %s)\n", item.AppID, item.CurrentVersion, item.NewVersion, releaseAgeRemaining(item, now)); err != nil {
			return err
		}
	}
	if len(deferred) > 0 {
		_, err := fmt.Fprintln(w, rt.Muted(w, "Use --ignore-release-age to bypass the wait."))
		return err
	}
	return nil
}

func releaseAgeRemaining(item app.UpdateDeferred, now time.Time) string {
	// Keep the unbounded hour setting out of time.Duration and round up to minutes.
	seconds := new(big.Int).Mul(big.NewInt(item.MinimumReleaseAgeHours), big.NewInt(3600))
	seconds.Add(seconds, big.NewInt(item.PublishedAt.Unix()))
	seconds.Sub(seconds, big.NewInt(now.Unix()))
	if item.PublishedAt.Nanosecond() > now.Nanosecond() {
		seconds.Add(seconds, big.NewInt(1))
	}
	if seconds.Sign() <= 0 {
		return "0m"
	}
	minutes := seconds.Add(seconds, big.NewInt(59))
	minutes.Quo(minutes, big.NewInt(60))
	hours, remainder := new(big.Int), new(big.Int)
	hours.QuoRem(minutes, big.NewInt(60), remainder)
	if hours.Sign() == 0 {
		return minutes.String() + "m"
	}
	if remainder.Sign() == 0 {
		return hours.String() + "h"
	}
	return fmt.Sprintf("%sh %sm", hours, remainder)
}

func updateStatus(req app.UpdateRequest, result app.UpdateResult) string {
	if len(result.Failures) > 0 {
		if result.Checked > len(result.Failures) || updatedCount(result) > 0 || len(result.Skipped) > 0 {
			return "partial_failure"
		}
		return "failed"
	}
	if !req.CheckOnly && !result.Applied && len(result.Updates) > 0 {
		return "canceled"
	}
	if req.CheckOnly && len(result.Updates) > 0 {
		return "updates_available"
	}
	if updatedCount(result) > 0 {
		if len(result.Warnings) > 0 {
			return "updated_with_warnings"
		}
		return "updated"
	}
	if len(result.Deferred) > 0 {
		return "deferred"
	}
	if result.Checked > 0 && result.Checked == len(result.Skipped) {
		return "skipped"
	}
	return "up_to_date"
}

func updatedCount(result app.UpdateResult) int {
	if result.AppliedCount > 0 {
		return result.AppliedCount
	}
	if result.Applied && len(result.Failures) == 0 {
		return len(result.Updates)
	}
	return 0
}

func itemsOrEmpty[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func writeUpdateCandidates(rt *clienv.Runtime, w io.Writer, updates []app.UpdateCandidate) error {
	idWidth := 0
	versionWidth := 0
	for _, update := range updates {
		idWidth = max(idWidth, utf8.RuneCountInString(update.ID))
		versionWidth = max(versionWidth, utf8.RuneCountInString(update.CurrentVersion))
	}

	for _, update := range updates {
		if _, err := fmt.Fprintf(
			w,
			"%-*s  %-*s → %s\n",
			idWidth,
			update.ID,
			versionWidth,
			update.CurrentVersion,
			rt.Accent(w, update.NewVersion),
		); err != nil {
			return err
		}
	}
	return nil
}
