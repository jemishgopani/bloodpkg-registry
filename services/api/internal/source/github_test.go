package source

import (
	"testing"
)

func TestParseGitHubURL(t *testing.T) {
	cases := []struct {
		url     string
		sub     string
		wantErr bool
		owner   string
		repo    string
		subpath string
	}{
		{"https://github.com/anomalyco/blood", "pkg/http", false, "anomalyco", "blood", "pkg/http"},
		{"github:anomalyco/blood//pkg/ui@v0.1.0", "", false, "anomalyco", "blood", "pkg/ui"},
		{"https://github.com/Owner/Repo.git", "", false, "owner", "repo", ""},
		{"https://evil.example/owner/repo", "", true, "", "", ""},
		{"http://127.0.0.1:8080/owner/repo", "", true, "", "", ""},
		{"https://github.com/owner/repo", "../../etc/passwd", true, "", "", ""},
	}
	for _, tc := range cases {
		got, err := ParseGitHubURL(tc.url, tc.sub)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseGitHubURL(%q, %q) err=%v wantErr=%v", tc.url, tc.sub, err, tc.wantErr)
			continue
		}
		if !tc.wantErr {
			if got.Owner != tc.owner || got.Repo != tc.repo || got.Subpath != tc.subpath {
				t.Errorf("got %+v, want %s/%s//%s", got, tc.owner, tc.repo, tc.subpath)
			}
		}
	}
}

func TestExtractGitHubReposFromMarkdown(t *testing.T) {
	md := `
- [blood](https://github.com/anomalyco/blood)
- [foo](https://github.com/Acme/Foo.git)
- [dup](https://github.com/acme/foo)
- [awesome](https://github.com/hashgraph-online/awesome-blood)
- [topics](https://github.com/topics/blood)
`
	repos := ExtractGitHubReposFromMarkdown(md)
	if len(repos) != 2 {
		t.Fatalf("expected 2 unique repos, got %+v", repos)
	}
}
