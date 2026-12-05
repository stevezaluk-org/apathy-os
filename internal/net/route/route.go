package route

import (
	"encoding/binary"
	"fmt"

	"github.com/mdlayher/netlink"
	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

type Route struct {
	Family   uint8
	DstLen   uint8
	SrcLen   uint8
	Tos      uint8
	Table    uint8
	Protocol uint8
	Scope    uint8
	Type     uint8
	Flags    uint32

	Attributes *Attributes
}

type Attributes struct {
	Src      []byte `nlattr_type:"7"`
	Dest     []byte `nlattr_type:"1"`
	Gateway  []byte `nlattr_type:"5"`
	Priority uint32 `nlattr_type:"6"`
	Table    uint32 `nlattr_type:"15"`

	OutputInterface uint32 `nlattr_type:"4"`
}

func (route *Route) Offset() int {
	return unix.SizeofRtMsg
}

func (route *Route) String() string {
	return fmt.Sprintf("%v -> %v (gw: %v) (ifidx: %d) (table: %d)",
		route.Attributes.Src, route.Attributes.Dest, route.Attributes.Gateway, route.Attributes.OutputInterface, route.Table)
}

// Unmarshal
func (route *Route) Unmarshal(msg netlink.Message) error {
	if route.Attributes == nil {
		route.Attributes = new(Attributes)
	}

	route.Family = uint8(binary.NativeEndian.Uint16(msg.Data[0:2]))
	route.DstLen = uint8(binary.NativeEndian.Uint16(msg.Data[2:4]))
	route.SrcLen = uint8(binary.NativeEndian.Uint16(msg.Data[4:6]))
	route.Tos = uint8(binary.NativeEndian.Uint16(msg.Data[6:8]))
	route.Table = uint8(binary.NativeEndian.Uint16(msg.Data[8:10]))
	route.Protocol = uint8(binary.NativeEndian.Uint16(msg.Data[10:12]))
	route.Scope = uint8(binary.NativeEndian.Uint16(msg.Data[12:14]))
	route.Type = uint8(binary.NativeEndian.Uint16(msg.Data[14:16]))
	route.Flags = binary.NativeEndian.Uint32(msg.Data[16:20])

	if err := rtnl.UnmarshalAttributes(msg, route.Attributes, route.Offset()); err != nil {
		return err
	}

	return nil
}
