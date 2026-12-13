// File: test/e2e/integration2_test.go
// Created: 2026-12-09
// Description: End-to-end integration tests that use the real project
// packspec.json (21 mods across curseforge / github-release / local) and the
// real mcmod binary to exercise every command and subcommand.

package test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

// copyProjectPackSpec copies the real project packspec.json into a temp
// directory so tests can run against the real modlist.
func copyProjectPackSpec(_ ginkgo.GinkgoTInterface, dst string) {
	root, err := os.Getwd()
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	src := filepath.Join(root, "..", "..", "packspec.json")
	if _, err := os.Stat(src); err != nil {
		src = filepath.Join(root, "packspec.json")
	}
	in, err := os.ReadFile(src)
	gomega.Expect(err).NotTo(gomega.HaveOccurred(), "read project packspec.json")
	gomega.Expect(os.WriteFile(filepath.Join(dst, "packspec.json"), in, 0o600)).To(gomega.Succeed())
}

// copyExampleWorkspace creates a deterministic three-mod workspace for end-to-end tests.
func copyExampleWorkspace(_ ginkgo.GinkgoTInterface, dst string) {
	gomega.Expect(os.WriteFile(filepath.Join(dst, "packspec.json"), []byte(`{
  "packName": "e2e",
  "serverPackName": "e2e-server",
  "packVersion": "0.1.0",
  "minecraftVersion": "1.21.1",
  "loaderName": ["neoforge:21.1.219"],
  "mods": {
    "create": {"name": "Create", "scope": "shared", "source": {"type": "curseforge", "query": "Create"}},
    "jei": {"name": "Just Enough Items", "scope": "client", "source": {"type": "curseforge", "query": "Just Enough Items"}},
    "server-enhanced": {"name": "Server Enhanced Mod", "scope": "server", "source": {"type": "github-release", "repo": "orangeboyChen/mc-server-enhanced-mod", "tag": "v1.4.2", "assetPattern": "serverenhancedmod-1.21.1-*.jar"}}
  }
}`), 0o600)).To(gomega.Succeed())
	lock := &domain.PackLock{Loader: "neoforge", LoaderVersion: "21.1.219", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{
		"create":          {Name: "Create", Version: "6.0.0", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 328085, FileID: 5812340, FileName: "create-1.21.1-neoforge.jar"}},
		"jei":             {Name: "Just Enough Items", Version: "19.21.0.247", Scope: "client", Source: domain.LockedSource{Type: "curseforge", ModID: 238222, FileID: 5812400, FileName: "jei-1.21.1-neoforge.jar"}},
		"server-enhanced": {Name: "Server Enhanced Mod", Version: "1.4.2", Scope: "server", Source: domain.LockedSource{Type: "github-release", Repo: "orangeboyChen/mc-server-enhanced-mod", Tag: "v1.4.2", AssetName: "serverenhancedmod-1.21.1-neoforge.jar", FileName: "serverenhancedmod-1.21.1-neoforge.jar"}},
	}}
	writeLockFile(dst, "1.21.1", "neoforge", lock)
	writeReleaseIndexFile(dst, &domain.ReleaseIndex{Type: "package", PackName: "e2e", MinecraftVersion: "1.21.1", Releases: []domain.ReleaseRecord{{Version: "0.1.0", Type: "github-release", GitHub: domain.ReleaseGitHub{Repo: "orangeboyChen/mc-e2e", Tag: "v0.1.0", Name: "e2e 0.1.0"}, Artifact: map[string]domain.ReleaseArtifactSet{"neoforge": {Client: "releases/v0.1.0/e2e-1.21.1-neoforge-21.1.219-client.zip", Server: "releases/v0.1.0/e2e-server-1.21.1-neoforge-21.1.219-server.zip"}}}}})
	seedCachedJar(filepath.Join(dst, ".mcmod", "cache", "curseforge", "328085", "5812340", "create-1.21.1-neoforge.jar"))
	seedCachedJar(filepath.Join(dst, ".mcmod", "cache", "curseforge", "238222", "5812400", "jei-1.21.1-neoforge.jar"))
	seedCachedJar(filepath.Join(dst, ".mcmod", "cache", "github-release", "orangeboyChen", "mc-server-enhanced-mod", "v1.4.2", "serverenhancedmod-1.21.1-neoforge.jar"))
}

// runMcmodWithEnv runs mcmod with explicit env overrides (used to test
// CURSEFORGE_API_KEY resolution order).
func runMcmodWithEnv(dir string, env []string, args ...string) (stdoutText, stderrText string, runErr error) {
	cmd := exec.Command(mcmodBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

var _ = ginkgo.Describe("Integration2: real packspec coverage", func() {
	var d string

	ginkgo.BeforeEach(func() {
		d = ginkgo.GinkgoT().TempDir()
	})

	// ============== J01: list against real 21-mod packspec ==============
	ginkgo.Describe("J01: list against real packspec", func() {
		ginkgo.It("J01-1: list prints all 21 mods from real packspec", func() {
			copyProjectPackSpec(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			expectedNames := []string{
				"Farmer's Delight", "Create", "Create Crafts",
				"Create Aeronautics", "Brewin", "My Nether",
				"Barbeque", "CasualnessDelight", "Corn Delight",
				"Cuisine Delight", "Curtain", "End's Delight", "Exposure",
				"Kotlin for Forge", "Mysterious Mountain Lib", "Pineapple Delight",
				"Sable", "Ube's Delight", "Greenhouse Config", "Just Enough Items", "MC Server Enhanced Mod",
			}
			for _, k := range expectedNames {
				gomega.Expect(stdout).To(gomega.ContainSubstring(k), "missing mod display name %s in list", k)
			}
		})
		ginkgo.It("J01-2: list groups by scope with shared, client, server", func() {
			copyProjectPackSpec(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Server]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Client]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Shared]"))
		})
		ginkgo.It("J01-3: list shows github-release and curseforge source tags", func() {
			copyProjectPackSpec(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[github-release]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[curseforge]"))
		})
		ginkgo.It("J01-4: list reports missing packspec with hint", func() {
			_, stderr, err := runMcmod(d, "list")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== J02: validate real packspec ==============
	ginkgo.Describe("J02: validate real packspec", func() {
		ginkgo.It("J02-1: validate accepts real packspec via default path", func() {
			copyProjectPackSpec(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "validate")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("J02-2: validate --spec accepts real packspec by path", func() {
			copyProjectPackSpec(ginkgo.GinkgoT(), d)
			sp := filepath.Join(d, "packspec.json")
			stdout, _, err := runMcmod(d, "validate", "--spec", sp)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("J02-3: validate --spec rejects missing path with hint", func() {
			_, stderr, err := runMcmod(d, "validate", "--spec", "/no/such/file.json")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== J03: validate --lock with various lock files ==============
	ginkgo.Describe("J03: validate --lock with various lock files", func() {
		ginkgo.It("J03-1: validate --lock accepts a valid lock", func() {
			copyProjectPackSpec(ginkgo.GinkgoT(), d)
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
			lock := domain.PackLock{
				Loader: "neoforge", LoaderVersion: "21.1.219",
				MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1.0", Scope: "shared",
						Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			path := filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json")
			data, ignoredErr179 := json.MarshalIndent(lock, "", "  ")
			gomega.Expect(ignoredErr179).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(path, data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "validate", "--lock", path)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("J03-2: validate --lock rejects malformed JSON", func() {
			path := filepath.Join(d, "broken.json")
			gomega.Expect(os.WriteFile(path, []byte("not-json"), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate", "--lock", path)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J03-3: validate --lock rejects missing file", func() {
			_, stderr, err := runMcmod(d, "validate", "--lock", "/no/such/lock.json")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== J04: validate --release-index ==============
	ginkgo.Describe("J04: validate --release-index", func() {
		ginkgo.It("J04-1: validate --release-index accepts valid file", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "releases"), 0o750)).To(gomega.Succeed())
			ri := domain.ReleaseIndex{
				Type: "package", PackName: "p", MinecraftVersion: "1.21.1",
				Releases: []domain.ReleaseRecord{{Version: "0.1.0", Type: "github-release"}},
			}
			path := filepath.Join(d, "locks", "releases", "1.21.1.json")
			data, ignoredErr207 := json.MarshalIndent(ri, "", "  ")
			gomega.Expect(ignoredErr207).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(path, data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "validate", "--release-index", path)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("valid"))
		})
		ginkgo.It("J04-2: validate --release-index rejects malformed JSON", func() {
			path := filepath.Join(d, "broken.json")
			gomega.Expect(os.WriteFile(path, []byte("{not-json"), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate", "--release-index", path)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J04-3: validate --release-index rejects missing file", func() {
			_, stderr, err := runMcmod(d, "validate", "--release-index", "/no/such/ri.json")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== J05: validate --spec with bad fields ==============
	ginkgo.Describe("J05: validate --spec with bad fields", func() {
		ginkgo.It("J05-1: validate --spec rejects missing packName", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"]
			}`), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J05-2: validate --spec rejects missing minecraftVersion", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "p", "packVersion": "0.1.0",
				"loaderName": ["neoforge:21.1.219"]
			}`), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J05-3: validate --spec rejects missing loaderName", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "p", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1"
			}`), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============== J06: lock with real 21-mod packspec ==============
	ginkgo.Describe("J06: lock writes real 21-mod spec", func() {
		ginkgo.It("J06-1: lock without spec fails with hint", func() {
			_, stderr, err := runMcmod(d, "lock")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("J06-2: lock with empty mods writes empty map", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "e", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"]
			}`), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "lock", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, err := os.ReadFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring(`"mods": {}`))
		})
		ginkgo.It("J06-3: lock with unsupported loader prints hint to stderr", func() {
			copyProjectPackSpec(ginkgo.GinkgoT(), d)
			_, stderr, err := runMcmod(d, "lock", "1.21.1", "unsupported-loader")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== J07: tree against real packspec + real lock ==============
	ginkgo.Describe("J07: tree against real workspace", func() {
		ginkgo.It("J07-1: tree alias reads example lock and prints all mods", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "tree")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("Create"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("Just Enough Items"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("Server Enhanced"))
		})
		ginkgo.It("J07-2: lock tree with explicit args", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
		})
		ginkgo.It("J07-3: tree with no lock fails with hint", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "p", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"]
			}`), 0o600)).To(gomega.Succeed())
			_, stderr, err := runMcmod(d, "tree")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("J07-4: lock tree with 0 args uses default mc/loader", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("1.21.1"))
		})
		ginkgo.It("J07-5: lock tree with 1 arg uses default loader", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "tree", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("1.21.1"))
		})
	})

	// ============== J08: lock list with example lock ==============
	ginkgo.Describe("J08: lock list with example workspace", func() {
		ginkgo.It("J08-1: lock list shows all three scope sections", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "list", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Server]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Client]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Shared]"))
		})
		ginkgo.It("J08-2: lock list (no args) uses default mc/loader", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("lock 1.21.1 neoforge"))
		})
		ginkgo.It("J08-3: lock list with empty mods prints (empty) three times", func() {
			gomega.Expect(os.MkdirAll(filepath.Join(d, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
			lock := domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}}
			data, ignoredErr342 := json.MarshalIndent(lock, "", "  ")
			gomega.Expect(ignoredErr342).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.WriteFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"), data, 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "lock", "list", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			occurrences := strings.Count(stdout, "(empty)")
			gomega.Expect(occurrences).To(gomega.Equal(3))
		})
		ginkgo.It("J08-4: lock list fails with hint when file is missing", func() {
			_, stderr, err := runMcmod(d, "lock", "list", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
	})

	// ============== J09: lock show with example lock ==============
	ginkgo.Describe("J09: lock show with example workspace", func() {
		ginkgo.It("J09-1: lock show with no key dumps full JSON", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal([]byte(stdout), &l)).To(gomega.Succeed())
			gomega.Expect(l.Loader).To(gomega.Equal("neoforge"))
		})
		ginkgo.It("J09-2: lock show with key prints scope/source", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge", "create")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("scope: shared"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("source:"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("type: curseforge"))
		})
		ginkgo.It("J09-3: lock show with missing key fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge", "no-such-key")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J09-4: lock show with 0 or 1 arg fails", func() {
			_, _, err := runMcmod(d, "lock", "show")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "show", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J09-5: lock show with missing lock file fails", func() {
			_, _, err := runMcmod(d, "lock", "show", "9.9.9", "neoforge", "k")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============== J10: lock add/update/delete round-trip ==============
	ginkgo.Describe("J10: lock add/update/delete with example workspace", func() {
		ginkgo.It("J10-1: lock add curseforge writes mod-id and file-id", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "cfkey",
				"--name", "CF", "--version", "1.0", "--scope", "shared",
				"--source", "curseforge",
				"--mod-id", "111111", "--file-id", "222222", "--file-name", "cf.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr400 := os.ReadFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr400).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal(data, &l)).To(gomega.Succeed())
			gomega.Expect(l.Mods["cfkey"].Source.ModID).To(gomega.Equal(111111))
			gomega.Expect(l.Mods["cfkey"].Source.FileID).To(gomega.Equal(222222))
		})
		ginkgo.It("J10-2: lock add github-release writes repo/tag/assetName", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "ghkey",
				"--name", "GH", "--version", "1.0", "--scope", "shared",
				"--source", "github-release",
				"--repo", "o/r", "--tag", "v1.0", "--asset-name", "gh.jar", "--file-name", "gh.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr413 := os.ReadFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr413).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal(data, &l)).To(gomega.Succeed())
			gomega.Expect(l.Mods["ghkey"].Source.Repo).To(gomega.Equal("o/r"))
			gomega.Expect(l.Mods["ghkey"].Source.Tag).To(gomega.Equal("v1.0"))
			gomega.Expect(l.Mods["ghkey"].Source.AssetName).To(gomega.Equal("gh.jar"))
		})
		ginkgo.It("J10-3: lock add local writes path and fileName", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "lckey",
				"--name", "LC", "--version", "1.0", "--scope", "shared",
				"--source", "local",
				"--path", "./mods/lc.jar", "--file-name", "lc.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr427 := os.ReadFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr427).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal(data, &l)).To(gomega.Succeed())
			gomega.Expect(l.Mods["lckey"].Source.Path).To(gomega.Equal("./mods/lc.jar"))
			gomega.Expect(l.Mods["lckey"].Source.FileName).To(gomega.Equal("lc.jar"))
		})
		ginkgo.It("J10-4: lock add duplicate key fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "create",
				"--source", "curseforge", "--mod-id", "1", "--file-id", "1", "--file-name", "x.jar")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J10-5: lock add creates new lock file when missing", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "p", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"]
			}`), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "lock", "add", "1.21.1", "neoforge", "first",
				"--source", "local", "--path", "./a.jar", "--file-name", "a.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr448 := os.ReadFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr448).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal(data, &l)).To(gomega.Succeed())
			gomega.Expect(l.Mods).To(gomega.HaveLen(1))
		})
		ginkgo.It("J10-6: lock update single key changes version", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "update", "1.21.1", "neoforge", "create", "--version", "2.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr457 := os.ReadFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr457).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal(data, &l)).To(gomega.Succeed())
			gomega.Expect(l.Mods["create"].Version).To(gomega.Equal("2.0"))
		})
		ginkgo.It("J10-7: lock update single key without --version still saves", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "update", "1.21.1", "neoforge", "create")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("J10-8: lock update missing key fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "update", "1.21.1", "neoforge", "no-such")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J10-9: lock delete single key keeps other entries", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "delete", "1.21.1", "neoforge", "create")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr476 := os.ReadFile(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(ignoredErr476).NotTo(gomega.HaveOccurred())
			var l domain.PackLock
			gomega.Expect(json.Unmarshal(data, &l)).To(gomega.Succeed())
			gomega.Expect(l.Mods).NotTo(gomega.HaveKey("create"))
			gomega.Expect(l.Mods).To(gomega.HaveKey("jei"))
		})
		ginkgo.It("J10-10: lock delete missing key fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "delete", "1.21.1", "neoforge", "nope")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J10-11: lock delete with no key removes lock file", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "delete", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, "locks", "dependencies", "1.21.1-neoforge.json"))
			gomega.Expect(os.IsNotExist(err)).To(gomega.BeTrue())
		})
		ginkgo.It("J10-12: lock delete with no key/no loader removes all loaders", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "delete", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			entries, ignoredErr498 := os.ReadDir(filepath.Join(d, "locks", "dependencies"))
			gomega.Expect(ignoredErr498).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.BeEmpty())
		})
		ginkgo.It("J10-13: lock add with 0/1/2 args fails", func() {
			_, _, err := runMcmod(d, "lock", "add")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "add", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "add", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J10-14: lock update with 0/1/2 args fails", func() {
			_, _, err := runMcmod(d, "lock", "update")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "update", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "update", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J10-15: lock update single key without lock file fails", func() {
			_, _, err := runMcmod(d, "lock", "update", "9.9.9", "neoforge", "k")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	// ============== J11: lock release set/list/show/delete ==============
	ginkgo.Describe("J11: lock release round-trip", func() {
		ginkgo.It("J11-1: release set writes GitHub metadata to release index", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.2.0", "--repo", "o/r", "--tag", "v0.2.0",
				"--name", "R0.2", "--body", "Body")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr531 := os.ReadFile(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr531).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			gomega.Expect(json.Unmarshal(data, &ri)).To(gomega.Succeed())
			gomega.Expect(ri.Releases).To(gomega.HaveLen(2))
			rec := ri.FindRelease("0.2.0")
			gomega.Expect(rec).NotTo(gomega.BeNil())
			gomega.Expect(rec.GitHub.Repo).To(gomega.Equal("o/r"))
			gomega.Expect(rec.GitHub.Name).To(gomega.Equal("R0.2"))
			gomega.Expect(rec.GitHub.Body).To(gomega.Equal("Body"))
		})
		ginkgo.It("J11-2: release list prints both versions", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.2.0", "--repo", "o/r", "--tag", "v0.2.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout, _, err := runMcmod(d, "lock", "release", "list", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("0.1.0"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("0.2.0"))
		})
		ginkgo.It("J11-3: release show with valid version prints full record", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "release", "show", "1.21.1", "0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("github"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("orangeboyChen/mc-e2e"))
		})
		ginkgo.It("J11-4: release show with missing version fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "show", "1.21.1", "9.9.9")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J11-5: release delete full record removes the index file", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// Per spec 7.4.8 the index file is removed when the last
			// release is deleted; no empty file should remain behind.
			releasePath := filepath.Join(d, "locks", "releases", "1.21.1.json")
			_, statErr := os.Stat(releasePath)
			gomega.Expect(os.IsNotExist(statErr)).To(gomega.BeTrue())
		})
		ginkgo.It("J11-6: release delete with 0 args fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "delete")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J11-7: release delete with 1 arg fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J11-8: release delete single client artifact keeps server", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr587 := os.ReadFile(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr587).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			gomega.Expect(json.Unmarshal(data, &ri)).To(gomega.Succeed())
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Client).To(gomega.BeEmpty())
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Server).NotTo(gomega.BeEmpty())
		})
		ginkgo.It("J11-9: release delete single server artifact keeps client", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr597 := os.ReadFile(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr597).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			gomega.Expect(json.Unmarshal(data, &ri)).To(gomega.Succeed())
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Server).To(gomega.BeEmpty())
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Client).NotTo(gomega.BeEmpty())
		})
		ginkgo.It("J11-10: release delete with --target both clears both", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "delete", "1.21.1", "0.1.0", "neoforge", "--target", "both")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr607 := os.ReadFile(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr607).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			gomega.Expect(json.Unmarshal(data, &ri)).To(gomega.Succeed())
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Client).To(gomega.BeEmpty())
			gomega.Expect(ri.Releases[0].Artifact["neoforge"].Server).To(gomega.BeEmpty())
		})
		ginkgo.It("J11-11: release list with no index fails", func() {
			_, _, err := runMcmod(d, "lock", "release", "list", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J11-12: release set with --draft and --prerelease writes flags", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.3.0", "--repo", "o/r", "--tag", "v0.3.0",
				"--draft", "--prerelease")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr623 := os.ReadFile(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr623).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			gomega.Expect(json.Unmarshal(data, &ri)).To(gomega.Succeed())
			rec := ri.FindRelease("0.3.0")
			gomega.Expect(rec).NotTo(gomega.BeNil())
			gomega.Expect(rec.GitHub.Draft).To(gomega.BeTrue())
			gomega.Expect(rec.GitHub.Pre).To(gomega.BeTrue())
		})
		ginkgo.It("J11-13: release set with --artifact-client/--artifact-server writes paths", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.4.0", "--repo", "o/r", "--tag", "v0.4.0",
				"--artifact-client", "client-x.zip", "--artifact-server", "server-x.zip")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr637 := os.ReadFile(filepath.Join(d, "locks", "releases", "1.21.1.json"))
			gomega.Expect(ignoredErr637).NotTo(gomega.HaveOccurred())
			var ri domain.ReleaseIndex
			gomega.Expect(json.Unmarshal(data, &ri)).To(gomega.Succeed())
			rec := ri.FindRelease("0.4.0")
			gomega.Expect(rec).NotTo(gomega.BeNil())
			gomega.Expect(rec.Artifact["neoforge"].Client).To(gomega.Equal("client-x.zip"))
			gomega.Expect(rec.Artifact["neoforge"].Server).To(gomega.Equal("server-x.zip"))
		})
		ginkgo.It("J11-14: release set without --repo fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.5.0", "--tag", "v0.5.0")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J11-15: release set without --tag fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.6.0", "--repo", "o/r")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J11-16: release set without --version fails", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			_, _, err := runMcmod(d, "lock", "release", "set", "1.21.1", "neoforge",
				"--repo", "o/r", "--tag", "v1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("J11-17: release show with 0 or 1 arg fails", func() {
			_, _, err := runMcmod(d, "lock", "release", "show")
			gomega.Expect(err).To(gomega.HaveOccurred())
			_, _, err = runMcmod(d, "lock", "release", "show", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})
})
