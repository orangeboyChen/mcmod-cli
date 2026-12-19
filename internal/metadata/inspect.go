// File: internal/metadata/inspect.go
// Created: 2026-12-19
// Description: Inspects bounded nested archives without loading JVM code.

package metadata

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
)

const (
	legacyTOML   = "META-INF/mods.toml"
	neoForgeTOML = "META-INF/neoforge.mods.toml"
	fabricJSON   = "fabric.mod.json"
	maxEntrySize = 128 << 20
	maxJarDepth  = 6
	maxScanBytes = 512 << 20
)

var errScanLimit = errors.New("archive scan limit exceeded")

type (
	archiveScan struct {
		analyze   bool
		remaining uint64
		jars      []Archive
	}

	// Archive contains evidence from a single top-level or bundled jar.
	Archive struct {
		Path       string
		Info       *ModInfo
		Classes    []string
		Digests    map[string][sha256.Size]byte
		References map[string]string
		Overwrites map[string]string
		Configs    map[string][sha256.Size]byte
		Skipped    int
	}
)

// InspectJar walks a jar and its bundled dependencies with a shared byte budget.
// Set analyze to false for preflight checks that need only class paths and metadata.
func InspectJar(path string, analyze bool) (archives []Archive, retErr error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer func() { retErr = errors.Join(retErr, r.Close()) }()
	scan := archiveScan{remaining: maxScanBytes, analyze: analyze}
	err = scan.walk(r.File, "", 0)
	return scan.jars, err
}

func (s *archiveScan) walk(files []*zip.File, path string, depth int) error {
	if depth > maxJarDepth {
		return errScanLimit
	}
	jar := Archive{Path: path, Digests: make(map[string][sha256.Size]byte), References: make(map[string]string), Overwrites: make(map[string]string), Configs: make(map[string][sha256.Size]byte)}
	for _, entry := range files {
		if !inspectEntry(entry.Name) {
			continue
		}
		if entry.UncompressedSize64 > s.remaining {
			return errScanLimit
		}
		s.remaining -= entry.UncompressedSize64
		data, err := readZipEntry(entry)
		if err != nil {
			return fmt.Errorf("read %s: %w", entry.Name, err)
		}
		// Preflight skips only advisory bytecode analysis. Both passes must
		// enforce the same limits and surface the same archive read errors.
		if !s.analyze && strings.HasSuffix(entry.Name, ".class") {
			jar.Classes = append(jar.Classes, entry.Name)
			continue
		}
		if bundled(entry.Name) {
			nested, openErr := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if openErr != nil {
				return fmt.Errorf("open bundled jar %s: %w", entry.Name, openErr)
			}
			if err := s.walk(nested.File, path+"!"+entry.Name, depth+1); err != nil {
				return err
			}
		} else {
			jar.add(entry.Name, data)
		}
	}
	s.jars = append(s.jars, jar)
	return nil
}

func bundled(name string) bool {
	return strings.HasSuffix(name, ".jar") && (strings.HasPrefix(name, "META-INF/jarjar/") || strings.HasPrefix(name, "META-INF/jars/"))
}

func inspectEntry(name string) bool {
	switch name {
	case neoForgeTOML, legacyTOML, fabricJSON:
		return true
	default:
		return bundled(name) || strings.HasSuffix(name, ".class") || strings.HasSuffix(name, ".json") && strings.Contains(name, "mixin")
	}
}

func (a *Archive) add(name string, data []byte) {
	switch name {
	case neoForgeTOML, legacyTOML:
		if name == neoForgeTOML || a.Info == nil || a.Info.Fabric {
			a.Info = &ModInfo{}
			a.Info.applyNeoForgeTOML(data)
		}
	case fabricJSON:
		if a.Info == nil {
			if info, err := decodeFabricMod(data); err == nil {
				a.Info = info
			}
		}
	default:
		if strings.HasSuffix(name, ".json") {
			a.Configs[name] = sha256.Sum256(data)
			return
		}
		a.Digests[name] = sha256.Sum256(data)
		a.Classes = append(a.Classes, name)
		if !readClass(data, func(ref string) {
			if _, ok := a.References[ref]; !ok {
				a.References[ref] = name
			}
		}, func(signature string) {
			a.Overwrites[signature] = name
		}) {
			a.Skipped++
		}
	}
}
