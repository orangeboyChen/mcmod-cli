// File: internal/domain/version_range_test.go
// Created: 2026-12-19
// Description: Exercises version_range.go predicates and uncertainty.

package domain

import (
	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("VersionMatch", func() {
	ginkgo.It("honors inclusive, exclusive, exact and open Maven boundaries", func() {
		cases := []struct {
			v, ref string
			match  bool
		}{
			{"1.2.11a", "[1.2.4a,)", true}, {"1.2.3+mc1.21", "[1.2.3, )", true},
			{"1.4.2", "(1.4.2,)", false}, {"1.4.2", "(,1.4.2]", true},
			{"1.21.1", "[1.21]", false}, {"1.0", "[1.0.0]", true},
			{"2", "[1,2)", false}, {"1.2", "[1.2,2)", true}, {"", "*", true},
		}
		for _, c := range cases {
			match, ok := VersionMatch(c.v, c.ref, false)
			gomega.Expect(ok).To(gomega.BeTrue(), c.ref)
			gomega.Expect(match).To(gomega.Equal(c.match), c.ref)
		}
	})
	ginkgo.It("leaves unresolved Maven ranges undecided", func() {
		for _, r := range []string{"1.5-beta", "[1.5-beta,)", "[x,2)", "(,1],[3,)", "[2,4"} {
			_, ok := VersionMatch("1.5", r, false)
			gomega.Expect(ok).To(gomega.BeFalse(), r)
		}
	})
	ginkgo.It("combines Fabric alternatives and numeric comparisons", func() {
		for _, r := range []string{"1.2.x", "1.*", "* || 2", ">1 <=1.2.3", ">=1.2.3 <2", "2 || =1.2.3"} {
			match, ok := VersionMatch("1.2.3", r, true)
			gomega.Expect(match && ok).To(gomega.BeTrue(), r)
		}
		for _, r := range []string{"1.2.4", "<1.2 || >2"} {
			match, ok := VersionMatch("1.2.3", r, true)
			gomega.Expect(!match && ok).To(gomega.BeTrue(), r)
		}
		for _, r := range []string{"^1.2", "==1.2", "2 || ~1.0"} {
			_, ok := VersionMatch("1.2.3", r, true)
			gomega.Expect(ok).To(gomega.BeFalse(), r)
		}
	})
})
