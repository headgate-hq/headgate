// SPDX-License-Identifier: Apache-2.0

package proxy

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mediatedMethods lists everything a client may send (ADR 0002). Any other
// method is rejected, so a new protocol method is closed by default.
var mediatedMethods = map[string]bool{
	"server/discover": true,
	"tools/list":      true,
	"tools/call":      true,

	// The handshake and utilities of older revisions. The gateway answers
	// them itself.
	"initialize":                true,
	"notifications/initialized": true,
	"notifications/cancelled":   true,
	"ping":                      true,
}

// filterTransport rejects methods that are not mediated before the SDK reads
// them. The SDK would refuse most of them too, but without leaving a record.
//
// Wrapping the connection hides the SDK's optional interfaces, so a cancelled
// call still gets a response. The protocol tells clients to ignore it.
type filterTransport struct {
	mcp.Transport
	logger *slog.Logger
}

func (t filterTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	conn, err := t.Transport.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return filterConnection{Connection: conn, logger: t.logger}, nil
}

type filterConnection struct {
	mcp.Connection
	logger *slog.Logger
}

// Read returns the next message that may pass.
func (c filterConnection) Read(ctx context.Context) (jsonrpc.Message, error) {
	for {
		msg, err := c.Connection.Read(ctx)
		if err != nil {
			return nil, err
		}
		req, ok := msg.(*jsonrpc.Request)
		if !ok || mediatedMethods[req.Method] {
			return msg, nil
		}
		if err := c.reject(ctx, req); err != nil {
			return nil, err
		}
	}
}

func (c filterConnection) reject(ctx context.Context, req *jsonrpc.Request) error {
	c.logger.WarnContext(ctx, "method rejected", "method", req.Method, "code", codeMethodNotMediated)
	if !req.IsCall() {
		return nil // Notifications have no response.
	}
	res := &jsonrpc.Response{ID: req.ID, Error: methodNotMediated(req.Method)}
	if err := c.Write(ctx, res); err != nil {
		return fmt.Errorf("reject method: %w", err)
	}
	return nil
}
