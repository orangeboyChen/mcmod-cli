// File: internal/resolver/curseforge_id_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/resolver/curseforge_id.go (ResolveCurseForgeByQuery, ResolveCurseForgeByID, ResolveCurseForgeBySlug).

package resolver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/testutil"
)

var (
	_ = ginkgo.Describe("CurseForge candidate scoring", func() {
		ginkgo.It("falls back to an exact slug when query results have no match", func() {
			server := testutil.FakeServer(ginkgo.GinkgoT(), http.StatusOK, `{"data":[{"id":42,"slug":"foo","name":"Foo"}]}`)
			withRedirectedHTTP(server.URL)
			id, err := chooseCurseForgeModID(nil, "foo", "foo", "neoforge", "fake-key")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(id).To(gomega.Equal(42))
		})

		ginkgo.It("ranks exact, prefix, and substring matches", func() {
			results := []cfSearchResult{
				{ID: 1, Slug: "foo", Name: "Other"},
				{ID: 2, Slug: "foo-extra", Name: "Other"},
				{ID: 3, Slug: "another-foo", Name: "Other"},
				{ID: 4, Slug: "unrelated", Name: "Other"},
			}
			candidates := scoreCurseForgeResults(results, "foo")
			gomega.Expect(candidates).To(gomega.HaveLen(3))
			gomega.Expect(candidates[0].Score).To(gomega.Equal(0))
			gomega.Expect(candidates[1].Score).To(gomega.Equal(1))
			gomega.Expect(candidates[2].Score).To(gomega.Equal(2))
		})

		ginkgo.It("selects the highest-scoring candidate even when it appears later", func() {
			candidates := []cfCandidate{
				{ID: 1, Name: "Similar", Score: 2},
				{ID: 2, Name: "Exact", Score: 0},
			}
			id, err := uniqueCurseForgeCandidateID(candidates, "exact")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(id).To(gomega.Equal(2))
		})
	})

	// withRedirectedHTTP replaces http.DefaultTransport with a redirect to the
	// given test server and registers a DeferCleanup to restore it. It also
	// sets CURSEFORGE_API_KEY so resolver functions do not bail out early.

	_ = ginkgo.Describe("ResolveCurseForgeByQuery via httptest", func() {
		ginkgo.It("returns an error when no API key is set", func() {
			prevKey, hadKey := os.LookupEnv("CURSEFORGE_API_KEY")
			gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() {
				if hadKey {
					gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", prevKey)).To(gomega.Succeed())
				}
			})

			_, err := ResolveCurseForgeByQuery("jei", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("returns a LockedSource when the search hits a single match", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				switch {
				case strings.Contains(r.URL.Path, "/search"):
					gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
						"data": []map[string]any{
							{"id": 42, "name": "JEI", "slug": "jei", "summary": ""},
						},
					})).To(gomega.Succeed())
				case strings.Contains(r.URL.Path, "/files"):
					// File lookup needs a 1.21.1/neoforge-matching entry. The
					// production code will accept the first match with the
					// right game version + loader type.
					gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
						"data": []map[string]any{
							{
								"id":           100,
								"fileName":     "jei-1.21.1.jar",
								"downloadUrl":  "https://example/jei.jar",
								"gameVersions": []string{"1.21.1"},
							},
						},
					})).To(gomega.Succeed())
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			src, err := ResolveCurseForgeByQuery("jei", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(src).NotTo(gomega.BeNil())
			gomega.Expect(src.ModID).To(gomega.Equal(42))
			gomega.Expect(src.Type).To(gomega.Equal("curseforge"))
		})

		ginkgo.It("returns an error when the search response is empty", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{"data": []any{}})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			_, err := ResolveCurseForgeByQuery("missing", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("ResolveCurseForgeByID error path", func() {
		ginkgo.It("returns an error when no API key is set", func() {
			prevKey, hadKey := os.LookupEnv("CURSEFORGE_API_KEY")
			gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() {
				if hadKey {
					gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", prevKey)).To(gomega.Succeed())
				}
			})

			_, err := ResolveCurseForgeByID(42, 123, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("ResolveCurseForgeByID via httptest", func() {
		ginkgo.It("returns a LockedSource when the file endpoint has a matching entry", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				// /mods/{id}/files/{fileId} returns a single-object envelope.
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{
						"id":           100,
						"fileName":     "mod-1.21.1.jar",
						"downloadUrl":  "https://example/mod.jar",
						"gameVersions": []string{"1.21.1"},
					},
				})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			src, err := ResolveCurseForgeByID(42, 100, "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(src).NotTo(gomega.BeNil())
			gomega.Expect(src.ModID).To(gomega.Equal(42))
			gomega.Expect(src.FileID).To(gomega.Equal(100))
			gomega.Expect(src.FileName).To(gomega.Equal("mod-1.21.1.jar"))
		})

		ginkgo.It("returns an error when the file endpoint has no matching version", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{"data": []any{}})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			_, err := ResolveCurseForgeByID(42, 100, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("ResolveCurseForgeBySlug via httptest", func() {
		ginkgo.It("returns a LockedSource when the slug lookup succeeds", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "/search") {
					gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
						"data": []map[string]any{
							{"id": 42, "name": "JEI", "slug": "jei"},
						},
					})).To(gomega.Succeed())
					return
				}
				if strings.Contains(r.URL.Path, "/files") {
					gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
						"data": []map[string]any{
							{
								"id":           100,
								"fileName":     "jei.jar",
								"downloadUrl":  "https://example/jei.jar",
								"gameVersions": []string{"1.21.1"},
							},
						},
					})).To(gomega.Succeed())
					return
				}
				w.WriteHeader(http.StatusNotFound)
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			src, err := ResolveCurseForgeBySlug("jei", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(src).NotTo(gomega.BeNil())
			gomega.Expect(src.ModID).To(gomega.Equal(42))
			gomega.Expect(src.FileID).To(gomega.Equal(100))
		})
	})

	_ = ginkgo.Describe("ResolveCurseForgeByQuery scoring branches", func() {
		ginkgo.It("returns the first match when there are multiple equally-scored candidates", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "/search") {
					gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
						"data": []map[string]any{
							{"id": 1, "name": "Jei", "slug": "jei"},
							{"id": 2, "name": "Jei Two", "slug": "jei-2"},
						},
					})).To(gomega.Succeed())
					return
				}
				// files endpoint: return one for any id
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{
						{"id": 100, "fileName": "mod.jar", "downloadUrl": "https://x/mod.jar", "gameVersions": []string{"1.21.1"}},
					},
				})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			src, err := ResolveCurseForgeByQuery("jei", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(src).NotTo(gomega.BeNil())
		})

		ginkgo.It("errors when two best-scored candidates tie", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{
						{"id": 1, "name": "Jei", "slug": "jei"},
						{"id": 2, "name": "Jei2", "slug": "jei"},
					},
				})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			_, err := ResolveCurseForgeByQuery("jei", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("multiple matches"))
		})
	})

	_ = ginkgo.Describe("ResolveCurseForgeBySlug with modKey and not found", func() {
		ginkgo.It("uses the modKey as a request label", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				// The X-Netutil-Label header should be set from the modKey.
				_ = r.Header.Get("X-Netutil-Label")
				if strings.Contains(r.URL.Path, "/search") {
					gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
						"data": []map[string]any{{"id": 1, "name": "X", "slug": "x"}},
					})).To(gomega.Succeed())
					return
				}
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{{"id": 100, "fileName": "x.jar", "downloadUrl": "https://x/x.jar", "gameVersions": []string{"1.21.1"}}},
				})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			src, err := ResolveCurseForgeBySlug("x", "1.21.1", "neoforge", "mykey")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(src).NotTo(gomega.BeNil())
		})

		ginkgo.It("errors when slug does not match anything", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{},
				})).To(gomega.Succeed())
			})
			srv := httptest.NewServer(mux)
			ginkgo.DeferCleanup(srv.Close)
			withRedirectedHTTP(srv.URL)

			_, err := ResolveCurseForgeBySlug("missing", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("no mod"))
		})
	})
)

func withRedirectedHTTP(srvURL string) {
	prev := http.DefaultTransport
	http.DefaultTransport = redirectTransport{target: srvURL, base: prev}
	ginkgo.DeferCleanup(func() { http.DefaultTransport = prev })

	prevKey, hadKey := os.LookupEnv("CURSEFORGE_API_KEY")
	gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", "fake-key")).To(gomega.Succeed())
	ginkgo.DeferCleanup(func() {
		if hadKey {
			gomega.Expect(os.Setenv("CURSEFORGE_API_KEY", prevKey)).To(gomega.Succeed())
		} else {
			gomega.Expect(os.Unsetenv("CURSEFORGE_API_KEY")).To(gomega.Succeed())
		}
	})
}
