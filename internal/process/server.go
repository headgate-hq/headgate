// SPDX-License-Identifier: Apache-2.0

// Package process runs an MCP server as a child process and ends everything
// that it started.
package process

import (
	"context"
	"errors"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server is the transport of an MCP server that runs as a child process.
type Server struct {
	transport mcp.CommandTransport
	tree      tree
	started   bool
	trackErr  error
}

// NewServer returns a transport that starts cmd when it connects. The caller
// must call End once the connection is closed.
func NewServer(cmd *exec.Cmd) *Server {
	configure(cmd)
	return &Server{transport: mcp.CommandTransport{Command: cmd}}
}

// Connect starts the process and connects to its standard input and output.
func (s *Server) Connect(ctx context.Context) (mcp.Connection, error) {
	conn, err := s.transport.Connect(ctx)
	if err != nil {
		return nil, err
	}
	s.started = true
	s.tree, s.trackErr = track(s.transport.Command.Process)
	return conn, nil
}

// End kills the processes that the server left running. Closing the connection
// ends only the direct child, and launchers such as npx start one of their own.
func (s *Server) End() error {
	if !s.started {
		return nil
	}
	return errors.Join(s.trackErr, s.tree.kill())
}
