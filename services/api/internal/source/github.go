package source

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	ErrNotModified = errors.New("not modified")
	ErrRateLimited = errors.New("github rate limited")
	ErrNotFound    = errors.New("not found")

	validSlugRe   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	githubLinkRe  = regexp.MustCompile(`https://github\.com/([A-Za-z0-9][A-Za-z0-9-]{0,38})/([A-Za-z0-9._-]{1,100})`)
)

type RepoRef struct {
	Host    string
	Owner   string
	Repo    string
	Subpath string
}

type RepoMetadata struct {
	Owner         string
	Repo          string
	Description   string
	HTMLURL       string
	HomepageURL   string
	LicenseSPDX   string
	DefaultBranch string
	Topics        []string
	Stars         int
	Forks         int
	OpenIssues    int
	CreatedAt     *time.Time
	PushedAt      *time.Time
	Archived      bool
	ETag          string
	HTTPStatus    int
}

type TagRef struct {
	Name      string
	CommitSHA string
}

type Provider interface {
	FetchRepo(ctx context.Context, owner, repo, etag string) (RepoMetadata, error)
	FetchTags(ctx context.Context, owner, repo string, limit int) ([]TagRef, error)
	ResolveBranchHead(ctx context.Context, owner, repo, branch string) (string, error)
	DiscoverManifestPaths(ctx context.Context, owner, repo, ref string) ([]string, error)
	FetchFile(ctx context.Context, owner, repo, ref, path string) (string, error)
	ListAwesomeBloodRepos(ctx context.Context) ([]RepoRef, error)
}

// ParseGitHubURL strictly validates and normalizes user-submitted GitHub repository URLs
// (prevents SSRF to arbitrary hosts and rejects path traversal in subpaths).
func ParseGitHubURL(rawURL, rawSubpath string) (RepoRef, error) {
	uStr := strings.TrimSpace(rawURL)
	if strings.HasPrefix(uStr, "github:") {
		// Support Blood shorthand: github:owner/repo or github:owner/repo//subpath
		rest := strings.TrimPrefix(uStr, "github:")
		if idx := strings.Index(rest, "@"); idx >= 0 {
			rest = rest[:idx]
		}
		if idx := strings.Index(rest, "//"); idx >= 0 {
			if rawSubpath == "" {
				rawSubpath = rest[idx+2:]
			}
			rest = rest[:idx]
		}
		uStr = "https://github.com/" + strings.TrimPrefix(rest, "/")
	}
	u, err := url.Parse(uStr)
	if err != nil {
		return RepoRef{}, fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return RepoRef{}, errors.New("only https://github.com URLs or github:owner/repo coordinates are accepted")
	}
	if !strings.EqualFold(u.Hostname(), "github.com") {
		return RepoRef{}, errors.New("only github.com repositories are supported in Phase 1")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return RepoRef{}, errors.New("URL must include both owner and repository name")
	}
	owner := parts[0]
	repo := strings.TrimSuffix(parts[1], ".git")
	if !validSlugRe.MatchString(owner) || !validSlugRe.MatchString(repo) {
		return RepoRef{}, errors.New("invalid GitHub owner or repository name")
	}
	sub := strings.Trim(strings.TrimSpace(rawSubpath), "/")
	if sub == "" && len(parts) >= 4 && parts[2] == "tree" {
		sub = strings.Join(parts[4:], "/")
	}
	if sub != "" {
		for _, seg := range strings.Split(sub, "/") {
			if seg == "" || seg == "." || seg == ".." || strings.ContainsAny(seg, "\\\x00") {
				return RepoRef{}, errors.New("invalid subpath")
			}
		}
	}
	return RepoRef{
		Host:    "github",
		Owner:   strings.ToLower(owner),
		Repo:    strings.ToLower(repo),
		Subpath: sub,
	}, nil
}

type GitHubProvider struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewGitHubProvider(baseURL, token string) *GitHubProvider {
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	return &GitHubProvider{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		client:  &http.Client{Timeout: 20 * time.Second},
	}
}

func (g *GitHubProvider) doJSON(ctx context.Context, path, etag string, dst any) (respETag string, status int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.baseURL+path, nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "bloodpkg-indexer/0.1 (+https://bloodpkg.com)")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if g.token != "" {
		req.Header.Set("Authorization", "Bearer "+g.token)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	respETag = resp.Header.Get("ETag")
	status = resp.StatusCode
	if status == http.StatusNotModified {
		return respETag, status, ErrNotModified
	}
	if status == http.StatusNotFound {
		return respETag, status, ErrNotFound
	}
	if status == http.StatusForbidden || status == http.StatusTooManyRequests {
		if resp.Header.Get("X-RateLimit-Remaining") == "0" || status == http.StatusTooManyRequests {
			return respETag, status, ErrRateLimited
		}
	}
	if status < 200 || status >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return respETag, status, fmt.Errorf("github api %s returned %d: %s", path, status, strings.TrimSpace(string(body)))
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return respETag, status, err
	}
	return respETag, status, nil
}

func (g *GitHubProvider) FetchRepo(ctx context.Context, owner, repo, etag string) (RepoMetadata, error) {
	var payload struct {
		Description     string   `json:"description"`
		HTMLURL         string   `json:"html_url"`
		Homepage        string   `json:"homepage"`
		DefaultBranch   string   `json:"default_branch"`
		Topics          []string `json:"topics"`
		StargazersCount int      `json:"stargazers_count"`
		ForksCount      int      `json:"forks_count"`
		OpenIssuesCount int      `json:"open_issues_count"`
		CreatedAt       *time.Time `json:"created_at"`
		PushedAt        *time.Time `json:"pushed_at"`
		Archived        bool     `json:"archived"`
		License         *struct {
			SPDXID string `json:"spdx_id"`
		} `json:"license"`
	}
	respETag, status, err := g.doJSON(ctx, fmt.Sprintf("/repos/%s/%s", url.PathEscape(owner), url.PathEscape(repo)), etag, &payload)
	if err != nil {
		return RepoMetadata{ETag: respETag, HTTPStatus: status}, err
	}
	spdx := ""
	if payload.License != nil && payload.License.SPDXID != "NOASSERTION" {
		spdx = payload.License.SPDXID
	}
	if payload.Topics == nil {
		payload.Topics = []string{}
	}
	return RepoMetadata{
		Owner:         strings.ToLower(owner),
		Repo:          strings.ToLower(repo),
		Description:   payload.Description,
		HTMLURL:       payload.HTMLURL,
		HomepageURL:   payload.Homepage,
		LicenseSPDX:   spdx,
		DefaultBranch: payload.DefaultBranch,
		Topics:        payload.Topics,
		Stars:         payload.StargazersCount,
		Forks:         payload.ForksCount,
		OpenIssues:    payload.OpenIssuesCount,
		CreatedAt:     payload.CreatedAt,
		PushedAt:      payload.PushedAt,
		Archived:      payload.Archived,
		ETag:          respETag,
		HTTPStatus:    status,
	}, nil
}

func (g *GitHubProvider) FetchTags(ctx context.Context, owner, repo string, limit int) ([]TagRef, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var payload []struct {
		Name   string `json:"name"`
		Commit struct {
			SHA string `json:"sha"`
		} `json:"commit"`
	}
	_, _, err := g.doJSON(ctx, fmt.Sprintf("/repos/%s/%s/tags?per_page=%d", url.PathEscape(owner), url.PathEscape(repo), limit), "", &payload)
	if err != nil {
		return nil, err
	}
	out := make([]TagRef, 0, len(payload))
	for _, t := range payload {
		if len(t.Commit.SHA) == 40 {
			out = append(out, TagRef{Name: t.Name, CommitSHA: t.Commit.SHA})
		}
	}
	return out, nil
}

func (g *GitHubProvider) ResolveBranchHead(ctx context.Context, owner, repo, branch string) (string, error) {
	var payload struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	_, _, err := g.doJSON(ctx, fmt.Sprintf("/repos/%s/%s/git/ref/heads/%s", url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(branch)), "", &payload)
	if err != nil {
		return "", err
	}
	return payload.Object.SHA, nil
}

func (g *GitHubProvider) DiscoverManifestPaths(ctx context.Context, owner, repo, ref string) ([]string, error) {
	var payload struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}
	_, _, err := g.doJSON(ctx, fmt.Sprintf("/repos/%s/%s/git/trees/%s?recursive=1", url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(ref)), "", &payload)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, entry := range payload.Tree {
		if entry.Type != "blob" {
			continue
		}
		if entry.Path == "package.blood" || strings.HasSuffix(entry.Path, "/package.blood") {
			out = append(out, entry.Path)
		}
	}
	return out, nil
}

func (g *GitHubProvider) FetchFile(ctx context.Context, owner, repo, ref, path string) (string, error) {
	var payload struct {
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
		Size     int    `json:"size"`
	}
	cleanPath := strings.Trim(path, "/")
	if cleanPath == "" {
		return "", ErrNotFound
	}
	if _, _, err := g.doJSON(ctx, fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s", url.PathEscape(owner), url.PathEscape(repo), cleanPath, url.QueryEscape(ref)), "", &payload); err != nil {
		return "", err
	}
	if payload.Size > 1024*1024 {
		return "", errors.New("file exceeds 1 MiB safety limit")
	}
	if payload.Encoding == "base64" {
		raw := strings.ReplaceAll(payload.Content, "\n", "")
		dec, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return "", err
		}
		return string(dec), nil
	}
	return payload.Content, nil
}

func (g *GitHubProvider) ListAwesomeBloodRepos(ctx context.Context) ([]RepoRef, error) {
	text, err := g.FetchFile(ctx, "hashgraph-online", "awesome-blood", "HEAD", "README.md")
	if err != nil {
		return nil, err
	}
	return ExtractGitHubReposFromMarkdown(text), nil
}

func ExtractGitHubReposFromMarkdown(md string) []RepoRef {
	matches := githubLinkRe.FindAllStringSubmatch(md, -1)
	seen := map[string]bool{}
	var out []RepoRef
	for _, m := range matches {
		owner := strings.ToLower(m[1])
		repo := strings.ToLower(strings.TrimSuffix(strings.TrimRight(m[2], ".,;:)]"), ".git"))
		if owner == "hashgraph-online" && repo == "awesome-blood" {
			continue
		}
		if owner == "topics" || owner == "search" || owner == "features" || owner == "sponsors" {
			continue
		}
		key := owner + "/" + repo
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, RepoRef{Host: "github", Owner: owner, Repo: repo})
	}
	return out
}
