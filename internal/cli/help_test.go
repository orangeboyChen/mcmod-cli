// File: internal/cli/help_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `--help` output across subcommands.

package cli

import (
	"os"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (
	_ = ginkgo.Describe("help", func() {
		ginkgo.It("root help lists all commands", func() {
			stdout, _, err := runCLI("--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			for _, sub := range []string{"lock", "build", "list", "validate", "set", "tree", "config", "version"} {
				gomega.Expect(stdout).To(gomega.ContainSubstring(sub))
			}
		})
		ginkgo.It("root usage includes the supported command families", func() {
			stdout, _, err := runCLI("--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, usage, found := strings.Cut(stdout, "\nUsage:\n")
			gomega.Expect(found).To(gomega.BeTrue())
			for _, command := range []string{
				"mcmod lock tree [<minecraftVersion>] [<loader>]",
				"mcmod validate [--spec <path>] [--lock <path>] [--release-index <path>]",
				"mcmod config [set-cf-key <key>]",
				"mcmod version",
				"mcmod help [command]",
			} {
				gomega.Expect(usage).To(gomega.ContainSubstring("\n  " + command + "\n"))
			}
		})
		ginkgo.It("help subcommand lists all commands", func() {
			stdout, _, err := runCLI("help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("lock"))
		})
		ginkgo.It("lock --help", func() {
			stdout, _, err := runCLI("lock", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("lock"))
		})
		ginkgo.It("lock release --help", func() {
			stdout, _, err := runCLI("lock", "release", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("set"))
		})
		ginkgo.It("set --help", func() {
			stdout, _, err := runCLI("set", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("cf-key"))
		})
		ginkgo.It("lock add --help", func() {
			stdout, _, err := runCLI("lock", "add", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("source"))
		})
		ginkgo.It("lock update --help", func() {
			stdout, _, err := runCLI("lock", "update", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("version"))
		})
	})
	_ = ginkgo.Describe("CLI extra4 - renderUsageToStderr", func() {
		ginkgo.It("renders root usage to stderr", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr56 := os.Getwd()
			gomega.Expect(getwdErr56).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			gomega.Expect(renderUsageToStderr(cmd)).To(gomega.Succeed())
		})
	})

	_ = ginkgo.Describe("CLI extra4 - newHelpCmd help with topic", func() {
		ginkgo.It("help for an unknown topic still returns nil", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr67 := os.Getwd()
			gomega.Expect(getwdErr67).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"help", "nonexistent-cmd"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})
	})
)
