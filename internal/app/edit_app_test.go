package app

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/slobbe/appimage-manager/internal/domain"
)

func TestServiceEditAppClearsScalarsAndSkipsUnchangedFields(t *testing.T) {
	t.Parallel()

	deps := integrationTestDeps()
	installed := testInstalledApp(t)
	installed.UpdateSource = domain.NewGitHubUpdateSource("owner/repo", true)
	installed.UpdateSource.AssetPattern = "Example*.AppImage"
	installed.UpdateSource.TagPattern = "v2.*"
	installed.UpdateSource.AssetPreferPatterns = []string{"*portable*"}
	deps.apps.findApp = installed
	service, err := NewService(deps.ServiceDeps)
	if err != nil {
		t.Fatal(err)
	}

	req := EditAppRequest{ID: installed.ID, AssetPattern: new(""), TagPattern: new(" v2.* "), Prerelease: new(false)}
	result, err := service.EditApp(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if result.ID != installed.ID || result.PreviousID != "" || !reflect.DeepEqual(result.ChangedFields, []string{"asset", "prerelease"}) {
		t.Fatalf("EditApp() = %#v, want only asset and prerelease changed", result)
	}
	want := installed.UpdateSource
	want.AssetPattern, want.Prerelease = "", false
	if got := deps.saved.App.UpdateSource; !reflect.DeepEqual(got, want) {
		t.Fatalf("saved UpdateSource = %#v, want %#v", got, want)
	}
	deps.apps.findApp = deps.saved.App
	result, err = service.EditApp(context.Background(), req)
	if err != nil || len(result.ChangedFields) != 0 {
		t.Fatalf("repeating EditApp() = %#v, %v; want no changes or error", result, err)
	}
	if deps.apps.saveCalls != 1 || deps.apps.replaceCalls != 0 || deps.appImages.appImagePath != "" {
		t.Fatalf("Save=%d, ReplaceID=%d, extraction=%q; want 1, 0, and no extraction", deps.apps.saveCalls, deps.apps.replaceCalls, deps.appImages.appImagePath)
	}
}

func TestServiceEditAppRejectsInvalidCombinedEditsBeforeChangingArtifacts(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		req    EditAppRequest
		source domain.UpdateSource
		want   string
	}{
		{name: "exclusive modes", req: EditAppRequest{GitHubRepo: new("owner/repo"), Embedded: true}, want: "provide only one"},
		{name: "clear with empty filter", req: EditAppRequest{ClearSource: true, AssetExcludePatterns: []string{}}, want: "cannot be used"},
		{name: "embedded with false filter", req: EditAppRequest{Embedded: true, Prerelease: new(false)}, want: "cannot be used"},
		{name: "partial without source", req: EditAppRequest{TagPattern: new("v2.*")}, want: "non-embedded GitHub"},
		{name: "partial with embedded GitHub", req: EditAppRequest{TagPattern: new("v2.*")}, source: domain.NewEmbeddedUpdateSource("gh-releases-zsync|owner|repo|latest|Example.AppImage.zsync"), want: "non-embedded GitHub"},
		{name: "invalid partial pattern", req: EditAppRequest{TagPattern: new("v*[")}, source: domain.NewGitHubUpdateSource("owner/repo", false), want: "invalid GitHub tag pattern"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			deps := integrationTestDeps()
			installed := testInstalledApp(t)
			installed.UpdateSource = tc.source
			deps.apps.findApps = map[string]domain.App{installed.ID: installed}
			service, err := NewService(deps.ServiceDeps)
			if err != nil {
				t.Fatal(err)
			}
			req := tc.req
			req.ID, req.NewID = installed.ID, new("custom-id")
			_, err = service.EditApp(context.Background(), req)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("EditApp() error = %v, want %q", err, tc.want)
			}
			if deps.apps.saveCalls != 0 || deps.apps.replaceCalls != 0 || len(deps.artifactBackups.paths) != 0 || deps.appImageInstaller.called || len(deps.artifactRemover.paths) != 0 {
				t.Fatal("invalid edit wrote app state or changed artifacts")
			}
		})
	}
}
