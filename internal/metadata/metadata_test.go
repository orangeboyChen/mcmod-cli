// File: internal/metadata/metadata_test.go
// Created: 2026-06-20
// Description: Ginkgo tests for internal/metadata/* (jar, fabric, neoforge, identity).

package metadata

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// --- from boost_test.go (Metadata boost) ---.
var _ = ginkgo.Describe("Metadata boost", func() {
	ginkgo.It("ReadJarMetadata on nonexistent file returns error", func() {
		_, err := ReadJarMetadata("/nonexistent/mod.jar")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("DepInfoFromIdentity with colon", func() {
		info := DepInfoFromIdentity("curseforge:create")
		gomega.Expect(info.ModID).To(gomega.Equal("create"))
		gomega.Expect(info.Required).To(gomega.BeTrue())
	})

	ginkgo.It("DepInfoFromIdentity without colon", func() {
		info := DepInfoFromIdentity("simplemod")
		gomega.Expect(info.ModID).To(gomega.Equal("simplemod"))
	})

	ginkgo.It("SourceIdentity basic", func() {
		info := SourceIdentity("curseforge", "12345")
		gomega.Expect(info).To(gomega.Equal("curseforge:12345"))
	})

	ginkgo.It("SourceIdentity github returns github:", func() {
		info := SourceIdentity("github-release", "create")
		gomega.Expect(info).To(gomega.Equal("github:create"))
	})

	ginkgo.It("SourceIdentity default", func() {
		info := SourceIdentity("other", "modid")
		gomega.Expect(info).To(gomega.Equal("modid"))
	})

	ginkgo.It("InternalIdentity basic", func() {
		info := InternalIdentity("neoforge", "create")
		gomega.Expect(info).To(gomega.Equal("neoforge:create"))
	})
})

// --- from coverage_test.go (Metadata) ---.
var _ = ginkgo.Describe("Metadata", func() {
	ginkgo.Describe("SourceIdentity", func() {
		ginkgo.It("formats curseforge identity", func() {
			gomega.Expect(SourceIdentity("curseforge", "12345")).To(gomega.Equal("curseforge:12345"))
		})
		ginkgo.It("formats github identity", func() {
			gomega.Expect(SourceIdentity("github-release", "o/r")).To(gomega.Equal("github:o/r"))
		})
	})

	ginkgo.Describe("InternalIdentity", func() {
		ginkgo.It("formats correctly", func() {
			gomega.Expect(InternalIdentity("neoforge", "test_mod")).To(gomega.Equal("neoforge:test_mod"))
		})
	})

	ginkgo.Describe("Confidence constants", func() {
		ginkgo.It("are defined", func() {
			gomega.Expect(ConfidenceMetadata).To(gomega.Equal(IdentityConfidence("metadata")))
		})
	})

	ginkgo.Describe("parseSimpleTOML", func() {
		ginkgo.It("parses simple key=value", func() {
			data := []byte("modid=\"test\"\nversion=\"1.0\"\n[section]\nk=v\n")
			result := parseSimpleTOML(data)
			gomega.Expect(result["modid"]).To(gomega.Equal("test"))
			gomega.Expect(result["version"]).To(gomega.Equal("1.0"))
		})
	})

	ginkgo.Describe("firstTOMLTableValue", func() {
		// neooforge.mods.toml declares the mod's own id under [[mods]] and
		// every dependency's id under [[dependencies.<modId>]], so both share
		// the key name modId. Only the [[mods]] value identifies the jar.
		const realistic = `modLoader="javafml"
loaderVersion="[1,)"
license="MIT"
[[mods]]
modId="examplemod"
version="1.0.0"
displayName="Example"
[[dependencies.examplemod]]
modId="neoforge"
type="required"
versionRange="[21.0.0,)"
[[dependencies.examplemod]]
modId="jei"
type="required"
versionRange="[19.0.0,)"
`

		ginkgo.It("reads the mod id from [[mods]] and ignores dependency ids", func() {
			value, ok := firstTOMLTableValue([]byte(realistic), "modid", "modId")
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(value).To(gomega.Equal("examplemod"))
		})

		ginkgo.It("matches the lowercase modid spelling", func() {
			value, ok := firstTOMLTableValue([]byte("[[mods]]\nmodid=\"lower\"\n"), "modid", "modId")
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(value).To(gomega.Equal("lower"))
		})

		ginkgo.It("accepts a single-bracket table header", func() {
			value, ok := firstTOMLTableValue([]byte("[mods]\nmodId=\"single\"\n"), "modId")
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(value).To(gomega.Equal("single"))
		})

		ginkgo.It("matches a nested table name", func() {
			value, ok := firstTOMLTableValue([]byte("[[mods.sub]]\nmodId=\"nested\"\n"), "modId")
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(value).To(gomega.Equal("nested"))
		})

		ginkgo.It("returns false when the table is absent", func() {
			_, ok := firstTOMLTableValue([]byte("[[other]]\nmodId=\"nope\"\n"), "modId")
			gomega.Expect(ok).To(gomega.BeFalse())
		})

		ginkgo.It("returns false when the key is absent from the table", func() {
			_, ok := firstTOMLTableValue([]byte("[[mods]]\nversion=\"1.0\"\n"), "modId")
			gomega.Expect(ok).To(gomega.BeFalse())
		})

		ginkgo.It("ignores the key once a later table begins", func() {
			// The dependency table also sets modId; it must not be picked up
			// once we have left [[mods]].
			body := "[[mods]]\nversion=\"1.0\"\n[[dependencies.x]]\nmodId=\"dep\"\n"
			_, ok := firstTOMLTableValue([]byte(body), "modId")
			gomega.Expect(ok).To(gomega.BeFalse())
		})

		ginkgo.It("skips comment lines inside the table", func() {
			body := "[[mods]]\n# modId=\"commented\"\nmodId=\"real\"\n"
			value, ok := firstTOMLTableValue([]byte(body), "modId")
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(value).To(gomega.Equal("real"))
		})
	})

	ginkgo.Describe("ReadNeoForgeMetadata with dependencies", func() {
		ginkgo.It("keeps the [[mods]] id and reports every dependency", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "with-deps.jar")
			f, err := os.Create(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			w := zip.NewWriter(f)
			body := `modLoader="javafml"
loaderVersion="[1,)"
[[mods]]
modId="examplemod"
version="1.0.0"
[[dependencies.examplemod]]
modId="neoforge"
type="required"
versionRange="[21.0.0,)"
[[dependencies.examplemod]]
modId="jei"
type="required"
versionRange="[19.0.0,)"
`
			wr, err := w.Create("META-INF/neoforge.mods.toml")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = wr.Write([]byte(body))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(w.Close()).To(gomega.Succeed())
			gomega.Expect(f.Close()).To(gomega.Succeed())

			info, err := ReadNeoForgeMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.ModID).To(gomega.Equal("examplemod"))
			gomega.Expect(info.Version).To(gomega.Equal("1.0.0"))
			gomega.Expect(info.Dependencies).To(gomega.HaveLen(2))
			gomega.Expect(info.Dependencies[0].ModID).To(gomega.Equal("neoforge"))
			gomega.Expect(info.Dependencies[0].Required).To(gomega.BeTrue())
			gomega.Expect(info.Dependencies[1].ModID).To(gomega.Equal("jei"))
			gomega.Expect(info.Dependencies[1].Ref).To(gomega.Equal("[19.0.0,)"))
		})
	})

	ginkgo.Describe("DepInfoFromIdentity", func() {
		ginkgo.It("splits on colon", func() {
			gomega.Expect(DepInfoFromIdentity("cf:123").ModID).To(gomega.Equal("123"))
		})
		ginkgo.It("handles bare id", func() {
			gomega.Expect(DepInfoFromIdentity("bare").ModID).To(gomega.Equal("bare"))
		})
	})

	ginkgo.Describe("ParseFabricDepends", func() {
		ginkgo.It("parses dependencies", func() {
			deps := ParseFabricDepends([]byte(`{"fapi":"*"}`))
			gomega.Expect(deps).To(gomega.HaveLen(1))
			gomega.Expect(deps[0].ModID).To(gomega.Equal("fapi"))
		})
		ginkgo.It("returns empty for nil", func() {
			gomega.Expect(ParseFabricDepends(nil)).To(gomega.BeEmpty())
		})
	})

	ginkgo.Describe("ReadNeoForgeMetadata", func() {
		ginkgo.It("reads from a real zip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "neo.jar")
			writeJarEntry(jar, "META-INF/neoforge.mods.toml", []byte("modid=\"neotest\"\nversion=\"2.0\"\n"))
			info, err := ReadNeoForgeMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.ModID).To(gomega.Equal("neotest"))
			gomega.Expect(info.Version).To(gomega.Equal("2.0"))
		})
		ginkgo.It("reads from alt mods.toml path", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "neo-alt.jar")
			writeJarEntry(jar, "META-INF/mods.toml", []byte("modid=\"altmod\"\n"))
			info, err := ReadNeoForgeMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.ModID).To(gomega.Equal("altmod"))
		})
		ginkgo.It("fails on non-zip file", func() {
			_, err := ReadNeoForgeMetadata("/nonexistent.jar")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	ginkgo.Describe("ReadFabricMetadata", func() {
		ginkgo.It("reads from a real zip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "fabric.jar")
			writeJarEntry(jar, "fabric.mod.json", []byte(`{"id":"fabtest","version":"3.0","depends":{"lib-a":"*"}}`))
			info, err := ReadFabricMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.ModID).To(gomega.Equal("fabtest"))
			gomega.Expect(info.Version).To(gomega.Equal("3.0"))
			gomega.Expect(info.Dependencies).To(gomega.HaveLen(1))
		})
		ginkgo.It("fails on non-zip file", func() {
			_, err := ReadFabricMetadata("/nonexistent.jar")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	ginkgo.Describe("ReadJarMetadata", func() {
		ginkgo.It("auto-detects neoforge", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "auto.jar")
			writeJarEntry(jar, "META-INF/neoforge.mods.toml", []byte("modid=\"auto_mod\"\nversion=\"4.0\"\n"))
			info, err := ReadJarMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.ModID).To(gomega.Equal("auto_mod"))
		})
	})
})

// writeJarEntry writes a jar containing a single entry with the given
// contents, so the specs below can build jars with one call.
func writeJarEntry(path, name string, contents []byte) {
	f, err := os.Create(path)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	w := zip.NewWriter(f)
	wr, err := w.Create(name)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	_, err = wr.Write(contents)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(w.Close()).To(gomega.Succeed())
	gomega.Expect(f.Close()).To(gomega.Succeed())
}

// paddedNeoForgeTOML builds a neoforge.mods.toml whose dependency table is
// pushed past the 32KiB mark by `lines` comment lines.
func paddedNeoForgeTOML(lines int) []byte {
	var b strings.Builder
	b.WriteString("modLoader=\"javafml\"\nloaderVersion=\"[1,)\"\nlicense=\"MIT\"\n")
	b.WriteString("[[mods]]\nmodId=\"bigmod\"\nversion=\"1.0.0\"\ndisplayName=\"Big\"\n")
	for i := 0; i < lines; i++ {
		b.WriteString("# padding to push the dependency table past 32KiB\n")
	}
	b.WriteString("[[dependencies.bigmod]]\nmodId=\"jei\"\n" +
		"type=\"required\"\nversionRange=\"[19.0,)\"\n")
	return []byte(b.String())
}

// writeDualMetadataJar writes a jar carrying META-INF/mods.toml and, when
// withNeoForgeFile is set, META-INF/neoforge.mods.toml with identical
// contents, as Forge -> NeoForge migrations do.
func writeDualMetadataJar(path, modID string, withNeoForgeFile bool) {
	body := "modId=\"" + modID + "\"\nversion=\"1.0\"\n" +
		"[[dependencies." + modID + "]]\nmodId=\"missingdep\"\n" +
		"mandatory=true\nversionRange=\"[1.0,)\"\n"
	f, err := os.Create(path)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	w := zip.NewWriter(f)
	names := []string{"META-INF/mods.toml"}
	if withNeoForgeFile {
		names = append(names, "META-INF/neoforge.mods.toml")
	}
	for _, n := range names {
		wr, err := w.Create(n)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, err = wr.Write([]byte(body))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	}
	gomega.Expect(w.Close()).To(gomega.Succeed())
	gomega.Expect(f.Close()).To(gomega.Succeed())
}

var _ = ginkgo.Describe("jar entry reading", func() {
	ginkgo.Describe("entries larger than 32KiB", func() {
		// A single io.Reader.Read on a deflated zip entry returns at most
		// 32KiB, so a larger entry used to be read only partially. The
		// dependency tables sit at the end of the file and were lost.
		ginkgo.It("reads a neoforge.mods.toml without dropping deps", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "big.jar")
			body := paddedNeoForgeTOML(2000)
			gomega.Expect(len(body)).To(gomega.BeNumerically(">", 32*1024))
			writeJarEntry(jar, "META-INF/neoforge.mods.toml", body)

			info, err := ReadNeoForgeMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// ModID is deliberately not asserted: identity comes from
			// [[mods]] and is covered by the mod-identity specs.
			gomega.Expect(info.Dependencies).To(gomega.HaveLen(1))
			gomega.Expect(info.Dependencies[0].ModID).To(gomega.Equal("jei"))
			gomega.Expect(info.Dependencies[0].Ref).To(gomega.Equal("[19.0,)"))
		})

		ginkgo.It("reads a fabric.mod.json without dropping deps", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "big.jar")
			body := []byte(`{"id":"bigf","version":"1.0","pad":"` +
				strings.Repeat("x", 60000) + `","depends":{"jei":"*"}}`)
			gomega.Expect(len(body)).To(gomega.BeNumerically(">", 32*1024))
			writeJarEntry(jar, "fabric.mod.json", body)

			info, err := ReadFabricMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.ModID).To(gomega.Equal("bigf"))
			gomega.Expect(info.Version).To(gomega.Equal("1.0"))
			gomega.Expect(info.Dependencies).To(gomega.HaveLen(1))
			gomega.Expect(info.Dependencies[0].ModID).To(gomega.Equal("jei"))
		})

		ginkgo.It("reads both small and large entries through the dispatcher", func() {
			dir := ginkgo.GinkgoT().TempDir()
			small := filepath.Join(dir, "small.jar")
			large := filepath.Join(dir, "large.jar")
			writeJarEntry(small, "META-INF/neoforge.mods.toml", paddedNeoForgeTOML(0))
			writeJarEntry(large, "META-INF/neoforge.mods.toml", paddedNeoForgeTOML(2000))

			for name, jar := range map[string]string{"small": small, "large": large} {
				info, err := ReadJarMetadata(jar)
				gomega.Expect(err).NotTo(gomega.HaveOccurred(), name)
				gomega.Expect(info.Dependencies).To(gomega.HaveLen(1), name)
			}
		})

		ginkgo.It("readZipEntry returns the full entry for a large file", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "blob.jar")
			payload := make([]byte, 200000)
			for i := range payload {
				payload[i] = byte(i % 251)
			}
			writeJarEntry(jar, "blob.bin", payload)

			r, err := zip.OpenReader(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ginkgo.DeferCleanup(func() { gomega.Expect(r.Close()).To(gomega.Succeed()) })
			gomega.Expect(r.File).To(gomega.HaveLen(1))
			got, err := readZipEntry(r.File[0])
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(got).To(gomega.Equal(payload))
		})

		ginkgo.It("readZipEntry handles an empty entry", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "empty.jar")
			writeJarEntry(jar, "empty.txt", nil)

			r, err := zip.OpenReader(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ginkgo.DeferCleanup(func() { gomega.Expect(r.Close()).To(gomega.Succeed()) })
			gomega.Expect(r.File).To(gomega.HaveLen(1))
			got, err := readZipEntry(r.File[0])
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(got).To(gomega.BeEmpty())
		})
	})

	ginkgo.Describe("jars carrying both metadata files", func() {
		// Forge -> NeoForge migrations often ship both files with identical
		// contents. Only one may be parsed, otherwise every dependency is
		// counted twice and each owner is listed twice in the report.
		ginkgo.It("counts each dependency once when both files are present", func() {
			jar := filepath.Join(ginkgo.GinkgoT().TempDir(), "dual.jar")
			writeDualMetadataJar(jar, "both", true)
			info, err := ReadNeoForgeMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.Dependencies).To(gomega.HaveLen(1))
			gomega.Expect(info.Dependencies[0].ModID).To(gomega.Equal("missingdep"))
		})

		ginkgo.It("still reads the legacy mods.toml when it is the only one", func() {
			jar := filepath.Join(ginkgo.GinkgoT().TempDir(), "legacy.jar")
			writeDualMetadataJar(jar, "legacy", false)
			info, err := ReadNeoForgeMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.Dependencies).To(gomega.HaveLen(1))
		})

		ginkgo.It("prefers neoforge.mods.toml when both are present but differ", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jar := filepath.Join(dir, "pref.jar")
			f, err := os.Create(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			w := zip.NewWriter(f)
			legacy := "modid=\"from-legacy\"\nversion=\"1.0\"\n"
			modern := "modid=\"from-neoforge\"\nversion=\"2.0\"\n"
			wr, err := w.Create("META-INF/mods.toml")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = wr.Write([]byte(legacy))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			wr, err = w.Create("META-INF/neoforge.mods.toml")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = wr.Write([]byte(modern))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(w.Close()).To(gomega.Succeed())
			gomega.Expect(f.Close()).To(gomega.Succeed())

			info, err := ReadNeoForgeMetadata(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(info.ModID).To(gomega.Equal("from-neoforge"))
			gomega.Expect(info.Version).To(gomega.Equal("2.0"))
		})

		ginkgo.It("hasZipEntry matches exact names only", func() {
			jar := filepath.Join(ginkgo.GinkgoT().TempDir(), "names.jar")
			writeJarEntry(jar, "META-INF/neoforge.mods.toml", []byte("modid=\"x\"\n"))
			r, err := zip.OpenReader(jar)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ginkgo.DeferCleanup(func() { gomega.Expect(r.Close()).To(gomega.Succeed()) })
			gomega.Expect(hasZipEntry(r.File, "META-INF/neoforge.mods.toml")).To(gomega.BeTrue())
			gomega.Expect(hasZipEntry(r.File, "META-INF/mods.toml")).To(gomega.BeFalse())
			gomega.Expect(hasZipEntry(r.File, "neoforge.mods.toml")).To(gomega.BeFalse())
		})
	})
})
