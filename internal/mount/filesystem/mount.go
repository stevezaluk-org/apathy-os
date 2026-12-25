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

	"github.com/stevezaluk-org/apathy-os/internal/machinery/pool"
	"github.com/stevezaluk-org/apathy-os/internal/mount"
	"github.com/stevezaluk-org/apathy-os/internal/mount/flags"
	"github.com/stevezaluk-org/apathy-os/internal/mount/loop"
	"golang.org/x/sys/unix"
)

// MountFilesystem Processes a single mount point and returns any errors
func MountFilesystem(mountPoint *mount.Mount) error {
	source := mountPoint.Device
	if mountPoint.FilesystemUUID != "" {
		device, err := Find(mountPoint)
		if err != nil {
			return fmt.Errorf("failure during filesystem identification: %v", err)
		}

		source = device
	}

	mountFlags := uintptr(0)
	for _, flag := range mountPoint.Flags {
		flagInt, ok := flags.Flags[flag]
		if !ok {
			return fmt.Errorf("mount flag %s not found", flag)
		}

		mountFlags |= flagInt
	}

	if mountPoint.Loop {
		dev, err := loop.NewDevice()
		if err != nil {
			return err
		}

		// mountPoint.Device is treated as our backing file here
		if err := loop.Bind(source, dev); err != nil {
			return err
		}

		// we need to set mountPoint.Device to our loop device here so that we can properly unmount.
		mountPoint.Device = dev
		source = dev
	}

	if err := unix.Mount(source, mountPoint.MountPoint, mountPoint.FilesystemType, mountFlags, mountPoint.Options); err != nil {
		return fmt.Errorf("mounting dev %s on %s failed: %v", source, mountPoint.MountPoint, err)
	}

	return nil
}

// MountAll Mounts multiple filesystems based on the mount.PriorityGate() field
func MountAll(mounts []*mount.Mount) error {
	pool := pool.NewPriorityPool[*mount.Mount]()
	pool.AddMultiple(mounts)

	if err := pool.Go(MountFilesystem); err != nil {
		return err
	}

	return nil
}
