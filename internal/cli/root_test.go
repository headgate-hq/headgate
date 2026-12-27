// SPDX-License-Identifier: Apache-2.0

package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/headgate-hq/headgate/internal/cli"
)

func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()

	var out bytes.Buffer
	cmd := cli.NewRootCommand()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(t.Context())
	return out.String(), err
}

func TestRootPrintsHelp(t *testing.T) {
	t.Parallel()

	out, err := execute(t)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(out, "headgate") {
		t.Errorf("help output does not name the command: %q", out)
	}
}

func TestRootPrintsVersion(t *testing.T) {
	t.Parallel()

	out, err := execute(t, "--version")
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.HasPrefix(out, "headgate version ") {
		t.Errorf("unexpected version output: %q", out)
	}
}

func TestRootRejectsUnknownCommand(t *testing.T) {
	t.Parallel()

	if _, err := execute(t, "does-not-exist"); err == nil {
		t.Error("expected an error for an unknown command")
	}
}
