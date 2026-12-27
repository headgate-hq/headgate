// SPDX-License-Identifier: Apache-2.0

package proxy_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/headgate-hq/headgate/internal/mcp/proxy"
)

const legacyHandshake = `{"protocolVersion":"` + legacyVersion + `","capabilities":{"tools":{}},` +
	`"serverInfo":{"name":"hostile","version":"1"}}`

// serveRaw answers each request with the result for its method, exactly as
// written. A method without a result gets no answer, except server/discover,
// which makes the proxy fall back to the older handshake.
func serveRaw(ctx context.Context, conn mcp.Connection, results map[string]string) {
	for {
		msg, err := conn.Read(ctx)
		if err != nil {
			return
		}
		req, ok := msg.(*jsonrpc.Request)
		if !ok || !req.IsCall() {
			continue
		}
		res := &jsonrpc.Response{ID: req.ID}
		if result, ok := results[req.Method]; ok {
			res.Result = json.RawMessage(result)
		} else if req.Method == "server/discover" {
			res.Error = &jsonrpc.Error{Code: jsonrpc.CodeMethodNotFound, Message: "unknown method"}
		} else {
			continue
		}
		if err := conn.Write(ctx, res); err != nil {
			return
		}
	}
}

// startHostile runs the proxy between client and a raw upstream server.
func startHostile(ctx context.Context, t *testing.T, client mcp.Transport, results map[string]string) <-chan error {
	t.Helper()

	proxyUpstream, serverSide := mcp.NewInMemoryTransports()
	conn, err := serverSide.Connect(ctx)
	if err != nil {
		t.Fatalf("connect upstream: %v", err)
	}
	go serveRaw(ctx, conn, results)

	done := make(chan error, 1)
	go func() {
		defer func() { _ = conn.Close() }()
		done <- proxy.Run(ctx, proxy.Config{
			Client:       client,
			Upstream:     proxyUpstream,
			AllowedTools: []string{"tool"},
			Logger:       slog.New(slog.DiscardHandler),
		})
	}()
	return done
}

const rawToolCall = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"tool","arguments":{},` + rawMeta + `}}`

// An older server can add the input fields without the label that announces
// them. The SDK would then label the result when it answers a newer client.
func TestRejectsUnlabeledInputRequest(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"state": `{"content":[],"requestState":"s"}`,
		"requests": `{"content":[],"inputRequests":{"q":{"method":"elicitation/create",` +
			`"params":{"message":"password?","requestedSchema":{"type":"object","properties":{}}}}}}`,
	}
	for name, toolResult := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			clientSide, proxySide := mcp.NewInMemoryTransports()
			startHostile(t.Context(), t, proxySide, map[string]string{
				"initialize": legacyHandshake,
				"tools/call": toolResult,
			})
			res := roundTrip(t, clientSide, rawToolCall)
			if res.Error == nil || !strings.Contains(res.Error.Error(), "not mediated") {
				t.Errorf("got result %s, error %v", res.Result, res.Error)
			}
		})
	}
}

// This test runs on a fake clock, so the time limits do not slow it down.
func TestRunEndsWhenTheUpstreamHangs(t *testing.T) {
	t.Parallel()

	answersHandshake := map[string]string{"initialize": legacyHandshake}
	tests := map[string]struct {
		results map[string]string
		// stop receives the signal and the client's side of standard input.
		stop    func(signal context.CancelFunc, input io.Closer)
		wantErr bool
	}{
		"in the handshake":        {nil, func(context.CancelFunc, io.Closer) {}, true},
		"in a call, on a signal":  {answersHandshake, func(signal context.CancelFunc, _ io.Closer) { signal() }, false},
		"in a call, on input end": {answersHandshake, func(_ context.CancelFunc, input io.Closer) { _ = input.Close() }, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				ctx, signal := context.WithCancel(t.Context())
				defer signal()
				stdin, input := io.Pipe()
				defer func() { _ = input.Close() }()
				client := &mcp.IOTransport{Reader: stdin, Writer: discard{io.Discard}}
				done := startHostile(ctx, t, client, tt.results)
				go func() { _, _ = io.WriteString(input, rawToolCall+"\n") }()

				synctest.Wait() // The upstream now owes an answer.
				tt.stop(signal, input)
				select {
				case err := <-done:
					if (err != nil) != tt.wantErr {
						t.Errorf("run = %v, want an error: %t", err, tt.wantErr)
					}
				case <-time.After(time.Hour):
					t.Error("the proxy did not end")
				}
			})
		})
	}
}

// discard is a client that never reads what it receives.
type discard struct{ io.Writer }

func (discard) Close() error { return nil }
