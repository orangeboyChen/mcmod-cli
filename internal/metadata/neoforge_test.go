// File: internal/metadata/neoforge_test.go
// Created: 2026-12-18
// Description: Tests NeoForge TOML dependency parsing and bundled mod discovery.

package metadata

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("NeoForge metadata with inline comments", func() {
	ginkgo.It("does not treat malformed table headers as mod tables", func() {
		gomega.Expect(tomlTableName("[[mods]] #mandatory")).To(gomega.Equal("mods"))
		gomega.Expect(tomlTableName("[mods] #mandatory")).To(gomega.Equal("mods"))
		gomega.Expect(tomlTableName("[[mods")).To(gomega.BeEmpty())
		gomega.Expect(tomlTableName("[]")).To(gomega.BeEmpty())
		gomega.Expect(tomlTableName("modId=\"example\"")).To(gomega.BeEmpty())
	})

	ginkgo.It("reads the owning mod and distinguishes required, optional, and incompatible dependencies", func() {
		body := []byte(`[[mods]] #mandatory
modId="example" #mandatory
version="1.2.3" #mandatory
[[dependencies.example]] #optional
modId="neoforge" #mandatory
type="required" #mandatory
versionRange="[21.1,)" #mandatory
[[dependencies.example]]
modId="crafttweaker"
type="optional"
[[dependencies.example]]
modId="embeddium"
type="incompatible"
[[dependencies.example]]
modId="legacy"
mandatory=false #optional
`)
		info := &ModInfo{}
		info.applyNeoForgeTOML(body)
		gomega.Expect(info.ModID).To(gomega.Equal("example"))
		gomega.Expect(info.Version).To(gomega.Equal("1.2.3"))
		gomega.Expect(info.Dependencies).To(gomega.HaveLen(4))
		gomega.Expect(info.Dependencies[0]).To(gomega.Equal(DepInfo{ModID: "neoforge", Ref: "[21.1,)", Required: true}))
		for _, dep := range info.Dependencies[1:] {
			gomega.Expect(dep.Required).To(gomega.BeFalse(), dep.ModID)
		}
	})
})

var _ = ginkgo.Describe("ReadBundledNeoForgeModIDs", func() {
	ginkgo.It("recognizes a mod bundled under META-INF/jarjar", func() {
		var nested bytes.Buffer
		inner := zip.NewWriter(&nested)
		entry, err := inner.Create("META-INF/neoforge.mods.toml")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, err = entry.Write([]byte("[[mods]] #mandatory\nmodId=\"flywheel\" #mandatory\n"))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(inner.Close()).To(gomega.Succeed())

		path := filepath.Join(ginkgo.GinkgoT().TempDir(), "parent.jar")
		file, err := os.Create(path)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		outer := zip.NewWriter(file)
		entry, err = outer.Create("META-INF/jarjar/flywheel.jar")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, err = entry.Write(nested.Bytes())
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(outer.Close()).To(gomega.Succeed())
		gomega.Expect(file.Close()).To(gomega.Succeed())

		ids, err := ReadBundledNeoForgeModIDs(path)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ids).To(gomega.Equal([]string{"flywheel"}))
	})

	ginkgo.It("reads a mod bundled under META-INF/jars", func() {
		var nested bytes.Buffer
		inner := zip.NewWriter(&nested)
		entry, err := inner.Create("META-INF/neoforge.mods.toml")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, err = entry.Write([]byte("[[mods]]\nmodId=\"midnightlib\"\n"))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(inner.Close()).To(gomega.Succeed())

		path := filepath.Join(ginkgo.GinkgoT().TempDir(), "parent.jar")
		writeBundledTestJar(path, "META-INF/jars/midnightlib.jar", nested.Bytes())
		ids, err := ReadBundledNeoForgeModIDs(path)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ids).To(gomega.Equal([]string{"midnightlib"}))
	})

	ginkgo.It("rejects an invalid nested archive", func() {
		path := filepath.Join(ginkgo.GinkgoT().TempDir(), "parent.jar")
		writeBundledTestJar(path, "META-INF/jarjar/broken.jar", []byte("not a jar"))
		_, err := ReadBundledNeoForgeModIDs(path)
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("open bundled jar")))
	})

	ginkgo.It("ignores a nested library without NeoForge mod metadata", func() {
		var nested bytes.Buffer
		inner := zip.NewWriter(&nested)
		gomega.Expect(inner.Close()).To(gomega.Succeed())
		path := filepath.Join(ginkgo.GinkgoT().TempDir(), "parent.jar")
		writeBundledTestJar(path, "META-INF/jarjar/library.jar", nested.Bytes())
		ids, err := ReadBundledNeoForgeModIDs(path)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ids).To(gomega.BeEmpty())
	})

	ginkgo.It("rejects a missing outer archive", func() {
		_, err := ReadBundledNeoForgeModIDs(filepath.Join(ginkgo.GinkgoT().TempDir(), "missing.jar"))
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("open bundled mod jar")))
	})
})

func writeBundledTestJar(path, name string, data []byte) {
	file, err := os.Create(path)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	outer := zip.NewWriter(file)
	entry, err := outer.Create(name)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	_, err = entry.Write(data)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(outer.Close()).To(gomega.Succeed())
	gomega.Expect(file.Close()).To(gomega.Succeed())
}
