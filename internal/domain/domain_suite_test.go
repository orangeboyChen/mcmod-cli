// File: internal/domain/domain_suite_test.go
// Created: 2026-12-09
// Description: Ginkgo test suite for domain package.
package domain

import (
	"testing"
	"time"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/netutil"
)

func TestDomain(t *testing.T) {
	t.Parallel()
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Domain Suite")
}

// Keep retry budget tight so any tests in this suite that touch netutil don't
// wedge the run on a remote 403/429.
var _ = ginkgo.BeforeSuite(func() {
	netutil.SetDefaultRetry(netutil.RetryConfig{
		MaxAttempts: 1,
		BaseDelay:   time.Millisecond,
	})
})
