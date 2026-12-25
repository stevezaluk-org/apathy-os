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
	"github.com/stevezaluk-org/apathy-os/internal/machinery/pool"
	"github.com/stevezaluk-org/apathy-os/internal/mount"
	"golang.org/x/sys/unix"
)

// UnmountFilesystem Unmounts a given filesystem. If `remount == true`, the filesystem is remounted as read-only
func UnmountFilesystem(mount *mount.Mount) error {
	if err := unix.Unmount(mount.MountPoint, unix.MNT_DETACH); err != nil {
		return err
	}

	return nil
}

// UnmountAll Unmounts a given slice of filesystem mounts. If `remount == true` filesystems are remounted as read-only.
// Filesystems are remounted in priority order
func UnmountAll(mounts []*mount.Mount, remount bool) error {
	defer unix.Sync()

	umount := func(mountPoint *mount.Mount) error {
		if remount == true {
			// The original set of flags that this mountPoint was set with are ignored here
			// and the filesystem is effectively frozen
			mountPoint.Flags = []string{"ro", "remount", "noexec", "noatime"}

			if err := MountFilesystem(mountPoint); err != nil {
				return err
			}

			return nil
		}

		if err := UnmountFilesystem(mountPoint); err != nil {
			return err
		}

		return nil
	}

	pool := pool.NewPriorityPool[*mount.Mount]()
	pool.AddMultiple(mounts)

	if err := pool.Go(umount); err != nil {
		return err
	}

	return nil
}
