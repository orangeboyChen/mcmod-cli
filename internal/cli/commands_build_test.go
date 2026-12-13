// File: internal/cli/commands_build_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for `mcmod build` subcommand.

package cli

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

type buildFailWriter struct{}

func (buildFailWriter) Write(_ []byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func writeCLIJar(path string) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	e, err := w.Create("META-INF/test.txt")
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	_, err = e.Write([]byte("test"))
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(w.Close()).To(gomega.Succeed())
	gomega.Expect(os.WriteFile(path, buf.Bytes(), 0o644)).To(gomega.Succeed())
}

var _ = ginkgo.Describe("build", func() {
	ginkgo.It("selects every declared loader unless one is requested", func() {
		spec := &domain.PackSpec{LoaderName: []string{"neoforge:21.1", "fabric:0.16"}}
		gomega.Expect(buildLoaderNames(spec, "")).To(gomega.Equal([]string{"neoforge", "fabric"}))
		gomega.Expect(buildLoaderNames(spec, "fabric")).To(gomega.Equal([]string{"fabric"}))
	})

	ginkgo.It("build without spec errors", func() {
		chdirTemp("")
		_, _, err := runCLI("build")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
	ginkgo.It("build with missing lock prints hint", func() {
		chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		_, stderr, err := runCLI("build", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
	})
	ginkgo.It("build with invalid target errors", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		ensureLocksDir(dir)
		writeLockJSON(dir, &domain.PackLock{
			Loader: "neoforge", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{},
		})
		_, stderr, err := runCLI("build", "1.21.1", "neoforge", "--target", "wrong")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(stderr).To(gomega.ContainSubstring("invalid target"))
	})
	ginkgo.It("build with --build-type=cf produces a CurseForge layout zip", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		ensureLocksDir(dir)
		// Stage a cached jar at the path resolveModJar expects.
		cached := filepath.Join(dir, ".mcmod", "cache", "curseforge", "100", "200", "mod.jar")
		gomega.Expect(os.MkdirAll(filepath.Dir(cached), 0o755)).To(gomega.Succeed())
		writeCLIJar(cached)
		writeLockJSON(dir, &domain.PackLock{
			Loader: "neoforge", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 100, FileID: 200, FileName: "mod.jar"}, Hash: "x"},
			},
		})
		stdout, _, err := runCLI("build", "1.21.1", "neoforge", "--build-type", "cf", "--force")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(stdout).To(gomega.ContainSubstring("artifact cf:"))
		gomega.Expect(stdout).To(gomega.ContainSubstring("-cf.zip"))
	})

	ginkgo.It("build with --build-type=cf rejects mods that cannot enter the manifest", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		ensureLocksDir(dir)
		// Seed a cached jar for the curseforge mod so resolveModJar succeeds.
		cached := filepath.Join(dir, ".mcmod", "cache", "curseforge", "100", "200", "mod.jar")
		gomega.Expect(os.MkdirAll(filepath.Dir(cached), 0o755)).To(gomega.Succeed())
		writeCLIJar(cached)
		// Seed a cached jar for the github-release mod so its
		// overrides/mods/<key>/<jar> bundle succeeds without network.
		ghCached := filepath.Join(dir, ".mcmod", "cache", "github-release", "o", "r", "v1", "mod.jar")
		gomega.Expect(os.MkdirAll(filepath.Dir(ghCached), 0o755)).To(gomega.Succeed())
		writeCLIJar(ghCached)
		writeLockJSON(dir, &domain.PackLock{
			Loader: "neoforge", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a":     {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", ModID: 100, FileID: 200, FileName: "mod.jar"}, Hash: "x"},
				"gh":    {Name: "GH", Scope: "shared", Source: domain.LockedSource{Type: "github-release", Repo: "o/r", Tag: "v1", AssetName: "mod.jar"}, Hash: "x"},
				"cfbad": {Name: "NoID", Scope: "shared", Source: domain.LockedSource{Type: "curseforge", FileName: "mod.jar"}, Hash: "x"},
			},
		})
		_, stderr, err := runCLI("build", "1.21.1", "neoforge", "--build-type", "cf", "--force")
		gomega.Expect(err).To(gomega.HaveOccurred())
		// cfbad (curseforge source but no modId/fileId) is reported as
		// omitted from the manifest.
		gomega.Expect(stderr).To(gomega.ContainSubstring("cannot be represented in manifest"))
		gomega.Expect(stderr).To(gomega.ContainSubstring("cfbad"))
		// gh is non-cf and cannot enter the manifest.
		gomega.Expect(stderr).To(gomega.ContainSubstring("gh"))
	})

	ginkgo.It("build with --build-type=cf errors when no curseforge mods are present", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		ensureLocksDir(dir)
		jar := filepath.Join(dir, "mod.jar")
		writeCLIJar(jar)
		writeLockJSON(dir, &domain.PackLock{
			Loader: "neoforge", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "mod.jar", Path: "mod.jar"}, Hash: "x"},
			},
		})
		_, stderr, err := runCLI("build", "1.21.1", "neoforge", "--build-type", "cf", "--force")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(stderr).To(gomega.ContainSubstring("error: build"))
		gomega.Expect(stderr).To(gomega.ContainSubstring("no curseforge-sourced mods"))
	})
	ginkgo.It("build with --build-type=all succeeds", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		ensureLocksDir(dir)
		jar := filepath.Join(dir, "mod.jar")
		writeCLIJar(jar)
		writeLockJSON(dir, &domain.PackLock{
			Loader: "neoforge", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", FileName: "mod.jar", Path: "mod.jar"}, Hash: "x"},
			},
		})
		_, _, err := runCLI("build", "1.21.1", "neoforge", "--build-type", "all", "--force")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	})
	ginkgo.It("default both rejects a client-only pack before writing a zip", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge:21.1.219"],"mods":{"client-mod":{"scope":"client","source":{"type":"local","path":"client.jar"}}}}`)
		ensureLocksDir(dir)
		writeCLIJar(filepath.Join(dir, "client.jar"))
		writeLockJSON(dir, &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "21.1.219", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"client-mod": {Name: "Client", Scope: domain.ScopeClient, Source: domain.LockedSource{Type: "local", Path: "client.jar", FileName: "client.jar"}},
			},
		})
		_, stderr, err := runCLI("build", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(stderr).To(gomega.ContainSubstring("no mods for target server"))
		gomega.Expect(stderr).To(gomega.ContainSubstring("hint: use --target client"))
		gomega.Expect(filepath.Join(dir, "releases")).NotTo(gomega.BeAnExistingFile())
		_, _, err = runCLI("build", "1.21.1", "neoforge", "--target", "client")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	})
	ginkgo.It("default both rejects a missing server jar before writing the client zip", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge:21.1.219"],"mods":{"client-mod":{"scope":"client","source":{"type":"local","path":"client.jar"}},"server-mod":{"scope":"server","source":{"type":"local","path":"missing-server.jar"}}}}`)
		ensureLocksDir(dir)
		writeCLIJar(filepath.Join(dir, "client.jar"))
		writeLockJSON(dir, &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "21.1.219", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"client-mod": {Name: "Client", Scope: domain.ScopeClient, Source: domain.LockedSource{Type: "local", Path: "client.jar", FileName: "client.jar"}},
				"server-mod": {Name: "Server", Scope: domain.ScopeServer, Source: domain.LockedSource{Type: "local", Path: "missing-server.jar", FileName: "missing-server.jar"}},
			},
		})
		_, stderr, err := runCLI("build", "1.21.1", "neoforge")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(stderr).To(gomega.ContainSubstring("prepare server mod"))
		gomega.Expect(filepath.Join(dir, "releases")).NotTo(gomega.BeAnExistingFile())
	})
	ginkgo.It("returns a write error when build-type diagnostics cannot be printed", func() {
		cmd := NewApp()
		cmd.SetErr(buildFailWriter{})
		cmd.SetArgs([]string{"build", "--build-type", "bogus"})
		err := cmd.Execute()
		gomega.Expect(errors.Is(err, io.ErrClosedPipe)).To(gomega.BeTrue())
	})
	ginkgo.It("fails when the missing-lock hint cannot be printed", func() {
		chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge:21.1.219"]}`)
		cmd := NewApp()
		cmd.SetErr(buildFailWriter{})
		cmd.SetArgs([]string{"build", "1.21.1", "neoforge"})
		gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
	})
	ginkgo.It("fails when a both-target preflight error cannot be printed", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge:21.1.219"],"mods":{}}`)
		ensureLocksDir(dir)
		writeLockJSON(dir, &domain.PackLock{Loader: "neoforge", LoaderVersion: "21.1.219", MinecraftVersion: "1.21.1", Mods: map[string]domain.LockedMod{}})
		cmd := NewApp()
		cmd.SetErr(buildFailWriter{})
		cmd.SetArgs([]string{"build", "1.21.1", "neoforge"})
		gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
		gomega.Expect(filepath.Join(dir, "releases")).NotTo(gomega.BeAnExistingFile())
	})
	ginkgo.It("fails when artifact output cannot be printed", func() {
		dir := chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge:21.1.219"],"mods":{"client-mod":{"scope":"client","source":{"type":"local","path":"client.jar"}}}}`)
		ensureLocksDir(dir)
		writeCLIJar(filepath.Join(dir, "client.jar"))
		writeLockJSON(dir, &domain.PackLock{
			Loader: "neoforge", LoaderVersion: "21.1.219", MinecraftVersion: "1.21.1",
			Mods: map[string]domain.LockedMod{
				"client-mod": {Name: "Client", Scope: domain.ScopeClient, Source: domain.LockedSource{Type: "local", Path: "client.jar", FileName: "client.jar"}},
			},
		})
		cmd := NewApp()
		cmd.SetOut(buildFailWriter{})
		cmd.SetArgs([]string{"build", "1.21.1", "neoforge", "--target", "client"})
		gomega.Expect(cmd.Execute()).To(gomega.HaveOccurred())
	})
	ginkgo.It("build with invalid --build-type errors", func() {
		chdirTemp(`{"packName":"b","packVersion":"1","minecraftVersion":"1.21.1","loaderName":["neoforge"]}`)
		_, stderr, err := runCLI("build", "1.21.1", "neoforge", "--build-type", "bogus")
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(stderr).To(gomega.ContainSubstring("invalid --build-type"))
	})
})
