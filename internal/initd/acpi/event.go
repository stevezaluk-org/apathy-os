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

package acpi

import (
	"bytes"
	"encoding/binary"

	"github.com/mdlayher/genetlink"
)

// Event Describes an ACPI event received from a generic netlink socket. The layout of this struct needs to match
// exactly what the kernel sends in raw binary through the generic netlink socket, which is why we are using explicitly
// sized byte slices
type Event struct {
	// DeviceClass The device that the event was received from
	DeviceClass [20]byte

	// BusId The kernel's Bus ID for the device
	BusId [15]byte

	// _ Padding to satisfy binary.Read
	_ [1]byte

	// Type The type of event received
	Type uint32

	// Data The data of the event
	Data uint32
}

// Device Returns the string representation of the device that initiated this event
func (event *Event) Device() string {
	return string(event.DeviceClass[:])
}

// UnmarshalEvent Unmarshal's a generic netlink message into an acpi.Event message and returns a pointer to it.
func UnmarshalEvent(msg genetlink.Message) (*Event, error) {
	ret := new(Event)

	// binary.NativeEndian ensures that we only ever read in the host systems endianess
	if err := binary.Read(bytes.NewBuffer(msg.Data), binary.NativeEndian, ret); err != nil {
		return nil, err
	}

	return ret, nil
}
