package factory

import (
	"fmt"

	"github.com/stevezaluk-org/apathy-os/internal/net"
)

// Factory Holds common dependencies that all commands need to interact with
type Factory struct {
	Client func() (*net.Client, error)
}

// New Initializes a new factory and returns a pointer to it
func New() *Factory {
	return &Factory{
		Client: func() (*net.Client, error) {
			ret, err := net.New()
			if err != nil {
				return nil, fmt.Errorf("error while initializing netlink client: %v", err)
			}

			return ret, nil
		},
	}
}
