// File: internal/config/config_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for project configuration behavior.

package config

import (
	"os"
	"path/filepath"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (
	_ = ginkgo.Describe("Project configuration", func() {
		ginkgo.It("writes and reads .mcmod/config.json", func() {
			dir := inTempProject()
			gomega.Expect(WriteProjectConfig("project-key")).To(gomega.Succeed())
			gomega.Expect(filepath.Join(dir, ".mcmod", "config.json")).To(gomega.BeAnExistingFile())
			cfg, err := ReadProjectConfig()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(cfg).NotTo(gomega.BeNil())
			gomega.Expect(cfg.CFKey).To(gomega.Equal("project-key"))
		})

		ginkgo.It("keeps compatibility aliases in the project directory", func() {
			inTempProject()
			gomega.Expect(WriteUserConfig("alias-key")).To(gomega.Succeed())
			cfg, err := ReadUserConfig()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(cfg.CFKey).To(gomega.Equal("alias-key"))
		})

		ginkgo.It("returns nil for a missing project config", func() {
			inTempProject()
			cfg, err := ReadProjectConfig()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(cfg).To(gomega.BeNil())
		})

		ginkgo.It("returns a read error when the config path is a directory", func() {
			inTempProject()
			gomega.Expect(os.MkdirAll(".mcmod/config.json", 0o700)).To(gomega.Succeed())
			cfg, err := ReadProjectConfig()
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(cfg).To(gomega.BeNil())
		})

		ginkgo.It("returns an error for malformed JSON", func() {
			inTempProject()
			gomega.Expect(os.MkdirAll(".mcmod", 0o700)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile(".mcmod/config.json", []byte(`{bad}`), 0o600)).To(gomega.Succeed())
			cfg, err := ReadProjectConfig()
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(cfg).To(gomega.BeNil())
		})

		ginkgo.It("returns an error when the config directory is a file", func() {
			inTempProject()
			gomega.Expect(os.WriteFile(".mcmod", []byte("not a directory"), 0o600)).To(gomega.Succeed())
			gomega.Expect(WriteProjectConfig("key")).To(gomega.HaveOccurred())
		})

		ginkgo.It("prioritizes the environment key over project config", func() {
			inTempProject()
			gomega.Expect(WriteProjectConfig("project-key")).To(gomega.Succeed())
			gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", "env-key")).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed()) })
			gomega.Expect(GetCFKey()).To(gomega.Equal("env-key"))
		})

		ginkgo.It("reads the project key when the environment is empty", func() {
			inTempProject()
			gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed())
			gomega.Expect(WriteProjectConfig("project-key")).To(gomega.Succeed())
			gomega.Expect(GetCFKey()).To(gomega.Equal("project-key"))
		})

		ginkgo.It("returns an empty key when no source is configured", func() {
			inTempProject()
			gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed())
			gomega.Expect(GetCFKey()).To(gomega.BeEmpty())
		})

		ginkgo.It("reads the environment key directly", func() {
			gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", "direct")).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed()) })
			gomega.Expect(ReadEnvCFKey()).To(gomega.Equal("direct"))
		})
	})

	_ = ginkgo.Describe("LoadDotEnv", func() {
		ginkgo.It("accepts an empty path and a missing file in an existing directory", func() {
			gomega.Expect(LoadDotEnv("")).To(gomega.Succeed())
			gomega.Expect(LoadDotEnv(filepath.Join(ginkgo.GinkgoT().TempDir(), "missing.env"))).To(gomega.Succeed())
		})

		ginkgo.It("reports an invalid parent directory", func() {
			dir := ginkgo.GinkgoT().TempDir()
			parent := filepath.Join(dir, "parent")
			gomega.Expect(os.WriteFile(parent, []byte("file"), 0o600)).To(gomega.Succeed())
			gomega.Expect(LoadDotEnv(filepath.Join(parent, ".env"))).To(gomega.MatchError(gomega.ContainSubstring("open dotenv directory")))
		})

		ginkgo.It("ignores missing files and comments", func() {
			gomega.Expect(LoadDotEnv("/no/such/.env")).To(gomega.Succeed())
			dir := ginkgo.GinkgoT().TempDir()
			path := filepath.Join(dir, ".env")
			gomega.Expect(os.WriteFile(path, []byte("# comment\n\nFOO=bar\n"), 0o600)).To(gomega.Succeed())
			gomega.Expect(LoadDotEnv(path)).To(gomega.Succeed())
			gomega.Expect(os.Getenv("FOO")).To(gomega.Equal("bar"))
			ginkgo.DeferCleanup(func() { gomega.Expect(os.Unsetenv("FOO")).To(gomega.Succeed()) })
		})

		ginkgo.It("rejects an invalid environment key", func() {
			dir := ginkgo.GinkgoT().TempDir()
			path := filepath.Join(dir, ".env")
			gomega.Expect(os.WriteFile(path, []byte("=invalid\n"), 0o600)).To(gomega.Succeed())
			gomega.Expect(LoadDotEnv(path)).To(gomega.MatchError(gomega.ContainSubstring("set dotenv key")))
		})

		ginkgo.It("reports scanner errors for oversized lines", func() {
			dir := ginkgo.GinkgoT().TempDir()
			path := filepath.Join(dir, ".env")
			gomega.Expect(os.WriteFile(path, []byte("LONG="+strings.Repeat("x", 65536)), 0o600)).To(gomega.Succeed())
			gomega.Expect(LoadDotEnv(path)).To(gomega.MatchError(gomega.ContainSubstring("scan dotenv")))
		})

		ginkgo.It("strips matching quotes and preserves existing values", func() {
			dir := ginkgo.GinkgoT().TempDir()
			path := filepath.Join(dir, ".env")
			gomega.Expect(os.WriteFile(path, []byte("QUOTED=\"bar\"\nSINGLE='baz'\nKEEP=replace\nINVALID\n"), 0o600)).To(gomega.Succeed())
			gomega.Expect(os.Setenv("KEEP", "original")).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() {
				gomega.Expect(os.Unsetenv("QUOTED")).To(gomega.Succeed())
				gomega.Expect(os.Unsetenv("SINGLE")).To(gomega.Succeed())
				gomega.Expect(os.Unsetenv("KEEP")).To(gomega.Succeed())
			})
			gomega.Expect(LoadDotEnv(path)).To(gomega.Succeed())
			gomega.Expect(os.Getenv("QUOTED")).To(gomega.Equal("bar"))
			gomega.Expect(os.Getenv("SINGLE")).To(gomega.Equal("baz"))
			gomega.Expect(os.Getenv("KEEP")).To(gomega.Equal("original"))
		})
	})
)

func inTempProject() string {
	dir := ginkgo.GinkgoT().TempDir()
	old, err := os.Getwd()
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
	ginkgo.DeferCleanup(func() { gomega.Expect(os.Chdir(old)).To(gomega.Succeed()) })
	return dir
}
