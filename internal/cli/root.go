package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
	"github.com/slobbe/appimage-manager/internal/cli/presentation"

	"github.com/slobbe/appimage-manager/internal/cli/command/add"
	"github.com/slobbe/appimage-manager/internal/cli/command/diagnose"
	"github.com/slobbe/appimage-manager/internal/cli/command/edit"
	"github.com/slobbe/appimage-manager/internal/cli/command/gen"
	"github.com/slobbe/appimage-manager/internal/cli/command/info"
	"github.com/slobbe/appimage-manager/internal/cli/command/list"
	"github.com/slobbe/appimage-manager/internal/cli/command/paths"
	"github.com/slobbe/appimage-manager/internal/cli/command/remove"
	"github.com/slobbe/appimage-manager/internal/cli/command/selfupdate"
	"github.com/slobbe/appimage-manager/internal/cli/command/update"

	"github.com/spf13/cobra"
)

func Execute(
	ctx context.Context,
	args []string,
	out io.Writer,
	errOut io.Writer,
	service app.Service,
	version string,
	dataHome string,
) int {
	rt := clienv.New(out, errOut)

	cmd := NewRootCommand(rt, service, version, dataHome)
	cmd.SetContext(ctx)
	cmd.SetArgs(args)
	cmd.SetOut(out)
	cmd.SetErr(errOut)

	if target, err := cmd.ExecuteContextC(ctx); err != nil {

		var diagnosticExit *diagnose.ExitError
		if errors.As(err, &diagnosticExit) {
			if diagnosticExit.Err != nil {
				printError(rt, diagnosticExit.Err)
			}
			return diagnosticExit.Code
		}

		code, message := clienv.ResolveExit(err)
		if code == clienv.ExitFailure && strings.HasPrefix(err.Error(), "unknown command ") {
			code = clienv.ExitUsage
		}
		if message != nil {
			if !rt.Config.JSON && errors.Is(message, app.ErrAppNotFound) && target != nil && target.Flags().NArg() == 1 {
				printMissingApp(ctx, rt, service, target.Flags().Arg(0))
				return code
			}
			printError(rt, message)
			if !rt.Config.JSON && code == clienv.ExitUsage {
				if target == nil || target == cmd || target.Name() == "help" {
					fmt.Fprintln(errOut, "Run", rt.Accent(errOut, "aim --help"), "to see available commands.")
				} else {
					fmt.Fprintln(errOut, "Usage:", rt.Accent(errOut, target.UseLine()))
				}
			}
		}
		return code

	}

	return clienv.ExitSuccess
}

func printMissingApp(ctx context.Context, rt *clienv.Runtime, service app.Service, id string) {
	fmt.Fprintln(rt.Err, rt.Error(rt.Err, fmt.Sprintf("app %q not found", id)))
	apps, err := service.List(ctx, app.ListRequest{})
	if err == nil {
		var match string
		for _, item := range apps.Items {
			if !likelyTypo(id, item.ID) {
				continue
			}
			if match != "" {
				match = ""
				break
			}
			match = item.ID
		}
		if match != "" {
			fmt.Fprintf(rt.Err, "Did you mean %s?\n", rt.Accent(rt.Err, match))
			return
		}
	}
	fmt.Fprintln(rt.Err, "Run", rt.Accent(rt.Err, "aim list"), "to see installed AppImages.")
}

// Suggest a single insertion, deletion, substitution, or adjacent swap.
func likelyTypo(input, id string) bool {
	a, b := strings.ToLower(input), strings.ToLower(id)
	if a == b {
		return input != id
	}
	if len(a) < len(b) {
		a, b = b, a
	}
	if len(a)-len(b) > 1 || len(b) < 3 {
		return false
	}
	for len(b) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	if len(a) != len(b) {
		return a[1:] == b
	}
	return a[1:] == b[1:] || (len(a) > 1 && a[0] == b[1] && a[1] == b[0] && a[2:] == b[2:])
}

func printError(rt *clienv.Runtime, err error) {
	text := err.Error()
	if !rt.Config.JSON {
		text = rt.Error(rt.Err, strings.TrimRight(text, "\n"))
	}
	fmt.Fprintln(rt.Err, text)
}

func NewRootCommand(rt *clienv.Runtime, service app.Service, version, dataHome string) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "aim",
		Short:         "Manage AppImages on Linux",
		Long:          "aim — Manage AppImages on Linux",
		Example:       "  aim add ./Example.AppImage\n  aim add --github owner/repo\n  aim update --check",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if err := presentation.ValidateColorMode(rt.Config.Color); err != nil {
				return clienv.UsageError(err)
			}
			return nil
		},
	}

	cmd.SetVersionTemplate("{{.Version}}\n")
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return clienv.UsageError(err)
	})

	cmd.PersistentFlags().BoolVar(
		&rt.Config.JSON,
		"json",
		false,
		"output command results as JSON",
	)
	cmd.PersistentFlags().StringVar(
		&rt.Config.Color,
		"color",
		presentation.ColorAuto,
		"color output: auto, always, or never",
	)
	cmd.PersistentFlags().BoolVar(
		&rt.Config.Yes,
		"yes",
		false,
		"skip confirmation prompts",
	)
	cmd.PersistentFlags().BoolVar(
		&rt.Config.NonInteractive,
		"non-interactive",
		false,
		"fail instead of prompting for input",
	)

	cmd.CompletionOptions.HiddenDefaultCmd = true

	addGroup := func(id, title string, commands ...*cobra.Command) {
		cmd.AddGroup(&cobra.Group{ID: id, Title: title})
		for _, child := range commands {
			child.GroupID = id
		}
		cmd.AddCommand(commands...)
	}
	addGroup("apps", "Manage AppImages:", add.NewCommand(rt, service), list.NewCommand(rt, service),
		info.NewCommand(rt, service), edit.NewCommand(rt, service), remove.NewCommand(rt, service))
	addGroup("updates", "Updates:", update.NewCommand(rt, service), selfupdate.NewCommand(rt, service))
	addGroup("utilities", "Utilities:", diagnose.NewCommand(rt, service), paths.NewCommand(rt, service))
	cmd.SetHelpCommandGroupID("utilities")
	cmd.AddCommand(gen.NewCommand(cmd, dataHome))
	cmd.InitDefaultHelpCmd()
	configureHelpArguments(cmd)
	markArgumentErrorsAsUsage(cmd)

	return cmd
}

func configureHelpArguments(root *cobra.Command) {
	help, _, err := root.Find([]string{"help"})
	if err != nil || help == root {
		return
	}
	help.Args = func(_ *cobra.Command, args []string) error {
		if len(args) == 0 {
			return nil
		}
		target, remaining, err := root.Find(args)
		if err != nil || target == root || target == help || len(remaining) > 0 {
			return clienv.UsageError(fmt.Errorf("unknown help topic %q", strings.Join(args, " ")))
		}
		return nil
	}
}

func markArgumentErrorsAsUsage(cmd *cobra.Command) {
	if cmd.Args != nil {
		validate := cmd.Args
		cmd.Args = func(cmd *cobra.Command, args []string) error {
			if err := validate(cmd, args); err != nil {
				return clienv.UsageError(err)
			}
			return nil
		}
	}
	for _, child := range cmd.Commands() {
		markArgumentErrorsAsUsage(child)
	}
}
