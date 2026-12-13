// File: internal/service/tree_service_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/service/tree_service.go (BuildTree / FormatTree / treeSourceIdent).

package service

import (
	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	_ = ginkgo.Describe("Service treeSourceIdent", func() {
		ginkgo.It("curseforge returns id", func() {
			id := treeSourceIdent(domain.LockedSource{Type: "curseforge", ModID: 123})
			gomega.Expect(id).To(gomega.Equal("curseforge:123"))
		})
		ginkgo.It("github returns repo", func() {
			id := treeSourceIdent(domain.LockedSource{Type: "github-release", Repo: "o/r"})
			gomega.Expect(id).To(gomega.Equal("github:o/r"))
		})
		ginkgo.It("local returns local", func() {
			id := treeSourceIdent(domain.LockedSource{Type: "local"})
			gomega.Expect(id).To(gomega.Equal("local"))
		})
		ginkgo.It("unknown returns type", func() {
			id := treeSourceIdent(domain.LockedSource{Type: "wat"})
			gomega.Expect(id).To(gomega.Equal("wat"))
		})
		ginkgo.It("git returns repo", func() {
			id := treeSourceIdent(domain.LockedSource{Type: "git", Repo: "o/r"})
			gomega.Expect(id).To(gomega.Equal("git:o/r"))
		})
	})

	_ = ginkgo.Describe("BuildTree FormatTree", func() {
		ginkgo.It("formats tree entries", func() {
			lock := &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{"a": {Name: "A", Version: "1.0", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 12345}}}}
			tree := BuildTree(lock)
			gomega.Expect(tree).To(gomega.HaveLen(1))
			output := FormatTree(tree)
			gomega.Expect(output).To(gomega.ContainSubstring("A curseforge:12345 1.0"))
		})
	})

	_ = ginkgo.Describe("FormatTree", func() {
		ginkgo.It("renders roots with their child entries", func() {
			roots := []TreeEntry{
				{
					Name: "mod-a", Source: "curseforge", Version: "1.0",
					Children: []TreeEntry{
						{Name: "mod-b", Source: "github", Version: "2.0", SourceIdent: "owner/repo@v1"},
					},
				},
			}
			out := FormatTree(roots)
			gomega.Expect(out).To(gomega.ContainSubstring("mod-a"))
			gomega.Expect(out).To(gomega.ContainSubstring("mod-b"))
			gomega.Expect(out).To(gomega.ContainSubstring("owner/repo@v1"))
		})
		ginkgo.It("renders nested lock dependencies recursively", func() {
			lock := &domain.PackLock{Mods: map[string]domain.LockedMod{
				"a": {Name: "A", Source: domain.LockedSource{Type: "local"}, Dependencies: []domain.DepRef{{ID: "b", Required: true}}},
				"b": {Name: "B", Source: domain.LockedSource{Type: "local"}, Dependencies: []domain.DepRef{{ID: "c", Required: true}}},
				"c": {Name: "C", Source: domain.LockedSource{Type: "local"}},
			}}
			out := FormatTree(BuildTree(lock))
			gomega.Expect(out).To(gomega.ContainSubstring("A local"))
			gomega.Expect(out).To(gomega.ContainSubstring("  B local"))
			gomega.Expect(out).To(gomega.ContainSubstring("    C local"))
		})
	})

	_ = ginkgo.Describe("BuildTree empty name fallback", func() {
		ginkgo.It("uses the lock key when Name is empty", func() {
			lock := &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"key-only": {Name: "", Version: "1.0", Scope: "shared", Source: domain.LockedSource{Type: "local"}},
				}}
			tree := BuildTree(lock)
			gomega.Expect(tree).To(gomega.HaveLen(1))
			gomega.Expect(tree[0].Name).To(gomega.Equal("key-only"))
		})
	})

	_ = ginkgo.Describe("BuildTree cyclic components", func() {
		ginkgo.It("keeps a fully cyclic component visible", func() {
			lock := &domain.PackLock{Mods: map[string]domain.LockedMod{
				"a": {Name: "A", Source: domain.LockedSource{Type: "local"}, Dependencies: []domain.DepRef{{ID: "b"}}},
				"b": {Name: "B", Source: domain.LockedSource{Type: "local"}, Dependencies: []domain.DepRef{{ID: "a"}}},
			}}
			roots := BuildTree(lock)
			gomega.Expect(roots).To(gomega.HaveLen(1))
			gomega.Expect(FormatTree(roots)).To(gomega.ContainSubstring("A local"))
		})
	})
)
