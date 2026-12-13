// File: internal/cli/commands_validate.go
// Created: 2026-06-20
// Description: Implements `mcmod validate` subcommand for spec/lock/release index checks.

package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

func newValidateCmd() *cobra.Command {
	var specPath, lockFile, releaseIndex string
	cmd := &cobra.Command{
		Use:   "validate [--spec <path>] [--lock <file>] [--release-index <file>]",
		Short: "Validate packspec.json or lock files",
		Long: `Validate mcmod configuration files.

Examples:
  mcmod validate                          # validate default packspec.json
  mcmod validate --spec packspec.json
  mcmod validate --lock locks/dependencies/1.21.1-neoforge.json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			switch {
			case releaseIndex != "":
				return validateReleaseIndexFile(cmd, releaseIndex)
			case specPath != "":
				return validateSpecFile(cmd, specPath)
			case lockFile != "":
				return validateLockFile(cmd, lockFile)
			default:
				return validateDefaultSpec(cmd)
			}
		},
	}
	cmd.Flags().StringVar(&specPath, "spec", "", "Path to packspec.json")
	cmd.Flags().StringVar(&lockFile, "lock", "", "Path to lock file")
	cmd.Flags().StringVar(&releaseIndex, "release-index", "", "Path to release index")

	return cmd
}

func validateReleaseIndexFile(cmd *cobra.Command, path string) error {
	return validateJSONFile(cmd, path, errValidateReadReleaseIndexHintCheck, "release index", "Release index is valid", domain.ValidateReleaseIndex)
}

func validateSpecFile(cmd *cobra.Command, path string) error {
	return validateJSONFile(cmd, path, errValidateReadSpecHintCheckFile, "spec", "packspec.json is valid", domain.ValidateSpec)
}

func validateLockFile(cmd *cobra.Command, path string) error {
	return validateJSONFile(cmd, path, errValidateReadLockHintCheckFile, "lock", "Lock file is valid", domain.ValidateLock)
}

func validateJSONFile[T any](cmd *cobra.Command, path string, readErr error, kind, success string, validate func(T) error) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%w%s", readErr, path)
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("validate: unmarshal %s: %w", kind, err)
	}
	if err := validate(value); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), success); err != nil {
		return fmt.Errorf("write validation result: %w", err)
	}
	return nil
}

func validateDefaultSpec(cmd *cobra.Command) error {
	spec, err := domain.ReadPackSpec(".")
	if err != nil {
		return errValidateReadPackspec
	}
	if err := domain.ValidateSpec(*spec); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "packspec.json is valid"); err != nil {
		return fmt.Errorf("write validation result: %w", err)
	}
	return nil
}
