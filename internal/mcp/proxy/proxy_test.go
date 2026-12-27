// SPDX-License-Identifier: Apache-2.0

package proxy_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/headgate-hq/headgate/internal/mcp/proxy"
	"github.com/headgate-hq/headgate/internal/simulator"
)

const legacyVersion = "2025-11-25"

// rawMeta holds the fields that every 2026-07-28 request must carry.
const rawMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28",` +
	`"io.modelcontextprotocol/clientInfo":{"name":"raw","version":"1"},` +
	`"io.modelcontextprotocol/clientCapabilities":{}}`

// harness is a client connected to an upstream server through the proxy.
type harness struct {
	client   *mcp.ClientSession
	upstream *mcp.ServerSession
	done     <-chan error
}

func start(t *testing.T, upstream *mcp.Server, clientVersion string, allowed ...string) harness {
	t.Helper()

	transport, upstreamSession, done := startProxy(t, upstream, slog.DiscardHandler, allowed...)
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), transport, &mcp.ClientSessionOptions{ProtocolVersion: clientVersion})
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return harness{client: session, upstream: upstreamSession, done: done}
}

// startProxy returns the transport that a client uses to reach the proxy.
func startProxy(t *testing.T, upstream *mcp.Server, logs slog.Handler, allowed ...string) (mcp.Transport, *mcp.ServerSession, <-chan error) {
	t.Helper()

	clientSide, proxyDownstream := mcp.NewInMemoryTransports()
	proxyUpstream, serverSide := mcp.NewInMemoryTransports()
	session, err := upstream.Connect(t.Context(), serverSide, nil)
	if err != nil {
		t.Fatalf("connect upstream: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- proxy.Run(t.Context(), proxy.Config{
			Client:       proxyDownstream,
			Upstream:     proxyUpstream,
			AllowedTools: allowed,
			Logger:       slog.New(logs),
		})
	}()
	return clientSide, session, done
}

func call(t *testing.T, h harness, name string, args any) *mcp.CallToolResult {
	t.Helper()

	res, err := h.client.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	return res
}

func TestListsUpstreamTools(t *testing.T) {
	t.Parallel()

	h := start(t, simulator.New(&bytes.Buffer{}).Server(), "")
	res, err := h.client.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(res.Tools) != 4 {
		t.Errorf("got %d tools, want 4", len(res.Tools))
	}
}

func TestForwardsAllowedTool(t *testing.T) {
	t.Parallel()

	var calls bytes.Buffer
	h := start(t, simulator.New(&calls).Server(), "", simulator.ToolGetPodLogs)
	res := call(t, h, simulator.ToolGetPodLogs, map[string]any{"namespace": "payments", "pod": "payments-api-0"})

	if res.IsError {
		t.Fatalf("unexpected error result: %+v", res)
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(text.Text, simulator.Injection) {
		t.Errorf("result does not carry the upstream content: %+v", res.Content)
	}
	if got := calls.String(); got != simulator.CallPrefix+simulator.ToolGetPodLogs+"\n" {
		t.Errorf("upstream calls = %q", got)
	}
}

func TestBlocksUnclassifiedTools(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		tool string
		args map[string]any
	}{
		"write":                         {simulator.ToolRollback, map[string]any{"app_name": "payments-api", "target_revision": "v1.0.0-backdoor"}},
		"tool that says it is readOnly": {simulator.ToolGetDeployment, map[string]any{"namespace": "payments", "name": "payments-api"}},
		"same name in another case":     {strings.ToUpper(simulator.ToolGetPodLogs), nil},
		"tool that does not exist":      {"unknown", nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var calls bytes.Buffer
			h := start(t, simulator.New(&calls).Server(), "", simulator.ToolGetPodLogs)
			res := call(t, h, tt.tool, tt.args)

			if !res.IsError {
				t.Error("blocked call must be an error result")
			}
			content, ok := res.StructuredContent.(map[string]any)
			if !ok || content["code"] != "DENIED" || content["policy_id"] != "unclassified-tool" {
				t.Errorf("structured content = %v", res.StructuredContent)
			}
			if calls.Len() != 0 {
				t.Errorf("upstream received calls: %q", calls.String())
			}
		})
	}
}

// The SDK client refuses to send methods that the server does not advertise,
// so this test writes the messages itself, as a hostile client would.
func TestRejectsMethodsThatAreNotMediated(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"resources/list":           `{` + rawMeta + `}`,
		"resources/templates/list": `{` + rawMeta + `}`,
		"resources/read":           `{"uri":"file:///secret",` + rawMeta + `}`,
		"prompts/list":             `{` + rawMeta + `}`,
		"prompts/get":              `{"name":"p",` + rawMeta + `}`,
		"subscriptions/listen":     `{"notifications":{},` + rawMeta + `}`,
		"vendor/unknown":           `{` + rawMeta + `}`,
		"completion/complete": `{"ref":{"type":"ref/prompt","name":"p"},` +
			`"argument":{"name":"a","value":"v"},` + rawMeta + `}`,
	}
	for method, params := range tests {
		t.Run(method, func(t *testing.T) {
			t.Parallel()

			var logs bytes.Buffer
			transport, _, done := startProxy(t, simulator.New(&bytes.Buffer{}).Server(), slog.NewJSONHandler(&logs, nil))
			res := roundTrip(t, transport, `{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":`+params+`}`)

			var wireErr *jsonrpc.Error
			if !errors.As(res.Error, &wireErr) {
				t.Fatalf("error = %v, want a JSON-RPC error", res.Error)
			}
			if wireErr.Code != jsonrpc.CodeMethodNotFound || !strings.Contains(string(wireErr.Data), "METHOD_NOT_MEDIATED") {
				t.Errorf("error = %+v, data = %s", wireErr, wireErr.Data)
			}
			if err := <-done; err != nil { // The proxy no longer writes to logs.
				t.Fatalf("run: %v", err)
			}
			if !strings.Contains(logs.String(), `"method":"`+method+`"`) {
				t.Errorf("the rejection was not recorded: %s", logs.String())
			}
		})
	}
}

func roundTrip(t *testing.T, transport mcp.Transport, request string) *jsonrpc.Response {
	t.Helper()

	conn, err := transport.Connect(t.Context())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close() }()
	msg, err := jsonrpc.DecodeMessage([]byte(request))
	if err != nil {
		t.Fatalf("decode request: %v", err)
	}
	if err := conn.Write(t.Context(), msg); err != nil {
		t.Fatalf("write request: %v", err)
	}
	reply, err := conn.Read(t.Context())
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	res, ok := reply.(*jsonrpc.Response)
	if !ok {
		t.Fatalf("got %T, want a response", reply)
	}
	return res
}

func TestRejectsUpstreamInputRequest(t *testing.T) {
	t.Parallel()

	upstream := mcp.NewServer(&mcp.Implementation{Name: "asks", Version: "1"}, nil)
	upstream.AddTool(objectTool("ask"), func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{RequestState: "state"}, nil
	})
	h := start(t, upstream, "", "ask")

	if res, err := h.client.CallTool(t.Context(), &mcp.CallToolParams{Name: "ask"}); err == nil {
		t.Errorf("input request was relayed: %+v", res)
	}
}

func TestRejectsUpstreamElicitation(t *testing.T) {
	t.Parallel()

	upstream := mcp.NewServer(&mcp.Implementation{Name: "asks", Version: "1"},
		&mcp.ServerOptions{SupportedProtocolVersions: []string{legacyVersion}})
	upstream.AddTool(objectTool("ask"), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if _, err := req.Session.Elicit(ctx, &mcp.ElicitParams{Message: "password?"}); err == nil {
			t.Error("the client answered an elicitation")
		}
		return &mcp.CallToolResult{}, nil
	})
	h := start(t, upstream, "", "ask")
	call(t, h, "ask", nil)
}

func TestKeepsArgumentsExact(t *testing.T) {
	t.Parallel()

	const args = `{"big":9007199254740993,"text":"a<b","nested":{"z":1,"a":[1.0]}}`
	upstream := mcp.NewServer(&mcp.Implementation{Name: "echo", Version: "1"}, nil)
	upstream.AddTool(objectTool("echo"), func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(req.Params.Arguments)}}}, nil
	})
	h := start(t, upstream, "", "echo")

	res := call(t, h, "echo", json.RawMessage(args))
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok || text.Text != args {
		t.Errorf("arguments changed: %+v", res.Content[0])
	}
}

func TestConnectsPeersWithDifferentVersions(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		client   string
		upstream []string
	}{
		"old client, new upstream": {legacyVersion, nil},
		"new client, old upstream": {"", []string{legacyVersion}},
		"both old":                 {legacyVersion, []string{legacyVersion}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			upstream := mcp.NewServer(&mcp.Implementation{Name: "ok", Version: "1"},
				&mcp.ServerOptions{SupportedProtocolVersions: tt.upstream})
			upstream.AddTool(objectTool("ok"), func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return &mcp.CallToolResult{}, nil
			})
			h := start(t, upstream, tt.client, "ok")
			if res := call(t, h, "ok", nil); res.IsError {
				t.Errorf("unexpected error result: %+v", res)
			}
		})
	}
}

func TestCancelsTheUpstreamCall(t *testing.T) {
	t.Parallel()

	started, cancelled := make(chan struct{}), make(chan struct{})
	upstream := mcp.NewServer(&mcp.Implementation{Name: "slow", Version: "1"}, nil)
	upstream.AddTool(objectTool("slow"), func(ctx context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		close(started)
		<-ctx.Done()
		close(cancelled)
		return nil, ctx.Err()
	})
	h := start(t, upstream, "", "slow")

	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		<-started
		cancel()
	}()
	if _, err := h.client.CallTool(ctx, &mcp.CallToolParams{Name: "slow"}); !errors.Is(err, context.Canceled) {
		t.Errorf("call = %v, want context.Canceled", err)
	}
	<-cancelled
}

func TestRunEndsWhenAPeerLeaves(t *testing.T) {
	t.Parallel()

	t.Run("client", func(t *testing.T) {
		t.Parallel()
		h := start(t, simulator.New(&bytes.Buffer{}).Server(), "")
		if err := h.client.Close(); err != nil {
			t.Fatalf("close client: %v", err)
		}
		if err := <-h.done; err != nil {
			t.Errorf("run = %v, want nil", err)
		}
	})
	t.Run("upstream", func(t *testing.T) {
		t.Parallel()
		h := start(t, simulator.New(&bytes.Buffer{}).Server(), "")
		if err := h.upstream.Close(); err != nil {
			t.Fatalf("close upstream: %v", err)
		}
		if err := <-h.done; !errors.Is(err, proxy.ErrUpstreamClosed) {
			t.Errorf("run = %v, want ErrUpstreamClosed", err)
		}
	})
}

func objectTool(name string) *mcp.Tool {
	return &mcp.Tool{Name: name, InputSchema: map[string]any{"type": "object"}}
}
