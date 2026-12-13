// File: internal/cache/cache_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/cache/cache.go.

package cache

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing/iotest"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// --- from boost_test.go (Cache boost) ---.
var _ = ginkgo.Describe("Cache boost", func() {
	ginkgo.It("AtomicMove with nonexistent source fails", func() {
		err := AtomicMove("/nonexistent/src", "/tmp/dst")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("AtomicMove creates destination directory", func() {
		d := ginkgo.GinkgoT().TempDir()
		src := filepath.Join(d, "src.txt")
		dst := filepath.Join(d, "subdir", "dst.txt")
		gomega.Expect(os.WriteFile(src, []byte("data"), 0o600)).To(gomega.Succeed())
		err := AtomicMove(src, dst)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		_, err = os.Stat(dst)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	})

	ginkgo.It("CheckGitHubRelease returns false for missing file", func() {
		ok, size, err := CheckGitHubRelease("owner", "repo", "v1", "nonexistent.jar")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ok).To(gomega.BeFalse())
		gomega.Expect(size).To(gomega.BeZero())
	})

	ginkgo.It("ComputeSHA256 on file works", func() {
		d := ginkgo.GinkgoT().TempDir()
		p := filepath.Join(d, "hash.txt")
		gomega.Expect(os.WriteFile(p, []byte("test"), 0o600)).To(gomega.Succeed())
		hash, err := ComputeSHA256(p)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(hash).To(gomega.HaveLen(64))
	})

	ginkgo.It("EnsureCacheDir works", func() {
		d := ginkgo.GinkgoT().TempDir()
		orig, err := os.Getwd()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(os.Chdir(d)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { gomega.Expect(os.Chdir(orig)).To(gomega.Succeed()) })
		gomega.Expect(EnsureCacheDir()).To(gomega.Succeed())
		_, err = os.Stat(".mcmod/cache")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	})
})

// --- from coverage_test.go (Cache) ---.
var _ = ginkgo.Describe("Cache", func() {
	ginkgo.It("CurseForgePath returns correct path", func() {
		gomega.Expect(CurseForgePath("1", "2", "test.jar")).To(gomega.ContainSubstring("curseforge"))
	})
	ginkgo.It("GitHubReleasePath returns correct path", func() {
		gomega.Expect(GitHubReleasePath("owner", "repo", "v1", "test.jar")).To(gomega.ContainSubstring("github-release"))
	})
	ginkgo.It("URLPath isolates URLs with the same file name", func() {
		first := URLPath("https://example.org/mod.jar?version=1", "mod.jar")
		second := URLPath("https://example.org/mod.jar?version=2", "mod.jar")
		gomega.Expect(first).NotTo(gomega.Equal(second))
		gomega.Expect(first).To(gomega.HaveSuffix(filepath.Join("url", filepath.Base(filepath.Dir(first)), "mod.jar")))
	})
	ginkgo.It("GitCachePath returns correct path", func() {
		gomega.Expect(GitCachePath("owner", "repo")).To(gomega.ContainSubstring("git"))
	})
	ginkgo.It("CheckCurseForge returns false for missing", func() {
		ok, size, err := CheckCurseForge("999", "888", "missing.jar")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ok).To(gomega.BeFalse())
		gomega.Expect(size).To(gomega.BeZero())
	})
	ginkgo.It("CheckGitHubRelease returns false for missing", func() {
		ok, _, err := CheckGitHubRelease("o", "r", "v1", "missing.jar")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ok).To(gomega.BeFalse())
	})
	ginkgo.It("ComputeSHA256 works on a file", func() {
		tmp := filepath.Join(ginkgo.GinkgoT().TempDir(), "sha-test.txt")
		gomega.Expect(os.WriteFile(tmp, []byte("data"), 0o600)).To(gomega.Succeed())
		hash, err := ComputeSHA256(tmp)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(hash).To(gomega.HaveLen(64))
	})
	ginkgo.It("EnsureCacheDir creates dir", func() {
		gomega.Expect(EnsureCacheDir()).To(gomega.Succeed())
	})
	ginkgo.It("AtomicMove moves file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		src := filepath.Join(dir, "atomic-src.txt")
		dst := filepath.Join(dir, "atomic-dst.txt")
		gomega.Expect(os.WriteFile(src, []byte("data"), 0o600)).To(gomega.Succeed())
		gomega.Expect(AtomicMove(src, dst)).To(gomega.Succeed())
	})
})

var _ = ginkgo.Describe("Cache hash and check helpers", func() {
	ginkgo.It("CheckCurseForge returns true when the cache file exists", func() {
		dir := ginkgo.GinkgoT().TempDir()
		wd, err := os.Getwd()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { gomega.Expect(os.Chdir(wd)).To(gomega.Succeed()) })

		p := ".mcmod/cache/curseforge/1/2/m.jar"
		gomega.Expect(os.MkdirAll(filepath.Dir(p), 0o750)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(p, []byte("x"), 0o600)).To(gomega.Succeed())
		ok, _, err := CheckCurseForge("1", "2", "m.jar")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ok).To(gomega.BeTrue())
		ok, _, err = CheckCurseForge("99", "99", "nope.jar")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ok).To(gomega.BeFalse())
	})

	ginkgo.It("CheckGitHubRelease returns true when the cache file exists", func() {
		dir := ginkgo.GinkgoT().TempDir()
		wd, err := os.Getwd()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { gomega.Expect(os.Chdir(wd)).To(gomega.Succeed()) })

		p := ".mcmod/cache/github-release/o/r/v1/m.jar"
		gomega.Expect(os.MkdirAll(filepath.Dir(p), 0o750)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(p, []byte("x"), 0o600)).To(gomega.Succeed())
		ok, _, err := CheckGitHubRelease("o", "r", "v1", "m.jar")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ok).To(gomega.BeTrue())
		ok, _, err = CheckGitHubRelease("nope", "nope", "v1", "m.jar")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(ok).To(gomega.BeFalse())
	})

	ginkgo.It("ComputeSHA256 hashes file contents", func() {
		dir := ginkgo.GinkgoT().TempDir()
		p := filepath.Join(dir, "h.txt")
		gomega.Expect(os.WriteFile(p, []byte("hello"), 0o600)).To(gomega.Succeed())
		// sha256("hello") = 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
		hash, err := ComputeSHA256(p)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(hash).To(gomega.Equal("2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"))
	})

	ginkgo.It("ComputeSHA256 returns an error for a missing file", func() {
		_, err := ComputeSHA256("/no/such/file")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("AtomicMove overwrites an existing destination", func() {
		dir := ginkgo.GinkgoT().TempDir()
		src := filepath.Join(dir, "src.txt")
		dst := filepath.Join(dir, "dst.txt")
		gomega.Expect(os.WriteFile(src, []byte("new"), 0o600)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(dst, []byte("old"), 0o600)).To(gomega.Succeed())
		gomega.Expect(AtomicMove(src, dst)).To(gomega.Succeed())
		data, err := os.ReadFile(dst)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(string(data)).To(gomega.Equal("new"))
	})
})

var _ = ginkgo.Describe("Cache write failures", func() {
	ginkgo.It("rejects a destination below a regular file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		src := filepath.Join(dir, "src.jar")
		parent := filepath.Join(dir, "blocker")
		gomega.Expect(os.WriteFile(src, []byte("jar"), 0o600)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(parent, []byte("file"), 0o600)).To(gomega.Succeed())
		gomega.Expect(AtomicMove(src, filepath.Join(parent, "mod.jar"))).NotTo(gomega.Succeed())
		gomega.Expect(src).To(gomega.BeAnExistingFile())
	})

	ginkgo.It("does not create a cache file below a regular file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		parent := filepath.Join(dir, "blocker")
		gomega.Expect(os.WriteFile(parent, []byte("file"), 0o600)).To(gomega.Succeed())
		_, err := StoreDownload(filepath.Join(parent, "mod.jar"), strings.NewReader("jar"))
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("create download cache directory")))
	})

	ginkgo.It("reports a cache directory that cannot create temporary files", func() {
		dir := ginkgo.GinkgoT().TempDir()
		restricted := filepath.Join(dir, "restricted")
		gomega.Expect(os.Mkdir(restricted, 0o000)).To(gomega.Succeed())
		_, err := StoreDownload(filepath.Join(restricted, "mod.jar"), strings.NewReader("jar"))
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("create temporary download")))
	})

	ginkgo.It("removes the temporary download if the destination is a directory", func() {
		dir := ginkgo.GinkgoT().TempDir()
		target := filepath.Join(dir, "mod.jar")
		gomega.Expect(os.Mkdir(target, 0o750)).To(gomega.Succeed())
		_, err := StoreDownload(target, strings.NewReader("jar"))
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("publish download")))
		entries, err := os.ReadDir(dir)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(entries).To(gomega.HaveLen(1))
		gomega.Expect(entries[0].Name()).To(gomega.Equal("mod.jar"))
	})
})

var _ = ginkgo.Describe("Cache path safety", func() {
	ginkgo.It("reports a CurseForge cache stat error", func() {
		dir := ginkgo.GinkgoT().TempDir()
		previous, err := os.Getwd()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { gomega.Expect(os.Chdir(previous)).To(gomega.Succeed()) })
		path := CurseForgePath("1", "2", "loop.jar")
		gomega.Expect(os.MkdirAll(filepath.Dir(path), 0o750)).To(gomega.Succeed())
		gomega.Expect(os.Symlink("loop.jar", path)).To(gomega.Succeed())
		_, _, err = CheckCurseForge("1", "2", "loop.jar")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("reports a GitHub release cache stat error", func() {
		dir := ginkgo.GinkgoT().TempDir()
		previous, err := os.Getwd()
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
		ginkgo.DeferCleanup(func() { gomega.Expect(os.Chdir(previous)).To(gomega.Succeed()) })
		path := GitHubReleasePath("owner", "repo", "v1", "loop.jar")
		gomega.Expect(os.MkdirAll(filepath.Dir(path), 0o750)).To(gomega.Succeed())
		gomega.Expect(os.Symlink("loop.jar", path)).To(gomega.Succeed())
		_, _, err = CheckGitHubRelease("owner", "repo", "v1", "loop.jar")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("reports a hash directory that is a regular file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		parent := filepath.Join(dir, "blocker")
		gomega.Expect(os.WriteFile(parent, []byte("file"), 0o600)).To(gomega.Succeed())
		_, err := ComputeSHA256(filepath.Join(parent, "mod.jar"))
		gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("open hash directory")))
	})

	ginkgo.It("rejects a hash path escaping its containing directory", func() {
		dir := ginkgo.GinkgoT().TempDir()
		inside := filepath.Join(dir, "inside")
		gomega.Expect(os.Mkdir(inside, 0o750)).To(gomega.Succeed())
		gomega.Expect(os.WriteFile(filepath.Join(dir, "outside.jar"), []byte("outside"), 0o600)).To(gomega.Succeed())
		gomega.Expect(os.Symlink(filepath.Join("..", "outside.jar"), filepath.Join(inside, "escape.jar"))).To(gomega.Succeed())
		_, err := ComputeSHA256(filepath.Join(inside, "escape.jar"))
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

// --- from ResolvedIDPath ---

var _ = ginkgo.Describe("ResolvedIDPath", func() {
	ginkgo.It("returns the canonical path under .mcmod/cache/resolved", func() {
		gomega.Expect(ResolvedIDPath("1.21.1", "neoforge")).To(gomega.Equal(".mcmod/cache/resolved/1.21.1-neoforge.json"))
		gomega.Expect(ResolvedIDPath("1.20.4", "fabric")).To(gomega.Equal(".mcmod/cache/resolved/1.20.4-fabric.json"))
	})

	ginkgo.Describe("StoreDownload", func() {
		ginkgo.It("publishes complete bytes and returns their SHA256", func() {
			dir := ginkgo.GinkgoT().TempDir()
			path := filepath.Join(dir, "nested", "mod.jar")
			hash, err := StoreDownload(path, strings.NewReader("hello"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(hash).To(gomega.Equal("2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"))
			root, err := os.OpenRoot(dir)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ginkgo.DeferCleanup(func() { gomega.Expect(root.Close()).To(gomega.Succeed()) })
			data, err := root.ReadFile(filepath.Join("nested", "mod.jar"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.Equal("hello"))
		})

		ginkgo.It("keeps an existing cache file intact when the response is interrupted", func() {
			dir := ginkgo.GinkgoT().TempDir()
			path := filepath.Join(dir, "mod.jar")
			gomega.Expect(os.WriteFile(path, []byte("complete"), 0o600)).To(gomega.Succeed())
			body := io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(io.ErrUnexpectedEOF))
			_, err := StoreDownload(path, body)
			gomega.Expect(err).To(gomega.HaveOccurred())
			root, err := os.OpenRoot(dir)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ginkgo.DeferCleanup(func() { gomega.Expect(root.Close()).To(gomega.Succeed()) })
			data, err := root.ReadFile("mod.jar")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.Equal("complete"))
			entries, err := os.ReadDir(dir)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(entries).To(gomega.HaveLen(1))
		})

		ginkgo.It("does not cache an empty response", func() {
			path := filepath.Join(ginkgo.GinkgoT().TempDir(), "mod.jar")
			_, err := StoreDownload(path, strings.NewReader(""))
			gomega.Expect(err).To(gomega.MatchError(gomega.ContainSubstring("empty response")))
			gomega.Expect(path).NotTo(gomega.BeAnExistingFile())
		})
	})
})
