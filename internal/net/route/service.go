package route

import (
	"fmt"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

type Service struct {
	conn *rtnl.Client
}

func (service *Service) List() ([]*Route, error) {
	messages, err := service.conn.Execute(unix.RTM_GETROUTE, netlink.Acknowledge|netlink.Request|netlink.Dump, make([]byte, unix.SizeofIfAddrmsg))
	if err != nil {
		return nil, fmt.Errorf("route: Failed to send netlink message: %v", err)
	}

	routes := make([]*Route, 0)
	for _, msg := range messages {
		route := new(Route)

		if err := route.Unmarshal(msg); err != nil {
			return nil, fmt.Errorf("route: Failed to unmarshal route: %v", err)
		}

		routes = append(routes, route)
	}

	return routes, nil
}

func NewRouteService() (*Service, error) {
	conn, err := rtnl.NewClient()
	if err != nil {
		return nil, fmt.Errorf("route: Failed to initialize netlink socket: %v", err)
	}

	return &Service{
		conn: conn,
	}, nil
}
