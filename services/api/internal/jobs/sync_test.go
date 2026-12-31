package jobs

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/db"
	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
	"github.com/bloodpkg/bloodpkg/services/api/internal/source"
)

const (
	shaA = "1111111111111111111111111111111111111111"
	shaB = "2222222222222222222222222222222222222222"
)

type stubSyncStore struct {
	db.Store
	targets   []db.SyncTarget
	outcomes  []db.SyncOutcome
	upserted  []model.PackageSnapshot
}

func (s *stubSyncStore) ListDueSyncTargets(context.Context, int, bool) ([]db.SyncTarget, error) {
	return s.targets, nil
}
func (s *stubSyncStore) GetSyncTargetByCoord(_ context.Context, coord string) (db.SyncTarget, error) {
	for _, t := range s.targets {
		if t.CanonicalCoord == coord {
			return t, nil
		}
	}
	return db.SyncTarget{}, db.ErrNotFound
}
func (s *stubSyncStore) RecordSyncOutcome(_ context.Context, out db.SyncOutcome) error {
	s.outcomes = append(s.outcomes, out)
	return nil
}
func (s *stubSyncStore) UpsertPackageSnapshot(_ context.Context, snap model.PackageSnapshot) (bool, error) {
	s.upserted = append(s.upserted, snap)
	return false, nil
}

type stubProvider struct {
	repos      map[string]source.RepoMetadata
	repoErrs   map[string]error
	tags       map[string][]source.TagRef
	files      map[string]string
	fileFetches int
}

func (p *stubProvider) FetchRepo(_ context.Context, owner, repo, _ string) (source.RepoMetadata, error) {
	k := owner + "/" + repo
	if err, ok := p.repoErrs[k]; ok {
		return source.RepoMetadata{HTTPStatus: 404}, err
	}
	if m, ok := p.repos[k]; ok {
		return m, nil
	}
	return source.RepoMetadata{HTTPStatus: 404}, source.ErrNotFound
}
func (p *stubProvider) FetchTags(_ context.Context, owner, repo string, _ int) ([]source.TagRef, error) {
	return p.tags[owner+"/"+repo], nil
}
func (p *stubProvider) ResolveBranchHead(_ context.Context, _, _, _ string) (string, error) {
	return shaB, nil
}
func (p *stubProvider) DiscoverManifestPaths(context.Context, string, string, string) ([]string, error) {
	return nil, nil
}
func (p *stubProvider) FetchFile(_ context.Context, owner, repo, ref, filePath string) (string, error) {
	p.fileFetches++
	if c, ok := p.files[owner+"/"+repo+"@"+ref+":"+filePath]; ok {
		return c, nil
	}
	return "", source.ErrNotFound
}
func (p *stubProvider) ListAwesomeBloodRepos(context.Context) ([]source.RepoRef, error) {
	return nil, nil
}

func TestSyncBatchUnchangedChangedMissingAndFailSoft(t *testing.T) {
	st := &stubSyncStore{
		targets: []db.SyncTarget{
			{PackageID: "p1", CanonicalCoord: "github:a/same", Owner: "a", Repo: "same", LatestSHA: shaA},
			{PackageID: "p2", CanonicalCoord: "github:a/changed", Owner: "a", Repo: "changed", LatestSHA: shaA},
			{PackageID: "p3", CanonicalCoord: "github:a/gone", Owner: "a", Repo: "gone", LatestSHA: shaA},
			{PackageID: "p4", CanonicalCoord: "github:a/broken", Owner: "a", Repo: "broken", LatestSHA: shaA},
		},
	}
	prov := &stubProvider{
		repos: map[string]source.RepoMetadata{
			"a/same":    {Owner: "a", Repo: "same", DefaultBranch: "main", HTTPStatus: 200},
			"a/changed": {Owner: "a", Repo: "changed", DefaultBranch: "main", HTTPStatus: 200},
		},
		repoErrs: map[string]error{
			"a/gone":   source.ErrNotFound,
			"a/broken": errors.New("upstream 502"),
		},
		tags: map[string][]source.TagRef{
			"a/same":    {{Name: "v1.0.0", CommitSHA: shaA}},
			"a/changed": {{Name: "v1.1.0", CommitSHA: shaB}},
		},
		files: map[string]string{
			"a/changed@" + shaB + ":package.blood": "Package {\n  name: \"changed\",\n  version: \"1.1.0\",\n  caps: [],\n}",
		},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	runner := NewRunner(st, prov, logger, "test")

	rep, err := runner.SyncBatch(context.Background(), SyncOptions{Limit: 10, Interval: 6 * time.Hour})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Checked != 4 || rep.Unchanged != 1 || rep.Updated != 1 || rep.Missing != 1 || rep.Errors != 1 || rep.RateLimited {
		t.Fatalf("unexpected report: %+v", rep)
	}
	if len(st.upserted) != 1 || st.upserted[0].Version.ResolvedCommitSHA != shaB {
		t.Fatalf("expected only changed package upserted at shaB, got %+v", st.upserted)
	}
	// Verify p1 skipped heavy manifest fetch, only p2 fetched manifest + README attempt.
	if prov.fileFetches != 2 {
		t.Fatalf("expected 2 file fetches (manifest + optional readme for changed pkg only), got %d", prov.fileFetches)
	}
}

func TestSyncBatchStopsCleanlyOnRateLimit(t *testing.T) {
	st := &stubSyncStore{
		targets: []db.SyncTarget{
			{PackageID: "p1", CanonicalCoord: "github:a/one", Owner: "a", Repo: "one", LatestSHA: shaA},
			{PackageID: "p2", CanonicalCoord: "github:a/two", Owner: "a", Repo: "two", LatestSHA: shaA},
		},
	}
	prov := &stubProvider{
		repoErrs: map[string]error{
			"a/one": source.ErrRateLimited,
		},
	}
	runner := NewRunner(st, prov, slog.New(slog.NewTextHandler(io.Discard, nil)), "test")
	rep, err := runner.SyncBatch(context.Background(), SyncOptions{Limit: 10})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !rep.RateLimited || rep.Checked != 1 || rep.Errors != 1 {
		t.Fatalf("expected early halt on rate limit, got %+v", rep)
	}
}
