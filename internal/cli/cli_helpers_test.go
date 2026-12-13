// File: internal/cli/cli_helpers_test.go
// Created: 2026-12-09
// Description: Test helpers shared by cli/*_test.go files (GinkgoT temp dir, CLI execution capture, spec/lock writers).

package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

// chdirTemp changes the working directory to a fresh temp dir for the duration
// of the test and writes the provided packspec.json. Returns the temp dir.
// Project configuration stays inside that temporary working directory.
func chdirTemp(spec string) string {
	dir := ginkgo.GinkgoT().TempDir()
	orig, getwdErr25 := os.Getwd()
	gomega.Expect(getwdErr25).NotTo(gomega.HaveOccurred())
	ginkgo.DeferCleanup(func() {
		gomega.Expect(os.Chdir(orig)).To(gomega.Succeed())
	})
	gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
	if spec != "" {
		gomega.Expect(os.WriteFile(filepath.Join(dir, "packspec.json"), []byte(spec), 0o600)).To(gomega.Succeed())
	}
	return dir
}

// runCLI executes the cobra app with the given args and returns (stdout, stderr, err).
// It captures both the cobra buffers and direct os.Stdout/os.Stderr writes
// (some commands use fmt.Println directly rather than cmd.OutOrStderr()).
func runCLI(args ...string) (stdoutText, stderrText string, runErr error) {
	cmd := NewApp()
	out := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetErr(errBuf)
	cmd.SilenceErrors = false
	cmd.SilenceUsage = false
	cmd.SetArgs(args)
	origStdout := os.Stdout
	origStderr := os.Stderr
	rOut, wOut, ignoredErr51 := os.Pipe()
	gomega.Expect(ignoredErr51).NotTo(gomega.HaveOccurred())
	rErr, wErr, ignoredErr52 := os.Pipe()
	gomega.Expect(ignoredErr52).NotTo(gomega.HaveOccurred())
	os.Stdout = wOut
	os.Stderr = wErr
	err := cmd.Execute()
	gomega.Expect(wOut.Close()).To(gomega.Succeed())
	gomega.Expect(wErr.Close()).To(gomega.Succeed())
	os.Stdout = origStdout
	os.Stderr = origStderr
	stdoutBytes, ignoredErr60 := io.ReadAll(rOut)
	gomega.Expect(ignoredErr60).NotTo(gomega.HaveOccurred())
	stderrBytes, ignoredErr61 := io.ReadAll(rErr)
	gomega.Expect(ignoredErr61).NotTo(gomega.HaveOccurred())
	return out.String() + string(stdoutBytes), errBuf.String() + string(stderrBytes), err
}

func ensureLocksDir(dir string) {
	gomega.Expect(os.MkdirAll(filepath.Join(dir, "locks", "dependencies"), 0o750)).To(gomega.Succeed())
}

func writeLockJSON(dir string, lock *domain.PackLock) {
	p := filepath.Join(dir, "locks", "dependencies", lock.MinecraftVersion+"-"+lock.Loader+".json")
	data, ignoredErr75 := json.MarshalIndent(lock, "", "  ")
	gomega.Expect(ignoredErr75).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(p, data, 0o600)).To(gomega.Succeed())
}
