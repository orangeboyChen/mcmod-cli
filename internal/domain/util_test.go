// File: internal/domain/util_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/domain/util.go (ParseLoaderName, splitLoaderSpec, LoaderEntries, ArtifactBaseName, VariantKey, etc.).

package domain

import (
	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (

	// --- from spec_test.go consolidated (Domain splitLoaderSpec) ---.
	_ = ginkgo.Describe("Domain splitLoaderSpec", func() {
		ginkgo.It("splits name:version", func() {
			n, v := splitLoaderSpec("neoforge:21.1.219")
			gomega.Expect(n).To(gomega.Equal("neoforge"))
			gomega.Expect(v).To(gomega.Equal("21.1.219"))
		})
		ginkgo.It("returns whole string for no colon", func() {
			n, v := splitLoaderSpec("neoforge")
			gomega.Expect(n).To(gomega.Equal("neoforge"))
			gomega.Expect(v).To(gomega.Equal(""))
		})
		ginkgo.It("handles empty", func() {
			n, v := splitLoaderSpec("")
			gomega.Expect(n).To(gomega.Equal(""))
			gomega.Expect(v).To(gomega.Equal(""))
		})
	})

	// --- from spec_test.go consolidated (FinalEdge) ---.
	_ = ginkgo.Describe("FinalEdge", func() {
		ginkgo.It("MarshalJSON with ClientMods+ServerMods builds mods", func() {
			spec := PackSpec{PackName: "e", MinecraftVersion: "1.21.1", LoaderName: []string{"fabric"}, PackVersion: "1",
				ClientMods: []ModSpec{{Name: "Client", Scope: "client", Source: ModSource{Type: SourceCurseForge, Query: "C"}}},
				ServerMods: []ModSpec{{Name: "Server", Scope: "server", Source: ModSource{Type: SourceCurseForge, Query: "S"}}},
			}
			data, err := spec.MarshalJSON()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.MatchRegexp(`"mods"`))
		})
		ginkgo.It("MarshalJSON with only SharedMods", func() {
			spec := PackSpec{PackName: "s", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"}, PackVersion: "1",
				SharedMods: []ModSpec{{Name: "Shared", Source: ModSource{Type: SourceCurseForge, Query: "S"}}}}
			data, err := spec.MarshalJSON()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.MatchRegexp(`"mods"`))
		})
		ginkgo.It("ValidateLock missing loader", func() {
			gomega.Expect(ValidateLock(PackLock{MinecraftVersion: "1.21.1", Mods: map[string]LockedMod{}})).To(gomega.HaveOccurred())
		})
		ginkgo.It("ValidateReleaseIndex missing release type", func() {
			gomega.Expect(ValidateReleaseIndex(ReleaseIndex{Type: "package", PackName: "p", MinecraftVersion: "1.21.1",
				Releases: []ReleaseRecord{{Version: "0.1.0"}}})).To(gomega.HaveOccurred())
		})
		ginkgo.It("AllEntriesForVariant empty entriesByMod", func() {
			spec := PackSpec{}
			gomega.Expect(AllEntriesForVariant(spec, "k")).To(gomega.BeEmpty())
		})
		ginkgo.It("EntriesForMod nil entriesByMod", func() {
			spec := PackSpec{}
			gomega.Expect(EntriesForMod(spec, "k")).To(gomega.BeNil())
		})
		ginkgo.It("AllMods empty", func() {
			gomega.Expect(AllMods(PackSpec{})).To(gomega.BeEmpty())
		})
		ginkgo.It("AllEntries empty", func() {
			gomega.Expect(AllEntries(PackSpec{})).To(gomega.BeEmpty())
		})
	})

	_ = ginkgo.Describe("Loader entry helpers", func() {
		ginkgo.It("ParseLoaderName handles name and name:version", func() {
			n, v := ParseLoaderName("neoforge")
			gomega.Expect(n).To(gomega.Equal("neoforge"))
			gomega.Expect(v).To(gomega.BeEmpty())

			n, v = ParseLoaderName("neoforge:21.0.0")
			gomega.Expect(n).To(gomega.Equal("neoforge"))
			gomega.Expect(v).To(gomega.Equal("21.0.0"))
		})

		ginkgo.It("LoaderEntries returns one entry per loader", func() {
			entries := LoaderEntries(PackSpec{LoaderName: []string{"neoforge:21.0.0", "fabric:0.15"}})
			gomega.Expect(entries).To(gomega.HaveLen(2))
			gomega.Expect(entries[0].Name).To(gomega.Equal("neoforge"))
			gomega.Expect(entries[1].Name).To(gomega.Equal("fabric"))
		})

		ginkgo.It("LoaderEntries preserves all loader entries verbatim", func() {
			entries := LoaderEntries(PackSpec{LoaderName: []string{"neoforge:21.0.0", "neoforge:21.0.0"}})
			gomega.Expect(entries).To(gomega.HaveLen(2))
		})

		ginkgo.It("PrimaryLoaderName and PrimaryLoaderVersion return the first loader", func() {
			spec := PackSpec{LoaderName: []string{"neoforge:21.0.0"}}
			gomega.Expect(PrimaryLoaderName(spec)).To(gomega.Equal("neoforge"))
			gomega.Expect(PrimaryLoaderVersion(spec)).To(gomega.Equal("21.0.0"))
		})

		ginkgo.It("PrimaryLoaderName is empty when no loaders are configured", func() {
			gomega.Expect(PrimaryLoaderName(PackSpec{})).To(gomega.BeEmpty())
			gomega.Expect(PrimaryLoaderVersion(PackSpec{})).To(gomega.BeEmpty())
		})

		ginkgo.It("LoaderVersionFor returns the version matching the loader name", func() {
			spec := PackSpec{LoaderName: []string{"neoforge:21.0.0", "fabric:0.15"}}
			gomega.Expect(LoaderVersionFor(spec, "neoforge")).To(gomega.Equal("21.0.0"))
			gomega.Expect(LoaderVersionFor(spec, "fabric")).To(gomega.Equal("0.15"))
			gomega.Expect(LoaderVersionFor(spec, "quilt")).To(gomega.BeEmpty())
		})

		ginkgo.It("LoaderMatches matches either exact or prefixed-with-'-' entries", func() {
			spec := PackSpec{LoaderName: []string{"neoforge:21.0.0"}}
			gomega.Expect(LoaderMatches(spec, "neoforge")).To(gomega.BeTrue())
			gomega.Expect(LoaderMatches(spec, "fabric")).To(gomega.BeFalse())
		})

		ginkgo.It("VariantKey and DefaultVariantKey round-trip", func() {
			gomega.Expect(VariantKey("neoforge", "21.1")).To(gomega.Equal("neoforge:21.1"))
			gomega.Expect(DefaultVariantKey(PackSpec{LoaderName: []string{"neoforge:21.1"}})).To(gomega.Equal("neoforge:21.1"))
		})

		ginkgo.It("ArtifactBaseName joins pack name and version", func() {
			spec := PackSpec{PackName: "p"}
			gomega.Expect(ArtifactBaseName(spec, "1.21.1", "neoforge", "21.0.0", "client")).To(gomega.ContainSubstring("p"))
		})

		ginkgo.It("BaseName returns the right form for client and server", func() {
			spec := PackSpec{PackName: "p", ServerPackName: "ps"}
			gomega.Expect(BaseName(spec, "1.21.1", "1.0", "client")).To(gomega.ContainSubstring("p"))
			gomega.Expect(BaseName(spec, "1.21.1", "1.0", "server")).To(gomega.ContainSubstring("ps"))
		})
	})

	_ = ginkgo.Describe("Mod collection helpers", func() {
		specWithMods := func() PackSpec {
			return PackSpec{Mods: map[string]ModSpec{
				"shared-mod": {Name: "shared-mod", Scope: ScopeShared},
				"client-mod": {Name: "client-mod", Scope: ScopeClient},
				"server-mod": {Name: "server-mod", Scope: ScopeServer},
			}}
		}

		ginkgo.It("ModsForScope returns mods in the requested scope", func() {
			spec := specWithMods()
			shared := ModsForScope(spec, ScopeShared)
			gomega.Expect(shared).To(gomega.HaveLen(1))
			gomega.Expect(shared[0].Name).To(gomega.Equal("shared-mod"))
		})

		ginkgo.It("Mods returns every mod across all scopes", func() {
			gomega.Expect(Mods(specWithMods())).To(gomega.HaveLen(3))
		})

		ginkgo.It("Dependencies returns the top-level spec.Dependencies", func() {
			spec := PackSpec{Dependencies: []ModSpec{{Name: "a"}, {Name: "b"}}}
			deps := Dependencies(spec)
			gomega.Expect(deps).To(gomega.HaveLen(2))
		})

		ginkgo.It("SetDependencies sets the top-level Dependencies field", func() {
			updated := SetDependencies(PackSpec{}, []ModSpec{{Name: "x"}})
			gomega.Expect(updated.Dependencies).To(gomega.HaveLen(1))
			gomega.Expect(updated.Dependencies[0].Name).To(gomega.Equal("x"))
		})

		ginkgo.It("SetModsForScope replaces the entire mod map with the new scope's mods", func() {
			spec := specWithMods()
			updated := SetModsForScope(spec, ScopeClient, []ModSpec{{Name: "new-client"}})
			// The set rewrites the mod map; old shared/server entries are dropped
			// from the map and the new client entry is normalized.
			gomega.Expect(updated.Mods).To(gomega.HaveLen(1))
			expectKey := NormalizeKey("new-client")
			_, ok := updated.Mods[expectKey]
			gomega.Expect(ok).To(gomega.BeTrue())
		})

		ginkgo.It("SetMods replaces the entire mod map", func() {
			spec := specWithMods()
			updated := SetMods(spec, []ModSpec{{Name: "only"}})
			gomega.Expect(Mods(updated)).To(gomega.HaveLen(1))
		})

		ginkgo.It("EntryIndex returns false when no variants are configured", func() {
			_, ok := EntryIndex(PackSpec{}, "jei")
			gomega.Expect(ok).To(gomega.BeFalse())
		})

		ginkgo.It("EntryIndex returns false for an unknown mod key", func() {
			_, ok := EntryIndex(PackSpec{}, "missing")
			gomega.Expect(ok).To(gomega.BeFalse())
		})

		ginkgo.It("FileNameForURL derives a filename from a URL", func() {
			gomega.Expect(FileNameForURL("https://x.example/mod.jar", "")).To(gomega.Equal("mod.jar"))
			gomega.Expect(FileNameForURL("https://x.example/path/mod.jar?ver=1", "")).To(gomega.ContainSubstring("mod.jar"))
		})

		ginkgo.It("FileNameForURL returns the fallback for an empty URL", func() {
			gomega.Expect(FileNameForURL("", "fallback.jar")).To(gomega.Equal("fallback.jar"))
		})

		ginkgo.It("ExpandURLPattern fills in placeholders", func() {
			got := ExpandURLPattern("mod-{modId}-{mcVersion}.jar", 1, 2, "m.jar", "1.0", "1.21.1")
			gomega.Expect(got).To(gomega.ContainSubstring("mod-1-1.21.1.jar"))
		})

		ginkgo.It("ExpandURLPattern produces a ForgeCDN fileId4 layout for long file ids", func() {
			got := ExpandURLPattern("files/{fileId4}/{fileName}", 1, 8240058, "m.jar", "1.0", "1.21.1")
			gomega.Expect(got).To(gomega.Equal("files/8240/58/m.jar"))
		})

		ginkgo.It("DefaultCurseForgeURL produces the standard edge CDN path", func() {
			gomega.Expect(DefaultCurseForgeURL(8263584, "sable-neoforge-1.21.1-2.0.3.jar")).To(gomega.Equal("https://edge.forgecdn.net/files/8263/584/sable-neoforge-1.21.1-2.0.3.jar"))
		})
	})

	_ = ginkgo.Describe("EntryIndex and AllEntries via Variants", func() {
		ginkgo.It("EntryIndex finds the mod by name in a variant", func() {
			spec := PackSpec{
				Variants: map[string]PackVariantSpec{
					"neoforge:21.0.0": {
						LoaderName: []string{"neoforge:21.0.0"},
						Mods:       []ModSpec{{Name: "jei"}},
					},
				},
			}
			e, ok := EntryIndex(spec, "jei")
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(e.Name).To(gomega.Equal("jei"))
		})

		ginkgo.It("AllEntries returns all entries across variants when no entriesByMod or Mods are set", func() {
			spec := PackSpec{
				Variants: map[string]PackVariantSpec{
					"neoforge:21.0.0": {Mods: []ModSpec{{Name: "a"}, {Name: "b"}}},
				},
			}
			entries := AllEntries(spec)
			gomega.Expect(entries).To(gomega.HaveLen(2))
		})
	})

	_ = ginkgo.Describe("AllMods and AllModsForVariant branches", func() {
		ginkgo.It("AllMods returns mods from spec.Mods", func() {
			spec := PackSpec{
				Mods: map[string]ModSpec{
					"a": {Name: "A"},
					"b": {Name: "B"},
				},
			}
			mods := AllMods(spec)
			gomega.Expect(mods).To(gomega.HaveLen(2))
		})

		ginkgo.It("AllMods falls back to variants when Mods is empty", func() {
			spec := PackSpec{
				Variants: map[string]PackVariantSpec{
					"v1": {LoaderName: []string{"neoforge"}, Mods: []ModSpec{{Name: "x"}, {Name: "y"}}},
				},
			}
			mods := AllMods(spec)
			gomega.Expect(mods).To(gomega.HaveLen(2))
		})

		ginkgo.It("AllModsForVariant returns main mods and dependencies", func() {
			spec := PackSpec{
				Mods:         map[string]ModSpec{"a": {Name: "A"}},
				Dependencies: []ModSpec{{Name: "D"}},
			}
			mods := AllModsForVariant(spec, "v1")
			gomega.Expect(mods).ToNot(gomega.BeEmpty())
		})

		ginkgo.It("AllModsForVariant returns nil for unknown variant", func() {
			spec := PackSpec{}
			gomega.Expect(AllModsForVariant(spec, "v1")).To(gomega.BeNil())
		})

		ginkgo.It("SetMods normalizes keys and falls back to Name when key is empty", func() {
			mods := []ModSpec{{Name: "Farmer's Delight"}, {Name: ""}}
			spec := SetMods(PackSpec{}, mods)
			gomega.Expect(spec.Mods).To(gomega.HaveKey("farmers-delight"))
		})

		ginkgo.It("SetModsForScope sets scope on each mod in the unified map", func() {
			spec := SetModsForScope(PackSpec{}, ScopeClient, []ModSpec{{Name: "B"}})
			gomega.Expect(spec.Mods).To(gomega.HaveKey("b"))
			gomega.Expect(spec.Mods["b"].Scope).To(gomega.Equal(ScopeClient))
		})

		ginkgo.It("ModsForScope returns empty slice for unknown scope", func() {
			spec := PackSpec{}
			gomega.Expect(ModsForScope(spec, "unknown")).To(gomega.BeEmpty())
		})

		ginkgo.It("FileNameForURL extracts last segment", func() {
			gomega.Expect(FileNameForURL("https://example.com/path/file.jar", "")).To(gomega.Equal("file.jar"))
		})

		ginkgo.It("FileNameForURL with empty input returns fallback", func() {
			gomega.Expect(FileNameForURL("", "fallback")).To(gomega.Equal("fallback"))
		})
	})

	_ = ginkgo.Describe("EntryIndex and entriesByMod", func() {
		ginkgo.It("EntryIndex returns entry from entriesByMod when present", func() {
			spec := PackSpec{}
			spec = SetEntriesForMod(spec, "k", []EntrySpec{{Name: "k"}})
			e, ok := EntryIndex(spec, "k")
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(e.Name).To(gomega.Equal("k"))
		})

		ginkgo.It("EntryIndex returns false when no match", func() {
			spec := PackSpec{Mods: map[string]ModSpec{"x": {Name: "x"}}}
			_, ok := EntryIndex(spec, "missing")
			gomega.Expect(ok).To(gomega.BeFalse())
		})

		ginkgo.It("modMapFromSlice handles duplicates by keeping last", func() {
			mods := []ModSpec{{Name: "A", Scope: ScopeShared}, {Name: "A", Scope: ScopeClient}}
			m := modMapFromSlice(mods)
			gomega.Expect(m).To(gomega.HaveLen(1))
			gomega.Expect(m["a"].Scope).To(gomega.Equal(ScopeClient))
		})
	})
)
