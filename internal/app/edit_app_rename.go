package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/slobbe/appimage-manager/internal/domain"
)

func (s *service) renameApp(ctx context.Context, installedApp domain.App, desktopEntry domain.DesktopEntry, updateSource domain.UpdateSource, edit EditAppResult) (result EditAppResult, resultErr error) {
	targetID := edit.ID
	if _, err := s.apps.Find(ctx, targetID); err == nil {
		return EditAppResult{}, fmt.Errorf("app id %q already exists", targetID)
	} else if !errors.Is(err, ErrAppNotFound) {
		return EditAppResult{}, err
	}

	destinations, err := s.installationDestinations(installedApp.IconPath, targetID)
	if err != nil {
		return EditAppResult{}, err
	}
	existing, err := s.artifactBackups.Existing(ctx, destinations)
	if err != nil {
		return EditAppResult{}, fmt.Errorf("inspect destinations for %s: %w", targetID, err)
	}
	if len(existing) > 0 {
		return EditAppResult{}, fmt.Errorf("cannot change app id to %q: destination artifacts already exist", targetID)
	}

	var rollback rollbackStack
	committed := false
	backup, err := s.artifactBackups.Backup(ctx, destinations)
	if err != nil {
		return EditAppResult{}, fmt.Errorf("back up existing artifacts for %s: %w", targetID, err)
	}
	defer func() {
		if !committed {
			rollbackErr := rollback.run(ctx)
			resultErr = errors.Join(resultErr, rollbackErr)
			if rollbackErr != nil {
				resultErr = errors.Join(resultErr, fmt.Errorf("artifact backup retained at %q", backup.Location()))
				return
			}
		}
		if err := backup.Close(); err != nil {
			if committed {
				result.Warnings = append(result.Warnings, operationWarning(targetID, "backup-cleanup", err))
				return
			}
			resultErr = errors.Join(resultErr, fmt.Errorf("discard artifact backup: %w", err))
		}
	}()
	rollback.add(backup.Restore)

	installedAppImagePath, err := s.appImageInstaller.Install(ctx, installedApp.AppImagePath, targetID)
	if err != nil {
		return EditAppResult{}, err
	}
	rollback.add(func(ctx context.Context) error {
		return removeInstalledArtifact(ctx, installedAppImagePath, s.artifactRemover)
	})

	installedIconPath, err := s.iconInstaller.Install(ctx, installedApp.IconPath, targetID)
	if err != nil {
		return EditAppResult{}, err
	}
	rollback.add(func(ctx context.Context) error {
		return removeInstalledArtifact(ctx, installedIconPath, s.artifactRemover)
	})

	updatedDesktopEntry := desktopEntry.
		WithExec(installedAppImagePath).
		WithIcon(installedIconPath)
	installedDesktopEntryPath, err := s.desktopEntryInstaller.Install(ctx, targetID, updatedDesktopEntry.Bytes())
	if err != nil {
		return EditAppResult{}, err
	}
	rollback.add(func(ctx context.Context) error {
		return removeInstalledArtifact(ctx, installedDesktopEntryPath, s.artifactRemover)
	})

	updatedApp := domain.NewAppFromDesktopEntry(desktopEntry, domain.AppInput{
		ID:               targetID,
		AppImagePath:     installedAppImagePath,
		DesktopEntryPath: installedDesktopEntryPath,
		IconPath:         installedIconPath,
		Source:           installedApp.Source,
		UpdateSource:     updateSource,
	})
	if err := s.apps.ReplaceID(ctx, installedApp.ID, updatedApp); err != nil {
		return EditAppResult{}, err
	}
	committed = true
	result = edit

	if err := s.removeReplacedArtifacts(ctx, installedApp, updatedApp); err != nil {
		result.Warnings = append(result.Warnings, operationWarning(updatedApp.ID, "replaced-artifact-cleanup", err))
	}
	if s.desktopIntegrationRefresher != nil {
		if err := s.desktopIntegrationRefresher.Refresh(ctx); err != nil {
			result.Warnings = append(result.Warnings, operationWarning(updatedApp.ID, "desktop-refresh", err))
		}
	}

	return result, nil
}
