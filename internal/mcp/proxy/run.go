// SPDX-License-Identifier: Apache-2.0

package proxy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// connectTimeout is long because the command may download the server.
	connectTimeout = 2 * time.Minute
	// shutdownGrace is how long calls in progress may run after a signal or
	// after the upstream server ends. If the client leaves, the SDK cancels
	// them at once.
	shutdownGrace = 5 * time.Second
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

	lifetime, endCalls := context.WithCancel(context.WithoutCancel(ctx))
	defer endCalls()
	defer context.AfterFunc(runCtx, func() { time.AfterFunc(shutdownGrace, endCalls) })()

	client := filterTransport{Transport: cfg.Client, logger: cfg.Logger}
	serveErr := newServer(lifetime, upstream, cfg).Run(runCtx, client)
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
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	session, err := client.Connect(ctx, cfg.Upstream, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to upstream server: %w", err)
	}
	return session, nil
}
