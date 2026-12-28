package clienv

import (
	"io"

	"github.com/slobbe/appimage-manager/internal/cli/activity"
	"github.com/slobbe/appimage-manager/internal/cli/presentation"
)

type Runtime struct {
	Out    io.Writer
	Err    io.Writer
	Config Config
	Policy presentation.Policy
}

type Config struct {
	JSON           bool
	Yes            bool
	NonInteractive bool
	Color          string
}

func New(out io.Writer, err io.Writer) *Runtime {
	return &Runtime{
		Out:    out,
		Err:    err,
		Config: Config{Color: presentation.ColorAuto},
		Policy: presentation.NewPolicy(),
	}
}

func (r *Runtime) Success(w io.Writer, text string) string {
	return r.style(w, presentation.Green, "✓") + " " + text
}

func (r *Runtime) Emphasis(w io.Writer, text string) string {
	return r.style(w, presentation.Bold, text)
}

func (r *Runtime) Muted(w io.Writer, text string) string {
	return r.style(w, presentation.Dim, text)
}

func (r *Runtime) Accent(w io.Writer, text string) string {
	return r.style(w, presentation.Cyan, text)
}

func (r *Runtime) Warning(w io.Writer, text string) string {
	return r.style(w, presentation.Yellow, "warning:") + " " + text
}

func (r *Runtime) Error(w io.Writer, text string) string {
	return r.style(w, presentation.Red, "error:") + " " + text
}

func (r *Runtime) style(w io.Writer, style presentation.Style, text string) string {
	return r.Policy.Style(w, r.Config.Color, r.Config.JSON, style, text)
}

func (r *Runtime) NewReporter(w io.Writer) *activity.Reporter {
	return activity.NewReporter(w, r.Policy.ActivityEnabled(w, r.Config.JSON), r.Policy.ColorEnabled(w, r.Config.Color, r.Config.JSON))
}
