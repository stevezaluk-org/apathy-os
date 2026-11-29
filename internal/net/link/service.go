package link

import (
	"fmt"
	"net"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Service Link service for interacting with network interfaces on the machine
type Service struct {
	// sock The netlink socket used for configuring network interfaces
	sock *netlink.Conn
}

// List Return a list of all network interfaces found on the machine
func (service *Service) List() ([]*Link, error) {
	messages, err := service.sock.Execute(
		netlink.Message{
			Header: netlink.Header{
				Type:  unix.RTM_GETLINK,
				Flags: netlink.Request | netlink.Dump | netlink.Acknowledge,
			},
			Data: make([]byte, unix.SizeofNlMsghdr),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("link: Failed to send netlink message: %v", err)
	}

	ret := make([]*Link, 0, len(messages))
	for _, msg := range messages {
		link := new(Link)
		if err := rtnl.UnmarshalAttributes(msg, link, unix.SizeofIfInfomsg); err != nil {
			return nil, err
		}

		iface, err := net.InterfaceByName(link.Name)
		if err != nil {
			return nil, fmt.Errorf("link: Failed to fetch link index: %v", err)
		}

		link.Index = iface.Index
		ret = append(ret, link)
	}

	return ret, nil
}

// GetByName Returns a network interface by name
func (service *Service) GetByName(name string) (*Link, error) {
	links, err := service.List()
	if err != nil {
		return nil, err
	}

	for _, link := range links {
		if link.Name == name {
			return link, nil
		}
	}

	return nil, fmt.Errorf("link: Failed to find link under specified name")
}

// NewLinkService Initializes a new Link service and returns a pointer to it
func NewLinkService() (*Service, error) {
	conn, err := netlink.Dial(unix.NETLINK_ROUTE, nil)
	if err != nil {
		return nil, fmt.Errorf("link: Failed to dial NETLINK_ROUTE socket")
	}

	return &Service{
		sock: conn,
	}, nil
}
