// File: internal/cli/commands_tree_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod tree` and `mcmod lock tree` (runTree).

package cli

import (
	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	_ = ginkgo.Describe("tree alias", func() {
		ginkgo.It("tree without lock errors", func() {
			chdirTemp(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("tree", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("tree with lock works", func() {
			dir := chdirTemp(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			stdout, _, err := runCLI("tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("dependency tree"))
		})
	})

	_ = ginkgo.Describe("lock tree", func() {
		ginkgo.It("lock tree without lock errors", func() {
			chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("lock tree with lock works", func() {
			dir := chdirTemp(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			ensureLocksDir(dir)
			writeLockJSON(dir, &domain.PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Version: "1", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "a.jar"}},
				},
			})
			_, _, err := runCLI("lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})
)
