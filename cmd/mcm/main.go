// File: cmd/mcm/main.go
// Created: 2026-09-04
// Description: Short mcm executable entry point for the mcmod CLI.

// Package main provides the short mcm executable for mcmod.
package main

import "github.com/orangeboyChen/mcmod-cli/internal/cli"

func main() {
	cli.Run()
}

// NewApp is exported for testing.
func NewApp() any {
	return cli.NewApp()
}
