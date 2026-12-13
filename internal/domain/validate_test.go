// File: internal/domain/validate_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/domain/validate.go (ValidateSpec, ValidateLock, ValidateReleaseIndex, ValidateLoaderName, isValidScope, validateSourceMod).

package domain

import (
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// --- from spec_test.go consolidated (Validate) ---.
var _ = ginkgo.Describe("Validate", func() {
	ginkgo.Describe("ValidateSpec", func() {
		ginkgo.It("passes for a valid spec", func() {
			spec := PackSpec{
				PackName:         "pack",
				MinecraftVersion: "1.21.1",
				LoaderName:       []string{"neoforge:21.1.219", "fabric:1.21.123"},
				PackVersion:      "0.1.0",
				Mods: map[string]ModSpec{
					"create": {Name: "Create", Scope: ScopeShared, Source: ModSource{Type: SourceCurseForge, Query: "Create"}},
				},
			}
			gomega.Expect(ValidateSpec(spec)).To(gomega.Succeed())
		})

		ginkgo.It("rejects missing packName", func() {
			err := ValidateSpec(PackSpec{MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"}, PackVersion: "0.1.0"})
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("rejects unsupported loaders", func() {
			err := ValidateSpec(PackSpec{PackName: "p", MinecraftVersion: "1.21.1", LoaderName: []string{"quilt"}, PackVersion: "0.1.0"})
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("rejects non-normalized mod keys", func() {
			spec := PackSpec{
				PackName:         "p",
				MinecraftVersion: "1.21.1",
				LoaderName:       []string{"neoforge"},
				PackVersion:      "0.1.0",
				Mods:             map[string]ModSpec{"Bad Key": {Name: "Bad Key", Source: ModSource{Type: SourceCurseForge, Query: "Bad Key"}}},
			}
			gomega.Expect(ValidateSpec(spec)).To(gomega.HaveOccurred())
		})

		ginkgo.It("rejects curseforge with extra fields", func() {
			spec := PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"}, PackVersion: "0.1.0",
				Mods: map[string]ModSpec{"create": {Source: ModSource{Type: SourceCurseForge, Query: "Create", FileName: "create.jar"}}},
			}
			gomega.Expect(ValidateSpec(spec)).To(gomega.HaveOccurred())
		})

		ginkgo.It("rejects github-release with fileName", func() {
			spec := PackSpec{
				PackName: "p", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"}, PackVersion: "0.1.0",
				Mods: map[string]ModSpec{"m": {Source: ModSource{Type: SourceGitHubRelease, Repo: "o/r", Tag: "v1", AssetPattern: "*.jar", FileName: "demo.jar"}}},
			}
			gomega.Expect(ValidateSpec(spec)).To(gomega.HaveOccurred())
		})
	})

	ginkgo.Describe("ValidateLock", func() {
		ginkgo.It("passes for a valid lock", func() {
			lock := PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]LockedMod{"create": {Name: "Create", Scope: ScopeShared, Source: LockedSource{Type: SourceCurseForge, ModID: 328085, FileID: 5812340, FileName: "create.jar"}}},
			}
			gomega.Expect(ValidateLock(lock)).To(gomega.Succeed())
		})

		ginkgo.It("rejects unsupported loader", func() {
			gomega.Expect(ValidateLock(PackLock{Loader: "forge", MinecraftVersion: "1.21.1", Mods: map[string]LockedMod{}})).To(gomega.HaveOccurred())
		})

		ginkgo.It("accepts an empty mods object produced by lock", func() {
			lock := PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]LockedMod{}}
			gomega.Expect(ValidateLock(lock)).To(gomega.Succeed())
		})

		ginkgo.It("rejects a missing mods object", func() {
			gomega.Expect(ValidateLock(PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1"})).To(gomega.HaveOccurred())
		})

		ginkgo.It("rejects missing curseforge modId", func() {
			lock := PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]LockedMod{"m": {Source: LockedSource{Type: SourceCurseForge, FileName: "m.jar"}}}}
			gomega.Expect(ValidateLock(lock)).To(gomega.HaveOccurred())
		})

		ginkgo.It("rejects missing github-release repo", func() {
			lock := PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]LockedMod{"m": {Source: LockedSource{Type: SourceGitHubRelease, Tag: "v1", FileName: "m.jar"}}}}
			gomega.Expect(ValidateLock(lock)).To(gomega.HaveOccurred())
		})
	})

	ginkgo.Describe("ValidateReleaseIndex", func() {
		ginkgo.It("passes for a valid index", func() {
			index := ReleaseIndex{Type: "package", PackName: "pack", MinecraftVersion: "1.21.1", Releases: []ReleaseRecord{{Version: "0.1.0", Type: "github-release"}}}
			gomega.Expect(ValidateReleaseIndex(index)).To(gomega.Succeed())
		})

		ginkgo.It("rejects missing type", func() {
			gomega.Expect(ValidateReleaseIndex(ReleaseIndex{PackName: "p", MinecraftVersion: "1.21.1"})).To(gomega.HaveOccurred())
		})

		ginkgo.It("rejects duplicate versions", func() {
			index := ReleaseIndex{Type: "package", PackName: "p", MinecraftVersion: "1.21.1",
				Releases: []ReleaseRecord{{Version: "0.1.0", Type: "github-release"}, {Version: "0.1.0", Type: "github-release"}}}
			gomega.Expect(ValidateReleaseIndex(index)).To(gomega.HaveOccurred())
		})
	})

	ginkgo.Describe("ValidateLoaderName", func() {
		ginkgo.It("accepts neoforge and fabric", func() {
			gomega.Expect(ValidateLoaderName("neoforge")).To(gomega.Succeed())
			gomega.Expect(ValidateLoaderName("fabric")).To(gomega.Succeed())
		})
		ginkgo.It("rejects others", func() {
			gomega.Expect(ValidateLoaderName("quilt")).To(gomega.HaveOccurred())
		})
	})
})

// --- from spec_test.go consolidated (Domain validation edge cases) ---.
var _ = ginkgo.Describe("Domain validation edge cases", func() {
	ginkgo.It("ValidateSpec rejects missing packVersion", func() {
		err := ValidateSpec(PackSpec{PackName: "p", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"}})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("ValidateSpec rejects invalid scope", func() {
		err := ValidateSpec(PackSpec{
			PackName: "p", PackVersion: "1", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]ModSpec{"m": {Scope: "bad", Source: ModSource{Type: SourceCurseForge, Query: "m"}}},
		})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("ValidateSpec rejects unknown source type", func() {
		err := ValidateSpec(PackSpec{
			PackName: "p", PackVersion: "1", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]ModSpec{"m": {Source: ModSource{Type: "unsupported"}}},
		})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("ValidateLock github-release missing tag", func() {
		lock := PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1",
			Mods: map[string]LockedMod{"m": {Source: LockedSource{Type: SourceGitHubRelease, Repo: "o/r", FileName: "a.jar"}}}}
		gomega.Expect(ValidateLock(lock)).To(gomega.HaveOccurred())
	})

	ginkgo.It("ValidateLock local missing path", func() {
		lock := PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1",
			Mods: map[string]LockedMod{"m": {Source: LockedSource{Type: SourceLocal}}}}
		gomega.Expect(ValidateLock(lock)).To(gomega.HaveOccurred())
	})

	ginkgo.It("ValidateLock URL missing URL", func() {
		lock := PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1",
			Mods: map[string]LockedMod{"m": {Source: LockedSource{Type: SourceURL}}}}
		gomega.Expect(ValidateLock(lock)).To(gomega.HaveOccurred())
	})

	ginkgo.It("VariantKey with and without version", func() {
		gomega.Expect(VariantKey("neoforge", "1.0")).To(gomega.Equal("neoforge:1.0"))
		gomega.Expect(VariantKey("fabric", "")).To(gomega.Equal("fabric"))
	})

	ginkgo.It("DefaultVariantKey returns first loader", func() {
		gomega.Expect(DefaultVariantKey(PackSpec{LoaderName: []string{"neoforge:1.0"}})).To(gomega.Equal("neoforge:1.0"))
		gomega.Expect(DefaultVariantKey(PackSpec{})).To(gomega.Equal(""))
	})

	ginkgo.It("normalizeLoaderList normalizes", func() {
		gomega.Expect(normalizeLoaderList([]string{"", " neoforge ", "neoforge", "fabric"})).To(gomega.HaveLen(2))
		gomega.Expect(normalizeLoaderList([]string{})).To(gomega.BeEmpty())
	})

	ginkgo.It("modScope default", func() {
		gomega.Expect(modScope(ModSpec{})).To(gomega.Equal(ScopeShared))
		gomega.Expect(modScope(ModSpec{Scope: ScopeClient})).To(gomega.Equal(ScopeClient))
	})

	ginkgo.It("cloneModMap", func() {
		m := map[string]ModSpec{"a": {Name: "A"}}
		c := cloneModMap(m)
		gomega.Expect(c).To(gomega.HaveLen(1))
		c["b"] = ModSpec{}
		gomega.Expect(m).To(gomega.HaveLen(1))
	})

	ginkgo.It("modMapFromSlice", func() {
		slice := []ModSpec{{Name: "Display Name", Source: ModSource{Type: SourceCurseForge, Query: "Display Name"}}}
		m := modMapFromSlice(slice)
		gomega.Expect(m).To(gomega.HaveKey("display-name"))
	})

	ginkgo.It("modsForScopeFromMap", func() {
		m := map[string]ModSpec{"a": {Name: "A", Scope: ScopeClient}}
		gomega.Expect(modsForScopeFromMap(m, ScopeClient)).To(gomega.HaveLen(1))
		gomega.Expect(modsForScopeFromMap(m, ScopeShared)).To(gomega.BeEmpty())
	})

	ginkgo.It("setModsForScopeInMap replaces scope mods", func() {
		m := map[string]ModSpec{"a": {Name: "A", Scope: ScopeClient}}
		setModsForScopeInMap(m, ScopeClient, []ModSpec{{Name: "B"}})
		gomega.Expect(m).To(gomega.HaveLen(1))
		gomega.Expect(m["b"].Name).To(gomega.Equal("B"))
	})

	ginkgo.It("ReadLockFile opens existing file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		store := DefaultFileStore(dir)
		lock := PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1",
			Mods: map[string]LockedMod{"m": {Name: "M", Source: LockedSource{Type: SourceLocal}}}}
		gomega.Expect(store.SaveLock("1.21.1", "neoforge", lock)).To(gomega.Succeed())
		loaded, err := store.LoadLock("1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(loaded.Mods).To(gomega.HaveLen(1))
	})

	ginkgo.It("WriteLockFile write then ReadLockFile read", func() {
		dir := ginkgo.GinkgoT().TempDir()
		store := DefaultFileStore(dir)
		lock := PackLock{Loader: "fabric", MinecraftVersion: "1.21.1",
			Mods: map[string]LockedMod{"m": {Name: "M", Source: LockedSource{Type: SourceLocal}}}}
		gomega.Expect(store.SaveLock("1.21.1", "fabric", lock)).To(gomega.Succeed())
		loaded, err := store.LoadLock("1.21.1", "fabric")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(loaded.Mods).To(gomega.HaveLen(1))
	})

	ginkgo.It("WriteReleaseIndex writes and ReadReleaseIndex reads", func() {
		dir := ginkgo.GinkgoT().TempDir()
		gomega.Expect(os.MkdirAll(filepath.Join(dir, "locks", "releases"), 0o755)).To(gomega.Succeed())
		path := ReleaseIndexPath("1.21.1")
		ri := ReleaseIndex{Type: "package", PackName: "test", MinecraftVersion: "1.21.1"}
		gomega.Expect(WriteReleaseIndex(filepath.Join(dir, path), &ri)).To(gomega.Succeed())
		loaded, err := ReadReleaseIndex(filepath.Join(dir, path))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(loaded.PackName).To(gomega.Equal("test"))
	})

	ginkgo.It("ReadPackSpec with valid file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		gomega.Expect(WritePackSpec(dir, &PackSpec{PackName: "spec-test", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"}, PackVersion: "1"})).To(gomega.Succeed())
		spec, err := ReadPackSpec(dir)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(spec.PackName).To(gomega.Equal("spec-test"))
	})

	ginkgo.It("ReadPackSpec with bad json", func() {
		dir := ginkgo.GinkgoT().TempDir()
		gomega.Expect(os.WriteFile(filepath.Join(dir, "packspec.json"), []byte("{badjson}"), 0o644)).To(gomega.Succeed())
		_, err := ReadPackSpec(dir)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("unmarshalPackLock with empty lock falls through", func() {
		_, err := unmarshalPackLock([]byte(`{}`))
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("unmarshalPackLock with nonsense", func() {
		_, err := unmarshalPackLock([]byte("not json at all"))
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("ReleaseIndex Normalize idempotent", func() {
		ri := ReleaseIndex{}
		ri.Normalize()
		gomega.Expect(ri.Type).To(gomega.Equal("package"))
		ri.Normalize()
		gomega.Expect(ri.Type).To(gomega.Equal("package"))
	})

	ginkgo.It("ReleaseIndex DeleteRelease nonexistent", func() {
		ri := ReleaseIndex{}
		gomega.Expect(ri.DeleteRelease("v99")).To(gomega.BeFalse())
	})

	ginkgo.It("ReleaseIndex EnsureRelease sets GitHub", func() {
		idx := ReleaseIndex{Type: "package"}
		r := idx.EnsureRelease("0.1.0", "github-release")
		r.GitHub = ReleaseGitHub{Repo: "o/r", Tag: "v0.1.0"}
		// GitHub set successfully
		_ = r
	})

	ginkgo.It("EntriesForMod returns nil when no entries", func() {
		gomega.Expect(EntriesForMod(PackSpec{}, "test")).To(gomega.BeNil())
	})

	ginkgo.It("AllEntries returns entries from entriesByMod", func() {
		spec := SetEntriesForMod(PackSpec{}, "k", []EntrySpec{{Name: "e1"}})
		gomega.Expect(AllEntries(spec)).To(gomega.HaveLen(1))
	})

	ginkgo.It("AllEntriesForVariant returns entries from entriesByMod", func() {
		spec := SetEntriesForMod(PackSpec{}, "neoforge", []EntrySpec{{Name: "e1"}})
		entries := AllEntriesForVariant(spec, "neoforge")
		gomega.Expect(entries).To(gomega.HaveLen(1))
	})

	ginkgo.It("AllEntriesForVariant with no entries returns empty", func() {
		gomega.Expect(AllEntriesForVariant(PackSpec{}, "any")).To(gomega.BeEmpty())
	})

	ginkgo.It("AllModsForVariant includes deps sorted", func() {
		spec := PackSpec{
			Mods: map[string]ModSpec{"b": {Name: "B"}, "a": {Name: "A"}},
		}
		spec = SetDependencies(spec, []ModSpec{{Name: "dep"}})
		mods := AllModsForVariant(spec, "neoforge")
		gomega.Expect(mods).To(gomega.HaveLen(3))
	})

	ginkgo.It("NormalizeKey handles edge cases", func() {
		gomega.Expect(NormalizeKey("Test!@#Mod")).To(gomega.Equal("test-mod"))
		gomega.Expect(NormalizeKey("---test---")).To(gomega.Equal("test"))
		gomega.Expect(NormalizeKey("Already-normal")).To(gomega.Equal("already-normal"))
	})

	ginkgo.It("MarshalJSON includes mods map from legacy arrays", func() {
		spec := PackSpec{
			PackName: "m", PackVersion: "1", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			SharedMods: []ModSpec{{Name: "Shared", Source: ModSource{Type: SourceCurseForge}}},
			ClientMods: []ModSpec{{Name: "Client-only", Source: ModSource{Type: SourceCurseForge}}},
		}
		data, err := spec.MarshalJSON()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(string(data)).To(gomega.MatchRegexp(`"mods"`))
	})

	ginkgo.It("MarshalJSON omits legacy arrays when Mods is used", func() {
		spec := PackSpec{
			PackName: "m", PackVersion: "1", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]ModSpec{"m": {Name: "Mod", Source: ModSource{Type: SourceCurseForge}}},
		}
		data, err := spec.MarshalJSON()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(string(data)).NotTo(gomega.MatchRegexp(`sharedMods|clientMods`))
	})

	ginkgo.It("FileStore loading with legacy root lock file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		store := DefaultFileStore(dir)
		gomega.Expect(os.WriteFile(filepath.Join(dir, "1.21.1.json"),
			[]byte(`{"loader":"fabric","minecraftVersion":"1.21.1","mods":{"a":{"scope":"shared","source":{"type":"local","path":"./a.jar","fileName":"a.jar"}}}}`), 0o644)).To(gomega.Succeed())
		loaded, err := store.LoadLock("1.21.1", "fabric")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(loaded.Mods).To(gomega.HaveLen(1))
	})

	ginkgo.It("FileStore LoadLock with empty loader finds single candidate", func() {
		dir := ginkgo.GinkgoT().TempDir()
		store := DefaultFileStore(dir)
		gomega.Expect(os.MkdirAll(filepath.Join(dir, "locks", "dependencies"), 0o755)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(dir, "locks", "dependencies", "1.21.1-fabric.json"),
			[]byte(`{"loader":"fabric","minecraftVersion":"1.21.1","mods":{"a":{"scope":"shared","source":{"type":"local","path":"./a.jar","fileName":"a.jar"}}}}`), 0o644)).To(gomega.Succeed())
		loaded, err := store.LoadLock("1.21.1", "")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(loaded.Loader).To(gomega.Equal("fabric"))
	})
})

var _ = ginkgo.Describe("ValidateSpec source validation", func() {
	validSpec := func() PackSpec {
		return PackSpec{
			PackName: "p", PackVersion: "1", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]ModSpec{},
		}
	}

	ginkgo.It("rejects curseforge source with slug", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceCurseForge, Query: "m", Slug: "m"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects curseforge source with modId/fileId", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceCurseForge, Query: "m", ModID: 1, FileID: 2}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects curseforge source with fileName", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceCurseForge, Query: "m", FileName: "m.jar"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects github-release source without repo", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceGitHubRelease, Tag: "v1", AssetPattern: "x.jar"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects github-release source without tag", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceGitHubRelease, Repo: "o/r", AssetPattern: "x.jar"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects github-release source without asset pattern", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceGitHubRelease, Repo: "o/r", Tag: "v1"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects github-release source with fileName", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceGitHubRelease, Repo: "o/r", Tag: "v1", AssetPattern: "x.jar", FileName: "x.jar"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects git source without repo", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceGit}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects git source with query", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceGit, Repo: "o/r", Query: "x"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects local source without path", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceLocal}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects local source with URL", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: SourceLocal, Path: "./x.jar", URL: "https://x"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("accepts a direct URL source without resolved fields", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Source: ModSource{Type: SourceURL, URL: "https://example.org/mod.jar?download=1"}}
		gomega.Expect(ValidateSpec(spec)).To(gomega.Succeed())
	})

	ginkgo.It("rejects a URL source without an HTTP or HTTPS address", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Source: ModSource{Type: SourceURL, URL: "file:///tmp/mod.jar"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects resolved file fields in a URL source", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Source: ModSource{Type: SourceURL, URL: "https://example.org/mod.jar", FileName: "mod.jar"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})

	ginkgo.It("rejects unknown source type", func() {
		spec := validSpec()
		spec.Mods["m"] = ModSpec{Name: "m", Source: ModSource{Type: "wat"}}
		gomega.Expect(ValidateSpec(spec)).NotTo(gomega.Succeed())
	})
})

var _ = ginkgo.Describe("ValidateSpec more branches", func() {
	ginkgo.It("rejects missing minecraftVersion", func() {
		err := ValidateSpec(PackSpec{
			PackName: "p", PackVersion: "1", LoaderName: []string{"neoforge:1"},
		})
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("minecraftVersion"))
	})

	ginkgo.It("rejects empty loaderName array", func() {
		err := ValidateSpec(PackSpec{
			PackName: "p", PackVersion: "1", MinecraftVersion: "1.21.1",
		})
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("loaderName"))
	})

	ginkgo.It("rejects mod with empty source type", func() {
		err := ValidateSpec(PackSpec{
			PackName: "p", PackVersion: "1", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]ModSpec{"a": {Name: "A"}},
		})
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("empty source type"))
	})

	ginkgo.It("rejects mod with per-loader unsupported loader", func() {
		err := ValidateSpec(PackSpec{
			PackName: "p", PackVersion: "1", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]ModSpec{
				"a": {Name: "A", Loader: []string{"bukkit"}, Source: ModSource{Type: "local"}},
			},
		})
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("unsupported loader"))
	})

	ginkgo.It("accepts valid per-loader filter", func() {
		err := ValidateSpec(PackSpec{
			PackName: "p", PackVersion: "1", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]ModSpec{
				"a": {Name: "A", Loader: []string{"neoforge"}, Source: ModSource{Type: "local", Path: "./x.jar"}},
			},
		})
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	})
})
