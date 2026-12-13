// File: internal/service/build_jar_test.go
// Created: 2026-06-20
// Description: Ginkgo tests for internal/service/build_jar.go (jar resolution and cache population).

package service

import (
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/cache"
	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var _ = ginkgo.Describe("Service resolveModJar", func() {
	ginkgo.It("resolves local mod by spec path", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr21 := os.Getwd()
		gomega.Expect(getwdErr21).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(dir, "local.jar"), []byte("data"), 0o600)).To(gomega.Succeed())
		spec := &domain.PackSpec{
			PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1",
			LoaderName: []string{"neoforge:1.0"},
			Mods: map[string]domain.ModSpec{
				"a": {Source: domain.ModSource{Type: "local", Path: "./local.jar"}},
			},
		}
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "local", FileName: "local.jar"}},
			},
		}
		bc := &buildContext{Spec: spec, Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		p, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(p).To(gomega.ContainSubstring("local.jar"))
	})

	ginkgo.It("resolves local mod by cache fallback when path empty", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr46 := os.Getwd()
		gomega.Expect(getwdErr46).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(os.MkdirAll(filepath.Join(dir, ".mcmod", "cache", "local"), 0o755)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(dir, ".mcmod", "cache", "local", "fb.jar"), []byte("data"), 0o600)).To(gomega.Succeed())
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "local", FileName: "fb.jar"}},
			},
		}
		bc := &buildContext{Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		p, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(p).To(gomega.ContainSubstring("fb.jar"))
	})

	ginkgo.It("resolves local mod via project root fallback", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr65 := os.Getwd()
		gomega.Expect(getwdErr65).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(dir, "root.jar"), []byte("data"), 0o600)).To(gomega.Succeed())
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "local", FileName: "root.jar"}},
			},
		}
		bc := &buildContext{Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		p, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(p).To(gomega.ContainSubstring("root.jar"))
	})

	ginkgo.It("local with missing path and missing file errors", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr83 := os.Getwd()
		gomega.Expect(getwdErr83).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "local", FileName: "missing.jar"}},
			},
		}
		bc := &buildContext{Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		_, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("resolves local mod path with {mcVersion}/{loader} placeholders", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr99 := os.Getwd()
		gomega.Expect(getwdErr99).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(dir, "1.21.1-neoforge.jar"), []byte("data"), 0o600)).To(gomega.Succeed())
		spec := &domain.PackSpec{
			PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1",
			LoaderName: []string{"neoforge:1.0"},
			Mods: map[string]domain.ModSpec{
				"a": {Source: domain.ModSource{Type: "local", Path: "./{mcVersion}-{loader}.jar"}},
			},
		}
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "local", FileName: "1.21.1-neoforge.jar"}},
			},
		}
		bc := &buildContext{Spec: spec, Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		p, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(p).To(gomega.ContainSubstring("1.21.1-neoforge.jar"))
	})

	ginkgo.It("curseforge source missing modId errors", func() {
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "curseforge"}},
			},
		}
		bc := &buildContext{Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		_, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("curseforge source with cache hit resolves path", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr136 := os.Getwd()
		gomega.Expect(getwdErr136).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(os.MkdirAll(filepath.Join(dir, ".mcmod", "cache", "curseforge", "123", "456"), 0o755)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(dir, ".mcmod", "cache", "curseforge", "123", "456", "mod.jar"), []byte("data"), 0o600)).To(gomega.Succeed())
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "curseforge", ModID: 123, FileID: 456, FileName: "mod.jar"}},
			},
		}
		bc := &buildContext{Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		p, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(p).To(gomega.ContainSubstring("mod.jar"))
	})

	ginkgo.It("github-release source missing fields errors", func() {
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "github-release"}},
			},
		}
		bc := &buildContext{Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		_, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("github-release source with cache hit resolves path", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr167 := os.Getwd()
		gomega.Expect(getwdErr167).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(os.MkdirAll(filepath.Join(dir, ".mcmod", "cache", "github-release", "o", "r", "v1"), 0o755)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(dir, ".mcmod", "cache", "github-release", "o", "r", "v1", "asset.jar"), []byte("data"), 0o600)).To(gomega.Succeed())
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "github-release", Repo: "o/r", Tag: "v1", AssetName: "asset.jar"}},
			},
		}
		bc := &buildContext{Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		p, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(p).To(gomega.ContainSubstring("asset.jar"))
	})

	ginkgo.It("unsupported source type errors", func() {
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Source: domain.LockedSource{Type: "wat"}},
			},
		}
		bc := &buildContext{Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
		_, err := bc.resolveModJar("a", lock.Mods["a"])
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

var _ = ginkgo.Describe("Service build_service modsForTarget", func() {
	ginkgo.It("splits shared/client/server scopes", func() {
		bc := &buildContext{
			Lock: &domain.PackLock{Mods: map[string]domain.LockedMod{
				"s":  {Scope: "shared"},
				"c":  {Scope: "client"},
				"sv": {Scope: "server"},
				"x":  {Scope: ""},
			}},
		}
		client := bc.modsForTarget("client")
		gomega.Expect(client).To(gomega.ContainElement("s"))
		gomega.Expect(client).To(gomega.ContainElement("c"))
		gomega.Expect(client).To(gomega.ContainElement("x"))
		gomega.Expect(client).NotTo(gomega.ContainElement("sv"))
		server := bc.modsForTarget("server")
		gomega.Expect(server).To(gomega.ContainElement("s"))
		gomega.Expect(server).To(gomega.ContainElement("sv"))
		gomega.Expect(server).To(gomega.ContainElement("x"))
		gomega.Expect(server).NotTo(gomega.ContainElement("c"))
	})
})

var _ = ginkgo.Describe("populateCache", func() {
	ginkgo.It("is a no-op for local sources (no network call)", func() {
		dir := ginkgo.GinkgoT().TempDir()
		wd, getwdErr223 := os.Getwd()
		gomega.Expect(getwdErr223).To(gomega.Succeed())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

		bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
		jar := filepath.Join(dir, "mod.jar")
		gomega.Expect(os.WriteFile(jar, []byte("x"), 0o644)).To(gomega.Succeed())

		src := &domain.LockedSource{Type: "local", Path: jar, FileName: "mod.jar"}
		gomega.Expect(bc.populateCache("local-mod", src)).To(gomega.Succeed())
	})

	ginkgo.It("finds a previously downloaded jar in the URL cache", func() {
		dir := ginkgo.GinkgoT().TempDir()
		address := "https://example.org/mod.jar?version=1"
		cachePath := filepath.Join(dir, cache.URLPath(address, "mod.jar"))
		gomega.Expect(os.MkdirAll(filepath.Dir(cachePath), 0o750)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(cachePath, []byte("jar"), 0o600)).To(gomega.Succeed())
		context := &buildContext{RootDir: dir}
		resolved, err := context.resolveModJar("mod", domain.LockedMod{Source: domain.LockedSource{Type: domain.SourceURL, URL: address, FileName: "mod.jar"}})
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(resolved).To(gomega.Equal(cachePath))
	})
})

var _ = ginkgo.Describe("resolveModJar local error paths", func() {
	ginkgo.It("returns an error for a local mod with no path", func() {
		dir := ginkgo.GinkgoT().TempDir()
		bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
		_, err := bc.resolveModJar("a", domain.LockedMod{Source: domain.LockedSource{Type: "local", FileName: "a.jar"}})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("returns an error when the local file is missing", func() {
		dir := ginkgo.GinkgoT().TempDir()
		bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
		_, err := bc.resolveModJar("a", domain.LockedMod{Source: domain.LockedSource{Type: "local", Path: "/no/such/m.jar", FileName: "m.jar"}})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("returns an error for a curseforge source missing modId/fileId/fileName", func() {
		dir := ginkgo.GinkgoT().TempDir()
		bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
		_, err := bc.resolveModJar("a", domain.LockedMod{Source: domain.LockedSource{Type: "curseforge"}})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

var _ = ginkgo.Describe("populateCache non-local error path", func() {
	ginkgo.It("returns an error for a remote source that cannot be downloaded", func() {
		dir := ginkgo.GinkgoT().TempDir()
		wd, getwdErr274 := os.Getwd()
		gomega.Expect(getwdErr274).To(gomega.Succeed())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

		bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
		// URL pointing at an unresolvable host; populateCache will call
		// downloader.Download which will fail to reach it.
		src := &domain.LockedSource{Type: "github-release", URL: "https://127.0.0.1:1/x.jar", FileName: "x.jar", Repo: "o/r", Tag: "v1", AssetName: "x.jar"}
		err := bc.populateCache("github-mod", src)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})
