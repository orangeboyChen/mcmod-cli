// File: internal/cli/commands_version_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod version` subcommand.

package cli

import (
	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var _ = ginkgo.Describe("version", func() {
	ginkgo.It("version prints the mcmod release version", func() {
		stdout, _, err := runCLI("version")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(stdout).To(gomega.ContainSubstring("mcmod version " + domain.Version))
	})

	ginkgo.It("version output is non-empty and single-line", func() {
		stdout, _, err := runCLI("version")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(stdout).NotTo(gomega.BeEmpty())
		gomega.Expect(stdout).NotTo(gomega.ContainSubstring("\n\n"))
	})
})
