// File: internal/service/build_validation.go
// Created: 2026-06-20
// Description: Build-time validation (class conflict scan, missing required deps).

package service

import (
	"archive/zip"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/metadata"
)

const (
	serviceNeoForge         = "neoforge"
	serviceFabric           = "fabric"
	minecraftDependency     = "minecraft"
	anyDependencyVersion    = "any"
	sharedScopeLabel        = "Shared"
	releaseIndexTypePackage = "package"
)

type (
	modJarScan struct {
		key        string
		path       string
		metadata   *metadata.ModInfo
		bundledIDs []string
	}

	// validateModFiles checks all selected mod jars before an artifact is written.
	// It reports every class conflict, unreadable jar, and missing required
	// dependency found in the same pass.

	missingDependency struct {
		modID   string
		version string
		owners  []string
	}
)

var (
	builtInModDeps = map[string]map[string]bool{
		serviceNeoForge: {
			minecraftDependency: true,
			"java":              true,
			serviceNeoForge:     true,
			"forge":             true,
			"minecraftc":        true,
		},
		serviceFabric: {
			minecraftDependency:                   true,
			"java":                                true,
			"fabricloader":                        true,
			"fabric-api-base":                     true,
			"fabric-api":                          true,
			"fabric-rendering-data-attachment-v1": true,
		},
	}
)

func validateModFiles(bc *buildContext, modFiles map[string]string) error {
	owners, scans, unreadable := scanModJars(modFiles)
	var sections []string
	conflicts := findClassConflicts(owners)
	if len(conflicts) > 0 {
		sections = append(sections, "class conflicts:\n"+strings.Join(conflicts, "\n"))
	}
	if len(unreadable) > 0 {
		sections = append(sections, "unreadable jars:\n"+strings.Join(unreadable, "\n"))
	}
	missing := collectMissingRequiredDeps(bc, scans)
	if len(missing) > 0 {
		lines := make([]string, 0, len(missing))
		for _, item := range missing {
			lines = append(lines, "  - "+item)
		}
		sections = append(sections, "missing required dependencies:\n"+strings.Join(lines, "\n"))
	}
	if len(sections) == 0 {
		return nil
	}
	return fmt.Errorf("%w\n%s\nhint: resolve every listed conflict or dependency before rebuilding", errBuildModValidationFailed, strings.Join(sections, "\n"))
}

func scanModJars(modFiles map[string]string) (owners map[string][]modJarScan, scans []modJarScan, unreadable []string) {
	keys := make([]string, 0, len(modFiles))
	for key := range modFiles {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	owners = make(map[string][]modJarScan)
	scans = make([]modJarScan, 0, len(keys))
	for _, key := range keys {
		jarPath := modFiles[key]
		r, err := zip.OpenReader(jarPath)
		if err != nil {
			unreadable = append(unreadable, fmt.Sprintf("  - %s (%s): %v", key, filepath.Base(jarPath), err))
			continue
		}
		for _, entry := range r.File {
			if strings.HasSuffix(entry.Name, ".class") && !strings.HasSuffix(entry.Name, "/") {
				owners[entry.Name] = append(owners[entry.Name], modJarScan{key: key, path: jarPath})
			}
		}
		if closeErr := r.Close(); closeErr != nil {
			unreadable = append(unreadable, fmt.Sprintf("  - %s (%s): close archive: %v", key, filepath.Base(jarPath), closeErr))
		}
		info, metadataErr := metadata.ReadJarMetadata(jarPath)
		if metadataErr != nil || info == nil || info.ModID == "" {
			info = nil
		}
		bundledIDs, bundledErr := metadata.ReadBundledNeoForgeModIDs(jarPath)
		if bundledErr != nil {
			unreadable = append(unreadable, fmt.Sprintf("  - %s (%s): %v", key, filepath.Base(jarPath), bundledErr))
		}
		scans = append(scans, modJarScan{key: key, path: jarPath, metadata: info, bundledIDs: bundledIDs})
	}

	return owners, scans, unreadable
}

func findClassConflicts(owners map[string][]modJarScan) []string {
	var conflicts []string
	classPaths := make([]string, 0, len(owners))
	for classPath := range owners {
		classPaths = append(classPaths, classPath)
	}
	sort.Strings(classPaths)
	for _, classPath := range classPaths {
		entries := owners[classPath]
		if len(entries) < 2 {
			continue
		}
		parts := make([]string, 0, len(entries))
		for _, entry := range entries {
			parts = append(parts, fmt.Sprintf("%s (%s)", entry.key, filepath.Base(entry.path)))
		}
		conflicts = append(conflicts, fmt.Sprintf("  - %s: %s", classPath, strings.Join(parts, ", ")))
	}
	return conflicts
}

func detectMissingRequiredDeps(bc *buildContext, modFiles map[string]string) error {
	scans := make([]modJarScan, 0, len(modFiles))
	for key, jarPath := range modFiles {
		info, err := metadata.ReadJarMetadata(jarPath)
		if err == nil && info != nil && info.ModID != "" {
			bundledIDs, bundledErr := metadata.ReadBundledNeoForgeModIDs(jarPath)
			if bundledErr != nil {
				return fmt.Errorf("read bundled mods for %s: %w", key, bundledErr)
			}
			scans = append(scans, modJarScan{key: key, path: jarPath, metadata: info, bundledIDs: bundledIDs})
		}
	}
	missing := collectMissingRequiredDeps(bc, scans)
	if len(missing) == 0 {
		return nil
	}
	lines := make([]string, 0, len(missing))
	for _, item := range missing {
		lines = append(lines, "  - "+item)
	}
	return fmt.Errorf("%w\nmissing required dependencies:\n%s\nhint: resolve every listed conflict or dependency before rebuilding", errBuildModValidationFailed, strings.Join(lines, "\n"))
}

func collectMissingRequiredDeps(bc *buildContext, scans []modJarScan) []string {
	provided := make(map[string]bool)
	for _, scan := range scans {
		if scan.metadata != nil {
			provided[strings.ToLower(scan.metadata.ModID)] = true
		}
		for _, id := range scan.bundledIDs {
			provided[strings.ToLower(id)] = true
		}
	}
	whitelist := builtInModDeps[loaderFamily(bc.Loader)]
	missing := make(map[string]*missingDependency)
	for _, scan := range scans {
		if scan.metadata == nil {
			continue
		}
		for _, dep := range scan.metadata.Dependencies {
			recordMissingDependency(missing, dep, scan.key, whitelist, provided)
		}
	}
	ids := make([]string, 0, len(missing))
	for id := range missing {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		item := missing[id]
		sort.Strings(item.owners)
		result = append(result, fmt.Sprintf("%s %s; required by %s", item.modID, item.version, strings.Join(item.owners, ", ")))
	}
	return result
}

func recordMissingDependency(missing map[string]*missingDependency, dep metadata.DepInfo, owner string, whitelist, provided map[string]bool) {
	if !dep.Required {
		return
	}
	id := strings.ToLower(dep.ModID)
	if whitelist[id] || provided[id] {
		return
	}
	version := dep.Ref
	if version == "" {
		version = anyDependencyVersion
	}
	item, ok := missing[id]
	if !ok {
		item = &missingDependency{modID: id, version: version}
		missing[id] = item
	}
	if item.version == anyDependencyVersion && version != anyDependencyVersion {
		item.version = version
	}
	item.owners = append(item.owners, fmt.Sprintf("%s requires %s", owner, version))
}

// loaderFamily returns the loader family used by metadata identifiers per
// spec 9.15. Both `fabric` and the legacy `fabricloader` collapse to
// `fabric`; the rest of the supported loaders are 1-to-1.
func loaderFamily(loader string) string {
	switch loader {
	case serviceFabric, "fabricloader":
		return serviceFabric
	default:
		return loader
	}
}
