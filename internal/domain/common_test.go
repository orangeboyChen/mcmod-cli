// File: internal/domain/common_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/domain/common.go (constants, BuildTarget, EntrySpec, LoaderEntry).

package domain

import (
	"encoding/json"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("Common constants and value types", func() {
	ginkgo.It("Source type constants have the expected values", func() {
		gomega.Expect(SourceCurseForge).To(gomega.Equal("curseforge"))
		gomega.Expect(SourceGitHubRelease).To(gomega.Equal("github-release"))
		gomega.Expect(SourceGit).To(gomega.Equal("git"))
		gomega.Expect(SourceLocal).To(gomega.Equal("local"))
		gomega.Expect(SourceURL).To(gomega.Equal("url"))
	})

	ginkgo.It("Scope constants have the expected values", func() {
		gomega.Expect(ScopeShared).To(gomega.Equal("shared"))
		gomega.Expect(ScopeClient).To(gomega.Equal("client"))
		gomega.Expect(ScopeServer).To(gomega.Equal("server"))
	})

	ginkgo.It("Build target constants have the expected values", func() {
		gomega.Expect(TargetClient).To(gomega.Equal("client"))
		gomega.Expect(TargetServer).To(gomega.Equal("server"))
		gomega.Expect(TargetBoth).To(gomega.Equal("both"))
	})

	ginkgo.It("Version constant is non-empty", func() {
		gomega.Expect(Version).NotTo(gomega.BeEmpty())
	})

	ginkgo.It("BuildTarget is a string-typed alias", func() {
		var t BuildTarget = "client"
		gomega.Expect(string(t)).To(gomega.Equal("client"))
	})

	ginkgo.It("EntrySpec JSON round-trip preserves target", func() {
		e := EntrySpec{Name: "main", ArtifactName: "mod.jar", Target: TargetClient}
		data, err := json.Marshal(e)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		var got EntrySpec
		gomega.Expect(json.Unmarshal(data, &got)).To(gomega.Succeed())
		gomega.Expect(got).To(gomega.Equal(e))
	})
})
