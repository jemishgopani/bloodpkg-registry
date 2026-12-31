package db

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
)

var ErrNotFound = errors.New("not found")

type Job struct {
	ID       int64
	Kind     string
	Payload  json.RawMessage
	Attempts int
}

type Store interface {
	Ping(ctx context.Context) error
	SearchPackages(ctx context.Context, p model.SearchParams) (model.SearchResult, error)
	GetPackageByCoord(ctx context.Context, coord string) (model.PackageDetail, error)
	ListVersions(ctx context.Context, coord string) ([]model.VersionRecord, []model.TagMutation, error)
	GetVersionByRef(ctx context.Context, coord, ref string) (model.VersionRecord, error)
	ListDependents(ctx context.Context, coord string) ([]model.DependentSummary, error)
	GetStats(ctx context.Context) (model.Stats, error)
	ListIndexEntries(ctx context.Context) ([]model.IndexEntry, error)
	ListRecentTagMutations(ctx context.Context, limit int) ([]model.TagMutationFeedItem, error)
	CreateSubmission(ctx context.Context, repoURL, coord, subpath, note, submitterEmail, submitterHash string) (model.Submission, error)
	CreateReport(ctx context.Context, coord, versionRef, commitSHA, reason, details, reporterHash string) (model.Report, error)

	// Crawler / worker operations
	UpsertPackageSnapshot(ctx context.Context, snap model.PackageSnapshot) (tagMutated bool, err error)
	ListDueSyncCoords(ctx context.Context, limit int) ([]SyncTarget, error)
	ListDueSyncTargets(ctx context.Context, limit int, force bool) ([]SyncTarget, error)
	GetSyncTargetByCoord(ctx context.Context, coord string) (SyncTarget, error)
	RecordSyncOutcome(ctx context.Context, out SyncOutcome) error
	MarkSubmissionStatus(ctx context.Context, id, status, errMsg string) error
	ReparseAll(ctx context.Context, now time.Time) (int, error)

	// Postgres job queue
	EnqueueJob(ctx context.Context, kind string, payload any, dedupeKey string, runAfter time.Time) error
	ClaimNextJob(ctx context.Context, workerID string) (*Job, error)
	CompleteJob(ctx context.Context, id int64) error
	FailJob(ctx context.Context, id int64, errMsg string, retryAfter time.Duration) error
}

type SyncTarget struct {
	PackageID       string
	CanonicalCoord  string
	Owner           string
	Repo            string
	Subpath         string
	ETag            string
	LatestSHA       string
	DefaultBranch   string
	DiscoverySource string
}

type SyncOutcome struct {
	PackageID  string
	Status     string // ok | unchanged | error | missing
	CommitSHA  string
	ETag       string
	HTTPStatus int
	ErrorMsg   string
	Changed    bool
	NextSyncAt time.Time
}
