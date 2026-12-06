package addr

import (
	"encoding/binary"
	"fmt"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

type Addr struct {
	Family    uint8
	PrefixLen uint8
	Flags     uint8
	Scope     uint8
	Index     uint32

	Attributes *Attributes
}

type Attributes struct {
	Name      string `nlattr_type:"3"`
	Address   []byte `nlattr_type:"2"`
	Broadcast []byte `nlattr_type:"4"`
}

func (addr *Addr) Offset() int {
	return unix.SizeofIfAddrmsg
}

func (addr *Addr) String() string {
	return fmt.Sprintf("%s (brd: %v) (addr: %v)", addr.Attributes.Name, addr.Attributes.Broadcast, addr.Attributes.Address)
}

func (addr *Addr) Unmarshal(msg netlink.Message) error {
	if addr.Attributes == nil {
		addr.Attributes = new(Attributes)
	}

	addr.Family = uint8(binary.NativeEndian.Uint16(msg.Data[0:2]))
	addr.PrefixLen = uint8(binary.NativeEndian.Uint16(msg.Data[2:4]))
	addr.Flags = uint8(binary.NativeEndian.Uint16(msg.Data[4:6]))
	addr.Scope = uint8(binary.NativeEndian.Uint16(msg.Data[6:8]))
	addr.Index = uint32(binary.NativeEndian.Uint16(msg.Data[8:12]))

	if err := rtnl.UnmarshalAttributes(msg, addr.Attributes, addr.Offset()); err != nil {
		return err
	}

	return nil
}

func (addr *Addr) Marshal() ([]byte, error) {
	buf := make([]byte, unix.SizeofIfAddrmsg)

	buf[0] = addr.Family
	buf[1] = addr.PrefixLen
	buf[2] = addr.Flags
	buf[3] = addr.Scope
	binary.NativeEndian.PutUint32(buf[4:8], uint32(addr.Index))

	if addr.Attributes != nil {
		attrs, err := rtnl.MarshalAttributes(addr.Attributes)
		if err != nil {
			return nil, err
		}

		buf = append(buf, attrs...) // TODO: may need padding here
	}

	return buf, nil
}
