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

package overlay

import (
	"fmt"
	"os"

	"github.com/stevezaluk-org/apathy-os/internal/machinery/pool"
	"golang.org/x/sys/unix"
)

const (
	// tmpPrefix Directory prefix used when Overlay.UpperDir or Overlay.WorkDir == ""
	tmpPrefix = "/tmp/overlay"
)

type Overlay struct {
	// UpperDir The upper directory of the overlayfs
	UpperDir string `yaml:"upperdir" json:"upperdir"`

	// LowerDir The lower directory of the overlayfs. Usually the mount point itself
	LowerDir string `yaml:"lowerdir" json:"lowerdir"`

	// WorkDir A writable working directory for staged writes to be performed in.
	WorkDir string `yaml:"workdir" json:"workdir"`

	// Merged The merged directory of the overlayfs
	Merged string `yaml:"merged" json:"merged"`

	// Priority Controls the order in which overlays are processed. See docs
	Priority int `yaml:"priority" json:"priority"`
}

// PriorityGate Returns the priority of the overlay as defined in the manifest file
func (overlay *Overlay) PriorityGate() int {
	return overlay.Priority
}

// Mount Mounts the overlay filesystem. If upperdir and workdir are omitted, then subdirectories under /tmp are used
// instead. This effectively makes the mount read-only with changes being wiped when /tmp is unmounted
func Mount(overlay *Overlay) error {
	if overlay.UpperDir == "" {
		upper := "/tmp/overlay/upperdir" + overlay.Merged

		if err := os.MkdirAll(upper, 0600); err != nil {
			return err
		}

		overlay.UpperDir = upper
	}

	if overlay.WorkDir == "" {
		work := "/tmp/overlay/workdir" + overlay.Merged
		if err := os.MkdirAll(work, 0600); err != nil {
			return err
		}

		overlay.WorkDir = work
	}

	opts := fmt.Sprintf("lowerdir=%s,upperdir=%s,workdir=%s",
		overlay.LowerDir, overlay.UpperDir, overlay.WorkDir)

	// source and fstype here are always overlay since we are laying this ontop of an existing mount
	if err := unix.Mount("overlay", overlay.Merged, "overlay", 0, opts); err != nil {
		return fmt.Errorf("mounting overlay %s on %s failed: %v", overlay.Merged, overlay.LowerDir, err)
	}

	return nil
}

// MountAll Mounts a list of overlays in priority order
func MountAll(overlay []*Overlay) error {
	pool := pool.NewPriorityPool[*Overlay]()
	pool.AddMultiple(overlay)
	if err := pool.Go(Mount); err != nil {
		return err
	}

	return nil
}
