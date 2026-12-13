// File: internal/domain/store_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/domain/store.go (LockFilePath, ReadLockFile, WriteLockFile, ReadReleaseIndex, WriteReleaseIndex, FileStore).

package domain

import (
	"os"
	"path/filepath"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var (

	// --- from spec_test.go consolidated (Store) ---.
	_ = ginkgo.Describe("Store", func() {
		var tmpDir string
		var store *FileStore

		ginkgo.BeforeEach(func() {
			tmpDir = ginkgo.GinkgoT().TempDir()
			store = DefaultFileStore(tmpDir)
		})

		ginkgo.Describe("FileStore.SaveSpec/LoadSpec", func() {
			ginkgo.It("saves and loads a spec", func() {
				spec := PackSpec{PackName: "test", MinecraftVersion: "1.21.1", LoaderName: []string{"neoforge"}, PackVersion: "0.1.0"}
				gomega.Expect(store.SaveSpec(spec)).To(gomega.Succeed())
				loaded, err := store.LoadSpec()
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(loaded.PackName).To(gomega.Equal("test"))
			})

			ginkgo.It("fails to load from empty dir", func() {
				_, err := store.LoadSpec()
				gomega.Expect(err).To(gomega.HaveOccurred())
			})
		})

		ginkgo.Describe("FileStore.SaveLock/LoadLock", func() {
			ginkgo.It("saves and loads a lock", func() {
				lock := PackLock{Loader: "neoforge", MinecraftVersion: "1.21.1",
					Mods: map[string]LockedMod{"create": {Name: "Create", Scope: ScopeShared, Source: LockedSource{Type: SourceCurseForge, ModID: 1, FileID: 2, FileName: "create.jar"}}}}
				gomega.Expect(store.SaveLock("1.21.1", "neoforge", lock)).To(gomega.Succeed())
				loaded, err := store.LoadLock("1.21.1", "neoforge")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(loaded.Loader).To(gomega.Equal("neoforge"))
				gomega.Expect(loaded.Mods).To(gomega.HaveLen(1))
			})

			ginkgo.It("falls back to legacy root lock", func() {
				gomega.Expect(os.WriteFile(filepath.Join(tmpDir, "1.21.1.json"),
					[]byte(`{"loader":"neoforge","minecraftVersion":"1.21.1","mods":{"a":{"scope":"shared","source":{"type":"local","path":"./a.jar","fileName":"a.jar"}}}}`), 0o600)).To(gomega.Succeed())
				loaded, err := store.LoadLock("1.21.1", "neoforge")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(loaded.Mods).To(gomega.HaveLen(1))
			})

			ginkgo.It("fails for missing lock", func() {
				_, err := store.LoadLock("99.99", "neoforge")
				gomega.Expect(err).To(gomega.HaveOccurred())
			})
		})

		ginkgo.Describe("FileStore.SaveReleaseIndex/LoadReleaseIndex", func() {
			ginkgo.It("saves and loads a release index", func() {
				ri := ReleaseIndex{Type: "package", PackName: "test", MinecraftVersion: "1.21.1"}
				gomega.Expect(store.SaveReleaseIndex("1.21.1", ri)).To(gomega.Succeed())
				loaded, err := store.LoadReleaseIndex("1.21.1")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(loaded.PackName).To(gomega.Equal("test"))
			})

			ginkgo.It("fails for missing index", func() {
				_, err := store.LoadReleaseIndex("99.99")
				gomega.Expect(err).To(gomega.HaveOccurred())
			})
		})

		ginkgo.Describe("unmarshalPackLock legacy", func() {
			ginkgo.It("handles legacy versions format", func() {
				data := []byte(`{"versions":{"1.21.1":{"loaderName":"fabric","sharedMods":[{"name":"S","source":{"type":"local","path":"./s.jar","fileName":"s.jar"}}]}}}`)
				lock, err := unmarshalPackLock(data)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(lock.Loader).To(gomega.Equal("fabric"))
				gomega.Expect(lock.Mods).To(gomega.HaveLen(1))
			})

			ginkgo.It("preserves client, server, and external scopes in a legacy lock", func() {
				data := []byte(`{"versions":{"1.21.1":{"loaderName":"neoforge","clientMods":[{"name":"Client Only","source":{"type":"local","path":"client.jar"}}],"serverMods":[{"name":"Server Only","source":{"type":"local","path":"server.jar"}}],"externalFiles":[{"name":"External File","source":{"type":"local","path":"external.jar"}}]}}}`)
				lock, err := unmarshalPackLock(data)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(lock.Mods).To(gomega.HaveLen(3))
				gomega.Expect(lock.Mods["client-only"].Scope).To(gomega.Equal(ScopeClient))
				gomega.Expect(lock.Mods["server-only"].Scope).To(gomega.Equal(ScopeServer))
				gomega.Expect(lock.Mods["external-file"].Scope).To(gomega.Equal(ScopeShared))
			})

			ginkgo.It("fails for truly invalid data", func() {
				_, err := unmarshalPackLock([]byte("not json"))
				gomega.Expect(err).To(gomega.HaveOccurred())
			})
		})

		ginkgo.Describe("WritePackSpec/ReadPackSpec", func() {
			ginkgo.It("round-trips packspec.json", func() {
				gomega.Expect(WritePackSpec(tmpDir, &PackSpec{PackName: "rt", MinecraftVersion: "1.21.1", LoaderName: []string{"fabric"}, PackVersion: "1.0"})).To(gomega.Succeed())
				spec, err := ReadPackSpec(tmpDir)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(spec.PackName).To(gomega.Equal("rt"))
			})

			ginkgo.It("ReadPackSpec fails on bad dir", func() {
				_, err := ReadPackSpec("/nonexistent")
				gomega.Expect(err).To(gomega.HaveOccurred())
			})
		})

		ginkgo.Describe("LockFilePath/ReleaseIndexPath", func() {
			ginkgo.It("returns correct paths", func() {
				gomega.Expect(LockFilePath("1.21.1", "neoforge")).To(gomega.Equal("locks/dependencies/1.21.1-neoforge.json"))
				gomega.Expect(ReleaseIndexPath("1.21.1")).To(gomega.Equal("locks/releases/1.21.1.json"))
			})
		})
	})

	_ = ginkgo.Describe("Direct file I/O helpers", func() {
		ginkgo.It("ReadLockFile/WriteLockFile round-trip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			path := filepath.Join(dir, "locks", "1.21.1", "neoforge", "dep.json")
			lock := &PackLock{
				Loader:           "neoforge",
				LoaderVersion:    "21.0.0",
				MinecraftVersion: "1.21.1",
				Mods:             map[string]LockedMod{"a": {Name: "a", Scope: "shared"}},
			}
			gomega.Expect(WriteLockFile(path, lock)).To(gomega.Succeed())
			got, err := ReadLockFile(path)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(got.MinecraftVersion).To(gomega.Equal("1.21.1"))
			gomega.Expect(got.Mods).To(gomega.HaveKey("a"))
		})

		ginkgo.It("ReadLockFile returns an error for a missing file", func() {
			_, err := ReadLockFile("/no/such/lock.json")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("ReadLockFile returns an error for invalid JSON", func() {
			dir := ginkgo.GinkgoT().TempDir()
			bad := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(bad, []byte("not-json"), 0o600)).To(gomega.Succeed())
			_, err := ReadLockFile(bad)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("ReadReleaseIndex/WriteReleaseIndex round-trip", func() {
			dir := ginkgo.GinkgoT().TempDir()
			path := filepath.Join(dir, "releases", "1.21.1.json")
			ri := &ReleaseIndex{
				Releases: []ReleaseRecord{
					{Version: "1.0.0", Type: "release"},
				},
			}
			gomega.Expect(WriteReleaseIndex(path, ri)).To(gomega.Succeed())
			got, err := ReadReleaseIndex(path)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(got.Releases).To(gomega.HaveLen(1))
			gomega.Expect(got.Releases[0].Version).To(gomega.Equal("1.0.0"))
		})

		ginkgo.It("ReadReleaseIndex returns an error for a missing file", func() {
			_, err := ReadReleaseIndex("/no/such/release.json")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("ReadReleaseIndex returns an error for invalid JSON", func() {
			dir := ginkgo.GinkgoT().TempDir()
			bad := filepath.Join(dir, "bad.json")
			gomega.Expect(os.WriteFile(bad, []byte("not-json"), 0o600)).To(gomega.Succeed())
			_, err := ReadReleaseIndex(bad)
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("Store error paths", func() {
		ginkgo.It("WriteLockFile returns an error when mkdir fails", func() {
			// Use a path whose parent cannot be created: writing a file where the
			// MkdirAll target is an existing file.
			dir := ginkgo.GinkgoT().TempDir()
			// Create a file that will be used as a parent of the lock path so
			// MkdirAll cannot create the needed directory.
			blockingFile := filepath.Join(dir, "block")
			gomega.Expect(os.WriteFile(blockingFile, []byte("block"), 0o600)).To(gomega.Succeed())
			path := filepath.Join(blockingFile, "sub", "lock.json")
			err := WriteLockFile(path, &PackLock{})
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("WriteReleaseIndex returns an error when mkdir fails", func() {
			dir := ginkgo.GinkgoT().TempDir()
			blockingFile := filepath.Join(dir, "block")
			gomega.Expect(os.WriteFile(blockingFile, []byte("block"), 0o600)).To(gomega.Succeed())
			path := filepath.Join(blockingFile, "sub", "release.json")
			err := WriteReleaseIndex(path, &ReleaseIndex{})
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("WritePackSpec returns an error when mkdir fails", func() {
			dir := ginkgo.GinkgoT().TempDir()
			blockingFile := filepath.Join(dir, "block")
			gomega.Expect(os.WriteFile(blockingFile, []byte("block"), 0o600)).To(gomega.Succeed())
			path := filepath.Join(blockingFile, "sub", "packspec.json")
			err := WritePackSpec(path, &PackSpec{})
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("SaveLock falls back to LoadLock via FileStore", func() {
			dir := ginkgo.GinkgoT().TempDir()
			store := &FileStore{Root: dir}
			gomega.Expect(store.SaveLock("1.21.1", "neoforge", PackLock{
				Loader: "neoforge", MinecraftVersion: "1.21.1",
				Mods: map[string]LockedMod{"a": {Name: "A"}},
			})).To(gomega.Succeed())
			lock, err := store.LoadLock("1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(lock.Mods).To(gomega.HaveKey("a"))
		})

		ginkgo.It("SaveLock returns an error when mkdir fails", func() {
			dir := ginkgo.GinkgoT().TempDir()
			blockingFile := filepath.Join(dir, "block")
			gomega.Expect(os.WriteFile(blockingFile, []byte("block"), 0o600)).To(gomega.Succeed())
			store := &FileStore{Root: filepath.Join(blockingFile, "sub")}
			err := store.SaveLock("1.21.1", "neoforge", PackLock{})
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("SaveReleaseIndex writes a normalized index", func() {
			dir := ginkgo.GinkgoT().TempDir()
			store := &FileStore{Root: dir}
			gomega.Expect(store.SaveReleaseIndex("1.21.1", ReleaseIndex{
				Releases: []ReleaseRecord{{Version: "1.0.0"}},
			})).To(gomega.Succeed())
			ri, err := store.LoadReleaseIndex("1.21.1")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(ri.Type).To(gomega.Equal("package"))
		})

		ginkgo.It("SaveSpec writes a spec and LoadSpec reads it back", func() {
			dir := ginkgo.GinkgoT().TempDir()
			store := &FileStore{Root: dir}
			gomega.Expect(store.SaveSpec(PackSpec{PackName: "p", MinecraftVersion: "1.21.1"})).To(gomega.Succeed())
			spec, err := store.LoadSpec()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(spec.PackName).To(gomega.Equal("p"))
		})

		ginkgo.It("LoadSpec returns an error for missing file", func() {
			store := &FileStore{Root: ginkgo.GinkgoT().TempDir()}
			_, err := store.LoadSpec()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})

		ginkgo.It("LoadSpec returns an error for invalid JSON", func() {
			dir := ginkgo.GinkgoT().TempDir()
			gomega.Expect(os.WriteFile(filepath.Join(dir, "packspec.json"), []byte("not-json"), 0o600)).To(gomega.Succeed())
			store := &FileStore{Root: dir}
			_, err := store.LoadSpec()
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})
)
