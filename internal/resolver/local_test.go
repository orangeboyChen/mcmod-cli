// File: internal/resolver/local_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/resolver/local.go (ResolveLocalSource).

package resolver

import (
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("ResolveLocalSource", func() {
	ginkgo.It("returns a LockedSource for an existing jar file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		jar := filepath.Join(dir, "mod.jar")
		gomega.Expect(os.WriteFile(jar, []byte("x"), 0o600)).To(gomega.Succeed())

		src, err := ResolveLocalSource(jar, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(src.Type).To(gomega.Equal("local"))
		gomega.Expect(src.Path).To(gomega.Equal(jar))
		gomega.Expect(src.FileName).To(gomega.Equal("mod.jar"))
	})

	ginkgo.It("expands {mcVersion} and {loader} placeholders", func() {
		dir := ginkgo.GinkgoT().TempDir()
		// File name must match the expanded pattern exactly.
		target := filepath.Join(dir, "1.21.1-neoforge-mod.jar")
		gomega.Expect(os.WriteFile(target, []byte("x"), 0o600)).To(gomega.Succeed())

		pattern := filepath.Join(dir, "{mcVersion}-{loader}-mod.jar")
		src, err := ResolveLocalSource(pattern, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(src.Path).To(gomega.Equal(target))
	})

	ginkgo.It("returns an error when the file is missing", func() {
		_, err := ResolveLocalSource("/no/such/mod.jar", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("returns an error when the path is a directory", func() {
		_, err := ResolveLocalSource(ginkgo.GinkgoT().TempDir(), "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("returns an error when the file is not a .jar", func() {
		dir := ginkgo.GinkgoT().TempDir()
		notJar := filepath.Join(dir, "mod.zip")
		gomega.Expect(os.WriteFile(notJar, []byte("x"), 0o600)).To(gomega.Succeed())
		_, err := ResolveLocalSource(notJar, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})
