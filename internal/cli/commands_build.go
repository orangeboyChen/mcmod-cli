// File: internal/cli/commands_build.go
// Created: 2026-06-20
// Description: Implements `mcmod build` subcommand for zip artifact production.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/service"
)

func newBuildCmd() *cobra.Command {
	var minecraftVersion, loader, target, buildType string
	var force bool

	cmd := &cobra.Command{
		Use:   "build [<minecraftVersion>] [<loader>] [--target client|server|both] [--build-type cf|all] [--force]",
		Short: "Build modpack artifacts (client/server zips)",
		Long: `Build modpack zip artifacts from locked dependencies.

Examples:
  mcmod build              # Build latest for all loaders
  mcmod build 1.21.1 neoforge --target both`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// --build-type accepts "all" (default) and "cf".
			//   all → produce the default mcmod client/server zip(s).
			//   cf  → produce a single CurseForge-compatible modpack zip
			//         (manifest.json + modlist.html + overrides/). Only
			//         shared+client scope and curseforge-sourced mods go
			//         into the layout; non-cf mods and mods missing
			//         modId/fileId are reported on stderr and skipped.
			// A "github" (Modrinth .mrpack) value is reserved by the docs
			// but not yet accepted here.
			if err := validateBuildType(cmd, buildType); err != nil {
				return err
			}
			mcVersion := minecraftVersion
			l := loader
			if len(args) > 0 {
				mcVersion = args[0]
			}
			if len(args) > 1 {
				l = args[1]
			}
			spec, err := domain.ReadPackSpec(".")
			if err != nil {
				return errBuildReadPackspec
			}
			if mcVersion == "" {
				mcVersion = spec.MinecraftVersion
			}
			loaders := buildLoaderNames(spec, l)
			failed := false
			for _, ld := range loaders {
				if !buildForLoader(cmd, spec, mcVersion, ld, target, buildType, force) {
					failed = true
				}
			}
			if failed {
				return errBuildFailedForOneOrMore
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&minecraftVersion, "mc-version", "", "Minecraft version")
	cmd.Flags().StringVar(&loader, "loader", "", "Loader")
	cmd.Flags().StringVar(&target, "target", domain.TargetBoth, "Build target: client, server, both")
	cmd.Flags().StringVar(&buildType, "build-type", "", "Build type: cf, all (cf emits a CurseForge modpack layout with manifest.json, modlist.html, and overrides/)")
	cmd.Flags().BoolVar(&force, "force", false, "Force overwrite existing artifacts")

	return cmd
}

func validateBuildType(cmd *cobra.Command, buildType string) error {
	if buildType == "" || buildType == "all" || buildType == "cf" {
		return nil
	}
	if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "error: build: invalid --build-type %q (must be \"all\" or \"cf\")\n", buildType); err != nil {
		return fmt.Errorf("build: write type error: %w", err)
	}
	return fmt.Errorf("%w%q", errBuildInvalidBuildType, buildType)
}

func buildLoaderNames(spec *domain.PackSpec, loader string) []string {
	if loader != "" {
		return []string{loader}
	}
	loaders := make([]string, 0, len(spec.LoaderName))
	for _, loaderName := range spec.LoaderName {
		name, _ := domain.ParseLoaderName(loaderName)
		loaders = append(loaders, name)
	}
	return loaders
}

func buildForLoader(cmd *cobra.Command, spec *domain.PackSpec, mcVersion, loader, target, buildType string, force bool) bool {
	lock, err := service.LoadLock(mcVersion, loader)
	if err != nil {
		if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "error: build: dependency lock not found for %s: locks/dependencies/%s-%s.json\nhint: run mcmod lock %s %s\n", loader, mcVersion, loader, mcVersion, loader); err != nil {
			return false
		}
		return false
	}
	if target == "" {
		target = domain.TargetBoth
	}
	if target != domain.ScopeClient && target != domain.ScopeServer && target != domain.TargetBoth {
		if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "error: build: invalid target %q (must be client, server, or both)\n", target); err != nil {
			return false
		}
		return false
	}
	if buildType == "cf" {
		if !buildCurseForgeArtifact(cmd, spec, lock, mcVersion, loader, force) {
			return false
		}
	} else if !buildAllArtifacts(cmd, spec, lock, mcVersion, loader, target, force) {
		return false
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "built %s %s\n", mcVersion, loader)
	return err == nil
}

func buildCurseForgeArtifact(cmd *cobra.Command, spec *domain.PackSpec, lock *domain.PackLock, mcVersion, loader string, force bool) bool {
	out, err := service.BuildArtifactCF(spec, lock, mcVersion, force)
	if err != nil {
		if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "error: build %s %s cf: %v\n", mcVersion, loader, err); err != nil {
			return false
		}
		return false
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "artifact cf: %s\n", out)
	return err == nil
}

func buildAllArtifacts(cmd *cobra.Command, spec *domain.PackSpec, lock *domain.PackLock, mcVersion, loader, target string, force bool) bool {
	targets := []string{target}
	if target == domain.TargetBoth {
		if err := service.ValidateBothBuildTargets(spec, lock, mcVersion); err != nil {
			if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "error: build %s %s: %v\n", mcVersion, loader, err); err != nil {
				return false
			}
			return false
		}
		targets = []string{domain.ScopeClient, domain.ScopeServer}
	}
	for _, artifactTarget := range targets {
		out, err := service.BuildArtifactAndReturnPath(spec, lock, mcVersion, artifactTarget, force)
		if err != nil {
			if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "error: build %s %s %s: %v\n", mcVersion, loader, artifactTarget, err); err != nil {
				return false
			}
			return false
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "artifact %s: %s\n", artifactTarget, out); err != nil {
			return false
		}
	}
	return true
}
