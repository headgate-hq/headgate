// SPDX-License-Identifier: Apache-2.0

// Command headgate-simulator serves the simulated MCP server over stdio. It
// records each tool call on standard error.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/headgate-hq/headgate/internal/simulator"
)

func main() {
	server := simulator.New(os.Stderr).Server()
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintln(os.Stderr, "headgate-simulator:", err)
		os.Exit(1)
	}
}
