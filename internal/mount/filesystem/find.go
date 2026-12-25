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

package filesystem

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/stevezaluk-org/apathy-os/internal/mount"
)

// Find Identifies a device path (under /dev) from a filesystem UUID and returns it. Thin wrapper around
// the `findfs` command. `findfs` must be present under $PATH. Should be deprecated in the future for a better way of
// determining a device path through a filesystem UUID.
func Find(mount *mount.Mount) (string, error) {
	if mount.FilesystemUUID == "" {
		return mount.Device, nil
	}

	path, err := exec.LookPath("findfs")
	if err != nil {
		return "", fmt.Errorf("failed to find findfs on $PATH: %v", err)
	}

	device, err := exec.Command(path, "UUID="+mount.FilesystemUUID).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed execute findfs: %v", err)
	}

	return strings.TrimSpace(string(device)), nil
}
