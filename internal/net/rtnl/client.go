package rtnl

import (
	"fmt"

	"github.com/mdlayher/netlink"
	"golang.org/x/sys/unix"
)

type Client[T Message] struct {
	conn *netlink.Conn
}

func (client *Client[T]) Execute(headerType netlink.HeaderType, flags netlink.HeaderFlags) ([]netlink.Message, error) {
	messages, err := client.conn.Execute(
		netlink.Message{
			Header: netlink.Header{
				Type:  headerType,
				Flags: flags,
			},
			Data: make([]byte, unix.SizeofNlMsghdr),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("rtnl: Failed to send netlink message: %v", err)
	}

	return messages, nil
}

// Dump Executes a netlink request of type netlink.Dump and automatically unmarshal the response into T.
func (client *Client[T]) Dump(headerType netlink.HeaderType) ([]*T, error) {
	messages, err := client.Execute(headerType,
		netlink.Dump|netlink.Acknowledge|netlink.Request)
	if err != nil {
		return nil, err
	}

	ret := make([]*T, 0)
	for _, msg := range messages {
		var r T
		if err := UnmarshalAttributes(msg, &r, r.Offset()); err != nil {
			return nil, fmt.Errorf("rtnl: Failed to unmarshal netlink attributes: %v", err)
		}

		ret = append(ret, &r)
	}

	return ret, nil
}

// NewClient Initializes a new netlink client and returns a pointer to it
func NewClient[T Message]() (*Client[T], error) {
	conn, err := netlink.Dial(unix.NETLINK_ROUTE, nil)
	if err != nil {
		return nil, fmt.Errorf("rtnl: Failed to dial netlink socket: %v", err)
	}

	return &Client[T]{conn}, nil
}
