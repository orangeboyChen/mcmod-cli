// File: internal/service/compatibility_test.go
// Created: 2026-12-19
// Description: Exercises compatibility.go side checks, diagnostics and FML rules.

package service

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/metadata"
)

var _ = ginkgo.Describe("Mod compatibility", func() {
	ginkgo.It("blocks installed versions below required ranges before writing a zip", func() {
		dir := ginkgo.GinkgoT().TempDir()
		provider, consumer := neoForgeProviderConsumer(dir, "api", "api")
		writeNeoForgeJarWithVersions(consumer, "consumer", []string{"api"}, "[2,3)")
		out := filepath.Join(dir, "out.zip")
		err := neoForgeBuildContext(dir).buildZip(domain.ScopeServer, out, map[string]string{"consumer": consumer, "api": provider})
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("consumer requires api [2,3) (installed 1.0.0)")))
		gomega.Expect(out).NotTo(gomega.BeAnExistingFile())
	})
	ginkgo.It("rejects explicit conflicts and warns about discouraged or ambiguous providers", func() {
		deps := []metadata.DepInfo{
			{ModID: "api", Ref: "[2,)", Incompatible: true}, {ModID: "api", Advisory: true},
			{ModID: "api", Ref: "[3,)", Incompatible: true}, {ModID: "api", Ref: "[unknown,)", Required: true},
			{ModID: "other", Ref: "[2,)", Required: true},
		}
		scans := []modJarScan{{key: "example", metadata: &metadata.ModInfo{Dependencies: deps}},
			{metadata: &metadata.ModInfo{ModID: "api", Version: "2"}},
			{metadata: &metadata.ModInfo{ModID: "other", Version: "2"}},
			{metadata: &metadata.ModInfo{ModID: "other", Version: "1"}}}
		problems, notes := checkDependencies(neoForgeBuildContext(""), scans)
		gomega.Expect(problems).To(gomega.ConsistOf("example incompatible with api [2,) (installed 2)"))
		gomega.Expect(notes).To(gomega.HaveLen(3))
	})
	ginkgo.It("checks platform ranges using the FML compatibility matrix only on NeoForge 1.21.1", func() {
		ctx := neoForgeBuildContext("")
		ctx.LoaderVersion = "21.1.219"
		info := &metadata.ModInfo{Dependencies: []metadata.DepInfo{
			{ModID: "minecraft", Ref: "[1.21]", Required: true},
			{ModID: "neoforge", Ref: "[21.0.166]", Required: true},
		}}
		inputs := []modJarScan{{metadata: info}}
		errors, notes := checkDependencies(ctx, inputs)
		gomega.Expect(errors).To(gomega.BeEmpty())
		gomega.Expect(notes).To(gomega.BeEmpty())
		ctx.McVersion = "1.21.2"
		errors, _ = checkDependencies(ctx, inputs)
		gomega.Expect(errors).To(gomega.HaveLen(2))
	})
	ginkgo.It("keeps advisory bytecode, duplicate and Mixin evidence separate from hard failures", func() {
		class := "lib/Api.class"
		config := "demo.mixins.json"
		archive := func(name string) *metadata.Archive {
			hash := sha256.Sum256([]byte(name))
			return &metadata.Archive{Path: name, Classes: []string{class}, Digests: map[string][32]byte{class: hash},
				Configs: map[string][32]byte{config: hash}, Overwrites: map[string]string{"game/Target.run()V": name}}
		}
		a, b := archive("a.jar"), archive("b.jar")
		a.References = map[string]string{"lib/Api": "A", "java/lang/Object": "B", "lib/Missing": "C", "lib/D": "C", "lib/E": "C", "lib/F": "C", "lib/G": "C", "lib/H": "C"}
		a.Skipped = 1
		notes := classWarnings([]modJarScan{{key: "a", archive: a}, {key: "b", archive: b}})
		gomega.Expect(notes).To(gomega.ContainElement(gomega.ContainSubstring("nested duplicate classes")))
		gomega.Expect(notes).To(gomega.ContainElement(gomega.ContainSubstring("Mixin @Overwrite collision")))
		gomega.Expect(notes).To(gomega.ContainElement(gomega.ContainSubstring("Mixin config")))
		gomega.Expect(notes).To(gomega.ContainElement(gomega.ContainSubstring("1 more missing")))
		gomega.Expect(notes).NotTo(gomega.ContainElement(gomega.ContainSubstring("java/lang")))
		b.Digests = a.Digests
		gomega.Expect(classWarnings([]modJarScan{{archive: a}, {archive: b}})).NotTo(gomega.ContainElement(gomega.ContainSubstring("nested duplicate")))
	})
	ginkgo.It("sends malformed class warnings to the target writer", func() {
		dir := ginkgo.GinkgoT().TempDir()
		p := filepath.Join(dir, "fixture.jar")
		makeJarWithRawHeader(p, []*zip.FileHeader{{Name: "malformed.class"}})
		var buf bytes.Buffer
		gomega.Expect(validateTarget(neoForgeBuildContext(dir), map[string]string{"x": p}, "server", &buf)).To(gomega.Succeed())
		gomega.Expect(buf.String()).To(gomega.ContainSubstring("warning [server]"))
	})
	ginkgo.It("checks only matching physical sides and blocks declared incompatibility", func() {
		dir := ginkgo.GinkgoT().TempDir()
		jar := filepath.Join(dir, "side.jar")
		file, err := os.Create(jar)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		w := zip.NewWriter(file)
		entry, err := w.Create("META-INF/neoforge.mods.toml")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, err = entry.Write([]byte(`[[mods]]
modId="side"
[[dependencies.side]]
modId="absent"
side="SERVER"
type="required"
[[dependencies.side]]
modId="minecraft"
side="SERVER"
type="incompatible"
versionRange="[1.21.1]"
`))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(w.Close()).To(gomega.Succeed())
		gomega.Expect(file.Close()).To(gomega.Succeed())
		files := map[string]string{"side": jar}
		ctx := neoForgeBuildContext(dir)
		gomega.Expect(validateTarget(ctx, files, domain.ScopeClient, nil)).To(gomega.Succeed())
		err = validateTarget(ctx, files, domain.ScopeServer, nil)
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("incompatible with minecraft")))
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("absent"))
	})
})
