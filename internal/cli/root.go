// SPDX-License-Identifier: Apache-2.0

// Package cli defines the commands of the headgate binary.
package cli

import (
	"runtime/debug"

	"github.com/spf13/cobra"
)

const unknownVersion = "unknown"

// NewRootCommand returns the headgate command with all its subcommands.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "headgate",
		Short:         "Check where every tool-call argument came from before it runs",
		Version:       buildVersion(),
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	root.AddCommand(newWrapCommand())
	return root
}

// buildVersion returns the module version that the Go toolchain embeds.
func buildVersion() string {
	info, _ := debug.ReadBuildInfo()
	return moduleVersion(info)
}

// moduleVersion accepts nil, which stands for a binary without build data.
func moduleVersion(info *debug.BuildInfo) string {
	if info == nil || info.Main.Version == "" {
		return unknownVersion
	}
	return info.Main.Version
}
