package link

import (
	"encoding/binary"
	"fmt"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Attributes Represents all of the link attributes
type Attributes struct {
	Name  string `nlattr_type:"3"`
	MTU   uint32 `nlattr_type:"4"`
	QDisc string `nlattr_type:"6"`
	State uint8  `nlattr_type:"16"`
	Mode  uint8  `nlattr_type:"17"`
}

// Link Represents a network interface found on the machine
type Link struct {
	Family uint8
	Pad    uint8
	Type   uint16
	Index  uint32
	Flags  uint32
	Change uint32

	Attributes *Attributes
}

// Unmarshal Convert a netlink message into a link.Link
func (link *Link) Unmarshal(msg netlink.Message) error {
	if link.Attributes == nil {
		link.Attributes = new(Attributes)
	}

	link.Family = uint8(binary.NativeEndian.Uint16(msg.Data[0:2]))
	link.Type = binary.NativeEndian.Uint16(msg.Data[2:4])
	link.Index = uint32(binary.NativeEndian.Uint32(msg.Data[4:8]))
	link.Flags = binary.NativeEndian.Uint32(msg.Data[8:12])
	link.Change = binary.NativeEndian.Uint32(msg.Data[12:16])

	if err := rtnl.UnmarshalAttributes(msg, link.Attributes, link.Offset()); err != nil {
		return err
	}

	return nil
}

// Marshal Marshals a Link into a netlink.Message so that it can be sent
func (link *Link) Marshal() (netlink.Message, error) {
	buf := make([]byte, unix.SizeofNlMsghdr+unix.SizeofIfInfomsg)

	buf[0] = link.Family
	buf[1] = 0 // reserved
	binary.NativeEndian.PutUint16(buf[2:4], link.Type)
	binary.NativeEndian.PutUint32(buf[4:8], link.Index)
	binary.NativeEndian.PutUint32(buf[8:12], link.Flags)
	binary.NativeEndian.PutUint32(buf[12:16], link.Change)
	// TODO: Not marshaling attributes here

	return netlink.Message{Data: buf}, nil
}

// Offset Returns unix.SizeofIfInfomsg
func (link *Link) Offset() int {
	return unix.SizeofIfInfomsg
}

// OperatingState Returns a string representing the operating state of the link
func (link *Link) OperatingState() string {
	switch link.Attributes.State {
	case 0:
		return "UNKNOWN"
	case 1:
		return "NOT_PRESENT"
	case 2:
		return "DOWN"
	case 3:
		return "LOWERLAYER_DOWN"
	case 4:
		return "TESTING"
	case 5:
		return "DORMANT"
	case 6:
		return "UP"
	}

	return "UNKNOWN"
}

func (link *Link) String() string {
	return fmt.Sprintf("%s (mtu: %d) (index: %d) (state: %s)",
		link.Attributes.Name, link.Attributes.MTU, link.Index, link.OperatingState())
}
