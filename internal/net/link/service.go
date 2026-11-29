package link

import (
	"fmt"

	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Service Link service for interacting with network interfaces on the machine
type Service struct {
	conn *rtnl.Client[Link]
}

// List Return a list of all network interfaces found on the machine
//
// TODO: Missing index on this
func (service *Service) List() ([]*Link, error) {
	links, err := service.conn.Dump(unix.RTM_GETLINK)
	if err != nil {
		return nil, fmt.Errorf("link: Failed to list links: %v", err)
	}

	return links, nil
}

// NewLinkService Initializes a new Link service and returns a pointer to it
func NewLinkService() (*Service, error) {
	conn, err := rtnl.NewClient[Link]()
	if err != nil {
		return nil, err
	}

	return &Service{
		conn: conn,
	}, nil
}
