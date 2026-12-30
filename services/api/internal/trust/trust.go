package trust

import (
	"slices"
	"sort"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
)

// ComputeTrustFlags derives transparent, non-claiming risk signals from real repo + manifest data.
func ComputeTrustFlags(repoCreatedAt *time.Time, isArchived bool, ver model.VersionRecord, now time.Time) []model.TrustFlag {
	flags := []model.TrustFlag{}

	if ver.IsTagMutated {
		flags = append(flags, model.TrustFlag{
			Code:     "tag_mutated",
			Severity: "high",
			Message:  "Git tag moved to a different commit SHA after initial indexing.",
		})
	}
	if ver.ParseStatus == model.ParseFailed {
		flags = append(flags, model.TrustFlag{
			Code:     "manifest_parse_failed",
			Severity: "high",
			Message:  "package.blood could not be fully parsed; inspect raw manifest before use.",
		})
	} else if ver.ParseStatus == model.ParsePartial {
		flags = append(flags, model.TrustFlag{
			Code:     "manifest_parse_partial",
			Severity: "warning",
			Message:  "package.blood parsed partially; some syntax may be newer than parser v1.",
		})
	}
	if ver.CapsMode == model.CapsOmitted {
		flags = append(flags, model.TrustFlag{
			Code:     "omitted_caps",
			Severity: "warning",
			Message:  "caps field omitted: allows ALL host capabilities locally (none when fetched as a dependency).",
		})
	}
	if ver.HasFFI && ver.CapsMode == model.CapsEmpty {
		flags = append(flags, model.TrustFlag{
			Code:     "ffi_with_empty_caps",
			Severity: "high",
			Message:  "Declares caps: [] (no Blood host capabilities) yet configures native C/OS FFI sources or libraries.",
		})
	} else if ver.HasFFI {
		flags = append(flags, model.TrustFlag{
			Code:     "native_ffi",
			Severity: "warning",
			Message:  "Compiles or links native FFI code outside Blood's capability sandbox.",
		})
	}
	for _, g := range ver.Grants {
		if g.AllowFFI || g.AllowCallbacks {
			flags = append(flags, model.TrustFlag{
				Code:     "grant_allow_ffi",
				Severity: "warning",
				Message:  "Contains transitive Grant with allow_ffi or allow_callbacks enabled.",
			})
			break
		}
	}
	if len(ver.DocWarnings) > 0 {
		flags = append(flags, model.TrustFlag{
			Code:     "unaudited_crypto_warning",
			Severity: "warning",
			Message:  "Manifest doc comments note pre-alpha or unaudited code; not recommended for production.",
		})
	}
	if hasCap(ver.RuntimeCaps, "Process") && hasCap(ver.RuntimeCaps, "Net") {
		flags = append(flags, model.TrustFlag{
			Code:     "high_privilege_combo",
			Severity: "info",
			Message:  "Requests both .Process and .Net host capabilities.",
		})
	}
	if repoCreatedAt != nil && now.Sub(*repoCreatedAt) < 30*24*time.Hour && !repoCreatedAt.IsZero() {
		flags = append(flags, model.TrustFlag{
			Code:     "new_repo",
			Severity: "warning",
			Message:  "Repository is less than 30 days old.",
		})
	}
	if isArchived {
		flags = append(flags, model.TrustFlag{
			Code:     "archived_repo",
			Severity: "info",
			Message:  "Source repository is archived (read-only).",
		})
	}
	return flags
}

// ComputeVersionDiff compares two indexed versions and highlights capability / FFI escalations.
func ComputeVersionDiff(coord string, from, to model.VersionRecord) model.VersionDiff {
	diff := model.VersionDiff{
		CanonicalCoord:  coord,
		FromRef:         from.GitRef,
		FromSHA:         from.ResolvedCommitSHA,
		ToRef:           to.GitRef,
		ToSHA:           to.ResolvedCommitSHA,
		FromCapsMode:    from.CapsMode,
		ToCapsMode:      to.CapsMode,
		EscalationNotes: []string{},
		CapsAdded:       sliceDiff(to.RuntimeCaps, from.RuntimeCaps),
		CapsRemoved:     sliceDiff(from.RuntimeCaps, to.RuntimeCaps),
		TestCapsAdded:   sliceDiff(to.TestCaps, from.TestCaps),
		TestCapsRemoved: sliceDiff(from.TestCaps, to.TestCaps),
		FFIAdded:        !from.HasFFI && to.HasFFI,
		FFIRemoved:      from.HasFFI && !to.HasFFI,
		FFISymbolsAdded: sliceDiff(to.FFISummary.Symbols, from.FFISummary.Symbols),
		FFILibsAdded:    sliceDiff(to.FFISummary.Libs, from.FFISummary.Libs),
		DepsAdded:       []model.Dependency{},
		DepsRemoved:     []model.Dependency{},
		DepsChanged:     []model.DiffDepChange{},
	}

	if from.CapsMode != model.CapsOmitted && to.CapsMode == model.CapsOmitted {
		diff.Escalated = true
		diff.EscalationNotes = append(diff.EscalationNotes, "caps changed from explicit restriction to omitted (allows all locally).")
	}
	if len(diff.CapsAdded) > 0 {
		diff.Escalated = true
		diff.EscalationNotes = append(diff.EscalationNotes, "Added runtime capabilities.")
	}
	if diff.FFIAdded {
		diff.Escalated = true
		diff.EscalationNotes = append(diff.EscalationNotes, "Introduced native FFI block.")
	} else if len(diff.FFISymbolsAdded) > 0 || len(diff.FFILibsAdded) > 0 {
		diff.Escalated = true
		diff.EscalationNotes = append(diff.EscalationNotes, "Expanded native FFI symbols or linked libraries.")
	}

	fromDeps := map[string]model.Dependency{}
	toDeps := map[string]model.Dependency{}
	for _, d := range from.Dependencies {
		fromDeps[d.Scope+":"+d.DepName] = d
	}
	for _, d := range to.Dependencies {
		toDeps[d.Scope+":"+d.DepName] = d
	}
	for k, td := range toDeps {
		fd, ok := fromDeps[k]
		if !ok {
			diff.DepsAdded = append(diff.DepsAdded, td)
			continue
		}
		added := sliceDiff(td.GrantedCaps, fd.GrantedCaps)
		removed := sliceDiff(fd.GrantedCaps, td.GrantedCaps)
		if len(added) > 0 || len(removed) > 0 || td.DepRef != fd.DepRef {
			diff.DepsChanged = append(diff.DepsChanged, model.DiffDepChange{
				DepName:  td.DepName,
				Scope:    td.Scope,
				FromCaps: fd.GrantedCaps,
				ToCaps:   td.GrantedCaps,
				FromRef:  fd.DepRef,
				ToRef:    td.DepRef,
			})
			if len(added) > 0 && td.Scope == "runtime" {
				diff.Escalated = true
				diff.EscalationNotes = append(diff.EscalationNotes, "Expanded runtime caps granted to dependency "+td.DepName+".")
			}
		}
	}
	for k, fd := range fromDeps {
		if _, ok := toDeps[k]; !ok {
			diff.DepsRemoved = append(diff.DepsRemoved, fd)
		}
	}
	sort.Slice(diff.DepsAdded, func(i, j int) bool { return diff.DepsAdded[i].DepName < diff.DepsAdded[j].DepName })
	sort.Slice(diff.DepsRemoved, func(i, j int) bool { return diff.DepsRemoved[i].DepName < diff.DepsRemoved[j].DepName })
	sort.Slice(diff.DepsChanged, func(i, j int) bool { return diff.DepsChanged[i].DepName < diff.DepsChanged[j].DepName })
	return diff
}

func hasCap(caps []string, target string) bool {
	return slices.Contains(caps, target)
}

func sliceDiff(a, b []string) []string {
	bSet := map[string]bool{}
	for _, x := range b {
		bSet[x] = true
	}
	seen := map[string]bool{}
	out := []string{}
	for _, x := range a {
		if !bSet[x] && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}
