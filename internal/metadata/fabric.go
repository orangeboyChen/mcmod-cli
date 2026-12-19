// File: internal/metadata/fabric.go
// Created: 2026-12-09
// Description: Fabric jar metadata reader (fabric.mod.json).

// Package metadata reads mod metadata from JAR files.
package metadata

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// FabricMod represents fabric.mod.json content.
type FabricMod struct {
	ID           string
	Version      string
	Dependencies json.RawMessage
	Raw          map[string]json.RawMessage
}

// ParseFabricDepends parses Fabric depends into DepInfo list.
func ParseFabricDepends(raw json.RawMessage) []DepInfo {
	var result []DepInfo
	var deps map[string]any
	if err := json.Unmarshal(raw, &deps); err != nil {
		return result
	}
	for key, val := range deps {
		required := true
		s := fmt.Sprintf("%v", val)
		if items, ok := val.([]any); ok {
			var choices []string
			for _, item := range items {
				choices = append(choices, fmt.Sprint(item))
			}
			s = strings.Join(choices, " || ")
		}
		if strings.Contains(s, "suggests") || strings.Contains(s, "recommends") {
			required = false
		}
		result = append(result, DepInfo{
			ModID:    key,
			Ref:      s,
			Required: required,
		})
	}
	return result
}

// ReadFabricMetadata reads mod info from fabric.mod.json in a jar.
func ReadFabricMetadata(jarPath string) (result *ModInfo, retErr error) {
	r, err := zip.OpenReader(jarPath)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := r.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close fabric jar: %w", err))
		}
	}()

	for _, file := range r.File {
		if file.Name != fabricJSON {
			continue
		}
		data, err := readZipEntry(file)
		if err != nil {
			continue
		}
		info, err := decodeFabricMod(data)
		if err == nil {
			return info, nil
		}
	}
	return &ModInfo{}, nil
}

func decodeFabricMod(data []byte) (*ModInfo, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, fmt.Errorf("decode fabric metadata: %w", err)
	}
	info := ModInfo{Fabric: true}
	if id, ok := fields["id"]; ok {
		if err := json.Unmarshal(id, &info.ModID); err != nil {
			return nil, fmt.Errorf("decode fabric mod id: %w", err)
		}
	}
	if version, ok := fields["version"]; ok {
		if err := json.Unmarshal(version, &info.Version); err != nil {
			return nil, fmt.Errorf("decode fabric version: %w", err)
		}
	}
	if dependencies, ok := fields["depends"]; ok {
		info.Dependencies = ParseFabricDepends(dependencies)
	}
	for _, kind := range []string{"breaks", "conflicts"} {
		for _, dep := range ParseFabricDepends(fields[kind]) {
			dep.Required = false
			dep.Incompatible = kind == "breaks"
			dep.Advisory = !dep.Incompatible
			info.Dependencies = append(info.Dependencies, dep)
		}
	}
	return &info, nil
}
