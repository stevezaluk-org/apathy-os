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

package net

import (
	"fmt"
	"log/slog"
	"net"

	"github.com/stevezaluk-org/apathy-os/internal/machinery/pool"
	"github.com/stevezaluk-org/apathy-os/internal/net/addr"
	"github.com/stevezaluk-org/apathy-os/internal/net/link"
	"github.com/stevezaluk-org/apathy-os/internal/net/route"
)

// Client Netlink client that allows you to perform high level operations on various netlink resources
type Client struct {
	LinkService  *link.Service
	AddrService  *addr.Service
	RouteService *route.Service
}

// InitializeNIC Performs high level network initialization for a network card. This includes assigning it an
// IP address (either statically or from DHCP), creating its default route, and bringing the interface up so
// that it can be used. It is important that errors returned here do not prevent the system from booting, as
// diagnosing a failure would be near impossible
func (client *Client) InitializeNIC(nic *NetworkInterface) error {
	slog.Info("get link")
	link, err := client.LinkService.GetByName(nic.Name)
	if err != nil {
		return fmt.Errorf("net/nic: Failed to find nic with name %s: %v", nic.Name, err)
	}

	slog.Info("link up")
	if err := client.LinkService.Up(link.Index); err != nil {
		return fmt.Errorf("net/nic: Failed to bring up link with name %s (index: %d): %v", nic.Name, link.Index, err)
	}

	addr := net.ParseIP(nic.Address)
	brd := net.ParseIP(nic.Broadcast)

	slog.Info("assing addr")
	if err := client.AddrService.AssignAddress(addr, brd, link.Index); err != nil {
		slog.Error("net/nic: Failed to assign IP address to NIC", "name", nic.Name, "idx", link.Index, "addr", addr, "err", err)
	}

	gw := net.ParseIP(nic.Gateway)

	slog.Info("assign default route")
	if err := client.RouteService.DefaultRoute(gw, link.Index); err != nil {
		slog.Error("net/nic: Failed to create default route", "name", nic.Name, "gw", nic.Gateway, "idx", link.Index, "err", err)
	}

	return nil
}

// InitializeAll Calls client.InitializeAll across a slice of NetworkInterface structs
func (client *Client) InitializeAll(nic []*NetworkInterface) error {
	pool := pool.NewPriorityPool[*NetworkInterface]()
	pool.AddMultiple(nic)

	if err := pool.Go(client.InitializeNIC); err != nil {
		return err
	}

	return nil
}

func New() (*Client, error) {
	// Each service needs to be initialize separately here since each dials its own netlink socket
	// Having these share a socket fucks up netlink message sequencing
	linkService, err := link.NewLinkService()
	if err != nil {
		return nil, err
	}

	addrService, err := addr.NewAddrService()
	if err != nil {
		return nil, err
	}

	routeService, err := route.NewRouteService()
	if err != nil {
		return nil, err
	}

	return &Client{
		LinkService:  linkService,
		AddrService:  addrService,
		RouteService: routeService,
	}, nil
}
