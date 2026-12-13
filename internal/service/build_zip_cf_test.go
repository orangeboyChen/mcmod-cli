// File: internal/service/build_zip_cf_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/service/build_zip_cf.go (CurseForge modpack layout writer).

package service

import (
	"archive/zip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

const cfLocalModKey = "local"

var _ = ginkgo.Describe("buildCurseForgeManifest", func() {
	ginkgo.It("filters to shared+client curseforge mods with modId/fileId and sorts by projectID", func() {
		spec := &domain.PackSpec{
			PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1",
			Author: "tester", LoaderName: []string{"neoforge:1.0"},
		}
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 200, FileID: 11, FileName: "a.jar"}},
				"b": {Name: "B", Scope: "client", Source: domain.LockedSource{Type: "curseforge", ModID: 100, FileID: 22, FileName: "b.jar"}},
				"c": {Name: "C", Scope: "server", Source: domain.LockedSource{Type: "curseforge", ModID: 300, FileID: 33, FileName: "c.jar"}},
				"d": {Name: "D", Scope: "shared", Source: domain.LockedSource{Type: "github-release", Repo: "o/r", Tag: "v1", AssetName: "d.jar"}},
				"e": {Name: "E", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 0, FileID: 0, FileName: "e.jar"}},
			},
		}
		bc := &buildContext{Spec: spec, Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0"}
		m, refs, skipped := bc.buildCurseForgeManifest()
		gomega.Expect(m.Name).To(gomega.Equal("p"))
		gomega.Expect(m.Version).To(gomega.Equal("0.1.0"))
		gomega.Expect(m.Author).To(gomega.Equal("tester"))
		gomega.Expect(m.Minecraft.Version).To(gomega.Equal("1.21.1"))
		gomega.Expect(m.Minecraft.ModLoaders).To(gomega.HaveLen(1))
		gomega.Expect(m.Minecraft.ModLoaders[0].ID).To(gomega.Equal("neoforge-1.0"))
		gomega.Expect(m.Minecraft.ModLoaders[0].Primary).To(gomega.BeTrue())
		gomega.Expect(m.Overrides).To(gomega.Equal("overrides"))
		gomega.Expect(m.ManifestType).To(gomega.Equal("minecraftModpack"))
		gomega.Expect(m.ManifestVersion).To(gomega.Equal(1))
		gomega.Expect(m.Files).To(gomega.HaveLen(2))
		// Sorted by projectID asc.
		gomega.Expect(m.Files[0].ProjectID).To(gomega.Equal(100))
		gomega.Expect(m.Files[1].ProjectID).To(gomega.Equal(200))
		gomega.Expect(refs).To(gomega.HaveLen(2))
		// "c" is server-scope and silently omitted (CF publishes client only).
		// "d" and "e" are reported as skipped because they are non-cf or
		// modid-less.
		gomega.Expect(skipped).To(gomega.ConsistOf("d", "e"))
	})

	ginkgo.It("uses '0' suffix for loader id when loader version is empty", func() {
		bc := &buildContext{
			Spec:      &domain.PackSpec{PackName: "p", PackVersion: "0.1.0"},
			Lock:      &domain.PackLock{Mods: map[string]domain.LockedMod{}},
			McVersion: "1.21.1", Loader: "fabric", LoaderVersion: "",
		}
		m, _, _ := bc.buildCurseForgeManifest()
		gomega.Expect(m.Minecraft.ModLoaders[0].ID).To(gomega.Equal("fabric-0"))
	})
})

var _ = ginkgo.Describe("renderCurseForgeModlistHTML", func() {
	ginkgo.It("escapes mod names and links by projectID", func() {
		m := curseforgeManifest{
			Name: "pack", Version: "1.2.3", Author: "a <b>",
			Minecraft: curseforgeMinecraft{Version: "1.21.1", ModLoaders: []curseforgeModLoaderID{{ID: "neoforge-1.0", Primary: true}}},
		}
		refs := []manifestModRef{
			{Key: "k1", Name: "Foo & <Bar>", Version: "1.0", ProjectID: 42},
			{Key: "k2", Name: "", Version: "", ProjectID: 7},
		}
		html := renderCurseForgeModlistHTML(m, refs)
		gomega.Expect(html).To(gomega.ContainSubstring("Foo &amp; &lt;Bar&gt;"))
		gomega.Expect(html).To(gomega.ContainSubstring("a &lt;b&gt;"))
		gomega.Expect(html).To(gomega.ContainSubstring("https://www.curseforge.com/minecraft/mc-mods/42"))
		gomega.Expect(html).To(gomega.ContainSubstring("https://www.curseforge.com/minecraft/mc-mods/7"))
		// Empty name falls back to key.
		gomega.Expect(html).To(gomega.ContainSubstring("k2"))
		// Empty version renders as "?".
		gomega.Expect(html).To(gomega.ContainSubstring("Foo &amp; &lt;Bar&gt;</a> (1.0)"))
		gomega.Expect(html).To(gomega.ContainSubstring("k2</a> (?)"))
	})
})

var _ = ginkgo.Describe("BuildArtifactCF end-to-end", func() {
	ginkgo.It("writes only manifest, modlist, and overrides for CurseForge mods", func() {
		dir := ginkgo.GinkgoT().TempDir()
		wd, getwdErr100 := os.Getwd()
		gomega.Expect(getwdErr100).To(gomega.Succeed())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { restoreCFTestDir(wd) })

		for _, item := range []struct{ modID, fileID string }{{"100", "1001"}, {"200", "2002"}, {"300", "3003"}} {
			cacheDir := filepath.Join(".mcmod", "cache", "curseforge", item.modID, item.fileID)
			gomega.Expect(os.MkdirAll(cacheDir, 0o755)).To(gomega.Succeed())
			writeValidTestJar(filepath.Join(cacheDir, "a.jar"))
		}

		spec := &domain.PackSpec{
			PackName: "p", ServerPackName: "p-server", PackVersion: "0.4.0",
			MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge:1.0"}, Author: "a",
		}
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"shared-mod": {Name: "Shared", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 100, FileID: 1001, FileName: "a.jar"}},
				"client-mod": {Name: "Client", Scope: "client", Source: domain.LockedSource{Type: "curseforge", ModID: 200, FileID: 2002, FileName: "a.jar"}},
				"server-mod": {Name: "Server", Scope: "server", Source: domain.LockedSource{Type: "curseforge", ModID: 300, FileID: 3003, FileName: "a.jar"}},
			},
		}
		out, err := BuildArtifactCF(spec, lock, "1.21.1", true)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(out).To(gomega.ContainSubstring("releases"))
		gomega.Expect(out).To(gomega.HaveSuffix("-cf.zip"))

		r, err := zip.OpenReader(out)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		ginkgo.DeferCleanup(func() { gomega.Expect(r.Close()).To(gomega.Succeed()) })

		// Top-level entries: manifest.json, modlist.html, overrides/...
		names := map[string]bool{}
		for _, f := range r.File {
			names[f.Name] = true
		}
		gomega.Expect(names).To(gomega.HaveKey("manifest.json"))
		gomega.Expect(names).To(gomega.HaveKey("modlist.html"))
		gomega.Expect(names).NotTo(gomega.HaveKey("overrides/mods/github-mod/a.jar"))
		gomega.Expect(names).NotTo(gomega.HaveKey("mods/a.jar"))
		// Server-scope mod is omitted from the manifest.
		manifestBytes := readZipEntry(r, "manifest.json")
		var m curseforgeManifest
		gomega.Expect(json.Unmarshal(manifestBytes, &m)).To(gomega.Succeed())
		gomega.Expect(m.Files).To(gomega.HaveLen(2))
		ids := []int{m.Files[0].ProjectID, m.Files[1].ProjectID}
		gomega.Expect(ids).To(gomega.ConsistOf(100, 200))

		// modlist.html lists the client and shared CurseForge mods.
		htmlBytes := readZipEntry(r, "modlist.html")
		html := string(htmlBytes)
		gomega.Expect(html).To(gomega.ContainSubstring("<!DOCTYPE html>"))
		gomega.Expect(html).To(gomega.ContainSubstring("Shared"))
		gomega.Expect(html).To(gomega.ContainSubstring("Client"))
		gomega.Expect(html).NotTo(gomega.ContainSubstring("Server"))
	})

	ginkgo.It("rejects a mixed-source pack before writing an artifact", func() {
		dir := ginkgo.GinkgoT().TempDir()
		wd, err := os.Getwd()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { restoreCFTestDir(wd) })
		spec := &domain.PackSpec{PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge:1.0"}}
		lock := &domain.PackLock{Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{
			"cf":          {Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 1, FileID: 2, FileName: "cf.jar"}},
			cfLocalModKey: {Scope: "client", Source: domain.LockedSource{Type: domain.SourceLocal, Path: "local.jar"}},
		}}
		out, err := BuildArtifactCF(spec, lock, "1.21.1", true)
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("client mod(s) cannot be represented in manifest: local")))
		gomega.Expect(out).To(gomega.BeEmpty())
		gomega.Expect(filepath.Join("releases", "v0.1.0", "p-1.21.1-neoforge-1.0-cf.zip")).NotTo(gomega.BeAnExistingFile())
	})

	ginkgo.It("rejects a fresh build when the target zip already exists and force is false", func() {
		dir := ginkgo.GinkgoT().TempDir()
		spec := &domain.PackSpec{PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge:1.0"}}
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 1, FileID: 2, FileName: "a.jar"}},
			},
		}
		wd, getwdErr183 := os.Getwd()
		gomega.Expect(getwdErr183).To(gomega.Succeed())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { restoreCFTestDir(wd) })
		cacheDir := filepath.Join(".mcmod", "cache", "curseforge", "1", "2")
		gomega.Expect(os.MkdirAll(cacheDir, 0o755)).To(gomega.Succeed())
		writeValidTestJar(filepath.Join(cacheDir, "a.jar"))

		_, err := BuildArtifactCF(spec, lock, "1.21.1", true)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		// Second run without force should fail.
		_, err = BuildArtifactCF(spec, lock, "1.21.1", false)
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("already exists"))
	})

	ginkgo.It("errors when no curseforge-sourced mods are present in the lock", func() {
		dir := ginkgo.GinkgoT().TempDir()
		jar := filepath.Join(dir, "a.jar")
		writeValidTestJar(jar)
		spec := &domain.PackSpec{PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge:1.0"}}
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"gh": {Name: "GH", Scope: "shared", Source: domain.LockedSource{Type: "github-release", Repo: "o/r", Tag: "v1", AssetName: "a.jar"}},
			},
		}
		wd, getwdErr209 := os.Getwd()
		gomega.Expect(getwdErr209).To(gomega.Succeed())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { restoreCFTestDir(wd) })
		cacheDir := filepath.Join(".mcmod", "cache", "curseforge", "1", "2")
		gomega.Expect(os.MkdirAll(cacheDir, 0o755)).To(gomega.Succeed())
		writeValidTestJar(filepath.Join(cacheDir, "a.jar"))

		_, err := BuildArtifactCF(spec, lock, "1.21.1", true)
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("no curseforge-sourced mods in lock"))
	})

	ginkgo.It("returns an error for a nil spec or nil lock", func() {
		_, err := BuildArtifactCF(nil, &domain.PackLock{Mods: map[string]domain.LockedMod{}}, "1.21.1", true)
		gomega.Expect(err).To(gomega.HaveOccurred())
		_, err = BuildArtifactCF(&domain.PackSpec{}, nil, "1.21.1", true)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

// readZipEntry fetches the bytes of an entry from an open zip reader.
func readZipEntry(r *zip.ReadCloser, name string) []byte {
	for _, f := range r.File {
		if f.Name == name {
			rc, err := f.Open()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, err := io.ReadAll(rc)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(rc.Close()).To(gomega.Succeed())
			return data
		}
	}
	ginkgo.Fail("entry not found: " + name)
	return nil
}

var _ = ginkgo.Describe("BuildArtifactCF overrides", func() {
	ginkgo.It("copies project-root config/ and resourcepacks/ into overrides/", func() {
		dir := ginkgo.GinkgoT().TempDir()
		wd, getwdErr248 := os.Getwd()
		gomega.Expect(getwdErr248).To(gomega.Succeed())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { restoreCFTestDir(wd) })

		gomega.Expect(os.MkdirAll("config", 0o755)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile("config/common.cfg", []byte("cfg"), 0o644)).To(gomega.Succeed())
		gomega.Expect(os.MkdirAll("resourcepacks", 0o755)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile("resourcepacks/pack.zip", []byte("rp"), 0o644)).To(gomega.Succeed())
		cacheDir := filepath.Join(".mcmod", "cache", "curseforge", "1", "2")
		gomega.Expect(os.MkdirAll(cacheDir, 0o755)).To(gomega.Succeed())
		writeValidTestJar(filepath.Join(cacheDir, "a.jar"))

		spec := &domain.PackSpec{PackName: "p", PackVersion: "0.1.0", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge:1.0"}}
		lock := &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 1, FileID: 2, FileName: "a.jar"}},
			},
		}
		out, err := BuildArtifactCF(spec, lock, "1.21.1", true)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())

		r, err := zip.OpenReader(out)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		ginkgo.DeferCleanup(func() { gomega.Expect(r.Close()).To(gomega.Succeed()) })
		names := map[string]bool{}
		for _, f := range r.File {
			names[f.Name] = true
		}
		gomega.Expect(names).To(gomega.HaveKey("overrides/config/common.cfg"))
		gomega.Expect(names).To(gomega.HaveKey("overrides/resourcepacks/pack.zip"))
	})
})

var _ = ginkgo.Describe("sortedLockKeys", func() {
	ginkgo.It("returns keys in alphabetical order regardless of map iteration order", func() {
		mods := map[string]domain.LockedMod{
			"zeta":  {},
			"alpha": {},
			"mu":    {},
		}
		keys := sortedLockKeys(mods)
		gomega.Expect(strings.Join(keys, ",")).To(gomega.Equal("alpha,mu,zeta"))
	})
})

// restoreCFTestDir restores the prior directory, or the package directory when
// a different test already removed its temporary working directory.
func restoreCFTestDir(wd string) {
	const callerSkip = 0
	if err := os.Chdir(wd); err == nil {
		return
	}
	_, sourceFile, _, ok := runtime.Caller(callerSkip)
	gomega.Expect(ok).To(gomega.BeTrue())
	gomega.Expect(os.Chdir(filepath.Dir(sourceFile))).To(gomega.Succeed())
}
