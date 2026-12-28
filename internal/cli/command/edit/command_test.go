package edit

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
)

func TestEditGuidance(t *testing.T) {
	cmd := NewCommand(clienv.New(&bytes.Buffer{}, &bytes.Buffer{}), nil)
	if err := cmd.Args(cmd, nil); err == nil || !strings.Contains(err.Error(), "aim list") {
		t.Fatalf("expected app ID guidance, got %v", err)
	}
	if !strings.Contains(cmd.Example, "aim edit example --id ") {
		t.Fatalf("missing rename example: %q", cmd.Example)
	}
	code, err := clienv.ResolveExit(cmd.RunE(cmd, []string{"example"}))
	if code != clienv.ExitUsage || err == nil || !strings.Contains(err.Error(), "--id") {
		t.Fatalf("missing edit option: code = %d, error = %v", code, err)
	}
}

func TestEditResults(t *testing.T) {
	for _, tc := range []struct {
		result app.EditAppResult
		want   string
	}{
		{app.EditAppResult{ID: "new", PreviousID: "old", ChangedFields: []string{"id"}}, "✓ Renamed old → new\n"},
		{app.EditAppResult{ID: "example", ChangedFields: []string{"update_source"}}, "✓ Changed update source for example\n"},
		{app.EditAppResult{ID: "example"}, "No changes for example.\n"},
	} {
		out, stderr := &bytes.Buffer{}, &bytes.Buffer{}
		rt := clienv.New(out, stderr)
		cmd := NewCommand(rt, nil)
		cmd.SetOut(out)
		cmd.SetErr(stderr)
		if err := writeResult(cmd, rt, tc.result); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != tc.want {
			t.Errorf("stdout = %q, want %q", got, tc.want)
		}
	}
}

func TestRenameJSONRetainsChangedFields(t *testing.T) {
	out, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	rt := clienv.New(out, stderr)
	rt.Config.JSON = true
	cmd := NewCommand(rt, nil)
	cmd.SetOut(out)
	cmd.SetErr(stderr)
	result := app.EditAppResult{ID: "new", PreviousID: "old", ChangedFields: []string{"id", "update_source"}}
	if err := writeResult(cmd, rt, result); err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Status        string   `json:"status"`
		ID            string   `json:"id"`
		PreviousID    string   `json:"previous_id"`
		ChangedFields []string `json:"changed_fields"`
	}
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Status != "changed" || payload.ID != "new" || payload.PreviousID != "old" || strings.Join(payload.ChangedFields, ",") != "id,update_source" {
		t.Fatalf("unexpected edit JSON: %s", out)
	}
}
