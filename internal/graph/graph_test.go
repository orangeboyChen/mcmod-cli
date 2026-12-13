// File: internal/graph/graph_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/graph/* (graph, cycle, resolve).

package graph

import (
	"github.com/orangeboyChen/mcmod-cli/internal/domain"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// --- from coverage_test.go (Graph) ---.
var _ = ginkgo.Describe("Graph", func() {
	ginkgo.It("BuildGraph returns nodes and edges", func() {
		spec := &domain.PackSpec{MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]domain.ModSpec{
				"a": {Name: "A", Scope: "shared", Source: domain.ModSource{Type: "curseforge"}},
				"b": {Name: "B", Scope: "client", Source: domain.ModSource{Type: "curseforge"}},
			}}
		nodes, edges, err := BuildGraph(spec, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(nodes).To(gomega.HaveLen(2))
		gomega.Expect(edges).To(gomega.HaveLen(2))
	})

	ginkgo.It("FilterModsByLoader filters correctly", func() {
		mods := map[string]domain.ModSpec{
			"all":  {Loader: nil, Source: domain.ModSource{Type: "curseforge"}},
			"neo":  {Loader: []string{"neoforge"}, Source: domain.ModSource{Type: "curseforge"}},
			"fabc": {Loader: []string{"fabric"}, Source: domain.ModSource{Type: "curseforge"}},
		}
		filtered := FilterModsByLoader(mods, "neoforge")
		gomega.Expect(filtered).To(gomega.HaveLen(2))
	})

	ginkgo.It("DetectCycle finds cycles", func() {
		nodes := []*ModNode{{Key: "a"}, {Key: "b"}}
		edges := []string{"root->a", "a->b", "b->a"}
		cycle, err := DetectCycle(nodes, edges)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(cycle).NotTo(gomega.BeEmpty())
	})

	ginkgo.It("DetectNoCycle returns empty", func() {
		nodes := []*ModNode{{Key: "a"}, {Key: "b"}}
		edges := []string{"root->a", "root->b"}
		cycle, err := DetectCycle(nodes, edges)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(cycle).To(gomega.BeEmpty())
	})

	ginkgo.It("ResolveDependencies returns keys", func() {
		spec := &domain.PackSpec{MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"},
			Mods: map[string]domain.ModSpec{"a": {Name: "A", Source: domain.ModSource{Type: "curseforge"}}}}
		keys, err := ResolveDependencies(spec, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(keys).To(gomega.HaveLen(1))
	})
})
