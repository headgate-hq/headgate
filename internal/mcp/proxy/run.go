// SPDX-License-Identifier: Apache-2.0

package proxy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ErrUpstreamClosed reports that the upstream server ended before the client.
var ErrUpstreamClosed = errors.New("upstream server closed the connection")

// Config describes one proxied connection.
type Config struct {
	// Client is the transport of the MCP client.
	Client mcp.Transport
	// Upstream is the transport of the protected MCP server.
	Upstream mcp.Transport
	// AllowedTools are the only tools that may run. Names match exactly.
	AllowedTools []string
	// Logger must not write to the client transport.
	Logger *slog.Logger
}

// Run proxies MCP traffic until the client disconnects, the upstream server
// ends, or ctx is cancelled. A cancelled ctx is a normal end.
func Run(ctx context.Context, cfg Config) error {
	upstream, err := connectUpstream(ctx, cfg)
	if err != nil {
		return err
	}

	runCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go func() {
		cancel(errors.Join(ErrUpstreamClosed, upstream.Wait()))
	}()

	client := filterTransport{Transport: cfg.Client, logger: cfg.Logger}
	serveErr := newServer(upstream, cfg.AllowedTools, cfg.Logger).Run(runCtx, client)
	cause := context.Cause(runCtx)
	closeErr := upstream.Close()

	switch {
	case errors.Is(cause, ErrUpstreamClosed):
		return cause
	case ctx.Err() != nil:
		return nil
	case serveErr != nil:
		return fmt.Errorf("serve client: %w", serveErr)
	case closeErr != nil:
		return fmt.Errorf("close upstream server: %w", closeErr)
	}
	return nil
}

// connectUpstream declares no client capabilities, so the upstream server
// cannot ask for sampling, roots, or elicitation.
func connectUpstream(ctx context.Context, cfg Config) (*mcp.ClientSession, error) {
	client := mcp.NewClient(implementation(), &mcp.ClientOptions{
		Logger:         cfg.Logger,
		Capabilities:   &mcp.ClientCapabilities{},
		MultiRoundTrip: &mcp.MultiRoundTripOptions{Disabled: true},
	})
	session, err := client.Connect(ctx, cfg.Upstream, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to upstream server: %w", err)
	}
	return session, nil
}
