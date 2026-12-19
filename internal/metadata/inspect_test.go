// File: internal/metadata/inspect_test.go
// Created: 2026-12-19
// Description: Tests inspect.go archive traversal and limits.

package metadata

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

func inspectionFixture(entries map[string][]byte) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, body := range entries {
		entry, err := w.Create(name)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, err = entry.Write(body)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	}
	gomega.Expect(w.Close()).To(gomega.Succeed())
	return buf.Bytes()
}

var _ = ginkgo.Describe("InspectJar", func() {
	ginkgo.It("inspects two nesting levels, mixins, class references and dependency kinds", func() {
		path := filepath.Join(ginkgo.GinkgoT().TempDir(), "mod.jar")
		child := inspectionFixture(map[string][]byte{
			"a.class": classFixture(), "b.class": []byte("invalid"), "example.mixins.json": []byte("{}"), "notes.txt": nil,
			fabricJSON: []byte(`{"id":"inner","depends":{"api":["1.x","2"]},"breaks":{"old":"*"},"conflicts":{"other":">1"}}`),
		})
		middle := inspectionFixture(map[string][]byte{"META-INF/jars/child.jar": child})
		body := inspectionFixture(map[string][]byte{"META-INF/jarjar/mid.jar": middle, neoForgeTOML: []byte("modId='root'"), legacyTOML: []byte("modId='legacy'")})
		gomega.Expect(os.WriteFile(path, body, 0o600)).To(gomega.Succeed())
		jars, err := InspectJar(path, true)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(jars).To(gomega.HaveLen(3))
		gomega.Expect(jars[2].Info.ModID).To(gomega.Equal("root"))
		inner := jars[0]
		gomega.Expect(inner.Path).To(gomega.ContainSubstring("child.jar"))
		gomega.Expect(inner.Skipped).To(gomega.Equal(1))
		gomega.Expect(inner.Overwrites).To(gomega.HaveLen(2))
		gomega.Expect(inner.Configs).To(gomega.HaveLen(1))
		gomega.Expect(inner.Info.Dependencies[0].Ref).To(gomega.Equal("1.x || 2"))
		gomega.Expect(inner.Info.Dependencies[1].Incompatible).To(gomega.BeTrue())
		gomega.Expect(inner.Info.Dependencies[2].Advisory).To(gomega.BeTrue())
	})
	ginkgo.It("charges nested classes to the same budget during preflight and analysis", func() {
		child := inspectionFixture(map[string][]byte{"nested.class": classFixture()})
		body := inspectionFixture(map[string][]byte{"META-INF/jars/child.jar": child})
		r, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		for _, analyze := range []bool{false, true} {
			scan := archiveScan{remaining: uint64(len(child)), analyze: analyze}
			gomega.Expect(scan.walk(r.File, "", 0)).To(gomega.MatchError(errScanLimit))
		}
	})
	ginkgo.It("rejects malformed nested archives and bounds recursive expansion", func() {
		body := inspectionFixture(map[string][]byte{"META-INF/jars/broken.jar": []byte("bad")})
		r, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		var scan archiveScan
		gomega.Expect(scan.walk(r.File, "", 0)).To(gomega.MatchError(errScanLimit))
		scan.remaining = maxScanBytes
		gomega.Expect(scan.walk(r.File, "", 0)).To(gomega.MatchError(gomega.ContainSubstring("broken.jar")))
		gomega.Expect(scan.walk(nil, "", maxJarDepth+1)).To(gomega.MatchError(errScanLimit))
		r.File[0].UncompressedSize64 = maxEntrySize + 1
		gomega.Expect(scan.walk(r.File, "", 0)).To(gomega.MatchError(gomega.ContainSubstring("scan limit")))
	})
})
