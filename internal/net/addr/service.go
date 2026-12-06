package addr

import (
	"fmt"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Service Address service for interacting with address objects
type Service struct {
	conn *rtnl.Client
}

// List Returns a slice of all addresses the kernel is aware of
func (service *Service) List() ([]*Addr, error) {
	messages, err := service.conn.Execute(unix.RTM_GETADDR, netlink.Acknowledge|netlink.Request|netlink.Dump, make([]byte, unix.SizeofIfAddrmsg))
	if err != nil {
		return nil, fmt.Errorf("addr: Failed to send netlink message: %v", err)
	}

	addrs := make([]*Addr, 0)
	for _, msg := range messages {
		addr := new(Addr)

		if err := addr.Unmarshal(msg); err != nil {
			return nil, fmt.Errorf("addr: Failed to unmarshal addr: %v", err)
		}

		addrs = append(addrs, addr)
	}

	return addrs, nil
}

func NewAddrService() (*Service, error) {
	conn, err := rtnl.NewClient()
	if err != nil {
		return nil, fmt.Errorf("addr: Failed to initialize network socket: %v", err)
	}

	return &Service{
		conn: conn,
	}, nil
}
