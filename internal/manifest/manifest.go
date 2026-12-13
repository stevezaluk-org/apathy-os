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
