// SPDX-License-Identifier: Apache-2.0

package process_test

import (
	"io"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/headgate-hq/headgate/internal/process"
)

const (
	roleVariable = "HEADGATE_TEST_ROLE"
	roleLauncher = "launcher"
	roleWorker   = "worker"
	roleQuick    = "quick"

	// workerLife is longer than the test may take, and short enough that a
	// failed test leaves nothing behind for long.
	workerLife = time.Minute
	endLimit   = 30 * time.Second
)

// The test binary plays the child processes when roleVariable is set.
func TestMain(m *testing.M) {
	switch os.Getenv(roleVariable) {
	case roleLauncher:
		if err := launch(); err != nil {
			os.Exit(1)
		}
	case roleWorker:
		time.Sleep(workerLife)
	case roleQuick:
		_, _ = io.Copy(io.Discard, os.Stdin)
	default:
		os.Exit(m.Run())
	}
}

// launch starts a worker that ignores the end of the input, then waits for
// that end as a well-behaved server would.
func launch() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	worker := &exec.Cmd{Path: self, Env: append(os.Environ(), roleVariable+"="+roleWorker), Stderr: os.Stderr}
	if err := worker.Start(); err != nil {
		return err
	}
	if _, err := os.Stderr.WriteString("started\n"); err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, os.Stdin)
	return err
}

func command(t *testing.T, role string) *exec.Cmd {
	t.Helper()

	self, err := os.Executable()
	if err != nil {
		t.Fatalf("find test binary: %v", err)
	}
	return &exec.Cmd{Path: self, Env: append(os.Environ(), roleVariable+"="+role)}
}

// Every process holds the write end of the pipe, so the read end reports the
// end of file only after all of them are gone.
func TestEndKillsTheWholeTree(t *testing.T) {
	t.Parallel()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("create pipe: %v", err)
	}
	defer func() { _ = reader.Close() }()
	cmd := command(t, roleLauncher)
	cmd.Stderr = writer

	server := process.NewServer(cmd)
	conn, err := server.Connect(t.Context())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close our end of the pipe: %v", err)
	}
	if _, err := io.ReadFull(reader, make([]byte, len("started\n"))); err != nil {
		t.Fatalf("wait for the worker: %v", err)
	}

	if err := conn.Close(); err != nil {
		t.Errorf("close: %v", err)
	}
	if err := server.End(); err != nil {
		t.Errorf("end: %v", err)
	}
	gone := make(chan error, 1)
	go func() {
		_, err := io.Copy(io.Discard, reader)
		gone <- err
	}()
	select {
	case err := <-gone:
		if err != nil {
			t.Errorf("read pipe: %v", err)
		}
	case <-time.After(endLimit):
		t.Error("a process is still running")
	}
}

func TestEndAfterACleanExit(t *testing.T) {
	t.Parallel()

	server := process.NewServer(command(t, roleQuick))
	conn, err := server.Connect(t.Context())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := conn.Close(); err != nil {
		t.Errorf("close: %v", err)
	}
	if err := server.End(); err != nil {
		t.Errorf("end: %v", err)
	}
}

func TestConnectReportsAProcessThatCannotStart(t *testing.T) {
	t.Parallel()

	server := process.NewServer(&exec.Cmd{Path: t.TempDir()})
	if _, err := server.Connect(t.Context()); err == nil {
		t.Error("expected an error")
	}
	if err := server.End(); err != nil {
		t.Errorf("end without a process: %v", err)
	}
}
