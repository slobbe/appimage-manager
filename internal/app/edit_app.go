package app

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/slobbe/appimage-manager/internal/domain"
)

func (s *service) EditApp(ctx context.Context, req EditAppRequest) (EditAppResult, error) {
	if err := ctx.Err(); err != nil {
		return EditAppResult{}, err
	}
	id := strings.TrimSpace(req.ID)
	if id == "" {
		return EditAppResult{}, errors.New("app id is required")
	}
	var targetID string
	if req.NewID != nil {
		if req.AutoID {
			return EditAppResult{}, errors.New("provide either an explicit app id or auto id, not both")
		}
		targetID = domain.Slugify(strings.TrimSpace(*req.NewID))
		if targetID == "" {
			return EditAppResult{}, errors.New("new app id is required")
		}
	}

	hasFilters := req.AssetPattern != nil || req.TagPattern != nil || req.Prerelease != nil ||
		req.AssetExcludePatterns != nil || req.AssetPreferPatterns != nil
	if (req.GitHubRepo != nil && (req.Embedded || req.ClearSource)) || (req.Embedded && req.ClearSource) {
		return EditAppResult{}, errors.New("provide only one of github repo, embedded update source, or clear source")
	}
	if hasFilters && (req.Embedded || req.ClearSource) {
		return EditAppResult{}, errors.New("update filters require github repo and cannot be used with embedded or clear source")
	}

	var source domain.UpdateSource
	if req.GitHubRepo != nil {
		source = domain.NewGitHubUpdateSource(*req.GitHubRepo, false)
		if err := applyEditFilters(&source, req); err != nil {
			return EditAppResult{}, err
		}
	}

	unlock, err := s.mutations.Lock(ctx)
	if err != nil {
		return EditAppResult{}, err
	}
	defer unlock()

	activity := req.Activity
	if activity == nil {
		activity = NoopActivityReporter{}
	}
	// Only ID edits can require desktop integration.
	var task ActivityTask = NoopActivityTask{}
	if req.AutoID || req.NewID != nil {
		task = activity.Start(ctx, Activity{Kind: ActivityKindIntegrating, AppID: id})
	}
	result, err := s.editApp(ctx, req, id, targetID, source, hasFilters)
	if err != nil {
		task.Fail(err)
		return EditAppResult{}, err
	}
	task.Done("")
	return result, nil
}

func (s *service) editApp(ctx context.Context, req EditAppRequest, id, targetID string, source domain.UpdateSource, hasFilters bool) (EditAppResult, error) {
	installed, err := s.apps.Find(ctx, id)
	if err != nil {
		return EditAppResult{}, err
	}
	if targetID == "" {
		targetID = installed.ID
	}

	previousSource := installed.UpdateSource
	replaceSource := req.GitHubRepo != nil || req.Embedded || req.ClearSource
	if !replaceSource {
		source = previousSource
		if hasFilters {
			if source.Kind != domain.UpdateSourceKindGitHub || source.Embedded {
				return EditAppResult{}, errors.New("update filters require a non-embedded GitHub update source")
			}
			if err := applyEditFilters(&source, req); err != nil {
				return EditAppResult{}, err
			}
		}
	}

	var desktopEntry domain.DesktopEntry
	needsDesktopEntry := req.AutoID || targetID != installed.ID
	if needsDesktopEntry || req.Embedded {
		var updateInfo string
		desktopEntry, updateInfo, err = s.inspectInstalledAppImageForEdit(ctx, installed.AppImagePath, needsDesktopEntry)
		if err != nil {
			return EditAppResult{}, err
		}
		if req.Embedded {
			source = domain.NewEmbeddedUpdateSource(updateInfo)
			if !source.Embedded {
				return EditAppResult{}, errors.New("embedded update information not found")
			}
		}
	}
	if req.AutoID {
		metadata := domain.NewAppFromDesktopEntry(desktopEntry, domain.AppInput{AppImagePath: installed.AppImagePath})
		targetID = domain.Slugify(metadata.ID)
		if targetID == "" {
			return EditAppResult{}, errors.New("new app id is required")
		}
	}

	result := EditAppResult{ID: targetID}
	if targetID != installed.ID {
		result.PreviousID = installed.ID
		result.ChangedFields = append(result.ChangedFields, "id")
	}
	if replaceSource {
		if !sameUpdateSource(previousSource, source) {
			result.ChangedFields = append(result.ChangedFields, "update-source")
		}
	} else if hasFilters {
		result.ChangedFields = append(result.ChangedFields, changedEditFilters(previousSource, source)...)
	}

	if result.PreviousID != "" {
		return s.renameApp(ctx, installed, desktopEntry, source, result)
	}
	if len(result.ChangedFields) != 0 {
		installed.UpdateSource = source
		if err := s.apps.Save(ctx, installed); err != nil {
			return EditAppResult{}, err
		}
	}
	return result, nil
}

func applyEditFilters(source *domain.UpdateSource, req EditAppRequest) error {
	if req.AssetPattern != nil {
		source.AssetPattern = strings.TrimSpace(*req.AssetPattern)
	}
	if req.TagPattern != nil {
		source.TagPattern = strings.TrimSpace(*req.TagPattern)
	}
	if req.Prerelease != nil {
		source.Prerelease = *req.Prerelease
	}
	if req.AssetExcludePatterns != nil {
		source.AssetExcludePatterns = append([]string(nil), req.AssetExcludePatterns...)
	}
	if req.AssetPreferPatterns != nil {
		source.AssetPreferPatterns = append([]string(nil), req.AssetPreferPatterns...)
	}

	if !validGitHubRepo(source.Repo) {
		return errors.New("github repo must be in owner/repo format")
	}
	if err := validateGitHubTagPattern(source.Repo, source.TagPattern); err != nil {
		return err
	}
	return validateGitHubAssetSelection(githubAssetSelection{
		pattern:         source.AssetPattern,
		excludePatterns: source.AssetExcludePatterns,
		preferPatterns:  source.AssetPreferPatterns,
	})
}

func changedEditFilters(before, after domain.UpdateSource) []string {
	var changed []string
	if before.AssetPattern != after.AssetPattern {
		changed = append(changed, "asset")
	}
	if before.TagPattern != after.TagPattern {
		changed = append(changed, "tag-pattern")
	}
	if before.Prerelease != after.Prerelease {
		changed = append(changed, "prerelease")
	}
	if !slices.Equal(before.AssetExcludePatterns, after.AssetExcludePatterns) {
		changed = append(changed, "exclude")
	}
	if !slices.Equal(before.AssetPreferPatterns, after.AssetPreferPatterns) {
		changed = append(changed, "prefer")
	}
	return changed
}

func sameUpdateSource(before, after domain.UpdateSource) bool {
	if !slices.Equal(before.AssetExcludePatterns, after.AssetExcludePatterns) || !slices.Equal(before.AssetPreferPatterns, after.AssetPreferPatterns) {
		return false
	}
	before.AssetExcludePatterns, after.AssetExcludePatterns = nil, nil
	before.AssetPreferPatterns, after.AssetPreferPatterns = nil, nil
	return reflect.DeepEqual(before, after)
}

func (s *service) inspectInstalledAppImageForEdit(ctx context.Context, path string, needsDesktopEntry bool) (domain.DesktopEntry, string, error) {
	if strings.TrimSpace(path) == "" {
		return domain.DesktopEntry{}, "", errors.New("installed appimage path is required")
	}
	workspacePath, cleanup, err := createWorkspace(ctx)
	if err != nil {
		return domain.DesktopEntry{}, "", err
	}
	defer cleanup()

	extraction, err := s.appImages.Extract(ctx, path, filepath.Join(workspacePath, "extract"))
	if err != nil {
		return domain.DesktopEntry{}, "", err
	}
	if !needsDesktopEntry {
		return domain.DesktopEntry{}, extraction.UpdateInfo, nil
	}
	desktopFile, err := s.desktopEntries.Discover(ctx, extraction.RootDir)
	if err != nil {
		return domain.DesktopEntry{}, "", err
	}
	entry, err := domain.ParseDesktopEntry(desktopFile.Content)
	return entry, extraction.UpdateInfo, err
}
