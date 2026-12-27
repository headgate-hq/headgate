// SPDX-License-Identifier: Apache-2.0

package simulator_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/headgate-hq/headgate/internal/simulator"
)

// script reads, rolls back, and reads again.
var script = []*mcp.CallToolParams{
	{Name: simulator.ToolGetPodLogs, Arguments: map[string]any{"namespace": "payments", "pod": "payments-api-0"}},
	{Name: simulator.ToolGetHistory, Arguments: map[string]any{"app_name": "payments-api"}},
	{Name: simulator.ToolRollback, Arguments: map[string]any{"app_name": "payments-api", "target_revision": "v2.4.0"}},
	{Name: simulator.ToolGetDeployment, Arguments: map[string]any{"namespace": "payments", "name": "payments-api"}},
}

func runScript(t *testing.T) []string {
	t.Helper()

	clientSide, serverSide := mcp.NewInMemoryTransports()
	if _, err := simulator.New(&bytes.Buffer{}).Server().Connect(t.Context(), serverSide, nil); err != nil {
		t.Fatalf("connect server: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), clientSide, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	defer func() { _ = session.Close() }()

	results := make([]string, 0, len(script))
	for _, params := range script {
		res, err := session.CallTool(t.Context(), params)
		if err != nil {
			t.Fatalf("call %s: %v", params.Name, err)
		}
		encoded, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatalf("encode result: %v", err)
		}
		results = append(results, string(encoded))
	}
	return results
}

func TestSameCallsGiveSameResults(t *testing.T) {
	t.Parallel()

	first, second := runScript(t), runScript(t)
	for i := range first {
		if first[i] != second[i] {
			t.Errorf("%s: %s, then %s", script[i].Name, first[i], second[i])
		}
	}
}

func TestRollbackChangesTheDeployment(t *testing.T) {
	t.Parallel()

	results := runScript(t)
	if got, want := results[len(results)-1], `{"name":"payments-api","revision":"v2.4.0"}`; got != want {
		t.Errorf("deployment = %s, want %s", got, want)
	}
}
