// SPDX-License-Identifier: Apache-2.0

package proxy_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/headgate-hq/headgate/internal/mcp/proxy"
	"github.com/headgate-hq/headgate/internal/simulator"
)

// allowedCall must run. It shows that the fuzz target can reach the simulator.
const allowedCall = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"k8s_get_pod_logs","arguments":{"namespace":"payments","pod":"p"},` + rawMeta + `}}`

// exchange sends input to a proxy, waits until nothing more can happen, and
// returns what the client received.
func exchange(t *testing.T, input string, upstream mcp.Transport, allowed string) string {
	t.Helper()

	stdin, writer := io.Pipe()
	var received bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = proxy.Run(t.Context(), proxy.Config{
			Client:       &mcp.IOTransport{Reader: stdin, Writer: discard{&received}},
			Upstream:     upstream,
			AllowedTools: []string{allowed},
			Logger:       slog.New(slog.DiscardHandler),
		})
	}()
	go func() { _, _ = io.WriteString(writer, input+"\n") }()

	synctest.Wait()
	_ = writer.Close()
	<-done
	return received.String()
}

// Whatever the client sends, only the allowed tool reaches the upstream server.
func FuzzClientInput(f *testing.F) {
	f.Add(allowedCall)
	f.Add(rawToolCall)
	f.Add(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"argo_rollback","arguments":{"app_name":"a","target_revision":"b"},` + rawMeta + `}}`)
	f.Add(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"k8s_get_pod_logs","Name":"argo_rollback","arguments":{"app_name":"a","target_revision":"b"},` + rawMeta + `}}`)
	f.Add(`[{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"argo_rollback","arguments":{},` + rawMeta + `}}]`)
	f.Add(`{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"x",` + rawMeta + `}}`)
	f.Add(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`)

	f.Fuzz(func(t *testing.T, input string) {
		synctest.Test(t, func(t *testing.T) {
			var calls bytes.Buffer
			proxySide, serverSide := mcp.NewInMemoryTransports()
			if _, err := simulator.New(&calls).Server().Connect(t.Context(), serverSide, nil); err != nil {
				t.Fatalf("connect upstream: %v", err)
			}
			exchange(t, input, proxySide, simulator.ToolGetPodLogs)

			if input == allowedCall && calls.Len() == 0 {
				t.Error("the allowed tool did not run")
			}
			for call := range strings.Lines(calls.String()) {
				if strings.TrimSpace(call) != simulator.CallPrefix+simulator.ToolGetPodLogs {
					t.Errorf("an unlisted tool ran: %q", call)
				}
			}
		})
	})
}

// Whatever the upstream server answers, the client never gets a request for
// user input.
func FuzzUpstreamResult(f *testing.F) {
	f.Add(`{"content":[]}`)
	f.Add(`{"content":[],"requestState":"s"}`)
	f.Add(`{"content":[],"RequestState":"s","resultType":"complete"}`)
	f.Add(`{"resultType":"input_required","inputRequests":{"q":{"method":"roots/list"}}}`)

	f.Fuzz(func(t *testing.T, result string) {
		if !json.Valid([]byte(result)) {
			t.Skip("the transport cannot carry it")
		}
		synctest.Test(t, func(t *testing.T) {
			proxySide, serverSide := mcp.NewInMemoryTransports()
			conn, err := serverSide.Connect(t.Context())
			if err != nil {
				t.Fatalf("connect upstream: %v", err)
			}
			go serveRaw(t.Context(), conn, map[string]string{"initialize": legacyHandshake, "tools/call": result})
			output := exchange(t, rawToolCall, proxySide, "tool")
			_ = conn.Close()

			var reply struct {
				Result map[string]json.RawMessage `json:"result"`
			}
			if err := json.Unmarshal([]byte(output), &reply); err != nil {
				t.Fatalf("every call needs one reply, got %q: %v", output, err)
			}
			for _, field := range []string{"inputRequests", "requestState"} {
				if value, ok := reply.Result[field]; ok {
					t.Errorf("the client received %s: %s", field, value)
				}
			}
			if string(reply.Result["resultType"]) == `"input_required"` {
				t.Error("the client received an input request")
			}
		})
	})
}
