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
	"context"
	"log"
	"strings"

	"github.com/mdlayher/genetlink"
)

const (
	acpiFamily = "acpi_event"
)

// processEvents Returns true on the first power button event that is received
func processEvents(messages []genetlink.Message) (bool, error) {

	for _, msg := range messages {
		event, err := UnmarshalEvent(msg)
		if err != nil {
			continue // skip on an invalid message
		}

		if strings.Contains(event.Device(), "button/power") {
			return true, nil // we got a power button press, return true
		}
	}

	return false, nil
}

// EventLoop Loop forever until we receive a "button/power" event from a generic netlink socket. This indicates that a
// power button event was received, and we should start gracefully shutdown. Notify the channel passed in the second
// argument of this function.
//
// TODO: This function has bad error handling
func EventLoop(context context.Context, sig chan bool) {
	sock, err := genetlink.Dial(nil)
	if err != nil {
		log.Fatal(err)
	}

	fam, err := sock.GetFamily(acpiFamily)
	if err != nil {
		log.Fatal(err)
	}

	for _, group := range fam.Groups {
		if err := sock.JoinGroup(group.ID); err != nil {
			log.Fatal(err)
		}
	}

	for {
		select {
		case <-context.Done():
			return
		default:
			msg, _, err := sock.Receive()
			if err != nil {
				log.Fatal(err)
			}

			received, err := processEvents(msg)
			if err != nil {
				log.Fatal(err)
			}

			if received {
				sig <- true
				return // return on the first power event we receive so that we can initiate shutdown
			}
		}
	}
}
