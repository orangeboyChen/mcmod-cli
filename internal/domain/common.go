// File: internal/domain/common.go
// Created: 2026-06-20
// Description: Shared constants and small value types for the domain package.

// Package domain defines pack specifications, locks, and validation.
package domain

type (

	// Version is the mcmod CLI release version. It is the single source of
	// truth printed by `mcmod version` and consumed by release tooling.

	// Source type constants used by ModSource.Type and LockedSource.Type.

	// Scope constants used by ModSpec.Scope and LockedMod.Scope.

	// Build target constants used by EntrySpec.Target, BuildTarget, and release
	// artifact routing.

	// BuildTarget represents a build target type.
	BuildTarget string

	// EntrySpec represents an entry configuration.
	EntrySpec struct {
		Name         string      `json:"name"`
		ArtifactName string      `json:"artifactName,omitempty"`
		Target       BuildTarget `json:"target,omitempty"`
	}

	// LoaderEntry holds a parsed loader name and version.
	LoaderEntry struct {
		Name    string
		Version string
	}
)

const (
	// Version is the mcmod CLI release version.
	Version = "0.1.1-canary.2"

	// SourceCurseForge and its peers name supported mod source types.
	SourceCurseForge = "curseforge"
	// SourceGitHubRelease identifies GitHub release assets.
	SourceGitHubRelease = "github-release"
	// SourceGit identifies nested Git packspecs.
	SourceGit = "git"
	// SourceLocal identifies a local jar.
	SourceLocal = "local"
	// SourceURL identifies a direct download URL.
	SourceURL = "url"

	// ScopeShared and its peers name supported mod scopes.
	ScopeShared = "shared"
	// ScopeClient includes a mod only in client builds.
	ScopeClient = "client"
	// ScopeServer includes a mod only in server builds.
	ScopeServer = "server"

	// TargetClient and its peers name supported build targets.
	TargetClient = "client"
	// TargetServer builds a server artifact.
	TargetServer = "server"
	// TargetBoth builds client and server artifacts.
	TargetBoth = "both"
)
