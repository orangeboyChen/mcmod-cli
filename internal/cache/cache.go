// File: internal/cache/cache.go
// Created: 2026-12-09
// Description: Cache management for downloaded files.

// Package cache manages downloaded jar files and resolved ID data.
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// CacheDir is the root directory under which all downloaded artifacts are cached.
const CacheDir = ".mcmod/cache"

// CurseForgePath returns the cache path for a CurseForge file.
func CurseForgePath(modID, fileID, fileName string) string {
	return filepath.Join(CacheDir, "curseforge", modID, fileID, fileName)
}

// GitHubReleasePath returns the cache path for a GitHub release asset.
func GitHubReleasePath(owner, repo, tag, assetName string) string {
	return filepath.Join(CacheDir, "github-release", owner, repo, tag, assetName)
}

// URLPath returns the cache path for a direct download URL. The URL digest
// separates files with identical names and includes query parameters.
func URLPath(rawURL, fileName string) string {
	digest := sha256.Sum256([]byte(rawURL))
	return filepath.Join(CacheDir, "url", hex.EncodeToString(digest[:]), filepath.Base(fileName))
}

// GitCachePath returns the cache path for git package metadata.
func GitCachePath(owner, repo string) string {
	return filepath.Join(CacheDir, "git", "github", owner, repo)
}

// ResolvedIDPath returns the cache path for the resolved-id cache written
// by `mcmod lock` after a successful resolver run. The cache maps mod keys
// to the (modId, fileId) pair CurseForge returned for them, so the next
// lock run can skip the search step and verify-by-id directly. Stale
// entries are tolerable because lock re-validates the file via CF before
// trusting it.
func ResolvedIDPath(mcVersion, loader string) string {
	return filepath.Join(CacheDir, "resolved", fmt.Sprintf("%s-%s.json", mcVersion, loader))
}

// CheckCurseForge checks if a CurseForge file is cached and valid.
func CheckCurseForge(modID, fileID, fileName string) (exists bool, size int64, err error) {
	path := CurseForgePath(modID, fileID, fileName)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, fmt.Errorf("stat curseforge cache: %w", err)
	}
	return true, info.Size(), nil
}

// CheckGitHubRelease checks if a GitHub release asset is cached and valid.
func CheckGitHubRelease(owner, repo, tag, assetName string) (exists bool, size int64, err error) {
	path := GitHubReleasePath(owner, repo, tag, assetName)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, fmt.Errorf("stat github release cache: %w", err)
	}
	return true, info.Size(), nil
}

// ComputeSHA256 computes SHA256 hex digest of a file.
func ComputeSHA256(path string) (digest string, retErr error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return "", fmt.Errorf("open hash directory: %w", err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close hash directory: %w", err))
		}
	}()
	file, err := root.Open(filepath.Base(path))
	if err != nil {
		return "", fmt.Errorf("open hash file: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close hash file: %w", err))
		}
	}()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("hash file: %w", err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// AtomicMove moves a temp file to the final cache path atomically.
func AtomicMove(src, dst string) error {
	dstDir := filepath.Dir(dst)
	if err := os.MkdirAll(dstDir, 0o750); err != nil {
		return err
	}
	return os.Rename(src, dst)
}

var errEmptyDownload = errors.New("empty response")

// StoreDownload streams a downloaded file to a temporary cache file and
// publishes it only after the full response has been copied and closed.
// It returns the SHA256 digest of the downloaded bytes.
func StoreDownload(path string, body io.Reader) (digest string, retErr error) {
	const (
		minimumDownloadSize  = 1
		emptyDownloadDigest  = ""
		downloadCacheDirMode = 0o750
	)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, downloadCacheDirMode); err != nil {
		return emptyDownloadDigest, fmt.Errorf("create download cache directory: %w", err)
	}
	f, err := os.CreateTemp(dir, ".mcmod-download-*")
	if err != nil {
		return emptyDownloadDigest, fmt.Errorf("create temporary download: %w", err)
	}
	tempPath := f.Name()
	defer func() {
		if err := f.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			retErr = errors.Join(retErr, fmt.Errorf("close temporary download: %w", err))
		}
		if err := os.Remove(tempPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			retErr = errors.Join(retErr, fmt.Errorf("remove temporary download: %w", err))
		}
	}()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(f, hash), body)
	if err != nil {
		return emptyDownloadDigest, fmt.Errorf("copy download: %w", err)
	}
	if size < minimumDownloadSize {
		return emptyDownloadDigest, fmt.Errorf("copy download: %w", errEmptyDownload)
	}
	if err := f.Close(); err != nil {
		return emptyDownloadDigest, fmt.Errorf("close temporary download: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return emptyDownloadDigest, fmt.Errorf("publish download: %w", err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// EnsureCacheDir creates the .mcmod/cache directory.
func EnsureCacheDir() error {
	return os.MkdirAll(CacheDir, 0o750)
}
