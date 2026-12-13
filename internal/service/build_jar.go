// File: internal/service/build_jar.go
// Created: 2026-06-20
// Description: Build-time jar resolution and cache population.

// Package service orchestrates locking and builds.
package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/cache"
	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/downloader"
)

const modErrorFormat = "mod %s: %w"

var errMissingDirectURL = errors.New("url source missing URL or fileName in lock")

// resolveModJar returns the on-disk path to the mod jar for a given lock entry.
// local sources use the spec's path directly; remote sources look in .mcmod/cache.
func (bc *buildContext) resolveModJar(key string, locked domain.LockedMod) (string, error) {
	src := locked.Source
	switch src.Type {
	case domain.SourceLocal:
		return bc.resolveLocalModJar(key, src)
	case domain.SourceCurseForge:
		if src.ModID == 0 || src.FileID == 0 || src.FileName == "" {
			return "", fmt.Errorf("%w%s: curseforge source missing modId/fileId/fileName in lock", errMod, key)
		}
		p := filepath.Join(bc.RootDir, cache.CurseForgePath(strconv.Itoa(src.ModID), strconv.Itoa(src.FileID), src.FileName))
		return bc.resolveCachedModJar(key, p, &src)
	case domain.SourceURL:
		if src.URL == "" || src.FileName == "" {
			return "", fmt.Errorf(modErrorFormat, key, errMissingDirectURL)
		}
		p := filepath.Join(bc.RootDir, cache.URLPath(src.URL, src.FileName))
		return bc.resolveCachedModJar(key, p, &src)
	case domain.SourceGitHubRelease:
		if src.Repo == "" || src.Tag == "" || src.AssetName == "" {
			return "", fmt.Errorf("%w%s: github-release source missing repo/tag/assetName in lock", errMod, key)
		}
		parts := strings.SplitN(src.Repo, "/", 2)
		if len(parts) != 2 {
			return "", fmt.Errorf("%w%s: invalid github repo %q", errMod, key, src.Repo)
		}
		p := filepath.Join(bc.RootDir, cache.GitHubReleasePath(parts[0], parts[1], src.Tag, src.AssetName))
		return bc.resolveCachedModJar(key, p, &src)
	default:
		return "", fmt.Errorf("%w%s: unsupported source type %q in lock", errMod, key, src.Type)
	}
}

func (bc *buildContext) resolveLocalModJar(key string, src domain.LockedSource) (string, error) {
	path := src.Path
	if bc.Spec != nil {
		if mod, ok := bc.Spec.Mods[key]; ok && mod.Source.Path != "" {
			path = mod.Source.Path
		}
	}
	if path == "" && src.FileName != "" {
		candidates := []string{
			filepath.Join(bc.RootDir, cache.CacheDir, domain.SourceLocal, src.FileName),
			filepath.Join(bc.RootDir, src.FileName),
		}
		for _, candidate := range candidates {
			if _, err := os.Stat(candidate); err == nil {
				path = candidate
				break
			}
		}
	}
	if path == "" {
		return "", fmt.Errorf("%w%s: local source missing path", errMod, key)
	}
	path = strings.ReplaceAll(path, "{mcVersion}", bc.McVersion)
	path = strings.ReplaceAll(path, "{loader}", bc.Loader)
	if !filepath.IsAbs(path) {
		path = filepath.Join(bc.RootDir, path)
	}
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("mod %s: local file %q not found: %w", key, path, err)
	}
	return path, nil
}

func (bc *buildContext) resolveCachedModJar(key, path string, src *domain.LockedSource) (string, error) {
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := bc.populateCache(key, src); err != nil {
		return "", fmt.Errorf(modErrorFormat, key, err)
	}
	return path, nil
}

// populateCache downloads a remote mod jar into the local .mcmod/cache/ tree on
// demand. It is called when resolveModJar cannot find a cached file so the
// build step stays self-contained (lock is purely a resolve step).
func (*buildContext) populateCache(key string, src *domain.LockedSource) error {
	if err := cache.EnsureCacheDir(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "build: caching mod %s from %s\n", key, src.Type)
	if err := downloader.Download(src, key); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "build: cached mod %s\n", key)
	return nil
}

// modsForTarget returns mod keys that should be packaged for the given target.
// client: shared + client; server: shared + server.
func (bc *buildContext) modsForTarget(target string) []string {
	keys := make([]string, 0)
	for key, locked := range bc.Lock.Mods {
		scope := locked.Scope
		if scope == "" {
			scope = domain.ScopeShared
		}
		switch target {
		case domain.ScopeClient:
			if scope == domain.ScopeShared || scope == domain.ScopeClient {
				keys = append(keys, key)
			}
		case domain.ScopeServer:
			if scope == domain.ScopeShared || scope == domain.ScopeServer {
				keys = append(keys, key)
			}
		}
	}
	return keys
}
