// File: internal/downloader/downloader_suite_test.go
// Created: 2026-12-09
// Description: Ginkgo test suite for downloader package.

package downloader

import (
	"testing"
	"time"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/netutil"
)

func TestDownloader(t *testing.T) {
	t.Parallel()
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Downloader Suite")
}

// Tighten the global retry budget so specs that hit the real network
// (with a bad/missing API key) finish promptly instead of backing off
// for many seconds between attempts.
var _ = ginkgo.BeforeSuite(func() {
	netutil.SetDefaultRetry(netutil.RetryConfig{
		MaxAttempts: 1,
		BaseDelay:   time.Millisecond,
	})
})
