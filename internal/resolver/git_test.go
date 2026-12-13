// File: internal/resolver/git_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/resolver/git.go (ResolveGitPackage).

package resolver

import (
	"encoding/json"
	"net/http"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
	"github.com/orangeboyChen/mcmod-cli/internal/testutil"
)

var (
	_ = ginkgo.Describe("ResolveGitPackage via httptest", func() {
		var prevTrans http.RoundTripper

		ginkgo.AfterEach(func() {
			http.DefaultTransport = prevTrans
		})

		ginkgo.It("returns the parsed PackSpec when main branch responds with valid JSON", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, ioErr30 := w.Write([]byte(`{"packName":"p","packVersion":"1.0.0","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`))
				gomega.Expect(ioErr30).To(gomega.Succeed())
			})
			srv := testutil.FakeHandlerServer(ginkgo.GinkgoT(), mux)
			prevTrans = http.DefaultTransport
			http.DefaultTransport = redirectTransport{target: srv.URL, base: http.DefaultTransport}

			spec, err := ResolveGitPackage("o/r", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(spec).NotTo(gomega.BeNil())
			gomega.Expect(spec.PackName).To(gomega.Equal("p"))
			gomega.Expect(spec.MinecraftVersion).To(gomega.Equal("1.21.1"))
		})

		ginkgo.It("falls back to master when main returns a non-200 status", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				// Both branches get the same 404; the function will report an
				// error after trying both.
				w.WriteHeader(http.StatusNotFound)
			})
			srv := testutil.FakeHandlerServer(ginkgo.GinkgoT(), mux)
			prevTrans = http.DefaultTransport
			http.DefaultTransport = redirectTransport{target: srv.URL, base: http.DefaultTransport}

			_, err := ResolveGitPackage("o/r", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("returns an error when neither branch responds with valid JSON", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				_, ioErr61 := w.Write([]byte("not-json"))
				gomega.Expect(ioErr61).To(gomega.Succeed())
			})
			srv := testutil.FakeHandlerServer(ginkgo.GinkgoT(), mux)
			prevTrans = http.DefaultTransport
			http.DefaultTransport = redirectTransport{target: srv.URL, base: http.DefaultTransport}

			_, err := ResolveGitPackage("o/r", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("expands nested git packspecs with repository namespaces", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				gomega.Expect(json.NewEncoder(w).Encode(map[string]any{
					"packName": "child", "packVersion": "1.0.0", "minecraftVersion": "1.21.1", "loaderName": []string{"neoforge"},
					"mods": map[string]any{
						"common": map[string]any{"name": "Common", "source": map[string]string{"type": "local", "path": "common.jar"}},
					},
				})).To(gomega.Succeed())
			})
			srv := testutil.FakeHandlerServer(ginkgo.GinkgoT(), mux)
			prevTrans = http.DefaultTransport
			http.DefaultTransport = redirectTransport{target: srv.URL, base: http.DefaultTransport}

			spec := &domain.PackSpec{LoaderName: []string{"neoforge"}, Mods: map[string]domain.ModSpec{
				"bundle": {Scope: "server", Source: domain.ModSource{Type: "git", Repo: "o/r"}},
			}}
			mods, err := ExpandGitDependencies(spec, "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(mods).To(gomega.HaveKey("o-r-common"))
			gomega.Expect(mods["o-r-common"].Scope).To(gomega.Equal("server"))
		})
	})

	_ = ginkgo.Describe("collectMods legacy spec inputs", func() {
		ginkgo.It("assigns scope and normalized keys to legacy mod arrays", func() {
			spec := domain.PackSpec{
				SharedMods:   []domain.ModSpec{{Name: "Shared Mod", Source: domain.ModSource{Type: domain.SourceLocal, Path: "shared.jar"}}},
				ClientMods:   []domain.ModSpec{{Name: "Client Mod", Source: domain.ModSource{Type: domain.SourceLocal, Path: "client.jar"}}},
				ServerMods:   []domain.ModSpec{{Name: "Server Mod", Source: domain.ModSource{Type: domain.SourceLocal, Path: "server.jar"}}},
				Dependencies: []domain.ModSpec{{Name: "Dependency Mod", Source: domain.ModSource{Type: domain.SourceLocal, Path: "dependency.jar"}}},
			}
			mods := collectMods(spec)
			gomega.Expect(mods).To(gomega.HaveLen(4))
			gomega.Expect(mods["shared-mod"].Scope).To(gomega.Equal(domain.ScopeShared))
			gomega.Expect(mods["client-mod"].Scope).To(gomega.Equal(domain.ScopeClient))
			gomega.Expect(mods["server-mod"].Scope).To(gomega.Equal(domain.ScopeServer))
			gomega.Expect(mods["dependency-mod"].Scope).To(gomega.Equal(domain.ScopeShared))
		})

		ginkgo.It("keeps explicit scope and ignores nameless legacy mods", func() {
			mods := collectMods(domain.PackSpec{ClientMods: []domain.ModSpec{
				{Name: "Explicit", Scope: domain.ScopeServer, Source: domain.ModSource{Type: domain.SourceLocal, Path: "explicit.jar"}},
				{Name: "", Source: domain.ModSource{Type: domain.SourceLocal, Path: "nameless.jar"}},
			}})
			gomega.Expect(mods).To(gomega.HaveLen(1))
			gomega.Expect(mods["explicit"].Scope).To(gomega.Equal(domain.ScopeServer))
		})

		ginkgo.It("uses the unified map when legacy arrays are also present", func() {
			unified := domain.ModSpec{Name: "Unified", Source: domain.ModSource{Type: domain.SourceLocal, Path: "unified.jar"}}
			mods := collectMods(domain.PackSpec{
				Mods:       map[string]domain.ModSpec{"unified": unified},
				SharedMods: []domain.ModSpec{{Name: "Legacy", Source: domain.ModSource{Type: domain.SourceLocal, Path: "legacy.jar"}}},
			})
			gomega.Expect(mods).To(gomega.HaveKeyWithValue("unified", unified))
			gomega.Expect(mods).NotTo(gomega.HaveKey("legacy"))
		})
	})

	_ = ginkgo.Describe("ExpandGitDependencies validation", func() {
		ginkgo.It("rejects a nil packspec", func() {
			_, err := ExpandGitDependencies(nil, "1.21.1", "fabric")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("filters direct mods by loader without fetching a bundle", func() {
			spec := &domain.PackSpec{Mods: map[string]domain.ModSpec{
				"fabric-only":   {Loader: []string{"fabric"}, Source: domain.ModSource{Type: domain.SourceLocal, Path: "fabric.jar"}},
				"neoforge-only": {Loader: []string{"neoforge"}, Source: domain.ModSource{Type: domain.SourceLocal, Path: "neo.jar"}},
			}}
			mods, err := ExpandGitDependencies(spec, "1.21.1", "fabric")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(mods).To(gomega.HaveKey("fabric-only"))
			gomega.Expect(mods).NotTo(gomega.HaveKey("neoforge-only"))
		})

		ginkgo.It("rejects an invalid child packspec", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				_, ioErr152 := w.Write([]byte(`{"packName":"child","packVersion":"1.0.0","minecraftVersion":"1.21.1","loaderName":["quilt"]}`))
				gomega.Expect(ioErr152).To(gomega.Succeed())
			})
			srv := testutil.FakeHandlerServer(ginkgo.GinkgoT(), mux)
			prevTrans := http.DefaultTransport
			ginkgo.DeferCleanup(func() { http.DefaultTransport = prevTrans })
			http.DefaultTransport = redirectTransport{target: srv.URL, base: http.DefaultTransport}
			spec := &domain.PackSpec{LoaderName: []string{"neoforge"}, Mods: map[string]domain.ModSpec{
				"bundle": {Source: domain.ModSource{Type: domain.SourceGit, Repo: "Owner/Bundle"}},
			}}
			_, err := ExpandGitDependencies(spec, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("detects repository cycles case-insensitively", func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
				_, ioErr168 := w.Write([]byte(`{"packName":"child","packVersion":"1.0.0","minecraftVersion":"1.21.1","loaderName":["neoforge"],"mods":{"again":{"source":{"type":"git","repo":"OWNER/BUNDLE"}}}}`))
				gomega.Expect(ioErr168).To(gomega.Succeed())
			})
			srv := testutil.FakeHandlerServer(ginkgo.GinkgoT(), mux)
			prevTrans := http.DefaultTransport
			ginkgo.DeferCleanup(func() { http.DefaultTransport = prevTrans })
			http.DefaultTransport = redirectTransport{target: srv.URL, base: http.DefaultTransport}
			spec := &domain.PackSpec{LoaderName: []string{"neoforge"}, Mods: map[string]domain.ModSpec{
				"bundle": {Source: domain.ModSource{Type: domain.SourceGit, Repo: "owner/bundle"}},
			}}
			_, err := ExpandGitDependencies(spec, "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})
)
