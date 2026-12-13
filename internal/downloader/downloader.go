// File: internal/downloader/downloader.go
// Created: 2026-12-09
// Description: Unified downloader entry point.

// Package downloader fetches locked mod jars into the local cache.
package downloader

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/cache"
	"github.com/orangeboyChen/mcmod-cli/internal/config"
	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/netutil"
)

const (
	netutilLabelHeader   = "X-Netutil-Label"
	responsePreviewLimit = 512
)

var (
	errCurseforgeDownloadURLEmptyData     = errors.New("curseforge download-url: empty data")
	errCurseforgeDownloadURLURLFieldIs    = errors.New("curseforge download-url: url field is empty")
	errCurseforgeSourceMissingModIDFileID = errors.New("curseforge source missing modId/fileId")
	errMissingURLDownload                 = errors.New("url source missing URL or fileName")
	errURLDownloadStatus                  = errors.New("URL download failed")
	errCurseforgeDownloadReturned         = errors.New("curseforge download returned ")
	errCurseforgeDownloadURLReturned      = errors.New("curseforge download-url returned ")
	errGitHubDownloadReturned             = errors.New("github download returned ")
	errUnsupportedDownloadType            = errors.New("unsupported download type: ")
)

// Download fetches a file from a URL into the cache directory.
func Download(src *domain.LockedSource, label string) error {
	switch src.Type {
	case domain.SourceCurseForge:
		return dlCurseForge(src, label)
	case domain.SourceGitHubRelease:
		return dlGitHub(src, label)
	case domain.SourceLocal:
		return nil
	case domain.SourceURL:
		if src.URL == "" || src.FileName == "" {
			return fmt.Errorf("download URL source: %w", errMissingURLDownload)
		}
		return downloadURLToCache(src, label)
	default:
		return fmt.Errorf("%w%s", errUnsupportedDownloadType, src.Type)
	}
}

func dlCurseForge(src *domain.LockedSource, label string) error {
	// The standard ForgeCDN URL avoids the heavily rate-limited API endpoint.
	// Set MCMOD_CURSEFORGE_USE_DOWNLOAD_URL to opt into the API fallback.
	if !useCurseForgeDownloadURL() {
		downloadURL := src.URL
		if downloadURL == "" && src.ModID != 0 && src.FileID != 0 && src.FileName != "" {
			downloadURL = domain.DefaultCurseForgeURL(src.FileID, src.FileName)
		}
		if downloadURL != "" {
			return downloadCFToCache(src, downloadURL, label)
		}
	}
	// Explicitly enabled fallback: obtain the URL from CurseForge.
	if src.ModID == 0 || src.FileID == 0 {
		if src.URL != "" {
			return downloadCFToCache(src, src.URL, label)
		}
		return errCurseforgeSourceMissingModIDFileID
	}
	return downloadCurseForgeAPIURL(src, label)
}

func downloadCurseForgeAPIURL(src *domain.LockedSource, label string) error {
	key := config.GetCFKey()
	url := fmt.Sprintf("https://api.curseforge.com/v1/mods/%d/files/%d/download-url", src.ModID, src.FileID)
	req, err := http.NewRequest(http.MethodGet, url, http.NoBody)
	if err != nil {
		return fmt.Errorf("create curseforge download-url request: %w", err)
	}
	req.Header.Set("X-Api-Key", key)
	if label != "" {
		req.Header.Set("X-Netutil-Label", label)
	}
	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return fmt.Errorf("curseforge download-url failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%w%d body=%q", errCurseforgeDownloadURLReturned, resp.StatusCode, readBodyPreview(resp.Body, 512))
	}
	type DLResp struct {
		Data json.RawMessage `json:"data"`
	}
	var dl DLResp
	if err := json.NewDecoder(resp.Body).Decode(&dl); err != nil {
		return fmt.Errorf("decode failed: %w", err)
	}
	downloadURL, err := extractDownloadURL(dl.Data)
	if err != nil {
		return err
	}
	return downloadCFToCache(src, downloadURL, label)
}

func useCurseForgeDownloadURL() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MCMOD_CURSEFORGE_USE_DOWNLOAD_URL"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// downloadCFToCache streams a file from the given URL into the .mcmod/cache
// directory for the given CF modId/fileId/fileName. It honors the label
// for netutil retry logging and surfaces server error bodies in the failure
// message.
func downloadCFToCache(src *domain.LockedSource, downloadURL, label string) error {
	req, err := http.NewRequest(http.MethodGet, downloadURL, http.NoBody)
	if err != nil {
		return fmt.Errorf("create curseforge download request: %w", err)
	}
	if label != "" {
		req.Header.Set("X-Netutil-Label", label)
	}
	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return fmt.Errorf("curseforge download failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%w%d body=%q", errCurseforgeDownloadReturned, resp.StatusCode, readBodyPreview(resp.Body, 512))
	}
	path := cache.CurseForgePath(strconv.Itoa(src.ModID), strconv.Itoa(src.FileID), src.FileName)
	if _, err := cache.StoreDownload(path, resp.Body); err != nil {
		return fmt.Errorf("cache curseforge download: %w", err)
	}
	return nil
}

// downloadURLToCache publishes a direct URL download only after the transfer
// completes, so a failed request cannot leave a reusable partial jar.
func downloadURLToCache(src *domain.LockedSource, label string) (retErr error) {
	req, err := http.NewRequest(http.MethodGet, src.URL, http.NoBody)
	if err != nil {
		return fmt.Errorf("create url download request: %w", err)
	}
	if label != "" {
		req.Header.Set(netutilLabelHeader, label)
	}
	resp, _, err := netutil.DoWithRetry(http.DefaultClient, req, netutil.DefaultRetry)
	if err != nil {
		return fmt.Errorf("url download failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close URL response: %w", err))
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("url download returned %d body=%q: %w", resp.StatusCode, readBodyPreview(resp.Body, responsePreviewLimit), errURLDownloadStatus)
	}
	path := cache.URLPath(src.URL, src.FileName)
	if _, err := cache.StoreDownload(path, resp.Body); err != nil {
		return fmt.Errorf("cache URL download: %w", err)
	}
	return nil
}

func dlGitHub(src *domain.LockedSource, _ string) error {
	owner, name := parseRepo(src.Repo)
	assetURL := fmt.Sprintf("https://github.com/%s/%s/releases/download/%s/%s", owner, name, src.Tag, src.AssetName)
	resp, _, err := netutil.GetWithRetry(http.DefaultClient, assetURL, netutil.DefaultRetry)
	if err != nil {
		return fmt.Errorf("github download failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			netutil.Logf("close HTTP response: %v", closeErr)
		}
	}()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%w%d for %s body=%q", errGitHubDownloadReturned, resp.StatusCode, assetURL, readBodyPreview(resp.Body, 512))
	}

	path := cache.GitHubReleasePath(owner, name, src.Tag, src.AssetName)
	if _, err := cache.StoreDownload(path, resp.Body); err != nil {
		return fmt.Errorf("cache github download: %w", err)
	}
	return nil
}

// readBodyPreview reads up to n bytes of body and returns it trimmed. The body
// is then drained/closed by the caller. Used to surface the server-side
// reason in error messages.
func readBodyPreview(body io.Reader, n int) string {
	if body == nil {
		return ""
	}
	limited := io.LimitReader(body, int64(n))
	buf, err := io.ReadAll(limited)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(buf))
}

func parseRepo(repo string) (owner, name string) {
	for i := 0; i < len(repo); i++ {
		if repo[i] == '/' {
			return repo[:i], repo[i+1:]
		}
	}
	return repo, ""
}

// extractDownloadURL pulls the first non-empty "url" string out of the
// raw data payload returned by the CurseForge /download-url endpoint. The
// endpoint has shipped in two shapes: a bare string and a {url: "..."}
// object. Both are accepted.
func extractDownloadURL(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", errCurseforgeDownloadURLEmptyData
	}
	trimmed := string(raw)
	if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", fmt.Errorf("curseforge download-url: %w", err)
		}
		return s, nil
	}
	var obj struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return "", fmt.Errorf("curseforge download-url: %w", err)
	}
	if obj.URL == "" {
		return "", errCurseforgeDownloadURLURLFieldIs
	}
	return obj.URL, nil
}
