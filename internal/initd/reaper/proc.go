// MIT License
//
// Copyright (c) 2026 Steven A. Zaluk
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package reaper

import (
	"time"

	"golang.org/x/sys/unix"
)

// ReapedProcess Represents the exit status of a reaped process. Parsed from unix.WaitStatus
type ReapedProcess struct {
	// Pid The PID of the process that was reaped
	Pid int

	// ExitCode The exit code of the process, if the process exited normally
	ExitCode int

	// Signaled True if the process was sent a signal and did not exit normally
	Signaled bool

	// Signal If the process was signaled, store the signal that it was sent
	Signal unix.Signal

	// Age The age of this reaped process entry
	Age time.Time
}

// newReapedProcess Handles parsing the returned status code of the reaped process and returns a pointer to ReapedProces
func newReapedProcess(pid int, status *unix.WaitStatus) *ReapedProcess {
	if status == nil {
		return nil
	}

	ret := new(ReapedProcess)
	ret.Pid = pid
	ret.Age = time.Now()

	if status.Signaled() {
		ret.Signaled = true
		ret.Signal = status.Signal()
	}

	if status.Exited() {
		ret.ExitCode = status.ExitStatus()
	}

	// Not checking for status.Stopped() or status.Continued() here as we don't request them from the kernel

	return ret
}
