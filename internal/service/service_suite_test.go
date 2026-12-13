// File: internal/service/service_suite_test.go
// Created: 2026-12-09
// Description: Ginkgo test suite for service package.
package service

import (
	"os"
	"testing"
	"time"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/netutil"
)

func TestService(t *testing.T) {
	t.Parallel()
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Service Suite")
}

// Tighten the global retry budget. Service tests build zips that can touch
// the downloader; with the default 10-attempt exponential backoff, a single
// 403 from a remote API multiplies into tens of seconds of sleep per test.
var _ = ginkgo.BeforeSuite(func() {
	var err error
	serviceTestRoot, err = os.Getwd()
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	netutil.SetDefaultRetry(netutil.RetryConfig{
		MaxAttempts: 1,
		BaseDelay:   time.Millisecond,
	})
})
