// File: internal/cli/commands_validate_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod validate` subcommand.

package cli

import (
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (
	_ = ginkgo.Describe("validate", func() {
		ginkgo.It("validate with no spec errors", func() {
			chdirTemp("")
			_, _, err := runCLI("validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate invalid spec errors", func() {
			chdirTemp(`{"packName":"","packVersion":"","minecraftVersion":"","loaderName":[]}`)
			_, _, err := runCLI("validate")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --lock with bad file errors", func() {
			chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("validate", "--lock", "/no/such/lock.json")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --release-index with bad file errors", func() {
			chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("validate", "--release-index", "/no/such/index.json")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --lock with bad JSON errors", func() {
			dir := chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			p := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(p, []byte("{not json"), 0o600)).To(gomega.Succeed())
			_, _, err := runCLI("validate", "--lock", p)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --release-index with bad JSON errors", func() {
			dir := chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			p := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(p, []byte("{not json"), 0o600)).To(gomega.Succeed())
			_, _, err := runCLI("validate", "--release-index", p)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --release-index with bad structure errors", func() {
			dir := chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			p := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(p, []byte(`{"type":"package","packName":"p","minecraftVersion":"1.21.1","releases":"bad"}`), 0o600)).To(gomega.Succeed())
			_, _, err := runCLI("validate", "--release-index", p)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --release-index with empty releases succeeds", func() {
			dir := chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			p := filepath.Join(dir, "good.json")
			gomega.Expect(os.WriteFile(p, []byte(`{"type":"package","packName":"p","minecraftVersion":"1.21.1","releases":[]}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runCLI("validate", "--release-index", p)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Release index is valid"))
		})
		ginkgo.It("validate --spec with bad file errors", func() {
			chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			_, _, err := runCLI("validate", "--spec", "/no/such/spec.json")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --spec with bad JSON errors", func() {
			dir := chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			p := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(p, []byte("{not json"), 0o600)).To(gomega.Succeed())
			_, _, err := runCLI("validate", "--spec", p)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --lock with valid lock file succeeds", func() {
			dir := chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			p := filepath.Join(dir, "lock.json")
			gomega.Expect(os.WriteFile(p, []byte(`{"loader":"neoforge","minecraftVersion":"1.21.1","mods":{"m":{"name":"M","source":{"type":"local","path":"./m.jar","fileName":"m.jar"}}}}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runCLI("validate", "--lock", p)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Lock file is valid"))
		})
		ginkgo.It("validate --lock with bad structure errors", func() {
			dir := chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			p := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(p, []byte(`{"loader":"neoforge","minecraftVersion":"1.21.1","mods":"bad"}`), 0o600)).To(gomega.Succeed())
			_, _, err := runCLI("validate", "--lock", p)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("validate --spec with valid file succeeds", func() {
			dir := chdirTemp(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
			p := filepath.Join(dir, "spec.json")
			gomega.Expect(os.WriteFile(p, []byte(`{"packName":"v","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runCLI("validate", "--spec", p)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("packspec.json is valid"))
		})
	})

	_ = ginkgo.Describe("CLI extra4 - newValidateCmd paths", func() {
		ginkgo.It("validate with --spec and bad JSON fails", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr105 := os.Getwd()
			gomega.Expect(getwdErr105).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			bad := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(bad, []byte("{not json"), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"validate", "--spec", bad})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("validate with --lock and bad JSON fails", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr118 := os.Getwd()
			gomega.Expect(getwdErr118).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			bad := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(bad, []byte("{not json"), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"validate", "--lock", bad})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("validate with --release-index and bad JSON fails", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr131 := os.Getwd()
			gomega.Expect(getwdErr131).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			bad := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(bad, []byte("{not json"), 0o600)).To(gomega.Succeed())
			cmd := NewApp()
			cmd.SetArgs([]string{"validate", "--release-index", bad})
			err := cmd.Execute()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})
)
