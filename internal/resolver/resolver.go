// File: internal/resolver/resolver.go
// Created: 2026-06-20
// Description: Unified resolver dispatcher per spec section 4.

package resolver

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	errCurseForgeAPIKeyNotSet              = errors.New("CurseForge API key not set")
	errCurseforgeNeedsQuerySlugOrModID     = errors.New("curseforge needs query, slug, or modId+fileId")
	errGitPackspecIsNil                    = errors.New("git: packspec is nil")
	errSourceTypeIsEmpty                   = errors.New("source type is empty")
	errInvalidDirectURL                    = errors.New("url source requires an absolute HTTP or HTTPS URL")
	errCurseforgeFileDetailReturned        = errors.New("curseforge file detail returned ")
	errCurseforgeFilesListReturned         = errors.New("curseforge files list returned ")
	errCurseforgeSearchReturned            = errors.New("curseforge search returned ")
	errCurseforgeSlugSearchReturned        = errors.New("curseforge slug search returned ")
	errCurseforgeMultipleMatchesFor        = errors.New("curseforge: multiple matches for ")
	errCurseforgeNoFileForMod              = errors.New("curseforge: no file for mod ")
	errCurseforgeNoHighConfidenceMatchFor  = errors.New("curseforge: no high-confidence match for query ")
	errCurseforgeNoModForSlug              = errors.New("curseforge: no mod for slug ")
	errGitDuplicateExpandedModKey          = errors.New("git: duplicate expanded mod key ")
	errGitFailedToReadPackspecJSON         = errors.New("git: failed to read packspec.json from ")
	errGitMod                              = errors.New("git: mod ")
	errGitPackspec                         = errors.New("git: packspec ")
	errGitRecursivePackspecCycleDetectedAt = errors.New("git: recursive packspec cycle detected at ")
	errGitHubRelease                       = errors.New("github release ")
	errLocalFileMustBeAJar                 = errors.New("local: file must be a .jar ")
	errLocalFileNotFound                   = errors.New("local: file not found ")
	errLocalPathMustBeAFile                = errors.New("local: path must be a file, not directory ")
	errNoAssetMatches                      = errors.New("no asset matches ")
	errUnknownSourceType                   = errors.New("unknown source type: ")
)

// parseVersionFromFileName extracts the mod's own version from a CF file
// name. It mirrors the service-layer helper so the resolver can re-render
// spec urlPattern placeholders right after constructing the LockedSource.
func parseVersionFromFileName(name string) string {
	if name == "" {
		return ""
	}
	base := name
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	re := regexp.MustCompile(`\b(\d+\.\d+(?:\.\d+)?(?:[+.][0-9A-Za-z.-]+)*)\b`)
	matches := re.FindAllString(base, -1)
	if len(matches) == 0 {
		return ""
	}
	last := matches[len(matches)-1]
	if i := strings.LastIndex(last, "-"); i > 0 {
		right := last[i+1:]
		if regexp.MustCompile(`^\d`).MatchString(right) {
			return right
		}
	}
	return last
}

// ResolveSource looks up a mod spec against the configured source backend
// and returns a LockedSource describing the resolved file.
func ResolveSource(src domain.ModSource, mcVersion, loader string, modKey ...string) (any, error) {
	if src.Type == "" {
		return nil, errSourceTypeIsEmpty
	}
	switch src.Type {
	case domain.SourceCurseForge:
		return resolveCurseForgeSource(src, mcVersion, loader, modKey...)
	case domain.SourceGitHubRelease:
		pattern := src.AssetPattern
		if pattern == "" {
			if v, ok := src.AssetPatternByLoader[loader]; ok {
				pattern = v
			}
		}
		return ResolveGitHubRelease(src.Repo, src.Tag, pattern, mcVersion, loader, modKey...)
	case domain.SourceGit:
		_, err := ResolveGitPackage(src.Repo, mcVersion, loader)
		if err != nil {
			return nil, err
		}
		return domain.LockedSource{Type: domain.SourceGit, Repo: src.Repo}, nil
	case domain.SourceURL:
		return resolveDirectURLSource(src)
	case domain.SourceLocal:
		return ResolveLocalSource(src.Path, mcVersion, loader)
	default:
		return nil, fmt.Errorf("%w%s", errUnknownSourceType, src.Type)
	}
}

func resolveCurseForgeSource(src domain.ModSource, mcVersion, loader string, modKey ...string) (*domain.LockedSource, error) {
	var locked *domain.LockedSource
	var err error
	switch {
	case src.ModID != 0 && src.FileID != 0:
		locked, err = ResolveCurseForgeByID(src.ModID, src.FileID, modKey...)
	case src.Slug != "":
		locked, err = ResolveCurseForgeBySlug(src.Slug, mcVersion, loader, modKey...)
	case src.Query != "":
		locked, err = ResolveCurseForgeByQuery(src.Query, mcVersion, loader, modKey...)
	default:
		return nil, errCurseforgeNeedsQuerySlugOrModID
	}
	if err != nil {
		return nil, err
	}
	// Render once when locking so builds can use the CDN URL directly.
	version := parseVersionFromFileName(locked.FileName)
	if rendered := src.RenderURL(locked.ModID, locked.FileID, locked.FileName, version, mcVersion); rendered != "" {
		locked.URL = rendered
	} else {
		locked.URL = domain.DefaultCurseForgeURL(locked.FileID, locked.FileName)
	}
	return locked, nil
}

func resolveDirectURLSource(src domain.ModSource) (*domain.LockedSource, error) {
	parsed, err := url.Parse(src.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, fmt.Errorf("resolve URL source: %w", errInvalidDirectURL)
	}
	fileName := path.Base(parsed.Path)
	if fileName == "." || fileName == "/" || fileName == "" {
		fileName = "mod.jar"
	}
	if !strings.HasSuffix(strings.ToLower(fileName), ".jar") {
		fileName += ".jar"
	}
	return &domain.LockedSource{Type: domain.SourceURL, URL: src.URL, FileName: fileName}, nil
}
