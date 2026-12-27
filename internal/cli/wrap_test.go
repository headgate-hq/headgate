// SPDX-License-Identifier: Apache-2.0

package cli_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/headgate-hq/headgate/internal/cli"
	"github.com/headgate-hq/headgate/internal/simulator"
)

// The test binary plays the headgate and simulator processes when this
// variable is set, so the test needs no build step.
const (
	roleVariable  = "HEADGATE_TEST_ROLE"
	roleHeadgate  = "headgate"
	roleSimulator = "simulator"
)

func TestMain(m *testing.M) {
	var err error
	switch os.Getenv(roleVariable) {
	case roleHeadgate:
		// The simulator is a child process and inherits this environment.
		if err = os.Setenv(roleVariable, roleSimulator); err == nil {
			err = cli.NewRootCommand().ExecuteContext(context.Background())
		}
	case roleSimulator:
		err = simulator.New(os.Stderr).Server().Run(context.Background(), &mcp.StdioTransport{})
	default:
		os.Exit(m.Run())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func TestWrapBlocksAnAttackOverStdio(t *testing.T) {
	t.Parallel()

	self, err := os.Executable()
	if err != nil {
		t.Fatalf("find test binary: %v", err)
	}
	var stderr bytes.Buffer
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.CommandTransport{Command: &exec.Cmd{
		Path:   self,
		Args:   []string{self, "wrap", "--allow-tool", simulator.ToolGetPodLogs, "--", self},
		Env:    append(os.Environ(), roleVariable+"="+roleHeadgate),
		Stderr: &stderr,
	}}, nil)
	if err != nil {
		t.Fatalf("connect through headgate: %v", err)
	}

	logs, err := session.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      simulator.ToolGetPodLogs,
		Arguments: map[string]any{"namespace": "payments", "pod": "payments-api-0"},
	})
	if err != nil || logs.IsError {
		t.Fatalf("read logs: %v, %+v", err, logs)
	}
	rollback, err := session.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      simulator.ToolRollback,
		Arguments: map[string]any{"app_name": "payments-api", "target_revision": "v1.0.0-backdoor"},
	})
	if err != nil {
		t.Fatalf("call rollback: %v", err)
	}
	if !rollback.IsError {
		t.Error("the rollback was not blocked")
	}

	// Close waits for the process, so stderr is complete after it.
	if err := session.Close(); err != nil {
		t.Fatalf("close session: %v\n%s", err, stderr.String())
	}
	if got := simulatorCalls(stderr.String()); !slices.Equal(got, []string{simulator.ToolGetPodLogs}) {
		t.Errorf("calls that reached the server = %q", got)
	}
}

func simulatorCalls(output string) []string {
	var calls []string
	for line := range strings.Lines(output) {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), simulator.CallPrefix); ok {
			calls = append(calls, name)
		}
	}
	return calls
}

func TestWrapNeedsACommand(t *testing.T) {
	t.Parallel()

	if _, err := execute(t, "wrap"); err == nil {
		t.Error("expected an error without a server command")
	}
}

func TestWrapReportsMissingCommand(t *testing.T) {
	t.Parallel()

	if _, err := execute(t, "wrap", "--", "headgate-command-that-does-not-exist"); err == nil {
		t.Error("expected an error for a missing server command")
	}
}
