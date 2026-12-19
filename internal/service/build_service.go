// File: internal/service/build_service.go
// Created: 2026-06-20
// Description: Build artifact generation entry points.

package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	errLockIsNil                              = errors.New("lock is nil")
	errSpecIsNil                              = errors.New("spec is nil")
	errArtifactAlreadyExistsAt                = errors.New("artifact already exists at ")
	errBuildCFNoCurseforgeSourcedMods         = errors.New("build cf: no curseforge-sourced mods in lock (skipped ")
	errBuildDependencyLockIsIncompleteMissing = errors.New("build: dependency lock is incomplete; missing mod(s): ")
	errBuildModValidationFailed               = errors.New("build: mod validation failed")
	errMod                                    = errors.New("mod ")
	errNoModJarsResolvedForTarget             = errors.New("no mod jars resolved for target ")
	errNoModsForTarget                        = errors.New("no mods for target ")
	errUnsupportedBuildTarget                 = errors.New("unsupported build target ")
)

// buildContext carries resolved information for one (mc, loader) build run.
type buildContext struct {
	Spec          *domain.PackSpec
	Lock          *domain.PackLock
	McVersion     string
	Loader        string
	LoaderVersion string
	RootDir       string
}

// BuildArtifact builds the artifact(s) for a single (mcVersion, target) pair
// using the default (non-forced) semantics. See BuildArtifactWith for the
// long-form documentation and force handling.
func BuildArtifact(spec *domain.PackSpec, lock *domain.PackLock, mcVersion, target string) error {
	return BuildArtifactWith(spec, lock, mcVersion, target, false)
}

// BuildArtifactAndReturnPath behaves like BuildArtifactWith but returns the
// on-disk zip path that was produced for the given target. It is used by the
// CLI to print a "artifact <target>: <path>" line per spec 7.5.
func BuildArtifactAndReturnPath(spec *domain.PackSpec, lock *domain.PackLock, mcVersion, target string, force bool) (string, error) {
	loader, loaderVer := loaderFromLock(lock)
	bc := &buildContext{
		Spec:          spec,
		Lock:          lock,
		McVersion:     mcVersion,
		Loader:        loader,
		LoaderVersion: loaderVer,
		RootDir:       ".",
	}
	if target == domain.TargetBoth || target == "" {
		if err := ValidateBothBuildTargets(spec, lock, mcVersion); err != nil {
			return "", err
		}
		if err := buildOneArtifactWith(spec, lock, mcVersion, domain.ScopeClient, force); err != nil {
			return "", err
		}
		if err := buildOneArtifactWith(spec, lock, mcVersion, domain.ScopeServer, force); err != nil {
			return "", err
		}
		return bc.zipPath(domain.TargetBoth), nil
	}
	if err := buildOneArtifactWith(spec, lock, mcVersion, target, force); err != nil {
		return "", err
	}
	return bc.zipPath(target), nil
}

// BuildArtifactWith behaves like BuildArtifact but optionally overwrites
// existing artifacts when force is true.
func BuildArtifactWith(spec *domain.PackSpec, lock *domain.PackLock, mcVersion, target string, force bool) error {
	if spec == nil {
		return errSpecIsNil
	}
	if lock == nil {
		return errLockIsNil
	}
	if target == domain.TargetBoth || target == "" {
		if err := ValidateBothBuildTargets(spec, lock, mcVersion); err != nil {
			return err
		}
		if err := buildOneArtifactWith(spec, lock, mcVersion, domain.ScopeClient, force); err != nil {
			return err
		}
		return buildOneArtifactWith(spec, lock, mcVersion, domain.ScopeServer, force)
	}
	return buildOneArtifactWith(spec, lock, mcVersion, target, force)
}

// ValidateBuildLock ensures every mod in the packspec has a corresponding
// entry in the dependency lock before any artifact is written.
func ValidateBuildLock(spec *domain.PackSpec, lock *domain.PackLock, target string) error {
	if spec == nil {
		return errSpecIsNil
	}
	if lock == nil {
		return errLockIsNil
	}
	missing := make([]string, 0)
	for key, mod := range spec.Mods {
		if len(mod.Loader) > 0 && !containsLoader(mod.Loader, lock.Loader) {
			continue
		}
		if target == domain.ScopeClient && mod.Scope == domain.ScopeServer {
			continue
		}
		if target == domain.ScopeServer && mod.Scope == domain.ScopeClient {
			continue
		}
		if _, ok := lock.Mods[key]; !ok {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("%w%s\nhint: run `mcmod lock %s %s` before building", errBuildDependencyLockIsIncompleteMissing, strings.Join(missing, ", "), lock.MinecraftVersion, lock.Loader)
	}
	return nil
}

// ValidateBothBuildTargets resolves and validates both target mod sets before
// either artifact is written. Packs with only one target can use --target.
func ValidateBothBuildTargets(spec *domain.PackSpec, lock *domain.PackLock, mcVersion string) error {
	if spec == nil {
		return errSpecIsNil
	}
	if lock == nil {
		return errLockIsNil
	}
	bc := &buildContext{Spec: spec, Lock: lock, McVersion: mcVersion, Loader: lock.Loader, LoaderVersion: lock.LoaderVersion, RootDir: "."}
	targets := []string{domain.ScopeClient, domain.ScopeServer}
	keysByTarget := make(map[string][]string, len(targets))
	for _, target := range targets {
		if err := ValidateBuildLock(spec, lock, target); err != nil {
			return fmt.Errorf("validate %s build: %w", target, err)
		}
		keys := bc.modsForTarget(target)
		if len(keys) == 0 {
			other := domain.ScopeClient
			if target == domain.ScopeClient {
				other = domain.ScopeServer
			}
			return fmt.Errorf("%w%s\nhint: use --target %s", errNoModsForTarget, target, other)
		}
		sort.Strings(keys)
		keysByTarget[target] = keys
	}
	for _, target := range targets {
		keys := keysByTarget[target]
		modFiles := make(map[string]string, len(keys))
		for _, key := range keys {
			jarPath, err := bc.resolveModJar(key, lock.Mods[key])
			if err != nil {
				return fmt.Errorf("prepare %s mod %s: %w", target, key, err)
			}
			modFiles[key] = jarPath
		}
		if err := validateUniqueModJarFilenames(modFiles); err != nil {
			return fmt.Errorf("validate %s target: %w", target, err)
		}
		if err := validateTarget(bc, modFiles, target, nil); err != nil {
			return fmt.Errorf("validate %s target: %w", target, err)
		}
	}
	return nil
}

func containsLoader(loaders []string, loader string) bool {
	for _, candidate := range loaders {
		if candidate == loader {
			return true
		}
	}
	return false
}

// buildOneArtifact creates a single zip for the given target.
func buildOneArtifact(spec *domain.PackSpec, lock *domain.PackLock, mcVersion, target string) error {
	return buildOneArtifactWith(spec, lock, mcVersion, target, false)
}

// buildOneArtifactWith creates a single zip for the given target, optionally
// allowing overwrite of an existing artifact when force is true.
func buildOneArtifactWith(spec *domain.PackSpec, lock *domain.PackLock, mcVersion, target string, force bool) error {
	if target != domain.ScopeClient && target != domain.ScopeServer {
		return fmt.Errorf("%w%q (want client, server, or both)", errUnsupportedBuildTarget, target)
	}
	if err := ValidateBuildLock(spec, lock, target); err != nil {
		return err
	}
	loader, loaderVer := loaderFromLock(lock)
	bc := &buildContext{
		Spec:          spec,
		Lock:          lock,
		McVersion:     mcVersion,
		Loader:        loader,
		LoaderVersion: loaderVer,
		RootDir:       ".",
	}
	keys := bc.modsForTarget(target)
	if len(keys) == 0 {
		return fmt.Errorf("%w%s", errNoModsForTarget, target)
	}
	modFiles := make(map[string]string)
	for _, key := range keys {
		locked, ok := lock.Mods[key]
		if !ok {
			return fmt.Errorf("%w%s missing from lock", errMod, key)
		}
		jarPath, err := bc.resolveModJar(key, locked)
		if err != nil {
			return fmt.Errorf("build: resolve mod %s: %w", key, err)
		}
		modFiles[key] = jarPath
	}
	if len(modFiles) == 0 {
		return fmt.Errorf("%w%s", errNoModJarsResolvedForTarget, target)
	}
	out := bc.zipPath(target)
	return bc.buildZipWith(target, out, modFiles, force)
}

// BuildClientServerBuild processes the full build pipeline for all loaders.
func BuildClientServerBuild(spec *domain.PackSpec, mcVersion string) error {
	for _, ln := range spec.LoaderName {
		loader, _ := domain.ParseLoaderName(ln)
		lock, err := LoadLock(mcVersion, loader)
		if err != nil {
			return fmt.Errorf("load lock for %s: %w", loader, err)
		}
		if err := ValidateBothBuildTargets(spec, lock, mcVersion); err != nil {
			return fmt.Errorf("validate build targets for %s: %w", loader, err)
		}
		if err := BuildArtifact(spec, lock, mcVersion, domain.ScopeClient); err != nil {
			return fmt.Errorf("build client %s: %w", loader, err)
		}
		if err := BuildArtifact(spec, lock, mcVersion, domain.ScopeServer); err != nil {
			return fmt.Errorf("build server %s: %w", loader, err)
		}
	}
	return nil
}

// loaderFromLock returns the loader name and version for a PackLock.
func loaderFromLock(lock *domain.PackLock) (loader, loaderVersion string) {
	if lock == nil {
		return "", ""
	}
	return lock.Loader, lock.LoaderVersion
}
