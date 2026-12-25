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

package mount

import "github.com/stevezaluk-org/apathy-os/internal/mount/overlay"

type Mount struct {
	// Device Mount based on an absolute path to a Unix block device. Ex: /dev/sda
	Device string `yaml:"device" json:"device"`

	// FilesystemUUID Mount based on a filesystem UUID. Values over MountPoint.Device
	FilesystemUUID string `yaml:"filesystemUUID" json:"filesystemUUID"`

	// FilesystemType The filesystem type of the mount. Passed right to unix.Mount
	FilesystemType string `yaml:"filesystemType" json:"filesystemType"`

	// MountPoint Where the filesystem should be mounted
	MountPoint string `yaml:"mountPoint" json:"mountPoint"`

	// Flags A list of mount flags to apply to the mount point
	Flags []string `yaml:"flags" json:"flags"`

	// Options A mount options string passed directly to unix.Mount
	Options string `yaml:"options" json:"options"`

	// Loop If set to true, mount.Device is treated as a backing file and is bound to a free loop device before mounting
	Loop bool `yaml:"loop" json:"loop"`

	// Overlay Defines an overlayfs you want to lay on top of this mountpoint
	Overlay *overlay.Overlay `yaml:"overlay" json:"overlay"`

	// Priority Controls the order in which mount points are processed. See docs
	Priority int `yaml:"priority" json:"priority"`
}

// PriorityGate Returns the priority gate for a given task
func (mount *Mount) PriorityGate() int {
	return mount.Priority
}
