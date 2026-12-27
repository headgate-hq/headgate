// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"
	"io"
	"log/slog"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/headgate-hq/headgate/internal/mcp/proxy"
)

func newWrapCommand() *cobra.Command {
	var allowedTools []string

	cmd := &cobra.Command{
		Use:   "wrap [flags] -- <command> [args...]",
		Short: "Run an MCP server behind Headgate over stdio",
		Long: `Run an MCP server behind Headgate over stdio.

Every tool is blocked unless --allow-tool names it. Hints that the server gives
about its own tools, such as readOnlyHint, are not trusted. The flag is a
stand-in until the policy file exists.`,
		Example: "  headgate wrap --allow-tool read_file -- npx -y @modelcontextprotocol/server-filesystem ./workspace",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			upstream, err := upstreamCommand(args, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			return proxy.Run(cmd.Context(), proxy.Config{
				Client:       &mcp.StdioTransport{},
				Upstream:     &mcp.CommandTransport{Command: upstream},
				AllowedTools: allowedTools,
				Logger:       slog.New(slog.NewJSONHandler(cmd.ErrOrStderr(), nil)),
			})
		},
	}
	cmd.Flags().StringArrayVar(&allowedTools, "allow-tool", nil, "exact name of a tool that may run (repeatable)")
	// Flags after the command name belong to the wrapped server.
	cmd.Flags().SetInterspersed(false)
	return cmd
}

// upstreamCommand prepares the wrapped server. It is not bound to a context:
// the transport ends the process by closing its standard input first, so a
// signal does not cut a tool call in half.
func upstreamCommand(args []string, stderr io.Writer) (*exec.Cmd, error) {
	path, err := exec.LookPath(args[0])
	if err != nil {
		return nil, fmt.Errorf("find MCP server command: %w", err)
	}
	return &exec.Cmd{Path: path, Args: args, Stderr: stderr}, nil
}
