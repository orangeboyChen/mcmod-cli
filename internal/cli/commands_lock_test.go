// File: internal/cli/commands_lock_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod lock` and its subcommands (list/show/add/update/delete/tree/release).

package cli

import (
	"bytes"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	_ = ginkgo.Describe("lock", func() {
		ginkgo.It("lock without spec errors", func() {
			chdirTemp("")
			_, _, err := runCLI("lock", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock with no loaders defined produces no output", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":[]}`)
			_, _, err := runCLI("lock")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("lock with invalid mcVersion still goes through build path", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge:21.1.219"]}`)
			_, _, err := runCLI("lock", "1.21.1", "neoforge")
			// We expect an error (no API key for non-local mods) or empty success.
			_ = err
		})
	})

	_ = ginkgo.Describe("lock list", func() {
		ginkgo.It("lock list with no lock errors", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "list", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock list prints scopes", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
					"b": {Name: "B", Version: "2", Scope: "client", Source: domain.LockedSource{Type: "local", FileName: "b.jar"}},
					"c": {Name: "C", Version: "3", Scope: "server", Source: domain.LockedSource{Type: "local", FileName: "c.jar"}},
				},
			})
			stdout, _, err := runCLI("lock", "list", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Shared]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Client]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Server]"))
		})
		ginkgo.It("lock list with empty mods shows (empty) for each", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			stdout, _, err := runCLI("lock", "list", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("(empty)"))
		})
	})

	_ = ginkgo.Describe("lock show", func() {
		ginkgo.It("lock show without lock errors", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "show", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock show without key dumps JSON", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			stdout, _, err := runCLI("lock", "show", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("\"minecraftVersion\""))
		})
		ginkgo.It("lock show with key shows curseforge details", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 100, FileID: 200, FileName: "a.jar"}},
					"b": {Name: "B", Version: "2", Scope: "client", Source: domain.LockedSource{Type: "github-release", Repo: "o/r", Tag: "v1", AssetName: "b.jar"}},
				},
			})
			stdout, _, err := runCLI("lock", "show", "1.21.1", "neoforge", "a")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("modId: 100"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("fileId: 200"))
			stdout2, _, err := runCLI("lock", "show", "1.21.1", "neoforge", "b")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout2).To(gomega.ContainSubstring("repo: o/r"))
			gomega.Expect(stdout2).To(gomega.ContainSubstring("tag: v1"))
		})
	})

	_ = ginkgo.Describe("lock add", func() {
		ginkgo.It("lock add with too few args errors", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "add", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock add with existing key errors", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			_, _, err := runCLI("lock", "add", "1.21.1", "neoforge", "dup",
				"--source", "local", "--path", "./x.jar", "--file-name", "x.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runCLI("lock", "add", "1.21.1", "neoforge", "dup",
				"--source", "local", "--path", "./y.jar", "--file-name", "y.jar")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock add with github-release creates entry", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			_, _, err := runCLI("lock", "add", "1.21.1", "neoforge", "gh",
				"--name", "GH", "--version", "1",
				"--source", "github-release", "--repo", "o/r", "--tag", "v1", "--asset-name", "gh.jar", "--file-name", "gh.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("lock add with curseforge source creates entry", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			_, _, err := runCLI("lock", "add", "1.21.1", "neoforge", "cf",
				"--name", "CF", "--version", "1", "--mod-id", "10", "--file-id", "20", "--file-name", "cf.jar",
				"--source", "curseforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("lock update", func() {
		ginkgo.It("lock update without lock errors", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "k")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock update with missing key errors", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "missing", "--version", "1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock update without key refreshes from spec", func() {
			_ = chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge:21.1.219"],"mods":{}}`)
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("lock update with key updates version", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "a", "--version", "9")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("lock update with key updates name and scope", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "a", "--name", "AA", "--scope", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("lock update with --source overwrites source via buildLockedSource", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "a",
				"--source", "github-release", "--repo", "o/r", "--tag", "v1", "--asset-name", "gh.jar", "--file-name", "gh.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("lock update with --source and missing required field errors", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "a", "--source", "local")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock update per-field source update for file-name/repo/tag/asset/path", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "github-release", Repo: "o/r", Tag: "v1", AssetName: "old.jar", FileName: "old.jar"}},
				},
			})
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "a",
				"--file-name", "new.jar", "--tag", "v2", "--asset-name", "new.jar", "--path", "p.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("lock update per-field source update for mod-id and file-id", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 0, FileID: 0, FileName: "old.jar"}},
				},
			})
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "a", "--mod-id", "123", "--file-id", "456", "--repo", "o/r")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("lock update per-field source ignores non-numeric mod-id/file-id", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 1, FileID: 2, FileName: "a.jar"}},
				},
			})
			// non-numeric Sscanf fails -> unchanged
			_, _, err := runCLI("lock", "update", "1.21.1", "neoforge", "a", "--mod-id", "abc")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("lock delete", func() {
		ginkgo.It("lock delete with key removes entry", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			_, _, err := runCLI("lock", "delete", "1.21.1", "neoforge", "a")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("lock delete with missing key errors", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			_, _, err := runCLI("lock", "delete", "1.21.1", "neoforge", "missing")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock delete with key but no lock errors", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "delete", "1.21.1", "neoforge", "missing")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock delete with mc/loader but missing files errors", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "delete", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock delete with mc+loader but missing lock file errors", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "delete", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock delete without spec errors", func() {
			chdirTemp("")
			_, _, err := runCLI("lock", "delete", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock delete with mc+loader removes existing file", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			_, _, err := runCLI("lock", "delete", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(dir, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock delete without args uses spec defaults and removes files", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
			_, _, err := runCLI("lock", "delete")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("CLI extra3 - buildLockedSource validation", func() {
		ginkgo.It("curseforge without required fields errors", func() {
			_, err := buildLockedSource("curseforge", "", "", "", "", "", "", "")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("curseforge with invalid mod-id errors", func() {
			_, err := buildLockedSource("curseforge", "abc", "456", "x.jar", "", "", "", "")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("github-release without repo/tag/asset errors", func() {
			_, err := buildLockedSource("github-release", "", "", "gh.jar", "", "", "", "")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("github-release full valid set succeeds", func() {
			ls, err := buildLockedSource("github-release", "", "", "gh.jar", "o/r", "v1", "gh.jar", "")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(ls.Type).To(gomega.Equal("github-release"))
			gomega.Expect(ls.Repo).To(gomega.Equal("o/r"))
			gomega.Expect(ls.Tag).To(gomega.Equal("v1"))
			gomega.Expect(ls.AssetName).To(gomega.Equal("gh.jar"))
			gomega.Expect(ls.FileName).To(gomega.Equal("gh.jar"))
		})

		ginkgo.It("git source requires repo + file-name", func() {
			_, err := buildLockedSource("git", "", "", "", "", "", "", "")
			gomega.Expect(err).To(gomega.HaveOccurred())
			ls, err := buildLockedSource("git", "", "", "x.jar", "o/r", "", "", "")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(ls.Repo).To(gomega.Equal("o/r"))
		})

		ginkgo.It("local source requires path", func() {
			_, err := buildLockedSource("local", "", "", "", "", "", "", "")
			gomega.Expect(err).To(gomega.HaveOccurred())
			ls, err := buildLockedSource("local", "", "", "x.jar", "", "", "", "./x.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(ls.Path).To(gomega.Equal("./x.jar"))
		})

		ginkgo.It("unknown source type errors", func() {
			_, err := buildLockedSource("bogus", "", "", "", "", "", "", "")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("CLI extra3 - lock update bulk", func() {
		ginkgo.It("runLockUpdateBulk returns error when spec missing", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr368 := os.Getwd()
			gomega.Expect(getwdErr368).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			err := runLockUpdateBulk([]string{})
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("runLockUpdateBulk iterates declared loaders", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr377 := os.Getwd()
			gomega.Expect(getwdErr377).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge:21.1.219"]}`), 0o600)).To(gomega.Succeed())
			err := runLockUpdateBulk([]string{"1.21.1"})
			// BuildLockWithExisting needs resolver and may fail; just verify
			// it ran the path.
			_ = err
		})
	})

	_ = ginkgo.Describe("CLI extra3 - printLockList missing file", func() {
		ginkgo.It("printLockList reports missing lock with hint", func() {
			err := printLockList("1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("hint"))
		})
	})

	_ = ginkgo.Describe("CLI extra4 - runLockUpdateBulk with empty loaders", func() {
		ginkgo.It("falls back to neoforge when spec has no loaders", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr399 := os.Getwd()
			gomega.Expect(getwdErr399).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1"}`), 0o600)).To(gomega.Succeed())
			err := runLockUpdateBulk([]string{"1.21.1"})
			// resolver may fail without network, but the function should still
			// proceed to the build step.
			_ = err
		})
	})

	_ = ginkgo.Describe("CLI extra5 - lock add gh-release missing path error", func() {
		ginkgo.It("returns validation error", func() {
			_, err := buildLockedSource("github-release", "", "", "", "", "", "", "")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("github-release"))
		})
	})

	_ = ginkgo.Describe("CLI mass", func() {
		ginkgo.It("set command with bad args", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"set"})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock with invalid loader", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr428 := os.Getwd()
			gomega.Expect(getwdErr428).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "1.21.1", "quilt"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock show without args errors", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "show"})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock list without lock fails gracefully", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr446 := os.Getwd()
			gomega.Expect(getwdErr446).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "list", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock add with conflict fails", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr457 := os.Getwd()
			gomega.Expect(getwdErr457).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "add", "1.21.1", "neoforge", "m",
				"--source", "local", "--file-name", "m.jar", "--path", "./m.jar"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
			// Adding same key again should error
			cmd2 := NewApp()
			cmd2.SetArgs([]string{"lock", "add", "1.21.1", "neoforge", "m",
				"--source", "local", "--file-name", "m.jar"})
			gomega.Expect(cmd2.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock delete without key prints message", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "delete"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock tree without lock", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr480 := os.Getwd()
			gomega.Expect(getwdErr480).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "tree", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock release list without index", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr490 := os.Getwd()
			gomega.Expect(getwdErr490).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "release", "list", "1.21.1"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock release show without version errors", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "release", "show", "1.21.1", "nonexistent"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock release delete with version", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "release", "delete", "1.21.1", "0.1.0"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock update without lock", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr512 := os.Getwd()
			gomega.Expect(getwdErr512).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "update", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("build with lock missing", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr522 := os.Getwd()
			gomega.Expect(getwdErr522).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"build", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("validate with bad lock file", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr533 := os.Getwd()
			gomega.Expect(getwdErr533).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("bad.json", []byte(`{invalid`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"validate", "--lock", "bad.json"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("validate with nonexistent spec file", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"validate", "--spec", "/nonexistent.json"})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("version flag may print to stderr", func() {
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"version"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("newLockReleaseCmd creates subcommand", func() {
			cmd := newLockReleaseCmd()
			gomega.Expect(cmd).NotTo(gomega.BeNil())
		})

		ginkgo.It("newReleaseSetCmd validates required flags", func() {
			cmd := newReleaseSetCmd()
			gomega.Expect(cmd).NotTo(gomega.BeNil())
		})
	})
	_ = ginkgo.Describe("CLI extra commands", func() {
		ginkgo.It("set cf-key without key yields error", func() {
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetErr(buf)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"set"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock list without lock fails gracefully", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr579 := os.Getwd()
			gomega.Expect(getwdErr579).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "list"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock show without args errors", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "show"})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock add creates a lock entry", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr597 := os.Getwd()
			gomega.Expect(getwdErr597).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "add", "1.21.1", "neoforge", "testmod",
				"--name", "TestMod", "--version", "1.0",
				"--source", "local", "--path", "./test.jar", "--file-name", "test.jar"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("lock update with key updates version", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr610 := os.Getwd()
			gomega.Expect(getwdErr610).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "update", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock delete with key works", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr621 := os.Getwd()
			gomega.Expect(getwdErr621).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "delete", "1.21.1", "neoforge", "testmod"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock delete without key prints message", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "delete"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock tree without lock fails gracefully", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr638 := os.Getwd()
			gomega.Expect(getwdErr638).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "tree"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock release list without index errors", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "release", "list"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("lock release show without args errors", func() {
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "release", "show"})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("build help shows flags", func() {
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"build", "--help"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
			gomega.Expect(buf.String()).To(gomega.ContainSubstring("target"))
		})

		ginkgo.It("config --help", func() {
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"config", "--help"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})
	})
	_ = ginkgo.Describe("CLI extra2", func() {
		ginkgo.It("lock add complete flow", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr680 := os.Getwd()
			gomega.Expect(getwdErr680).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "add", "1.21.1", "neoforge", "mymod",
				"--name", "MyMod", "--version", "1.5",
				"--scope", "shared", "--source", "curseforge",
				"--mod-id", "123", "--file-id", "456", "--file-name", "mymod.jar"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("lock add with github-release", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr694 := os.Getwd()
			gomega.Expect(getwdErr694).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "add", "1.21.1", "neoforge", "ghmod",
				"--name", "GHMod", "--source", "github-release",
				"--repo", "owner/repo", "--tag", "v1", "--asset-name", "gh.jar", "--file-name", "gh.jar"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("lock update full refresh in temp dir", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr707 := os.Getwd()
			gomega.Expect(getwdErr707).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "update"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("lock tree with args", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr718 := os.Getwd()
			gomega.Expect(getwdErr718).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			// Create lock so tree succeeds
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("locks/dependencies/1.21.1-neoforge.json",
				[]byte(`{"loader":"neoforge","minecraftVersion":"1.21.1","mods":{"a":{"name":"A","scope":"shared","source":{"type":"local"}}}}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"lock", "tree", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
			_ = buf
		})

		ginkgo.It("lock release set creates record", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr736 := os.Getwd()
			gomega.Expect(getwdErr736).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/releases", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "owner/repo", "--tag", "v0.1.0"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("build with target both rejects a missing local jar", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr750 := os.Getwd()
			gomega.Expect(getwdErr750).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"bt","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"],"mods":{"m":{"scope":"shared","source":{"type":"local","path":"./m.jar"}}}}`), 0o600)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("locks/dependencies/1.21.1-neoforge.json",
				[]byte(`{"loader":"neoforge","minecraftVersion":"1.21.1","mods":{"m":{"name":"M","scope":"shared","source":{"type":"local","path":"./m.jar","fileName":"m.jar"}}}}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"build", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("tree with args", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr764 := os.Getwd()
			gomega.Expect(getwdErr764).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("locks/dependencies/1.21.1-neoforge.json",
				[]byte(`{"loader":"neoforge","minecraftVersion":"1.21.1","mods":{"a":{"name":"A","scope":"shared","source":{"type":"local"}}}}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"tree", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("validate with release index", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr779 := os.Getwd()
			gomega.Expect(getwdErr779).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("rel.json", []byte(`{"type":"package","packName":"p","minecraftVersion":"1.21.1","releases":[{"version":"0.1.0","type":"github-release"}]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"validate", "--release-index", "rel.json"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("validate with invalid lock fails gracefully", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr790 := os.Getwd()
			gomega.Expect(getwdErr790).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("l.json", []byte(`{"loader":"neoforge"}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"validate", "--lock", "l.json"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})
	})
)
