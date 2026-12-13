// File: internal/cli/commands_release.go
// Created: 2026-06-20
// Description: Implements `mcmod lock release` subcommands (set/list/show/delete).

package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/service"
)

type releaseSetOptions struct {
	version, releaseType, repo, tag, name, body string
	artifactClient, artifactServer              string
	draft, prerelease                           bool
}

func newReleaseSetCmd() *cobra.Command {
	var opts releaseSetOptions
	cmd := &cobra.Command{
		Use:   "set [<minecraftVersion>] [<loader>] --version <packVersion> --type github-release --repo <owner/repo> --tag <tag>",
		Short: "Set a release record in the release index",
		RunE: func(_ *cobra.Command, args []string) error {
			return runReleaseSet(args, opts)
		},
	}
	cmd.Flags().StringVar(&opts.version, versionCommandName, "", "Release version (required)")
	cmd.Flags().StringVar(&opts.releaseType, "type", domain.SourceGitHubRelease, "Release type")
	cmd.Flags().StringVar(&opts.repo, "repo", "", "GitHub repo (required)")
	cmd.Flags().StringVar(&opts.tag, "tag", "", "Git tag (required)")
	cmd.Flags().StringVar(&opts.name, "name", "", "Release display name")
	cmd.Flags().StringVar(&opts.body, "body", "", "Release body")
	cmd.Flags().StringVar(&opts.artifactClient, "artifact-client", "", "Client artifact path")
	cmd.Flags().StringVar(&opts.artifactServer, "artifact-server", "", "Server artifact path")
	cmd.Flags().BoolVar(&opts.draft, "draft", false, "Mark as draft")
	cmd.Flags().BoolVar(&opts.prerelease, "prerelease", false, "Mark as prerelease")
	return cmd
}

func runReleaseSet(args []string, opts releaseSetOptions) error {
	mcVersion := defaultMCVersion
	if spec, err := domain.ReadPackSpec("."); err == nil {
		if version := domain.DefaultMCVersion(*spec); version != "" {
			mcVersion = version
		}
	}
	loader := ""
	if len(args) > 0 {
		mcVersion = args[0]
	}
	if len(args) > 1 {
		loader = args[1]
	}
	if opts.version == "" {
		return errReleaseSetVersionIsRequired
	}
	if opts.repo == "" {
		return errReleaseSetRepoIsRequired
	}
	if opts.tag == "" {
		return errReleaseSetTagIsRequired
	}
	github := &domain.ReleaseGitHub{
		Repo: opts.repo, Tag: opts.tag, Name: opts.name, Body: opts.body,
		Draft: opts.draft, Pre: opts.prerelease,
	}
	index, err := service.CreateReleaseRecord(mcVersion, opts.version, opts.releaseType, github)
	if err != nil {
		return fmt.Errorf("release set: %w", err)
	}
	record := index.EnsureRelease(opts.version, opts.releaseType)
	record.GitHub = *github
	for _, name := range releaseSetLoaders(loader) {
		artifact := record.Artifact[name]
		if opts.artifactClient != "" {
			artifact.Client = opts.artifactClient
		}
		if opts.artifactServer != "" {
			artifact.Server = opts.artifactServer
		}
		record.Artifact[name] = artifact
	}
	if err := service.WriteReleaseIndex(mcVersion, index); err != nil {
		return fmt.Errorf("release set: %w", err)
	}
	fmt.Printf("locked release %s %s %s -> locks/releases/%s.json\n", mcVersion, opts.version, opts.releaseType, mcVersion)
	return nil
}

func releaseSetLoaders(loader string) []string {
	if loader != "" {
		return []string{loader}
	}
	if spec, err := domain.ReadPackSpec("."); err == nil {
		if loaders := domain.DefaultLoaders(*spec); len(loaders) > 0 {
			return loaders
		}
	}
	return []string{defaultLoaderName}
}

func newReleaseListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list [<minecraftVersion>]",
		Short: "List releases",
		RunE: func(_ *cobra.Command, args []string) error {
			mcVersion := defaultMCVersion
			if spec, err := domain.ReadPackSpec("."); err == nil {
				if v := domain.DefaultMCVersion(*spec); v != "" {
					mcVersion = v
				}
			}
			if len(args) > 0 {
				mcVersion = args[0]
			}
			index, err := service.ReadReleaseIndex(mcVersion)
			if err != nil {
				return fmt.Errorf("%w%s", errReleaseListNoReleasesFor, mcVersion)
			}
			fmt.Printf("releases %s\n", mcVersion)
			for _, r := range index.Releases {
				tag := ""
				if r.GitHub.Tag != "" {
					tag = " tag=" + r.GitHub.Tag
				}
				fmt.Printf("  %s [%s]%s\n", r.Version, r.Type, tag)
			}
			return nil
		},
	}
}

func newReleaseShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <minecraftVersion> <packVersion>",
		Short: "Show release details",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) < 2 {
				return errReleaseShowNeedMinecraftVersionAndPackVersion
			}
			mcVersion, ver := args[0], args[1]
			index, err := service.ReadReleaseIndex(mcVersion)
			if err != nil {
				return fmt.Errorf("%w%s\nhint: run mcmod lock release set %s --version <packVersion> --type github-release --repo <owner/repo> --tag <tag>", errReleaseShowNoReleasesFor, mcVersion, mcVersion)
			}
			for _, r := range index.Releases {
				if r.Version == ver {
					data, err := json.MarshalIndent(r, "", "  ")
					if err != nil {
						return fmt.Errorf("marshal release: %w", err)
					}
					if _, err := fmt.Fprintln(cmd.OutOrStdout(), string(data)); err != nil {
						return fmt.Errorf("print release: %w", err)
					}
					return nil
				}
			}
			return fmt.Errorf("%w%q not found in %s", errReleaseShowVersion, ver, mcVersion)
		},
	}
}

func newReleaseDeleteCmd() *cobra.Command {
	var target string
	cmd := &cobra.Command{
		Use:   "delete <minecraftVersion> <packVersion> [<loader>] [--target client|server|both]",
		Short: "Delete a release record",
		RunE: func(_ *cobra.Command, args []string) error {
			return runReleaseDelete(args, target)
		},
	}
	cmd.Flags().StringVar(&target, "target", domain.TargetBoth, "Target: client, server, both")
	return cmd
}

func runReleaseDelete(args []string, target string) error {
	if len(args) < 2 {
		return errReleaseDeleteNeedMinecraftVersionAndPackVersion
	}
	if target != "" && target != domain.ScopeClient && target != domain.ScopeServer && target != domain.TargetBoth {
		return fmt.Errorf("%w%q (must be client, server, or both)\nhint: use --target client, server, or both", errReleaseDeleteInvalidTarget, target)
	}
	mcVersion, version := args[0], args[1]
	loader := ""
	if len(args) >= 3 {
		loader = args[2]
	}
	index, err := service.ReadReleaseIndex(mcVersion)
	if err != nil {
		if narrowReleaseDelete(loader, target) {
			fmt.Printf("deleted release %s %s target=%s loader=%s (no index yet)\n", mcVersion, version, target, loader)
			return nil
		}
		return fmt.Errorf("%w%s\nhint: run mcmod lock release set %s --version <packVersion> --type github-release --repo <owner/repo> --tag <tag> first", errReleaseDeleteNoReleasesFor, mcVersion, mcVersion)
	}
	record := index.FindRelease(version)
	if record == nil {
		if narrowReleaseDelete(loader, target) {
			fmt.Printf("deleted release %s %s target=%s loader=%s (no record)\n", mcVersion, version, target, loader)
			return nil
		}
		return fmt.Errorf("%w%q not found in %s", errReleaseDeleteVersion, version, mcVersion)
	}
	if loader != "" {
		return deleteReleaseArtifact(index, record, mcVersion, version, loader, target)
	}
	return deleteReleaseRecord(index, mcVersion, version)
}

func narrowReleaseDelete(loader, target string) bool {
	return loader != "" && target != "" && target != domain.TargetBoth
}

func deleteReleaseArtifact(index *domain.ReleaseIndex, record *domain.ReleaseRecord, mcVersion, version, loader, target string) error {
	switch target {
	case domain.ScopeClient:
		record.RemoveArtifact(loader, domain.TargetClient)
	case domain.ScopeServer:
		record.RemoveArtifact(loader, domain.TargetServer)
	default:
		record.RemoveArtifact(loader, domain.TargetClient)
		record.RemoveArtifact(loader, domain.TargetServer)
	}
	if err := service.WriteReleaseIndex(mcVersion, index); err != nil {
		return fmt.Errorf("release delete: %w", err)
	}
	fmt.Printf("deleted release %s %s target=%s loader=%s -> locks/releases/%s.json\n", mcVersion, version, target, loader, mcVersion)
	return nil
}

func deleteReleaseRecord(index *domain.ReleaseIndex, mcVersion, version string) error {
	if !index.DeleteRelease(version) {
		return fmt.Errorf("%w%q not found in %s", errReleaseDeleteVersion, version, mcVersion)
	}
	if len(index.Releases) == 0 {
		path := domain.ReleaseIndexPath(mcVersion)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("release delete: remove %s: %w", path, err)
		}
	} else if err := service.WriteReleaseIndex(mcVersion, index); err != nil {
		return fmt.Errorf("release delete: %w", err)
	}
	fmt.Printf("deleted release %s %s -> locks/releases/%s.json\n", mcVersion, version, mcVersion)
	return nil
}
