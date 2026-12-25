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

package net

// NetworkInterface Represents a high level network interface that is marshaled from a manifest config file
type NetworkInterface struct {
	Name      string `json:"name" yaml:"name"`
	Address   string `json:"ip_address" yaml:"ip_address"`
	Broadcast string `json:"broadcast" yaml:"broadcast"`
	Gateway   string `json:"gateway" yaml:"gateway"`

	Priority int `json:"priority" yaml:"priority"`
}

// PriorityGate Returns the priority gate for a given task
func (networkInterface *NetworkInterface) PriorityGate() int {
	return networkInterface.Priority
}
