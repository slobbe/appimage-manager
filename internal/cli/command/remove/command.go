package remove

import (
	"context"
	"fmt"
	"io"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
	"github.com/slobbe/appimage-manager/internal/cli/output"

	"github.com/spf13/cobra"
)

type service interface {
	Remove(ctx context.Context, req app.RemoveRequest) error
}

func NewCommand(rt *clienv.Runtime, service service) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "remove <app-id>",
		Aliases: []string{"rm"},
		Short:   "Remove an installed AppImage by ID",
		Example: "  aim remove example",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("provide one app ID; run 'aim list' to see installed AppImages")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := rt.NewReporter(cmd.ErrOrStderr())

			req := app.RemoveRequest{
				Name:     args[0],
				Activity: reporter,
			}

			if err := service.Remove(cmd.Context(), req); err != nil {
				reporter.Wait()
				return err
			}
			reporter.Wait()

			return output.Write(
				cmd.OutOrStdout(),
				rt.Config.JSON,
				struct {
					Status string `json:"status"`
					Action string `json:"action"`
					Name   string `json:"name"`
				}{
					Status: "ok",
					Action: "remove",
					Name:   req.Name,
				},
				func(w io.Writer) error {
					_, err := fmt.Fprintln(w, rt.Success(w, "Removed "+req.Name))
					return err
				},
			)
		},
	}

	return cmd
}
