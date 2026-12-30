package parser

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
)

func loadFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(b)
}

func TestRealBloodFixtures(t *testing.T) {
	fixtures := []struct {
		file     string
		wantName string
		wantMode model.CapsMode
		wantFFI  bool
		wantWarn bool
	}{
		{"root_package.blood", "blood", model.CapsExplicitList, false, false},
		{"http_package.blood", "http", model.CapsExplicitList, false, true},
		{"abi_package.blood", "abi", model.CapsEmpty, false, false},
		{"ansi_package.blood", "ansi", model.CapsEmpty, false, false},
		{"arrow_package.blood", "arrow", model.CapsEmpty, false, false},
		{"audio_package.blood", "audio", model.CapsEmpty, false, false},
		{"bsqlite_package.blood", "bsqlite", model.CapsExplicitList, false, false},
		{"pg_package.blood", "pg", model.CapsExplicitList, false, true},
		{"tls_package.blood", "tls", model.CapsExplicitList, false, true},
		{"grpc_package.blood", "grpc", model.CapsExplicitList, false, false},
		{"toml_package.blood", "toml", model.CapsEmpty, false, false},
		{"mcp_package.blood", "mcp", model.CapsEmpty, false, false},
		{"ui_package.blood", "ui", model.CapsEmpty, true, false},
	}

	for _, tc := range fixtures {
		t.Run(tc.file, func(t *testing.T) {
			raw := loadFixture(t, tc.file)
			got := ParsePackage(raw)
			if got.Status != model.ParseOK {
				t.Fatalf("expected ParseOK, got %s (err=%s)", got.Status, got.Error)
			}
			if got.Name != tc.wantName {
				t.Fatalf("name = %q, want %q", got.Name, tc.wantName)
			}
			if got.CapsMode != tc.wantMode {
				t.Fatalf("caps_mode = %q, want %q", got.CapsMode, tc.wantMode)
			}
			if got.FFI.Enabled != tc.wantFFI {
				t.Fatalf("ffi.enabled = %v, want %v", got.FFI.Enabled, tc.wantFFI)
			}
			if (len(got.DocWarnings) > 0) != tc.wantWarn {
				t.Fatalf("doc_warnings count = %d, wantWarn=%v (%v)", len(got.DocWarnings), tc.wantWarn, got.DocWarnings)
			}
			if got.Description == "" {
				t.Fatalf("expected non-empty description from leading /// doc comment")
			}
		})
	}
}

func TestUIManifestExtractsFFIDetails(t *testing.T) {
	got := ParsePackage(loadFixture(t, "ui_package.blood"))
	if !got.FFI.Enabled {
		t.Fatal("expected ui FFI enabled")
	}
	if !slices.Contains(got.FFI.Platforms, "macos") || !slices.Contains(got.FFI.Platforms, "linux") || !slices.Contains(got.FFI.Platforms, "windows") {
		t.Fatalf("unexpected platforms: %v", got.FFI.Platforms)
	}
	if !slices.Contains(got.FFI.Frameworks, "Metal") {
		t.Fatalf("expected Metal framework, got %v", got.FFI.Frameworks)
	}
	if len(got.FFI.Symbols) != 5 {
		t.Fatalf("expected 5 FFI symbols, got %v", got.FFI.Symbols)
	}
	if got.CapsMode != model.CapsEmpty {
		t.Fatalf("expected empty_restricted caps mode on ui, got %s", got.CapsMode)
	}
}

func TestHTTPDepsAndTestDeps(t *testing.T) {
	got := ParsePackage(loadFixture(t, "http_package.blood"))
	if len(got.Deps) != 4 {
		t.Fatalf("expected 4 runtime deps, got %d", len(got.Deps))
	}
	if len(got.TestDeps) != 1 || got.TestDeps[0].DepName != "verify" {
		t.Fatalf("unexpected test_deps: %+v", got.TestDeps)
	}
	if !slices.Equal(got.Caps, []string{"Clock", "Fs", "Net", "Process", "Random", "Scheduler"}) {
		t.Fatalf("unexpected runtime caps: %v", got.Caps)
	}
}

func TestWorkspaceFixture(t *testing.T) {
	got := ParseWorkspace(loadFixture(t, "root_workspace.blood"))
	if got.Error != "" {
		t.Fatalf("unexpected error: %s", got.Error)
	}
	if !slices.Contains(got.Members, "pkg/**") || !slices.Contains(got.Members, "std") {
		t.Fatalf("unexpected workspace members: %v", got.Members)
	}
}

func TestOmittedCapsAndGrantsAndGitDeps(t *testing.T) {
	raw := `
/// Example app with omitted caps and git dep
Package {
    name: "demo_app"
    entry: "demo_app.main"
    deps: [
        Dep { name: "regex", source: .Blood }
        Dep { name: "ext", source: .Git { url: "https://github.com/acme/ext", rev: "0123456789abcdef0123456789abcdef01234567", path: "sub" }, caps: [.Net] }
    ]
    grants: [
        Grant { via: ["ext", "helper"], caps: [.Fs], allow_ffi: true, allow_callbacks: true }
    ]
}
`
	got := ParsePackage(raw)
	if got.Status != model.ParseOK {
		t.Fatalf("status=%s err=%s", got.Status, got.Error)
	}
	if got.CapsMode != model.CapsOmitted {
		t.Fatalf("expected CapsOmitted, got %s", got.CapsMode)
	}
	if len(got.Deps) != 2 || got.Deps[1].SourceKind != "git" || got.Deps[1].DepSubpath != "sub" {
		t.Fatalf("unexpected deps: %+v", got.Deps)
	}
	if len(got.Grants) != 1 || !got.Grants[0].AllowFFI || !got.Grants[0].AllowCallbacks {
		t.Fatalf("unexpected grants: %+v", got.Grants)
	}
}

func TestMalformedAndVariantSyntax(t *testing.T) {
	variant := `package = { name = "alt", version = "0.2.0", caps = ["fs:read", "net:tcp"] }`
	got := ParsePackage(variant)
	if got.Status != model.ParseOK || got.Name != "alt" || got.Version != "0.2.0" {
		t.Fatalf("variant failed: %+v", got)
	}
	if got.CapsMode != model.CapsExplicitList || !slices.Equal(got.Caps, []string{"fs:read", "net:tcp"}) {
		t.Fatalf("unexpected variant caps: %v %s", got.Caps, got.CapsMode)
	}

	broken := `Package { name: "broken"`
	b := ParsePackage(broken)
	if b.Status != model.ParseFailed || b.CapsMode != model.CapsParseFailed {
		t.Fatalf("expected ParseFailed, got %+v", b)
	}
}
