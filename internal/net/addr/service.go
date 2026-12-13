package addr

import (
	"fmt"
	"net"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Service Address service for interacting with address objects
type Service struct {
	conn *rtnl.Client
}

// List Returns a slice of all addresses the kernel is aware of
func (service *Service) List() ([]*Addr, error) {
	messages, err := service.conn.Execute(unix.RTM_GETADDR, netlink.Acknowledge|netlink.Request|netlink.Dump, make([]byte, unix.SizeofIfAddrmsg))
	if err != nil {
		return nil, fmt.Errorf("addr: Failed to send netlink message: %v", err)
	}

	addrs := make([]*Addr, 0)
	for _, msg := range messages {
		addr := new(Addr)

		if err := addr.Unmarshal(msg.Data); err != nil {
			return nil, fmt.Errorf("addr: Failed to unmarshal addr: %v", err)
		}

		addrs = append(addrs, addr)
	}

	return addrs, nil
}

// AssignAddress Assigns an IP address to the link specified at the index provided in its last argument. A prefix length of 24 is hardcoded here.
func (service *Service) AssignAddress(ip net.IP, brd net.IP, index uint32) error {
	req := &Addr{
		Family:    unix.AF_INET,
		PrefixLen: 24, // TODO: bad needs to be externalized or detected
		Scope:     unix.RT_SCOPE_UNIVERSE,
		Index:     index,
		Attributes: &Attributes{
			Address:   ip.To4(),
			Broadcast: brd.To4(),
		},
	}

	data, err := req.Marshal()
	if err != nil {
		return fmt.Errorf("addr: Failed to marshal addr.Addr: %v", err)
	}

	_, err = service.conn.Execute(unix.RTM_NEWADDR, netlink.Acknowledge|netlink.Request|netlink.Create, data)
	if err != nil {
		return err
	}

	return nil
}

// NewAddrService Initializes a new AddrService and returns a pointer to it
func NewAddrService() (*Service, error) {
	conn, err := rtnl.NewClient()
	if err != nil {
		return nil, fmt.Errorf("addr: Failed to initialize network socket: %v", err)
	}

	return &Service{
		conn: conn,
	}, nil
}
