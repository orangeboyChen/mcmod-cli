// File: internal/graph/graph.go
// Created: 2026-06-20
// Description: Dependency graph construction per spec section 9.

package graph

import (
	"fmt"
	"sort"
	"strings"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

// ModNode represents a mod in the dependency graph.
type ModNode struct {
	Key        string
	SpecMod    domain.ModSpec
	Scope      string
	SourceID   string
	InternalID string
	Version    string
	Deps       []string
}

// BuildGraph constructs the dependency graph from packspec for a loader.
func BuildGraph(spec *domain.PackSpec, _, _ string) ([]*ModNode, []string, error) {
	mods := make(map[string]domain.ModSpec, len(spec.Mods))
	for k, m := range spec.Mods {
		mods[k] = m
	}
	toProcess := len(mods)
	nodes := make([]*ModNode, 0, toProcess)
	edges := make([]string, 0, toProcess)

	for key, mod := range mods {
		node := &ModNode{
			Key:      key,
			SpecMod:  mod,
			Scope:    mod.Scope,
			SourceID: domain.NormalizeKey(key),
		}
		nodes = append(nodes, node)
		edges = append(edges, fmt.Sprintf("%s->%s", "root", key))
	}

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Key < nodes[j].Key
	})

	return nodes, edges, nil
}

// FilterModsByLoader filters mod definitions for a specific loader.
func FilterModsByLoader(mods map[string]domain.ModSpec, loader string) map[string]domain.ModSpec {
	result := make(map[string]domain.ModSpec)
	for k, m := range mods {
		if len(m.Loader) == 0 {
			result[k] = m
		} else {
			for _, l := range m.Loader {
				if l == loader {
					result[k] = m
					break
				}
			}
		}
	}
	return result
}

// DetectCycle detects cycles in the dependency graph.
func DetectCycle(nodes []*ModNode, edges []string) ([]string, error) {
	adj := make(map[string][]string)
	for _, edge := range edges {
		parts := strings.Split(edge, "->")
		if len(parts) == 2 {
			adj[parts[0]] = append(adj[parts[0]], parts[1])
		}
	}

	visited := make(map[string]bool)
	path := make([]string, 0)
	for _, node := range nodes {
		if cycle := findCycle(node.Key, adj, visited, &path); len(cycle) > 0 {
			return cycle, nil
		}
	}
	return nil, nil
}

func findCycle(node string, adj map[string][]string, visited map[string]bool, path *[]string) []string {
	if visited[node] {
		for index, current := range *path {
			if current == node {
				cycle := append([]string(nil), (*path)[index:]...)
				return append(cycle, node)
			}
		}
		return nil
	}

	visited[node] = true
	*path = append(*path, node)
	for _, dependency := range adj[node] {
		if cycle := findCycle(dependency, adj, visited, path); len(cycle) > 0 {
			return cycle
		}
	}
	*path = (*path)[:len(*path)-1]
	return nil
}
