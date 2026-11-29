package addr

import (
	"fmt"

	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Service Address service for interacting with address objects
type Service struct {
	conn *rtnl.Client[Addr]
}

// List Returns a slice of all addresses the kernel is aware of
func (service *Service) List() ([]*Addr, error) {
	addrs, err := service.conn.Dump(unix.RTM_GETADDR)
	if err != nil {
		return nil, fmt.Errorf("addr: Failed to list addresses: %v", err)
	}

	return addrs, nil
}

func NewAddrService() (*Service, error) {
	conn, err := rtnl.NewClient[Addr]()
	if err != nil {
		return nil, err
	}

	return &Service{
		conn: conn,
	}, nil
}
