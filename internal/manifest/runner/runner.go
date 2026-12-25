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

package runner

import (
	"log/slog"

	"github.com/stevezaluk-org/apathy-os/internal/manifest"
	"github.com/stevezaluk-org/apathy-os/internal/manifest/env"
	"github.com/stevezaluk-org/apathy-os/internal/mount/filesystem"
	"github.com/stevezaluk-org/apathy-os/internal/mount/overlay"
)

// Runner Handles actually processing a config file and executing its required steps
type Runner struct {
	// config Caller passed config.Config struct.
	config *manifest.Manifest
}

// Go Start the runner and process the manifest config
func (runner *Runner) Go() error {
	slog.Info("starting system configuration",
		"env_count", len(runner.config.Envs),
		"fs_count", len(runner.config.Mounts),
		"overlay_count", len(runner.config.Overlays),
		"nic_count", len(runner.config.NIC),
	)

	slog.Info("starting environment variables")
	if err := env.SetAll(runner.config.Envs); err != nil {
		return err
	}

	slog.Info("mounting filesystems")
	if err := filesystem.MountAll(runner.config.Mounts); err != nil {
		return err
	}

	slog.Info("mounting overlays")
	if err := overlay.MountAll(runner.config.Overlays); err != nil {
		return err
	}

	return nil
}

// New Initializes a new Runner and returns a pointer to it
func New(config *manifest.Manifest) *Runner {
	return &Runner{
		config: config,
	}
}
