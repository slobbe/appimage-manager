package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/slobbe/appimage-manager/internal/cli/clienv"
)

func WriteNoApps(rt *clienv.Runtime, w io.Writer) error {
	_, err := fmt.Fprintf(w, "No AppImages installed.\nRun %s to install one.\n", rt.Accent(w, "aim add ./Example.AppImage"))
	return err
}

func Write(w io.Writer, asJSON bool, jsonValue any, writeText func(io.Writer) error) error {
	if asJSON {
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(jsonValue)
	}

	return writeText(w)
}
