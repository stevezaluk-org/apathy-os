// MIT License
//
// Copyright (c) 2026 Steven A. Zaluk
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package route

import (
	"fmt"
	"log/slog"
	"net"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Service Represents an netlink route service
type Service struct {
	conn *rtnl.Client
}

// List Return all routes available via Netlink
func (service *Service) List() ([]*Route, error) {
	messages, err := service.conn.Execute(unix.RTM_GETROUTE, netlink.Acknowledge|netlink.Request|netlink.Dump, make([]byte, unix.SizeofIfAddrmsg))
	if err != nil {
		return nil, fmt.Errorf("route: Failed to send netlink message: %v", err)
	}

	routes := make([]*Route, 0)
	for _, msg := range messages {
		route := new(Route)

		if err := route.Unmarshal(msg.Data); err != nil {
			return nil, fmt.Errorf("route: Failed to unmarshal route: %v", err)
		}

		routes = append(routes, route)
	}

	return routes, nil
}

// DefaultRoute Creates a default route to allow external internet access
func (service *Service) DefaultRoute(gateway net.IP, index uint32) error {
	req := &Route{
		Family:   unix.AF_INET,
		Table:    unix.RT_TABLE_MAIN,
		Protocol: unix.RTPROT_STATIC,
		Scope:    unix.RT_SCOPE_UNIVERSE,
		Type:     unix.RTN_UNICAST,
		DstLen:   0, // always 0 for the default route
		Attributes: &Attributes{
			Gateway:         gateway.To4(),
			OutputInterface: index,
		},
	}

	data, err := req.Marshal()
	if err != nil {
		return fmt.Errorf("route: Failed to marshal data: %v", err)
	}

	slog.Info("data len", "len", len(data))
	_, err = service.conn.Execute(unix.RTM_NEWROUTE, netlink.Acknowledge|netlink.Replace|netlink.Create|netlink.Request, data)
	if err != nil {
		return fmt.Errorf("route: Failed to send message: %v", err)
	}

	return nil
}

// NewRouteService Initializes a new route service and returns a pointer to it
func NewRouteService() (*Service, error) {
	conn, err := rtnl.NewClient()
	if err != nil {
		return nil, fmt.Errorf("route: Failed to initialize netlink socket: %v", err)
	}

	return &Service{
		conn: conn,
	}, nil
}
