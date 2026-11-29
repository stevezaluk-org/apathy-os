package addr

import (
	"fmt"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Service Address service for interacting with address objects
type Service struct {
	sock *netlink.Conn
}

// List Returns a slice of all addresses the kernel is aware of
func (service *Service) List() ([]*Addr, error) {
	messages, err := service.sock.Execute(
		netlink.Message{
			Header: netlink.Header{
				Type:  unix.RTM_GETADDR,
				Flags: netlink.Dump | netlink.Acknowledge | netlink.Request,
			},
			Data: make([]byte, unix.SizeofNlMsghdr),
		},
	)
	if err != nil {
		return nil, err
	}

	ret := make([]*Addr, 0)
	for _, msg := range messages {
		addr := new(Addr)
		if err := rtnl.UnmarshalAttributes(msg, addr, unix.SizeofIfAddrmsg); err != nil {
			return nil, err
		}

		// Always skip addrs with no name (we only care about addresses associated with a link)
		if addr.Name == "" {
			continue
		}

		ret = append(ret, addr)
	}

	return ret, nil
}

func NewAddrService() (*Service, error) {
	conn, err := netlink.Dial(unix.NETLINK_ROUTE, nil)
	if err != nil {
		return nil, fmt.Errorf("link: Failed to dial NETLINK_ROUTE socket")
	}

	return &Service{
		sock: conn,
	}, nil
}
