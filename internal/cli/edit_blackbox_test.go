package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/slobbe/appimage-manager/internal/app"
	"github.com/slobbe/appimage-manager/internal/cli/clienv"
)

func TestExecuteEditRequests(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want app.EditAppRequest
	}{
		{"rename only", []string{"--id", "new-id"}, app.EditAppRequest{NewID: new("new-id")}},
		{"auto ID and embedded source", []string{"--auto-id", "--embedded"}, app.EditAppRequest{AutoID: true, Embedded: true}},
		{"clear source", []string{"--clear-source"}, app.EditAppRequest{ClearSource: true}},
		{"replace GitHub source without filters", []string{"--github", "owner/repo"}, app.EditAppRequest{GitHubRepo: new("owner/repo")}},
		{"replace source with ordered filters", []string{"--github", "owner/repo", "--asset", "*.AppImage", "--tag-pattern", "v2.*", "--prerelease=true", "--exclude", "*arm*", "--exclude", "*debug,test*", "--prefer", "*portable*", "--prefer", "*one,two*"}, app.EditAppRequest{
			GitHubRepo: new("owner/repo"), AssetPattern: new("*.AppImage"), TagPattern: new("v2.*"), Prerelease: new(true),
			AssetExcludePatterns: []string{"*arm*", "*debug,test*"}, AssetPreferPatterns: []string{"*portable*", "*one,two*"},
		}},
		{"patch saved filters with explicit clears", []string{"--asset", "", "--tag-pattern=", "--prerelease=false", "--clear-exclude", "--clear-prefer"}, app.EditAppRequest{
			AssetPattern: new(""), TagPattern: new(""), Prerelease: new(false), AssetExcludePatterns: []string{}, AssetPreferPatterns: []string{},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &editService{result: app.EditAppResult{ID: "example"}}
			args := append([]string{"--non-interactive", "edit", "example"}, tc.args...)
			code, stdout, stderr := execute(t, t.Context(), args, service)
			if code != clienv.ExitSuccess || stdout != "No changes for example.\n" || stderr != "" {
				t.Fatalf("execute = (%d, %q, %q), want successful no-op", code, stdout, stderr)
			}
			got := service.request
			if service.calls != 1 || got.Activity == nil {
				t.Fatalf("EditApp calls = %d, Activity = %v", service.calls, got.Activity)
			}
			got.Activity = nil
			tc.want.ID = "example"
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("request = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestExecuteEditRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"edit"}, "accepts 1 arg"},
		{[]string{"edit", " "}, "app id is required"},
		{[]string{"edit", "old", "extra"}, "accepts 1 arg"},
		{[]string{"edit", "old", "--json"}, "specify at least one edit option"},
		{[]string{"edit", "old", "--id="}, "--id must not be empty"},
		{[]string{"edit", "old", "--github="}, "owner/repo"},
		{[]string{"edit", "old", "--id=new", "--auto-id"}, "none of the others"},
		{[]string{"edit", "old", "--github=owner/repo", "--embedded"}, "none of the others"},
		{[]string{"edit", "old", "--github=owner/repo", "--clear-source"}, "none of the others"},
		{[]string{"edit", "old", "--embedded", "--clear-source"}, "none of the others"},
		{[]string{"edit", "old", "--embedded", "--asset="}, "--asset cannot be combined"},
		{[]string{"edit", "old", "--clear-source", "--prerelease=false"}, "--prerelease cannot be combined"},
		{[]string{"edit", "old", "--prerelease"}, "flag needs an argument: --prerelease"},
		{[]string{"edit", "old", "--prerelease=yes"}, "--prerelease must be true or false"},
		{[]string{"edit", "old", "--clear-source", "--clear-prefer"}, "--clear-prefer cannot be combined"},
		{[]string{"edit", "old", "--exclude=arm*", "--clear-exclude"}, "none of the others"},
		{[]string{"edit", "old", "--prefer=x86*", "--clear-prefer"}, "none of the others"},
		{[]string{"edit", "old", "--exclude="}, "--exclude pattern must not be empty"},
		{[]string{"edit", "old", "--prefer=valid*", "--prefer= \t "}, "--prefer pattern must not be empty"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			service := &editService{}
			code, stdout, stderr := execute(t, t.Context(), tc.args, service)
			if code != clienv.ExitUsage || stdout != "" || !strings.Contains(stderr, tc.want) || service.calls != 0 {
				t.Fatalf("execute = (%d, %q, %q), calls = %d; want usage error containing %q and no call", code, stdout, stderr, service.calls, tc.want)
			}
		})
	}
}

func TestExecuteEditOutput(t *testing.T) {
	result := app.EditAppResult{
		ID: "new", PreviousID: "old", ChangedFields: []string{"id", "update_source"},
		Warnings: []app.OperationWarning{{AppID: "new", Kind: "cleanup", Error: "could not remove old file"}},
	}
	service := &editService{result: result}
	args := []string{"edit", "old", "--id=new", "--clear-source"}
	code, stdout, stderr := execute(t, t.Context(), args, service)
	if code != clienv.ExitSuccess || stdout != "Edited new (previous ID: old). Changed fields: id, update_source.\n" ||
		stderr != "Warning [new, cleanup]: could not remove old file\n" {
		t.Fatalf("text execute = (%d, %q, %q)", code, stdout, stderr)
	}

	for _, tc := range []struct {
		name   string
		args   []string
		result app.EditAppResult
		want   string
	}{
		{"rename with warnings", args, result,
			`{"status":"changed_with_warnings","action":"edit","id":"new","previous_id":"old","changed_fields":["id","update_source"],"warnings":[{"app_id":"new","kind":"cleanup","error":"could not remove old file"}]}`},
		{"no-op", []string{"edit", "old", "--id=old"}, app.EditAppResult{ID: "old"},
			`{"status":"unchanged","action":"edit","id":"old","changed_fields":[],"warnings":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := execute(t, t.Context(), append([]string{"--json"}, tc.args...), &editService{result: tc.result})
			var got, want map[string]any
			if code != clienv.ExitSuccess || stderr != "" || json.Unmarshal([]byte(stdout), &got) != nil ||
				json.Unmarshal([]byte(tc.want), &want) != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("JSON execute = (%d, %q, %q), want %s", code, stdout, stderr, tc.want)
			}
		})
	}

	service.err = errors.New("edit failed")
	code, stdout, stderr = execute(t, t.Context(), append([]string{"--json"}, args...), service)
	if code != clienv.ExitFailure || stdout != "" || stderr != "edit failed\n" {
		t.Fatalf("failed edit = (%d, %q, %q)", code, stdout, stderr)
	}
}

func TestEditReplacesLegacyCommandsInHelpAndManPages(t *testing.T) {
	service := &editService{}
	code, stdout, stderr := execute(t, t.Context(), []string{"help", "edit"}, service)
	if code != clienv.ExitSuccess || stderr != "" || !strings.Contains(stdout, "aim edit <current-id>") {
		t.Fatalf("edit help = (%d, %q, %q)", code, stdout, stderr)
	}

	dir := t.TempDir()
	code, stdout, stderr = execute(t, t.Context(), []string{"gen", "man", "--dir", dir}, service)
	if code != clienv.ExitSuccess || stderr != "" {
		t.Fatalf("man generation = (%d, %q, %q)", code, stdout, stderr)
	}
	if page, err := os.ReadFile(filepath.Join(dir, "aim-edit.1")); err != nil || !strings.Contains(string(page), "--clear-source") {
		t.Fatalf("edit man page missing --clear-source: %v\n%s", err, page)
	}
	if page, err := os.ReadFile(filepath.Join(dir, "aim-update.1")); err != nil || !strings.Contains(string(page), "--check") || strings.Contains(string(page), "--github") {
		t.Fatalf("update man page should show --check but not --github: %v\n%s", err, page)
	}
	if _, err := os.Stat(filepath.Join(dir, "aim-id.1")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old ID man page should not exist; stat error = %v", err)
	}

	for _, args := range [][]string{
		{"id", "old", "--auto"}, {"update", "--set=old"}, {"update", "--unset=old"},
		{"update", "--github=owner/repo"}, {"update", "--asset="}, {"update", "--tag-pattern="},
		{"update", "--exclude=arm*"}, {"update", "--prefer=x86*"}, {"update", "--embedded"}, {"update", "--prerelease=false"},
	} {
		code, stdout, stderr := execute(t, t.Context(), args, service)
		if code != clienv.ExitUsage || stdout != "" || !strings.Contains(stderr, "unknown ") {
			t.Errorf("%v = (%d, %q, %q), want unknown command or flag", args, code, stdout, stderr)
		}
	}
}

type editService struct {
	app.Service
	request app.EditAppRequest
	result  app.EditAppResult
	calls   int
	err     error
}

func (s *editService) EditApp(_ context.Context, req app.EditAppRequest) (app.EditAppResult, error) {
	s.calls++
	s.request = req
	return s.result, s.err
}
