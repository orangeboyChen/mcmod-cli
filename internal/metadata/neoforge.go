// File: internal/metadata/neoforge.go
// Created: 2026-06-20
// Description: NeoForge jar metadata reader.

package metadata

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
)

type (
	// DepInfo represents a mod dependency.
	DepInfo struct {
		ModID        string
		Ref          string
		Required     bool
		Side         string
		Incompatible bool
		Advisory     bool
	}

	// ModInfo is generic jar metadata.
	ModInfo struct {
		Fabric       bool
		ModID        string
		Version      string
		Dependencies []DepInfo
	}
)

var errNoNeoForgeModID = errors.New("neoforge: no modid found in jar metadata")

// ReadNeoForgeMetadata reads mod info from a jar's neoforge.mods.toml.
func ReadNeoForgeMetadata(jarPath string) (result *ModInfo, retErr error) {
	r, err := zip.OpenReader(jarPath)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := r.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close neoforge jar: %w", err))
		}
	}()
	return readNeoForgeMetadataFiles(r.File)
}

func readNeoForgeMetadataFiles(files []*zip.File) (*ModInfo, error) {
	var info ModInfo
	// targetFiles is ordered by preference. Only the first file that is
	// present is parsed: a jar carrying both (common in Forge -> NeoForge
	// migrations) used to have each of its dependency tables counted twice,
	// which duplicated every entry in the build validation report.
	targetFiles := []string{neoForgeTOML, legacyTOML}
	for _, target := range targetFiles {
		if !hasZipEntry(files, target) {
			continue
		}
		for _, f := range files {
			if f.Name != target {
				continue
			}
			data, err := readZipEntry(f)
			if err != nil {
				continue
			}

			info.applyNeoForgeTOML(data)
		}
		break
	}

	if info.ModID == tomlEmpty {
		return nil, errNoNeoForgeModID
	}
	return &info, nil
}

// ReadBundledNeoForgeModIDs returns mod IDs provided by Jar-in-Jar entries.
func ReadBundledNeoForgeModIDs(jarPath string) (ids []string, retErr error) {
	r, err := zip.OpenReader(jarPath)
	if err != nil {
		return nil, fmt.Errorf("open bundled mod jar: %w", err)
	}
	defer func() {
		if err := r.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close bundled mod jar: %w", err))
		}
	}()
	for _, entry := range r.File {
		if !strings.HasSuffix(entry.Name, ".jar") ||
			(!strings.HasPrefix(entry.Name, "META-INF/jarjar/") && !strings.HasPrefix(entry.Name, "META-INF/jars/")) {
			continue
		}
		data, err := readZipEntry(entry)
		if err != nil {
			return nil, fmt.Errorf("read bundled jar %s: %w", entry.Name, err)
		}
		nested, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, fmt.Errorf("open bundled jar %s: %w", entry.Name, err)
		}
		info, err := readNeoForgeMetadataFiles(nested.File)
		if err == nil && info.ModID != tomlEmpty {
			ids = append(ids, info.ModID)
		}
	}
	return ids, nil
}

// applyNeoForgeTOML folds one neoforge.mods.toml payload into info, reading
// the mod id, version, and dependency tables.
func (info *ModInfo) applyNeoForgeTOML(data []byte) {
	parsed := parseSimpleTOML(data)
	// The mod id and version belong to [[mods]], never to a dependency table.
	// Older fixtures without a mods table retain the flat-key fallback.
	if modID, ok := firstTOMLTableValue(data, "modid", "modId"); ok {
		info.ModID = modID
	} else if modID, ok := parsed["modid"].(string); ok {
		info.ModID = modID
	} else if modID, ok := parsed["modId"].(string); ok {
		info.ModID = modID
	}
	if ver, ok := firstTOMLTableValue(data, "version"); ok {
		info.Version = ver
	} else if ver, ok := parsed["version"].(string); ok {
		info.Version = ver
	}
	info.Dependencies = append(info.Dependencies, parseNeoForgeDependencies(data)...)
}

// hasZipEntry reports whether a zip entry with the exact name exists.
func hasZipEntry(files []*zip.File, name string) bool {
	for _, f := range files {
		if f.Name == name {
			return true
		}
	}
	return false
}

func parseNeoForgeDependencies(data []byte) []DepInfo {
	lines := strings.Split(string(data), tomlNewline)
	var result []DepInfo
	current := -1
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			if strings.HasPrefix(tomlTableName(line), "dependencies.") {
				result = append(result, DepInfo{Required: true})
				current = len(result) - 1
			} else {
				current = -1
			}
			continue
		}
		if current < 0 || !strings.Contains(line, "=") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(parts[0])
		value := tomlScalarValue(parts[1])
		switch key {
		case "modId":
			result[current].ModID = value
		case "mandatory":
			result[current].Required = value == "true"
		case "type":
			result[current].Required = strings.EqualFold(value, "required")
			result[current].Incompatible = strings.EqualFold(value, "incompatible")
			result[current].Advisory = strings.EqualFold(value, "discouraged")
		case "side":
			result[current].Side = strings.ToLower(value)
		case "versionRange":
			result[current].Ref = value
		}
	}
	filtered := result[:0]
	for _, dep := range result {
		if dep.ModID != tomlEmpty {
			filtered = append(filtered, dep)
		}
	}
	return filtered
}

// Constants shared by the TOML scanners in this file.
const (
	// modsTable is the TOML table carrying a NeoForge mod's own identity.
	modsTable = "mods"
	// tomlKeySep splits a TOML key from its value.
	tomlKeySep = "="
	// tomlKeyValue is the max number of parts a key=value line splits into.
	tomlKeyValue = 2
	// tomlNewline and tomlEmpty are the line separator and the empty-string
	// sentinel used by both TOML scanners.
	tomlNewline = "\n"
	tomlEmpty   = ""
)

// firstTOMLTableValue returns the value of the first matching key inside the
// first `[mods]` (or `[[mods]]`) section of a TOML document. Keys
// outside that section are ignored. It returns false when the table or the
// key is absent.
//
// NeoForge's neoforge.mods.toml declares the mod's own id under `[[mods]]`
// and every dependency's id under `[[dependencies.<modId>]]`, so both share
// the key name `modId`. Only the `[[mods]]` value identifies the jar.
func firstTOMLTableValue(data []byte, keys ...string) (string, bool) {
	lines := strings.Split(string(data), tomlNewline)
	inTable := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			name := tomlTableName(line)
			inTable = name == modsTable || strings.HasPrefix(name, modsTable+".")
			continue
		}
		if !inTable || !strings.Contains(line, tomlKeySep) || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, tomlKeySep, tomlKeyValue)
		key := strings.TrimSpace(parts[0])
		for _, want := range keys {
			if key == want {
				return tomlScalarValue(parts[1]), true
			}
		}
	}
	return tomlEmpty, false
}

func parseSimpleTOML(data []byte) map[string]any {
	result := make(map[string]any)
	lines := strings.Split(string(data), tomlNewline)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, tomlKeySep) && !strings.HasPrefix(line, "[") && !strings.HasPrefix(line, "#") {
			parts := strings.SplitN(line, tomlKeySep, tomlKeyValue)
			key := strings.TrimSpace(parts[0])
			result[key] = tomlScalarValue(parts[1])
		}
	}
	return result
}

// tomlTableName ignores trailing comments after a TOML table header.
func tomlTableName(line string) string {
	if strings.HasPrefix(line, "[[") {
		if end := strings.Index(line, "]]"); end > 2 {
			return strings.TrimSpace(line[2:end])
		}
		return tomlEmpty
	}
	if strings.HasPrefix(line, "[") {
		if end := strings.IndexByte(line, ']'); end > 1 {
			return strings.TrimSpace(line[1:end])
		}
	}
	return tomlEmpty
}

// tomlScalarValue reads a quoted or bare scalar without its inline comment.
func tomlScalarValue(raw string) string {
	value := strings.TrimSpace(raw)
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') {
		if end := strings.IndexByte(value[1:], value[0]); end >= 0 {
			return value[1 : end+1]
		}
	}
	if end := strings.IndexByte(value, '#'); end >= 0 {
		value = value[:end]
	}
	return strings.TrimSpace(value)
}
