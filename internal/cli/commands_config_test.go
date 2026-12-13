// File: internal/cli/commands_config_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod config` subcommand.

package cli

import (
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("config", func() {
	ginkgo.It("config shows the key", func() {
		chdirTemp(`{"packName":"c","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		_, _, err := runCLI("set", "cf-key", "keyval", "--project")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		stdout, _, err := runCLI("config")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(stdout).To(gomega.ContainSubstring("keyval"))
	})
	ginkgo.It("config with no key shows (not set)", func() {
		chdirTemp(`{"packName":"c","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		stdout, _, err := runCLI("config")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(stdout).To(gomega.ContainSubstring("not set"))
	})
	ginkgo.It("config set-cf-key writes key", func() {
		dir := chdirTemp(`{"packName":"c","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		_, _, err := runCLI("config", "set-cf-key", "thekey")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, statErr := os.Stat(filepath.Join(dir, ".mcmod", "config.json"))
		gomega.Expect(statErr).NotTo(gomega.HaveOccurred())
	})
})
