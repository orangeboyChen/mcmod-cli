// File: internal/service/build_service_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/service/build_service.go (top-level BuildArtifact* / BuildClientServerBuild).

package service

import (
	"archive/zip"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"encoding/json"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	_ = ginkgo.Describe("Service additional build coverage", func() {
		ginkgo.It("BuildArtifactAndReturnPath client target returns zip path", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr22 := os.Getwd()
			gomega.Expect(getwdErr22).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			// local source
			writeValidTestJar(filepath.Join(dir, "a.jar"))
			writeValidTestJar(filepath.Join(dir, "b.jar"))
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
			}
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"shared-mod": {Name: "Shared", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			out, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", false)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(out).To(gomega.ContainSubstring("client"))
			_, err = os.Stat(out)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("BuildArtifactAndReturnPath both produces both zips", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr47 := os.Getwd()
			gomega.Expect(getwdErr47).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			writeValidTestJar(filepath.Join(dir, "a.jar"))
			spec := &domain.PackSpec{
				PackName: "p", ServerPackName: "p-server", PackVersion: "0.2.0",
				MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge:1.0"},
			}
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			_, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "both", false)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("buildZip is the legacy alias", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr67 := os.Getwd()
			gomega.Expect(getwdErr67).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			writeValidTestJar(filepath.Join(dir, "a.jar"))
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.3.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
			}
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			err := BuildArtifact(spec, lock, "1.21.1", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("buildOneArtifact invalid target errors", func() {
			err := buildOneArtifact(&domain.PackSpec{}, &domain.PackLock{}, "1.21.1", "weird")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("buildOneArtifactWith missing lock mod errors", func() {
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.4.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
			}
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{},
			}
			err := buildOneArtifactWith(spec, lock, "1.21.1", "client", false)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("BuildArtifactWith nil spec errors", func() {
			err := BuildArtifactWith(nil, &domain.PackLock{}, "1.21.1", "client", false)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("BuildArtifactWith nil lock errors", func() {
			err := BuildArtifactWith(&domain.PackSpec{}, nil, "1.21.1", "client", false)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("loaderFromLock nil returns empty", func() {
			loader, ver := loaderFromLock(nil)
			gomega.Expect(loader).To(gomega.Equal(""))
			gomega.Expect(ver).To(gomega.Equal(""))
		})

		ginkgo.It("loaderFromLock returns values", func() {
			loader, ver := loaderFromLock(&domain.PackLock{Loader: "neoforge", LoaderVersion: "1.0"})
			gomega.Expect(loader).To(gomega.Equal("neoforge"))
			gomega.Expect(ver).To(gomega.Equal("1.0"))
		})

		ginkgo.It("BuildLock from spec with local mods", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr127 := os.Getwd()
			gomega.Expect(getwdErr127).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			writeValidTestJar(filepath.Join(dir, "a.jar"))
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.5.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
				Mods: map[string]domain.ModSpec{
					"a": {Name: "A", Scope: "shared", Source: domain.ModSource{Type: "local", Path: "./a.jar"}},
				},
			}
			lock, _, err := BuildLock(spec, "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(lock.Mods).To(gomega.HaveKey("a"))
		})

		ginkgo.It("BuildLock with empty mods map returns empty lock", func() {
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.6.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
			}
			lock, _, err := BuildLock(spec, "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(lock.Mods).To(gomega.BeEmpty())
		})
	})

	_ = ginkgo.Describe("Service BuildClientServerBuild", func() {
		ginkgo.It("iterates loaders and builds", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr157 := os.Getwd()
			gomega.Expect(getwdErr157).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			writeValidTestJar(filepath.Join(dir, "a.jar"))
			spec := &domain.PackSpec{
				PackName: "p", ServerPackName: "p-server", PackVersion: "0.1.0",
				MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge:1.0"},
				Mods: map[string]domain.ModSpec{
					"a": {Name: "A", Scope: "shared", Source: domain.ModSource{Type: "local", Path: "./a.jar"}},
				},
			}
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			gomega.Expect(os.MkdirAll(filepath.Join(dir, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
			lockData, ignoredErr180 := json.MarshalIndent(lock, "", "  ")
			gomega.Expect(ignoredErr180).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(dir, "locks", "dependencies", "1.21.1-neoforge.json"), lockData, 0o600)).To(gomega.Succeed())
			err := BuildClientServerBuild(spec, "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("errors when lock is missing", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr183 := os.Getwd()
			gomega.Expect(getwdErr183).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
			}
			err := BuildClientServerBuild(spec, "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("Service build --force", func() {
		ginkgo.It("without force errors on existing zip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr198 := os.Getwd()
			gomega.Expect(getwdErr198).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			writeValidTestJar(filepath.Join(dir, "a.jar"))
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
			}
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			_, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", false)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", false)
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("already exists"))
		})

		ginkgo.It("with force overwrites existing zip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr221 := os.Getwd()
			gomega.Expect(getwdErr221).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			writeValidTestJar(filepath.Join(dir, "a.jar"))
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
			}
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			_, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", false)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("Service BuildArtifact end-to-end", func() {
		ginkgo.It("BuildArtifact fails when no mods are present", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr245 := os.Getwd()
			gomega.Expect(getwdErr245).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			err := BuildArtifact(&domain.PackSpec{PackName: "t", PackVersion: "0.1.0"}, &domain.PackLock{Mods: map[string]domain.LockedMod{}}, "1.21.1", "client")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("BuildArtifactWith rejects invalid target", func() {
			err := BuildArtifactWith(&domain.PackSpec{}, &domain.PackLock{}, "1.21.1", "weird", false)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("BuildArtifactWith respects --force semantics", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr259 := os.Getwd()
			gomega.Expect(getwdErr259).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			spec := &domain.PackSpec{PackName: "t", PackVersion: "0.1.0", MinecraftVersion: "1.21.1"}
			lock := &domain.PackLock{Loader: "neoforge", LoaderVersion: "21.1.219", Mods: map[string]domain.LockedMod{
				"x": {Name: "X", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./x.jar", FileName: "x.jar"}},
			}}
			// Pre-create the local jar so the build path doesn't fail at the
			// missing-jar step.
			writeValidTestJar("x.jar")
			err := BuildArtifactWith(spec, lock, "1.21.1", "client", false)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// Second call without --force should fail because zip exists.
			err = BuildArtifactWith(spec, lock, "1.21.1", "client", false)
			gomega.Expect(err).To(gomega.HaveOccurred())
			// With --force, overwrite succeeds.
			err = BuildArtifactWith(spec, lock, "1.21.1", "client", true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("BuildArtifactAndReturnPath handles both targets", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr281 := os.Getwd()
			gomega.Expect(getwdErr281).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			spec := &domain.PackSpec{PackName: "t", PackVersion: "0.1.0"}
			lock := &domain.PackLock{Loader: "neoforge", LoaderVersion: "21.1.219", Mods: map[string]domain.LockedMod{
				"x": {Name: "X", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./x.jar", FileName: "x.jar"}},
			}}
			writeValidTestJar("x.jar")
			out, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(out).To(gomega.ContainSubstring(".zip"))
			_, err = os.Stat(out)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("BuildArtifact", func() {
		ginkgo.It("handles nil lock", func() {
			spec := &domain.PackSpec{PackName: "test", Mods: map[string]domain.ModSpec{"a": {Scope: "shared", Source: domain.ModSource{Type: "local"}}}}
			err := BuildArtifact(spec, nil, "1.21.1", "client")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("builds with valid lock", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jarPath := filepath.Join(dir, "a.jar")
			writeValidTestJar(jarPath)
			oldWd, getwdErr307 := os.Getwd()
			gomega.Expect(getwdErr307).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			defer func() { restoreServiceDir(oldWd) }()
			spec := &domain.PackSpec{PackName: "test", Mods: map[string]domain.ModSpec{"a": {Scope: "shared", Source: domain.ModSource{Type: "local", Path: jarPath}}}}
			lock := &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jarPath, FileName: "a.jar"}}}}
			err := BuildArtifact(spec, lock, "1.21.1", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("BuildClientServerBuild error path", func() {
		ginkgo.It("returns an error when the lock is missing", func() {
			dir := ginkgo.GinkgoT().TempDir()
			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21.0.0"},
			}
			wd, getwdErr324 := os.Getwd()
			gomega.Expect(getwdErr324).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			err := BuildClientServerBuild(spec, "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("BuildArtifactAndReturnPath", func() {
		ginkgo.It("returns an error when the spec is nil", func() {
			_, err := BuildArtifactAndReturnPath(nil, &domain.PackLock{}, "1.21.1", "client", false)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("returns a client zip path for a non-both target", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr341 := os.Getwd()
			gomega.Expect(getwdErr341).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21.0.0"},
			}
			// Use a local mod so resolveModJar can find it without a network call.
			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)
			lock := &domain.PackLock{
				MinecraftVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "21.0.0",
				Mods: map[string]domain.LockedMod{
					"local-mod": {Name: "local-mod", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}},
				},
			}
			path, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(path).To(gomega.ContainSubstring("client"))
		})
	})

	_ = ginkgo.Describe("BuildClientServerBuild happy path", func() {
		ginkgo.It("builds both client and server zips for a known lock with one mod", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr367 := os.Getwd()
			gomega.Expect(getwdErr367).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			// Write the lock file where the loader will look for it:
			// locks/dependencies/<mcVersion>-<loader>.json
			lockDir := filepath.Join(dir, "locks", "dependencies")
			gomega.Expect(os.MkdirAll(lockDir, 0o750)).To(gomega.Succeed())
			lock := domain.PackLock{
				MinecraftVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "21.0.0",
				Mods: map[string]domain.LockedMod{
					"local-mod": {Name: "local-mod", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}},
				},
			}
			data, ignoredErr399 := json.MarshalIndent(lock, "", "  ")
			gomega.Expect(ignoredErr399).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(lockDir, "1.21.1-neoforge.json"), data, 0o600)).To(gomega.Succeed())

			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21.0.0"},
			}
			gomega.Expect(BuildClientServerBuild(spec, "1.21.1")).To(gomega.Succeed())
		})
	})

	_ = ginkgo.Describe("BuildArtifactAndReturnPath both target", func() {
		ginkgo.It("builds both client and server for target=both", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr398 := os.Getwd()
			gomega.Expect(getwdErr398).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21.0.0"},
			}
			lock := &domain.PackLock{
				MinecraftVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "21.0.0",
				Mods: map[string]domain.LockedMod{
					"local-mod": {Name: "local-mod", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}},
				},
			}
			path, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "both", true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(path).To(gomega.ContainSubstring("both"))
		})
	})

	_ = ginkgo.Describe("buildOneArtifactWith error paths", func() {
		ginkgo.It("rejects an unsupported target", func() {
			// buildOneArtifactWith is unexported; call through BuildArtifactAndReturnPath
			// which uses it indirectly. The error surfaces as a build failure.
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr426 := os.Getwd()
			gomega.Expect(getwdErr426).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			spec := &domain.PackSpec{PackName: "p", LoaderName: []string{"neoforge:21.0.0"}}
			lock := &domain.PackLock{Mods: map[string]domain.LockedMod{}}
			_, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "wat", true)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("returns an error when no mods are configured for the target", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr438 := os.Getwd()
			gomega.Expect(getwdErr438).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			spec := &domain.PackSpec{PackName: "p", LoaderName: []string{"neoforge:21.0.0"}}
			lock := &domain.PackLock{Mods: map[string]domain.LockedMod{}}
			_, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", true)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("BuildArtifactWith nil checks", func() {
		ginkgo.It("returns an error when lock is nil", func() {
			err := BuildArtifactWith(&domain.PackSpec{PackName: "p", LoaderName: []string{"neoforge:21.0.0"}}, nil, "1.21.1", "client", true)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("returns an error when spec is nil", func() {
			err := BuildArtifactWith(nil, &domain.PackLock{Mods: map[string]domain.LockedMod{}}, "1.21.1", "client", true)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("buildOneArtifactWith all-mods-fail path", func() {
		ginkgo.It("returns an error when every mod fails to resolve", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr464 := os.Getwd()
			gomega.Expect(getwdErr464).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			// Lock has a mod, but the source file is missing -> resolveModJar
			// returns an error. With only this mod in the build, the dispatcher
			// will skip it and end up with an empty modFiles.
			lock := &domain.PackLock{
				MinecraftVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "21.0.0",
				Mods: map[string]domain.LockedMod{
					"missing": {Name: "missing", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "/no/such/file.jar", FileName: "file.jar"}},
				},
			}
			spec := &domain.PackSpec{PackName: "p", LoaderName: []string{"neoforge:21.0.0"}}
			_, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", true)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("buildOneArtifactWith mod-missing-from-lock path", func() {
		ginkgo.It("returns an error when a mod key is in the build but missing from the lock map", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr486 := os.Getwd()
			gomega.Expect(getwdErr486).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			// modsForTarget will pull keys from the *lock*, not the spec, so
			// this case is hard to reach directly. We instead rely on the
			// shared+server scope split: spec declares a server-only mod and
			// the client build only sees the shared one.
			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)
			lock := &domain.PackLock{
				MinecraftVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "21.0.0",
				Mods: map[string]domain.LockedMod{
					"server-only": {Name: "server-only", Scope: "server", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}},
				},
			}
			spec := &domain.PackSpec{PackName: "p", LoaderName: []string{"neoforge:21.0.0"}}
			// Client build pulls only shared+client, so the server-only mod is
			// not in the build set; but it is also the only one in the lock, so
			// the "no mods" branch fires.
			_, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "client", true)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("buildOneArtifactWith force=false and artifact-exists path", func() {
		ginkgo.It("returns an error when force is false and the artifact already exists", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr514 := os.Getwd()
			gomega.Expect(getwdErr514).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)
			lock := &domain.PackLock{
				MinecraftVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "21.0.0",
				Mods: map[string]domain.LockedMod{
					"local-mod": {Name: "local-mod", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}},
				},
			}
			spec := &domain.PackSpec{PackName: "p", LoaderName: []string{"neoforge:21.0.0"}}
			// First build with force=true to create the artifact.
			gomega.Expect(BuildArtifactWith(spec, lock, "1.21.1", "client", true)).To(gomega.Succeed())
			// Second build with force=false should fail because the file exists.
			gomega.Expect(BuildArtifactWith(spec, lock, "1.21.1", "client", false)).NotTo(gomega.Succeed())
		})
	})

	_ = ginkgo.Describe("BuildArtifactAndReturnPath both", func() {
		ginkgo.It("returns the both zip path after building client+server", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr537 := os.Getwd()
			gomega.Expect(getwdErr537).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}, Hash: "x"},
				},
			}
			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21"},
			}
			path, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "both", true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(path).To(gomega.ContainSubstring("both"))
		})
	})

	_ = ginkgo.Describe("ValidateBothBuildTargets", func() {
		ginkgo.It("suggests the available target for a client-only pack", func() {
			dir := ginkgo.GinkgoT().TempDir()
			clientJar := filepath.Join(dir, "client.jar")
			spec := &domain.PackSpec{Mods: map[string]domain.ModSpec{
				"client-mod": {Scope: domain.ScopeClient, Source: domain.ModSource{Type: "local", Path: clientJar}},
			}}
			lock := &domain.PackLock{Loader: "neoforge", Mods: map[string]domain.LockedMod{
				"client-mod": {Scope: domain.ScopeClient, Source: domain.LockedSource{Type: "local", Path: clientJar, FileName: "client.jar"}},
			}}
			err := ValidateBothBuildTargets(spec, lock, "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("no mods for target server"))
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("hint: use --target client"))
		})

		ginkgo.It("rejects a missing server jar before building either target", func() {
			dir := ginkgo.GinkgoT().TempDir()
			clientJar := filepath.Join(dir, "client.jar")
			serverJar := filepath.Join(dir, "missing-server.jar")
			writeValidTestJar(clientJar)
			spec := &domain.PackSpec{Mods: map[string]domain.ModSpec{
				"client-mod": {Scope: domain.ScopeClient, Source: domain.ModSource{Type: "local", Path: clientJar}},
				"server-mod": {Scope: domain.ScopeServer, Source: domain.ModSource{Type: "local", Path: serverJar}},
			}}
			lock := &domain.PackLock{Loader: "neoforge", Mods: map[string]domain.LockedMod{
				"client-mod": {Scope: domain.ScopeClient, Source: domain.LockedSource{Type: "local", Path: clientJar, FileName: "client.jar"}},
				"server-mod": {Scope: domain.ScopeServer, Source: domain.LockedSource{Type: "local", Path: serverJar, FileName: "missing-server.jar"}},
			}}
			err := ValidateBothBuildTargets(spec, lock, "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("prepare server mod"))
		})

		ginkgo.It("rejects duplicate server jar filenames before the client artifact", func() {
			dir := ginkgo.GinkgoT().TempDir()
			clientJar := filepath.Join(dir, "client.jar")
			writeValidTestJar(clientJar)
			mods := map[string]domain.LockedMod{
				"client-mod": {Scope: domain.ScopeClient, Source: domain.LockedSource{Type: "local", Path: clientJar, FileName: "client.jar"}},
			}
			specMods := map[string]domain.ModSpec{
				"client-mod": {Scope: domain.ScopeClient, Source: domain.ModSource{Type: "local", Path: clientJar}},
			}
			for _, key := range []string{"server-a", "server-b"} {
				modDir := filepath.Join(dir, key)
				gomega.Expect(os.MkdirAll(modDir, 0o750)).To(gomega.Succeed())
				jar := filepath.Join(modDir, "same.jar")
				writeValidTestJar(jar)
				mods[key] = domain.LockedMod{Scope: domain.ScopeServer, Source: domain.LockedSource{Type: "local", Path: jar, FileName: "same.jar"}}
				specMods[key] = domain.ModSpec{Scope: domain.ScopeServer, Source: domain.ModSource{Type: "local", Path: jar}}
			}
			err := ValidateBothBuildTargets(&domain.PackSpec{Mods: specMods}, &domain.PackLock{Loader: "neoforge", Mods: mods}, "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("duplicate mod jar filename"))
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("server-a"))
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("server-b"))
		})

		ginkgo.It("leaves neither ZIP when a server class exceeds the entry limit", func() {
			dir := ginkgo.GinkgoT().TempDir()
			ginkgo.GinkgoT().Chdir(dir)
			writeValidTestJar("client.jar")
			makeJarWithRawHeader("server.jar", []*zip.FileHeader{
				{Name: "Large.class", UncompressedSize64: 129 << 20},
			})
			spec := &domain.PackSpec{PackName: "pack", PackVersion: "1.0.0", Mods: make(map[string]domain.ModSpec)}
			lock := &domain.PackLock{Loader: serviceNeoForge, LoaderVersion: testNeoForgeVer, Mods: make(map[string]domain.LockedMod)}
			for _, scope := range []string{domain.ScopeClient, domain.ScopeServer} {
				name := scope + ".jar"
				spec.Mods[scope] = domain.ModSpec{Scope: scope, Source: domain.ModSource{Type: domain.SourceLocal, Path: name}}
				lock.Mods[scope] = domain.LockedMod{Scope: scope, Source: domain.LockedSource{Type: domain.SourceLocal, Path: name, FileName: name}}
			}
			err := BuildArtifact(spec, lock, testMCVersion, domain.TargetBoth)
			gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("archive scan limit exceeded")))
			gomega.Expect("releases").NotTo(gomega.BeADirectory())
		})

		ginkgo.It("rejects an unreadable server jar before the client artifact", func() {
			dir := ginkgo.GinkgoT().TempDir()
			clientJar := filepath.Join(dir, "client.jar")
			serverJar := filepath.Join(dir, "broken.jar")
			writeValidTestJar(clientJar)
			gomega.Expect(os.WriteFile(serverJar, []byte("not a zip"), 0o600)).To(gomega.Succeed())
			spec := &domain.PackSpec{Mods: map[string]domain.ModSpec{
				"client-mod": {Scope: domain.ScopeClient, Source: domain.ModSource{Type: "local", Path: clientJar}},
				"server-mod": {Scope: domain.ScopeServer, Source: domain.ModSource{Type: "local", Path: serverJar}},
			}}
			lock := &domain.PackLock{Loader: "neoforge", Mods: map[string]domain.LockedMod{
				"client-mod": {Scope: domain.ScopeClient, Source: domain.LockedSource{Type: "local", Path: clientJar, FileName: "client.jar"}},
				"server-mod": {Scope: domain.ScopeServer, Source: domain.LockedSource{Type: "local", Path: serverJar, FileName: "broken.jar"}},
			}}
			err := ValidateBothBuildTargets(spec, lock, "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("validate server target"))
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("unreadable jars"))
		})

		ginkgo.It("rejects nil spec or lock", func() {
			gomega.Expect(ValidateBothBuildTargets(nil, &domain.PackLock{}, "1.21.1")).To(gomega.MatchError(errSpecIsNil))
			gomega.Expect(ValidateBothBuildTargets(&domain.PackSpec{}, nil, "1.21.1")).To(gomega.MatchError(errLockIsNil))
		})
	})

	_ = ginkgo.Describe("BuildArtifactWith incomplete mod resolution", func() {
		ginkgo.It("rejects a lock that does not cover every spec mod", func() {
			spec := &domain.PackSpec{Mods: map[string]domain.ModSpec{
				"present": {},
				"missing": {},
			}}
			lock := &domain.PackLock{MinecraftVersion: "1.21.1", Loader: "neoforge", Mods: map[string]domain.LockedMod{
				"present": {},
			}}
			err := ValidateBuildLock(spec, lock, "client")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("missing"))
		})

		ginkgo.It("rejects a missing dependency lock", func() {
			spec := &domain.PackSpec{Mods: map[string]domain.ModSpec{"shared": {}}}
			gomega.Expect(ValidateBuildLock(spec, nil, "client")).NotTo(gomega.Succeed())
		})

		ginkgo.It("skips mods outside the selected build target", func() {
			lock := &domain.PackLock{Loader: "neoforge", Mods: map[string]domain.LockedMod{}}
			serverSpec := &domain.PackSpec{Mods: map[string]domain.ModSpec{
				"server-only": {Scope: domain.ScopeServer},
			}}
			clientSpec := &domain.PackSpec{Mods: map[string]domain.ModSpec{
				"client-only": {Scope: domain.ScopeClient},
			}}
			gomega.Expect(ValidateBuildLock(serverSpec, lock, "client")).To(gomega.Succeed())
			gomega.Expect(ValidateBuildLock(clientSpec, lock, "server")).To(gomega.Succeed())
		})

		ginkgo.It("only requires lock entries for the selected loader", func() {
			spec := &domain.PackSpec{Mods: map[string]domain.ModSpec{
				"fabric-only":   {Loader: []string{"fabric"}},
				"neoforge-only": {Loader: []string{"neoforge"}},
			}}
			lock := &domain.PackLock{MinecraftVersion: "1.21.1", Loader: "neoforge", Mods: map[string]domain.LockedMod{}}
			err := ValidateBuildLock(spec, lock, "client")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("neoforge-only"))
			gomega.Expect(err.Error()).NotTo(gomega.ContainSubstring("fabric-only"))
			lock.Mods["neoforge-only"] = domain.LockedMod{}
			gomega.Expect(ValidateBuildLock(spec, lock, "client")).To(gomega.Succeed())
		})

		ginkgo.It("aborts when one mod has a missing jar", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr576 := os.Getwd()
			gomega.Expect(getwdErr576).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "real.jar")
			writeValidTestJar(jar)

			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"good": {Name: "Good", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "real.jar"}, Hash: "x"},
					"bad":  {Name: "Bad", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "/no/such.jar", FileName: "missing.jar"}},
				},
			}
			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21"},
				Mods: map[string]domain.ModSpec{
					"good": {Name: "Good", Scope: "shared", Source: domain.ModSource{Type: "local", Path: jar}},
					"bad":  {Name: "Bad", Scope: "shared", Source: domain.ModSource{Type: "local", Path: "/no/such.jar"}},
				},
			}
			// A build must not produce a partial artifact.
			err := BuildArtifactWith(spec, lock, "1.21.1", "client", true)
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("resolve mod bad"))
		})
	})

	_ = ginkgo.Describe("BuildArtifactAndReturnPath both error paths", func() {
		ginkgo.It("returns the both zip path when target=both succeeds", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr608 := os.Getwd()
			gomega.Expect(getwdErr608).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}, Hash: "x"},
				},
			}
			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21"},
			}
			path, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "both", true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(path).To(gomega.ContainSubstring("both"))
		})

		ginkgo.It("errors when target=both has client build failure", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr632 := os.Getwd()
			gomega.Expect(getwdErr632).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			// Empty lock so buildOneArtifactWith will fail with "no mods".
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{},
			}
			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21"},
			}
			_, err := BuildArtifactAndReturnPath(spec, lock, "1.21.1", "both", true)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("BuildClientServerBuild with client/server failure", func() {
		ginkgo.It("returns error when client build fails", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr653 := os.Getwd()
			gomega.Expect(getwdErr653).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			// Create a lock file but with no mods so BuildArtifact will fail.
			lockDir := filepath.Join(dir, "locks", "dependencies")
			gomega.Expect(os.MkdirAll(lockDir, 0o750)).To(gomega.Succeed())
			lock := domain.PackLock{
				MinecraftVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "21.0.0",
				Mods: map[string]domain.LockedMod{},
			}
			data, ignoredErr690 := json.MarshalIndent(lock, "", "  ")
			gomega.Expect(ignoredErr690).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(lockDir, "1.21.1-neoforge.json"), data, 0o600)).To(gomega.Succeed())

			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21.0.0"},
			}
			err := BuildClientServerBuild(spec, "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("client"))
		})
	})

	_ = ginkgo.Describe("BuildArtifactWith with target=both", func() {
		ginkgo.It("BuildArtifactWith with target=both produces both zips", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr680 := os.Getwd()
			gomega.Expect(getwdErr680).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}, Hash: "x"},
				},
			}
			spec := &domain.PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:21"},
			}
			gomega.Expect(BuildArtifactWith(spec, lock, "1.21.1", "both", true)).To(gomega.Succeed())
		})
	})
)
