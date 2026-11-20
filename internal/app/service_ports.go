package app

import (
	"context"
	"time"

	"github.com/slobbe/appimage-manager/internal/domain"
)

type Service interface {
	Diagnose(ctx context.Context, req DiagnoseRequest) (DiagnoseResult, error)
	Add(ctx context.Context, req AddRequest) (AddResult, error)
	Remove(ctx context.Context, req RemoveRequest) error
	Update(ctx context.Context, req UpdateRequest) (UpdateResult, error)
	EditApp(ctx context.Context, req EditAppRequest) (EditAppResult, error)
	List(ctx context.Context, req ListRequest) (ListResult, error)
	Info(ctx context.Context, req InfoRequest) (InfoResult, error)
	SelfUpdate(ctx context.Context, req SelfUpdateRequest) (SelfUpdateResult, error)
	Paths(ctx context.Context, req PathsRequest) (PathsResult, error)
}

type AddRequest struct {
	Path                 string
	GitHubRepo           string
	TagPattern           string
	AssetPattern         string
	AssetExcludePatterns []string
	AssetPreferPatterns  []string
	Prerelease           bool
	Activity             ActivityReporter
}

type AddResult struct {
	App domain.App
}

type RemoveRequest struct {
	Name     string
	Activity ActivityReporter
}

type UpdateRequest struct {
	IgnoreReleaseAge bool
	Target           string
	CheckOnly        bool
	Activity         ActivityReporter
	Confirmation     UpdateConfirmation
}

type UpdateConfirmation interface {
	ConfirmUpdates(ctx context.Context, updates []UpdateCandidate) (bool, error)
}

type UpdateCandidate struct {
	ID             string
	CurrentVersion string
	NewVersion     string
}

type UpdateDeferred struct {
	AppID                  string    `json:"app_id"`
	CurrentVersion         string    `json:"current_version"`
	NewVersion             string    `json:"new_version"`
	PublishedAt            time.Time `json:"published_at"`
	MinimumReleaseAgeHours int64     `json:"minimum_release_age_hours"`
}

type UpdateFailure struct {
	AppID string `json:"app_id"`
	Error string `json:"error"`
}

type UpdateSkipReason string

const (
	UpdateSkipReasonNoSource          UpdateSkipReason = "no_update_source"
	UpdateSkipReasonInvalidSource     UpdateSkipReason = "invalid_update_source"
	UpdateSkipReasonUnsupportedSource UpdateSkipReason = "unsupported_update_source"
)

type UpdateSkip struct {
	AppID      string           `json:"app_id"`
	Reason     UpdateSkipReason `json:"reason"`
	SourceKind string           `json:"source_kind,omitempty"`
}

type OperationWarning struct {
	AppID string `json:"app_id,omitempty"`
	Kind  string `json:"kind"`
	Error string `json:"error"`
}

type UpdateResult struct {
	Applied      bool
	Checked      int
	AppliedCount int
	Updates      []UpdateCandidate
	Deferred     []UpdateDeferred
	Failures     []UpdateFailure
	Skipped      []UpdateSkip
	Warnings     []OperationWarning
}

type EditAppRequest struct {
	ID          string
	NewID       *string
	AutoID      bool
	GitHubRepo  *string
	Embedded    bool
	ClearSource bool

	AssetPattern *string
	TagPattern   *string
	Prerelease   *bool
	// In a partial edit, nil slices preserve the current rules; empty slices clear them.
	AssetExcludePatterns []string
	AssetPreferPatterns  []string
	Activity             ActivityReporter
}

type EditAppResult struct {
	ID            string
	PreviousID    string // Empty unless the app was renamed.
	ChangedFields []string
	Warnings      []OperationWarning
}

type ListRequest struct{}

type ListResult struct {
	Items []ListItem `json:"items"`
}

type ListItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

type InfoRequest struct {
	Target string
}

type InfoResult struct {
	ID           string
	Name         string
	Version      string
	ExecPath     string
	Installed    bool
	TargetKind   string
	Source       domain.Source
	UpdateSource domain.UpdateSource
}

type SelfUpdateRequest struct {
	Prerelease   bool
	Activity     ActivityReporter
	Confirmation SelfUpdateConfirmation
}

type SelfUpdateConfirmation interface {
	ConfirmSelfUpdate(ctx context.Context, update SelfUpdateCandidate) (bool, error)
}

type SelfUpdateCandidate struct {
	CurrentVersion string
	NewVersion     string
	AssetName      string
	AssetSizeBytes int64
}

type SelfUpdateResult struct {
	Applied bool
	Update  SelfUpdateCandidate
}

type PathsRequest struct{}

type PathsResult struct {
	ConfigFile  string `json:"config_file"`
	AppImageDir string `json:"appimage_dir"`
	DesktopDir  string `json:"desktop_dir"`
	IconDir     string `json:"icon_dir"`
}
