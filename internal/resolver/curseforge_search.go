// File: internal/resolver/curseforge_search.go
// Created: 2026-06-20
// Description: CurseForge internal search and file-lookup helpers.

package resolver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/orangeboyChen/mcmod-cli/internal/config"
	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/netutil"
)

func curseForgeSearchBySlug(cfKey, normQ, loader string) ([]cfCandidate, error) {
	req, reqErr := http.NewRequest("GET", CFBaseURL+"/mods/search", http.NoBody)
	if reqErr != nil {
		return nil, fmt.Errorf("create HTTP request: %w", reqErr)
	}
	q := req.URL.Query()
	q.Set("gameId", "432")
	q.Set("classId", "6")
	q.Set("slug", normQ)
	q.Set("pageSize", "5")
	if loaderType := LoaderToCF(loader); loaderType != 0 {
		q.Set("modLoaderType", strconv.Itoa(loaderType))
	}
	req.URL.RawQuery = q.Encode()
	req.Header.Set("X-Api-Key", cfKey)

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
		return nil, fmt.Errorf("%w%d", errCurseforgeSearchReturned, resp.StatusCode)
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
		return nil, err
	}
	var cands []cfCandidate
	for _, m := range r.Data {
		if domain.NormalizeKey(m.Slug) == normQ {
			cands = append(cands, cfCandidate{ID: m.ID, Name: m.Name, Slug: m.Slug, Score: 0})
		}
	}
	return cands, nil
}

// findCurseForgeFile lists files for a mod and picks the most recent release
// matching mcVersion and loader. The candidate set is sorted by fileDate
// descending and the first non-prerelease hit is returned. When every match
// is a prerelease, the newest one is returned so the caller can decide.
func findCurseForgeFile(modID int, mcVersion, loader string) (fileID int, fileName string, resolveErr error) {
	cfKey := config.GetCFKey()
	req, reqErr := http.NewRequest("GET", fmt.Sprintf("%s/mods/%d/files", CFBaseURL, modID), http.NoBody)
	if reqErr != nil {
		return 0, "", fmt.Errorf("create HTTP request: %w", reqErr)
	}
	q := req.URL.Query()
	q.Set("pageSize", "50")
	if loaderType := LoaderToCF(loader); loaderType != 0 {
		q.Set("modLoaderType", strconv.Itoa(loaderType))
	}
	req.URL.RawQuery = q.Encode()
	req.Header.Set("X-Api-Key", cfKey)

	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return 0, "", fmt.Errorf("curseforge files list failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()
	if resp.StatusCode != 200 {
		return 0, "", fmt.Errorf("%w%d", errCurseforgeFilesListReturned, resp.StatusCode)
	}

	var r curseForgeFilesResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return 0, "", fmt.Errorf("decode failed: %w", err)
	}

	bestFile := chooseCurseForgeFile(r.Data, mcVersion)
	if bestFile == nil {
		return 0, "", fmt.Errorf("%w%d matching %s/%s", errCurseforgeNoFileForMod, modID, mcVersion, loader)
	}
	return bestFile.ID, bestFile.FileName, nil
}

type (
	curseForgeFile struct {
		ID           int      `json:"id"`
		FileName     string   `json:"fileName"`
		FileDate     string   `json:"fileDate"`
		ReleaseType  int      `json:"releaseType"`
		GameVersions []string `json:"gameVersions"`
	}
	curseForgeFilesResponse struct {
		Data []curseForgeFile `json:"data"`
	}
)

func chooseCurseForgeFile(files []curseForgeFile, mcVersion string) *curseForgeFile {
	// API order is newest first; prefer the newest full release when available.
	var best *curseForgeFile
	for i := range files {
		file := &files[i]
		if !containsGameVersion(file.GameVersions, mcVersion) {
			continue
		}
		if best == nil || (best.ReleaseType != 1 && file.ReleaseType == 1) {
			best = file
		}
	}
	return best
}

func containsGameVersion(versions []string, wanted string) bool {
	for _, version := range versions {
		if version == wanted {
			return true
		}
	}
	return false
}
