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

package rtnl

import (
	"fmt"

	"github.com/mdlayher/netlink"
	"golang.org/x/sys/unix"
)

// Client General netlink client used by all resource specific services
type Client struct {
	conn *netlink.Conn
}

// Execute Executes a single netlink message and returns its response. If an empty byte slice is provided in `data` then at least the size of a netlink
// message header is allocated for the request
func (client *Client) Execute(headerType netlink.HeaderType, flags netlink.HeaderFlags, data []byte) ([]netlink.Message, error) {
	if len(data) == 0 || data == nil {
		data = make([]byte, unix.SizeofNlMsghdr)
	}

	msg := netlink.Message{
		Header: netlink.Header{
			Type:  headerType,
			Flags: flags,
		},
		Data: data,
	}

	messages, err := client.conn.Execute(msg)
	if err != nil {
		return nil, fmt.Errorf("rtnl: Failed to send netlink message: %v", err)
	}

	return messages, nil
}

// NewClient Initializes a new netlink client and returns a pointer to it
func NewClient() (*Client, error) {
	conn, err := netlink.Dial(unix.NETLINK_ROUTE, nil)
	if err != nil {
		return nil, fmt.Errorf("rtnl: Failed to dial netlink socket: %v", err)
	}

	return &Client{conn}, nil
}
