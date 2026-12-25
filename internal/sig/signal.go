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

package sig

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Registration Represents a signal that should be caught and reacted to
type Registration struct {
	// C Channel that signals will be received at
	C chan os.Signal

	// Sig The signal registered
	Sig syscall.Signal

	// handlers Any handlers that need to be executed when this signal is received
	handlers []HandlerFunc
}

// Execute Notify Registration.C when a signal is received and execute its list of handlers
func (registration *Registration) Execute(ctx context.Context) {
	signal.Notify(registration.C, registration.Sig)

	for {
		select {
		case <-ctx.Done():
			return
		case <-registration.C:
			for _, f := range registration.handlers {
				f()
			}
		}
	}
}

// NewRegistration Creates a new Registration and returns a pointer to it
func NewRegistration(sig syscall.Signal, handlers []HandlerFunc) *Registration {
	return &Registration{
		C:        make(chan os.Signal, 1),
		Sig:      sig,
		handlers: handlers,
	}
}
