// File: internal/service/spec_io_service_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/service/spec_io_service.go (ReadPackSpec / WriteReleaseIndex / ReadReleaseIndex).

package service

import (
	"os"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (
	_ = ginkgo.Describe("ReadPackSpec", func() {
		ginkgo.It("fails in empty dir", func() {
			orig, getwdErr16 := os.Getwd()
			gomega.Expect(getwdErr16).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(ginkgo.GinkgoT().TempDir())).To(gomega.Succeed())
			_, err := ReadPackSpec(".")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("ReadReleaseIndex", func() {
		ginkgo.It("fails for missing index", func() {
			_, err := ReadReleaseIndex("99.99")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})
)
