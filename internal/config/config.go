// File: internal/config/config.go
// Created: 2026-06-20
// Description: Configuration management for project API keys.

// Package config resolves project configuration and API keys.
package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Store stores the current project configuration for mcmod.
type Store struct {
	CFKey string `json:"cfKey,omitempty"`
}

// ReadEnvCFKey returns the CurseForge API key from environment.
func ReadEnvCFKey() string {
	return os.Getenv("CURSEFORGE_API_KEY")
}

const projectConfigDir = ".mcmod"

func projectConfigPath() string { return filepath.Join(projectConfigDir, "config.json") }

// ReadUserConfig is a compatibility alias for ReadProjectConfig.
func ReadUserConfig() (*Store, error) {
	return ReadProjectConfig()
}

// WriteUserConfig is a compatibility alias for WriteProjectConfig.
func WriteUserConfig(key string) error {
	return WriteProjectConfig(key)
}

// ReadProjectConfig returns project config from .mcmod/config.json.
func ReadProjectConfig() (*Store, error) {
	data, err := os.ReadFile(projectConfigPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read project config: %w", err)
	}
	var cfg Store
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// WriteProjectConfig writes project config to .mcmod/config.json.
func WriteProjectConfig(key string) error {
	dir := projectConfigDir
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	cfg := &Store{CFKey: key}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(projectConfigPath(), data, 0o600)
}

// GetCFKey returns the effective CF key using priority: env > project config.
func GetCFKey() string {
	if k := ReadEnvCFKey(); k != "" {
		return k
	}
	if cfg, err := ReadProjectConfig(); err == nil && cfg != nil && cfg.CFKey != "" {
		return cfg.CFKey
	}
	return ""
}

// LoadDotEnv reads key=value pairs from the given file and applies them to
// the process environment when not already set. Values are not expanded for
// shell-style $VAR references. A missing file is not an error.
func LoadDotEnv(path string) (retErr error) {
	if path == "" {
		return nil
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open dotenv directory: %w", err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close dotenv directory: %w", err))
		}
	}()

	f, err := root.Open(filepath.Base(path))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open dotenv: %w", err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close dotenv: %w", err))
		}
	}()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if err := applyDotEnvLine(scanner.Text()); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan dotenv: %w", err)
	}
	return nil
}

func applyDotEnvLine(line string) error {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return nil
	}
	eq := strings.IndexByte(line, '=')
	if eq < 0 {
		return nil
	}
	key := strings.TrimSpace(line[:eq])
	value := strings.TrimSpace(line[eq+1:])
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		value = value[1 : len(value)-1]
	}
	if _, already := os.LookupEnv(key); already {
		return nil
	}
	if err := os.Setenv(key, value); err != nil {
		return fmt.Errorf("set dotenv key %q: %w", key, err)
	}
	return nil
}
