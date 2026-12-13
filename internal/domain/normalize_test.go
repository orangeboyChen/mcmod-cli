// File: internal/domain/normalize_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/domain/normalize.go (NormalizeKey, DefaultMCVersion, DefaultLoader, DefaultLoaders).

package domain

import (
	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (
	_ = ginkgo.Describe("NormalizeKey", func() {
		ginkgo.It("converts Farmer's Delight to farmers-delight", func() {
			gomega.Expect(NormalizeKey("Farmer's Delight")).To(gomega.Equal("farmers-delight"))
		})

		ginkgo.It("lowercases ASCII", func() {
			gomega.Expect(NormalizeKey("FOO")).To(gomega.Equal("foo"))
		})

		ginkgo.It("collapses repeated dashes", func() {
			gomega.Expect(NormalizeKey("a - - b")).To(gomega.Equal("a-b"))
		})

		ginkgo.It("strips leading and trailing dashes", func() {
			gomega.Expect(NormalizeKey("  -foo- ")).To(gomega.Equal("foo"))
		})

		ginkgo.It("keeps underscores and most punctuation as-is (only whitespace, hyphens, apostrophes are normalized)", func() {
			// NormalizeKey is intentionally narrow: it lowercases, normalizes whitespace
			// to '-', strips decorative apostrophes, and collapses repeated dashes.
			gomega.Expect(NormalizeKey("a_b!c")).To(gomega.Equal("a_b-c"))
		})
	})

	_ = ginkgo.Describe("Default loaders and MC version", func() {
		ginkgo.It("DefaultMCVersion returns empty string when no spec version is set", func() {
			gomega.Expect(DefaultMCVersion(PackSpec{})).To(gomega.BeEmpty())
		})

		ginkgo.It("DefaultMCVersion keeps the spec value when set", func() {
			gomega.Expect(DefaultMCVersion(PackSpec{MinecraftVersion: "1.20.4"})).To(gomega.Equal("1.20.4"))
		})

		ginkgo.It("DefaultLoader returns the first loader name", func() {
			gomega.Expect(DefaultLoader(PackSpec{LoaderName: []string{"fabric"}})).To(gomega.Equal("fabric"))
		})

		ginkgo.It("DefaultLoader returns the empty string when no loaders are set", func() {
			gomega.Expect(DefaultLoader(PackSpec{})).To(gomega.BeEmpty())
		})

		ginkgo.It("DefaultLoaders returns the empty list when no loaders are set", func() {
			gomega.Expect(DefaultLoaders(PackSpec{})).To(gomega.BeEmpty())
		})

		ginkgo.It("DefaultLoaders returns all loader names", func() {
			gomega.Expect(DefaultLoaders(PackSpec{LoaderName: []string{"fabric", "neoforge"}})).To(gomega.Equal([]string{"fabric", "neoforge"}))
		})
	})
)
