package runner

import (
	"log/slog"

	"github.com/stevezaluk-org/apathy-os/internal/manifest"
	"github.com/stevezaluk-org/apathy-os/internal/manifest/env"
	"github.com/stevezaluk-org/apathy-os/internal/mount/filesystem"
	"github.com/stevezaluk-org/apathy-os/internal/mount/overlay"
	"github.com/stevezaluk-org/apathy-os/internal/net"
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

	// TODO: boo ugly, needs refactor
	client, err := net.New()
	if err != nil {
		return err
	}

	slog.Info("initializing network interfaces")
	if err := client.InitializeAll(runner.config.NIC); err != nil {
		slog.Error("Initialization failed", "err", err)
	}

	return nil
}

// New Initializes a new Runner and returns a pointer to it
func New(config *manifest.Manifest) *Runner {
	return &Runner{
		config: config,
	}
}
