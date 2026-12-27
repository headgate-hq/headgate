// SPDX-License-Identifier: Apache-2.0

//go:build unix

package process

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// tree is a process group. Its ID is the ID of the first process.
type tree struct{ group int }

// configure puts the process in a group of its own, which its children join.
func configure(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func track(process *os.Process) (tree, error) {
	return tree{group: process.Pid}, nil
}

func (t tree) kill() error {
	err := syscall.Kill(-t.group, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil // Nothing was left running.
	}
	return err
}
