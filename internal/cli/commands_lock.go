// File: internal/cli/commands_lock.go
// Created: 2026-06-20
// Description: Implements `mcmod lock` subcommand tree (lock/list/show/add/update/delete/tree/release).

package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/service"
)

var (
	errBuildFailedForOneOrMore                         = errors.New("build failed for one or more (minecraftVersion, loader) pairs")
	errBuildReadPackspec                               = errors.New("build: read packspec\nhint: run in a project with packspec.json")
	errListReadPackspec                                = errors.New("list: read packspec\nhint: create packspec.json or run in the project root")
	errLockAddNeedMinecraftVersionLoaderAnd            = errors.New("lock add: need minecraftVersion, loader, and key")
	errLockDeleteFailedForOneOr                        = errors.New("lock delete failed for one or more files")
	errLockFailedForOneOrMore                          = errors.New("lock failed for one or more (minecraftVersion, loader) pairs")
	errLockListFailedForOneOr                          = errors.New("lock list failed for one or more loaders")
	errLockShowFailedForOneOr                          = errors.New("lock show failed for one or more loaders")
	errLockUpdateFailedForOneOr                        = errors.New("lock update failed for one or more loaders")
	errLockUpdateReadPackspec                          = errors.New("lock update: read packspec\nhint: create packspec.json in the project root")
	errLockReadPackspec                                = errors.New("lock: read packspec\nhint: create packspec.json in the project root")
	errReleaseDeleteNeedMinecraftVersionAndPackVersion = errors.New("release delete: need minecraftVersion and packVersion")
	errReleaseSetRepoIsRequired                        = errors.New("release set: --repo is required\nhint: provide --repo <owner/repo>")
	errReleaseSetTagIsRequired                         = errors.New("release set: --tag is required\nhint: provide --tag <git-tag>")
	errReleaseSetVersionIsRequired                     = errors.New("release set: --version is required\nhint: provide --version <packVersion>")
	errReleaseShowNeedMinecraftVersionAndPackVersion   = errors.New("release show: need minecraftVersion and packVersion")
	errSourceCurseforgeRequiresModIDFile               = errors.New("source curseforge requires --mod-id, --file-id, and --file-name")
	errSourceGitRequiresRepoAndFile                    = errors.New("source git requires --repo and --file-name")
	errSourceGithubReleaseRequiresRepoTag              = errors.New("source github-release requires --repo, --tag, --asset-name, and --file-name")
	errSourceLocalRequiresPath                         = errors.New("source local requires --path")
	errTreeFailedForOneOrMore                          = errors.New("tree failed for one or more loaders")
	errUsageMcmodSetCfKeyKey                           = errors.New("usage: mcmod set cf-key <key>\nhint: provide the CurseForge API key")
	errValidateReadPackspec                            = errors.New("validate: read packspec\nhint: run in a project with packspec.json")
	errBuildInvalidBuildType                           = errors.New("build: invalid --build-type ")
	errInvalidFileID                                   = errors.New("invalid --file-id ")
	errInvalidModID                                    = errors.New("invalid --mod-id ")
	errLockAddKey                                      = errors.New("lock add: key ")
	errLockDeleteKey                                   = errors.New("lock delete: key ")
	errLockDeleteLockNotFoundFor                       = errors.New("lock delete: lock not found for ")
	errLockListLockNotFoundFor                         = errors.New("lock list: lock not found for ")
	errLockShowKey                                     = errors.New("lock show: key ")
	errLockShowLockNotFoundFor                         = errors.New("lock show: lock not found for ")
	errLockUpdateKey                                   = errors.New("lock update: key ")
	errLockUpdateLockNotFoundFor                       = errors.New("lock update: lock not found for ")
	errReleaseDeleteInvalidTarget                      = errors.New("release delete: invalid --target ")
	errReleaseDeleteNoReleasesFor                      = errors.New("release delete: no releases for ")
	errReleaseDeleteVersion                            = errors.New("release delete: version ")
	errReleaseListNoReleasesFor                        = errors.New("release list: no releases for ")
	errReleaseShowNoReleasesFor                        = errors.New("release show: no releases for ")
	errReleaseShowVersion                              = errors.New("release show: version ")
	errUnsupportedSource                               = errors.New("unsupported --source ")
	errValidateReadLockHintCheckFile                   = errors.New("validate: read lock\nhint: check file path: ")
	errValidateReadReleaseIndexHintCheck               = errors.New("validate: read release index\nhint: check file path: ")
	errValidateReadSpecHintCheckFile                   = errors.New("validate: read spec\nhint: check file path: ")
)

func newLockCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lock [<minecraftVersion>] [<loader>]",
		Short: "Resolve and lock mod dependencies",
		Long: `Generate or update dependency lock files.

Subcommands:
  lock list                      List lock entries
  lock show [<mc>] [<loader>]    Show lock details
  lock show <mc> <loader> <key>  Show single lock entry
  lock add <mc> <loader> <key>   Add lock-only entry
  lock update [<mc>] [<loader>]  Refresh locks
  lock update <mc> <loader> <key> Update single entry
  lock delete [<mc>] [<loader>]  Delete locks
  lock delete <mc> <loader> <key> Delete single entry
  lock release set ...           Set release index
  lock release list [<mc>]      List releases
  lock release show <mc> <ver>  Show release
  lock release delete <mc> <ver> Delete release`,
		RunE: func(_ *cobra.Command, args []string) error {
			return runLockCmd(args)
		},
	}
	cmd.AddCommand(newLockListCmd())
	cmd.AddCommand(newLockShowCmd())
	cmd.AddCommand(newLockAddCmd())
	cmd.AddCommand(newLockUpdateCmd())
	cmd.AddCommand(newLockDeleteCmd())
	cmd.AddCommand(newLockTreeCmd())
	cmd.AddCommand(newLockReleaseCmd())

	return cmd
}

func runLockCmd(args []string) error {
	mcVersion := ""
	loader := ""
	if len(args) > 0 {
		mcVersion = args[0]
	}
	if len(args) > 1 {
		loader = args[1]
	}
	spec, err := domain.ReadPackSpec(".")
	if err != nil {
		return errLockReadPackspec
	}
	versions := []string{mcVersion}
	if mcVersion == "" {
		versions = []string{spec.MinecraftVersion}
	}
	loaders := []string{loader}
	if loader == "" {
		for _, ln := range spec.LoaderName {
			name, _ := domain.ParseLoaderName(ln)
			loaders = append(loaders, name)
		}
		loaders = loaders[1:]
	}
	failed := false
	for _, v := range versions {
		for _, l := range loaders {
			if !lockOneVersion(spec, v, l) {
				failed = true
			}
		}
	}
	if failed {
		return errLockFailedForOneOrMore
	}
	return nil
}

func lockOneVersion(spec *domain.PackSpec, mcVersion, loader string) bool {
	if !domain.LoaderMatches(*spec, loader) {
		fmt.Fprintf(os.Stderr, "error: lock: unsupported loader %q\nhint: use neoforge or fabric\n", loader)
		return false
	}
	// Keep resolved entries from the previous lock when their source is unchanged.
	existing, readErr := service.ReadLockFile(service.LockFilePath(mcVersion, loader))
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "error: read lock %s %s: %v\n", mcVersion, loader, readErr)
		return false
	}
	lock, resolveFailures, err := service.BuildLockWithExisting(spec, mcVersion, loader, existing)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: lock %s %s: %v\n", mcVersion, loader, err)
		return false
	}
	if err := service.WriteLockFile(lock); err != nil {
		fmt.Fprintf(os.Stderr, "error: write lock %s %s: %v\n", mcVersion, loader, err)
		return false
	}
	fmt.Printf("locked %s %s -> locks/dependencies/%s-%s.json\n", mcVersion, loader, mcVersion, loader)
	if resolveFailures > 0 {
		fmt.Fprintf(os.Stderr, "error: lock %s %s: %d mod(s) failed to resolve; lock file is partial\nhint: see the per-mod failure list above and re-run `mcmod lock %s %s` once they are fixed\n", mcVersion, loader, resolveFailures, mcVersion, loader)
		return false
	}
	return true
}

func newLockListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list [<minecraftVersion>] [<loader>]",
		Short: "List lock entries",
		RunE: func(_ *cobra.Command, args []string) error {
			mcVersion, _, _, loaders := lockReadSelection(args)
			failed := false
			for _, l := range loaders {
				if err := printLockList(mcVersion, l); err != nil {
					fmt.Fprintf(os.Stderr, "error: %v\n", err)
					failed = true
				}
			}
			if failed {
				return errLockListFailedForOneOr
			}
			return nil
		},
	}
}

// printLockList prints the lock entry list for a single (mcVersion, loader)
// pair. It is shared by `lock list` and any future alias so the format
// stays consistent across multi-loader invocations.
func printLockList(mcVersion, loader string) error {
	lock, err := service.LoadLock(mcVersion, loader)
	if err != nil {
		return fmt.Errorf("%w%s/%s\nhint: run mcmod lock %s %s first", errLockListLockNotFoundFor, mcVersion, loader, mcVersion, loader)
	}
	scopes := []string{domain.ScopeServer, domain.ScopeClient, domain.ScopeShared}
	fmt.Printf("lock %s %s\n", mcVersion, loader)
	for _, scope := range scopes {
		fmt.Printf("[%s]\n", strings.ToUpper(scope[:1])+scope[1:])
		var lines []string
		for key, m := range lock.Mods {
			if m.Scope == scope || (scope == domain.ScopeShared && m.Scope == "") {
				lines = append(lines, fmt.Sprintf("  %s | %s | %s | %s | %s", key, m.Name, m.Version, m.Source.Type, m.Source.FileName))
			}
		}
		sort.Strings(lines)
		if len(lines) == 0 {
			fmt.Println("  (empty)")
		} else {
			for _, l := range lines {
				fmt.Println(l)
			}
		}
	}
	return nil
}

func newLockShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show [<minecraftVersion>] [<loader>] [<key>]",
		Short: "Show lock details",
		RunE: func(cmd *cobra.Command, args []string) error {
			mcVersion, loader, spec, loaders := lockReadSelection(args)
			if len(args) >= 3 {
				// key given: require a single loader; default if missing
				targetLoader := loader
				if targetLoader == "" {
					targetLoader = domain.DefaultLoader(*spec)
					if targetLoader == "" && len(loaders) > 0 {
						targetLoader = loaders[0]
					}
				}
				return printLockEntry(mcVersion, targetLoader, args[2])
			}
			// no key: show each lock file
			failed := false
			for _, l := range loaders {
				if err := printLockFile(cmd, mcVersion, l); err != nil {
					fmt.Fprintf(os.Stderr, "error: %v\n", err)
					failed = true
				}
			}
			if failed {
				return errLockShowFailedForOneOr
			}
			return nil
		},
	}
}

func lockReadSelection(args []string) (mcVersion, loader string, spec *domain.PackSpec, loaders []string) {
	mcVersion, loader = defaultMCVersion, defaultLoaderName
	if loaded, err := domain.ReadPackSpec("."); err == nil {
		spec = loaded
		if version := domain.DefaultMCVersion(*loaded); version != "" {
			mcVersion = version
		}
		if defaultLoader := domain.DefaultLoader(*loaded); defaultLoader != "" {
			loader = defaultLoader
		}
	}
	if len(args) > 0 {
		mcVersion = args[0]
	}
	if len(args) > 1 {
		loader = args[1]
	}
	loaders = []string{loader}
	if loader == "" && spec != nil && len(spec.LoaderName) > 0 {
		loaders = domain.DefaultLoaders(*spec)
	}
	if len(loaders) == 0 {
		loaders = []string{defaultLoaderName}
	}
	return mcVersion, loader, spec, loaders
}

// printLockFile prints the full JSON contents of a single lock file.
func printLockFile(cmd *cobra.Command, mcVersion, loader string) error {
	lock, err := service.LoadLock(mcVersion, loader)
	if err != nil {
		return fmt.Errorf("%w%s/%s\nhint: run mcmod lock %s %s first", errLockShowLockNotFoundFor, mcVersion, loader, mcVersion, loader)
	}
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal lock: %w", err)
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), string(data)); err != nil {
		return fmt.Errorf("print lock: %w", err)
	}
	return nil
}

// buildLockedSource constructs a domain.LockedSource from flag values and
// validates required fields per source type (spec 7.3.7). It also clears
// fields that do not belong to the requested source type so a switch from
// curseforge to github-release does not leave behind stale modId / fileId.
func buildLockedSource(sourceType, modID, fileID, fileName, repo, tag, assetName, sourcePath string) (domain.LockedSource, error) {
	ls := domain.LockedSource{Type: sourceType}
	switch sourceType {
	case domain.SourceCurseForge:
		return buildCurseForgeLockedSource(modID, fileID, fileName)
	case domain.SourceGitHubRelease:
		if repo == "" || tag == "" || assetName == "" || fileName == "" {
			return ls, errSourceGithubReleaseRequiresRepoTag
		}
		ls.Repo = repo
		ls.Tag = tag
		ls.AssetName = assetName
		ls.FileName = fileName
	case domain.SourceGit:
		if repo == "" || fileName == "" {
			return ls, errSourceGitRequiresRepoAndFile
		}
		ls.Repo = repo
		ls.FileName = fileName
	case domain.SourceLocal:
		if sourcePath == "" {
			return ls, errSourceLocalRequiresPath
		}
		ls.Path = sourcePath
		ls.FileName = fileName
	default:
		return ls, fmt.Errorf("%w%q (must be curseforge, github-release, git, or local)", errUnsupportedSource, sourceType)
	}
	return ls, nil
}

func buildCurseForgeLockedSource(modID, fileID, fileName string) (domain.LockedSource, error) {
	ls := domain.LockedSource{Type: domain.SourceCurseForge}
	if modID == "" || fileID == "" || fileName == "" {
		return ls, errSourceCurseforgeRequiresModIDFile
	}
	if _, err := fmt.Sscanf(modID, "%d", &ls.ModID); err != nil {
		return ls, fmt.Errorf("%w%q", errInvalidModID, modID)
	}
	if _, err := fmt.Sscanf(fileID, "%d", &ls.FileID); err != nil {
		return ls, fmt.Errorf("%w%q", errInvalidFileID, fileID)
	}
	ls.FileName = fileName
	return ls, nil
}

// printLockEntry prints a single key's lock entry.
func printLockEntry(mcVersion, loader, key string) error {
	lock, err := service.LoadLock(mcVersion, loader)
	if err != nil {
		return fmt.Errorf("%w%s/%s\nhint: run mcmod lock %s %s first", errLockShowLockNotFoundFor, mcVersion, loader, mcVersion, loader)
	}
	m, ok := lock.Mods[key]
	if !ok {
		return fmt.Errorf("%w%q not found in lock for %s/%s", errLockShowKey, key, mcVersion, loader)
	}
	fmt.Printf("key: %s\nname: %s\nversion: %s\nscope: %s\nsource:\n  type: %s\n", key, m.Name, m.Version, m.Scope, m.Source.Type)
	if m.Source.ModID != 0 {
		fmt.Printf("  modId: %d\n", m.Source.ModID)
	}
	if m.Source.FileID != 0 {
		fmt.Printf("  fileId: %d\n", m.Source.FileID)
	}
	if m.Source.FileName != "" {
		fmt.Printf("  fileName: %s\n", m.Source.FileName)
	}
	if m.Source.Repo != "" {
		fmt.Printf("  repo: %s\n", m.Source.Repo)
	}
	if m.Source.Tag != "" {
		fmt.Printf("  tag: %s\n", m.Source.Tag)
	}
	return nil
}

func newLockAddCmd() *cobra.Command {
	var name, version, scope, sourceType, modID, fileID, fileName, repo, tag, assetName, sourcePath string
	cmd := &cobra.Command{
		Use:   "add <minecraftVersion> <loader> <key> [options]",
		Short: "Add lock-only entry",
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) < 3 {
				return errLockAddNeedMinecraftVersionLoaderAnd
			}
			mcVersion, loader, key := args[0], args[1], args[2]
			s := domain.ScopeShared
			if scope != "" {
				s = scope
			}
			ls, err := buildLockedSource(sourceType, modID, fileID, fileName, repo, tag, assetName, sourcePath)
			if err != nil {
				return fmt.Errorf("lock add: %w\nhint: provide the required flags for --source %s", err, sourceType)
			}
			lock, err := service.LoadLock(mcVersion, loader)
			if err != nil {
				lock = &domain.PackLock{Loader: loader, MinecraftVersion: mcVersion, Mods: make(map[string]domain.LockedMod)}
			}
			if _, exists := lock.Mods[key]; exists {
				return fmt.Errorf("%w%q already exists in lock for %s/%s", errLockAddKey, key, mcVersion, loader)
			}
			lock.Mods[key] = domain.LockedMod{Name: name, Version: version, Scope: s, Source: ls}
			if err := service.SaveLock(mcVersion, loader, lock); err != nil {
				return fmt.Errorf("lock add: %w", err)
			}
			fmt.Printf("added lock mod %s -> locks/dependencies/%s-%s.json\n", key, mcVersion, loader)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Display name")
	cmd.Flags().StringVar(&version, versionCommandName, "", "Mod version")
	cmd.Flags().StringVar(&scope, "scope", domain.ScopeShared, "Scope: shared, client, server")
	cmd.Flags().StringVar(&sourceType, "source", domain.SourceCurseForge, "Source type")
	cmd.Flags().StringVar(&modID, "mod-id", "", "CurseForge mod ID")
	cmd.Flags().StringVar(&fileID, "file-id", "", "CurseForge file ID")
	cmd.Flags().StringVar(&fileName, "file-name", "", "Download file name")
	cmd.Flags().StringVar(&repo, "repo", "", "Repository")
	cmd.Flags().StringVar(&tag, "tag", "", "Git tag")
	cmd.Flags().StringVar(&assetName, "asset-name", "", "Release asset name")
	cmd.Flags().StringVar(&sourcePath, "path", "", "Local file path")

	return cmd
}

type lockUpdateOptions struct {
	name, version, scope, sourceType string
	modID, fileID, fileName          string
	repo, tag, assetName, path       string
}

func newLockUpdateCmd() *cobra.Command {
	var opts lockUpdateOptions
	cmd := &cobra.Command{
		Use:   "update [<minecraftVersion>] [<loader>] [<key>]",
		Short: "Refresh or update lock entries",
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) < 3 {
				return runLockUpdateBulk(args)
			}
			return runLockUpdateEntry(args[0], args[1], args[2], opts)
		},
	}
	cmd.Flags().StringVar(&opts.name, "name", "", "Display name")
	cmd.Flags().StringVar(&opts.version, versionCommandName, "", "Mod version")
	cmd.Flags().StringVar(&opts.scope, "scope", "", "Scope: shared, client, server")
	cmd.Flags().StringVar(&opts.sourceType, "source", "", "Source type (curseforge, github-release, git, local)")
	cmd.Flags().StringVar(&opts.modID, "mod-id", "", "CurseForge mod ID")
	cmd.Flags().StringVar(&opts.fileID, "file-id", "", "CurseForge file ID")
	cmd.Flags().StringVar(&opts.fileName, "file-name", "", "Download file name")
	cmd.Flags().StringVar(&opts.repo, "repo", "", "Repository")
	cmd.Flags().StringVar(&opts.tag, "tag", "", "Git tag")
	cmd.Flags().StringVar(&opts.assetName, "asset-name", "", "Release asset name")
	cmd.Flags().StringVar(&opts.path, "path", "", "Local file path")
	return cmd
}

func runLockUpdateEntry(mcVersion, loader, key string, opts lockUpdateOptions) error {
	lock, err := service.LoadLock(mcVersion, loader)
	if err != nil {
		return fmt.Errorf("%w%s/%s\nhint: run mcmod lock %s %s first", errLockUpdateLockNotFoundFor, mcVersion, loader, mcVersion, loader)
	}
	mod, ok := lock.Mods[key]
	if !ok {
		return fmt.Errorf("%w%q not found in %s/%s", errLockUpdateKey, key, mcVersion, loader)
	}
	mod, err = applyLockUpdate(mod, opts)
	if err != nil {
		return err
	}
	lock.Mods[key] = mod
	if err := service.SaveLock(mcVersion, loader, lock); err != nil {
		return err
	}
	fmt.Printf("updated lock mod %s -> locks/dependencies/%s-%s.json\n", key, mcVersion, loader)
	return nil
}

func applyLockUpdate(mod domain.LockedMod, opts lockUpdateOptions) (domain.LockedMod, error) {
	if opts.name != "" {
		mod.Name = opts.name
	}
	if opts.version != "" {
		mod.Version = opts.version
	}
	if opts.scope != "" {
		mod.Scope = opts.scope
	}
	if opts.sourceType != "" {
		source, err := buildLockedSource(opts.sourceType, opts.modID, opts.fileID, opts.fileName, opts.repo, opts.tag, opts.assetName, opts.path)
		if err != nil {
			return mod, fmt.Errorf("lock update: %w", err)
		}
		mod.Source = source
		return mod, nil
	}
	mod.Source = updateLockedSource(mod.Source, opts)
	return mod, nil
}

func updateLockedSource(source domain.LockedSource, opts lockUpdateOptions) domain.LockedSource {
	if opts.modID != "" {
		var parsed int
		if _, err := fmt.Sscanf(opts.modID, "%d", &parsed); err == nil {
			source.ModID = parsed
		}
	}
	if opts.fileID != "" {
		var parsed int
		if _, err := fmt.Sscanf(opts.fileID, "%d", &parsed); err == nil {
			source.FileID = parsed
		}
	}
	if opts.fileName != "" {
		source.FileName = opts.fileName
	}
	if opts.repo != "" {
		source.Repo = opts.repo
	}
	if opts.tag != "" {
		source.Tag = opts.tag
	}
	if opts.assetName != "" {
		source.AssetName = opts.assetName
	}
	if opts.path != "" {
		source.Path = opts.path
	}
	return source
}

// runLockUpdateBulk re-resolves the full lock for the requested
// (mcVersion, loader) range. It is used when `mcmod lock update` is
// called without a key positional, mirroring spec 7.3.2.
func runLockUpdateBulk(args []string) error {
	spec, err := domain.ReadPackSpec(".")
	if err != nil {
		return errLockUpdateReadPackspec
	}
	mcVersion := ""
	loader := ""
	if len(args) > 0 {
		mcVersion = args[0]
	}
	if len(args) > 1 {
		loader = args[1]
	}
	if mcVersion == "" {
		mcVersion = spec.MinecraftVersion
	}
	loaders := []string{loader}
	if loader == "" {
		for _, ln := range spec.LoaderName {
			name, _ := domain.ParseLoaderName(ln)
			loaders = append(loaders, name)
		}
		if len(loaders) > 0 {
			loaders = loaders[1:]
		}
	}
	if len(loaders) == 0 {
		loaders = []string{defaultLoaderName}
	}
	failed := false
	for _, l := range loaders {
		if !domain.LoaderMatches(*spec, l) {
			fmt.Fprintf(os.Stderr, "error: lock update: unsupported loader %q\nhint: use neoforge or fabric\n", l)
			failed = true
			continue
		}
		lock, resolveFailures, err := service.BuildLockWithExisting(spec, mcVersion, l, nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: lock update %s %s: %v\n", mcVersion, l, err)
			failed = true
			continue
		}
		if err := service.WriteLockFile(lock); err != nil {
			fmt.Fprintf(os.Stderr, "error: write lock %s %s: %v\n", mcVersion, l, err)
			failed = true
			continue
		}
		fmt.Printf("updated lock %s/%s (%d mods)\n", mcVersion, l, len(lock.Mods))
		if resolveFailures > 0 {
			// Partial lock: see docs/003-lock-files.md and the matching
			// block in `lock` (no subcommand). Surface the count and
			// fail so a downstream `mcmod build` does not silently
			// drop the missing mod.
			fmt.Fprintf(os.Stderr, "error: lock update %s %s: %d mod(s) failed to resolve; lock file is partial\nhint: see the per-mod failure list above and re-run `mcmod lock update %s %s` once they are fixed\n", mcVersion, l, resolveFailures, mcVersion, l)
			failed = true
		}
	}
	if failed {
		return errLockUpdateFailedForOneOr
	}
	return nil
}

func newLockDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete [<minecraftVersion>] [<loader>] [<key>]",
		Short: "Delete lock entries or files",
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) >= 3 {
				return deleteLockEntry(args[0], args[1], args[2])
			}
			return deleteLockFiles(args)
		},
	}
}

func deleteLockEntry(mcVersion, loader, key string) error {
	lock, err := service.LoadLock(mcVersion, loader)
	if err != nil {
		return fmt.Errorf("%w%s %s", errLockDeleteLockNotFoundFor, mcVersion, loader)
	}
	if _, ok := lock.Mods[key]; !ok {
		return fmt.Errorf("%w%q not found in %s %s", errLockDeleteKey, key, mcVersion, loader)
	}
	delete(lock.Mods, key)
	if err := service.SaveLock(mcVersion, loader, lock); err != nil {
		return err
	}
	fmt.Printf("deleted lock mod %s -> locks/dependencies/%s-%s.json\n", key, mcVersion, loader)
	return nil
}

func deleteLockFiles(args []string) error {
	mcVersion, loaders := lockDeleteSelection(args)
	failed := false
	for _, loader := range loaders {
		if !removeLockFile(mcVersion, loader) {
			failed = true
		}
	}
	if failed {
		return errLockDeleteFailedForOneOr
	}
	return nil
}

func lockDeleteSelection(args []string) (mcVersion string, loaders []string) {
	mcVersion = defaultMCVersion
	spec, specErr := domain.ReadPackSpec(".")
	if specErr == nil && spec.MinecraftVersion != "" {
		mcVersion = spec.MinecraftVersion
	}
	loader := ""
	if len(args) >= 1 {
		mcVersion = args[0]
	}
	if len(args) >= 2 {
		loader = args[1]
	}
	if loader != "" {
		return mcVersion, []string{loader}
	}
	if specErr != nil {
		return mcVersion, []string{defaultLoaderName}
	}
	loaders = make([]string, 0, len(spec.LoaderName))
	for _, name := range spec.LoaderName {
		loaderName, _ := domain.ParseLoaderName(name)
		loaders = append(loaders, loaderName)
	}
	return mcVersion, loaders
}

func removeLockFile(mcVersion, loader string) bool {
	path := domain.LockFilePath(mcVersion, loader)
	if _, err := os.Stat(path); err != nil {
		fmt.Fprintf(os.Stderr, "error: lock delete: lock file %s not found\n", path)
		return false
	}
	if err := os.Remove(path); err != nil {
		fmt.Fprintf(os.Stderr, "error: lock delete: %v\n", err)
		return false
	}
	fmt.Printf("deleted lock file %s\n", path)
	return true
}

func newLockReleaseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "release set|list|show|delete",
		Short: "Manage build release index",
	}
	cmd.AddCommand(newReleaseSetCmd())
	cmd.AddCommand(newReleaseListCmd())
	cmd.AddCommand(newReleaseShowCmd())
	cmd.AddCommand(newReleaseDeleteCmd())

	return cmd
}
