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

package manifest

import (
	"os"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/stevezaluk-org/apathy-os/internal/manifest/env"
	"github.com/stevezaluk-org/apathy-os/internal/mount"
	"github.com/stevezaluk-org/apathy-os/internal/mount/overlay"
	"github.com/stevezaluk-org/apathy-os/internal/net"
)

// Manifest An abstraction of a manifest file
// TODO: Needs to support merging config files
type Manifest struct {
	// Mounts The `mounts` section of the manifest file
	Mounts []*mount.Mount `yaml:"mounts" json:"mounts"`

	// Envs EnvironmentVariables that should be created
	Envs []*env.EnvironmentVariable `yaml:"env" json:"env"`

	// Overlays Overlay mounts that should be created
	Overlays []*overlay.Overlay `yaml:"overlays" json:"overlays"`

	// NIC The network interfaces that should be configured
	NIC []*net.NetworkInterface `yaml:"network" json:"network"`
}

// Read Reads a manifest config file at the specified Unix path, unmarshalls it into Config, and returns a pointer to it
func Read(path string) (*Manifest, error) {
	if strings.HasPrefix(path, "~") {
		path = strings.Replace(path, "~", os.Getenv("HOME"), 1)
	}

	manifestFile := new(Manifest)
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(contents, manifestFile); err != nil {
		return nil, err
	}

	return manifestFile, err
}
