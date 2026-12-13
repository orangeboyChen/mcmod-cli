// File: internal/domain/lock_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/domain/lock.go (PackLock, LockedMod, LockedSource, Identity, DepRef).

package domain

import (
	"encoding/json"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("Lock model", func() {
	ginkgo.It("Identity has the expected zero value", func() {
		var id Identity
		gomega.Expect(id.Source).To(gomega.BeEmpty())
		gomega.Expect(id.Internal).To(gomega.BeEmpty())
		gomega.Expect(id.Confidence).To(gomega.BeEmpty())
	})

	ginkgo.It("Identity JSON round-trip preserves fields", func() {
		original := Identity{Source: "curseforge", Internal: "mod|1|2", Confidence: "exact"}
		data, err := json.Marshal(original)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		var got Identity
		gomega.Expect(json.Unmarshal(data, &got)).To(gomega.Succeed())
		gomega.Expect(got).To(gomega.Equal(original))
	})

	ginkgo.It("DepRef has the expected zero value", func() {
		var d DepRef
		gomega.Expect(d.ID).To(gomega.BeEmpty())
		gomega.Expect(d.VersionRange).To(gomega.BeEmpty())
		gomega.Expect(d.Required).To(gomega.BeFalse())
	})

	ginkgo.It("LockedSource JSON parses with URL and mod/file ids", func() {
		raw := []byte(`{"type":"curseforge","url":"https://x","modId":1,"fileId":2,"fileName":"m.jar"}`)
		var ls LockedSource
		gomega.Expect(json.Unmarshal(raw, &ls)).To(gomega.Succeed())
		gomega.Expect(ls.Type).To(gomega.Equal("curseforge"))
		gomega.Expect(ls.URL).To(gomega.Equal("https://x"))
		gomega.Expect(ls.ModID).To(gomega.Equal(1))
		gomega.Expect(ls.FileID).To(gomega.Equal(2))
		gomega.Expect(ls.FileName).To(gomega.Equal("m.jar"))
	})

	ginkgo.It("LockedMod JSON parses scope and sources", func() {
		raw := []byte(`{"name":"a","scope":"client","source":{"type":"local","path":"./a.jar"}}`)
		var lm LockedMod
		gomega.Expect(json.Unmarshal(raw, &lm)).To(gomega.Succeed())
		gomega.Expect(lm.Name).To(gomega.Equal("a"))
		gomega.Expect(lm.Scope).To(gomega.Equal("client"))
		gomega.Expect(lm.Source.Type).To(gomega.Equal("local"))
		gomega.Expect(lm.Source.Path).To(gomega.Equal("./a.jar"))
	})

	ginkgo.It("PackLock JSON round-trip preserves versions map", func() {
		original := PackLock{
			MinecraftVersion: "1.21.1",
			Loader:           "neoforge",
			LoaderVersion:    "21.0.0",
			Mods:             map[string]LockedMod{"a": {Name: "a", Scope: "shared"}},
		}
		data, err := json.Marshal(original)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		var got PackLock
		gomega.Expect(json.Unmarshal(data, &got)).To(gomega.Succeed())
		gomega.Expect(got.MinecraftVersion).To(gomega.Equal("1.21.1"))
		gomega.Expect(got.Loader).To(gomega.Equal("neoforge"))
		gomega.Expect(got.Mods).To(gomega.HaveKey("a"))
	})
})
