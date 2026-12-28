package info

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
)

func TestCommandRequiresExactlyOneArg(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "none", args: nil},
		{name: "too many", args: []string{"one", "two"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			service := &fakeService{}
			cmd := NewCommand(clienv.New(stdout, stderr), service)
			cmd.SetOut(stdout)
			cmd.SetErr(stderr)
			cmd.SetArgs(tc.args)

			if err := cmd.ExecuteContext(context.Background()); err == nil || !strings.Contains(err.Error(), "app ID or AppImage path") {
				t.Fatalf("expected ID or path guidance, got %v", err)
			}
			if service.infoCalled {
				t.Fatal("service.Info was called for invalid args")
			}
		})
	}
}

func TestCommandPassesTargetAndPrintsTextInfo(t *testing.T) {
	service := &fakeService{
		infoResult: app.InfoResult{
			ID:         "example-app",
			Name:       "Example App",
			Version:    "1.2.3",
			ExecPath:   "/apps/example-app.AppImage",
			Installed:  true,
			TargetKind: "installed",
		},
	}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cmd := NewCommand(clienv.New(stdout, stderr), service)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"example-app"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext() error = %v", err)
	}

	if got, want := service.infoReq.Target, "example-app"; got != want {
		t.Fatalf("InfoRequest.Target = %q, want %q", got, want)
	}
	output := stdout.String()
	for _, want := range []string{
		"Example App 1.2.3\nID:               example-app",
		"Status:           installed",
		"Exec path:        /apps/example-app.AppImage",
		"Source:           unknown",
		"Update source:    unknown",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("stdout = %q, want it to contain %q", output, want)
		}
	}
}

func TestCommandPrintsPreservedNonGitHubUpdateSourceStatus(t *testing.T) {
	result := app.InfoResult{
		Name:       "Example App",
		Version:    "1.2.3",
		ExecPath:   "/apps/example-app.AppImage",
		TargetKind: "installed",
	}
	result.UpdateSource.Embedded = true
	result.UpdateSource.Kind = "zsync"
	result.UpdateSource.URL = "https://example.test/App.AppImage.zsync"

	service := &fakeService{infoResult: result}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cmd := NewCommand(clienv.New(stdout, stderr), service)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"example-app"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext() error = %v", err)
	}

	output := stdout.String()
	for _, want := range []string{
		"Update source:    zsync",
		"Zsync URL:        https://example.test/App.AppImage.zsync",
		"Update support:   preserved; updates not applied by aim yet",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("stdout = %q, want it to contain %q", output, want)
		}
	}
}

func TestCommandPrintsJSONInfo(t *testing.T) {
	service := &fakeService{
		infoResult: app.InfoResult{
			ID:         "example-app",
			Name:       "Example App",
			Version:    "1.2.3",
			ExecPath:   "/apps/example-app.AppImage",
			Installed:  true,
			TargetKind: "installed",
		},
	}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	rt := clienv.New(stdout, stderr)
	rt.Config.JSON = true
	cmd := NewCommand(rt, service)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"example-app"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext() error = %v", err)
	}

	var payload struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Version    string `json:"version"`
		ExecPath   string `json:"exec_path"`
		Installed  bool   `json:"installed"`
		TargetKind string `json:"target_kind"`
		Source     struct {
			Kind string `json:"kind"`
		} `json:"source"`
		UpdateSource struct {
			Kind string `json:"kind"`
		} `json:"update_source"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; stdout = %q", err, stdout.String())
	}
	if payload.ID != "example-app" || payload.Name != "Example App" || payload.Version != "1.2.3" || payload.ExecPath != "/apps/example-app.AppImage" || !payload.Installed || payload.TargetKind != "installed" {
		t.Fatalf("payload = %#v, want example app info", payload)
	}
	if !jsonContainsTopLevelField(t, stdout.Bytes(), "source") {
		t.Fatalf("stdout = %q, want top-level source field", stdout.String())
	}
	if !jsonContainsTopLevelField(t, stdout.Bytes(), "update_source") {
		t.Fatalf("stdout = %q, want top-level update_source field", stdout.String())
	}
	if got, want := service.infoReq.Target, "example-app"; got != want {
		t.Fatalf("InfoRequest.Target = %q, want %q", got, want)
	}
}

func jsonContainsTopLevelField(t *testing.T, data []byte, field string) bool {
	t.Helper()

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; stdout = %q", err, string(data))
	}
	_, ok := payload[field]
	return ok
}

func TestCommandReturnsServiceError(t *testing.T) {
	wantErr := errors.New("info failed")
	service := &fakeService{infoErr: wantErr}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cmd := NewCommand(clienv.New(stdout, stderr), service)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"example-app"})

	err := cmd.ExecuteContext(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("ExecuteContext() error = %v, want %v", err, wantErr)
	}
}

func TestCommandHelpDescribesInstalledAndLocalAppImages(t *testing.T) {
	cmd := NewCommand(clienv.New(&bytes.Buffer{}, &bytes.Buffer{}), &fakeService{})

	if got, want := cmd.Use, "info <app-id|path>"; got != want {
		t.Fatalf("Use = %q, want %q", got, want)
	}
	for _, want := range []string{"installed AppImage", "local AppImage file", "executing the AppImage", "Only inspect AppImages you trust"} {
		if !strings.Contains(cmd.Long, want) {
			t.Fatalf("Long = %q, want it to contain %q", cmd.Long, want)
		}
	}
}

func TestInfoMutesAlignedLabelsOnly(t *testing.T) {
	out := &bytes.Buffer{}
	rt := clienv.New(out, &bytes.Buffer{})
	rt.Config.Color = "always"
	result := app.InfoResult{Name: "Example", Version: "1.0", Installed: true}
	result.Source.Kind = "local"
	result.Source.LocalFile.IntegratedAt = time.Unix(1, 0)
	if err := writeInfo(out, result, rt); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		rt.Muted(out, "Status:          ") + " installed\n",
		rt.Muted(out, "Installed at:    ") + " 1970-01-01T00:00:01Z\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout = %q, want %q", out.String(), want)
		}
	}
}

func TestLocalInfoWithoutIDOrVersion(t *testing.T) {
	out := &bytes.Buffer{}
	rt := clienv.New(out, &bytes.Buffer{})
	result := app.InfoResult{Name: "Example", ExecPath: "./Example.AppImage"}
	result.Source.Kind = "local"
	result.Source.LocalFile.Path = result.ExecPath
	if err := writeInfo(out, result, rt); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "Example unknown\nStatus:           not installed\n") || !strings.Contains(out.String(), "Original file:    ./Example.AppImage") {
		t.Fatalf("unexpected local info: %q", out.String())
	}
}

func TestCommandPrintsSavedAssetFilters(t *testing.T) {
	for _, jsonOutput := range []bool{false, true} {
		t.Run(strconv.FormatBool(jsonOutput), func(t *testing.T) {
			result := app.InfoResult{ID: "example-app", Name: "Example App"}
			result.UpdateSource.Kind = "github"
			result.UpdateSource.AssetExcludePatterns = []string{"*arm*", "*debug,test*"}
			result.UpdateSource.AssetPreferPatterns = []string{"*portable*", "*one,two*"}
			service := &fakeService{infoResult: result}
			stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
			rt := clienv.New(stdout, stderr)
			rt.Config.JSON = jsonOutput
			cmd := NewCommand(rt, service)
			cmd.SetOut(stdout)
			cmd.SetErr(stderr)
			cmd.SetArgs([]string{"example-app"})
			if err := cmd.ExecuteContext(context.Background()); err != nil {
				t.Fatalf("ExecuteContext() error = %v", err)
			}
			if jsonOutput {
				var payload struct {
					UpdateSource struct {
						Exclude []string `json:"asset_exclude_patterns"`
						Prefer  []string `json:"asset_prefer_patterns"`
					} `json:"update_source"`
				}
				if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(payload.UpdateSource.Exclude, result.UpdateSource.AssetExcludePatterns) || !reflect.DeepEqual(payload.UpdateSource.Prefer, result.UpdateSource.AssetPreferPatterns) {
					t.Fatalf("update_source = %#v, want saved asset filters", payload.UpdateSource)
				}
			} else {
				for _, want := range []string{"Asset exclude:    *arm*", "Asset exclude:    *debug,test*", "Asset prefer:     *portable*", "Asset prefer:     *one,two*"} {
					if !strings.Contains(stdout.String(), want) {
						t.Fatalf("stdout = %q, want %q", stdout.String(), want)
					}
				}
			}
		})
	}
}

func TestCommandOmitsEmptyAssetFilters(t *testing.T) {
	for _, empty := range [][]string{nil, {}} {
		for _, jsonOutput := range []bool{false, true} {
			result := app.InfoResult{ID: "example-app"}
			result.UpdateSource.Kind = "github"
			result.UpdateSource.AssetExcludePatterns = empty
			result.UpdateSource.AssetPreferPatterns = empty
			stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
			rt := clienv.New(stdout, stderr)
			rt.Config.JSON = jsonOutput
			cmd := NewCommand(rt, &fakeService{infoResult: result})
			cmd.SetOut(stdout)
			cmd.SetErr(stderr)
			cmd.SetArgs([]string{"example-app"})
			if err := cmd.ExecuteContext(context.Background()); err != nil {
				t.Fatalf("ExecuteContext() error = %v", err)
			}
			for _, unwanted := range []string{"Asset exclude:", "Asset prefer:", "asset_exclude_patterns", "asset_prefer_patterns"} {
				if strings.Contains(stdout.String(), unwanted) {
					t.Fatalf("stdout = %q, want %q omitted", stdout.String(), unwanted)
				}
			}
		}
	}
}

func TestCommandPrintsSavedTagPattern(t *testing.T) {
	for _, pattern := range []string{"", "Release-[AB]*"} {
		for _, jsonOutput := range []bool{false, true} {
			result := app.InfoResult{ID: "example-app", Name: "Example App"}
			result.UpdateSource.Kind = "github"
			result.UpdateSource.TagPattern = pattern
			stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
			rt := clienv.New(stdout, stderr)
			rt.Config.JSON = jsonOutput
			cmd := NewCommand(rt, &fakeService{infoResult: result})
			cmd.SetOut(stdout)
			cmd.SetErr(stderr)
			cmd.SetArgs([]string{"example-app"})
			if err := cmd.ExecuteContext(context.Background()); err != nil {
				t.Fatalf("ExecuteContext() error = %v", err)
			}
			if jsonOutput {
				var payload struct {
					UpdateSource map[string]json.RawMessage `json:"update_source"`
				}
				if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				value, exists := payload.UpdateSource["tag_pattern"]
				if pattern == "" {
					if exists {
						t.Fatalf("stdout = %q, want tag_pattern omitted", stdout.String())
					}
				} else {
					var got string
					if err := json.Unmarshal(value, &got); err != nil || got != pattern {
						t.Fatalf("tag_pattern = %s, want %q; error = %v", value, pattern, err)
					}
				}
			} else if pattern == "" {
				if strings.Contains(stdout.String(), "Tag pattern:") {
					t.Fatalf("stdout = %q, want Tag pattern omitted", stdout.String())
				}
			} else if !strings.Contains(stdout.String(), "Tag pattern:      "+pattern) {
				t.Fatalf("stdout = %q, want saved tag pattern %q", stdout.String(), pattern)
			}
		}
	}
}

type fakeService struct {
	infoCalled bool
	infoReq    app.InfoRequest
	infoResult app.InfoResult
	infoErr    error
}

var _ service = (*fakeService)(nil)

func (s *fakeService) Info(ctx context.Context, req app.InfoRequest) (app.InfoResult, error) {
	s.infoCalled = true
	s.infoReq = req
	if s.infoErr != nil {
		return app.InfoResult{}, s.infoErr
	}
	return s.infoResult, nil
}
