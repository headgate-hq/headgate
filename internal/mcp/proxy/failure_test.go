// SPDX-License-Identifier: Apache-2.0

package proxy_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/headgate-hq/headgate/internal/mcp/proxy"
	"github.com/headgate-hq/headgate/internal/simulator"
)

var errBroken = errors.New("broken")

// brokenTransport never connects.
type brokenTransport struct{}

func (brokenTransport) Connect(context.Context) (mcp.Connection, error) { return nil, errBroken }

// failingClose connects, and reports an error when it closes.
type failingClose struct{ mcp.Transport }

func (f failingClose) Connect(ctx context.Context) (mcp.Connection, error) {
	conn, err := f.Transport.Connect(ctx)
	return failingCloseConnection{conn}, err
}

type failingCloseConnection struct{ mcp.Connection }

func (c failingCloseConnection) Close() error { return errors.Join(c.Connection.Close(), errBroken) }

// failingWriter is a client that stopped listening.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errBroken }
func (failingWriter) Close() error              { return nil }

// upstreamTransport returns a connection to a running simulator.
func upstreamTransport(t *testing.T) mcp.Transport {
	t.Helper()

	proxySide, serverSide := mcp.NewInMemoryTransports()
	if _, err := simulator.New(&bytes.Buffer{}).Server().Connect(t.Context(), serverSide, nil); err != nil {
		t.Fatalf("connect upstream: %v", err)
	}
	return proxySide
}

func input(lines string) io.ReadCloser { return io.NopCloser(strings.NewReader(lines)) }

func TestRunReportsBrokenTransports(t *testing.T) {
	t.Parallel()

	client := &mcp.IOTransport{Reader: input(""), Writer: discard{io.Discard}}
	tests := map[string]proxy.Config{
		"upstream does not connect": {Client: client, Upstream: brokenTransport{}},
		"client does not connect":   {Client: brokenTransport{}, Upstream: upstreamTransport(t)},
		"upstream does not close":   {Client: client, Upstream: failingClose{upstreamTransport(t)}},
	}
	for name, cfg := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cfg.Logger = slog.New(slog.DiscardHandler)
			if err := proxy.Run(t.Context(), cfg); !errors.Is(err, errBroken) {
				t.Errorf("run = %v, want the transport error", err)
			}
		})
	}
}

func TestRunEndsWhenTheClientCannotReadARejection(t *testing.T) {
	t.Parallel()

	stdin, writer := io.Pipe()
	defer func() { _ = writer.Close() }()
	go func() { _, _ = io.WriteString(writer, `{"jsonrpc":"2.0","id":1,"method":"vendor/unknown"}`+"\n") }()

	err := proxy.Run(t.Context(), proxy.Config{
		Client:   &mcp.IOTransport{Reader: stdin, Writer: failingWriter{}},
		Upstream: upstreamTransport(t),
		Logger:   slog.New(slog.DiscardHandler),
	})
	if err == nil {
		t.Error("expected an error")
	}
}

// A rejected notification gets no answer, and the connection stays usable.
func TestDropsNotificationsThatAreNotMediated(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	stdin, writer := io.Pipe()
	replies, stdout := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- proxy.Run(t.Context(), proxy.Config{
			Client:   &mcp.IOTransport{Reader: stdin, Writer: stdout},
			Upstream: upstreamTransport(t),
			Logger:   slog.New(slog.NewJSONHandler(&logs, nil)),
		})
	}()
	go func() {
		_, _ = io.WriteString(writer, `{"jsonrpc":"2.0","method":"notifications/roots/list_changed"}`+"\n"+
			`{"jsonrpc":"2.0","id":7,"method":"tools/list","params":{`+rawMeta+`}}`+"\n")
	}()

	reply := make([]byte, 64)
	if _, err := io.ReadFull(replies, reply); err != nil {
		t.Fatalf("read reply: %v", err)
	}
	if !strings.Contains(string(reply), `"id":7`) {
		t.Errorf("the first reply is not for the request: %s", reply)
	}
	go func() { _, _ = io.Copy(io.Discard, replies) }()
	_ = writer.Close()
	if err := <-done; err != nil {
		t.Errorf("run: %v", err)
	}
	if !strings.Contains(logs.String(), "notifications/roots/list_changed") {
		t.Error("the dropped notification was not recorded")
	}
}

func TestForwardsACallWithoutArguments(t *testing.T) {
	t.Parallel()

	upstream := mcp.NewServer(&mcp.Implementation{Name: "ok", Version: "1"}, nil)
	upstream.AddTool(objectTool("ok"), func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{}, nil
	})
	transport, _, _ := startProxy(t, upstream, slog.DiscardHandler, "ok")
	res := roundTrip(t, transport, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ok",`+rawMeta+`}}`)
	if res.Error != nil {
		t.Errorf("call: %v", res.Error)
	}
}
