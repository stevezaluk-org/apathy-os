package route

import (
	"fmt"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

type Service struct {
	sock *netlink.Conn
}

func (service *Service) List() ([]*Route, error) {
	messages, err := service.sock.Execute(
		netlink.Message{
			Header: netlink.Header{
				Type:  unix.RTM_GETROUTE,
				Flags: netlink.Acknowledge | netlink.Request | netlink.Dump,
			},
			Data: make([]byte, unix.SizeofNlMsghdr),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("route: Failed to send netlink message: %v", err)
	}

	ret := make([]*Route, 0)
	for _, msg := range messages {
		r := new(Route)
		if err := rtnl.UnmarshalAttributes(msg, r, unix.SizeofRtMsg); err != nil {
			return nil, fmt.Errorf("route: Failed to unmarshal netlink attributes: %v", err)
		}

		ret = append(ret, r)
	}

	return ret, nil
}

func NewRouteService() (*Service, error) {
	conn, err := netlink.Dial(unix.NETLINK_ROUTE, nil)
	if err != nil {
		return nil, fmt.Errorf("route: Failed to dial NETLINK_ROUTE socket: %v", err)
	}

	return &Service{
		sock: conn,
	}, nil
}
