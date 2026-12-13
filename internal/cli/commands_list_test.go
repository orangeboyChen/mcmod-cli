// File: internal/cli/commands_list_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod list` subcommand.

package cli

import (
	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("list", func() {
	ginkgo.It("list without spec errors", func() {
		chdirTemp("")
		_, _, err := runCLI("list")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("list with empty mods prints (empty) for each scope", func() {
		chdirTemp(`{"packName":"empty","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		stdout, _, err := runCLI("list")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(stdout).To(gomega.ContainSubstring("(empty)"))
		gomega.Expect(stdout).To(gomega.ContainSubstring("[Server]"))
		gomega.Expect(stdout).To(gomega.ContainSubstring("[Client]"))
		gomega.Expect(stdout).To(gomega.ContainSubstring("[Shared]"))
	})
})
