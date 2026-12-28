package info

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
	Info(ctx context.Context, req app.InfoRequest) (app.InfoResult, error)
}

func NewCommand(rt *clienv.Runtime, service service) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info <app-id|path>",
		Short: "Show details for an installed or local AppImage",
		Long: `Show an installed AppImage by ID or inspect a local AppImage file by path.
Local inspection reads metadata by executing the AppImage. Only inspect AppImages you trust.`,
		Example: `  aim info example
  aim info ./Example.AppImage`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("provide one app ID or AppImage path; run 'aim list' to see installed AppImages")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			req := app.InfoRequest{
				Target: args[0],
			}

			result, err := service.Info(cmd.Context(), req)
			if err != nil {
				return err
			}

			return output.Write(
				cmd.OutOrStdout(),
				rt.Config.JSON,
				output.InfoResultJSON(result),
				func(w io.Writer) error {
					return writeInfo(w, result, rt)
				},
			)
		},
	}

	return cmd
}

func writeInfo(w io.Writer, result app.InfoResult, rt *clienv.Runtime) error {
	writer := &infoWriter{w: w, rt: rt}
	writer.line(rt.Emphasis(w, title(result)))
	if result.ID != "" {
		writer.field("ID:", result.ID)
	}
	writeInstallationStatus(writer, result)
	writer.field("Exec path:", result.ExecPath)
	writeSource(writer, result)
	writeUpdateSource(writer, result)
	return writer.err
}

type infoWriter struct {
	w   io.Writer
	rt  *clienv.Runtime
	err error
}

func (w *infoWriter) line(value string) {
	if w.err == nil {
		_, w.err = fmt.Fprintln(w.w, value)
	}
}

func (w *infoWriter) field(label string, value any) {
	if w.err == nil {
		_, w.err = fmt.Fprintf(w.w, "%s %v\n", w.rt.Muted(w.w, fmt.Sprintf("%-17s", label)), value)
	}
}

func writeInstallationStatus(w *infoWriter, result app.InfoResult) {
	status := "not installed"
	if result.Installed {
		status = "installed"
	}
	w.field("Status:", status)
}

func title(result app.InfoResult) string {
	version := result.Version
	if version == "" {
		version = "unknown"
	}

	return result.Name + " " + version
}

func writeSource(w *infoWriter, info app.InfoResult) {
	source := info.Source
	kind := string(source.Kind)
	if kind == "" {
		kind = "unknown"
	}
	w.field("Source:", kind)

	switch string(source.Kind) {
	case "local":
		w.field("Original file:", source.LocalFile.Path)
		if !source.LocalFile.IntegratedAt.IsZero() {
			w.field("Installed at:", output.FormatSourceTime(source.LocalFile.IntegratedAt))
		}
	case "github":
		w.field("Repository:", source.GitHubRelease.Repo)
		w.field("Release tag:", source.GitHubRelease.Tag)
		w.field("Asset:", source.GitHubRelease.Asset)
		if !source.GitHubRelease.DownloadedAt.IsZero() {
			w.field("Downloaded at:", output.FormatSourceTime(source.GitHubRelease.DownloadedAt))
		}
	}
}

func writeUpdateSource(w *infoWriter, info app.InfoResult) {
	source := info.UpdateSource
	kind := string(source.Kind)
	if kind == "" {
		kind = "unknown"
	}
	w.field("Update source:", kind)
	w.field("Embedded update:", source.Embedded)
	if source.Raw != "" {
		w.field("Raw update:", source.Raw)
	}
	if source.Transport != "" {
		w.field("Transport:", source.Transport)
	}
	switch string(source.Kind) {
	case "github":
		w.field("Update repo:", source.Repo)
		if source.ReleaseTag != "" {
			w.field("Release tag:", source.ReleaseTag)
		}
		if source.TagPattern != "" {
			w.field("Tag pattern:", source.TagPattern)
		}
		if source.AssetPattern != "" {
			w.field("Asset pattern:", source.AssetPattern)
		}
		for _, pattern := range source.AssetExcludePatterns {
			w.field("Asset exclude:", pattern)
		}
		for _, pattern := range source.AssetPreferPatterns {
			w.field("Asset prefer:", pattern)
		}
		if source.ZsyncAssetPattern != "" {
			w.field("Zsync pattern:", source.ZsyncAssetPattern)
		}
		w.field("Prereleases:", source.Prerelease)
	case "local_file":
		w.field("Update path:", source.Path)
		writePreservedUpdateSourceStatus(w)
	case "zsync":
		w.field("Zsync URL:", source.URL)
		writePreservedUpdateSourceStatus(w)
	case "unsupported":
		writePreservedUpdateSourceStatus(w)
	}
}

func writePreservedUpdateSourceStatus(w *infoWriter) {
	w.field("Update support:", "preserved; updates not applied by aim yet")
}
