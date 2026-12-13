// File: internal/service/release_lock_service_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/service/release_lock_service.go (CreateReleaseRecord).

package service

import (
	"os"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var _ = ginkgo.Describe("CreateReleaseRecord", func() {
	ginkgo.It("creates a release record", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr19 := os.Getwd()
		gomega.Expect(getwdErr19).NotTo(gomega.HaveOccurred())
		defer func() { restoreServiceDir(orig) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(os.MkdirAll("locks/releases", 0o750)).To(gomega.Succeed())
		index, err := CreateReleaseRecord("1.21.1", "0.1.0", "github-release", &domain.ReleaseGitHub{Repo: "o/r", Tag: "v0.1.0"})
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(index.Releases).To(gomega.HaveLen(1))
	})
})
