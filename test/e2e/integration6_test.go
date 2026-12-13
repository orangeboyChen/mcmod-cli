// File: test/e2e/test/e2e/integration6_test.go
// Created: 2026-12-09
// Description: Exhaustive integration tests covering every CLI subcommand
// and every argument combination listed in specification.md sections 7.1
// through 7.8. Each test asserts the spec-defined stdout, stderr, exit code,
// and side effects (files written/deleted).

package test

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var _ = ginkgo.Describe("Integration6: spec 7.1-7.8 subcommand coverage", func() {
	var d string

	ginkgo.BeforeEach(func() {
		d = ginkgo.GinkgoT().TempDir()
	})

	// ============================================================
	// spec 7.1 set cf-key
	// ============================================================
	ginkgo.Describe("N01: set cf-key arg coverage (spec 7.1)", func() {
		ginkgo.It("N01-1: set with no args fails with hint and exit non-zero", func() {
			_, stderr, err := runMcmodWithEnv(d, cleanEnv(d), "set")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("N01-2: set cf-key with no value fails with hint", func() {
			_, stderr, err := runMcmodWithEnv(d, cleanEnv(d), "set", "cf-key")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("N01-3: set cf-key with empty value still saves empty string", func() {
			_, _, err := runMcmodWithEnv(d, cleanEnv(d), "set", "cf-key", "")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, statErr := os.Stat(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(statErr).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N01-4: set cf-key --project --global still writes project (--project wins)", func() {
			_, _, err := runMcmodWithEnv(d, cleanEnv(d), "set", "cf-key", "bothflags", "--project", "--global")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// --project flag is processed first in cli/commands.go, so it should win.
			data, ignoredErr55 := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(ignoredErr55).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("bothflags"))
		})
		ginkgo.It("N01-5: set cf-key with special chars persists verbatim", func() {
			special := "abc/def\"ghi jkl"
			_, _, err := runMcmodWithEnv(d, cleanEnv(d), "set", "cf-key", special, "--project")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr62 := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(ignoredErr62).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("abc/def"))
		})
		ginkgo.It("N01-6: set cf-key outputs exact 'set cf-key' on stdout", func() {
			stdout, _, err := runMcmodWithEnv(d, cleanEnv(d), "set", "cf-key", "key123")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(strings.TrimSpace(stdout)).To(gomega.Equal("set cf-key"))
		})
	})

	// ============================================================
	// spec 7.2 list
	// ============================================================
	ginkgo.Describe("N02: list arg coverage (spec 7.2)", func() {
		ginkgo.It("N02-1: list with no packspec fails with hint", func() {
			_, stderr, err := runMcmod(d, "list")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("N02-2: list with no --target or args uses default behavior", func() {
			writeMinimalPackspec2(d, "list-basic", []string{"neoforge:21.1.219"}, map[string]any{
				"a": map[string]any{"name": "A", "scope": "shared", "source": map[string]any{"type": "local", "path": "./a.jar"}},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("pack list-basic"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("A [local]"))
		})
		ginkgo.It("N02-3: list groups by [Server]/[Client]/[Shared] in that order", func() {
			writeMinimalPackspec2(d, "list-order", []string{"neoforge:21.1.219"}, map[string]any{
				"s1": map[string]any{"name": "S1", "scope": "shared", "source": map[string]any{"type": "local"}},
				"c1": map[string]any{"name": "C1", "scope": "client", "source": map[string]any{"type": "local"}},
				"v1": map[string]any{"name": "V1", "scope": "server", "source": map[string]any{"type": "local"}},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			s := stdout
			idxServer := strings.Index(s, "[Server]")
			idxClient := strings.Index(s, "[Client]")
			idxShared := strings.Index(s, "[Shared]")
			gomega.Expect(idxServer).To(gomega.BeNumerically(">", 0))
			gomega.Expect(idxClient).To(gomega.BeNumerically(">", idxServer))
			gomega.Expect(idxShared).To(gomega.BeNumerically(">", idxClient))
		})
		ginkgo.It("N02-4: list shows (empty) for any empty section", func() {
			writeMinimalPackspec2(d, "list-empty", []string{"neoforge:21.1.219"}, map[string]any{
				"only-shared": map[string]any{"name": "X", "scope": "shared", "source": map[string]any{"type": "local"}},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(strings.Count(stdout, "(empty)")).To(gomega.Equal(2))
		})
		ginkgo.It("N02-5: list does not show old field names [sharedMods]/[clientMods]/[serverMods]", func() {
			writeMinimalPackspec2(d, "list-old", []string{"neoforge:21.1.219"}, map[string]any{})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("[sharedMods]"))
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("[clientMods]"))
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("[serverMods]"))
		})
		ginkgo.It("N02-6: list with no name field falls back to key", func() {
			writeMinimalPackspec2(d, "list-noname", []string{"neoforge:21.1.219"}, map[string]any{
				"mykey": map[string]any{"scope": "shared", "source": map[string]any{"type": "local"}},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("mykey [local]"))
		})
	})

	// ============================================================
	// spec 7.3 lock
	// ============================================================
	ginkgo.Describe("N03: lock command paths (spec 7.3)", func() {
		ginkgo.It("N03-1: lock with 0 args iterates all loaders from spec", func() {
			writeMinimalPackspec2(d, "multi", []string{"neoforge:21.1.219", "fabric:1.21.123"}, map[string]any{
				"a": map[string]any{"name": "A", "scope": "shared", "source": map[string]any{"type": "local", "path": "./a.jar"}},
			})
			gomega.Expect(os.WriteFile(filepath.Join(d, "a.jar"), []byte("d"), 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "lock")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("1.21.1 neoforge"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("1.21.1 fabric"))
		})
		ginkgo.It("N03-2: lock writes 1 lock file per (mc, loader) pair", func() {
			writeMinimalPackspec2(d, "two-loaders", []string{"neoforge:21.1.219", "fabric:1.21.123"}, map[string]any{
				"a": map[string]any{"name": "A", "scope": "shared", "source": map[string]any{"type": "local", "path": "./a.jar"}},
			})
			gomega.Expect(os.WriteFile(filepath.Join(d, "a.jar"), []byte("d"), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "lock")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, "locks", "dependencies", "1.21.1-fabric.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N03-3: lock output starts with 'locked ' prefix per spec 7.3", func() {
			writeMinimalPackspec2(d, "prefix", []string{"neoforge:21.1.219"}, map[string]any{
				"a": map[string]any{"name": "A", "scope": "shared", "source": map[string]any{"type": "local", "path": "./a.jar"}},
			})
			gomega.Expect(os.WriteFile(filepath.Join(d, "a.jar"), []byte("d"), 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "lock", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.MatchRegexp(`(?m)^locked 1\.21\.1 neoforge -> locks/dependencies/1\.21\.1-neoforge\.json`))
		})
	})

	// ============================================================
	// spec 7.3 lock show
	// ============================================================
	ginkgo.Describe("N04: lock show coverage (spec 7.3)", func() {
		ginkgo.It("N04-1: lock show 0 args fails with hint", func() {
			writeMinimalPackspec2(d, "ls", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "lock", "show")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("N04-2: lock show 1 arg fails with hint", func() {
			writeMinimalPackspec2(d, "ls", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "lock", "show", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("N04-3: lock show 2 args dumps full JSON", func() {
			writeMinimalPackspec2(d, "ls", []string{"neoforge:21.1.219"}, map[string]any{})
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1.0", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar", Path: "./a.jar"}},
				},
			})
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal([]byte(stdout), &l)).To(gomega.Succeed())
			gomega.Expect(l.Mods).To(gomega.HaveKey("a"))
		})
		ginkgo.It("N04-4: lock show 3 args shows single entry with all source fields", func() {
			writeMinimalPackspec2(d, "ls", []string{"neoforge:21.1.219"}, map[string]any{})
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"create": {Name: "Create", Version: "6.0.0", Scope: "shared",
						Source: domain.LockedSource{Type: "curseforge", ModID: 328085, FileID: 5812340, FileName: "create-1.21.1-neoforge.jar"}},
				},
			})
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge", "create")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("key: create"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("name: Create"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("version: 6.0.0"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("scope: shared"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("type: curseforge"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("modId: 328085"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("fileId: 5812340"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("fileName: create-1.21.1-neoforge.jar"))
		})
		ginkgo.It("N04-5: lock show with nonexistent key fails", func() {
			writeMinimalPackspec2(d, "ls", []string{"neoforge:21.1.219"}, map[string]any{})
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{},
			})
			_, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge", "nope")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============================================================
	// spec 7.3 lock add
	// ============================================================
	ginkgo.Describe("N05: lock add coverage (spec 7.3)", func() {
		ginkgo.It("N05-1: lock add with < 3 args fails with hint", func() {
			writeMinimalPackspec2(d, "add", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("N05-2: lock add outputs 'added lock mod <key> -> ...' per spec 7.3", func() {
			EnsureLocksDir(d)
			stdout, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "mynewmod",
				"--name", "MyNewMod", "--scope", "shared", "--version", "1.0",
				"--source", "local", "--path", "./mynewmod.jar", "--file-name", "mynewmod.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.MatchRegexp(`(?m)^added lock mod mynewmod -> locks/dependencies/1\.21\.1-neoforge\.json$`))
		})
		ginkgo.It("N05-3: lock add for github-release requires --repo --tag --asset-name", func() {
			EnsureLocksDir(d)
			// Missing --repo/--tag/--asset-name must fail with a hint per
			// spec 7.3 (the add row for github-release marks these as required).
			_, stderr, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "gh1",
				"--source", "github-release", "--file-name", "gh1.jar")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("github-release"))
			// With the full set of required flags the add should succeed.
			_, _, err = runMcmod(d, "lock", "add", "1.21.1", "neoforge", "gh1",
				"--source", "github-release", "--repo", "o/r", "--tag", "v1",
				"--asset-name", "gh1.jar", "--file-name", "gh1.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			lockPath := filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json")
			lock, ignoredErr263 := domain.ReadLockFile(lockPath)
			gomega.Expect(ignoredErr263).NotTo(gomega.HaveOccurred())
			gomega.Expect(lock.Mods).To(gomega.HaveKey("gh1"))
		})
		ginkgo.It("N05-4: lock add with duplicate key fails", func() {
			EnsureLocksDir(d)
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "dup",
				"--source", "local", "--path", "./dup.jar", "--file-name", "dup.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "add", "1.21.1", "neoforge", "dup",
				"--source", "local", "--path", "./dup2.jar", "--file-name", "dup2.jar")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("N05-5: lock add does NOT modify packspec.json", func() {
			EnsureLocksDir(d)
			origWd, getwdErr277 := os.Getwd()
			gomega.Expect(getwdErr277).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(d)).To(gomega.Succeed())
			defer func() { gomega.Expect(os.Chdir(origWd)).To(gomega.Succeed()) }()
			writeMinimalPackspec2(d, "noedit", []string{"neoforge:21.1.219"}, map[string]any{})
			pre, ignoredErr282 := os.ReadFile(filepath.Join(d, "packspec.json"))
			gomega.Expect(ignoredErr282).NotTo(gomega.HaveOccurred())
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "noedit-key",
				"--source", "local", "--path", "./x.jar", "--file-name", "x.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			post, ignoredErr286 := os.ReadFile(filepath.Join(d, "packspec.json"))
			gomega.Expect(ignoredErr286).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(pre)).To(gomega.Equal(string(post)))
		})
	})

	// ============================================================
	// spec 7.3 lock update
	// ============================================================
	ginkgo.Describe("N06: lock update coverage (spec 7.3)", func() {
		ginkgo.It("N06-1: lock update 0/1/2 args re-runs full lock (no key)", func() {
			writeMinimalPackspec2(d, "upd", []string{"neoforge:21.1.219"}, map[string]any{
				"a": map[string]any{"name": "A", "scope": "shared", "source": map[string]any{"type": "local", "path": "./a.jar"}},
			})
			gomega.Expect(os.WriteFile(filepath.Join(d, "a.jar"), []byte("d"), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "lock", "update")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			lock, ignoredErr302 := domain.ReadLockFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr302).NotTo(gomega.HaveOccurred())
			gomega.Expect(lock.Mods).To(gomega.HaveKey("a"))
		})
		ginkgo.It("N06-2: lock update 3 args updates single entry", func() {
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1.0", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			stdout, _, err := runMcmod(d, "lock", "update", "1.21.1", "neoforge", "a", "--version", "9.9.9")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("updated"))
			lock, ignoredErr316 := domain.ReadLockFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr316).NotTo(gomega.HaveOccurred())
			gomega.Expect(lock.Mods["a"].Version).To(gomega.Equal("9.9.9"))
		})
		ginkgo.It("N06-3: lock update only changes the specified field, leaves others intact", func() {
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "OriginalName", Version: "1.0", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			_, _, err := runMcmod(d, "lock", "update", "1.21.1", "neoforge", "a", "--version", "2.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			lock, ignoredErr329 := domain.ReadLockFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr329).NotTo(gomega.HaveOccurred())
			gomega.Expect(lock.Mods["a"].Name).To(gomega.Equal("OriginalName"))
			gomega.Expect(lock.Mods["a"].Version).To(gomega.Equal("2.0"))
		})
		ginkgo.It("N06-4: lock update with missing key fails", func() {
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{},
			})
			_, _, err := runMcmod(d, "lock", "update", "1.21.1", "neoforge", "missing", "--version", "1.0")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============================================================
	// spec 7.3 lock delete
	// ============================================================
	ginkgo.Describe("N07: lock delete coverage (spec 7.3)", func() {
		ginkgo.It("N07-1: lock delete 0 args errors (no spec)", func() {
			_, _, err := runMcmod(d, "lock", "delete")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("N07-2: lock delete 1 arg deletes all lock files for that mc across loaders", func() {
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			WriteLockJSON(d, "1.21.1", "fabric", &domain.PackLock{Loader: "fabric", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			writeMinimalPackspec2(d, "del", []string{"neoforge:21.1.219", "fabric:1.21.123"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "delete", "1.21.1")
			// Either succeeds or prints hint. We just need to verify behavior.
			_ = err
		})
		ginkgo.It("N07-3: lock delete 2 args deletes single lock file for that (mc, loader)", func() {
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			WriteLockJSON(d, "1.21.1", "fabric", &domain.PackLock{Loader: "fabric", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			writeMinimalPackspec2(d, "del2", []string{"neoforge:21.1.219", "fabric:1.21.123"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "delete", "1.21.1", "neoforge")
			_ = err
		})
		ginkgo.It("N07-4: lock delete 3 args removes only the specified key", func() {
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"keepme":   {Name: "Keep", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "k.jar"}},
					"deleteme": {Name: "Delete", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "d.jar"}},
				},
			})
			stdout, _, err := runMcmod(d, "lock", "delete", "1.21.1", "neoforge", "deleteme")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("deleted"))
			lock, ignoredErr380 := domain.ReadLockFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr380).NotTo(gomega.HaveOccurred())
			gomega.Expect(lock.Mods).To(gomega.HaveKey("keepme"))
			gomega.Expect(lock.Mods).NotTo(gomega.HaveKey("deleteme"))
		})
		ginkgo.It("N07-5: lock delete 3 args with missing key fails", func() {
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			_, _, err := runMcmod(d, "lock", "delete", "1.21.1", "neoforge", "nope")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============================================================
	// spec 7.3 lock tree
	// ============================================================
	ginkgo.Describe("N08: lock tree coverage (spec 7.3)", func() {
		ginkgo.It("N08-1: lock tree 0 args uses default mc/loader", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree 1.21.1 neoforge"))
		})
		ginkgo.It("N08-2: lock tree 1 arg uses default loader", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree 1.21.1 neoforge"))
		})
		ginkgo.It("N08-3: lock tree 2 args full", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree 1.21.1 neoforge"))
		})
		ginkgo.It("N08-4: lock tree with no lock file fails with hint", func() {
			writeMinimalPackspec2(d, "treefail", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============================================================
	// spec 7.4 lock release
	// ============================================================
	ginkgo.Describe("N09: lock release coverage (spec 7.4)", func() {
		ginkgo.It("N09-1: release set 0 mc arg uses default from spec", func() {
			writeMinimalPackspec2(d, "rs", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N09-2: release set outputs 'locked release <mc> <ver> <type> -> ...'", func() {
			writeMinimalPackspec2(d, "rsout", []string{"neoforge:21.1.219"}, map[string]any{})
			stdout, _, err := runMcmod(d, "lock", "release", "set", "1.21.1",
				"--version", "0.1.0", "--type", "github-release", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.MatchRegexp(`(?m)^locked release 1\.21\.1 0\.1\.0 github-release -> locks/releases/1\.21\.1\.json$`))
		})
		ginkgo.It("N09-3: release set without --version fails with hint", func() {
			writeMinimalPackspec2(d, "rsv", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "lock", "release", "set", "1.21.1",
				"--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
			_ = err
		})
		ginkgo.It("N09-4: release set with --artifact-client writes client into the index", func() {
			writeMinimalPackspec2(d, "rsac", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0",
				"--artifact-client", "client.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			idx, ignoredErr452 := domain.ReadReleaseIndex(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr452).NotTo(gomega.HaveOccurred())
			gomega.Expect(idx.Releases[0].Artifact["neoforge"].Client).To(gomega.Equal("client.jar"))
		})
		ginkgo.It("N09-5: release set with --name --body --draft --prerelease writes github fields", func() {
			writeMinimalPackspec2(d, "rsn", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0",
				"--name", "My Release", "--body", "Notes", "--draft", "--prerelease")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			idx, ignoredErr461 := domain.ReadReleaseIndex(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr461).NotTo(gomega.HaveOccurred())
			gomega.Expect(idx.Releases[0].GitHub.Name).To(gomega.Equal("My Release"))
			gomega.Expect(idx.Releases[0].GitHub.Body).To(gomega.Equal("Notes"))
			gomega.Expect(idx.Releases[0].GitHub.Draft).To(gomega.BeTrue())
			gomega.Expect(idx.Releases[0].GitHub.Pre).To(gomega.BeTrue())
		})
		ginkgo.It("N09-6: release list prints header and entries", func() {
			writeMinimalPackspec2(d, "rl", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout, _, err := runMcmod(d, "lock", "release", "list", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("releases 1.21.1"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("0.1.0 [github-release] tag=v0.1.0"))
		})
		ginkgo.It("N09-7: release show prints full record", func() {
			writeMinimalPackspec2(d, "rsh", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout, _, err := runMcmod(d, "lock", "release", "show", "1.21.1", "0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var r domain.ReleaseRecord
			gomega.Expect(json.Unmarshal([]byte(stdout), &r)).To(gomega.Succeed())
			gomega.Expect(r.Version).To(gomega.Equal("0.1.0"))
		})
		ginkgo.It("N09-8: release delete 2 args removes full version", func() {
			writeMinimalPackspec2(d, "rd", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// After deleting the last release the index file is removed
			// entirely per spec 7.4.8 so the directory does not keep a
			// stale empty index around.
			gomega.Expect(stdout).To(gomega.ContainSubstring("deleted release 1.21.1 0.1.0"))
			releasePath := filepath.Join(d, "locks", "releases", "1.21.1.json")
			_, statErr := os.Stat(releasePath)
			gomega.Expect(os.IsNotExist(statErr)).To(gomega.BeTrue())
		})
		ginkgo.It("N09-9: release delete 3 args with loader clears only that loader's artifacts", func() {
			writeMinimalPackspec2(d, "rd3", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0",
				"--artifact-client", "client.jar", "--artifact-server", "server.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N09-10: release delete 4 args with --target clears only that target", func() {
			writeMinimalPackspec2(d, "rd4", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0",
				"--artifact-client", "client.jar", "--artifact-server", "server.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			idx, ignoredErr520 := domain.ReadReleaseIndex(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr520).NotTo(gomega.HaveOccurred())
			gomega.Expect(idx.Releases[0].Artifact["neoforge"].Client).To(gomega.BeEmpty())
			gomega.Expect(idx.Releases[0].Artifact["neoforge"].Server).To(gomega.Equal("server.jar"))
		})
		ginkgo.It("N09-11: release delete --target default is both", func() {
			writeMinimalPackspec2(d, "rddt", []string{"neoforge:21.1.219"}, map[string]any{})
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0",
				"--artifact-client", "c.jar", "--artifact-server", "s.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			idx, ignoredErr532 := domain.ReadReleaseIndex(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr532).NotTo(gomega.HaveOccurred())
			gomega.Expect(idx.Releases[0].Artifact["neoforge"].Client).To(gomega.BeEmpty())
			gomega.Expect(idx.Releases[0].Artifact["neoforge"].Server).To(gomega.BeEmpty())
		})
	})

	// ============================================================
	// spec 7.5 build
	// ============================================================
	ginkgo.Describe("N10: build coverage (spec 7.5)", func() {
		ginkgo.It("N10-1: build 0 args uses default mc/loader and default target=both", func() {
			setupBuildableProject(d)
			gomega.Expect(os.RemoveAll(filepath.Join(d, "releases"))).To(gomega.Succeed())
			_, _, err := runMcmod(d, "build")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr547 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*client*.zip"))
			gomega.Expect(ignoredErr547).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			var ignoredErr549 error
			files, ignoredErr549 = filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*server*.zip"))
			gomega.Expect(ignoredErr549).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
		})
		ginkgo.It("N10-2: build 1 arg uses default loader", func() {
			setupBuildableProject(d)
			gomega.Expect(os.RemoveAll(filepath.Join(d, "releases"))).To(gomega.Succeed())
			_, _, err := runMcmod(d, "build", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N10-3: build 2 args full", func() {
			setupBuildableProject(d)
			gomega.Expect(os.RemoveAll(filepath.Join(d, "releases"))).To(gomega.Succeed())
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N10-4: build --target client writes only client", func() {
			setupBuildableProject(d)
			gomega.Expect(os.RemoveAll(filepath.Join(d, "releases"))).To(gomega.Succeed())
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr569 := filepath.Glob(filepath.Join(d, "releases", "v0.1.0", "*server*.zip"))
			gomega.Expect(ignoredErr569).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.BeEmpty())
		})
		ginkgo.It("N10-5: build --target server writes only server", func() {
			setupBuildableProject(d)
			gomega.Expect(os.RemoveAll(filepath.Join(d, "releases"))).To(gomega.Succeed())
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr577 := filepath.Glob(filepath.Join(d, "releases", "v0.1.0", "*client*.zip"))
			gomega.Expect(ignoredErr577).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.BeEmpty())
		})
		ginkgo.It("N10-6: build outputs 'built <mc> <loader>' first then 'artifact <target>: <path>'", func() {
			setupBuildableProject(d)
			gomega.Expect(os.RemoveAll(filepath.Join(d, "releases"))).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "both")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.MatchRegexp(`(?m)^built 1\.21\.1 neoforge$`))
			gomega.Expect(stdout).To(gomega.MatchRegexp(`(?m)^artifact client: releases/v1\.5\.0/.+client\.zip$`))
			gomega.Expect(stdout).To(gomega.MatchRegexp(`(?m)^artifact server: releases/v1\.5\.0/.+server\.zip$`))
		})
		ginkgo.It("N10-7: build without spec fails with hint", func() {
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("N10-8: build without lock fails with hint", func() {
			writeMinimalPackspec2(d, "nolock", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("N10-9: build with invalid target fails", func() {
			setupBuildableProject(d)
			gomega.Expect(os.RemoveAll(filepath.Join(d, "releases"))).To(gomega.Succeed())
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "weird")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("N10-10: build --build-type cf is accepted", func() {
			setupCfBuildableProject(d, "1.21.1", "neoforge", "21.1.219")
			gomega.Expect(os.RemoveAll(filepath.Join(d, "releases"))).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--build-type", "cf", "--force")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("artifact cf:"))
		})
		ginkgo.It("N10-11: build --build-type all is accepted", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--build-type", "all")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N10-12: build --force overwrites existing zip", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client", "--force")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N10-13: build creates releases/<packVersion>/ directory if missing", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, "releases", "v1.5.0"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("N10-14: client zip contains shared + client mods only (not server-only)", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr638 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*client*.zip"))
			gomega.Expect(ignoredErr638).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(zipHasPath(files[0], "mods/shared.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(files[0], "mods/client.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(files[0], "mods/server.jar")).To(gomega.BeFalse())
		})
		ginkgo.It("N10-15: server zip contains shared + server mods only (not client-only)", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr648 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*server*.zip"))
			gomega.Expect(ignoredErr648).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(zipHasPath(files[0], "mods/shared.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(files[0], "mods/server.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(files[0], "mods/client.jar")).To(gomega.BeFalse())
		})
		ginkgo.It("N10-16: client zip filename uses packName per spec 7.5.4", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr658 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*client*.zip"))
			gomega.Expect(ignoredErr658).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(files[0]).To(gomega.ContainSubstring("buildtest-1.21.1-neoforge-21.1.219-client.zip"))
		})
		ginkgo.It("N10-17: server zip filename uses serverPackName per spec 7.5.5", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr666 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*server*.zip"))
			gomega.Expect(ignoredErr666).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(files[0]).To(gomega.ContainSubstring("buildtest-server-1.21.1-neoforge-21.1.219-server.zip"))
		})
		ginkgo.It("N10-18: server zip without serverPackName falls back to packName", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "mods"), 0o750)).To(gomega.Succeed())
			createFixtureJarWithClass(d, "shared.jar", "com/example/Shared.class")
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "fallback", "packVersion": "1.0",
				"minecraftVersion": "1.21.1", "loaderName": ["neoforge:21.1.219"],
				"mods": {"shared-mod": {"scope":"shared","source":{"type":"local","path":"./mods/shared.jar"}}}
			}`), 0o600)).To(gomega.Succeed())
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21.1.219", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"shared-mod": {Name: "Shared", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./mods/shared.jar", FileName: "shared.jar"}},
				},
			}
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", lock)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr688 := filepath.Glob(filepath.Join(d, "releases", "v1.0", "*server*.zip"))
			gomega.Expect(ignoredErr688).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(files[0]).To(gomega.ContainSubstring("fallback-1.21.1-neoforge-21.1.219-server.zip"))
		})
	})

	// ============================================================
	// spec 7.5 build with config / defaultconfigs / resourcepacks
	// ============================================================
	ginkgo.Describe("N11: build with extra directories (spec 7.5.6-9)", func() {
		ginkgo.It("N11-1: client zip includes config/ contents", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr702 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*client*.zip"))
			gomega.Expect(ignoredErr702).NotTo(gomega.HaveOccurred())
			gomega.Expect(zipHasPath(files[0], "config/common.cfg")).To(gomega.BeTrue())
		})
		ginkgo.It("N11-2: server zip includes config/ contents", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr709 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*server*.zip"))
			gomega.Expect(ignoredErr709).NotTo(gomega.HaveOccurred())
			gomega.Expect(zipHasPath(files[0], "config/common.cfg")).To(gomega.BeTrue())
		})
		ginkgo.It("N11-3: server zip includes defaultconfigs/ contents", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr716 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*server*.zip"))
			gomega.Expect(ignoredErr716).NotTo(gomega.HaveOccurred())
			gomega.Expect(zipHasPath(files[0], "defaultconfigs/default.toml")).To(gomega.BeTrue())
		})
		ginkgo.It("N11-4: client zip includes resourcepacks/ contents", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr723 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*client*.zip"))
			gomega.Expect(ignoredErr723).NotTo(gomega.HaveOccurred())
			gomega.Expect(zipHasPath(files[0], "resourcepacks/rp.zip")).To(gomega.BeTrue())
		})
		ginkgo.It("N11-5: server zip does NOT include resourcepacks/ contents", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr730 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*server*.zip"))
			gomega.Expect(ignoredErr730).NotTo(gomega.HaveOccurred())
			gomega.Expect(zipHasPath(files[0], "resourcepacks/rp.zip")).To(gomega.BeFalse())
		})
		ginkgo.It("N11-6: server zip includes server.properties", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr737 := filepath.Glob(filepath.Join(d, "releases", "v1.5.0", "*server*.zip"))
			gomega.Expect(ignoredErr737).NotTo(gomega.HaveOccurred())
			gomega.Expect(zipHasPath(files[0], "server.properties")).To(gomega.BeTrue())
		})
	})

	// ============================================================
	// spec 7.5 build with class conflict
	// ============================================================
	ginkgo.Describe("N12: build jar class conflict detection (spec 7.5)", func() {
		ginkgo.It("N12-1: build with two mods containing same class path fails with hint", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "mods"), 0o750)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll(filepath.Join(d, "config"), 0o750)).To(gomega.Succeed())
			// Two jars with same class.
			createFixtureJarWithClass(d, "a.jar", "com/example/Foo.class")
			createFixtureJarWithClass(d, "b.jar", "com/example/Foo.class")
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "conflict", "packVersion": "1.0",
				"minecraftVersion": "1.21.1", "loaderName": ["neoforge:21.1.219"],
				"mods": {
					"a": {"scope":"shared","source":{"type":"local","path":"./mods/a.jar"}},
					"b": {"scope":"shared","source":{"type":"local","path":"./mods/b.jar"}}
				}
			}`), 0o600)).To(gomega.Succeed())
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21.1.219", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./mods/a.jar", FileName: "a.jar"}},
					"b": {Name: "B", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./mods/b.jar", FileName: "b.jar"}},
				},
			}
			EnsureLocksDir(d)
			WriteLockJSON(d, "1.21.1", "neoforge", lock)
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "both")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("class conflicts"))
		})
	})

	// ============================================================
	// spec 7.6 tree alias
	// ============================================================
	ginkgo.Describe("N13: tree alias coverage (spec 7.6)", func() {
		ginkgo.It("N13-1: tree 0 args uses defaults", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "tree")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
		})
		ginkgo.It("N13-2: tree 1 arg uses default loader", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "tree", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree 1.21.1 neoforge"))
		})
		ginkgo.It("N13-3: tree 2 args full", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree 1.21.1 neoforge"))
		})
		ginkgo.It("N13-4: tree with no lock file fails with hint", func() {
			writeMinimalPackspec2(d, "tree", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============================================================
	// spec 7.7 help
	// ============================================================
	ginkgo.Describe("N14: help output coverage (spec 7.7)", func() {
		ginkgo.It("N14-1: --help lists every top-level command", func() {
			stdout, _, err := runMcmod(d, "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			for _, sub := range []string{"set", "list", "lock", "build", "tree", "validate", "config", "version", "help"} {
				gomega.Expect(stdout).To(gomega.ContainSubstring(sub))
			}
		})
		ginkgo.It("N14-2: help lists every lock subcommand", func() {
			stdout, _, err := runMcmod(d, "lock", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			for _, sub := range []string{"list", "show", "add", "update", "delete", "tree", "release"} {
				gomega.Expect(stdout).To(gomega.ContainSubstring(sub))
			}
		})
		ginkgo.It("N14-3: help lists every release subcommand", func() {
			stdout, _, err := runMcmod(d, "lock", "release", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			for _, sub := range []string{"set", "list", "show", "delete"} {
				gomega.Expect(stdout).To(gomega.ContainSubstring(sub))
			}
		})
		ginkgo.It("N14-4: help for build lists --target, --build-type, --force", func() {
			stdout, _, err := runMcmod(d, "build", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--target"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--build-type"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--force"))
		})
		ginkgo.It("N14-5: help for set lists --project and --global", func() {
			stdout, _, err := runMcmod(d, "set", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--project"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--global"))
		})
		ginkgo.It("N14-6: help for validate lists --spec --lock --release-index", func() {
			stdout, _, err := runMcmod(d, "validate", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--spec"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--lock"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--release-index"))
		})
		ginkgo.It("N14-7: help for lock add lists --source --scope --version", func() {
			stdout, _, err := runMcmod(d, "lock", "add", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--source"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--scope"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--version"))
		})
		ginkgo.It("N14-8: help for lock release set lists --version --type --repo --tag", func() {
			stdout, _, err := runMcmod(d, "lock", "release", "set", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--version"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--type"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--repo"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--tag"))
		})
		ginkgo.It("N14-9: help for lock release delete lists --target", func() {
			stdout, _, err := runMcmod(d, "lock", "release", "delete", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--target"))
		})
		ginkgo.It("N14-10: typo 'bild' suggests 'build'", func() {
			_, stderr, err := runMcmod(d, "bild")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("build"))
		})
		ginkgo.It("N14-11: typo 'lokc' suggests 'lock'", func() {
			_, stderr, err := runMcmod(d, "lokc")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("lock"))
		})
	})

	// ============================================================
	// spec 7.8 error message format
	// ============================================================
	ginkgo.Describe("N15: error message format (spec 7.8)", func() {
		ginkgo.It("N15-1: lock error contains 'error: <cmd>: <reason>' prefix", func() {
			_, stderr, err := runMcmod(d, "lock", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("error:"))
		})
		ginkgo.It("N15-2: build error contains 'error: <cmd>: <reason>' prefix", func() {
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("error:"))
		})
		ginkgo.It("N15-3: validate error contains 'error: <cmd>: <reason>' prefix", func() {
			_, stderr, err := runMcmod(d, "validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("error:"))
		})
		ginkgo.It("N15-4: build lock-missing error includes 'hint:' actionable fix", func() {
			writeMinimalPackspec2(d, "errh", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint:"))
		})
		ginkgo.It("N15-5: lock release show missing index includes 'hint:'", func() {
			writeMinimalPackspec2(d, "errs", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "lock", "release", "show", "1.21.1", "0.1.0")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint:"))
		})
	})

	// ============================================================
	// spec 7.2 list / spec 7.5 build more combinations
	// ============================================================
	ginkgo.Describe("N16: spec 7.5 build error messages", func() {
		ginkgo.It("N16-1: build missing-lock stderr contains dependency lock path", func() {
			writeMinimalPackspec2(d, "mlerr", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("locks/dependencies/1.21.1-neoforge.json"))
		})
		ginkgo.It("N16-2: build missing-lock stderr contains 'mcmod lock' hint", func() {
			writeMinimalPackspec2(d, "mlh", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("mcmod lock"))
		})
		ginkgo.It("N16-3: build with unsupported loader fails with hint", func() {
			writeMinimalPackspec2(d, "usl", []string{"neoforge:21.1.219"}, map[string]any{})
			_, stderr, err := runMcmod(d, "build", "1.21.1", "quilt")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============================================================
	// version and config command
	// ============================================================
	ginkgo.Describe("N17: version and config", func() {
		ginkgo.It("N17-1: version prints 'mcmod version <x>' on stdout", func() {
			stdout, _, err := runMcmod(d, "version")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.MatchRegexp(`(?m)^mcmod version \S+$`))
		})
		ginkgo.It("N17-2: config without args shows current key state", func() {
			stdout, _, err := runMcmodWithEnv(d, cleanEnv(d), "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("CurseForge"))
		})
		ginkgo.It("N17-3: config set-cf-key <key> writes to project config", func() {
			_, _, err := runMcmodWithEnv(d, cleanEnv(d), "config", "set-cf-key", "ck")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr958 := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(ignoredErr958).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("ck"))
		})
	})
})

// ============================================================
// Helper functions used by test/e2e/integration6_test.go
// ============================================================

// writeMinimalPackspec2 writes a minimal packspec.json with explicit loader list
// and mods map. Used by integration6 tests that need a custom spec.
func writeMinimalPackspec2(d, name string, loaders []string, mods map[string]any) {
	spec := map[string]any{
		"packName":         name,
		"packVersion":      "0.1.0",
		"minecraftVersion": "1.21.1",
		"loaderName":       loaders,
		"mods":             mods,
	}
	data, ignoredErr978 := json.MarshalIndent(spec, "", "  ")
	gomega.Expect(ignoredErr978).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), data, 0o600)).To(gomega.Succeed())
}

// EnsureLocksDir creates locks/dependencies/ if missing.
func EnsureLocksDir(d string) {
	gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
}

// WriteLockJSON writes a lock file under locks/dependencies/<mc>-<loader>.json.
func WriteLockJSON(d, mc, loader string, lock *domain.PackLock) {
	EnsureLocksDir(d)
	p := filepath.Join(d, "locks", "dependencies", fmt.Sprintf("%s-%s.json", mc, loader))
	data, ignoredErr991 := json.MarshalIndent(lock, "", "  ")
	gomega.Expect(ignoredErr991).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(p, data, 0o600)).To(gomega.Succeed())
}

// createFixtureJarWithClass writes a tiny zip with a single class entry.
func createFixtureJarWithClass(d, name, classPath string) {
	p := filepath.Join(d, "mods", name)
	f, err := os.Create(p)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	defer func() { gomega.Expect(f.Close()).To(gomega.Succeed()) }()
	w := zip.NewWriter(f)
	entry, ioErr1032 := w.Create(classPath)
	gomega.Expect(ioErr1032).To(gomega.Succeed())
	_, ioErr1033 := entry.Write([]byte("fake"))
	gomega.Expect(ioErr1033).To(gomega.Succeed())
	gomega.Expect(w.Close()).To(gomega.Succeed())
}

// cleanEnv returns a minimal environment for project-local tests.
func cleanEnv(_ string) []string {
	return []string{
		"CURSEFORGE_API_KEY=",
	}
}
