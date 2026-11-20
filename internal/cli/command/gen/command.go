package gen

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/slobbe/appimage-manager/internal/cli/clienv"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

func NewCommand(root *cobra.Command, dataHome string) *cobra.Command {
	cmd := &cobra.Command{
		Use:    "gen",
		Short:  "Generate developer assets",
		Long:   "Generate man pages and shell completions.",
		Hidden: true,
	}

	cmd.AddCommand(newManCommand(root, filepath.Join(dataHome, "man", "man1")))
	cmd.AddCommand(newCompletionCommand(root, dataHome))

	return cmd
}

func newManCommand(root *cobra.Command, defaultDir string) *cobra.Command {
	var dir string

	cmd := &cobra.Command{
		Use:   "man",
		Short: "Generate man pages",
		Long:  "Generate man pages in the per-user man/man1 directory under XDG_DATA_HOME.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cleanDir, err := outputDir(dir, defaultDir, cmd.Flags().Changed("dir"))
			if err != nil {
				return err
			}

			now := time.Now()
			header := &doc.GenManHeader{
				Title:   "AIM",
				Section: "1",
				Date:    &now,
				Source:  "aim",
				Manual:  "aim manual",
			}

			if err := doc.GenManTree(root, header, cleanDir); err != nil {
				return fmt.Errorf("generate man pages: %w", err)
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Generated man pages in %s\n", cleanDir)
			return err
		},
	}

	cmd.Flags().StringVar(&dir, "dir", "", "write to this directory instead of the per-user man directory")

	return cmd
}

func newCompletionCommand(root *cobra.Command, dataHome string) *cobra.Command {
	var dir string
	targets := map[string]struct{ dir, file string }{
		"bash":       {filepath.Join(dataHome, "bash-completion", "completions"), "aim"},
		"zsh":        {filepath.Join(dataHome, "zsh", "site-functions"), "_aim"},
		"fish":       {filepath.Join(dataHome, "fish", "vendor_completions.d"), "aim.fish"},
		"powershell": {filepath.Join(dataHome, "powershell", "completions"), "aim.ps1"},
	}

	cmd := &cobra.Command{
		Use:   "completion <shell>",
		Short: "Generate shell completion scripts",
		Long:  "Generate a completion script in the shell's per-user directory under XDG_DATA_HOME.",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("requires exactly one shell: bash, zsh, fish, or powershell")
			}

			if _, ok := targets[args[0]]; !ok {
				return fmt.Errorf("unsupported shell %q: supported shells are bash, zsh, fish, and powershell", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			shell := args[0]
			target := targets[shell]
			customDir := cmd.Flags().Changed("dir")
			cleanDir, err := outputDir(dir, target.dir, customDir)
			if err != nil {
				return err
			}
			if customDir && shell == "bash" {
				target.file = "aim.bash"
			}

			path := filepath.Join(cleanDir, target.file)
			file, err := os.Create(path)
			if err != nil {
				return fmt.Errorf("create completion file %q: %w", path, err)
			}
			defer file.Close()

			switch shell {
			case "bash":
				err = root.GenBashCompletion(file)
			case "zsh":
				err = root.GenZshCompletion(file)
			case "fish":
				err = root.GenFishCompletion(file, true)
			case "powershell":
				err = root.GenPowerShellCompletion(file)
			}
			if err != nil {
				return fmt.Errorf("generate %s completion: %w", shell, err)
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Generated %s completion in %s\n", shell, path)
			return err
		},
	}

	cmd.Flags().StringVar(&dir, "dir", "", "write to this directory instead of the per-user completion directory")

	return cmd
}

func outputDir(dir, defaultDir string, overridden bool) (string, error) {
	if !overridden {
		dir = defaultDir
	} else if dir == "" {
		return "", clienv.UsageError(fmt.Errorf("--dir must not be empty"))
	}

	dir = filepath.Clean(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create output directory %q: %w", dir, err)
	}
	return dir, nil
}
