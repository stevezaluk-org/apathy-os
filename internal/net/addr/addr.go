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

package addr

import (
	"encoding/binary"
	"fmt"

	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

// Addr Represents an Address netlink message
type Addr struct {
	Family    uint8
	PrefixLen uint8
	Flags     uint8
	Scope     uint8
	Index     uint32

	Attributes *Attributes
}

// Attributes Represents address netlink attributes
type Attributes struct {
	Name      string `nlattr_type:"3"`
	Address   []byte `nlattr_type:"2"`
	Broadcast []byte `nlattr_type:"4"`
}

// Offset Used by rtnl.UnmarshalAttributes to determine the byte offset at which netlink attributes begin
func (addr *Addr) Offset() int {
	return unix.SizeofIfAddrmsg
}

// String Returns the string represnetation of an address
func (addr *Addr) String() string {
	return fmt.Sprintf("%s (brd: %v) (addr: %v)", addr.Attributes.Name, addr.Attributes.Broadcast, addr.Attributes.Address)
}

// Unmarshal Unmarshals a netlink message into an instance of addr.Addr
func (addr *Addr) Unmarshal(data []byte) error {
	if addr.Attributes == nil {
		addr.Attributes = new(Attributes)
	}

	addr.Family = uint8(binary.NativeEndian.Uint16(data[0:2]))
	addr.PrefixLen = uint8(binary.NativeEndian.Uint16(data[2:4]))
	addr.Flags = uint8(binary.NativeEndian.Uint16(data[4:6]))
	addr.Scope = uint8(binary.NativeEndian.Uint16(data[6:8]))
	addr.Index = uint32(binary.NativeEndian.Uint16(data[8:12]))

	if err := rtnl.UnmarshalAttributes(data, addr.Attributes, addr.Offset()); err != nil {
		return err
	}

	return nil
}

// Marshal Converts an address netlink message (and its attributes) into bytes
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
