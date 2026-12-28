package output

import (
	"fmt"
	"io"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
)

func WriteWarnings(rt *clienv.Runtime, w io.Writer, warnings []app.OperationWarning) error {
	for _, warning := range warnings {
		message := warning.Error
		if warning.AppID != "" {
			message = warning.AppID + ": " + message
		}
		if _, err := fmt.Fprintln(w, rt.Warning(w, message)); err != nil {
			return err
		}
	}
	return nil
}
