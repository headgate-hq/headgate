// SPDX-License-Identifier: Apache-2.0

package process

import (
	"errors"
	"os"
	"os/exec"

	"golang.org/x/sys/windows"
)

const killedExitCode = 1

// tree is a job object. Processes that a member starts join the job.
type tree struct{ job windows.Handle }

func configure(*exec.Cmd) {}

// track cannot see a process that the server starts before this call, which
// runs right after the server starts.
func track(process *os.Process) (tree, error) {
	job, createErr := windows.CreateJobObject(nil, nil)
	var assignErr error
	handleErr := process.WithHandle(func(handle uintptr) {
		assignErr = windows.AssignProcessToJobObject(job, windows.Handle(handle))
	})
	return tree{job: job}, errors.Join(createErr, handleErr, assignErr)
}

func (t tree) kill() error {
	return errors.Join(windows.TerminateJobObject(t.job, killedExitCode), windows.CloseHandle(t.job))
}
