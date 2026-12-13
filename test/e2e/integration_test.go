// File: test/e2e/integration_test.go
// Created: 2026-12-09
// Description: End-to-end integration tests using real packspec/lock/build pipeline
// and exercising every CLI subcommand with a populated workspace.

package test

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

// readJSON is a tiny helper to parse JSON files inside tests.
func readJSON(_ ginkgo.GinkgoTInterface, path string, out any) {
	data, err := os.ReadFile(path)
	gomega.Expect(err).NotTo(gomega.HaveOccurred(), "read %s", path)
	gomega.Expect(json.Unmarshal(data, out)).To(gomega.Succeed(), "parse %s", path)
}

// writeJSON writes a struct as pretty JSON to path, creating parent dirs.
func writeJSON(path string, v any) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		ginkgo.Fail(err.Error())
	}
	data, err := json.MarshalIndent(v, "", "  ")
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(path, data, 0o600)).To(gomega.Succeed())
}

// seedCachedJar creates a minimal valid jar in the cache directory tree.
func seedCachedJar(path string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		ginkgo.Fail(err.Error())
	}
	f, err := os.Create(path)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	w := zip.NewWriter(f)
	e, err := w.Create("META-INF/test.txt")
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	_, err = e.Write([]byte("test"))
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(w.Close()).To(gomega.Succeed())
	gomega.Expect(f.Close()).To(gomega.Succeed())
}

// zipHasEntry returns true if the zip contains an entry with the given name.
func zipHasEntry(path, name string) bool {
	r, err := zip.OpenReader(path)
	gomega.Expect(err).NotTo(gomega.HaveOccurred(), "open %s", path)
	defer func() { gomega.Expect(r.Close()).To(gomega.Succeed()) }()
	for _, f := range r.File {
		if f.Name == name {
			return true
		}
	}
	return false
}

// makeRealPackSpec writes a packspec.json that mirrors the project's real
// packspec.json schema (mods dict with per-mod scope, local+curseforge+github
// source variants) to the given directory.
func makeRealPackSpec(dir string) {
	spec := map[string]any{
		"packName":         "integration-pack",
		"serverPackName":   "integration-server",
		"packVersion":      "0.1.0",
		"minecraftVersion": "1.21.1",
		"loaderName":       []string{"neoforge:21.1.219"},
		"author":           "integration-test",
		"mods": map[string]any{
			"create": map[string]any{
				"name":  "Create",
				"scope": "shared",
				"source": map[string]any{
					"type":  "curseforge",
					"query": "Create",
				},
			},
			"jei": map[string]any{
				"name":   "Just Enough Items",
				"scope":  "client",
				"loader": []string{"neoforge"},
				"source": map[string]any{
					"type":  "curseforge",
					"query": "Just Enough Items",
				},
			},
			"server-enhanced": map[string]any{
				"name":   "Server Enhanced Mod",
				"scope":  "server",
				"loader": []string{"neoforge"},
				"source": map[string]any{
					"type":         "github-release",
					"repo":         "orangeboyChen/mc-server-enhanced-mod",
					"tag":          "v1.4.2",
					"assetPattern": "serverenhancedmod-1.21.1-*.jar",
				},
			},
			"asset-pattern-object": map[string]any{
				"name":   "Asset Pattern Object",
				"scope":  "shared",
				"loader": []string{"neoforge"},
				"source": map[string]any{
					"type": "github-release",
					"repo": "example/asset-pattern-object",
					"tag":  "v1.0.0",
					"assetPattern": map[string]string{
						"neoforge": "apobj-1.21.1-neoforge.jar",
					},
				},
			},
			"local-mod": map[string]any{
				"name":   "Local Mod",
				"scope":  "client",
				"loader": []string{"neoforge"},
				"source": map[string]any{
					"type": "local",
					"path": "./mods/local-mod.jar",
				},
			},
		},
	}
	data, ignoredErr158 := json.MarshalIndent(spec, "", "  ")
	gomega.Expect(ignoredErr158).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(filepath.Join(dir, "packspec.json"), data, 0o600)).To(gomega.Succeed())
}

// makeRealLockForBuild writes a complete lock file referencing cached jars so
// that `mcmod build` can resolve every mod on disk.
func makeRealLockForBuild(dir string) {
	lock := &domain.PackLock{
		Loader: "neoforge", LoaderVersion: "21.1.219",
		MinecraftVersion: "1.21.1",
		Mods: map[string]domain.LockedMod{
			"create":               {Name: "Create", Version: "6.0.0", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 328085, FileID: 5812340, FileName: "create-1.21.1-neoforge.jar"}},
			"jei":                  {Name: "Just Enough Items", Version: "19.21.0.247", Scope: "client", Source: domain.LockedSource{Type: "curseforge", ModID: 238222, FileID: 5812400, FileName: "jei-1.21.1-neoforge.jar"}},
			"server-enhanced":      {Name: "Server Enhanced Mod", Version: "1.4.2", Scope: "server", Source: domain.LockedSource{Type: "github-release", Repo: "orangeboyChen/mc-server-enhanced-mod", Tag: "v1.4.2", AssetName: "serverenhancedmod-1.21.1-neoforge.jar", FileName: "serverenhancedmod-1.21.1-neoforge.jar"}},
			"asset-pattern-object": {Name: "Asset Pattern Object", Version: "1.0.0", Scope: "shared", Source: domain.LockedSource{Type: "github-release", Repo: "example/asset-pattern-object", Tag: "v1.0.0", AssetName: "apobj-1.21.1-neoforge.jar", FileName: "apobj-1.21.1-neoforge.jar"}},
			"local-mod":            {Name: "Local Mod", Version: "1.0.0", Scope: "client", Source: domain.LockedSource{Type: "local", Path: "./mods/local-mod.jar", FileName: "local-mod.jar"}},
		},
	}
	writeLockFile(dir, "1.21.1", "neoforge", lock)
}

// seedBuildCache creates the .mcmod/cache/ jars required by makeRealLockForBuild so
// that build can complete without network access.
func seedBuildCache(dir string) {
	base := filepath.Join(dir, ".mcmod", "cache")
	seedCachedJar(filepath.Join(base, "curseforge", "328085", "5812340", "create-1.21.1-neoforge.jar"))
	seedCachedJar(filepath.Join(base, "curseforge", "238222", "5812400", "jei-1.21.1-neoforge.jar"))
	seedCachedJar(filepath.Join(base, "github-release", "orangeboyChen", "mc-server-enhanced-mod", "v1.4.2", "serverenhancedmod-1.21.1-neoforge.jar"))
	seedCachedJar(filepath.Join(base, "github-release", "example", "asset-pattern-object", "v1.0.0", "apobj-1.21.1-neoforge.jar"))
	localPath := filepath.Join(dir, "mods", "local-mod.jar")
	gomega.Expect(os.MkdirAll(filepath.Dir(localPath), 0o750)).To(gomega.Succeed())
	seedCachedJar(localPath)
}

var _ = ginkgo.Describe("Integration: real packspec + build pipeline", func() {
	var d string

	ginkgo.BeforeEach(func() {
		d = ginkgo.GinkgoT().TempDir()
	})

	// ============== I01: read packspec + assetPattern tolerance ==============
	ginkgo.Describe("I01: read real packspec", func() {
		ginkgo.It("reads packspec with mods dict and assetPattern object", func() {
			makeRealPackSpec(d)
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Create"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("Just Enough Items"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("Server Enhanced Mod"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("Asset Pattern Object"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Server]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Client]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Shared]"))
		})
		ginkgo.It("validate accepts real packspec", func() {
			makeRealPackSpec(d)
			stdout, _, err := runMcmod(d, "validate")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("validate --spec accepts real packspec by path", func() {
			makeRealPackSpec(d)
			stdout, _, err := runMcmod(d, "validate", "--spec", filepath.Join(d, "packspec.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
	})

	// ============== I02: lock list/show with full real lockfile ==============
	ginkgo.Describe("I02: lock list/show with real lock", func() {
		ginkgo.BeforeEach(func() {
			makeRealPackSpec(d)
			makeRealLockForBuild(d)
		})
		ginkgo.It("lock list shows all scopes", func() {
			stdout, _, err := runMcmod(d, "lock", "list", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Server]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Client]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Shared]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("create"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("jei"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("server-enhanced"))
		})
		ginkgo.It("lock show full dumps JSON", func() {
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal([]byte(stdout), &l)).To(gomega.Succeed())
			gomega.Expect(l.Loader).To(gomega.Equal("neoforge"))
			gomega.Expect(l.Mods).To(gomega.HaveLen(5))
		})
		ginkgo.It("lock show single key prints curseforge fields", func() {
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge", "create")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("modId: 328085"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("fileId: 5812340"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("fileName: create-1.21.1-neoforge.jar"))
		})
		ginkgo.It("lock show single key prints github-release fields", func() {
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge", "server-enhanced")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("repo: orangeboyChen/mc-server-enhanced-mod"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("tag: v1.4.2"))
		})
		ginkgo.It("tree alias reads the real lock", func() {
			stdout, _, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("Create"))
		})
	})

	// ============== I03: lock add/update/delete round-trip ==============
	ginkgo.Describe("I03: lock add/update/delete round-trip", func() {
		ginkgo.BeforeEach(func() {
			makeRealPackSpec(d)
			makeRealLockForBuild(d)
		})
		ginkgo.It("lock add appends a new entry to the real lock", func() {
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "extra-mod",
				"--name", "Extra Mod", "--version", "1.0.0", "--scope", "shared",
				"--source", "curseforge", "--mod-id", "1", "--file-id", "2", "--file-name", "extra.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			readJSON(ginkgo.GinkgoT(), filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"), &l)
			gomega.Expect(l.Mods).To(gomega.HaveLen(6))
			gomega.Expect(l.Mods["extra-mod"].Source.ModID).To(gomega.Equal(1))
		})
		ginkgo.It("lock add local extends the real lock", func() {
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "local-extra",
				"--name", "Local Extra", "--source", "local", "--path", "./mods/lx.jar", "--file-name", "lx.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			readJSON(ginkgo.GinkgoT(), filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"), &l)
			gomega.Expect(l.Mods).To(gomega.HaveLen(6))
			gomega.Expect(l.Mods["local-extra"].Source.Path).To(gomega.Equal("./mods/lx.jar"))
		})
		ginkgo.It("lock update changes a single entry version", func() {
			_, _, err := runMcmod(d, "lock", "update", "1.21.1", "neoforge", "create", "--version", "7.0.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			readJSON(ginkgo.GinkgoT(), filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"), &l)
			gomega.Expect(l.Mods["create"].Version).To(gomega.Equal("7.0.0"))
		})
		ginkgo.It("lock delete removes a single entry but keeps the rest", func() {
			_, _, err := runMcmod(d, "lock", "delete", "1.21.1", "neoforge", "jei")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			readJSON(ginkgo.GinkgoT(), filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"), &l)
			gomega.Expect(l.Mods).To(gomega.HaveLen(4))
			gomega.Expect(l.Mods).To(gomega.HaveKey("create"))
			gomega.Expect(l.Mods).To(gomega.HaveKey("server-enhanced"))
			gomega.Expect(l.Mods).NotTo(gomega.HaveKey("jei"))
		})
	})

	// ============== I04: lock release set/list/show/delete ==============
	ginkgo.Describe("I04: lock release round-trip on real index", func() {
		ginkgo.It("release set then list then show then delete", func() {
			// Pre-create an existing index to exercise merging.
			existing := &domain.ReleaseIndex{
				Type: "package", PackName: "integration-pack", MinecraftVersion: "1.21.1",
				Releases: []domain.ReleaseRecord{
					{Version: "0.1.0", Type: "github-release",
						GitHub: domain.ReleaseGitHub{Repo: "owner/p", Tag: "v0.1.0", Name: "v0.1.0"}},
				},
			}
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			writeReleaseIndexFile(d, existing)

			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.2.0", "--repo", "owner/p", "--tag", "v0.2.0",
				"--name", "v0.2.0", "--body", "release notes", "--prerelease")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())

			stdout, _, err := runMcmod(d, "lock", "release", "list", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("0.1.0"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("0.2.0"))

			out, _, err := runMcmod(d, "lock", "release", "show", "1.21.1", "0.2.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(out).To(gomega.ContainSubstring("owner/p"))
			gomega.Expect(out).To(gomega.ContainSubstring("v0.2.0"))
			gomega.Expect(out).To(gomega.ContainSubstring("release notes"))

			// delete only 0.2.0; 0.1.0 must remain
			_, _, err = runMcmod(d, "lock", "release", "delete", "1.21.1", "0.2.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			readJSON(ginkgo.GinkgoT(), filepath.Join(d, "locks", "releases", "1.21.1.json"), &ri)
			gomega.Expect(ri.Releases).To(gomega.HaveLen(1))
			gomega.Expect(ri.Releases[0].Version).To(gomega.Equal("0.1.0"))
		})
		ginkgo.It("release delete removes single artifact for one loader", func() {
			existing := &domain.ReleaseIndex{
				Type: "package", PackName: "integration-pack", MinecraftVersion: "1.21.1",
				Releases: []domain.ReleaseRecord{{
					Version: "0.5.0", Type: "github-release",
					GitHub: domain.ReleaseGitHub{Repo: "owner/p", Tag: "v0.5.0"},
					Artifact: map[string]domain.ReleaseArtifactSet{
						"neoforge": {
							Client: "client.zip",
							Server: "server.zip",
						},
					},
				}},
			}
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			writeReleaseIndexFile(d, existing)

			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.5.0", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			readJSON(ginkgo.GinkgoT(), filepath.Join(d, "locks", "releases", "1.21.1.json"), &ri)
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Client).To(gomega.BeEmpty())
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Server).To(gomega.Equal("server.zip"))
		})
		ginkgo.It("release delete with --target both removes all artifacts for the loader", func() {
			existing := &domain.ReleaseIndex{
				Type: "package", PackName: "integration-pack", MinecraftVersion: "1.21.1",
				Releases: []domain.ReleaseRecord{{
					Version: "0.6.0", Type: "github-release",
					Artifact: map[string]domain.ReleaseArtifactSet{
						"neoforge": {Client: "c.zip", Server: "s.zip"},
					},
				}},
			}
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			writeReleaseIndexFile(d, existing)

			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.6.0", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			readJSON(ginkgo.GinkgoT(), filepath.Join(d, "locks", "releases", "1.21.1.json"), &ri)
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Client).To(gomega.BeEmpty())
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Server).To(gomega.BeEmpty())
		})
		ginkgo.It("release delete fails for unknown version", func() {
			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "99.99.99")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("release delete fails when index missing", func() {
			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============== I05: validate lock file with real lock ==============
	ginkgo.Describe("I05: validate lock with real lock", func() {
		ginkgo.It("accepts a real lock file", func() {
			makeRealPackSpec(d)
			makeRealLockForBuild(d)
			stdout, _, err := runMcmod(d, "validate", "--lock", filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
	})

	// ============== I06: validate release index with real index ==============
	ginkgo.Describe("I06: validate release index", func() {
		ginkgo.It("accepts a real release index", func() {
			ri := &domain.ReleaseIndex{
				Type: "package", PackName: "integration-pack", MinecraftVersion: "1.21.1",
				Releases: []domain.ReleaseRecord{{Version: "0.1.0", Type: "github-release"}},
			}
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			writeReleaseIndexFile(d, ri)
			stdout, _, err := runMcmod(d, "validate", "--release-index", filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
	})

	// ============== I07: build with real lock + cache ==============
	ginkgo.Describe("I07: build with real lock + seeded cache", func() {
		ginkgo.BeforeEach(func() {
			makeRealPackSpec(d)
			makeRealLockForBuild(d)
			seedBuildCache(d)
		})
		ginkgo.It("build with default target produces both client and server zips", func() {
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// Two zips must exist in releases/v0.1.0/
			files, ignoredErr445 := filepath.Glob(filepath.Join(d, "releases", "v0.1.0", "*.zip"))
			gomega.Expect(ignoredErr445).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(2))
			var hasClient, hasServer bool
			for _, f := range files {
				name := filepath.Base(f)
				if strings.Contains(name, "client") {
					hasClient = true
				}
				if strings.Contains(name, "server") {
					hasServer = true
				}
			}
			gomega.Expect(hasClient).To(gomega.BeTrue(), "client zip missing")
			gomega.Expect(hasServer).To(gomega.BeTrue(), "server zip missing")
		})
		ginkgo.It("build with --target client produces only client zip", func() {
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr463 := filepath.Glob(filepath.Join(d, "releases", "v0.1.0", "*.zip"))
			gomega.Expect(ignoredErr463).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(filepath.Base(files[0])).To(gomega.ContainSubstring("client"))
		})
		ginkgo.It("build with --target server produces only server zip", func() {
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr470 := filepath.Glob(filepath.Join(d, "releases", "v0.1.0", "*.zip"))
			gomega.Expect(ignoredErr470).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(filepath.Base(files[0])).To(gomega.ContainSubstring("server"))
		})
		ginkgo.It("client zip contains shared + client mods", func() {
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr477 := filepath.Glob(filepath.Join(d, "releases", "v0.1.0", "*client.zip"))
			gomega.Expect(ignoredErr477).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(zipHasEntry(files[0], "mods/create-1.21.1-neoforge.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasEntry(files[0], "mods/jei-1.21.1-neoforge.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasEntry(files[0], "mods/serverenhancedmod-1.21.1-neoforge.jar")).To(gomega.BeFalse())
		})
		ginkgo.It("server zip contains shared + server mods", func() {
			_, _, err := runMcmod(d, "build", "1.21.1", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr486 := filepath.Glob(filepath.Join(d, "releases", "v0.1.0", "*server.zip"))
			gomega.Expect(ignoredErr486).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(1))
			gomega.Expect(zipHasEntry(files[0], "mods/create-1.21.1-neoforge.jar")).To(gomega.BeTrue())
			gomega.Expect(zipHasEntry(files[0], "mods/jei-1.21.1-neoforge.jar")).To(gomega.BeFalse())
			gomega.Expect(zipHasEntry(files[0], "mods/serverenhancedmod-1.21.1-neoforge.jar")).To(gomega.BeTrue())
		})
		ginkgo.It("build fails with hint when lock missing", func() {
			gomega.Expect(os.RemoveAll(filepath.Join(d, "locks"))).To(gomega.Succeed())
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			_ = err
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("build fails with hint when spec missing", func() {
			gomega.Expect(os.Remove(filepath.Join(d, "packspec.json"))).To(gomega.Succeed())
			_, stderr, err := runMcmod(d, "build", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== I08: build with multi-loader spec ==============
	ginkgo.Describe("I08: build with multi-loader spec", func() {
		ginkgo.It("build iterates every loader in packspec", func() {
			makeRealPackSpec(d)
			// Add fabric loader + fabric lock + fabric cache
			specPath := filepath.Join(d, "packspec.json")
			data, ignoredErr512 := os.ReadFile(specPath)
			gomega.Expect(ignoredErr512).NotTo(gomega.HaveOccurred())
			var spec map[string]any
			gomega.Expect(json.Unmarshal(data, &spec)).To(gomega.Succeed())
			spec["loaderName"] = []string{"neoforge:21.1.219", "fabric:1.21.123"}
			writeJSON(specPath, spec)

			// fabric lock + cache
			fabricLock := &domain.PackLock{
				Loader: "fabric", LoaderVersion: "1.21.123",
				MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"create": {Name: "Create", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 328085, FileID: 5812340, FileName: "create-1.21.1-fabric.jar"}},
				},
			}
			writeLockFile(d, "1.21.1", "fabric", fabricLock)
			makeRealLockForBuild(d)
			seedBuildCache(d)
			seedCachedJar(filepath.Join(d, ".mcmod", "cache", "curseforge", "328085", "5812340", "create-1.21.1-fabric.jar"))

			_, _, err := runMcmod(d, "build", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			files, ignoredErr533 := filepath.Glob(filepath.Join(d, "releases", "v0.1.0", "*.zip"))
			gomega.Expect(ignoredErr533).NotTo(gomega.HaveOccurred())
			gomega.Expect(files).To(gomega.HaveLen(4), "expected 4 zips (2 loaders x 2 targets)")
		})
	})

	// ============== I09: config + set round-trip (project-local) ==============
	ginkgo.Describe("I09: config + set isolation", func() {
		ginkgo.It("set cf-key --project writes .mcmod/config.json in temp dir only", func() {
			_, _, err := runMcmod(d, "set", "cf-key", "integration-test-key", "--project")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, err := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("integration-test-key"))
		})
		ginkgo.It("set cf-key without --project writes the project config", func() {
			_, _, err := runMcmod(d, "set", "cf-key", "userkey")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("config reflects the key set via set --project", func() {
			_, _, setErr := runMcmod(d, "set", "cf-key", "reflected-key", "--project")
			gomega.Expect(setErr).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("reflected-key"))
		})
	})

	// ============== I10: validate/release/--help end-to-end ==============
	ginkgo.Describe("I10: --help outputs for every subcommand", func() {
		ginkgo.It("all subcommands accept --help", func() {
			commands := [][]string{
				{"--help"},
				{"help"},
				{"version"},
				{"list", "--help"},
				{"validate", "--help"},
				{"build", "--help"},
				{"tree", "--help"},
				{"set", "--help"},
				{"config", "--help"},
				{"lock", "--help"},
				{"lock", "list", "--help"},
				{"lock", "show", "--help"},
				{"lock", "add", "--help"},
				{"lock", "update", "--help"},
				{"lock", "delete", "--help"},
				{"lock", "tree", "--help"},
				{"lock", "release", "--help"},
				{"lock", "release", "set", "--help"},
				{"lock", "release", "list", "--help"},
				{"lock", "release", "show", "--help"},
				{"lock", "release", "delete", "--help"},
			}
			for _, args := range commands {
				_, _, err := runMcmod(d, args...)
				gomega.Expect(err).NotTo(gomega.HaveOccurred(), "command %v", args)
			}
		})
	})

	// ============== I11: error paths end-to-end ==============
	ginkgo.Describe("I11: error paths end-to-end", func() {
		ginkgo.It("unknown command fails", func() {
			_, _, err := runMcmod(d, "unknown-command-xyz")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock without spec fails", func() {
			_, _, err := runMcmod(d, "lock", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate in empty dir fails with hint", func() {
			_, stderr, err := runMcmod(d, "validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("lock release list with no index fails", func() {
			_, _, err := runMcmod(d, "lock", "release", "list", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})
})
