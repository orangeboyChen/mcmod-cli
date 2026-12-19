// File: internal/service/compatibility.go
// Created: 2026-12-19
// Description: Checks selected provider versions and reports potential class and Mixin conflicts.

package service

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/metadata"
)

func checkDependencies(bc *buildContext, scans []modJarScan) (problems, notes []string) {
	providers := map[string][]string{minecraftDependency: {bc.McVersion}}
	loader := loaderFamily(bc.Loader)
	if loader == serviceFabric {
		loader = fabricLoaderID
	}
	providers[loader] = []string{bc.LoaderVersion}
	for _, s := range scans {
		if s.metadata != nil {
			id := strings.ToLower(s.metadata.ModID)
			providers[id] = append(providers[id], s.metadata.Version)
		}
	}
	for _, s := range scans {
		if s.metadata == nil {
			continue
		}
		for _, dep := range s.metadata.Dependencies {
			versions := providers[strings.ToLower(dep.ModID)]
			if len(versions) == 0 {
				continue
			}
			issue, hard := dependencyIssue(bc, s, dep, versions)
			if issue == "" {
				continue
			}
			if hard {
				problems = append(problems, issue)
			} else {
				notes = append(notes, issue)
			}
		}
	}
	slices.Sort(problems)
	return problems, notes
}

func dependencyIssue(bc *buildContext, s modJarScan, d metadata.DepInfo, versions []string) (string, bool) {
	rejected, unknown := 0, false
	for _, v := range versions {
		match, known := matchesProvider(bc, d, v, s.metadata.Fabric)
		if !known {
			unknown = true
			continue
		}
		if match == (d.Incompatible || d.Advisory) {
			rejected++
		}
	}
	if rejected == 0 && !unknown {
		return "", false
	}
	reason := "requires"
	switch {
	case unknown && rejected == 0:
		reason = "cannot verify"
	case d.Incompatible:
		reason = "incompatible with"
	case d.Advisory:
		reason = "discourages"
	}
	return fmt.Sprintf("%s %s %s %s (installed %s)", s.key, reason, d.ModID, d.Ref, strings.Join(versions, ", ")), rejected == len(versions) && !d.Advisory
}

func matchesProvider(bc *buildContext, d metadata.DepInfo, v string, fabric bool) (matched, certain bool) {
	match, known := domain.VersionMatch(v, d.Ref, fabric)
	if match || !known || bc.Loader != serviceNeoForge || bc.McVersion != compatibilityMC || d.Incompatible || d.Advisory {
		return match, known
	}
	// FML VersionSupportMatrix also accepts the previous platform on 1.21.1.
	switch strings.ToLower(d.ModID) {
	case minecraftDependency:
		return domain.VersionMatch("1.21", d.Ref, false)
	case serviceNeoForge:
		return domain.VersionMatch("21.0.166", d.Ref, false)
	default:
		return match, known
	}
}

type classIndex struct {
	owners     map[string]modJarScan
	packages   map[string]bool
	collisions map[string][]string
	configs    map[string]modJarScan
	methods    map[string]string
	notes      []string
}

func classWarnings(scans []modJarScan) []string {
	index := classIndex{owners: make(map[string]modJarScan), packages: make(map[string]bool), collisions: make(map[string][]string), configs: make(map[string]modJarScan), methods: make(map[string]string)}
	for _, s := range scans {
		index.indexClasses(s)
		index.indexMixins(s)
	}
	for pair, classes := range index.collisions {
		slices.Sort(classes)
		index.notes = append(index.notes, fmt.Sprintf("nested duplicate classes in %s (%d, including %s)", pair, len(classes), classes[0]))
	}
	for _, s := range scans {
		index.missingReferences(s)
	}
	return index.notes
}

func (c *classIndex) indexClasses(s modJarScan) {
	for _, class := range s.archive.Classes {
		c.packages[path.Dir(class)] = true
		prior, ok := c.owners[class]
		if ok && (prior.archive.Path != "" || s.archive.Path != "") {
			if path.Base(class) == "module-info.class" || prior.archive.Digests[class] == s.archive.Digests[class] {
				continue
			}
			pair := prior.key + " and " + s.key
			c.collisions[pair] = append(c.collisions[pair], class)
		} else {
			c.owners[class] = s
		}
	}
	if s.archive.Skipped > 0 {
		c.notes = append(c.notes, fmt.Sprintf("%s: skipped bytecode analysis for %d malformed classes", s.key, s.archive.Skipped))
	}
}

func (c *classIndex) indexMixins(s modJarScan) {
	for file, digest := range s.archive.Configs {
		if prev, ok := c.configs[file]; ok && prev.archive.Configs[file] != digest {
			c.notes = append(c.notes, fmt.Sprintf("Mixin config %s differs in %s and %s", file, prev.key, s.key))
		} else {
			c.configs[file] = s
		}
	}
	for signature, class := range s.archive.Overwrites {
		owner := s.key + "!" + class
		if prior, ok := c.methods[signature]; ok {
			c.notes = append(c.notes, fmt.Sprintf("Mixin @Overwrite collision on %s in %s and %s", signature, prior, owner))
		} else {
			c.methods[signature] = owner
		}
	}
}

func (c *classIndex) missingReferences(s modJarScan) {
	const limit = 5
	count := 0
	for _, ref := range slices.Sorted(maps.Keys(s.archive.References)) {
		if !c.packages[path.Dir(ref)] {
			continue
		}
		if _, ok := c.owners[ref+".class"]; ok {
			continue
		}
		count++
		if count <= limit {
			c.notes = append(c.notes, fmt.Sprintf("%s!%s references missing class %s", s.key, s.archive.References[ref], ref))
		}
	}
	if count > limit {
		c.notes = append(c.notes, fmt.Sprintf("%s: %d more missing class references", s.key, count-limit))
	}
}
