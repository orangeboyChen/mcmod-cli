// File: internal/service/mod_service.go
// Created: 2026-06-20
// Description: Mod and lock service logic.

package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/orangeboyChen/mcmod-cli/internal/cache"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/resolver"
)

// SpecFingerprint computes a stable SHA256 fingerprint of a spec source
// definition. The fingerprint is used to detect when a mod's spec entry
// has changed between lock runs so the resolver can be re-invoked even
// when the previous lock entry is otherwise still valid. Encoding rule:
// marshal to JSON, sort object keys recursively, then SHA256 and return
// the first 16 bytes hex.
func SpecFingerprint(src domain.ModSource) string {
	enc, err := canonicalJSON(src)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(enc)
	return hex.EncodeToString(sum[:16])
}

func canonicalJSON(v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return canonicalJSONValue(m)
}

func canonicalJSONValue(v any) ([]byte, error) {
	switch t := v.(type) {
	case map[string]any:
		return canonicalJSONObject(t)
	case []any:
		return canonicalJSONArray(t)
	default:
		return json.Marshal(t)
	}
}

func canonicalJSONObject(value map[string]any) ([]byte, error) {
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	buf := []byte{'{'}
	for i, key := range keys {
		if i > 0 {
			buf = append(buf, ',')
		}
		encodedKey, err := json.Marshal(key)
		if err != nil {
			return nil, fmt.Errorf("marshal JSON key: %w", err)
		}
		buf = append(buf, encodedKey...)
		buf = append(buf, ':')
		encodedValue, err := canonicalJSONValue(value[key])
		if err != nil {
			return nil, err
		}
		buf = append(buf, encodedValue...)
	}
	return append(buf, '}'), nil
}

func canonicalJSONArray(value []any) ([]byte, error) {
	buf := []byte{'['}
	for i, item := range value {
		if i > 0 {
			buf = append(buf, ',')
		}
		encoded, err := canonicalJSONValue(item)
		if err != nil {
			return nil, err
		}
		buf = append(buf, encoded...)
	}
	return append(buf, ']'), nil
}

// parseVersionFromFileName extracts a semver-like version (e.g. "1.3.0") from
// a CurseForge file name. It is best-effort: when the file name does not
// contain a recognizable version, "" is returned and the spec's urlPattern
// will simply leave {modVersion} unsubstituted.
func parseVersionFromFileName(name string) string {
	if name == "" {
		return ""
	}
	base := name
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	// Find every x.y[.z][-suffix] token in the basename. The mod's own
	// version is almost always the LAST such token; the loader / mc
	// version sits earlier. For names like "1.21.1-1.3.0" the regex
	// matches the whole token, so we split on the last "-" when the
	// right-hand side still looks like a version.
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

// resolvedCache maps mod key -> known good modId/fileId/fileName so lock can
// skip the CurseForge search step on subsequent runs. The cache lives at
// .mcmod/cache/resolved/<mc>-<loader>.json. It is best-effort: a stale entry
// (file removed upstream) is fine because BuildLock re-validates the file
// via findCurseForgeFile before trusting it.
type (
	resolvedCache map[string]resolvedEntry

	resolvedEntry struct {
		Type      string `json:"type"`
		ModID     int    `json:"modId,omitempty"`
		FileID    int    `json:"fileId,omitempty"`
		FileName  string `json:"fileName,omitempty"`
		Repo      string `json:"repo,omitempty"`
		Tag       string `json:"tag,omitempty"`
		AssetName string `json:"assetName,omitempty"`
	}

	lockPending struct {
		key    string
		modDef domain.ModSpec
	}

	lockResult struct {
		key    string
		modDef domain.ModSpec
		source domain.LockedSource
		err    error
	}

	lockFailure struct {
		key, errMsg string
	}
)

func loadTypedResolvedEntry(entries *sync.Map, key string) (resolvedEntry, bool) {
	value, ok := entries.Load(key)
	if !ok {
		return resolvedEntry{}, false
	}
	entry, ok := value.(resolvedEntry)
	return entry, ok
}

func resolvedCachePath(mcVersion, loader string) string {
	return cache.ResolvedIDPath(mcVersion, loader)
}

func loadResolvedCache(mcVersion, loader string) resolvedCache {
	path := resolvedCachePath(mcVersion, loader)
	data, err := os.ReadFile(path)
	if err != nil {
		return resolvedCache{}
	}
	var c resolvedCache
	if err := json.Unmarshal(data, &c); err != nil {
		return resolvedCache{}
	}
	return c
}

func saveResolvedCache(mcVersion, loader string, c resolvedCache) error {
	if err := cache.EnsureCacheDir(); err != nil {
		return err
	}
	path := resolvedCachePath(mcVersion, loader)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// ListMods returns a formatted listing of mods grouped by scope.
func ListMods(spec *domain.PackSpec) (string, error) {
	blocks := []string{
		fmt.Sprintf("pack %s (%s)", spec.PackName, spec.PackVersion),
		"loader:",
	}
	for _, ln := range spec.LoaderName {
		blocks = append(blocks, "  - "+ln)
	}
	blocks = append(blocks, "")

	scopes := []struct{ name, order string }{
		{"Server", domain.ScopeServer},
		{"Client", domain.ScopeClient},
		{sharedScopeLabel, domain.ScopeShared},
	}

	for _, s := range scopes {
		blocks = append(blocks, fmt.Sprintf("[%s]", s.name))
		var items []string
		for key, mod := range spec.Mods {
			actualScope := mod.Scope
			if actualScope == "" {
				actualScope = domain.ScopeShared
			}
			if actualScope != s.order {
				continue
			}
			name := mod.Name
			if name == "" {
				name = key
			}
			src := mod.Source.Type
			if src == "" {
				src = "unknown"
			}
			items = append(items, fmt.Sprintf("  %s [%s]", name, src))
		}
		sort.Strings(items)
		if len(items) == 0 {
			blocks = append(blocks, "  (empty)")
		} else {
			blocks = append(blocks, items...)
		}
		blocks = append(blocks, "")
	}

	return strings.Join(blocks, "\n"), nil
}

// BuildLock generates a dependency lock from packspec.
// BuildLock resolves every mod in spec.Mods to a LockedMod and returns a
// PackLock. It runs resolver calls concurrently with a small worker pool so
// the whole batch finishes in roughly one mod's worth of wall time even when
// some endpoints are slow or rate-limited.
//
// Behavior:
//   - Mods that already exist in `existing` (when non-nil) are carried over
//     verbatim; the resolver is not called for them again. This is the
//     incremental lock path: re-run mcmod lock and only the failed / new
//     entries are retried.
//   - Mods that fail to resolve are recorded in lf.Failed. The lock file is
//     still returned (and the caller still writes it) so the operator can see
//     which mods succeeded alongside the failure list.
//   - BuildLock returns a non-nil error only when the resolver pipeline is
//     structurally broken (e.g. unknown source type) so the lock file is
//     always persisted when at least one mod resolved.
func BuildLock(spec *domain.PackSpec, mcVersion, loader string) (*domain.PackLock, int, error) {
	return BuildLockWithExisting(spec, mcVersion, loader, nil)
}

// BuildLockWithExisting is BuildLock plus an optional previously-written lock
// file. Mods already present in `existing` are skipped (cached lock entries),
// so the resolver is only invoked for new or previously-failed entries.
//
// The second return value is the number of mods in spec.Mods that the
// resolver failed to resolve (zero or more). It is reported separately
// from `error` so the caller can decide whether a partial lock is fatal:
// the lock file is still written so the operator can see which mods
// succeeded alongside the failure list, but callers (like the CLI) can
// still surface the failure to stderr and exit non-zero. The function
// only returns a non-nil error when the resolver pipeline is structurally
// broken (e.g. unknown source type), mirroring BuildLock's contract.
func BuildLockWithExisting(spec *domain.PackSpec, mcVersion, loader string, existing *domain.PackLock) (*domain.PackLock, int, error) {
	expandedMods, err := resolver.ExpandGitDependencies(spec, mcVersion, loader)
	if err != nil {
		return nil, 0, err
	}
	lock := &domain.PackLock{
		MinecraftVersion: mcVersion,
		Loader:           loader,
		LoaderVersion:    lockLoaderVersion(spec, loader),
		Mods:             make(map[string]domain.LockedMod),
	}
	loadedCache := loadResolvedCache(mcVersion, loader)
	var resolvedEntries sync.Map
	for key, entry := range loadedCache {
		resolvedEntries.Store(key, entry)
	}
	queue, kept := prepareLockQueue(expandedMods, existing, lock)
	removed := reportRemovedLockMods(existing, expandedMods)
	var cacheDirty atomic.Bool
	results := startLockResolution(queue, &resolvedEntries, &cacheDirty, mcVersion, loader)
	failures := collectLockResults(lock, results)
	fmt.Fprintf(os.Stderr, "lock summary: added=%d kept=%d removed=%d failed=%d (total in spec=%d)\n",
		len(queue), kept, removed, len(failures), len(expandedMods))
	if cacheDirty.Load() {
		persistResolvedEntries(&resolvedEntries, loadedCache, mcVersion, loader)
	}
	reportLockFailures(failures)
	return lock, len(failures), nil
}

func lockLoaderVersion(spec *domain.PackSpec, loader string) string {
	for _, loaderName := range spec.LoaderName {
		name, version := domain.ParseLoaderName(loaderName)
		if name == loader {
			return version
		}
	}
	return ""
}

func prepareLockQueue(mods map[string]domain.ModSpec, existing, lock *domain.PackLock) (queue []lockPending, kept int) {
	queue = make([]lockPending, 0, len(mods))
	for key, mod := range mods {
		if existing != nil {
			if previous, ok := existing.Mods[key]; ok {
				wantedHash := SpecFingerprint(mod.Source)
				if previous.Hash == "" || previous.Hash == wantedHash {
					lock.Mods[key] = previous
					kept++
					fmt.Fprintf(os.Stderr, "lock: keeping existing mod %s\n", key)
					continue
				}
				fmt.Fprintf(os.Stderr, "lock: spec changed for mod %s (hash %s -> %s); will re-resolve\n", key, previous.Hash, wantedHash)
			}
		}
		queue = append(queue, lockPending{key: key, modDef: mod})
	}
	return queue, kept
}

func reportRemovedLockMods(existing *domain.PackLock, mods map[string]domain.ModSpec) int {
	if existing == nil {
		return 0
	}
	removed := make([]string, 0)
	for key := range existing.Mods {
		if _, stillInSpec := mods[key]; !stillInSpec {
			removed = append(removed, key)
		}
	}
	sort.Strings(removed)
	for _, key := range removed {
		fmt.Fprintf(os.Stderr, "lock: mod %s removed (no longer in spec)\n", key)
	}
	return len(removed)
}

func startLockResolution(queue []lockPending, entries *sync.Map, dirty *atomic.Bool, mcVersion, loader string) <-chan lockResult {
	const workers = 4
	jobs := make(chan lockPending)
	results := make(chan lockResult)
	var workersDone sync.WaitGroup
	for range workers {
		workersDone.Add(1)
		go func() {
			defer workersDone.Done()
			for pending := range jobs {
				results <- resolveLockPending(pending, entries, dirty, mcVersion, loader)
			}
		}()
	}
	go func() {
		for _, pending := range queue {
			jobs <- pending
		}
		close(jobs)
		workersDone.Wait()
		close(results)
	}()
	return results
}

func resolveLockPending(pending lockPending, entries *sync.Map, dirty *atomic.Bool, mcVersion, loader string) lockResult {
	if cached, ok := resolveCachedLockPending(pending, entries, mcVersion); ok {
		return cached
	}
	fmt.Fprintf(os.Stderr, "resolving mod %s (type=%s) for %s/%s\n", pending.key, pending.modDef.Source.Type, mcVersion, loader)
	resolved, err := resolver.ResolveSource(pending.modDef.Source, mcVersion, loader, pending.key)
	if err != nil {
		return lockResult{key: pending.key, modDef: pending.modDef, err: err}
	}
	source := lockedSourceValue(resolved)
	if source.Type == domain.SourceCurseForge || source.Type == domain.SourceGitHubRelease {
		entries.Store(pending.key, resolvedEntry{
			Type: source.Type, ModID: source.ModID, FileID: source.FileID,
			FileName: source.FileName, Repo: source.Repo, Tag: source.Tag,
			AssetName: source.AssetName,
		})
		dirty.Store(true)
	}
	return lockResult{key: pending.key, modDef: pending.modDef, source: source}
}

func lockedSourceValue(value any) domain.LockedSource {
	switch source := value.(type) {
	case domain.LockedSource:
		return source
	case *domain.LockedSource:
		if source != nil {
			return *source
		}
	}
	return domain.LockedSource{}
}

func resolveCachedLockPending(pending lockPending, entries *sync.Map, mcVersion string) (lockResult, bool) {
	entry, ok := loadTypedResolvedEntry(entries, pending.key)
	if !ok || entry.Type != pending.modDef.Source.Type {
		return lockResult{}, false
	}
	switch entry.Type {
	case domain.SourceCurseForge:
		return resolveCachedCurseForge(pending, entry, mcVersion)
	case domain.SourceGitHubRelease:
		return resolveCachedGitHubRelease(pending, entry)
	}
	return lockResult{}, false
}

func resolveCachedCurseForge(pending lockPending, entry resolvedEntry, mcVersion string) (lockResult, bool) {
	if entry.ModID == 0 || entry.FileID == 0 {
		return lockResult{}, false
	}
	source, err := resolver.ResolveCurseForgeByID(entry.ModID, entry.FileID, pending.key)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolving mod %s (cache stale: %v; will re-search)\n", pending.key, err)
		return lockResult{}, false
	}
	if pending.modDef.Source.URLPattern != "" {
		version := parseVersionFromFileName(source.FileName)
		rendered := pending.modDef.Source.RenderURL(source.ModID, source.FileID, source.FileName, version, mcVersion)
		if rendered != "" {
			source.URL = rendered
		}
	}
	fmt.Fprintf(os.Stderr, "resolving mod %s (cache hit, file verified curseforge/%d/%d/%s)\n", pending.key, source.ModID, source.FileID, source.FileName)
	return lockResult{key: pending.key, modDef: pending.modDef, source: *source}, true
}

func resolveCachedGitHubRelease(pending lockPending, entry resolvedEntry) (lockResult, bool) {
	if entry.Repo == "" || entry.Tag == "" || entry.AssetName == "" {
		return lockResult{}, false
	}
	fmt.Fprintf(os.Stderr, "resolving mod %s (cache hit github-release/%s/%s)\n", pending.key, entry.Repo, entry.AssetName)
	source := domain.LockedSource{
		Type: domain.SourceGitHubRelease, Repo: entry.Repo, Tag: entry.Tag,
		AssetName: entry.AssetName,
	}
	return lockResult{key: pending.key, modDef: pending.modDef, source: source}, true
}

func collectLockResults(lock *domain.PackLock, results <-chan lockResult) []lockFailure {
	failures := make([]lockFailure, 0)
	for result := range results {
		if result.err != nil {
			fmt.Fprintf(os.Stderr, "lock: mod %s failed: %v\n", result.key, result.err)
			failures = append(failures, lockFailure{key: result.key, errMsg: result.err.Error()})
			continue
		}
		scope := result.modDef.Scope
		if scope == "" {
			scope = domain.ScopeShared
		}
		lock.Mods[result.key] = domain.LockedMod{
			Name: result.modDef.Name, Scope: scope,
			Identity: &domain.Identity{
				Source:     fmt.Sprintf("%s:%s", result.source.Type, result.source.FileName),
				Confidence: "source-only",
			},
			Source: result.source,
			Hash:   SpecFingerprint(result.modDef.Source),
		}
		reportLockedMod(result)
	}
	return failures
}

func reportLockedMod(result lockResult) {
	if result.source.Type == domain.SourceCurseForge {
		fmt.Fprintf(os.Stderr, "locked mod %s -> %s/%d/%d/%s\n", result.key, result.source.Type, result.source.ModID, result.source.FileID, result.source.FileName)
		return
	}
	fmt.Fprintf(os.Stderr, "locked mod %s -> %s/%s\n", result.key, result.source.Type, result.source.FileName)
}

func persistResolvedEntries(entries *sync.Map, loaded resolvedCache, mcVersion, loader string) {
	cacheMap := make(map[string]resolvedEntry, len(loaded))
	entries.Range(func(keyValue, entryValue any) bool {
		key, keyOK := keyValue.(string)
		entry, entryOK := entryValue.(resolvedEntry)
		if keyOK && entryOK {
			cacheMap[key] = entry
		}
		return true
	})
	if err := saveResolvedCache(mcVersion, loader, cacheMap); err != nil {
		fmt.Fprintf(os.Stderr, "lock: warning: failed to persist resolved cache: %v\n", err)
	} else {
		fmt.Fprintf(os.Stderr, "lock: persisted %d resolved mod id(s) to %s\n", len(cacheMap), resolvedCachePath(mcVersion, loader))
	}
}

func reportLockFailures(failures []lockFailure) {
	if len(failures) == 0 {
		return
	}
	fmt.Fprintf(os.Stderr, "lock: the following mods failed to resolve and need attention:\n")
	for _, failure := range failures {
		fmt.Fprintf(os.Stderr, "  - %s: %s\n", failure.key, failure.errMsg)
	}
	fmt.Fprintf(os.Stderr, "lock: failed mods are NOT in the lock file; fix the underlying problem and re-run `mcmod lock`\n")
}
