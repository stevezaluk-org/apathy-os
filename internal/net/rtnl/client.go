package rtnl

import (
	"encoding/binary"
	"fmt"

	"github.com/mdlayher/netlink"
	"golang.org/x/sys/unix"
)

type Client[T Message] struct {
	conn *netlink.Conn
}

func (client *Client[T]) Execute(headerType netlink.HeaderType, flags netlink.HeaderFlags, data []byte) ([]netlink.Message, error) {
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

// Dump Executes a netlink request of type netlink.Dump and automatically unmarshal the response into T.
func (client *Client[T]) Dump(headerType netlink.HeaderType) ([]*T, error) {
	messages, err := client.Execute(
		headerType,
		netlink.Dump|netlink.Acknowledge|netlink.Request,
		make([]byte, unix.SizeofNlMsghdr),
	)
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

// Create Issue a netlink request with the netlink.Request and netlink.Acknowledge flags
//
// TODO: This is ignoring any error messages that are returned to us
func (client *Client[T]) Create(headerType netlink.HeaderType, data any) error {
	if data == nil {
		return fmt.Errorf("rtnl: Data cannot be nil")
	}

	dataB, err := binary.Append(nil, binary.NativeEndian, data)
	if err != nil {
		return fmt.Errorf("rtnl: Failed to unmarshal request to binary: %v", err)
	}

	_, err = client.Execute(headerType, netlink.Request|netlink.Acknowledge, dataB)
	if err != nil {
		return err
	}

	return nil
}

// NewClient Initializes a new netlink client and returns a pointer to it
func NewClient[T Message]() (*Client[T], error) {
	conn, err := netlink.Dial(unix.NETLINK_ROUTE, nil)
	if err != nil {
		return nil, fmt.Errorf("rtnl: Failed to dial netlink socket: %v", err)
	}

	return &Client[T]{conn}, nil
}
