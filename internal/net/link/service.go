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

package link

import (
	"fmt"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Service Link service for interacting with network interfaces on the machine
type Service struct {
	conn *rtnl.Client
}

// Up Sets a link's status to Up
func (service *Service) Up(index uint32) error {
	msg := Link{
		Family: unix.AF_UNSPEC,
		Index:  index,
		Flags:  unix.IFF_UP,
		Change: unix.IFF_UP,
	}

	bin, err := msg.Marshal()
	if err != nil {
		return fmt.Errorf("link: Failed to marshal link.Link: %v", err)
	}

	// not checking for error messages here
	_, err = service.conn.Execute(unix.RTM_NEWLINK, netlink.Acknowledge|netlink.Request, bin.Data)
	if err != nil {
		return err
	}

	return nil
}

// List Return a list of all network interfaces found on the machine
func (service *Service) List() ([]*Link, error) {
	messages, err := service.conn.Execute(unix.RTM_GETLINK, netlink.Request|netlink.Dump, make([]byte, unix.SizeofIfInfomsg))
	if err != nil {
		return nil, fmt.Errorf("link: Failed to list links: %v", err)
	}

	links := make([]*Link, 0)
	for _, msg := range messages {
		link := new(Link)

		if err := link.Unmarshal(msg.Data); err != nil {
			return nil, fmt.Errorf("link: Failed to unmarshal netlink message: %v", err)
		}

		links = append(links, link)
	}

	return links, nil
}

// Get Fetch an individual link by index
func (service *Service) Get(index int) (*Link, error) {
	req := &Link{
		Family: unix.AF_UNSPEC,
		Index:  uint32(index),
	}

	data, err := req.Marshal()
	if err != nil {
		return nil, fmt.Errorf("link: Failed to marshal netlink message; %v", err)
	}

	messages, err := service.conn.Execute(unix.RTM_GETLINK, netlink.Request, data.Data)
	if err != nil {
		return nil, fmt.Errorf("link: Failed to fetch link: %v", err)
	}

	ret := new(Link)
	if err := ret.Unmarshal(messages[0].Data); err != nil {
		return nil, fmt.Errorf("link: Failed to unmarshal link: %v", err)
	}

	return ret, nil
}

// GetByName Return a single link by its name
func (service *Service) GetByName(name string) (*Link, error) {
	links, err := service.List()
	if err != nil {
		return nil, err
	}

	for _, link := range links {
		if link.Attributes.Name == name {
			return link, nil
		}
	}

	return nil, fmt.Errorf("link: Failed to fetch link with name %s: %v", name, err)
}

// NewLinkService Initializes a new Link service and returns a pointer to it
func NewLinkService() (*Service, error) {
	conn, err := rtnl.NewClient()
	if err != nil {
		return nil, fmt.Errorf("link: Failed to initialize netlink socket: %v", err)
	}

	return &Service{
		conn: conn,
	}, nil
}
