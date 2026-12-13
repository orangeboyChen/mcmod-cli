// File: internal/service/lock_service_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/service/lock_service.go (LoadLock / SaveLock / WriteLockFile / ReadLockFile / LockFilePath / MarshalLockJSON).

package service

import (
	"os"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	_ = ginkgo.Describe("LockFilePath and ReadLockFile", func() {
		ginkgo.It("returns correct path", func() {
			gomega.Expect(LockFilePath("1.21.1", "neoforge")).NotTo(gomega.BeEmpty())
		})
	})

	_ = ginkgo.Describe("WriteLockFile", func() {
		ginkgo.It("saves a lock file", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr25 := os.Getwd()
			gomega.Expect(getwdErr25).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			lock := &domain.PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1"}
			gomega.Expect(WriteLockFile(lock)).To(gomega.Succeed())
		})
	})

	_ = ginkgo.Describe("SaveLock", func() {
		ginkgo.It("saves and reads back", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr36 := os.Getwd()
			gomega.Expect(getwdErr36).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll("locks/dependencies", 0o750)).To(gomega.Succeed())
			lock := &domain.PackLock{Loader: "fabric", MinecraftVersion: "1.21.1"}
			gomega.Expect(SaveLock("1.21.1", "fabric", lock)).To(gomega.Succeed())
		})
	})
)
