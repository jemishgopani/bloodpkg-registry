package trust

import (
	"slices"
	"testing"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
)

func TestFFIWithEmptyCapsFlag(t *testing.T) {
	now := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	old := now.Add(-100 * 24 * time.Hour)
	ver := model.VersionRecord{
		ParseStatus: model.ParseOK,
		CapsMode:    model.CapsEmpty,
		HasFFI:      true,
		FFISummary:  model.FFISummary{Enabled: true, Symbols: []string{"blood_ui_*"}},
	}
	flags := ComputeTrustFlags(&old, false, ver, now)
	var codes []string
	for _, f := range flags {
		codes = append(codes, f.Code)
	}
	if !slices.Contains(codes, "ffi_with_empty_caps") {
		t.Fatalf("expected ffi_with_empty_caps flag, got %v", codes)
	}
}

func TestVersionDiffDetectsEscalation(t *testing.T) {
	from := model.VersionRecord{
		GitRef:            "v0.1.0",
		ResolvedCommitSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		CapsMode:          model.CapsEmpty,
		RuntimeCaps:       []string{},
		TestCaps:          []string{},
		Dependencies: []model.Dependency{
			{DepName: "helper", Scope: "runtime", GrantedCaps: []string{}},
		},
	}
	to := model.VersionRecord{
		GitRef:            "v0.2.0",
		ResolvedCommitSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		CapsMode:          model.CapsExplicitList,
		RuntimeCaps:       []string{"Fs", "Net"},
		TestCaps:          []string{"Clock"},
		HasFFI:            true,
		FFISummary:        model.FFISummary{Enabled: true, Symbols: []string{"c_open"}, Libs: []string{"ssl"}},
		Dependencies: []model.Dependency{
			{DepName: "helper", Scope: "runtime", GrantedCaps: []string{"Net"}},
		},
	}
	diff := ComputeVersionDiff("github:acme/lib", from, to)
	if !diff.Escalated {
		t.Fatal("expected Escalated=true")
	}
	if !slices.Equal(diff.CapsAdded, []string{"Fs", "Net"}) {
		t.Fatalf("CapsAdded=%v", diff.CapsAdded)
	}
	if !diff.FFIAdded {
		t.Fatal("expected FFIAdded=true")
	}
	if len(diff.DepsChanged) != 1 || diff.DepsChanged[0].DepName != "helper" {
		t.Fatalf("unexpected DepsChanged: %+v", diff.DepsChanged)
	}
}
