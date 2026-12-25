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
	"encoding/binary"
	"fmt"

	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Route Represents a route netlink message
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

// Attributes Represents netlink attributes for a route
type Attributes struct {
	Src      []byte `nlattr_type:"7"`
	Dest     []byte `nlattr_type:"1"`
	Gateway  []byte `nlattr_type:"5"`
	Priority uint32 `nlattr_type:"6"`
	Table    uint32 `nlattr_type:"15"`

	OutputInterface uint32 `nlattr_type:"4"`
}

// Offset Used by rtnl.UnmarshalAttributes to determine the byte offset at which netlink attributes begin
func (route *Route) Offset() int {
	return unix.SizeofRtMsg
}

// String Returns the string representation of an address message
func (route *Route) String() string {
	return fmt.Sprintf("%v -> %v (gw: %v) (ifidx: %d) (table: %d)",
		route.Attributes.Src, route.Attributes.Dest, route.Attributes.Gateway, route.Attributes.OutputInterface, route.Table)
}

// Unmarshal Unmarshals an address message and its attributes
func (route *Route) Unmarshal(data []byte) error {
	if route.Attributes == nil {
		route.Attributes = new(Attributes)
	}

	route.Family = uint8(binary.NativeEndian.Uint16(data[0:2]))
	route.DstLen = uint8(binary.NativeEndian.Uint16(data[2:4]))
	route.SrcLen = uint8(binary.NativeEndian.Uint16(data[4:6]))
	route.Tos = uint8(binary.NativeEndian.Uint16(data[6:8]))
	route.Table = uint8(binary.NativeEndian.Uint16(data[8:10]))
	route.Protocol = uint8(binary.NativeEndian.Uint16(data[10:12]))
	route.Scope = uint8(binary.NativeEndian.Uint16(data[12:14]))
	route.Type = uint8(binary.NativeEndian.Uint16(data[14:16]))
	route.Flags = binary.NativeEndian.Uint32(data[16:20])

	if err := rtnl.UnmarshalAttributes(data, route.Attributes, route.Offset()); err != nil {
		return err
	}

	return nil
}

// Marshal Marshal's an address message and its attributes to bytes
func (route *Route) Marshal() ([]byte, error) {
	buf := make([]byte, unix.SizeofRtMsg)

	buf[0] = route.Family
	buf[1] = route.DstLen
	buf[2] = route.SrcLen
	buf[3] = route.Tos
	buf[4] = route.Table
	buf[5] = route.Protocol
	buf[6] = route.Scope
	buf[7] = route.Type
	binary.NativeEndian.PutUint32(buf[8:12], route.Flags)

	if route.Attributes != nil {
		attr, err := rtnl.MarshalAttributes(route.Attributes)
		if err != nil {
			return nil, err
		}

		buf = append(buf, attr...) // TODO: May need actual padding here
	}

	return buf, nil
}
