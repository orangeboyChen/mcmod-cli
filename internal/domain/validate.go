// File: internal/domain/validate.go
// Created: 2026-12-09
// Description: Validation for packspec.json per spec section 3 and 14.

package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const (
	absentSourceID     = 0
	loaderNeoForge     = "neoforge"
	loaderFabric       = "fabric"
	releaseTypePackage = "package"
)

var (
	errFailedToUnmarshalLockData              = errors.New("failed to unmarshal lock data")
	errLockLoaderIsRequired                   = errors.New("lock: loader is required")
	errLockMinecraftVersionIsRequired         = errors.New("lock: minecraftVersion is required")
	errReleaseIndexMinecraftVersionIsRequired = errors.New("release index: minecraftVersion is required")
	errReleaseIndexPackNameIsRequired         = errors.New("release index: packName is required")
	errReleaseIndexTypeIsRequired             = errors.New("release index: type is required")
	supportedLoaders                          = map[string]bool{loaderNeoForge: true, loaderFabric: true}
	errLockModsMissing                        = errors.New("lock: mods must be an object")
	errLockFileNotFoundFor                    = errors.New("lock file not found for ")
	errLockMod                                = errors.New("lock: mod ")
	errLockUnsupportedLoader                  = errors.New("lock: unsupported loader ")
	errReleaseIndexDuplicateVersion           = errors.New("release index: duplicate version ")
	errReleaseIndexReleaseTypeIsRequired      = errors.New("release index: release type is required for version ")
	errUnsupportedLoader                      = errors.New("unsupported loader ")
	errValidationErrors                       = errors.New("validation errors:\n  - ")
)

// ValidateSpec validates a PackSpec and returns errors if invalid.
func ValidateSpec(spec PackSpec) error {
	var errs []string

	if spec.PackName == "" {
		errs = append(errs, "packspec.json: packName is required")
	}
	if spec.PackVersion == "" {
		errs = append(errs, "packspec.json: packVersion is required")
	}
	if spec.MinecraftVersion == "" {
		errs = append(errs, "packspec.json: minecraftVersion is required")
	}
	if len(spec.LoaderName) == 0 {
		errs = append(errs, "packspec.json: loaderName must be a non-empty array")
	}

	for _, ln := range spec.LoaderName {
		name, _ := ParseLoaderName(ln)
		if !supportedLoaders[name] {
			errs = append(errs, fmt.Sprintf("packspec.json: unsupported loader %q (supported: neoforge, fabric)", ln))
		}
	}

	errs = append(errs, validateSpecMods(spec.Mods)...)
	if len(errs) > 0 {
		return fmt.Errorf("%w%s", errValidationErrors, strings.Join(errs, "\n  - "))
	}
	return nil
}

func validateSpecMods(mods map[string]ModSpec) []string {
	var errs []string
	for key, mod := range mods {
		normalizedKey := NormalizeModKey(key)
		if key != normalizedKey {
			errs = append(errs, fmt.Sprintf("packspec.json: mod key %q is not normalized (expected %q)", key, normalizedKey))
			continue
		}
		if mod.Source.Type == "" {
			errs = append(errs, fmt.Sprintf("packspec.json: mod %q has empty source type", key))
			continue
		}
		if mod.Scope != "" && !isValidScope(mod.Scope) {
			errs = append(errs, fmt.Sprintf("packspec.json: mod %q has invalid scope %q", key, mod.Scope))
		}
		for _, loader := range mod.Loader {
			if !supportedLoaders[loader] {
				errs = append(errs, fmt.Sprintf("packspec.json: mod %q has unsupported loader %q", key, loader))
			}
		}
		if err := validateSourceMod(mod); err != "" {
			errs = append(errs, fmt.Sprintf("packspec.json: mod %q: %s", key, err))
		}
	}

	return errs
}

func isValidScope(s string) bool {
	return s == ScopeShared || s == ScopeClient || s == ScopeServer
}

func validateSourceMod(mod ModSpec) string {
	switch mod.Source.Type {
	case SourceCurseForge:
		return validateCurseForgeSource(mod.Source)
	case SourceGitHubRelease:
		return validateGitHubReleaseSource(mod.Source)
	case SourceGit:
		return validateGitSource(mod.Source)
	case SourceLocal:
		return validateLocalSource(mod.Source)
	case SourceURL:
		return validateURLSource(mod.Source)
	default:
		return fmt.Sprintf("unknown source type %q", mod.Source.Type)
	}
}

func validateGitSource(source ModSource) string {
	if source.Repo == "" {
		return "git source requires repo"
	}
	if source.Query != "" {
		return "git source must not contain query"
	}
	return ""
}

func validateLocalSource(source ModSource) string {
	if source.Path == "" {
		return "local source requires path"
	}
	if source.URL != "" {
		return "local source must not contain URL"
	}
	return ""
}

func validateURLSource(source ModSource) string {
	parsed, err := url.Parse(source.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "url source requires an absolute HTTP or HTTPS URL"
	}
	if source.ModID != absentSourceID || source.FileID != absentSourceID || source.FileName != "" || source.URLPattern != "" {
		return "url source must not contain resolved IDs, fileName, or urlPattern"
	}
	return ""
}

func validateCurseForgeSource(source ModSource) string {
	if source.Query == "" {
		return "curseforge source requires query"
	}
	if source.Slug != "" {
		// Per spec 4.1.0 packspec.json only accepts the `query` field
		// for CurseForge sources. The legacy `slug` field is a lock
		// artifact and must not be written back into the spec.
		return "curseforge source must not contain slug (use query only)"
	}
	if source.ModID != 0 || source.FileID != 0 {
		return "curseforge source must not contain modId/fileId (use query only)"
	}
	if source.FileName != "" {
		return "curseforge source must not contain fileName (use query only)"
	}
	return ""
}

func validateGitHubReleaseSource(source ModSource) string {
	if source.Repo == "" {
		return "github-release source requires repo"
	}
	if source.Tag == "" {
		return "github-release source requires tag"
	}
	if source.AssetPattern == "" && len(source.AssetPatternByLoader) == 0 {
		return "github-release source requires assetPattern"
	}
	if source.FileName != "" {
		return "github-release source must not contain fileName"
	}
	return ""
}

// ValidateLoaderName checks if a loader name is supported.
func ValidateLoaderName(name string) error {
	if !supportedLoaders[name] {
		supported := []string{loaderNeoForge, loaderFabric}
		return fmt.Errorf("%w%q (supported: %s)", errUnsupportedLoader, name, strings.Join(supported, ", "))
	}
	return nil
}

// ValidateLock validates a PackLock file.
func ValidateLock(lock PackLock) error {
	if lock.Loader == "" {
		return errLockLoaderIsRequired
	}
	if !supportedLoaders[lock.Loader] {
		return fmt.Errorf("%w%q (supported: neoforge, fabric)", errLockUnsupportedLoader, lock.Loader)
	}
	if lock.MinecraftVersion == "" {
		return errLockMinecraftVersionIsRequired
	}
	if lock.Mods == nil {
		return errLockModsMissing
	}
	for key, mod := range lock.Mods {
		if err := validateLockedMod(key, mod); err != nil {
			return err
		}
	}
	return nil
}

func validateLockedMod(key string, mod LockedMod) error {
	if mod.Source.Type == "" {
		return fmt.Errorf("%w%q has empty source type", errLockMod, key)
	}
	switch mod.Source.Type {
	case SourceCurseForge:
		return validateCurseForgeLockedMod(key, mod.Source)
	case SourceGitHubRelease:
		return validateGitHubLockedMod(key, mod.Source)
	case SourceGit:
		if mod.Source.Repo == "" {
			return fmt.Errorf("%w%q git source requires repo", errLockMod, key)
		}
	case SourceLocal:
		if mod.Source.Path == "" {
			return fmt.Errorf("%w%q local source requires path", errLockMod, key)
		}
	case SourceURL:
		if mod.Source.URL == "" {
			return fmt.Errorf("%w%q URL source requires URL", errLockMod, key)
		}
	}
	return nil
}

func validateCurseForgeLockedMod(key string, source LockedSource) error {
	if source.ModID == 0 || source.FileName == "" {
		return fmt.Errorf("%w%q curseforge source requires modId and fileName", errLockMod, key)
	}
	return nil
}

func validateGitHubLockedMod(key string, source LockedSource) error {
	if source.Repo == "" || source.Tag == "" || (source.AssetName == "" && source.LockAssetName == "") {
		return fmt.Errorf("%w%q github-release source requires repo, tag, and fileName", errLockMod, key)
	}
	return nil
}

// ValidateReleaseIndex validates a ReleaseIndex.
func ValidateReleaseIndex(ri ReleaseIndex) error {
	if ri.Type == "" {
		return errReleaseIndexTypeIsRequired
	}
	if ri.PackName == "" {
		return errReleaseIndexPackNameIsRequired
	}
	if ri.MinecraftVersion == "" {
		return errReleaseIndexMinecraftVersionIsRequired
	}
	seenVersions := make(map[string]bool)
	for _, r := range ri.Releases {
		if seenVersions[r.Version] {
			return fmt.Errorf("%w%q", errReleaseIndexDuplicateVersion, r.Version)
		}
		seenVersions[r.Version] = true
		if r.Type == "" {
			return fmt.Errorf("%w%q", errReleaseIndexReleaseTypeIsRequired, r.Version)
		}
	}
	return nil
}
