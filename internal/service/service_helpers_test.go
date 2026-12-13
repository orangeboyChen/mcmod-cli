// File: internal/service/service_helpers_test.go
// Created: 2026-12-09
// Description: Test helpers shared by service/*_test.go files.

package service

import (
	"net/http"
	"os"
	"strings"

	"github.com/onsi/gomega"
)

var serviceTestRoot string

type serviceRedirectTransport struct {
	target string
	base   http.RoundTripper
}

func (t serviceRedirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	redirected := req.Clone(req.Context())
	redirected.URL.Scheme = "http"
	redirected.URL.Host = strings.TrimPrefix(t.target, "http://")
	return t.base.RoundTrip(redirected)
}

func restoreServiceDir(dir string) {
	if err := os.Chdir(dir); err == nil {
		return
	}
	gomega.Expect(os.Chdir(serviceTestRoot)).To(gomega.Succeed())
}
