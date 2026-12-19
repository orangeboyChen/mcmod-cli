// File: internal/domain/version_range.go
// Created: 2026-12-19
// Description: Checks numeric Maven intervals and Fabric version predicates.

package domain

import (
	"cmp"
	"strconv"
	"strings"
)

// VersionMatch returns the result and whether it is conclusive.
func VersionMatch(version, constraint string, fabric bool) (matched, conclusive bool) {
	constraint = strings.TrimSpace(constraint)
	if constraint == "" || constraint == "*" || constraint == version {
		return true, true
	}
	if !fabric {
		return mavenMatch(version, constraint)
	}
	known := true
	for choice := range strings.SplitSeq(constraint, "||") {
		match, certain := fabricAll(version, strings.Fields(choice))
		if certain && match {
			return true, true
		}
		known = known && certain
	}
	return false, known
}

func fabricAll(v string, conditions []string) (matched, conclusive bool) {
	known := len(conditions) > 0
	for _, test := range conditions {
		ok, certain := fabricMatch(v, test)
		if certain && !ok {
			return false, true
		}
		known = known && certain
	}
	return known, known
}

func fabricMatch(v, condition string) (matched, conclusive bool) {
	if condition == "*" {
		return true, true
	}
	bound := strings.TrimLeft(condition, "<=>")
	op := strings.TrimSuffix(condition, bound)
	if prefix, ok := strings.CutSuffix(strings.ToLower(bound), ".x"); ok && op == "" {
		return prefixMatch(v, prefix)
	}
	if prefix, ok := strings.CutSuffix(bound, ".*"); ok && op == "" {
		return prefixMatch(v, prefix)
	}
	n, ok := compareVersion(v, bound)
	if !ok {
		return false, false
	}
	switch op {
	case ">":
		return n > 0, true
	case ">=":
		return n >= 0, true
	case "<":
		return n < 0, true
	case "<=":
		return n <= 0, true
	case "", "=":
		return n == 0, true
	default:
		return false, false
	}
}

func prefixMatch(v, prefix string) (matched, conclusive bool) {
	_, ok := compareVersion(v, prefix)
	return v == prefix || strings.HasPrefix(v, prefix+"."), ok
}

func mavenMatch(v, ref string) (matched, conclusive bool) {
	if len(ref) < 3 || !strings.ContainsAny(ref[:1], "[(") || !strings.ContainsAny(ref[len(ref)-1:], "])") {
		return false, false
	}
	low, high, interval := strings.Cut(ref[1:len(ref)-1], ",")
	if !interval {
		n, known := compareVersion(v, low)
		return n == 0, known && ref[0] == '[' && ref[len(ref)-1] == ']'
	}
	return intervalMatch(v, strings.TrimSpace(low), strings.TrimSpace(high), ref)
}

func intervalMatch(v, low, high, ref string) (matched, certain bool) {
	if strings.ContainsAny(high, ",()[]") {
		return false, false
	}
	a, ka := compareVersion(v, low)
	b, kb := compareVersion(v, high)
	if low != "" && !ka || high != "" && !kb {
		return false, false
	}
	lower := low == "" || a > 0 || a == 0 && ref[0] == '['
	upper := high == "" || b < 0 || b == 0 && ref[len(ref)-1] == ']'
	return lower && upper, true
}

// Compare numeric components only. Qualifiers at a tied boundary are ambiguous.
func compareVersion(v, bound string) (int, bool) {
	v, bound = strings.TrimSpace(v), strings.TrimSpace(bound)
	if v == "" || bound == "" {
		return 0, false
	}
	if v == bound {
		return 0, true
	}
	v, _, _ = strings.Cut(v, "+")
	bound, _, _ = strings.Cut(bound, "+")
	left, right := strings.Split(v, "."), strings.Split(bound, ".")
	for i := range max(len(left), len(right)) {
		a, ok := component(left, i)
		b, valid := component(right, i)
		if !ok || !valid {
			return 0, false
		}
		if a != b {
			return cmp.Compare(a, b), true
		}
		if i < len(left) && i < len(right) && left[i] != right[i] {
			return 0, false
		}
	}
	return 0, true
}

func component(parts []string, i int) (uint64, bool) {
	if i >= len(parts) {
		return 0, true
	}
	prefix := strings.TrimRightFunc(parts[i], func(r rune) bool { return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' })
	prefix, _, _ = strings.Cut(prefix, "-")
	n, err := strconv.ParseUint(prefix, 10, 64)
	return n, err == nil
}
