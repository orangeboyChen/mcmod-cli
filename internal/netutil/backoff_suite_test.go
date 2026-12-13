// File: internal/netutil/backoff_suite_test.go
// Created: 2026-12-09
// Description: Ginkgo test suite for the netutil package.

package netutil

import (
	"testing"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

func TestNetutil(t *testing.T) {
	t.Parallel()
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Netutil Suite")
}
