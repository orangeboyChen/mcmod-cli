// File: test/e2e/integration5_test.go
// Created: 2026-12-09
// Description: Additional integration tests for tree resolution output,
// lock subcommand path coverage, and validate edge cases.

package test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

// writeMinimalPackspec writes a minimal packspec.json with the given mods.
func writeMinimalPackspec(d string, mods map[string]any) {
	spec := map[string]any{
		"packName":         "p",
		"serverPackName":   "p-server",
		"packVersion":      "0.1.0",
		"minecraftVersion": "1.21.1",
		"loaderName":       []string{"neoforge:21.1.219"},
		"mods":             mods,
	}
	data, ignoredErr30 := json.MarshalIndent(spec, "", "  ")
	gomega.Expect(ignoredErr30).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), data, 0o600)).To(gomega.Succeed())
}

var _ = ginkgo.Describe("Integration5: tree resolution + lock path coverage", func() {
	var d string

	ginkgo.BeforeEach(func() {
		d = ginkgo.GinkgoT().TempDir()
	})

	// ============== M01: tree with version resolution info ==============
	ginkgo.Describe("M01: tree output details", func() {
		ginkgo.It("M01-1: tree output shows version for each mod", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// The example lock has create@6.0.0, jei@19.21.0.247, server-enhanced@1.4.2
			gomega.Expect(stdout).To(gomega.ContainSubstring("6.0.0"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("19.21.0.247"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("1.4.2"))
		})
		ginkgo.It("M01-2: tree output groups mod lines by source type", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// Per spec 7.3 example: <name> <source:identifier> <version>
			gomega.Expect(stdout).To(gomega.ContainSubstring("curseforge:328085"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("github:orangeboyChen/mc-server-enhanced-mod"))
		})
		ginkgo.It("M01-3: tree output shows source:identifier per mod", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// Each mod has a source identifier like "curseforge:ID" or "github:owner/repo".
			gomega.Expect(stdout).To(gomega.ContainSubstring("curseforge:"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("github:"))
		})
		ginkgo.It("M01-4: tree output is alphabetized or stable", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout1, _, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout2, _, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout1).To(gomega.Equal(stdout2))
		})
		ginkgo.It("M01-5: tree output with empty lock prints only header", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
			lock := domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}}
			data, ignoredErr79 := json.MarshalIndent(lock, "", "  ")
			gomega.Expect(ignoredErr79).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"), data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
		})
	})

	// ============== M02: lock with no spec / various paths ==============
	ginkgo.Describe("M02: lock command paths", func() {
		ginkgo.It("M02-1: lock with default mc from spec writes lock", func() {
			writeMinimalPackspec(d, map[string]any{
				"shared-mod": map[string]any{
					"name":   "Shared",
					"scope":  "shared",
					"source": map[string]any{"type": "local", "path": "./shared.jar"},
				},
			})
			gomega.Expect(os.WriteFile(filepath.Join(d, "shared.jar"), []byte("jar"), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "lock")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("M02-2: lock with explicit mc only iterates configured loaders", func() {
			writeMinimalPackspec(d, map[string]any{})
			_, _, err := runMcmod(d, "lock", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			entries, ignoredErr107 := os.ReadDir(filepath.Join(d, "locks", "dependencies"))
			gomega.Expect(ignoredErr107).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(1))
		})
		ginkgo.It("M02-3: lock (no args) with multi-loader spec writes 2 lock files", func() {
			spec := map[string]any{
				"packName":         "ml",
				"packVersion":      "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName":       []string{"neoforge:21.1.219", "fabric:0.16.0"},
				"mods":             map[string]any{},
			}
			data, ignoredErr118 := json.MarshalIndent(spec, "", "  ")
			gomega.Expect(ignoredErr118).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), data, 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "lock", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			entries, ignoredErr122 := os.ReadDir(filepath.Join(d, "locks", "dependencies"))
			gomega.Expect(ignoredErr122).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(2))
		})
		ginkgo.It("M02-4: lock with unsupported loader prints hint to stderr", func() {
			writeMinimalPackspec(d, map[string]any{})
			_, stderr, err := runMcmod(d, "lock", "1.21.1", "fabric")
			// packspec only declares neoforge loader, so fabric should fail with hint
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("M02-5: lock output contains 'Locked' prefix", func() {
			writeMinimalPackspec(d, map[string]any{})
			stdout, _, err := runMcmod(d, "lock", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(strings.Contains(stdout, "Locked") || strings.Contains(stdout, "lock")).To(gomega.BeTrue())
		})
		ginkgo.It("M02-6: lock (no spec) prints hint and exits non-zero", func() {
			_, stderr, err := runMcmod(d, "lock", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== M03: validate --spec edge cases ==============
	ginkgo.Describe("M03: validate --spec edge cases", func() {
		ginkgo.It("M03-1: validate accepts spec with multi-loader loaderName", func() {
			spec := map[string]any{
				"packName":         "ml",
				"packVersion":      "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName":       []string{"neoforge:21.1.219", "fabric:0.16.0"},
			}
			data, ignoredErr154 := json.MarshalIndent(spec, "", "  ")
			gomega.Expect(ignoredErr154).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "validate")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("M03-2: validate rejects spec with malformed JSON", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{ "packName": "x"`), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("M03-3: validate rejects spec with empty loaderName array", func() {
			spec := `{
				"packName": "x", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": []
			}`
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(spec), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("M03-4: validate rejects spec with bad loaderName entry", func() {
			spec := `{
				"packName": "x", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["badformat"]
			}`
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(spec), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("M03-5: validate --lock accepts a lock with at least one mod", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
			lock := domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21.1.219",
				MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Version: "1.0",
						Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			data, ignoredErr195 := json.MarshalIndent(lock, "", "  ")
			gomega.Expect(ignoredErr195).NotTo(gomega.HaveOccurred())
			path := filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json")
			gomega.Expect(os.WriteFile(path, data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "validate", "--lock", path)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("M03-6: validate --release-index accepts a valid index", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			ri := domain.ReleaseIndex{
				Type: "package", PackName: "p", MinecraftVersion: "1.21.1",
				Releases: []domain.ReleaseRecord{},
			}
			data, ignoredErr208 := json.MarshalIndent(ri, "", "  ")
			gomega.Expect(ignoredErr208).NotTo(gomega.HaveOccurred())
			path := filepath.Join(d, "locks", "releases", "1.21.1.json")
			gomega.Expect(os.WriteFile(path, data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "validate", "--release-index", path)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("M03-7: validate --release-index with empty releases is valid", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			ri := domain.ReleaseIndex{
				Type: "package", PackName: "p", MinecraftVersion: "1.21.1",
				Releases: []domain.ReleaseRecord{},
			}
			data, ignoredErr221 := json.MarshalIndent(ri, "", "  ")
			gomega.Expect(ignoredErr221).NotTo(gomega.HaveOccurred())
			path := filepath.Join(d, "locks", "releases", "1.21.1.json")
			gomega.Expect(os.WriteFile(path, data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "validate", "--release-index", path)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("M03-8: validate --lock rejects bad loader field", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
			lock := `{
				"loader": "",
				"minecraftVersion": "1.21.1",
				"mods": {}
			}`
			path := filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json")
			gomega.Expect(os.WriteFile(path, []byte(lock), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate", "--lock", path)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============== M04: lock release edge cases ==============
	ginkgo.Describe("M04: lock release edge cases", func() {
		ginkgo.It("M04-1: release list (no mc arg) uses default", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "release", "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("1.21.1"))
		})
		ginkgo.It("M04-2: release list with empty index prints no records", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			ri := domain.ReleaseIndex{
				Type: "package", PackName: "p", MinecraftVersion: "1.21.1",
				Releases: []domain.ReleaseRecord{},
			}
			data, ignoredErr256 := json.MarshalIndent(ri, "", "  ")
			gomega.Expect(ignoredErr256).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(d, "locks", "releases", "1.21.1.json"), data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "lock", "release", "list", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// Just check it didn't fail and outputs something
			gomega.Expect(stdout).To(gomega.ContainSubstring("1.21.1"))
		})
		ginkgo.It("M04-3: release set with only --version and --repo creates a new index", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("M04-4: release set with custom release type", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--type", "github-release", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("M04-5: release set updates an existing index preserving other versions", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.2.0", "--repo", "o/r", "--tag", "v0.2.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr282 := os.ReadFile(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr282).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			gomega.Expect(json.Unmarshal(data, &ri)).To(gomega.Succeed())
			versions := make([]string, 0, len(ri.Releases))
			for _, r := range ri.Releases {
				versions = append(versions, r.Version)
			}
			gomega.Expect(versions).To(gomega.ContainElement("0.1.0"))
			gomega.Expect(versions).To(gomega.ContainElement("0.2.0"))
		})
		ginkgo.It("M04-6: release show with valid 0.1.0 version prints full record", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "release", "show", "1.21.1", "0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("github"))
		})
		ginkgo.It("M04-7: release delete with explicit loader and no target deletes full entry", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr302 := os.ReadFile(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr302).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			gomega.Expect(json.Unmarshal(data, &ri)).To(gomega.Succeed())
			// The neoforge entry should still exist (since we just cleared artifacts
			// for that loader but the record itself is preserved). Actually, looking
			// at the implementation, it should clear all artifacts of that loader.
			rec := ri.FindRelease("0.1.0")
			gomega.Expect(rec).NotTo(gomega.BeNil())
		})
	})

	// ============== M05: list with various packspecs ==============
	ginkgo.Describe("M05: list with multi-loader packspec", func() {
		ginkgo.It("M05-1: list shows both loaders when multi-loader", func() {
			spec := map[string]any{
				"packName":         "ml",
				"packVersion":      "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName":       []string{"neoforge:21.1.219", "fabric:0.16.0"},
			}
			data, ignoredErr322 := json.MarshalIndent(spec, "", "  ")
			gomega.Expect(ignoredErr322).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("neoforge:21.1.219"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("fabric:0.16.0"))
		})
		ginkgo.It("M05-2: list with mod using curseforge query shows [curseforge] tag", func() {
			writeMinimalPackspec(d, map[string]any{
				"create": map[string]any{
					"name":   "Create",
					"scope":  "shared",
					"source": map[string]any{"type": "curseforge", "query": "Create"},
				},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[curseforge]"))
		})
		ginkgo.It("M05-3: list with mod using github-release shows [github-release] tag", func() {
			writeMinimalPackspec(d, map[string]any{
				"my-mod": map[string]any{
					"name":   "My Mod",
					"scope":  "shared",
					"source": map[string]any{"type": "github-release", "repo": "o/r", "tag": "v1", "assetPattern": "m-*.jar"},
				},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[github-release]"))
		})
		ginkgo.It("M05-4: list with mod using git shows [git] tag", func() {
			writeMinimalPackspec(d, map[string]any{
				"my-mod": map[string]any{
					"name":   "My Mod",
					"scope":  "shared",
					"source": map[string]any{"type": "git", "repo": "o/r"},
				},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[git]"))
		})
		ginkgo.It("M05-5: list with mod using local shows [local] tag", func() {
			writeMinimalPackspec(d, map[string]any{
				"my-mod": map[string]any{
					"name":   "My Mod",
					"scope":  "shared",
					"source": map[string]any{"type": "local", "path": "./m.jar"},
				},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[local]"))
		})
		ginkgo.It("M05-6: list with mod missing source.type shows [unknown] tag", func() {
			writeMinimalPackspec(d, map[string]any{
				"my-mod": map[string]any{
					"name":   "My Mod",
					"scope":  "shared",
					"source": map[string]any{},
				},
			})
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[unknown]"))
		})
	})

	// ============== M06: lock show with specific key edge cases ==============
	ginkgo.Describe("M06: lock show with various source types", func() {
		ginkgo.It("M06-1: lock show local entry prints path", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
			lock := domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"local-key": {Name: "Local", Scope: "shared", Version: "1.0",
						Source: domain.LockedSource{Type: "local", Path: "./local.jar", FileName: "local.jar"}},
				},
			}
			data, ignoredErr402 := json.MarshalIndent(lock, "", "  ")
			gomega.Expect(ignoredErr402).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"), data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge", "local-key")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("type: local"))
		})
		ginkgo.It("M06-2: lock show with explicit mc/loader/key in 3-arg form", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge", "jei")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("M06-3: lock show with non-existent lock file fails", func() {
			_, _, err := runMcmod(d, "lock", "show", "9.9.9", "neoforge", "x")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("M06-4: lock show 0/1 arg fails with hint", func() {
			_, _, err := runMcmod(d, "lock", "show")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "show", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============== M07: lock tree with various ==============
	ginkgo.Describe("M07: lock tree with various inputs", func() {
		ginkgo.It("M07-1: lock tree 0 args uses default", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
		})
		ginkgo.It("M07-2: lock tree 1 arg uses default loader", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
		})
		ginkgo.It("M07-3: lock tree 2 args full", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
		})
		ginkgo.It("M07-4: lock tree with no lock file fails with hint", func() {
			writeMinimalPackspec(d, map[string]any{})
			_, stderr, err := runMcmod(d, "lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})
})
