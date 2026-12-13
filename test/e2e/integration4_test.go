// File: test/e2e/integration4_test.go
// Created: 2026-12-09
// Description: End-to-end build tests that inspect the produced zip
// artifacts in detail — file contents, scope separation, and override
// directories.

package test

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

// setupBuildableProject creates a project with packspec + lock + jars +
// overrides in dir. Returns the path to the dir.
func setupBuildableProject(d string) {
	mcVersion := "1.21.1"
	loader := "neoforge"
	loaderVersion := "21.1.219"
	gomega.Expect(os.MkdirAll(filepath.Join(d, "mods"), 0o750)).To(gomega.Succeed())
	gomega.Expect(os.MkdirAll(filepath.Join(d, "config"), 0o750)).To(gomega.Succeed())
	gomega.Expect(os.MkdirAll(filepath.Join(d, "defaultconfigs"), 0o750)).To(gomega.Succeed())
	gomega.Expect(os.MkdirAll(filepath.Join(d, "resourcepacks"), 0o750)).To(gomega.Succeed())
	for _, name := range []string{"shared.jar", "client.jar", "server.jar"} {
		var buf bytes.Buffer
		w := zip.NewWriter(&buf)
		e, ioErr32 := w.Create("META-INF/test.txt")
		gomega.Expect(ioErr32).To(gomega.Succeed())
		_, ioErr33 := e.Write([]byte("test"))
		gomega.Expect(ioErr33).To(gomega.Succeed())
		gomega.Expect(w.Close()).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(d, "mods", name), buf.Bytes(), 0o600)).To(gomega.Succeed())
	}
	gomega.Expect(os.WriteFile(filepath.Join(d, "config", "common.cfg"), []byte("cfg"), 0o600)).To(gomega.Succeed())
	gomega.Expect(os.WriteFile(filepath.Join(d, "defaultconfigs", "default.toml"), []byte("d"), 0o600)).To(gomega.Succeed())
	gomega.Expect(os.WriteFile(filepath.Join(d, "resourcepacks", "rp.zip"), []byte("rp"), 0o600)).To(gomega.Succeed())
	gomega.Expect(os.WriteFile(filepath.Join(d, "server.properties"), []byte("server-port=25565"), 0o600)).To(gomega.Succeed())
	gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
		"packName": "buildtest", "serverPackName": "buildtest-server",
		"packVersion": "1.5.0",
		"minecraftVersion": "`+"1.21.1"+`",
		"loaderName": ["`+loader+`:`+loaderVersion+`"],
		"mods": {
			"shared-mod": {"scope": "shared", "source": {"type": "local", "path": "./mods/shared.jar"}},
			"client-mod": {"scope": "client", "source": {"type": "local", "path": "./mods/client.jar"}},
			"server-mod": {"scope": "server", "source": {"type": "local", "path": "./mods/server.jar"}}
		}
	}`), 0o600)).To(gomega.Succeed())
	lock := &domain.PackLock{
		Loader: loader, LoaderVersion: loaderVersion,
		MinecraftVersion: mcVersion,
		Mods: map[string]domain.LockedMod{
			"shared-mod": {Name: "Shared", Scope: "shared", Version: "1.0",
				Source: domain.LockedSource{Type: "local", Path: "./mods/shared.jar", FileName: "shared.jar"}},
			"client-mod": {Name: "Client", Scope: "client", Version: "1.0",
				Source: domain.LockedSource{Type: "local", Path: "./mods/client.jar", FileName: "client.jar"}},
			"server-mod": {Name: "Server", Scope: "server", Version: "1.0",
				Source: domain.LockedSource{Type: "local", Path: "./mods/server.jar", FileName: "server.jar"}},
		},
	}
	writeLockFile(d, mcVersion, loader, lock)
}

// setupCfBuildableProject writes a minimal spec/lock whose mods are all
// curseforge-sourced with modId/fileId set, so `mcmod build --build-type cf`
// has at least one eligible mod to emit in the manifest. Jars are staged in
// the expected .mcmod/cache/curseforge/<modId>/<fileId>/<fileName> tree so
// resolveModJar does not try to download.
func setupCfBuildableProject(d, mcVersion, loader, loaderVersion string) {
	gomega.Expect(os.MkdirAll(filepath.Join(d, "config"), 0o750)).To(gomega.Succeed())
	gomega.Expect(os.WriteFile(filepath.Join(d, "config", "common.cfg"), []byte("cfg"), 0o600)).To(gomega.Succeed())
	gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
		"packName": "buildtest", "packVersion": "1.5.0",
		"minecraftVersion": "`+"1.21.1"+`",
		"loaderName": ["`+loader+`:`+loaderVersion+`"],
		"mods": {
			"cf-mod": {"scope": "shared", "source": {"type": "curseforge", "modId": 111, "fileId": 222}}
		}
	}`), 0o600)).To(gomega.Succeed())
	// Stage the cached jar.
	cached := filepath.Join(d, ".mcmod", "cache", "curseforge", "111", "222", "cf-mod.jar")
	gomega.Expect(os.MkdirAll(filepath.Dir(cached), 0o750)).To(gomega.Succeed())
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	e, ioErr88 := w.Create("META-INF/test.txt")
	gomega.Expect(ioErr88).To(gomega.Succeed())
	_, ioErr89 := e.Write([]byte("test"))
	gomega.Expect(ioErr89).To(gomega.Succeed())
	gomega.Expect(w.Close()).To(gomega.Succeed())
	gomega.Expect(os.WriteFile(cached, buf.Bytes(), 0o600)).To(gomega.Succeed())
	lock := &domain.PackLock{
		Loader: loader, LoaderVersion: loaderVersion,
		MinecraftVersion: mcVersion,
		Mods: map[string]domain.LockedMod{
			"cf-mod": {Name: "CfMod", Scope: "shared", Version: "1.0",
				Source: domain.LockedSource{Type: "curseforge", ModID: 111, FileID: 222, FileName: "cf-mod.jar"}},
		},
	}
	writeLockFile(d, mcVersion, loader, lock)
}

// zipEntries returns the list of names in a zip file.
func zipEntries(path string) []string {
	r, err := zip.OpenReader(path)
	gomega.Expect(err).NotTo(gomega.HaveOccurred(), "open %s", path)
	defer func() { gomega.Expect(r.Close()).To(gomega.Succeed()) }()
	names := make([]string, 0, len(r.File))
	for _, f := range r.File {
		names = append(names, f.Name)
	}
	return names
}

// zipHasPath returns true if the zip contains an entry with the given name.
func zipHasPath(path, name string) bool {
	for _, n := range zipEntries(path) {
		if n == name {
			return true
		}
	}
	return false
}

// zipContainsAny returns true if the zip contains any entry whose name starts with prefix.
func zipContainsAny(path, prefix string) bool {
	for _, n := range zipEntries(path) {
		if strings.HasPrefix(n, prefix) {
			return true
		}
	}
	return false
}

var _ = ginkgo.Describe("Integration4: build zip content", func() {
	var d string

	ginkgo.BeforeEach(func() {
		d = ginkgo.GinkgoT().TempDir()
	})

	// ============== L01: build target flags ==============
	ginkgo.Describe("L01: build --target flags", func() {
		ginkgo.It("L01-1: build --target both writes both zips", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "both")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")).To(gomega.BeAnExistingFile())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")).To(gomega.BeAnExistingFile())
		})
		ginkgo.It("L01-2: build --target client writes only client zip", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")).To(gomega.BeAnExistingFile())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")).NotTo(gomega.BeAnExistingFile())
		})
		ginkgo.It("L01-3: build --target server writes only server zip", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")).To(gomega.BeAnExistingFile())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")).NotTo(gomega.BeAnExistingFile())
		})
		ginkgo.It("L01-4: build without --target defaults to both", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")).To(gomega.BeAnExistingFile())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")).To(gomega.BeAnExistingFile())
		})
		ginkgo.It("L01-5: build with --build-type cf is accepted", func() {
			setupCfBuildableProject(d, "1.21.1", "neoforge", "21.1.219")
			stdout, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--build-type", "cf", "--target", "client", "--force")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("artifact cf:"))
		})
		ginkgo.It("L01-6: build with --build-type all is accepted", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--build-type", "all", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("L01-7: build --force allows overwriting an existing zip", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client", "--force")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("L01-8: build with invalid target fails", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "wrong")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("L01-9: build without spec fails with hint", func() {
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("L01-10: build without lock fails with hint", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "p", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"]
			}`), 0o600)).To(gomega.Succeed())
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== L02: zip content verification ==============
	ginkgo.Describe("L02: zip content verification", func() {
		ginkgo.It("L02-1: client zip contains mods/shared.jar and mods/client.jar", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")
			gomega.Expect(zipHasPath(zp, "mods/shared.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(zp, "mods/client.jar")).To(gomega.BeTrue())
		})
		ginkgo.It("L02-2: client zip does NOT contain mods/server.jar", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")
			gomega.Expect(zipHasPath(zp, "mods/server.jar")).To(gomega.BeFalse())
		})
		ginkgo.It("L02-3: server zip contains mods/shared.jar and mods/server.jar", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")
			gomega.Expect(zipHasPath(zp, "mods/shared.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(zp, "mods/server.jar")).To(gomega.BeTrue())
		})
		ginkgo.It("L02-4: server zip does NOT contain mods/client.jar", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")
			gomega.Expect(zipHasPath(zp, "mods/client.jar")).To(gomega.BeFalse())
		})
		ginkgo.It("L02-5: client zip contains resourcepacks/", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")
			gomega.Expect(zipContainsAny(zp, "resourcepacks/")).To(gomega.BeTrue())
		})
		ginkgo.It("L02-6: server zip contains defaultconfigs/", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")
			gomega.Expect(zipContainsAny(zp, "defaultconfigs/")).To(gomega.BeTrue())
		})
		ginkgo.It("L02-7: server zip contains server.properties", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")
			gomega.Expect(zipHasPath(zp, "server.properties")).To(gomega.BeTrue())
		})
		ginkgo.It("L02-8: both zips contain config/", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "both")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			client := filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")
			server := filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")
			gomega.Expect(zipContainsAny(client, "config/")).To(gomega.BeTrue())
			gomega.Expect(zipContainsAny(server, "config/")).To(gomega.BeTrue())
		})
		ginkgo.It("L02-9: zip filename format uses loaderVersion in middle", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")).To(gomega.BeAnExistingFile())
		})
		ginkgo.It("L02-10: zip uses serverPackName for server zip", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")
			gomega.Expect(zp).To(gomega.BeAnExistingFile())
		})
		ginkgo.It("L02-11: zip uses packName for client zip", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			zp := filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")
			gomega.Expect(zp).To(gomega.BeAnExistingFile())
		})
		ginkgo.It("L02-12: zip filename embeds packVersion in path", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// packVersion is 1.5.0, so the file should be under releases/v1.5.0/
			entries, ignoredErr301 := os.ReadDir(filepath.Join(d, "releases"))
			gomega.Expect(ignoredErr301).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(1))
			gomega.Expect(entries[0].Name()).To(gomega.Equal("v1.5.0"))
		})
	})

	// ============== L03: build output messages ==============
	ginkgo.Describe("L03: build output messages", func() {
		ginkgo.It("L03-1: build success prints 'built' on stdout or stderr", func() {
			setupBuildableProject(d)
			stdout, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			combined := stdout + stderr
			gomega.Expect(combined).To(gomega.ContainSubstring("built"))
		})
		ginkgo.It("L03-2: build with no second build (different target) writes only that one", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")).To(gomega.BeAnExistingFile())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-server-1.21.1-neoforge-21.1.219-server.zip")).To(gomega.BeAnExistingFile())
		})
		ginkgo.It("L03-3: build 0 args uses default mc/loader", func() {
			setupBuildableProject(d)
			_, _, err := runMcmod(d, "build")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filepath.Join(d, "releases", "v1.5.0", "buildtest-1.21.1-neoforge-21.1.219-client.zip")).To(gomega.BeAnExistingFile())
		})
	})

	// ============== L04: build with example seed (3 mods: create, jei, server-enhanced) ==============
	ginkgo.Describe("L04: build with generated e2e workspace", func() {
		ginkgo.It("L04-1: example seed build --target both creates 2 zips", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "both")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			entries, ignoredErr339 := os.ReadDir(filepath.Join(d, "releases", "v0.1.0"))
			gomega.Expect(ignoredErr339).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(2))
		})
		ginkgo.It("L04-2: example seed build --target client creates 1 zip", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			entries, ignoredErr346 := os.ReadDir(filepath.Join(d, "releases", "v0.1.0"))
			gomega.Expect(ignoredErr346).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(1))
		})
		ginkgo.It("L04-3: example seed build --target server creates 1 zip", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			entries, ignoredErr353 := os.ReadDir(filepath.Join(d, "releases", "v0.1.0"))
			gomega.Expect(ignoredErr353).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(1))
		})
		ginkgo.It("L04-4: example seed client zip contains create.jar and jei.jar but not server-enhanced.jar", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			entries, ignoredErr360 := os.ReadDir(filepath.Join(d, "releases", "v0.1.0"))
			gomega.Expect(ignoredErr360).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(1))
			zp := filepath.Join(d, "releases", "v0.1.0", entries[0].Name())
			gomega.Expect(zipHasPath(zp, "mods/create-1.21.1-neoforge.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(zp, "mods/jei-1.21.1-neoforge.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(zp, "mods/serverenhancedmod-1.21.1-neoforge.jar")).To(gomega.BeFalse())
		})
		ginkgo.It("L04-5: example seed server zip contains create.jar and server-enhanced.jar but not jei.jar", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			entries, ignoredErr371 := os.ReadDir(filepath.Join(d, "releases", "v0.1.0"))
			gomega.Expect(ignoredErr371).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(1))
			zp := filepath.Join(d, "releases", "v0.1.0", entries[0].Name())
			gomega.Expect(zipHasPath(zp, "mods/create-1.21.1-neoforge.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(zp, "mods/serverenhancedmod-1.21.1-neoforge.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasPath(zp, "mods/jei-1.21.1-neoforge.jar")).To(gomega.BeFalse())
		})
	})
})
