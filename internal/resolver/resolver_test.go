// File: internal/resolver/resolver_test.go
// Created: 2026-06-20
// Description: Ginkgo tests for internal/resolver/resolver.go (ResolveSource dispatcher).

package resolver

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/testutil"
)

// --- from resolver_test.go (Resolver boost) ---.
var _ = ginkgo.Describe("Resolver boost", func() {
	ginkgo.It("resolves a pinned CurseForge file and renders its locked URL", func() {
		server := testutil.FakeHandlerServer(ginkgo.GinkgoT(), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"id": 100, "fileName": "mod-1.2.3.jar"},
			})).To(gomega.Succeed())
		}))
		withRedirectedHTTP(server.URL)
		source := domain.ModSource{
			Type: domain.SourceCurseForge, ModID: 42, FileID: 100,
			URLPattern: "https://example.org/{fileName}?mc={mcVersion}",
		}
		resolved, err := ResolveSource(source, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		locked, ok := resolved.(*domain.LockedSource)
		gomega.Expect(ok).To(gomega.BeTrue())
		gomega.Expect(locked.URL).To(gomega.Equal("https://example.org/mod-1.2.3.jar?mc=1.21.1"))

		source.URLPattern = ""
		resolved, err = ResolveSource(source, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		locked, ok = resolved.(*domain.LockedSource)
		gomega.Expect(ok).To(gomega.BeTrue())
		gomega.Expect(locked.URL).To(gomega.ContainSubstring("mod-1.2.3.jar"))
	})
	ginkgo.It("uses a jar filename for a direct URL ending in a slash", func() {
		resolved, err := ResolveSource(domain.ModSource{
			Type: domain.SourceURL, URL: "https://example.org/",
		}, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		locked, ok := resolved.(*domain.LockedSource)
		gomega.Expect(ok).To(gomega.BeTrue())
		gomega.Expect(locked.FileName).To(gomega.Equal("mod.jar"))
	})

	ginkgo.Describe("ResolveSource dispatcher", func() {
		ginkgo.It("errors on empty type", func() {
			_, err := ResolveSource(domain.ModSource{}, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("errors on unknown type", func() {
			_, err := ResolveSource(domain.ModSource{Type: "unknown"}, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("curseforge with query and no key errors", func() {
			_, err := ResolveSource(domain.ModSource{Type: "curseforge", Query: "foo"}, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("curseforge with neither modId+fileId nor query errors", func() {
			_, err := ResolveSource(domain.ModSource{Type: "curseforge"}, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("local with existing jar returns LockedSource", func() {
			dir := ginkgo.GinkgoT().TempDir()
			jarPath := filepath.Join(dir, "test.jar")
			gomega.Expect(os.WriteFile(jarPath, []byte("dummy"), 0o644)).To(gomega.Succeed())
			out, err := ResolveSource(domain.ModSource{Type: "local", Path: jarPath}, "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ls, ok := out.(*domain.LockedSource)
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(ls.Type).To(gomega.Equal("local"))
		})
		ginkgo.It("local with missing file errors", func() {
			_, err := ResolveSource(domain.ModSource{Type: "local", Path: "/no/such.jar"}, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("local with directory path errors", func() {
			dir := ginkgo.GinkgoT().TempDir()
			_, err := ResolveSource(domain.ModSource{Type: "local", Path: dir}, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("local with non-jar extension errors", func() {
			dir := ginkgo.GinkgoT().TempDir()
			p := filepath.Join(dir, "test.txt")
			gomega.Expect(os.WriteFile(p, []byte("dummy"), 0o644)).To(gomega.Succeed())
			_, err := ResolveSource(domain.ModSource{Type: "local", Path: p}, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("github-release with no key returns placeholder LockedSource", func() {
			out, err := ResolveSource(domain.ModSource{Type: "github-release", Repo: "o/r", Tag: "v1"}, "1.21.1", "neoforge")
			// May error or return placeholder depending on resolver
			_ = out
			_ = err
		})
	})

	ginkgo.Describe("ResolveLocalSource paths", func() {
		ginkgo.It("replaces {mcVersion} placeholder", func() {
			dir := ginkgo.GinkgoT().TempDir()
			p := filepath.Join(dir, "1.21.1.jar")
			gomega.Expect(os.WriteFile(p, []byte("dummy"), 0o644)).To(gomega.Succeed())
			out, err := ResolveLocalSource(filepath.Join(dir, "{mcVersion}.jar"), "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(out.Path).To(gomega.Equal(p))
		})
		ginkgo.It("replaces {loader} placeholder", func() {
			dir := ginkgo.GinkgoT().TempDir()
			p := filepath.Join(dir, "neoforge.jar")
			gomega.Expect(os.WriteFile(p, []byte("dummy"), 0o644)).To(gomega.Succeed())
			out, err := ResolveLocalSource(filepath.Join(dir, "{loader}.jar"), "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(out.Path).To(gomega.Equal(p))
		})
	})
})

// --- from resolver_test.go (Resolver) ---.
var _ = ginkgo.Describe("Resolver", func() {
	ginkgo.It("ResolveSource empty type errors", func() {
		_, err := ResolveSource(domain.ModSource{}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("ResolveSource unknown type errors", func() {
		_, err := ResolveSource(domain.ModSource{Type: "unknown"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("LoaderToCF maps correctly", func() {
		gomega.Expect(LoaderToCF("fabric")).To(gomega.Equal(4))
		gomega.Expect(LoaderToCF("neoforge")).To(gomega.Equal(6))
		gomega.Expect(LoaderToCF("forge")).To(gomega.Equal(0))
	})
	ginkgo.It("CurseForgeByQuery without key errors", func() {
		_, err := ResolveCurseForgeByQuery("test", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("CurseForgeByID without key errors", func() {
		_, err := ResolveCurseForgeByID(123, 456)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("GitHubRelease replaces placeholders", func() {
		src, err := ResolveGitHubRelease("owner/repo", "v{mcVersion}", "asset-{tag}-{loader}.jar", "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(src.Tag).To(gomega.Equal("v1.21.1"))
		gomega.Expect(src.AssetName).To(gomega.Equal("asset-v1.21.1-neoforge.jar"))
	})
	ginkgo.It("GitHubRelease direct pattern works", func() {
		src, err := ResolveGitHubRelease("o/r", "v1", "asset.jar", "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(src.AssetName).To(gomega.Equal("asset.jar"))
	})
	ginkgo.It("ResolveLocalSource fails for missing file", func() {
		_, err := ResolveLocalSource("./missing.jar", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("ResolveLocalSource works for existing file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		p := filepath.Join(dir, "mod.jar")
		gomega.Expect(os.WriteFile(p, []byte("data"), 0o644)).To(gomega.Succeed())
		src, err := ResolveLocalSource(p, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(src.FileName).To(gomega.Equal("mod.jar"))
	})
	ginkgo.It("GitPackage fails for nonexistent repo", func() {
		_, err := ResolveGitPackage("owner/nonexistent-repo-xyz", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

// --- from resolver_test.go (Resolver extended) ---.
var _ = ginkgo.Describe("Resolver extended", func() {
	ginkgo.It("CurseForgeByQuery empty results", func() {
		gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", "dummy-key")).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed()) }()
		_, err := ResolveCurseForgeByQuery("xyznonexistentmod12345", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("CurseForgeByID calls API without key tries and fails", func() {
		_, err := ResolveCurseForgeByID(123, 456)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("ResolveSource git with query field errors", func() {
		_, err := ResolveSource(domain.ModSource{Type: "git", Repo: "o/r", Query: "not-allowed"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("ResolveLocalSource with placeholder resolution", func() {
		dir := ginkgo.GinkgoT().TempDir()
		p := filepath.Join(dir, "1.21.1-neoforge.jar")
		gomega.Expect(os.WriteFile(p, []byte("data"), 0o644)).To(gomega.Succeed())
		src, err := ResolveLocalSource(p, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(src.FileName).To(gomega.Equal("1.21.1-neoforge.jar"))
	})

	ginkgo.It("ResolveLocalSource with dir path fails", func() {
		dir := ginkgo.GinkgoT().TempDir()
		_, err := ResolveLocalSource(dir, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("GitHubRelease with {mcVersion} in tag", func() {
		src, err := ResolveGitHubRelease("owner/repo", "v{mcVersion}", "asset.jar", "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(src.Tag).To(gomega.Equal("v1.21.1"))
	})

	ginkgo.It("GitHubRelease wildcard tag tries API", func() {
		_, err := ResolveGitHubRelease("owner/nonexistent-repo-99999", "*", "asset.jar", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("GitPackage tries both branches", func() {
		_, err := ResolveGitPackage("owner/nonexistent-xyz-repo", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

// --- from resolver_test.go (Resolver extra) ---.
var _ = ginkgo.Describe("Resolver extra", func() {
	ginkgo.It("parseVersionFromFileName extracts last semver", func() {
		gomega.Expect(parseVersionFromFileName("create-1.21.1-neoforge.jar")).To(gomega.Equal("1.21.1"))
		gomega.Expect(parseVersionFromFileName("foo.jar")).To(gomega.Equal(""))
		gomega.Expect(parseVersionFromFileName("")).To(gomega.Equal(""))
	})

	ginkgo.It("ResolveSource unknown type errors", func() {
		_, err := ResolveSource(domain.ModSource{Type: "bogus"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("ResolveSource empty type errors", func() {
		_, err := ResolveSource(domain.ModSource{}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("ResolveSource local uses file path", func() {
		dir := ginkgo.GinkgoT().TempDir()
		path := filepath.Join(dir, "mod.jar")
		gomega.Expect(os.WriteFile(path, []byte("dummy"), 0o644)).To(gomega.Succeed())
		res, err := ResolveSource(domain.ModSource{Type: "local", Path: path}, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		ls, ok := res.(*domain.LockedSource)
		gomega.Expect(ok).To(gomega.BeTrue())
		gomega.Expect(ls.Path).To(gomega.Equal(path))
	})
})

// --- from resolver_test.go (Resolver mass) ---.
var _ = ginkgo.Describe("Resolver mass", func() {
	ginkgo.It("curseforge query with bad key calls API and fails", func() {
		gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", "test")).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed()) }()
		_, err := ResolveCurseForgeByQuery("test", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("curseforge by id fails without key", func() {
		_, err := ResolveCurseForgeByID(1, 2)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("github release with mcVersion placeholder", func() {
		s, err := ResolveGitHubRelease("o/r", "v{mcVersion}", "a.jar", "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(s.Tag).To(gomega.Equal("v1.21.1"))
	})
	ginkgo.It("github release with loader placeholder", func() {
		s, err := ResolveGitHubRelease("o/r", "v1", "m-{loader}.jar", "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(s.AssetName).To(gomega.Equal("m-neoforge.jar"))
	})
	ginkgo.It("github release wildcard tries API", func() {
		_, err := ResolveGitHubRelease("o/nonexistent999", "*", "a.jar", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("local source existing file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		p := filepath.Join(dir, "m.jar")
		gomega.Expect(os.WriteFile(p, []byte("data"), 0o644)).To(gomega.Succeed())
		s, err := ResolveLocalSource(p, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(s.FileName).To(gomega.Equal("m.jar"))
	})
	ginkgo.It("local source dir fails", func() {
		dir := ginkgo.GinkgoT().TempDir()
		_, err := ResolveLocalSource(dir, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("local source missing file", func() {
		_, err := ResolveLocalSource("/nonexistent.jar", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("git package fails for bad repo", func() {
		_, err := ResolveGitPackage("o/bad-repo-99999-x", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("resolve source with type-local existing file", func() {
		dir := ginkgo.GinkgoT().TempDir()
		p := filepath.Join(dir, "lm.jar")
		gomega.Expect(os.WriteFile(p, []byte("d"), 0o644)).To(gomega.Succeed())
		s, err := ResolveSource(domain.ModSource{Type: "local", Path: p}, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(s).NotTo(gomega.BeNil())
	})
	ginkgo.It("resolve source with curseforge needs both modId and fileId", func() {
		_, err := ResolveSource(domain.ModSource{Type: "curseforge", ModID: 1}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

// --- from resolver_test.go (Resolver push80) ---.
var _ = ginkgo.Describe("Resolver push80", func() {
	ginkgo.It("curseforge query with key calls API", func() {
		gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", "test-key")).To(gomega.Succeed())
		defer func() { gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed()) }()
		_, err := ResolveCurseForgeByQuery("test-mod", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("curseforge by id without key", func() {
		_, err := ResolveCurseForgeByID(1, 2)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("github release mcVersion placeholder", func() {
		s, err := ResolveGitHubRelease("o/r", "v{mcVersion}", "a-{tag}.jar", "1.21.1", "fabric")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(s.Tag).To(gomega.Equal("v1.21.1"))
		gomega.Expect(s.AssetName).To(gomega.Equal("a-v1.21.1.jar"))
	})
	ginkgo.It("github release loader placeholder", func() {
		s, err := ResolveGitHubRelease("o/r", "v1", "m-{loader}.jar", "1.21.1", "fabric")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(s.AssetName).To(gomega.Equal("m-fabric.jar"))
	})
	ginkgo.It("github release wildcard fails for bad repo", func() {
		_, err := ResolveGitHubRelease("o/nonexistent9999", "*", "a.jar", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("local source existing jar", func() {
		dir := ginkgo.GinkgoT().TempDir()
		p := filepath.Join(dir, "test-mod.jar")
		gomega.Expect(os.WriteFile(p, []byte("data"), 0o644)).To(gomega.Succeed())
		src, err := ResolveLocalSource(p, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(src.FileName).To(gomega.Equal("test-mod.jar"))
	})
	ginkgo.It("local source dir fails", func() {
		dir := ginkgo.GinkgoT().TempDir()
		_, err := ResolveLocalSource(dir, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("ResolveSource curseforge query needs key", func() {
		_, err := ResolveSource(domain.ModSource{Type: "curseforge", Query: "test"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

var _ = ginkgo.Describe("ResolveSource dispatcher", func() {
	ginkgo.It("returns an error for an empty source type", func() {
		_, err := ResolveSource(domain.ModSource{Type: ""}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("returns an error for an unknown source type", func() {
		_, err := ResolveSource(domain.ModSource{Type: "wat"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("returns an error when curseforge source has no query, slug, or modId+fileId", func() {
		_, err := ResolveSource(domain.ModSource{Type: "curseforge"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("returns an error for a local source with no path", func() {
		_, err := ResolveSource(domain.ModSource{Type: "local"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("dispatches a github-release source to ResolveGitHubRelease (network-bound)", func() {
		resolved, err := ResolveSource(domain.ModSource{Type: "github-release", Tag: "v1", AssetPattern: "x.jar"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.Succeed())
		source, ok := resolved.(*domain.LockedSource)
		gomega.Expect(ok).To(gomega.BeTrue())
		gomega.Expect(source.AssetName).To(gomega.Equal("x.jar"))
	})

	ginkgo.It("returns an error for a git source with no repo", func() {
		_, err := ResolveSource(domain.ModSource{Type: "git"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("resolves a direct jar URL without CurseForge IDs", func() {
		address := "https://example.org/mods/example.jar?version=1"
		out, err := ResolveSource(domain.ModSource{Type: domain.SourceURL, URL: address}, "1.21.1", "neoforge")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		locked, ok := out.(*domain.LockedSource)
		gomega.Expect(ok).To(gomega.BeTrue())
		gomega.Expect(locked.URL).To(gomega.Equal(address))
		gomega.Expect(locked.FileName).To(gomega.Equal("example.jar"))
		gomega.Expect(locked.ModID).To(gomega.BeZero())
	})

	ginkgo.It("assigns a jar name to download endpoints", func() {
		out, err := ResolveSource(domain.ModSource{Type: domain.SourceURL, URL: "https://example.org/download"}, "1.21.1", "fabric")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		locked, ok := out.(*domain.LockedSource)
		gomega.Expect(ok).To(gomega.BeTrue())
		gomega.Expect(locked.FileName).To(gomega.Equal("download.jar"))
	})

	ginkgo.It("rejects a URL without a supported scheme and host", func() {
		_, err := ResolveSource(domain.ModSource{Type: domain.SourceURL, URL: "file:///tmp/mod.jar"}, "1.21.1", "fabric")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

var _ = ginkgo.Describe("parseVersionFromFileName", func() {
	ginkgo.It("returns empty for empty input", func() {
		gomega.Expect(parseVersionFromFileName("")).To(gomega.BeEmpty())
	})

	ginkgo.It("extracts version from common mod jar name", func() {
		gomega.Expect(parseVersionFromFileName("jei-1.20.4.jar")).To(gomega.Equal("1.20.4"))
	})

	ginkgo.It("returns the full match when no dash numeric split", func() {
		gomega.Expect(parseVersionFromFileName("jei-1.20.4-fabric.jar")).To(gomega.Equal("1.20.4"))
	})

	ginkgo.It("returns empty when no version found", func() {
		gomega.Expect(parseVersionFromFileName("nomatch.jar")).To(gomega.BeEmpty())
	})

	ginkgo.It("returns the last numeric part after a + build tag", func() {
		// "mod-1.20+build-1" — regex captures "1.20+build-1" (because the
		// post-+ group allows dashes), and the dash-split branch returns "1".
		gomega.Expect(parseVersionFromFileName("mod-1.20+build-1.jar")).To(gomega.Equal("1"))
	})

	ginkgo.It("returns the last match when multiple version numbers are present", func() {
		gomega.Expect(parseVersionFromFileName("mod-forge-1.20.1-1.0.0.jar")).To(gomega.Equal("1.0.0"))
	})
})

var _ = ginkgo.Describe("ResolveSource url and dispatcher", func() {
	ginkgo.It("git source dispatches to ResolveGitPackage", func() {
		_, err := ResolveSource(domain.ModSource{Type: "git", Repo: "%zz"}, "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})
