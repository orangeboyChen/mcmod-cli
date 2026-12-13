// File: internal/resolver/github.go
// Created: 2026-06-20
// Description: GitHub Release resolver per spec section 4.2.

package resolver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/netutil"
)

// GHAPI is the GitHub API base URL.
const GHAPI = "https://api.github.com"

// ResolveGitHubRelease resolves a GitHub release asset matching the given pattern.
func ResolveGitHubRelease(repo, tag, assetPattern, mcVersion, loader string, modKey ...string) (*domain.LockedSource, error) {
	modLabel := strings.Join(modKey, " ")
	replacedTag, err := resolveReleaseTag(repo, strings.ReplaceAll(tag, "{mcVersion}", mcVersion), modLabel)
	if err != nil {
		return nil, err
	}
	final := strings.ReplaceAll(assetPattern, "{tag}", replacedTag)
	final = strings.ReplaceAll(final, "{mcVersion}", mcVersion)
	final = strings.ReplaceAll(final, "{loader}", loader)
	final, err = resolveReleaseAsset(repo, replacedTag, final)
	if err != nil {
		return nil, err
	}
	return &domain.LockedSource{
		Type: domain.SourceGitHubRelease, Repo: repo, Tag: replacedTag,
		AssetName: final, FileName: final,
	}, nil
}

func resolveReleaseTag(repo, tag, modLabel string) (string, error) {
	if !strings.Contains(tag, "*") {
		return tag, nil
	}
	labelHTTP := func(req *http.Request) {
		if modLabel != "" {
			req.Header.Set("X-Netutil-Label", modLabel)
		}
	}
	url := fmt.Sprintf("%s/repos/%s/releases", GHAPI, repo)
	req, reqErr := http.NewRequest("GET", url, http.NoBody)
	if reqErr != nil {
		return "", fmt.Errorf("create HTTP request: %w", reqErr)
	}
	labelHTTP(req)
	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return "", fmt.Errorf("github releases list failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()

	type Rel struct {
		Tag string `json:"tag_name"`
	}
	var rels []Rel
	if err := json.NewDecoder(resp.Body).Decode(&rels); err != nil {
		return "", fmt.Errorf("decode failed: %w", err)
	}

	ptn := regexp.QuoteMeta(tag)
	ptn = strings.ReplaceAll(ptn, `\*`, ".*")
	rg, err := regexp.Compile("^" + ptn + "$")
	if err != nil {
		return "", fmt.Errorf("compile release tag pattern: %w", err)
	}
	for _, rel := range rels {
		if rg.MatchString(rel.Tag) {
			tag = rel.Tag
			break
		}
	}
	return tag, nil
}

func resolveReleaseAsset(repo, tag, final string) (string, error) {
	// If the asset name still contains a wildcard we need to pick the actual
	// asset that the release exposes. The tag-wildcard branch above already
	// resolved a concrete release; fetch its asset list and match the pattern.
	if !strings.Contains(final, "*") {
		return final, nil
	}
	assets, err := listReleaseAssets(repo, tag)
	if err != nil {
		return "", fmt.Errorf("github assets list failed: %w", err)
	}
	ptn := strings.ReplaceAll(regexp.QuoteMeta(final), `\*`, ".*")
	rg, err := regexp.Compile("^" + ptn + "$")
	if err != nil {
		return "", fmt.Errorf("github asset pattern %q invalid: %w", final, err)
	}
	matched := ""
	for _, name := range assets {
		if rg.MatchString(name) {
			matched = name
			break
		}
	}
	if matched == "" {
		return "", fmt.Errorf("%w%s has no asset matching %q", errGitHubRelease, tag, final)
	}
	return matched, nil
}

// listReleaseAssets returns the names of every asset attached to the given
// release tag, falling back to an empty slice on any error.
func listReleaseAssets(repo, tag string) ([]string, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/tags/%s", GHAPI, repo, tag)
	req, reqErr := http.NewRequest("GET", url, http.NoBody)
	if reqErr != nil {
		return nil, fmt.Errorf("create HTTP request: %w", reqErr)
	}
	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%w%s returned %d", errGitHubRelease, tag, resp.StatusCode)
	}
	type Asset struct {
		Name string `json:"name"`
	}
	type Release struct {
		Assets []Asset `json:"assets"`
	}
	var r Release
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(r.Assets))
	for _, a := range r.Assets {
		names = append(names, a.Name)
	}
	return names, nil
}

// matchAssetName returns the first asset whose name matches the glob pattern
// in the form produced by replacing the literal "*" with ".*". The list is
// scanned in order so the API's preferred order (typically most-recently
// uploaded) wins ties.
func matchAssetName(assets []string, pattern string) (string, error) {
	ptn := strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*")
	rg, err := regexp.Compile("^" + ptn + "$")
	if err != nil {
		return "", fmt.Errorf("asset pattern %q invalid: %w", pattern, err)
	}
	for _, a := range assets {
		if rg.MatchString(a) {
			return a, nil
		}
	}
	return "", fmt.Errorf("%w%q", errNoAssetMatches, pattern)
}
