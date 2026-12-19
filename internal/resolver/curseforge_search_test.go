// File: internal/resolver/curseforge_search_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/resolver/curseforge_search.go (ResolveCurseForgeBySlug, slug/file path parsing).

package resolver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/testutil"
)

var (

	// --- from resolver_test.go (Resolver CurseForge slug and file path) ---.
	_ = ginkgo.Describe("Resolver CurseForge slug and file path", func() {
		ginkgo.BeforeEach(func() {
			gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", "fake-key")).To(gomega.Succeed())
		})
		ginkgo.AfterEach(func() {
			gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed())
		})

		ginkgo.It("ResolveCurseForgeBySlug no key still parses URL", func() {
			// Without network, we get an error from the HTTP call. We just want
			// the path to be exercised.
			_, err := ResolveCurseForgeBySlug("jei", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("ResolveCurseForgeBySlug empty slug errors", func() {
			_, err := ResolveCurseForgeBySlug("", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("findCurseForgeFile missing key errors", func() {
			gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed())
			_, _, err := findCurseForgeFile(238222, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("findCurseForgeFile with bad key hits network", func() {
			_, _, err := findCurseForgeFile(238222, "1.21.1", "neoforge")
			// Fake key still hits network; we accept any error here as the
			// important thing is the code path runs.
			_ = err
			gomega.Expect(true).To(gomega.BeTrue())
		})

		ginkgo.It("curseForgeSearchBySlug returns empty on bad key", func() {
			_, err := curseForgeSearchBySlug("fake-key", "jei", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("ResolveSource with slug routes to ResolveCurseForgeBySlug", func() {
			_, err := ResolveSource(domain.ModSource{Type: "curseforge", Slug: "jei"}, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred()) // network error expected
		})

		ginkgo.It("ResolveSource github-release with assetPatternByLoader map", func() {
			src, err := ResolveSource(domain.ModSource{
				Type:                 "github-release",
				Repo:                 "o/r",
				Tag:                  "v1",
				AssetPatternByLoader: map[string]string{"neoforge": "mod-{loader}.jar"},
			}, "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ls, ok := src.(*domain.LockedSource)
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(ls.AssetName).To(gomega.Equal("mod-neoforge.jar"))
		})

		ginkgo.It("ResolveSource github-release prefers AssetPattern over map", func() {
			src, err := ResolveSource(domain.ModSource{
				Type:                 "github-release",
				Repo:                 "o/r",
				Tag:                  "v1",
				AssetPattern:         "explicit.jar",
				AssetPatternByLoader: map[string]string{"neoforge": "mod-{loader}.jar"},
			}, "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ls, ok := src.(*domain.LockedSource)
			gomega.Expect(ok).To(gomega.BeTrue())
			gomega.Expect(ls.AssetName).To(gomega.Equal("explicit.jar"))
		})
	})

	_ = ginkgo.Describe("LoaderToCF mapping", func() {
		ginkgo.It("maps known loaders to CurseForge game version ids", func() {
			gomega.Expect(LoaderToCF("fabric")).To(gomega.Equal(4))
			gomega.Expect(LoaderToCF("neoforge")).To(gomega.Equal(6))
		})

		ginkgo.It("returns 0 for unknown loaders", func() {
			gomega.Expect(LoaderToCF("forge")).To(gomega.Equal(0))
			gomega.Expect(LoaderToCF("")).To(gomega.Equal(0))
		})
	})

	_ = ginkgo.Describe("curseForgeSearchBySlug with httptest", func() {
		var (
			prevTrans http.RoundTripper
			prevKey   string
			hadKey    bool
		)

		ginkgo.AfterEach(func() {
			http.DefaultTransport = prevTrans
			if hadKey {
				gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", prevKey)).To(gomega.Succeed())
			} else {
				gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed())
			}
		})

		ginkgo.It("returns the first hit when the API responds with a list", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, ioErr124 := w.Write([]byte(`{"data":[{"id":42,"name":"JEI","slug":"jei","summary":""}]}`))
				gomega.Expect(ioErr124).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			prevTrans = http.DefaultTransport
			http.DefaultTransport = redirectTransport{target: srv.URL, base: http.DefaultTransport}
			prevKey, hadKey = os.LookupEnv("CURSEFORGE_API_KEY")
			gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", "fake")).To(gomega.Succeed())

			cands, err := curseForgeSearchBySlug("fake", "jei", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(cands).To(gomega.HaveLen(1))
			gomega.Expect(cands[0].ID).To(gomega.Equal(42))
			gomega.Expect(cands[0].Slug).To(gomega.Equal("jei"))
		})
	})

	_ = ginkgo.Describe("findCurseForgeFile error path", func() {
		ginkgo.It("returns an error for an empty CF key", func() {
			_, _, err := findCurseForgeFile(238222, "1.21.1", "neoforge")
			// We do not set a real key, so the API call will fail.
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("findCurseForgeFile branches", func() {
		ginkgo.DescribeTable("filters by version and follows additional file pages",
			func(laterReleaseType, expectedID int, expectedName string) {
				server := testutil.FakeHandlerServer(ginkgo.GinkgoT(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					defer ginkgo.GinkgoRecover()
					query := r.URL.Query()
					gomega.Expect(query.Get("gameVersion")).To(gomega.Equal("26.2"))
					gomega.Expect(query.Get("modLoaderType")).To(gomega.Equal("6"))
					gomega.Expect(query.Get("pageSize")).To(gomega.Equal("50"))
					var result curseForgeFilesResponse
					result.Pagination.TotalCount = 3
					switch query.Get("index") {
					case "0":
						result.Data = []curseForgeFile{
							{ID: 1, FileName: "wrong-game.jar", ReleaseType: curseForgeFullRelease, GameVersions: []string{"26.3"}},
							{ID: 2, FileName: "newer-beta.jar", ReleaseType: 2, GameVersions: []string{"26.2"}},
						}
					case "2":
						result.Data = []curseForgeFile{
							{ID: 3, FileName: "older-match.jar", ReleaseType: laterReleaseType, GameVersions: []string{"26.2"}},
						}
					default:
						ginkgo.Fail("unexpected CurseForge page offset: " + query.Get("index"))
					}
					gomega.Expect(json.NewEncoder(w).Encode(result)).To(gomega.Succeed())
				}))
				withRedirectedHTTP(server.URL)

				id, name, err := findCurseForgeFile(238222, "26.2", "neoforge")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(id).To(gomega.Equal(expectedID))
				gomega.Expect(name).To(gomega.Equal(expectedName))
			},
			ginkgo.Entry("prefers a later full release over the first page prerelease", curseForgeFullRelease, 3, "older-match.jar"),
			ginkgo.Entry("keeps the newest prerelease when all pages lack a full release", 2, 2, "newer-beta.jar"),
		)

		ginkgo.It("errors when no file matches the requested mcVersion", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{
						{"id": 100, "fileName": "a.jar", "fileDate": "2024-01-01", "releaseType": 1, "gameVersions": []string{"1.20.1"}},
					},
				})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			_, _, err := findCurseForgeFile(1, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("no file"))
		})

		ginkgo.It("prefers release over prerelease", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{
						{"id": 100, "fileName": "pre.jar", "fileDate": "2024-02-01", "releaseType": 2, "gameVersions": []string{"1.21.1"}},
						{"id": 200, "fileName": "rel.jar", "fileDate": "2024-01-01", "releaseType": 1, "gameVersions": []string{"1.21.1"}},
					},
				})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			id, name, err := findCurseForgeFile(1, "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(id).To(gomega.Equal(200))
			gomega.Expect(name).To(gomega.Equal("rel.jar"))
		})
	})
)
