// SPDX-License-Identifier: Apache-2.0

// Package proxy mediates every MCP message between a client and one upstream
// server. Only discovery and tools are mediated (ADR 0002), and a tool runs
// only when it is on the allow-list.
package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// errInputRequired reports an upstream server that asked the client for input.
// Relaying that request would open a channel without provenance.
var errInputRequired = errors.New("upstream server asked for client input, which is not mediated")

// gateway holds what the mediated methods need.
type gateway struct {
	upstream *mcp.ClientSession
	allowed  map[string]bool
	logger   *slog.Logger
	// lifetime ends when forwarded requests must stop. When Run
	// is told to stop, the SDK waits for requests in progress.
	lifetime context.Context
}

// newServer returns an MCP server that forwards tool traffic to upstream.
func newServer(lifetime context.Context, upstream *mcp.ClientSession, cfg Config) *mcp.Server {
	g := &gateway{
		upstream: upstream,
		allowed:  make(map[string]bool, len(cfg.AllowedTools)),
		logger:   cfg.Logger,
		lifetime: lifetime,
	}
	for _, name := range cfg.AllowedTools {
		g.allowed[name] = true
	}

	server := mcp.NewServer(implementation(), &mcp.ServerOptions{
		Instructions: upstream.InitializeResult().Instructions,
		Logger:       cfg.Logger,
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	server.AddReceivingMiddleware(g.mediate)
	return server
}

// mediate answers the tool methods from the upstream server. The SDK handles
// the rest of the methods that pass filterTransport.
func (g *gateway) mediate(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		defer context.AfterFunc(g.lifetime, cancel)()

		switch params := req.GetParams().(type) {
		case *mcp.ListToolsParams:
			return result(g.listTools(ctx, params))
		case *mcp.CallToolParamsRaw:
			return result(g.callTool(ctx, params))
		default:
			return next(ctx, method, req)
		}
	}
}

// listTools forwards the cursor only. The client's _meta belongs to its own
// connection, and the SDK writes new values for the upstream one.
func (g *gateway) listTools(ctx context.Context, params *mcp.ListToolsParams) (*mcp.ListToolsResult, error) {
	return g.upstream.ListTools(ctx, &mcp.ListToolsParams{Cursor: params.Cursor})
}

func (g *gateway) callTool(ctx context.Context, params *mcp.CallToolParamsRaw) (*mcp.CallToolResult, error) {
	if !g.allowed[params.Name] {
		g.logger.WarnContext(ctx, "tool call blocked", "tool", params.Name, "code", codeDenied)
		return deniedUnclassified(), nil
	}

	g.logger.InfoContext(ctx, "tool call forwarded", "tool", params.Name)
	res, err := g.upstream.CallTool(ctx, &mcp.CallToolParams{
		Name:      params.Name,
		Arguments: rawArguments(params.Arguments),
	})
	if err != nil {
		return nil, fmt.Errorf("call upstream tool: %w", err)
	}
	if asksForInput(res) {
		g.logger.WarnContext(ctx, "upstream input request rejected", "tool", params.Name)
		return nil, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: errInputRequired.Error()}
	}
	return res, nil
}

// asksForInput checks the fields as well as the label, because a server on an
// older revision can send them without it.
func asksForInput(res *mcp.CallToolResult) bool {
	return res.NeedsInput() || res.InputRequests != nil || res.RequestState != ""
}

// rawArguments keeps the client's argument bytes as they are. It returns nil
// for absent arguments, because an empty raw message is not valid JSON.
func rawArguments(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	return raw
}

// result converts a typed result to the interface, without turning a nil
// pointer into a non-nil interface.
func result[R mcp.Result](res R, err error) (mcp.Result, error) {
	if err != nil {
		return nil, err
	}
	return res, nil
}

func implementation() *mcp.Implementation {
	return &mcp.Implementation{Name: "headgate", Version: "0.0.0-dev"}
}
