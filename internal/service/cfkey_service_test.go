// File: internal/service/cfkey_service_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/service/cfkey_service.go (GetCFKey / ConfigureCFKey / ConfigureUserCFKey).

package service

import (
	"os"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("Config", func() {
	ginkgo.It("GetCFKey reads from project config", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr17 := os.Getwd()
		gomega.Expect(getwdErr17).NotTo(gomega.HaveOccurred())
		defer func() { restoreServiceDir(orig) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(ConfigureCFKey("proj-key")).To(gomega.Succeed())
		gomega.Expect(GetCFKey()).To(gomega.Equal("proj-key"))
	})
	ginkgo.It("ConfigureCFKey writes project config", func() {
		dir := ginkgo.GinkgoT().TempDir()
		orig, getwdErr25 := os.Getwd()
		gomega.Expect(getwdErr25).NotTo(gomega.HaveOccurred())
		defer func() { restoreServiceDir(orig) }()
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		gomega.Expect(ConfigureCFKey("test-key")).To(gomega.Succeed())
	})
})
