// File: test/e2e/e2e_suite_test.go
// Created: 2026-12-09
// Description: Ginkgo test suite for mcmod CLI end-to-end tests.

package test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	mcmodBin string

	_ = ginkgo.BeforeSuite(func() {
		buildDir := ginkgo.GinkgoT().TempDir()
		// Build the CLI binary
		mcmodBin = filepath.Join(buildDir, "mcmod")
		cmd := exec.Command("go", "build", "-o", mcmodBin, "github.com/orangeboyChen/mcmod-cli/cmd/mcmod")
		output, err := cmd.CombinedOutput()
		gomega.Expect(err).NotTo(gomega.HaveOccurred(), "build mcmod: %s", string(output))
	})
)

func TestIntegration(t *testing.T) {
	t.Parallel()
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Integration Suite")
}

func runMcmod(dir string, args ...string) (stdoutText, stderrText string, runErr error) {
	cmd := exec.Command(mcmodBin, args...)
	cmd.Dir = dir
	// Isolate the process key; project state is already rooted in cmd.Dir.
	cmd.Env = append(os.Environ(),
		"CURSEFORGE_API_KEY=",
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	// On non-zero exit, surface the captured stderr in the error message
	// so the failure mode is self-describing instead of a bare
	// "exit status 2" with an empty body.
	if err != nil && stderr.Len() > 0 {
		err = fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), stderr.String(), err
}

func writeLockFile(dir, mcVersion, loader string, lock *domain.PackLock) {
	p := filepath.Join(dir, "locks", "dependencies", fmt.Sprintf("%s-%s.json", mcVersion, loader))
	gomega.Expect(os.MkdirAll(filepath.Dir(p), 0o750)).To(gomega.Succeed())
	data, err := json.MarshalIndent(lock, "", "  ")
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(p, data, 0o600)).To(gomega.Succeed())
}

func writeReleaseIndexFile(dir string, index *domain.ReleaseIndex) {
	p := filepath.Join(dir, "locks", "releases", index.MinecraftVersion+".json")
	gomega.Expect(os.MkdirAll(filepath.Dir(p), 0o750)).To(gomega.Succeed())
	data, err := json.MarshalIndent(index, "", "  ")
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(p, data, 0o600)).To(gomega.Succeed())
}
