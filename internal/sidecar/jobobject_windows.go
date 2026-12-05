//go:build windows

package sidecar

import (
	"fmt"
	"io"
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

// assignProcessToJob assigns a process to a Job Object. Tests replace it to
// simulate a failed assignment.
var assignProcessToJob = windows.AssignProcessToJobObject

// jobObject owns a Job Object handle. The job kills every process in it when
// its last handle closes (JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE), so closing it
// stops the sidecar and any grandchild the sidecar started.
type jobObject struct {
	handle windows.Handle
}

func (j *jobObject) Close() error {
	if err := windows.CloseHandle(j.handle); err != nil {
		return fmt.Errorf("close the sidecar Job Object: %w", err)
	}
	return nil
}

// attachJob puts the started sidecar in a new kill-on-close Job Object. Children
// that the sidecar starts afterwards join the job automatically.
//
// The process runs before it is assigned, so a grandchild started in that short
// window would stay outside the job. The Python sidecar starts no process while
// it imports its models, which takes far longer than the assignment, so the race
// is accepted rather than starting the process suspended.
//
// On failure the caller falls back to killing the direct child.
func attachJob(cmd *exec.Cmd) (io.Closer, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("create a Job Object for the sidecar: %w", err)
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	if _, err := windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		_ = windows.CloseHandle(job)
		return nil, fmt.Errorf("set kill-on-close on the sidecar Job Object: %w", err)
	}
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err != nil {
		_ = windows.CloseHandle(job)
		return nil, fmt.Errorf("open the sidecar process for its Job Object: %w", err)
	}
	defer func() { _ = windows.CloseHandle(process) }()
	if err := assignProcessToJob(job, process); err != nil {
		_ = windows.CloseHandle(job)
		return nil, fmt.Errorf("assign the sidecar to its Job Object: %w", err)
	}
	return &jobObject{handle: job}, nil
}
