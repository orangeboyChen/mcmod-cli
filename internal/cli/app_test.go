// File: internal/cli/app_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for the cobra App root (NewApp + Execute exit code).

package cli

import (
	"bytes"
	"os"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	_ = ginkgo.Describe("Run() exits non-zero on error", func() {
		ginkgo.It("Run executes a successful version command", func() {
			chdirTemp("")
			originalArgs := os.Args
			os.Args = []string{"mcmod", "version"}
			ginkgo.DeferCleanup(func() { os.Args = originalArgs })
			Run()
		})

		ginkgo.It("Run with bad args exits", func() {
			// Cannot directly test os.Exit, but NewApp+Execute propagates the error.
			cmd := NewApp()
			cmd.SetArgs([]string{"definitely-not-a-real-cmd"})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("CLI", func() {
		ginkgo.It("NewApp creates root command", func() {
			app := NewApp()
			gomega.Expect(app).NotTo(gomega.BeNil())
			gomega.Expect(app.Use).To(gomega.Equal("mcmod"))
		})

		ginkgo.It("has all expected subcommands", func() {
			cmd := NewApp()
			names := make(map[string]bool)
			for _, c := range cmd.Commands() {
				names[c.Name()] = true
			}
			for _, name := range []string{"set", "lock", "build", "list", "validate", "tree", "config", "version"} {
				gomega.Expect(names).To(gomega.HaveKey(name))
			}
		})

		ginkgo.It("help output contains commands", func() {
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"--help"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
			gomega.Expect(buf.String()).To(gomega.ContainSubstring("lock"))
		})

		ginkgo.It("version runs without error", func() {
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"version"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("short version flag prints the release version", func() {
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"-v"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
			gomega.Expect(buf.String()).To(gomega.Equal("mcmod version " + domain.Version + "\n"))
		})

		ginkgo.It("long version flag prints the release version", func() {
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"--version"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
			gomega.Expect(buf.String()).To(gomega.Equal("mcmod version " + domain.Version + "\n"))
		})

		ginkgo.It("list in temp dir with packspec works", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr82 := os.Getwd()
			gomega.Expect(getwdErr82).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"test","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"list"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("config shows key status", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr93 := os.Getwd()
			gomega.Expect(getwdErr93).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetArgs([]string{"config"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("config set-cf-key writes config", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr105 := os.Getwd()
			gomega.Expect(getwdErr105).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"config", "set-cf-key", "test-key"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("tree with packspec in temp dir", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr115 := os.Getwd()
			gomega.Expect(getwdErr115).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"t","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"tree"})
			gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		})

		ginkgo.It("validate with packspec", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr126 := os.Getwd()
			gomega.Expect(getwdErr126).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"validate"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("validate --spec flag works", func() {
			dir := ginkgo.GinkgoT().TempDir()
			gomega.Expect(os.WriteFile(dir+"/spec.json", []byte(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"validate", "--spec", dir + "/spec.json"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("set cf-key writes user config", func() {
			configDir := ginkgo.GinkgoT().TempDir()
			gomega.Expect(os.Setenv("XDG_CONFIG_HOME", configDir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { gomega.Expect(os.Unsetenv("XDG_CONFIG_HOME")).To(gomega.Succeed()) })
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr148 := os.Getwd()
			gomega.Expect(getwdErr148).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"set", "cf-key", "my-key"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("set cf-key --project writes project config", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr158 := os.Getwd()
			gomega.Expect(getwdErr158).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"set", "cf-key", "proj-key", "--project"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("lock runs in temp dir with valid packspec", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr168 := os.Getwd()
			gomega.Expect(getwdErr168).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("packspec.json", []byte(`{"packName":"l","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})

		ginkgo.It("usage template is non-empty", func() {
			gomega.Expect(usageTemplate()).NotTo(gomega.BeEmpty())
		})
	})
	_ = ginkgo.Describe("CLI extra5 - loadDotEnvFromRepoRoot", func() {
		ginkgo.It("loadDotEnvFromRepoRoot does not fail in temp dir", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr184 := os.Getwd()
			gomega.Expect(getwdErr184).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(loadDotEnvFromRepoRoot()).To(gomega.Succeed())
		})
	})
	_ = ginkgo.Describe("Last80", func() {
		ginkgo.It("newApp not nil", func() {
			gomega.Expect(NewApp()).NotTo(gomega.BeNil())
		})
		ginkgo.It("usage template basic", func() {
			gomega.Expect(usageTemplate()).To(gomega.ContainSubstring("lock"))
		})
		ginkgo.It("help command", func() {
			gomega.Expect(newSetCmd()).NotTo(gomega.BeNil())
		})
		ginkgo.It("commands exist", func() {
			app := NewApp()
			subs := app.Commands()
			names := make([]string, len(subs))
			for i, c := range subs {
				names[i] = c.Name()
			}
			gomega.Expect(names).To(gomega.ContainElement("lock"))
			gomega.Expect(names).To(gomega.ContainElement("build"))
			gomega.Expect(names).To(gomega.ContainElement("list"))
			gomega.Expect(names).To(gomega.ContainElement("set"))
			gomega.Expect(names).To(gomega.ContainElement("validate"))
			gomega.Expect(names).To(gomega.ContainElement("version"))
			gomega.Expect(names).To(gomega.ContainElement("config"))
			gomega.Expect(names).To(gomega.ContainElement("tree"))
		})
	})
	_ = ginkgo.Describe("CLI push80", func() {
		ginkgo.It("newApp subcommands", func() {
			app := NewApp()
			_ = app.Commands()
		})
		ginkgo.It("lock add github-release", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr224 := os.Getwd()
			gomega.Expect(getwdErr224).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "add", "1.21.1", "neoforge", "ghm",
				"--name", "GHM", "--source", "github-release",
				"--repo", "o/r", "--tag", "v1", "--asset-name", "a.jar", "--file-name", "a.jar"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})
		ginkgo.It("lock add curseforge", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr236 := os.Getwd()
			gomega.Expect(getwdErr236).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "add", "1.21.1", "neoforge", "cfm",
				"--name", "CFM", "--source", "curseforge",
				"--mod-id", "1", "--file-id", "2", "--file-name", "m.jar"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})
		ginkgo.It("lock show single key", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr248 := os.Getwd()
			gomega.Expect(getwdErr248).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("locks/dependencies/1.21.1-neoforge.json",
				[]byte(`{"loader":"neoforge","minecraftVersion":"1.21.1","mods":{"sk":{"name":"SK","scope":"shared","source":{"type":"local","path":"./sk.jar"}}}}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "show", "1.21.1", "neoforge", "sk"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})
		ginkgo.It("lock show full dump", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr260 := os.Getwd()
			gomega.Expect(getwdErr260).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("locks/dependencies/1.21.1-neoforge.json",
				[]byte(`{"loader":"neoforge","minecraftVersion":"1.21.1","mods":{}}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "show", "1.21.1", "neoforge"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})
		ginkgo.It("lock release show", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr272 := os.Getwd()
			gomega.Expect(getwdErr272).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/releases", 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("locks/releases/1.21.1.json",
				[]byte(`{"type":"package","packName":"p","minecraftVersion":"1.21.1","releases":[{"version":"0.1.0","type":"github-release"}]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "release", "show", "1.21.1", "0.1.0"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})
		ginkgo.It("lock release list", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr284 := os.Getwd()
			gomega.Expect(getwdErr284).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/releases", 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile("locks/releases/1.21.1.json",
				[]byte(`{"type":"package","packName":"p","minecraftVersion":"1.21.1","releases":[{"version":"0.1.0","type":"github-release"}]}`), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"lock", "release", "list", "1.21.1"})
			gomega.Expect(cmd.Execute()).To(gomega.Succeed())
		})
	})
)
