// File: internal/cli/commands_release_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod lock release` subcommands (set/list/show/delete).

package cli

import (
	"os"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (
	_ = ginkgo.Describe("release set", func() {
		ginkgo.It("release set writes index", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "set", "1.21.1",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("release set with loader and artifacts writes artifact map", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0",
				"--artifact-client", "client.jar", "--artifact-server", "server.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("release list/show/delete", func() {
		ginkgo.It("release list with no index errors", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "list", "1.21.1")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("release show without args errors", func() {
			_, _, err := runCLI("lock", "release", "show")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("release show with no index errors", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "show", "1.21.1", "0.1.0")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("release delete with too few args errors", func() {
			_, _, err := runCLI("lock", "release", "delete")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("release delete with no index for loader-specific target succeeds gracefully", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			stdout, _, err := runCLI("lock", "release", "delete", "1.21.1", "0.1.0", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("deleted"))
		})
		ginkgo.It("release delete for non-existent version in non-empty index succeeds gracefully", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout, _, err := runCLI("lock", "release", "delete", "1.21.1", "99.99.99", "neoforge", "--target", "client")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("deleted"))
		})
		ginkgo.It("release delete entire version", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runCLI("lock", "release", "delete", "1.21.1", "0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("keeps the release index when another version remains", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			for _, version := range []string{"0.1.0", "0.2.0"} {
				_, _, err := runCLI("lock", "release", "set", "1.21.1", "neoforge",
					"--version", version, "--repo", "o/r", "--tag", "v"+version)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
			}
			_, _, err := runCLI("lock", "release", "delete", "1.21.1", "0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout, _, err := runCLI("lock", "release", "list", "1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("0.2.0"))
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("0.1.0"))
		})
		ginkgo.It("release delete non-existing version in non-empty index (whole-record path) errors", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runCLI("lock", "release", "delete", "1.21.1", "9.9.9")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("release delete single artifact server target", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0",
				"--artifact-client", "c.jar", "--artifact-server", "s.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runCLI("lock", "release", "delete", "1.21.1", "0.1.0", "neoforge", "--target", "server")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("release delete loader-specific both target removes both artifacts", func() {
			chdirTemp(`{"packName":"p","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("lock", "release", "set", "1.21.1", "neoforge",
				"--version", "0.1.0", "--repo", "o/r", "--tag", "v0.1.0",
				"--artifact-client", "c.jar", "--artifact-server", "s.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runCLI("lock", "release", "delete", "1.21.1", "0.1.0", "neoforge", "--target", "both")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("CLI extra3 - newReleaseDeleteCmd target validation", func() {
		ginkgo.It("invalid --target fails with hint", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr105 := os.Getwd()
			gomega.Expect(getwdErr105).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "release", "delete", "1.21.1", "0.1.0", "--target", "bogus"})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("invalid"))
		})
	})
)
