// File: internal/domain/spec_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/domain/spec.go (PackSpec, ModSpec, ModSource, PackVariantSpec).

package domain

import (
	"encoding/json"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (

	// --- from spec_test_58.go (Model) ---.
	_ = ginkgo.Describe("Model", func() {
		ginkgo.Describe("NormalizeModKey", func() {
			ginkgo.It("converts Farmer's Delight to farmers-delight", func() {
				gomega.Expect(NormalizeModKey("Farmer's Delight")).To(gomega.Equal("farmers-delight"))
			})
			ginkgo.It("converts Brewin' And Chewin' to brewin-and-chewin", func() {
				gomega.Expect(NormalizeModKey("Brewin' And Chewin'")).To(gomega.Equal("brewin-and-chewin"))
			})
			ginkgo.It("converts Create Crafts & Additions to create-crafts-additions", func() {
				gomega.Expect(NormalizeModKey("Create Crafts & Additions")).To(gomega.Equal("create-crafts-additions"))
			})
			ginkgo.It("converts Greenhouse Config to greenhouse-config", func() {
				gomega.Expect(NormalizeModKey("Greenhouse Config")).To(gomega.Equal("greenhouse-config"))
			})
		})

		ginkgo.Describe("NormalizeKey", func() {
			ginkgo.It("also converts properly", func() {
				gomega.Expect(NormalizeKey("Farmer's Delight")).To(gomega.Equal("farmers-delight"))
			})
		})

		ginkgo.Describe("PackSpec JSON round-trip", func() {
			ginkgo.It("preserves loaderName array", func() {
				data := []byte(`{"packName":"demo","minecraftVersion":"1.21.1","loaderName":["neoforge","fabric"],"loaderVersion":"21.1.219","packVersion":"0.1.0"}`)
				var spec PackSpec
				err := json.Unmarshal(data, &spec)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(spec.LoaderName).To(gomega.HaveLen(2))
				gomega.Expect(spec.LoaderName[0]).To(gomega.Equal("neoforge"))
				gomega.Expect(spec.LoaderNameIsArray).To(gomega.BeTrue())
			})

			ginkgo.It("marshal produces unified mods map", func() {
				spec := PackSpec{
					PackName:         "demo",
					MinecraftVersion: "1.21.1",
					LoaderName:       []string{"neoforge"},
					PackVersion:      "0.1.0",
					SharedMods: []ModSpec{{
						Name:  "Farmer's Delight",
						Scope: ScopeShared,
						Source: ModSource{
							Type:  SourceCurseForge,
							Query: "Farmer's Delight",
						},
					}},
				}
				data, err := json.Marshal(spec)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(string(data)).To(gomega.ContainSubstring(`"mods":{"farmers-delight"`))
				gomega.Expect(string(data)).NotTo(gomega.ContainSubstring("sharedMods"))
			})

			ginkgo.It("handles ModSource AssetPatternByLoader", func() {
				src := ModSource{
					Type: SourceGitHubRelease,
					AssetPatternByLoader: map[string]string{
						"fabric":   "demo-fabric.jar",
						"neoforge": "demo-neoforge.jar",
					},
				}
				data, err := json.Marshal(src)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())

				var decoded ModSource
				err = json.Unmarshal(data, &decoded)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(decoded.SelectedAssetPattern("neoforge")).To(gomega.Equal("demo-neoforge.jar"))
				gomega.Expect(decoded.SelectedAssetPattern("fabric")).To(gomega.Equal("demo-fabric.jar"))
				gomega.Expect(decoded.SelectedAssetPattern("quilt")).NotTo(gomega.BeEmpty())
			})
		})

		ginkgo.Describe("Loader helpers", func() {
			ginkgo.It("LoaderEntries returns parsed entries", func() {
				spec := PackSpec{LoaderName: []string{"neoforge:21.1.219", "fabric:1.21.123"}}
				entries := LoaderEntries(spec)
				gomega.Expect(entries).To(gomega.HaveLen(2))
				gomega.Expect(entries[0].Name).To(gomega.Equal("neoforge"))
				gomega.Expect(entries[0].Version).To(gomega.Equal("21.1.219"))
				gomega.Expect(entries[1].Name).To(gomega.Equal("fabric"))
				gomega.Expect(entries[1].Version).To(gomega.Equal("1.21.123"))
			})

			ginkgo.It("PrimaryLoaderName and version", func() {
				spec := PackSpec{LoaderName: []string{"neoforge:21.1.219", "fabric:1.21.123"}}
				gomega.Expect(PrimaryLoaderName(spec)).To(gomega.Equal("neoforge"))
				gomega.Expect(PrimaryLoaderVersion(spec)).To(gomega.Equal("21.1.219"))
				gomega.Expect(PrimaryLoaderName(PackSpec{})).To(gomega.Equal(""))
			})

			ginkgo.It("LoaderVersionFor", func() {
				spec := PackSpec{LoaderName: []string{"neoforge:21.1.219"}}
				gomega.Expect(LoaderVersionFor(spec, "fabric")).To(gomega.Equal(""))
				gomega.Expect(LoaderVersionFor(spec, "neoforge")).To(gomega.Equal("21.1.219"))
			})

			ginkgo.It("LoaderMatches", func() {
				spec := PackSpec{LoaderName: []string{"neoforge"}}
				gomega.Expect(LoaderMatches(spec, "neoforge")).To(gomega.BeTrue())
				gomega.Expect(LoaderMatches(spec, "quilt")).To(gomega.BeFalse())
			})

			ginkgo.It("ParseLoaderName splits correctly", func() {
				n, v := ParseLoaderName("neoforge:21.1.219")
				gomega.Expect(n).To(gomega.Equal("neoforge"))
				gomega.Expect(v).To(gomega.Equal("21.1.219"))
				n, v = ParseLoaderName("fabric")
				gomega.Expect(n).To(gomega.Equal("fabric"))
				gomega.Expect(v).To(gomega.Equal(""))
			})
		})

		ginkgo.Describe("ModsForScope and Mods helpers", func() {
			ginkgo.It("ModsForScope returns mods by scope", func() {
				spec := PackSpec{
					Mods: map[string]ModSpec{
						"a": {Name: "A", Scope: ScopeShared},
						"b": {Name: "B", Scope: ScopeClient},
					},
				}
				shared := ModsForScope(spec, ScopeShared)
				gomega.Expect(shared).To(gomega.HaveLen(1))
				gomega.Expect(shared[0].Name).To(gomega.Equal("A"))
			})

			ginkgo.It("Mods returns all mods", func() {
				spec := PackSpec{Mods: map[string]ModSpec{"a": {Name: "A"}}}
				gomega.Expect(Mods(spec)).To(gomega.HaveLen(1))
			})

			ginkgo.It("SetMods replaces all mods", func() {
				spec := SetMods(PackSpec{}, []ModSpec{{Name: "One", Scope: ScopeShared, Source: ModSource{Type: SourceCurseForge, Query: "One"}}})
				gomega.Expect(spec.Mods).To(gomega.HaveLen(1))
				gomega.Expect(spec.Mods["one"].Name).To(gomega.Equal("One"))
			})
		})

		ginkgo.Describe("Release index", func() {
			ginkgo.It("Normalize sets type to package", func() {
				idx := ReleaseIndex{}
				idx.Normalize()
				gomega.Expect(idx.Type).To(gomega.Equal("package"))
			})

			ginkgo.It("EnsureRelease creates or finds records", func() {
				idx := ReleaseIndex{Type: "package"}
				r := idx.EnsureRelease("0.1.0", "github-release")
				gomega.Expect(r.Version).To(gomega.Equal("0.1.0"))
				gomega.Expect(idx.Releases).To(gomega.HaveLen(1))

				// EnsureRelease of existing returns same version
				r2 := idx.EnsureRelease("0.1.0", "snapshot")
				gomega.Expect(r2.Version).To(gomega.Equal("0.1.0"))
				gomega.Expect(idx.Releases).To(gomega.HaveLen(1))
			})

			ginkgo.It("SetArtifact and ArtifactFor work correctly", func() {
				idx := ReleaseIndex{}
				r := idx.EnsureRelease("1.0", "release")
				r.SetArtifact("neoforge", "client", "releases/v1.0/client.zip")
				r.SetArtifact("neoforge", "server", "releases/v1.0/server.zip")
				gomega.Expect(r.ArtifactFor("neoforge", "client")).To(gomega.Equal("releases/v1.0/client.zip"))
				gomega.Expect(r.ArtifactFor("neoforge", "server")).To(gomega.Equal("releases/v1.0/server.zip"))
				gomega.Expect(r.ArtifactFor("neoforge", "both")).To(gomega.Equal("releases/v1.0/client.zip"))
			})

			ginkgo.It("RemoveArtifact clears a target", func() {
				idx := ReleaseIndex{}
				r := idx.EnsureRelease("1.0", "release")
				r.SetArtifact("neoforge", "client", "client.zip")
				r.RemoveArtifact("neoforge", "client")
				gomega.Expect(r.ArtifactFor("neoforge", "client")).To(gomega.Equal(""))
			})

			ginkgo.It("DeleteRelease removes a release", func() {
				idx := ReleaseIndex{Releases: []ReleaseRecord{{Version: "0.1.0", Type: "release"}}}
				gomega.Expect(idx.DeleteRelease("0.1.0")).To(gomega.BeTrue())
				gomega.Expect(idx.Releases).To(gomega.BeEmpty())
				gomega.Expect(idx.DeleteRelease("0.1.0")).To(gomega.BeFalse())
			})
		})

		ginkgo.Describe("VariantKey, ArtifactBaseName, BaseName", func() {
			ginkgo.It("VariantKey includes version", func() {
				gomega.Expect(VariantKey("neoforge", "21.1.219")).To(gomega.Equal("neoforge:21.1.219"))
			})
			ginkgo.It("VariantKey without version", func() {
				gomega.Expect(VariantKey("neoforge", "")).To(gomega.Equal("neoforge"))
			})
			ginkgo.It("ArtifactBaseName builds correct name", func() {
				spec := PackSpec{PackName: "pack", ServerPackName: "server-pack"}
				name := ArtifactBaseName(spec, "1.21.1", "neoforge", "21.1", "client")
				gomega.Expect(name).To(gomega.Equal("pack-1.21.1-neoforge-21.1-client"))
			})
			ginkgo.It("ArtifactBaseName uses server name for server target", func() {
				spec := PackSpec{PackName: "pack", ServerPackName: "srv-pack"}
				name := ArtifactBaseName(spec, "1.21.1", "neoforge", "21.1", "server")
				gomega.Expect(name).To(gomega.Equal("srv-pack-1.21.1-neoforge-21.1-server"))
			})
			ginkgo.It("BaseName uses primary loader", func() {
				spec := PackSpec{PackName: "test", LoaderName: []string{"fabric:1.21.123"}}
				gomega.Expect(BaseName(spec, "1.21.1", "0.1.0", "client")).To(gomega.Equal("test-1.21.1-fabric-1.21.123-client"))
			})
		})

		ginkgo.Describe("Dependencies helpers", func() {
			ginkgo.It("SetDependencies updates dependencies", func() {
				spec := SetDependencies(PackSpec{}, []ModSpec{{Name: "dep", Source: ModSource{Type: SourceCurseForge, Query: "dep"}}})
				gomega.Expect(spec.Dependencies).To(gomega.HaveLen(1))
				gomega.Expect(Dependencies(spec)).To(gomega.HaveLen(1))
			})
		})

		ginkgo.Describe("EntriesForMod", func() {
			ginkgo.It("returns entries by mod key", func() {
				spec := SetEntriesForMod(PackSpec{}, "mod1", []EntrySpec{{Name: "e1", ArtifactName: "e1.zip", Target: "both"}})
				entries := EntriesForMod(spec, "mod1")
				gomega.Expect(entries).To(gomega.HaveLen(1))
				gomega.Expect(entries[0].Name).To(gomega.Equal("e1"))
			})
		})

		ginkgo.Describe("EntryIndex", func() {
			ginkgo.It("finds entry in entriesByMod", func() {
				spec := SetEntriesForMod(PackSpec{}, "mod1", []EntrySpec{{Name: "entry", ArtifactName: "entry.zip"}})
				e, ok := EntryIndex(spec, "entry")
				gomega.Expect(ok).To(gomega.BeTrue())
				gomega.Expect(e.ArtifactName).To(gomega.Equal("entry.zip"))
			})
			ginkgo.It("returns false for missing", func() {
				_, ok := EntryIndex(PackSpec{}, "nonexistent")
				gomega.Expect(ok).To(gomega.BeFalse())
			})
		})

		ginkgo.Describe("AllMods", func() {
			ginkgo.It("returns mods when Mods is populated", func() {
				spec := PackSpec{Mods: map[string]ModSpec{"a": {Name: "A"}}}
				gomega.Expect(AllMods(spec)).To(gomega.HaveLen(1))
			})
		})

		ginkgo.Describe("AllEntries", func() {
			ginkgo.It("returns all entries", func() {
				spec := SetEntriesForMod(PackSpec{}, "k", []EntrySpec{{Name: "e1"}})
				gomega.Expect(AllEntries(spec)).To(gomega.HaveLen(1))
			})
		})

		ginkgo.Describe("AllModsForVariant", func() {
			ginkgo.It("includes deps and mods ordered", func() {
				spec := PackSpec{
					Mods: map[string]ModSpec{
						"alpha": {Name: "Alpha", Scope: ScopeShared},
						"beta":  {Name: "Beta", Scope: ScopeShared},
					},
				}
				mods := AllModsForVariant(spec, "neoforge")
				gomega.Expect(mods).To(gomega.HaveLen(2))
			})
		})

		ginkgo.Describe("FileNameForURL", func() {
			ginkgo.It("extracts file name and query stripping", func() {
				gomega.Expect(FileNameForURL("https://ex.com/file.jar?q=1", "fall")).To(gomega.Equal("file.jar"))
			})
			ginkgo.It("returns fallback for empty URL", func() {
				gomega.Expect(FileNameForURL("", "fallback")).To(gomega.Equal("fallback"))
			})
		})

		ginkgo.Describe("UnmarshalJSON legacy loaderName", func() {
			ginkgo.It("handles string loaderName", func() {
				data := []byte(`{"packName":"test","packVersion":"1","minecraftVersion":"1.21.1","loaderName":"neoforge:21.1"}`)
				var spec PackSpec
				err := spec.UnmarshalJSON(data)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(spec.LoaderName).To(gomega.HaveLen(1))
				gomega.Expect(spec.LoaderName[0]).To(gomega.Equal("neoforge:21.1"))
				gomega.Expect(spec.LoaderNameIsArray).To(gomega.BeFalse())
			})
			ginkgo.It("handles no loaderName field", func() {
				data := []byte(`{"packName":"test","packVersion":"1","minecraftVersion":"1.21.1"}`)
				var spec PackSpec
				err := spec.UnmarshalJSON(data)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(spec.LoaderName).To(gomega.BeEmpty())
			})
		})
	})

	// --- from spec_test_58.go (Domain ModSource UnmarshalJSON additional cases) ---.
	_ = ginkgo.Describe("Domain ModSource UnmarshalJSON additional cases", func() {
		ginkgo.It("accepts assetPattern as object", func() {
			data := []byte(`{"type":"github-release","repo":"o/r","tag":"v1","assetPattern":{"neoforge":"x.jar"}}`)
			var ms ModSource
			gomega.Expect(json.Unmarshal(data, &ms)).To(gomega.Succeed())
			gomega.Expect(ms.AssetPattern).To(gomega.Equal(""))
			gomega.Expect(ms.AssetPatternByLoader).To(gomega.HaveKeyWithValue("neoforge", "x.jar"))
		})
		ginkgo.It("accepts assetPattern as string", func() {
			data := []byte(`{"type":"github-release","repo":"o/r","tag":"v1","assetPattern":"x.jar"}`)
			var ms ModSource
			gomega.Expect(json.Unmarshal(data, &ms)).To(gomega.Succeed())
			gomega.Expect(ms.AssetPattern).To(gomega.Equal("x.jar"))
		})
		ginkgo.It("parses with fileName field", func() {
			data := []byte(`{"type":"curseforge","fileName":"a.jar","modId":1,"fileId":2}`)
			var ms ModSource
			gomega.Expect(json.Unmarshal(data, &ms)).To(gomega.Succeed())
			gomega.Expect(ms.FileName).To(gomega.Equal("a.jar"))
			gomega.Expect(ms.ModID).To(gomega.Equal(1))
		})
		ginkgo.It("falls through when assetPattern key absent", func() {
			data := []byte(`{"type":"local","path":"./x.jar"}`)
			var ms ModSource
			gomega.Expect(json.Unmarshal(data, &ms)).To(gomega.Succeed())
			gomega.Expect(ms.Path).To(gomega.Equal("./x.jar"))
		})
	})

	_ = ginkgo.Describe("ModSource URL helpers", func() {
		ginkgo.It("SelectedAssetPattern returns the per-loader override when present", func() {
			s := ModSource{AssetPattern: "default.jar", AssetPatternByLoader: map[string]string{
				"neoforge": "neoforge.jar",
			}}
			gomega.Expect(s.SelectedAssetPattern("neoforge")).To(gomega.Equal("neoforge.jar"))
		})

		ginkgo.It("SelectedAssetPattern falls back to the first map entry for unknown loaders", func() {
			s := ModSource{AssetPatternByLoader: map[string]string{
				"neoforge": "neoforge.jar",
			}}
			gomega.Expect(s.SelectedAssetPattern("fabric")).To(gomega.Equal("neoforge.jar"))
		})

		ginkgo.It("SelectedAssetPattern returns AssetPattern when no map is set", func() {
			s := ModSource{AssetPattern: "default.jar"}
			gomega.Expect(s.SelectedAssetPattern("neoforge")).To(gomega.Equal("default.jar"))
		})

		ginkgo.It("RenderURL returns the literal URL when set", func() {
			s := ModSource{URL: "https://literal/x.jar"}
			gomega.Expect(s.RenderURL(0, 0, "", "", "")).To(gomega.Equal("https://literal/x.jar"))
		})

		ginkgo.It("RenderURL expands the URLPattern when no literal URL is set", func() {
			s := ModSource{URLPattern: "https://x/{mcVersion}/m.jar"}
			gomega.Expect(s.RenderURL(0, 0, "m.jar", "1.0", "1.21.1")).To(gomega.Equal("https://x/1.21.1/m.jar"))
		})

		ginkgo.It("RenderURL returns empty when neither URL nor URLPattern is set", func() {
			s := ModSource{}
			gomega.Expect(s.RenderURL(0, 0, "", "", "")).To(gomega.BeEmpty())
		})
	})

	_ = ginkgo.Describe("ModSource UnmarshalJSON", func() {
		ginkgo.It("unmarshals with no assetPattern via the primary path", func() {
			data := []byte(`{"type":"local","path":"./x.jar","fileName":"x.jar"}`)
			var s ModSource
			gomega.Expect(json.Unmarshal(data, &s)).To(gomega.Succeed())
			gomega.Expect(s.Type).To(gomega.Equal("local"))
			gomega.Expect(s.Path).To(gomega.Equal("./x.jar"))
		})

		ginkgo.It("unmarshals assetPattern as a string fallback", func() {
			data := []byte(`{"type":"github-release","repo":"o/r","tag":"v1","assetPattern":"single.jar"}`)
			var s ModSource
			gomega.Expect(json.Unmarshal(data, &s)).To(gomega.Succeed())
			gomega.Expect(s.AssetPattern).To(gomega.Equal("single.jar"))
		})

		ginkgo.It("unmarshals assetPatternByLoader object fallback", func() {
			data := []byte(`{"type":"github-release","repo":"o/r","tag":"v1","assetPattern":{"fabric":"f.jar","neoforge":"n.jar"}}`)
			var s ModSource
			gomega.Expect(json.Unmarshal(data, &s)).To(gomega.Succeed())
			gomega.Expect(s.AssetPatternByLoader["fabric"]).To(gomega.Equal("f.jar"))
			gomega.Expect(s.AssetPatternByLoader["neoforge"]).To(gomega.Equal("n.jar"))
		})
	})
)
