// File: internal/cli/commands_set_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod set` subcommand.

package cli

import (
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("set", func() {
	ginkgo.It("set cf-key with only one arg errors", func() {
		_, _, err := runCLI("set", "cf-key")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("hint"))
	})
	ginkgo.It("set with wrong first arg errors", func() {
		_, _, err := runCLI("set", "wrong-arg", "value")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("hint"))
	})
	ginkgo.It("set cf-key --global writes project config", func() {
		dir := chdirTemp(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		_, _, err := runCLI("set", "cf-key", "globalkey", "--global")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, statErr := os.Stat(filepath.Join(dir, ".mcmod", "config.json"))
		gomega.Expect(statErr).NotTo(gomega.HaveOccurred())
	})
})
