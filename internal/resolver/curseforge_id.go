// File: internal/resolver/curseforge_id.go
// Created: 2026-06-20
// Description: CurseForge public resolver entry points (query, id, slug).

package resolver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/config"
	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/netutil"
)

type (
	cfSearchResult struct {
		ID   int    `json:"id"`
		Slug string `json:"slug"`
		Name string `json:"name"`
	}
	cfSearchResponse struct {
		Data []cfSearchResult `json:"data"`
	}
)

// ResolveCurseForgeByQuery searches CurseForge for mods whose name matches
// the given query and returns the best match as a LockedSource. The
// resolver scores candidates by exact-slug, then starts-with, then
// substring, and errors when more than one top-scoring candidate
// exists.
func ResolveCurseForgeByQuery(query, mcVersion, loader string, modKey ...string) (*domain.LockedSource, error) {
	modLabel := strings.Join(modKey, " ")
	labelHTTP := func(req *http.Request) {
		if modLabel != "" {
			req.Header.Set("X-Netutil-Label", modLabel)
		}
	}
	cfKey := config.GetCFKey()
	if cfKey == "" {
		return nil, errCurseForgeAPIKeyNotSet
	}

	normQ := domain.NormalizeKey(query)

	req, reqErr := http.NewRequest("GET", CFBaseURL+"/mods/search", http.NoBody)
	if reqErr != nil {
		return nil, fmt.Errorf("create HTTP request: %w", reqErr)
	}
	labelHTTP(req)
	q := req.URL.Query()
	q.Set("gameId", "432")
	q.Set("classId", "6")
	q.Set("searchFilter", query)
	q.Set("pageSize", "50")
	if loaderType := LoaderToCF(loader); loaderType != 0 {
		q.Set("modLoaderType", strconv.Itoa(loaderType))
	}
	q.Set("sortField", "6") // 6 = TotalDownloads, descending
	req.URL.RawQuery = q.Encode()
	req.Header.Set("X-Api-Key", cfKey)

	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return nil, fmt.Errorf("curseforge search failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%w%d", errCurseforgeSearchReturned, resp.StatusCode)
	}

	var response cfSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	candidates := scoreCurseForgeResults(response.Data, normQ)
	modID, err := chooseCurseForgeModID(candidates, query, normQ, loader, cfKey)
	if err != nil {
		return nil, err
	}
	fileID, fileName, err := findCurseForgeFile(modID, mcVersion, loader)
	if err != nil {
		return nil, err
	}
	return &domain.LockedSource{Type: domain.SourceCurseForge, ModID: modID, FileID: fileID, FileName: fileName}, nil
}

func scoreCurseForgeResults(results []cfSearchResult, normalizedQuery string) []cfCandidate {
	candidates := make([]cfCandidate, 0, len(results))
	for _, result := range results {
		slug := domain.NormalizeKey(result.Slug)
		name := domain.NormalizeKey(result.Name)
		switch {
		case slug == normalizedQuery || name == normalizedQuery:
			candidates = append(candidates, cfCandidate{ID: result.ID, Name: result.Name, Slug: result.Slug, Score: 0})
		case strings.HasPrefix(slug, normalizedQuery+"-"):
			candidates = append(candidates, cfCandidate{ID: result.ID, Name: result.Name, Slug: result.Slug, Score: 1})
		case strings.Contains(slug, normalizedQuery) || strings.Contains(name, normalizedQuery):
			candidates = append(candidates, cfCandidate{ID: result.ID, Name: result.Name, Slug: result.Slug, Score: 2})
		}
	}
	return candidates
}

func chooseCurseForgeModID(candidates []cfCandidate, query, normalizedQuery, loader, cfKey string) (int, error) {
	hasExact := false
	for _, candidate := range candidates {
		if candidate.Score == 0 {
			hasExact = true
			break
		}
	}
	if !hasExact {
		slugHits, err := curseForgeSearchBySlug(cfKey, normalizedQuery, loader)
		if err == nil && len(slugHits) > 0 {
			candidates = slugHits
		} else if len(candidates) == 0 {
			return 0, fmt.Errorf("%w%q", errCurseforgeNoHighConfidenceMatchFor, query)
		}
	}
	return uniqueCurseForgeCandidateID(candidates, query)
}

func uniqueCurseForgeCandidateID(candidates []cfCandidate, query string) (int, error) {
	best := candidates[0].Score
	bestCandidates := []cfCandidate{candidates[0]}
	for _, candidate := range candidates[1:] {
		if candidate.Score < best {
			best = candidate.Score
			bestCandidates = []cfCandidate{candidate}
		} else if candidate.Score == best {
			bestCandidates = append(bestCandidates, candidate)
		}
	}
	if len(bestCandidates) > 1 {
		names := make([]string, len(bestCandidates))
		for i, candidate := range bestCandidates {
			names[i] = fmt.Sprintf("modId=%d name=%s slug=%s", candidate.ID, candidate.Name, candidate.Slug)
		}
		return 0, fmt.Errorf("%w%q: %s", errCurseforgeMultipleMatchesFor, query, strings.Join(names, ", "))
	}
	return bestCandidates[0].ID, nil
}

// ResolveCurseForgeByID locks an already-known (modID, fileID) pair
// without further searching. It validates the file metadata via the
// CurseForge file-detail endpoint and returns the resolved LockedSource.
func ResolveCurseForgeByID(modID, fileID int, modKey ...string) (*domain.LockedSource, error) {
	modLabel := strings.Join(modKey, " ")
	labelHTTP := func(req *http.Request) {
		if modLabel != "" {
			req.Header.Set("X-Netutil-Label", modLabel)
		}
	}
	cfKey := config.GetCFKey()
	url := fmt.Sprintf("%s/mods/%d/files/%d", CFBaseURL, modID, fileID)
	req, reqErr := http.NewRequest("GET", url, http.NoBody)
	if reqErr != nil {
		return nil, fmt.Errorf("create HTTP request: %w", reqErr)
	}
	labelHTTP(req)
	req.Header.Set("X-Api-Key", cfKey)
	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return nil, fmt.Errorf("curseforge file detail failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%w%d", errCurseforgeFileDetailReturned, resp.StatusCode)
	}

	type Resp struct {
		Data struct {
			FileName    string `json:"fileName"`
			DownloadURL string `json:"downloadUrl"`
		} `json:"data"`
	}
	var r Resp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}

	return &domain.LockedSource{
		Type:     domain.SourceCurseForge,
		ModID:    modID,
		FileID:   fileID,
		FileName: r.Data.FileName,
	}, nil
}

// ResolveCurseForgeBySlug looks up a mod by its exact CF slug, then picks the
// matching file. This is the most reliable path when the human-readable query
// in packspec.json does not match the actual CF slug.
func ResolveCurseForgeBySlug(slug, mcVersion, loader string, modKey ...string) (*domain.LockedSource, error) {
	modLabel := strings.Join(modKey, " ")
	labelHTTP := func(req *http.Request) {
		if modLabel != "" {
			req.Header.Set("X-Netutil-Label", modLabel)
		}
	}
	cfKey := config.GetCFKey()
	if cfKey == "" {
		return nil, errCurseForgeAPIKeyNotSet
	}
	req, reqErr := http.NewRequest("GET", CFBaseURL+"/mods/search", http.NoBody)
	if reqErr != nil {
		return nil, fmt.Errorf("create HTTP request: %w", reqErr)
	}
	labelHTTP(req)
	q := req.URL.Query()
	q.Set("gameId", "432")
	q.Set("classId", "6")
	q.Set("slug", slug)
	q.Set("pageSize", "5")
	if loaderType := LoaderToCF(loader); loaderType != 0 {
		q.Set("modLoaderType", strconv.Itoa(loaderType))
	}
	req.URL.RawQuery = q.Encode()
	req.Header.Set("X-Api-Key", cfKey)

	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return nil, fmt.Errorf("curseforge slug search failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%w%d", errCurseforgeSlugSearchReturned, resp.StatusCode)
	}
	type Resp struct {
		Data []struct {
			ID   int    `json:"id"`
			Slug string `json:"slug"`
			Name string `json:"name"`
		} `json:"data"`
	}
	var r Resp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	for _, m := range r.Data {
		if m.Slug == slug {
			fileID, fileName, err := findCurseForgeFile(m.ID, mcVersion, loader)
			if err != nil {
				return nil, err
			}
			return &domain.LockedSource{Type: domain.SourceCurseForge, ModID: m.ID, FileID: fileID, FileName: fileName}, nil
		}
	}
	return nil, fmt.Errorf("%w%q", errCurseforgeNoModForSlug, slug)
}
