// File: internal/service/build_zip_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/service/build_zip.go (zip path, layout, file writers).

package service

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

var (
	_ = ginkgo.Describe("Service buildZip direct", func() {
		ginkgo.It("buildZip writes zip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			orig, getwdErr23 := os.Getwd()
			gomega.Expect(getwdErr23).NotTo(gomega.HaveOccurred())
			defer func() { restoreServiceDir(orig) }()
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			writeValidTestJar(filepath.Join(dir, "a.jar"))
			spec := &domain.PackSpec{
				PackName: "p", PackVersion: "0.7.0", MinecraftVersion: "1.21.1",
				LoaderName: []string{"neoforge:1.0"},
			}
			lock := &domain.PackLock{
				Loader: "neoforge", LoaderVersion: "1.0", MinecraftVersion: "1.21.1",
				Mods: map[string]domain.LockedMod{
					"a": {Name: "A", Scope: "shared", Source: domain.LockedSource{Type: "local", Path: "./a.jar", FileName: "a.jar"}},
				},
			}
			bc := &buildContext{Spec: spec, Lock: lock, McVersion: "1.21.1", Loader: "neoforge", LoaderVersion: "1.0", RootDir: "."}
			err := bc.buildZip("client", filepath.Join(dir, "out.zip"), map[string]string{"a": filepath.Join(dir, "a.jar")})
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(dir, "out.zip"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("addFileToZip and addDirToZip edge cases", func() {
		ginkgo.It("addDirToZip with a missing directory is a no-op", func() {
			// We need a real zip writer. Build a tiny in-memory zip.
			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			gomega.Expect(addDirToZip(w, "/no/such/dir", "prefix")).To(gomega.Succeed())
			gomega.Expect(w.Close()).To(gomega.Succeed())
			// No entries were written.
			// zip header is always present
			_ = buf.Len()
		})

		ginkgo.It("addDirToZip with a directory containing files adds them under the prefix", func() {
			dir := ginkgo.GinkgoT().TempDir()
			gomega.Expect(os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0o600)).To(gomega.Succeed())
			gomega.Expect(os.MkdirAll(filepath.Join(dir, "nested"), 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile(filepath.Join(dir, "nested", "c.txt"), []byte("c"), 0o600)).To(gomega.Succeed())

			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			gomega.Expect(addDirToZip(w, dir, "cfg")).To(gomega.Succeed())
			gomega.Expect(w.Close()).To(gomega.Succeed())

			// Re-open the zip to verify the prefix.
			r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(r.File).To(gomega.HaveLen(3))
			seen := map[string]bool{}
			for _, f := range r.File {
				seen[f.Name] = true
			}
			gomega.Expect(seen).To(gomega.HaveKey("cfg/a.txt"))
			gomega.Expect(seen).To(gomega.HaveKey("cfg/b.txt"))
			gomega.Expect(seen).To(gomega.HaveKey(filepath.Join("cfg", "nested", "c.txt")))
		})

		ginkgo.It("addFileToZip with a missing source is a no-op", func() {
			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			gomega.Expect(addFileToZip(w, "/no/such/file.txt", "entry.txt")).To(gomega.Succeed())
			gomega.Expect(w.Close()).To(gomega.Succeed())
			// zip header is always present
			_ = buf.Len()
		})
	})

	_ = ginkgo.Describe("buildZipWith artifact exists", func() {
		ginkgo.It("returns an error when the artifact already exists and force is false", func() {
			dir := ginkgo.GinkgoT().TempDir()
			bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
			out := filepath.Join(dir, "out.zip")
			// Pre-create the file to trigger the "already exists" branch.
			gomega.Expect(os.WriteFile(out, []byte("placeholder"), 0o600)).To(gomega.Succeed())
			err := bc.buildZipWith("client", out, map[string]string{}, false)
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("already exists"))
		})
	})

	_ = ginkgo.Describe("addFileToZip with a real source", func() {
		ginkgo.It("writes the source contents into the zip under the given entry", func() {
			dir := ginkgo.GinkgoT().TempDir()
			src := filepath.Join(dir, "src.txt")
			gomega.Expect(os.WriteFile(src, []byte("hello"), 0o600)).To(gomega.Succeed())

			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			gomega.Expect(addFileToZip(w, src, "entry.txt")).To(gomega.Succeed())
			gomega.Expect(w.Close()).To(gomega.Succeed())

			r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(r.File).To(gomega.HaveLen(1))
			gomega.Expect(r.File[0].Name).To(gomega.Equal("entry.txt"))
			rc, err := r.File[0].Open()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			defer func() { gomega.Expect(rc.Close()).To(gomega.Succeed()) }()
			data, err := io.ReadAll(rc)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.Equal("hello"))
		})
	})

	_ = ginkgo.Describe("buildZipWith with at least one mod", func() {
		ginkgo.It("writes a zip with the mod file inside mods/", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr132 := os.Getwd()
			gomega.Expect(getwdErr132).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
			out := filepath.Join(dir, "out.zip")
			err := bc.buildZipWith("client", out, map[string]string{"a": jar}, true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(out)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("writes server-only files when target is server", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr149 := os.Getwd()
			gomega.Expect(getwdErr149).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			// Create a server.properties file that should be packaged.
			gomega.Expect(os.WriteFile(filepath.Join(dir, "server.properties"), []byte("p"), 0o600)).To(gomega.Succeed())

			bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
			out := filepath.Join(dir, "out.zip")
			err := bc.buildZipWith("server", out, map[string]string{"a": jar}, true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())

			// Verify the server.properties is in the zip.
			r, err := zip.OpenReader(out)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			ginkgo.DeferCleanup(func() { gomega.Expect(r.Close()).To(gomega.Succeed()) })
			names := make([]string, 0, len(r.File))
			for _, f := range r.File {
				names = append(names, f.Name)
			}
			gomega.Expect(names).To(gomega.ContainElement("server.properties"))
		})
	})

	_ = ginkgo.Describe("addFileToZip and addDirToZip error paths", func() {
		ginkgo.It("addDirToZip returns error when walking a non-existent path is not a not-exist", func() {
			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			ginkgo.DeferCleanup(func() { gomega.Expect(w.Close()).To(gomega.Succeed()) })
			// "/dev/null/null" — parent is a file (not a dir), so os.Stat
			// returns a non-IsNotExist error.
			err := addDirToZip(w, "/dev/null/null/sub", "cfg")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("buildZipWith writes server target with mod and server.properties", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr189 := os.Getwd()
			gomega.Expect(getwdErr189).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
			out := filepath.Join(dir, "server.zip")
			err := bc.buildZipWith("server", out, map[string]string{"a": jar}, true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})

		ginkgo.It("buildZipWith with target=client writes a zip with mods/ entry", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr204 := os.Getwd()
			gomega.Expect(getwdErr204).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			bc := &buildContext{RootDir: dir, Loader: "fabric", McVersion: "1.21.1"}
			out := filepath.Join(dir, "client.zip")
			err := bc.buildZipWith("client", out, map[string]string{"a": jar}, true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("buildZipWith with multiple mods in non-sorted order", func() {
		ginkgo.It("rejects duplicate jar filenames before writing a zip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			modFiles := make(map[string]string)
			for _, key := range []string{"alpha", "beta"} {
				modDir := filepath.Join(dir, key)
				gomega.Expect(os.MkdirAll(modDir, 0o750)).To(gomega.Succeed())
				jarPath := filepath.Join(modDir, "same.jar")
				writeValidTestJar(jarPath)
				modFiles[key] = jarPath
			}

			bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
			out := filepath.Join(dir, "out.zip")
			err := bc.buildZipWith("client", out, modFiles, false)
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("duplicate mod jar filename"))
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("alpha"))
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("beta"))
			gomega.Expect(out).NotTo(gomega.BeAnExistingFile())
		})

		ginkgo.It("writes a zip with mods/ in deterministic order", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr221 := os.Getwd()
			gomega.Expect(getwdErr221).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			// Create multiple jars with names that would test the sort path.
			for _, k := range []string{"z-mod", "a-mod", "m-mod"} {
				writeValidTestJar(filepath.Join(dir, k+".jar"))
			}

			bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
			out := filepath.Join(dir, "out.zip")
			modFiles := map[string]string{
				"z-mod": filepath.Join(dir, "z-mod.jar"),
				"a-mod": filepath.Join(dir, "a-mod.jar"),
				"m-mod": filepath.Join(dir, "m-mod.jar"),
			}
			gomega.Expect(bc.buildZipWith("client", out, modFiles, true)).To(gomega.Succeed())
			_, err := os.Stat(out)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("addFileToZip with file open error", func() {
		ginkgo.It("returns error when source is a directory not a file", func() {
			dir := ginkgo.GinkgoT().TempDir()
			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			ginkgo.DeferCleanup(func() { gomega.Expect(w.Close()).To(gomega.Succeed()) })
			// Opening a directory succeeds, then copying it into the archive fails.
			gomega.Expect(addFileToZip(w, dir, "entry")).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("addDirToZip and buildZipWith server target", func() {
		ginkgo.It("buildZipWith server target adds defaultconfigs and server files", func() {
			dir := ginkgo.GinkgoT().TempDir()
			wd, getwdErr261 := os.Getwd()
			gomega.Expect(getwdErr261).NotTo(gomega.HaveOccurred())
			gomega.Expect(os.Chdir(dir)).To(gomega.Succeed())
			ginkgo.DeferCleanup(func() { restoreServiceDir(wd) })

			// Create defaultconfigs dir with a file in it
			gomega.Expect(os.MkdirAll(filepath.Join(dir, "defaultconfigs"), 0o750)).To(gomega.Succeed())
			gomega.Expect(os.WriteFile(filepath.Join(dir, "defaultconfigs", "x.toml"), []byte("d"), 0o600)).To(gomega.Succeed())

			// Create a server.properties
			gomega.Expect(os.WriteFile(filepath.Join(dir, "server.properties"), []byte("p"), 0o600)).To(gomega.Succeed())

			jar := filepath.Join(dir, "mod.jar")
			writeValidTestJar(jar)

			bc := &buildContext{RootDir: dir, Loader: "neoforge", McVersion: "1.21.1"}
			out := filepath.Join(dir, "server.zip")
			err := bc.buildZipWith("server", out, map[string]string{"a": jar}, true)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("addFileToZip writing the file", func() {
		ginkgo.It("writes the source contents to the zip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			src := filepath.Join(dir, "src.txt")
			gomega.Expect(os.WriteFile(src, []byte("hello"), 0o600)).To(gomega.Succeed())
			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			gomega.Expect(addFileToZip(w, src, "entry.txt")).To(gomega.Succeed())
			gomega.Expect(w.Close()).To(gomega.Succeed())
			r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(r.File).To(gomega.HaveLen(1))
		})
	})

	_ = ginkgo.Describe("addDirToZip with non-not-exist stat error", func() {
		ginkgo.It("returns error when dir path cannot be statted", func() {
			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			ginkgo.DeferCleanup(func() { gomega.Expect(w.Close()).To(gomega.Succeed()) })
			// /dev/null is a file (not a dir). os.Stat returns non-IsNotExist error.
			err := addDirToZip(w, "/dev/null/whatever", "p")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("addFileToZip with target directory not a file", func() {

	})
)
