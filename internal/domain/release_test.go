// File: internal/domain/release_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/domain/release.go (ReleaseIndex, ReleaseRecord, ReleaseGitHub, ReleaseArtifactSet).

package domain

import (
	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (

	// --- from spec_test.go consolidated (Domain FindRelease) ---.
	_ = ginkgo.Describe("Domain FindRelease", func() {
		ginkgo.It("returns the matching release", func() {
			ri := &ReleaseIndex{Releases: []ReleaseRecord{
				{Version: "0.1.0"}, {Version: "0.2.0"},
			}}
			r := ri.FindRelease("0.2.0")
			gomega.Expect(r).NotTo(gomega.BeNil())
			gomega.Expect(r.Version).To(gomega.Equal("0.2.0"))
		})
		ginkgo.It("returns nil when not found", func() {
			ri := &ReleaseIndex{Releases: []ReleaseRecord{{Version: "0.1.0"}}}
			r := ri.FindRelease("0.3.0")
			gomega.Expect(r).To(gomega.BeNil())
		})
		ginkgo.It("handles empty index", func() {
			ri := &ReleaseIndex{}
			gomega.Expect(ri.FindRelease("0.1.0")).To(gomega.BeNil())
		})
	})

	_ = ginkgo.Describe("Release artifact routing", func() {
		rec := func() *ReleaseRecord {
			return &ReleaseRecord{Version: "1.0.0", Type: "release"}
		}

		ginkgo.It("SetArtifact stores the path and ArtifactFor reads it back", func() {
			r := rec()
			r.SetArtifact("neoforge", "client", "releases/v1.0.0/client.jar")
			gomega.Expect(r.ArtifactFor("neoforge", "client")).To(gomega.Equal("releases/v1.0.0/client.jar"))
		})

		ginkgo.It("ArtifactFor returns empty when the artifact is missing", func() {
			r := rec()
			gomega.Expect(r.ArtifactFor("neoforge", "client")).To(gomega.BeEmpty())
		})

		ginkgo.It("RemoveArtifact clears the entry", func() {
			r := rec()
			r.SetArtifact("neoforge", "client", "x.jar")
			r.RemoveArtifact("neoforge", "client")
			gomega.Expect(r.ArtifactFor("neoforge", "client")).To(gomega.BeEmpty())
		})
	})

	_ = ginkgo.Describe("ReleaseIndex mutation", func() {
		ginkgo.It("EnsureRelease creates a new entry when version is new", func() {
			ri := &ReleaseIndex{}
			rec := ri.EnsureRelease("1.0.0", "release")
			gomega.Expect(rec).NotTo(gomega.BeNil())
			gomega.Expect(rec.Version).To(gomega.Equal("1.0.0"))
			gomega.Expect(rec.Type).To(gomega.Equal("release"))
		})

		ginkgo.It("EnsureRelease returns the existing entry when version is known", func() {
			ri := &ReleaseIndex{Releases: []ReleaseRecord{{Version: "1.0.0", Type: "draft"}}}
			rec := ri.EnsureRelease("1.0.0", "release")
			gomega.Expect(rec.Type).To(gomega.Equal("draft")) // existing wins
		})

		ginkgo.It("DeleteRelease removes an existing version", func() {
			ri := &ReleaseIndex{Releases: []ReleaseRecord{{Version: "1.0.0"}}}
			gomega.Expect(ri.DeleteRelease("1.0.0")).To(gomega.BeTrue())
			gomega.Expect(ri.Releases).To(gomega.BeEmpty())
		})

		ginkgo.It("DeleteRelease returns false for an unknown version", func() {
			ri := &ReleaseIndex{Releases: []ReleaseRecord{{Version: "1.0.0"}}}
			gomega.Expect(ri.DeleteRelease("9.9.9")).To(gomega.BeFalse())
		})
	})

	_ = ginkgo.Describe("Release artifact routing extended", func() {
		ginkgo.It("SetArtifact for server target", func() {
			r := &ReleaseRecord{Version: "1.0.0", Type: "release"}
			r.SetArtifact("neoforge", "server", "server.jar")
			gomega.Expect(r.ArtifactFor("neoforge", "server")).To(gomega.Equal("server.jar"))
		})

		ginkgo.It("SetArtifact for both target sets both fields", func() {
			r := &ReleaseRecord{Version: "1.0.0", Type: "release"}
			r.SetArtifact("neoforge", "both", "both.jar")
			gomega.Expect(r.ArtifactFor("neoforge", "client")).To(gomega.Equal("both.jar"))
			gomega.Expect(r.ArtifactFor("neoforge", "server")).To(gomega.Equal("both.jar"))
		})

		ginkgo.It("ArtifactFor default branch returns client", func() {
			r := &ReleaseRecord{Version: "1.0.0", Type: "release"}
			r.SetArtifact("neoforge", "client", "c.jar")
			gomega.Expect(r.ArtifactFor("neoforge", "bogus")).To(gomega.Equal("c.jar"))
		})

		ginkgo.It("RemoveArtifact for server target", func() {
			r := &ReleaseRecord{Version: "1.0.0", Type: "release"}
			r.SetArtifact("neoforge", "server", "s.jar")
			r.RemoveArtifact("neoforge", "server")
			gomega.Expect(r.ArtifactFor("neoforge", "server")).To(gomega.BeEmpty())
		})

		ginkgo.It("RemoveArtifact for both clears both", func() {
			r := &ReleaseRecord{Version: "1.0.0", Type: "release"}
			r.SetArtifact("neoforge", "both", "b.jar")
			r.RemoveArtifact("neoforge", "both")
			gomega.Expect(r.ArtifactFor("neoforge", "client")).To(gomega.BeEmpty())
			gomega.Expect(r.ArtifactFor("neoforge", "server")).To(gomega.BeEmpty())
		})

		ginkgo.It("RemoveArtifact on missing loader is a no-op", func() {
			r := &ReleaseRecord{Version: "1.0.0", Type: "release"}
			r.RemoveArtifact("unknown", "client")
			gomega.Expect(r.Artifact).To(gomega.BeEmpty())
		})
	})

	_ = ginkgo.Describe("ReleaseIndex normalize", func() {
		ginkgo.It("Normalize sets default type", func() {
			ri := &ReleaseIndex{}
			ri.Normalize()
			gomega.Expect(ri.Type).To(gomega.Equal("package"))
		})

		ginkgo.It("Normalize preserves existing type", func() {
			ri := &ReleaseIndex{Type: "custom"}
			ri.Normalize()
			gomega.Expect(ri.Type).To(gomega.Equal("custom"))
		})
	})
)
