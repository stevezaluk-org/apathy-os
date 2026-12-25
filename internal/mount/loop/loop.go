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

package loop

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

const (
	// loopControlPath The absolute path to the loop-control character file
	loopControlPath = "/dev/loop-control"
)

// NewDevice Identifies the first free loop device and returns an absolute path to it. `/dev` must be mounted before
// this function can be used
func NewDevice() (string, error) {
	if _, err := os.Stat(loopControlPath); os.IsNotExist(err) {
		return "", fmt.Errorf("loop control device %s does not exist", loopControlPath)
	}

	loopControlDevice, err := os.OpenFile(loopControlPath, os.O_RDONLY, 0)
	if err != nil {
		return "", fmt.Errorf("failed to open loop control device: %v", err)
	}
	defer loopControlDevice.Close()

	nr, err := unix.IoctlRetInt(int(loopControlDevice.Fd()), unix.LOOP_CTL_GET_FREE)
	if err != nil {
		return "", fmt.Errorf("failed to get free loop device index: %v", err)
	}

	return fmt.Sprintf("/dev/loop%d", nr), nil
}

// Bind Binds a backing file to a valid loop device and returns any errors that arise from the operation
func Bind(source string, loop string) error {
	if !strings.HasPrefix(loop, "/dev/loop") {
		return fmt.Errorf("loop device %s is not valid", loop)
	}

	loopDevice, err := os.OpenFile(loop, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("failed to open loop device: %v", err)
	}
	defer loopDevice.Close()

	backingFile, err := os.OpenFile(source, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("failed to open backing file for loop dev mount: %v", err)
	}
	defer backingFile.Close()

	if err := unix.IoctlSetInt(int(loopDevice.Fd()), unix.LOOP_SET_FD, int(backingFile.Fd())); err != nil {
		return fmt.Errorf("failed to bind loop device: %v", err)
	}

	return nil
}
